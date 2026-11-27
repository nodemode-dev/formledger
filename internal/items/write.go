package items

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/ids"
	"github.com/nodemode-ai/formledger/internal/money"
	"github.com/nodemode-ai/formledger/internal/store"
)

type NewItem struct {
	Code          string          `json:"code"`
	Name          string          `json:"name"`
	Description   string          `json:"description,omitempty"`
	Unit          string          `json:"unit,omitempty"`
	SalePrice     json.RawMessage `json:"salePrice,omitempty"`
	Currency      string          `json:"currency,omitempty"`
	IncomeAccount string          `json:"incomeAccount,omitempty"`
	TaxRate       string          `json:"taxRate,omitempty"`
}

type Patch struct {
	Name          *string         `json:"name,omitempty"`
	Description   *string         `json:"description,omitempty"`
	Unit          *string         `json:"unit,omitempty"`
	SalePrice     json.RawMessage `json:"salePrice,omitempty"`
	IncomeAccount *string         `json:"incomeAccount,omitempty"`
	TaxRate       *string         `json:"taxRate,omitempty"`
	Active        *bool           `json:"active,omitempty"`
}

func cleanCurrency(c string) (string, error) {
	c = strings.ToUpper(strings.TrimSpace(c))
	if c == "" {
		return money.DefaultCurrency, nil
	}
	if _, ok := money.Exponent(c); !ok {
		return "", invalid("bad_currency", "unknown currency "+c)
	}
	return c, nil
}

func cleanUnit(u string) (string, error) {
	if strings.TrimSpace(u) == "" {
		return "each", nil
	}
	return cleanText("unit", u, 1, 20)
}

func (s *Service) Create(ctx context.Context, q store.Querier, in NewItem) (Item, error) {
	code, err := cleanCode(in.Code)
	if err != nil {
		return Item{}, err
	}
	name, err := cleanText("name", in.Name, 1, 120)
	if err != nil {
		return Item{}, err
	}
	desc, err := cleanText("description", in.Description, 0, 2000)
	if err != nil {
		return Item{}, err
	}
	unit, err := cleanUnit(in.Unit)
	if err != nil {
		return Item{}, err
	}
	price, err := parsePrice(in.SalePrice)
	if err != nil {
		return Item{}, err
	}
	cur, err := cleanCurrency(in.Currency)
	if err != nil {
		return Item{}, err
	}
	acct, err := s.income(ctx, q, in.IncomeAccount, cur)
	if err != nil {
		return Item{}, err
	}
	taxID, err := s.taxRate(ctx, q, in.TaxRate)
	if err != nil {
		return Item{}, err
	}
	if _, err := s.ByCode(ctx, q, code); err == nil {
		return Item{}, httpx.Fail(http.StatusConflict, "code_taken", "an item with code "+code+" already exists")
	}
	id, now := ids.New(), store.NowMS()
	_, err = q.ExecContext(ctx, `INSERT INTO items (id, code, name, description, unit, sale_price, currency, income_account_id, tax_rate_id, active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?)`, id, code, name, desc, unit, price, cur, acct.ID, taxID, now, now)
	if err != nil {
		return Item{}, err
	}
	return s.Get(ctx, q, id)
}

func (p Patch) empty() bool {
	return p.Name == nil && p.Description == nil && p.Unit == nil && len(p.SalePrice) == 0 &&
		p.IncomeAccount == nil && p.TaxRate == nil && p.Active == nil
}

func (s *Service) Update(ctx context.Context, q store.Querier, id string, p Patch) (before, after Item, err error) {
	before, err = s.Get(ctx, q, id)
	if err != nil {
		return
	}
	if p.empty() {
		return before, before, invalid("empty_patch", "give name, description, unit, salePrice, incomeAccount, taxRate or active")
	}
	name, desc, unit, price, active := before.Name, before.Description, before.Unit, before.SalePrice, before.Active
	incomeID := before.IncomeAccountID
	var taxID any
	if before.TaxRateID != "" {
		taxID = before.TaxRateID
	}
	if p.Name != nil {
		if name, err = cleanText("name", *p.Name, 1, 120); err != nil {
			return
		}
	}
	if p.Description != nil {
		if desc, err = cleanText("description", *p.Description, 0, 2000); err != nil {
			return
		}
	}
	if p.Unit != nil {
		if unit, err = cleanUnit(*p.Unit); err != nil {
			return
		}
	}
	if len(p.SalePrice) > 0 {
		if price, err = parsePrice(p.SalePrice); err != nil {
			return
		}
	}
	if p.IncomeAccount != nil {
		if strings.TrimSpace(*p.IncomeAccount) == "" {
			return before, before, invalid("bad_income_account", "incomeAccount cannot be empty")
		}
		a, aerr := s.income(ctx, q, *p.IncomeAccount, before.Currency)
		if aerr != nil {
			return before, before, aerr
		}
		incomeID = a.ID
	}
	if p.TaxRate != nil {
		if taxID, err = s.taxRate(ctx, q, *p.TaxRate); err != nil {
			return
		}
	}
	if p.Active != nil {
		active = *p.Active
	}
	_, err = q.ExecContext(ctx, `UPDATE items SET name = ?, description = ?, unit = ?, sale_price = ?, income_account_id = ?,
		tax_rate_id = ?, active = ?, updated_at = ? WHERE id = ?`,
		name, desc, unit, price, incomeID, taxID, store.Bool(active), store.NowMS(), id)
	if err != nil {
		return
	}
	after, err = s.Get(ctx, q, id)
	return
}
