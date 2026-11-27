package posting

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/nodemode-ai/formledger/internal/store"
)

type account struct {
	id, code, currency string
	active, group      bool
}

func loadAccount(ctx context.Context, q store.Querier, id string) (*account, error) {
	a := &account{}
	var active, group int64
	err := q.QueryRowContext(ctx, `SELECT id, code, currency, active, is_group FROM accounts WHERE id = ?`, id).Scan(
		&a.id, &a.code, &a.currency, &active, &group)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	a.active, a.group = active != 0, group != 0
	return a, err
}

func checkAccountExists(l Line, a *account) error {
	if a == nil {
		return refuse("account_missing", fmt.Sprintf("line %d names an account that does not exist", l.LineNo))
	}
	return nil
}

func checkAccountActive(l Line, a *account) error {
	if !a.active {
		return refuse("account_inactive", fmt.Sprintf("line %d: account %s is inactive", l.LineNo, a.code))
	}
	return nil
}

func checkAccountNotGroup(l Line, a *account) error {
	if a.group {
		return refuse("account_is_group", fmt.Sprintf("line %d: account %s is a group and takes no postings", l.LineNo, a.code))
	}
	return nil
}

func checkAccountCurrency(l Line, a *account, currency string) error {
	if a.currency != currency {
		return refuse("currency_mismatch", fmt.Sprintf("line %d: account %s is in %s but the entry is in %s", l.LineNo, a.code, a.currency, currency))
	}
	return nil
}

func checkAccounts(ctx context.Context, q store.Querier, e *Entry) error {
	for _, l := range e.Lines {
		a, err := loadAccount(ctx, q, l.AccountID)
		if err != nil {
			return err
		}
		if err := checkAccountExists(l, a); err != nil {
			return err
		}
		if err := checkAccountActive(l, a); err != nil {
			return err
		}
		if err := checkAccountNotGroup(l, a); err != nil {
			return err
		}
		if err := checkAccountCurrency(l, a, e.Currency); err != nil {
			return err
		}
	}
	return nil
}
