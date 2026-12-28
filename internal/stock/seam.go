package stock

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/money"
	"github.com/nodemode-ai/formledger/internal/store"
)

type Move struct {
	ItemID, WarehouseID, Date string
	QtyMilli, UnitCost        int64
	SourceKind, SourceID      string
}

type Moved struct {
	MoveID                    string
	QtyMilli, UnitCost, Value int64
}

func ReceiveIn(ctx context.Context, tx *sql.Tx, m Move, actorID string) (*Moved, error) {
	if _, err := checkMove(ctx, tx, m, actorID); err != nil {
		return nil, err
	}
	if m.UnitCost < 0 {
		return nil, invalid("bad_unit_cost", "a receipt's unit cost cannot be negative")
	}
	value, err := money.MulRate(m.UnitCost, m.QtyMilli, 1000, money.HalfUp)
	if err != nil {
		return nil, err
	}
	return write(ctx, tx, row{itemID: m.ItemID, warehouseID: m.WarehouseID, date: m.Date, qty: m.QtyMilli,
		unitCost: m.UnitCost, value: value, sourceKind: m.SourceKind, sourceID: m.SourceID}, actorID)
}

func IssueIn(ctx context.Context, tx *sql.Tx, m Move, actorID string) (*Moved, error) {
	s, err := checkMove(ctx, tx, m, actorID)
	if err != nil {
		return nil, err
	}
	whQty, err := warehouseQty(ctx, tx, m.ItemID, m.WarehouseID)
	if err != nil {
		return nil, err
	}
	if err := refuseNegative(ctx, tx, s, whQty, m.QtyMilli); err != nil {
		return nil, err
	}
	if err := refuseShortDay(ctx, tx, s, m.ItemID, m.WarehouseID, m.Date, m.QtyMilli); err != nil {
		return nil, err
	}
	value, err := issueValue(ctx, tx, m.ItemID, m.QtyMilli, s.purchasePrice)
	if err != nil {
		return nil, err
	}
	unit, err := unitCostOf(value, m.QtyMilli)
	if err != nil {
		return nil, err
	}
	return write(ctx, tx, row{itemID: m.ItemID, warehouseID: m.WarehouseID, date: m.Date, qty: -m.QtyMilli,
		unitCost: unit, value: -value, sourceKind: m.SourceKind, sourceID: m.SourceID}, actorID)
}

func issueValue(ctx context.Context, q store.Querier, itemID string, qty, purchasePrice int64) (int64, error) {
	onHand, value, err := itemState(ctx, q, itemID)
	if err != nil {
		return 0, err
	}
	if onHand >= qty {
		return money.MulRate(value, qty, onHand, money.HalfUp)
	}
	var covered int64
	if onHand > 0 {
		covered = value
	}
	excess := qty - max(onHand, 0)
	rv, rq, ok, err := lastPositiveRate(ctx, q, itemID)
	if err != nil {
		return 0, err
	}
	var rest int64
	if ok {
		rest, err = money.MulRate(rv, excess, rq, money.HalfUp)
	} else {
		rest, err = money.MulRate(purchasePrice, excess, 1000, money.HalfUp)
	}
	if err != nil {
		return 0, err
	}
	return money.AddMinor(covered, rest)
}

func ReverseIn(ctx context.Context, tx *sql.Tx, moveID, actorID, date string) (*Moved, error) {
	if tx == nil {
		return nil, errors.New("stock: a reversal needs the caller's transaction")
	}
	var o row
	var reverses sql.NullString
	err := tx.QueryRowContext(ctx, `SELECT item_id, warehouse_id, move_date, qty_milli, unit_cost, value, source_kind, source_id, reverses_id
		FROM stock_moves WHERE id = ?`, moveID).Scan(&o.itemID, &o.warehouseID, &o.date, &o.qty, &o.unitCost, &o.value,
		&o.sourceKind, &o.sourceID, &reverses)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, httpx.Fail(http.StatusNotFound, "move_not_found", "no stock move with id "+moveID)
	}
	if err != nil {
		return nil, err
	}
	if reverses.Valid {
		return nil, invalid("is_reversal", "stock move "+moveID+" is itself a reversal and cannot be reversed")
	}
	var done int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM stock_moves WHERE reverses_id = ?`, moveID).Scan(&done); err != nil {
		return nil, err
	}
	if done > 0 {
		return nil, invalid("already_reversed", "stock move "+moveID+" has already been reversed")
	}
	if date == "" {
		date = o.date
	}
	s, err := checkMove(ctx, tx, Move{ItemID: o.itemID, WarehouseID: o.warehouseID, Date: date, QtyMilli: abs(o.qty),
		SourceKind: o.sourceKind, SourceID: o.sourceID}, actorID)
	if err != nil {
		var api *httpx.APIError
		if !errors.As(err, &api) || api.Code != "not_stocked" && api.Code != "inactive_warehouse" {
			return nil, err
		}
		s.itemCode, s.warehouseCode = o.itemID, o.warehouseID
	}
	if o.qty > 0 {
		whQty, err := warehouseQty(ctx, tx, o.itemID, o.warehouseID)
		if err != nil {
			return nil, err
		}
		if err := refuseNegative(ctx, tx, s, whQty, o.qty); err != nil {
			return nil, err
		}
		if err := refuseShortDay(ctx, tx, s, o.itemID, o.warehouseID, date, o.qty); err != nil {
			return nil, err
		}
		if err := refuseStrandedValue(ctx, tx, s, moveID, o); err != nil {
			return nil, err
		}
	}
	return write(ctx, tx, row{itemID: o.itemID, warehouseID: o.warehouseID, date: date, qty: -o.qty, unitCost: o.unitCost,
		value: -o.value, sourceKind: o.sourceKind, sourceID: o.sourceID, reversesID: moveID}, actorID)
}

func IsStocked(ctx context.Context, q store.Querier, itemID string) (inventoryAccountID, cogsAccountID string, stocked bool, err error) {
	var on int
	err = q.QueryRowContext(ctx, `SELECT inventory_account_id, cogs_account_id, stocked FROM item_stock WHERE item_id = ?`, itemID).
		Scan(&inventoryAccountID, &cogsAccountID, &on)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", false, nil
	}
	if err != nil {
		return "", "", false, err
	}
	return inventoryAccountID, cogsAccountID, on == 1, nil
}
