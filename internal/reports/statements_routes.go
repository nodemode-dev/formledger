package reports

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/httpx"
)

func (m module) mountStatements(rt *httpx.Router, db *sql.DB) {
	m.route(rt, db, "GET /api/reports/profit-and-loss", profitAndLossRoute)
	m.route(rt, db, "GET /api/reports/balance-sheet", balanceSheetRoute)
}

func profitAndLossRoute(ctx context.Context, db *sql.DB, r *http.Request) (any, error) {
	to, err := date(r, "to", today())
	if err != nil {
		return nil, err
	}
	from, err := date(r, "from", to[:4]+"-01-01")
	if err != nil {
		return nil, err
	}
	if from > to {
		return nil, httpx.Fail(http.StatusBadRequest, "bad_range", "from must not be later than to")
	}
	return buildProfitAndLoss(ctx, db, from, to)
}

func balanceSheetRoute(ctx context.Context, db *sql.DB, r *http.Request) (any, error) {
	older, err := date(r, "as_of", today())
	if err != nil {
		return nil, err
	}
	asOf, err := date(r, "asOf", older)
	if err != nil {
		return nil, err
	}
	return buildBalanceSheet(ctx, db, asOf)
}
