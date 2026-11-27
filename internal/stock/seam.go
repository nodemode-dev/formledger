package stock

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/httpx"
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
	return nil, notBuilt()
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
