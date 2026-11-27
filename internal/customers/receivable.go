package customers

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/nodemode-ai/formledger/internal/store"
)

type account struct {
	ID, Code, Type, Currency string
	Group, Active            bool
}

func (s *Service) accountByCode(ctx context.Context, q store.Querier, code string) (account, error) {
	var a account
	var group, active int
	err := s.reader(q).QueryRowContext(ctx, `SELECT id, code, type, currency, is_group, active FROM accounts WHERE code = ?`,
		strings.TrimSpace(code)).Scan(&a.ID, &a.Code, &a.Type, &a.Currency, &group, &active)
	if errors.Is(err, sql.ErrNoRows) {
		return a, invalid("unknown_account", "no account with code "+code)
	}
	a.Group, a.Active = group == 1, active == 1
	return a, err
}

func checkReceivable(a account, currency string) error {
	switch {
	case a.Type != "asset":
		return invalid("bad_receivable", "account "+a.Code+" is "+a.Type+"; a receivable account must be an asset account")
	case a.Group:
		return invalid("bad_receivable", "account "+a.Code+" is a group; choose an account inside it")
	case !a.Active:
		return invalid("bad_receivable", "account "+a.Code+" is inactive")
	case a.Currency != currency:
		return invalid("bad_receivable", "account "+a.Code+" is in "+a.Currency+", the customer in "+currency)
	}
	return nil
}

func (s *Service) receivable(ctx context.Context, q store.Querier, code, currency string) (account, error) {
	if strings.TrimSpace(code) != "" {
		a, err := s.accountByCode(ctx, q, code)
		if err != nil {
			return a, err
		}
		return a, checkReceivable(a, currency)
	}
	var found string
	err := s.reader(q).QueryRowContext(ctx, `SELECT code FROM accounts
		WHERE type = 'asset' AND is_group = 0 AND active = 1 AND currency = ? AND LOWER(name) LIKE '%receivable%'
		ORDER BY code LIMIT 1`, currency).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return account{}, invalid("receivable_required", "no default receivable account in "+currency+"; give one by code")
	}
	if err != nil {
		return account{}, err
	}
	return s.accountByCode(ctx, q, found)
}
