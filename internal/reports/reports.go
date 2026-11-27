package reports

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/nodemode-ai/formledger/internal/app"
	"github.com/nodemode-ai/formledger/internal/auth"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/policy"
)

const dateLayout = "2006-01-02"

const counted = "e.status IN ('posted', 'cancelled')"

type module struct {
	auth *auth.Service
}

func Module(a *auth.Service) app.Module {
	return module{a}
}

func (module) ID() string { return "reports" }

type handler func(ctx context.Context, db *sql.DB, r *http.Request) (any, error)

func (m module) route(rt *httpx.Router, db *sql.DB, pattern string, h handler) {
	rt.HandleFunc(pattern, m.auth.Require(policy.ReportsRead, func(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
		out, err := h(r.Context(), db, r)
		if err != nil {
			return err
		}
		w.Header().Set("Cache-Control", "no-store")
		httpx.JSONZ(w, r, http.StatusOK, out)
		return nil
	}))
}

func (m module) Mount(rt *httpx.Router, d *app.Deps) error {
	db := d.Store.R
	m.route(rt, db, "GET /api/reports/trial-balance", trial)
	m.route(rt, db, "GET /api/reports/general-ledger", ledger)
	m.route(rt, db, "GET /api/reports/balances", balances)
	m.mountCash(rt, d.Store)
	m.route(rt, db, "GET /api/reports/period-activity", activity)
	m.route(rt, db, "GET /api/reports/verify", verify)
	m.mountStatements(rt, db)
	m.mountSeries(rt, db)
	return nil
}

func date(r *http.Request, key string, fallback string) (string, error) {
	v := r.URL.Query().Get(key)
	if v == "" {
		return fallback, nil
	}
	t, err := time.Parse(dateLayout, v)
	if err != nil || t.Format(dateLayout) != v {
		return "", httpx.Fail(http.StatusBadRequest, "bad_"+key, key+" must be a date written YYYY-MM-DD")
	}
	return v, nil
}

func today() string {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		loc = time.Local
	}
	return time.Now().In(loc).Format(dateLayout)
}

type account struct {
	ID       string `json:"accountId"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Currency string `json:"currency"`
	IsGroup  bool   `json:"isGroup"`
}

func findAccount(ctx context.Context, db *sql.DB, code string) (account, error) {
	var a account
	if code == "" {
		return a, httpx.Fail(http.StatusBadRequest, "missing_account", "account must name an account code")
	}
	err := db.QueryRowContext(ctx, `SELECT id, code, name, type, currency, is_group FROM accounts WHERE code = ?`, code).
		Scan(&a.ID, &a.Code, &a.Name, &a.Type, &a.Currency, &a.IsGroup)
	if errors.Is(err, sql.ErrNoRows) {
		return a, httpx.Fail(http.StatusNotFound, "unknown_account", "there is no account with code "+code)
	}
	return a, err
}
