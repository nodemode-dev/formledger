package stock

import (
	"context"
	"database/sql"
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

func notBuilt() error {
	return httpx.Fail(http.StatusNotImplemented, "not_built", "The stock ledger is not built yet.")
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
	return nil, notBuilt()
}

func IsStocked(ctx context.Context, q store.Querier, itemID string) (inventoryAccountID, cogsAccountID string, stocked bool, err error) {
	return "", "", false, notBuilt()
}
