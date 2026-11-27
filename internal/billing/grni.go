package billing

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/nodemode-ai/formledger/internal/settings"
	"github.com/nodemode-ai/formledger/internal/store"
)

const (
	GRNISetting = "purchasing.grni_account"
	GRNIDefault = "2140"
)

func (s *Service) grniCode(ctx context.Context) (string, error) {
	set, err := settings.New(ctx, s.st, nil)
	if err != nil {
		return "", err
	}
	if code := strings.TrimSpace(set.Get(GRNISetting)); code != "" {
		return code, nil
	}
	return GRNIDefault, nil
}

func grniAccount(ctx context.Context, q store.Querier, code string) (string, error) {
	var id string
	err := q.QueryRowContext(ctx, `SELECT id FROM accounts WHERE code = ?`, code).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", refuse("grni_account_missing", fmt.Sprintf("the goods received not invoiced account %s (setting %s) is not in the chart of accounts; add it before posting an invoice for stocked goods", code, GRNISetting))
	}
	return id, err
}
