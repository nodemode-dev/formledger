package purchaseflow

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/nodemode-ai/formledger/internal/store"
)

func setting(ctx context.Context, q store.Querier, key, fallback string) (string, error) {
	var v string
	err := q.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && strings.TrimSpace(v) == "") {
		return fallback, nil
	}
	return strings.TrimSpace(v), err
}

func settingOn(ctx context.Context, q store.Querier, key string) (bool, error) {
	v, err := setting(ctx, q, key, "false")
	if err != nil {
		return false, err
	}
	on, _ := strconv.ParseBool(v)
	return on, nil
}

func grniAccount(ctx context.Context, q store.Querier) (string, error) {
	code, err := setting(ctx, q, GRNISetting, GRNIDefault)
	if err != nil {
		return "", err
	}
	var id, typ string
	var group, active int64
	err = q.QueryRowContext(ctx, `SELECT id, type, is_group, active FROM accounts WHERE code = ?`, code).Scan(&id, &typ, &group, &active)
	if errors.Is(err, sql.ErrNoRows) {
		return "", refuse(CodeNoGRNIAccount, fmt.Sprintf(
			"there is no account %s for goods received not invoiced; create a liability account with code %s named \"Goods received not invoiced\" in the chart of accounts, or choose an existing one in Preferences, Company (setting %s)",
			code, code, GRNISetting))
	}
	if err != nil {
		return "", err
	}
	if typ != "liability" || group != 0 {
		return "", refuse(CodeNoGRNIAccount, fmt.Sprintf("account %s named by %s must be a liability account that is not a group", code, GRNISetting))
	}
	return id, nil
}
