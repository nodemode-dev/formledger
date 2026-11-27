package items

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/store"
)

const selectItem = `SELECT i.id, i.code, i.name, i.description, i.unit, i.sale_price, i.currency,
	i.income_account_id, a.code, COALESCE(i.tax_rate_id, ''), COALESCE(t.code, ''), i.active, i.created_at, i.updated_at
	FROM items i JOIN accounts a ON a.id = i.income_account_id LEFT JOIN tax_rates t ON t.id = i.tax_rate_id`

type scanner interface {
	Scan(dest ...any) error
}

func scan(row scanner) (Item, error) {
	var it Item
	var active int
	err := row.Scan(&it.ID, &it.Code, &it.Name, &it.Description, &it.Unit, &it.SalePrice, &it.Currency,
		&it.IncomeAccountID, &it.IncomeAccount, &it.TaxRateID, &it.TaxRate, &active, &it.CreatedAt, &it.UpdatedAt)
	it.Active = active == 1
	return it, err
}

func notFound(what string) *httpx.APIError {
	return httpx.Fail(http.StatusNotFound, "item_not_found", "no item "+what)
}

func (s *Service) Get(ctx context.Context, q store.Querier, id string) (Item, error) {
	it, err := scan(s.reader(q).QueryRowContext(ctx, selectItem+` WHERE i.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return it, notFound("with id " + id)
	}
	return it, err
}

func (s *Service) ByCode(ctx context.Context, q store.Querier, code string) (Item, error) {
	it, err := scan(s.reader(q).QueryRowContext(ctx, selectItem+` WHERE i.code = ?`, code))
	if errors.Is(err, sql.ErrNoRows) {
		return it, notFound("with code " + code)
	}
	return it, err
}

func (s *Service) Resolve(ctx context.Context, q store.Querier, code string) (Item, error) {
	it, err := s.ByCode(ctx, q, code)
	var api *httpx.APIError
	if errors.As(err, &api) && api.Status == http.StatusNotFound {
		return it, httpx.Fail(http.StatusUnprocessableEntity, "unknown_item", "no item with code "+code)
	}
	if err == nil && !it.Active {
		return it, httpx.Fail(http.StatusUnprocessableEntity, "inactive_item", "item "+code+" is inactive")
	}
	return it, err
}

type Filter struct {
	Q      string
	Active *bool
	Limit  int
	Cursor string
}

func (s *Service) List(ctx context.Context, f Filter) ([]Item, string, error) {
	c, err := httpx.DecodeCursor(f.Cursor)
	if err != nil {
		return nil, "", err
	}
	if f.Limit <= 0 || f.Limit > 200 {
		f.Limit = 50
	}
	where, args := []string{"1 = 1"}, []any{}
	if q := strings.TrimSpace(f.Q); q != "" {
		like := "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(strings.ToLower(q)) + "%"
		where = append(where, `(lower(i.code) LIKE ? ESCAPE '\' OR lower(i.name) LIKE ? ESCAPE '\')`)
		args = append(args, like, like)
	}
	if f.Active != nil {
		where = append(where, "i.active = ?")
		args = append(args, store.Bool(*f.Active))
	}
	args = append(args, f.Limit+1, c.Offset)
	rows, err := s.st.R.QueryContext(ctx, selectItem+` WHERE `+strings.Join(where, " AND ")+` ORDER BY i.code LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	out := []Item{}
	for rows.Next() {
		it, err := scan(rows)
		if err != nil {
			return nil, "", err
		}
		out = append(out, it)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	next := ""
	if len(out) > f.Limit {
		out = out[:f.Limit]
		next = httpx.EncodeCursor(httpx.Cursor{Offset: c.Offset + f.Limit})
	}
	return out, next, nil
}
