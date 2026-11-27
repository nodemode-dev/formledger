package items

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/nodemode-ai/formledger/internal/coa"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/money"
	"github.com/nodemode-ai/formledger/internal/store"
	"github.com/nodemode-ai/formledger/internal/taxrates"
)

type Item struct {
	ID              string `json:"id"`
	Code            string `json:"code"`
	Name            string `json:"name"`
	Description     string `json:"description"`
	Unit            string `json:"unit"`
	SalePrice       int64  `json:"salePrice"`
	Currency        string `json:"currency"`
	IncomeAccountID string `json:"incomeAccountId"`
	IncomeAccount   string `json:"incomeAccount"`
	TaxRateID       string `json:"taxRateId"`
	TaxRate         string `json:"taxRate"`
	Active          bool   `json:"active"`
	CreatedAt       int64  `json:"createdAt"`
	UpdatedAt       int64  `json:"updatedAt"`
}

type Service struct {
	st  *store.Store
	coa *coa.Service
	tax *taxrates.Service
}

func New(st *store.Store) *Service {
	return &Service{st: st, coa: coa.New(st), tax: taxrates.New(st)}
}

func invalid(code, message string) *httpx.APIError {
	return httpx.Fail(http.StatusUnprocessableEntity, code, message)
}

func (s *Service) reader(q store.Querier) store.Querier {
	if q == nil {
		return s.st.R
	}
	return q
}

func cleanCode(code string) (string, error) {
	code = strings.TrimSpace(code)
	if code == "" || len(code) > 40 {
		return "", invalid("bad_code", "code must be 1 to 40 characters")
	}
	for _, c := range code {
		if !(c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c == '.' || c == '-' || c == '_') {
			return "", invalid("bad_code", "code may hold only letters, digits, dots, hyphens and underscores")
		}
	}
	return code, nil
}

func cleanText(field, s string, min, max int) (string, error) {
	s = strings.TrimSpace(s)
	if n := len([]rune(s)); n < min || n > max {
		if min == 0 {
			return "", invalid("bad_"+field, field+" must be at most "+itoa(max)+" characters")
		}
		return "", invalid("bad_"+field, field+" must be "+itoa(min)+" to "+itoa(max)+" characters")
	}
	return s, nil
}

func itoa(n int) string { return strconv.Itoa(n) }

func parsePrice(raw json.RawMessage) (int64, error) {
	if len(raw) == 0 {
		return 0, nil
	}
	n, err := money.MinorFromJSON(raw)
	if err != nil {
		return 0, invalid("bad_price", "salePrice must be a JSON integer of minor units (1999 is 19.99)")
	}
	if n < 0 {
		return 0, invalid("bad_price", "salePrice cannot be negative")
	}
	return n, nil
}

func (s *Service) income(ctx context.Context, q store.Querier, code, currency string) (coa.Account, error) {
	var a coa.Account
	var err error
	if strings.TrimSpace(code) == "" {
		a, err = s.DefaultIncome(ctx, q)
	} else {
		a, err = s.coa.Resolve(ctx, q, code)
	}
	if err != nil {
		return a, err
	}
	if a.Type != coa.Income {
		return a, invalid("bad_income_account", "account "+a.Code+" is "+a.Type+"; an item's income account must be an income account")
	}
	if a.IsGroup {
		return a, invalid("bad_income_account", "account "+a.Code+" is a group; choose an account inside it")
	}
	if !a.Active {
		return a, invalid("bad_income_account", "account "+a.Code+" is inactive")
	}
	if a.Currency != currency {
		return a, invalid("currency_mismatch", "account "+a.Code+" is in "+a.Currency+", the item is in "+currency)
	}
	return a, nil
}

func (s *Service) DefaultIncome(ctx context.Context, q store.Querier) (coa.Account, error) {
	var code string
	err := s.reader(q).QueryRowContext(ctx, `SELECT code FROM accounts
		WHERE type = 'income' AND is_group = 0 AND active = 1 ORDER BY code LIMIT 1`).Scan(&code)
	if errors.Is(err, sql.ErrNoRows) {
		return coa.Account{}, invalid("no_income_account", "no active income account to default to; give incomeAccount or load the starter chart")
	}
	if err != nil {
		return coa.Account{}, err
	}
	return s.coa.ByCode(ctx, q, code)
}

func (s *Service) taxRate(ctx context.Context, q store.Querier, code string) (any, error) {
	if strings.TrimSpace(code) == "" {
		return nil, nil
	}
	t, err := s.tax.Resolve(ctx, q, code)
	if err != nil {
		return nil, err
	}
	return t.ID, nil
}
