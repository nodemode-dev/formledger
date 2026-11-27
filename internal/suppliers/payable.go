package suppliers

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

func checkPayable(a account, currency string) error {
	switch {
	case a.Type != "liability":
		return invalid("bad_payable", "account "+a.Code+" is "+a.Type+"; a payable account must be a liability account")
	case a.Group:
		return invalid("bad_payable", "account "+a.Code+" is a group; choose an account inside it")
	case !a.Active:
		return invalid("bad_payable", "account "+a.Code+" is inactive")
	case a.Currency != currency:
		return invalid("bad_payable", "account "+a.Code+" is in "+a.Currency+", the supplier in "+currency)
	}
	return nil
}

func (s *Service) payable(ctx context.Context, q store.Querier, code, currency string) (account, error) {
	if strings.TrimSpace(code) != "" {
		a, err := s.accountByCode(ctx, q, code)
		if err != nil {
			return a, err
		}
		return a, checkPayable(a, currency)
	}
	var found string
	err := s.reader(q).QueryRowContext(ctx, `SELECT code FROM accounts
		WHERE type = 'liability' AND is_group = 0 AND active = 1 AND currency = ?1
			AND (code = ?2 OR LOWER(name) LIKE '%accounts payable%')
		ORDER BY code = ?2 DESC, code LIMIT 1`, currency, defaultPayableCode).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return account{}, invalid("payable_required", "no default payable account in "+currency+"; give one by code")
	}
	if err != nil {
		return account{}, err
	}
	return s.accountByCode(ctx, q, found)
}
