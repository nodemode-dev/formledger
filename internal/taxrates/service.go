package taxrates

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/nodemode-ai/formledger/internal/coa"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/ids"
	"github.com/nodemode-ai/formledger/internal/money"
	"github.com/nodemode-ai/formledger/internal/store"
)

type TaxRate struct {
	ID             string `json:"id"`
	Code           string `json:"code"`
	Name           string `json:"name"`
	RateBP         int64  `json:"rateBp"`
	PayableID      string `json:"payableAccountId"`
	PayableAccount string `json:"payableAccount"`
	Active         bool   `json:"active"`
	CreatedAt      int64  `json:"createdAt"`
	UpdatedAt      int64  `json:"updatedAt"`
}

type NewTaxRate struct {
	Code           string          `json:"code"`
	Name           string          `json:"name"`
	RateBP         json.RawMessage `json:"rateBp"`
	PayableAccount string          `json:"payableAccount"`
}

type Patch struct {
	Name   *string         `json:"name,omitempty"`
	Active *bool           `json:"active,omitempty"`
	RateBP json.RawMessage `json:"rateBp,omitempty"`
}

type Service struct {
	st  *store.Store
	coa *coa.Service
}

func New(st *store.Store) *Service { return &Service{st: st, coa: coa.New(st)} }

func invalid(code, message string) *httpx.APIError {
	return httpx.Fail(http.StatusUnprocessableEntity, code, message)
}

func notFound(what string) *httpx.APIError {
	return httpx.Fail(http.StatusNotFound, "tax_rate_not_found", "no tax rate "+what)
}

func (s *Service) reader(q store.Querier) store.Querier {
	if q == nil {
		return s.st.R
	}
	return q
}

func cleanCode(code string) (string, error) {
	code = strings.TrimSpace(code)
	if code == "" || len(code) > 20 {
		return "", invalid("bad_code", "code must be 1 to 20 characters")
	}
	for _, c := range code {
		if !(c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c == '.' || c == '-' || c == '_') {
			return "", invalid("bad_code", "code may hold only letters, digits, dots, hyphens and underscores")
		}
	}
	return code, nil
}

func cleanName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 120 {
		return "", invalid("bad_name", "name must be 1 to 120 characters")
	}
	return name, nil
}

func parseRate(raw json.RawMessage) (int64, error) {
	n, err := money.MinorFromJSON(raw)
	if err != nil {
		return 0, invalid("bad_rate", "rateBp must be a JSON integer of basis points, 0 to 10000 (725 is 7.25%)")
	}
	if n < 0 || n > MaxRateBP {
		return 0, invalid("bad_rate", "rateBp must be 0 to 10000 basis points")
	}
	return n, nil
}

func (s *Service) payable(ctx context.Context, q store.Querier, code string) (coa.Account, error) {
	if strings.TrimSpace(code) == "" {
		return coa.Account{}, invalid("bad_payable_account", "give payableAccount, the code of a liability account")
	}
	a, err := s.coa.Resolve(ctx, q, code)
	if err != nil {
		return a, err
	}
	if a.Type != coa.Liability {
		return a, invalid("bad_payable_account", "account "+a.Code+" is "+a.Type+"; tax payable must be a liability account")
	}
	if a.IsGroup {
		return a, invalid("bad_payable_account", "account "+a.Code+" is a group; choose an account inside it")
	}
	return a, nil
}

const selectRate = `SELECT t.id, t.code, t.name, t.rate_bp, t.payable_account_id, a.code, t.active, t.created_at, t.updated_at
	FROM tax_rates t JOIN accounts a ON a.id = t.payable_account_id`

type scanner interface {
	Scan(dest ...any) error
}

func scan(row scanner) (TaxRate, error) {
	var t TaxRate
	var active int
	err := row.Scan(&t.ID, &t.Code, &t.Name, &t.RateBP, &t.PayableID, &t.PayableAccount, &active, &t.CreatedAt, &t.UpdatedAt)
	t.Active = active == 1
	return t, err
}

func (s *Service) Get(ctx context.Context, q store.Querier, id string) (TaxRate, error) {
	t, err := scan(s.reader(q).QueryRowContext(ctx, selectRate+` WHERE t.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return t, notFound("with id " + id)
	}
	return t, err
}

func (s *Service) ByCode(ctx context.Context, q store.Querier, code string) (TaxRate, error) {
	t, err := scan(s.reader(q).QueryRowContext(ctx, selectRate+` WHERE t.code = ?`, code))
	if errors.Is(err, sql.ErrNoRows) {
		return t, notFound("with code " + code)
	}
	return t, err
}

func (s *Service) Resolve(ctx context.Context, q store.Querier, code string) (TaxRate, error) {
	t, err := s.ByCode(ctx, q, code)
	var api *httpx.APIError
	if errors.As(err, &api) && api.Status == http.StatusNotFound {
		return t, invalid("unknown_tax_rate", "no tax rate with code "+code)
	}
	if err == nil && !t.Active {
		return t, invalid("inactive_tax_rate", "tax rate "+code+" is inactive")
	}
	return t, err
}

func (s *Service) List(ctx context.Context, q store.Querier) ([]TaxRate, error) {
	rows, err := s.reader(q).QueryContext(ctx, selectRate+` ORDER BY t.code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []TaxRate{}
	for rows.Next() {
		t, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Service) Create(ctx context.Context, q store.Querier, in NewTaxRate) (TaxRate, error) {
	code, err := cleanCode(in.Code)
	if err != nil {
		return TaxRate{}, err
	}
	name, err := cleanName(in.Name)
	if err != nil {
		return TaxRate{}, err
	}
	rate, err := parseRate(in.RateBP)
	if err != nil {
		return TaxRate{}, err
	}
	acct, err := s.payable(ctx, q, in.PayableAccount)
	if err != nil {
		return TaxRate{}, err
	}
	if _, err := s.ByCode(ctx, q, code); err == nil {
		return TaxRate{}, httpx.Fail(http.StatusConflict, "code_taken", "a tax rate with code "+code+" already exists")
	}
	id, now := ids.New(), store.NowMS()
	_, err = q.ExecContext(ctx, `INSERT INTO tax_rates (id, code, name, rate_bp, payable_account_id, active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, 1, ?, ?)`, id, code, name, rate, acct.ID, now, now)
	if err != nil {
		return TaxRate{}, err
	}
	return s.Get(ctx, q, id)
}

func (s *Service) inUse(ctx context.Context, q store.Querier, id string) (bool, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'sales_lines'`).Scan(&n)
	if err != nil || n == 0 {
		return false, err
	}
	err = q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM sales_lines WHERE tax_rate_id = ?)`, id).Scan(&n)
	return n == 1, err
}

func (s *Service) Update(ctx context.Context, q store.Querier, id string, p Patch) (before, after TaxRate, err error) {
	before, err = s.Get(ctx, q, id)
	if err != nil {
		return
	}
	if p.Name == nil && p.Active == nil && len(p.RateBP) == 0 {
		return before, before, invalid("empty_patch", "give name, active or rateBp")
	}
	name, active, rate := before.Name, before.Active, before.RateBP
	if p.Name != nil {
		if name, err = cleanName(*p.Name); err != nil {
			return
		}
	}
	if p.Active != nil {
		active = *p.Active
	}
	if len(p.RateBP) > 0 {
		if rate, err = parseRate(p.RateBP); err != nil {
			return
		}
		if rate != before.RateBP {
			used, uerr := s.inUse(ctx, q, id)
			if uerr != nil {
				return before, before, uerr
			}
			if used {
				return before, before, invalid("rate_in_use", "tax rate "+before.Code+" is on document lines; its rate cannot change, add a new tax rate instead")
			}
		}
	}
	_, err = q.ExecContext(ctx, `UPDATE tax_rates SET name = ?, active = ?, rate_bp = ?, updated_at = ? WHERE id = ?`,
		name, store.Bool(active), rate, store.NowMS(), id)
	if err != nil {
		return
	}
	after, err = s.Get(ctx, q, id)
	return
}
