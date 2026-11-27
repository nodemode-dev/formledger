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
	return nil, notBuilt()
}

func ReverseIn(ctx context.Context, tx *sql.Tx, moveID, actorID, date string) (*Moved, error) {
	return nil, notBuilt()
}

func IsStocked(ctx context.Context, q store.Querier, itemID string) (inventoryAccountID, cogsAccountID string, stocked bool, err error) {
	return "", "", false, notBuilt()
}
