package customers

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/store"
)

const selectCustomer = `SELECT c.id, c.code, c.name, c.email, c.phone, c.address, c.tax_id, c.currency,
	c.receivable_account_id, COALESCE(a.code, ''), c.payment_terms_days, c.active, c.created_at, c.updated_at
	FROM customers c LEFT JOIN accounts a ON a.id = c.receivable_account_id`

type scanner interface {
	Scan(dest ...any) error
}

func scan(row scanner) (Customer, error) {
	var c Customer
	var active int
	err := row.Scan(&c.ID, &c.Code, &c.Name, &c.Email, &c.Phone, &c.Address, &c.TaxID, &c.Currency,
		&c.ReceivableID, &c.ReceivableCode, &c.PaymentTermsDays, &active, &c.CreatedAt, &c.UpdatedAt)
	c.Active = active == 1
	return c, err
}

func notFound(what string) *httpx.APIError {
	return httpx.Fail(http.StatusNotFound, "customer_not_found", "no customer "+what)
}

func (s *Service) reader(q store.Querier) store.Querier {
	if q == nil {
		return s.st.R
	}
	return q
}

func (s *Service) Get(ctx context.Context, q store.Querier, id string) (Customer, error) {
	c, err := scan(s.reader(q).QueryRowContext(ctx, selectCustomer+` WHERE c.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return c, notFound("with id " + id)
	}
	return c, err
}

func (s *Service) ByCode(ctx context.Context, q store.Querier, code string) (Customer, error) {
	c, err := scan(s.reader(q).QueryRowContext(ctx, selectCustomer+` WHERE c.code = ?`, code))
	if errors.Is(err, sql.ErrNoRows) {
		return c, notFound("with code " + code)
	}
	return c, err
}

func (s *Service) Resolve(ctx context.Context, q store.Querier, codeOrID string) (Customer, error) {
	c, err := s.ByCode(ctx, q, codeOrID)
	if err == nil {
		return c, nil
	}
	var api *httpx.APIError
	if !errors.As(err, &api) || api.Status != http.StatusNotFound {
		return c, err
	}
	c, err = s.Get(ctx, q, codeOrID)
	if errors.As(err, &api) && api.Status == http.StatusNotFound {
		return c, invalid("unknown_customer", "no customer with code or id "+codeOrID)
	}
	return c, err
}

type Filter struct {
	Q      string
	Active *bool
	Limit  int
	After  string
}

func ParseFilter(get func(string) string) (Filter, error) {
	f := Filter{Q: strings.TrimSpace(get("q")), Limit: 50}
	switch get("active") {
	case "":
	case "1", "true":
		t := true
		f.Active = &t
	case "0", "false":
		t := false
		f.Active = &t
	default:
		return f, httpx.Fail(http.StatusBadRequest, "bad_active", "active must be 1, 0, true or false")
	}
	if v := get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 200 {
			return f, httpx.Fail(http.StatusBadRequest, "bad_limit", "limit must be 1 to 200")
		}
		f.Limit = n
	}
	cur, err := httpx.DecodeCursor(get("cursor"))
	if err != nil {
		return f, err
	}
	f.After = cur.ID
	return f, nil
}

func likeEscape(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

func (s *Service) List(ctx context.Context, q store.Querier, f Filter) ([]Customer, string, error) {
	where := []string{"1 = 1"}
	var args []any
	if f.Q != "" {
		pat := "%" + likeEscape(f.Q) + "%"
		where = append(where, `(c.code LIKE ? ESCAPE '\' OR c.name LIKE ? ESCAPE '\')`)
		args = append(args, pat, pat)
	}
	if f.Active != nil {
		where = append(where, "c.active = ?")
		args = append(args, store.Bool(*f.Active))
	}
	if f.After != "" {
		where = append(where, "c.code > ?")
		args = append(args, f.After)
	}
	args = append(args, f.Limit+1)
	rows, err := s.reader(q).QueryContext(ctx, selectCustomer+" WHERE "+strings.Join(where, " AND ")+
		" ORDER BY c.code LIMIT ?", args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	out := []Customer{}
	for rows.Next() {
		c, err := scan(rows)
		if err != nil {
			return nil, "", err
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	next := ""
	if len(out) > f.Limit {
		out = out[:f.Limit]
		next = httpx.EncodeCursor(httpx.Cursor{ID: out[len(out)-1].Code})
	}
	return out, next, nil
}
