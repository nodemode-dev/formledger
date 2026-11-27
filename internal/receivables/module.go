package receivables

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"net/http"
	"time"

	"github.com/nodemode-ai/formledger/internal/app"
	"github.com/nodemode-ai/formledger/internal/auth"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/policy"
)

const dateLayout = "2006-01-02"

const allTime = "9999-12-31"

type module struct {
	auth *auth.Service
}

func Module(a *auth.Service) app.Module {
	return module{a}
}

func (module) ID() string { return "receivables" }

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
	m.route(rt, db, "GET /api/receivables/customers/{id}", position)
	m.route(rt, db, "GET /api/receivables/statement", customerStatement)
	m.route(rt, db, "GET /api/receivables/ageing", receivablesAgeing)
	m.route(rt, db, "GET /api/receivables/reconcile", reconcile)
	return nil
}

func eastern() *time.Location {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		return time.Local
	}
	return loc
}

func today() string {
	return time.Now().In(eastern()).Format(dateLayout)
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

func endOfDayMS(day string) int64 {
	if day == allTime {
		return math.MaxInt64
	}
	t, err := time.ParseInLocation(dateLayout, day, eastern())
	if err != nil {
		return math.MaxInt64
	}
	return t.AddDate(0, 0, 1).UnixMilli() - 1
}

type customer struct {
	ID                  string `json:"id"`
	Code                string `json:"code"`
	Name                string `json:"name"`
	Currency            string `json:"currency"`
	ReceivableAccountID string `json:"receivableAccountId"`
	PaymentTermsDays    int64  `json:"paymentTermsDays"`
}

func findCustomer(ctx context.Context, db *sql.DB, key string) (customer, error) {
	var c customer
	if key == "" {
		return c, httpx.Fail(http.StatusBadRequest, "missing_customer", "customer must name a customer id or code")
	}
	err := db.QueryRowContext(ctx, `SELECT id, code, name, currency, receivable_account_id, payment_terms_days
		FROM customers WHERE id = ?1 OR code = ?1 ORDER BY id = ?1 DESC LIMIT 1`, key).
		Scan(&c.ID, &c.Code, &c.Name, &c.Currency, &c.ReceivableAccountID, &c.PaymentTermsDays)
	if errors.Is(err, sql.ErrNoRows) {
		return c, httpx.Fail(http.StatusNotFound, "unknown_customer", "there is no customer with id or code "+key)
	}
	return c, err
}
