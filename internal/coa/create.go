package coa

import (
	"context"
	"errors"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/ids"
	"github.com/nodemode-ai/formledger/internal/store"
)

type NewAccount struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Parent   string `json:"parent,omitempty"`
	IsGroup  bool   `json:"isGroup,omitempty"`
	IsCash   bool   `json:"isCash,omitempty"`
	Currency string `json:"currency,omitempty"`
}

func (s *Service) Create(ctx context.Context, q store.Querier, in NewAccount) (Account, error) {
	code, err := cleanCode(in.Code)
	if err != nil {
		return Account{}, err
	}
	name, err := cleanName(in.Name)
	if err != nil {
		return Account{}, err
	}
	if !ValidType(in.Type) {
		return Account{}, invalid("bad_type", "type must be one of asset, liability, equity, income, expense")
	}
	if err := checkCash(in.IsCash, in.Type, in.IsGroup); err != nil {
		return Account{}, err
	}
	cur, err := cleanCurrency(in.Currency)
	if err != nil {
		return Account{}, err
	}
	var parentID any
	if in.Parent != "" {
		p, err := s.ByCode(ctx, q, in.Parent)
		var api *httpx.APIError
		if errors.As(err, &api) && api.Status == http.StatusNotFound {
			return Account{}, invalid("bad_parent", "no parent account with code "+in.Parent)
		}
		if err != nil {
			return Account{}, err
		}
		if !p.IsGroup {
			return Account{}, invalid("bad_parent", "parent "+p.Code+" is not a group")
		}
		if p.Type != in.Type {
			return Account{}, invalid("bad_parent", "parent "+p.Code+" is "+p.Type+", not "+in.Type)
		}
		parentID = p.ID
	}
	if _, err := s.ByCode(ctx, q, code); err == nil {
		return Account{}, httpx.Fail(http.StatusConflict, "code_taken", "an account with code "+code+" already exists")
	}
	id, now := ids.New(), store.NowMS()
	_, err = q.ExecContext(ctx, `INSERT INTO accounts (id, code, name, type, parent_id, is_group, is_cash, currency, active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?)`, id, code, name, in.Type, parentID, store.Bool(in.IsGroup), store.Bool(in.IsCash), cur, now, now)
	if err != nil {
		return Account{}, err
	}
	return s.Get(ctx, q, id)
}
