package posting

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/nodemode-ai/formledger/internal/ids"
	"github.com/nodemode-ai/formledger/internal/store"
)

const JournalPrefix = "JE"

func nextNumber(ctx context.Context, tx *sql.Tx, prefix, fiscalYearID string) (string, error) {
	var start string
	if err := tx.QueryRowContext(ctx, `SELECT start_date FROM fiscal_years WHERE id = ?`, fiscalYearID).Scan(&start); err != nil {
		return "", fmt.Errorf("fiscal year %s: %w", fiscalYearID, err)
	}
	if len(start) < 4 {
		return "", fmt.Errorf("fiscal year %s: bad start date %q", fiscalYearID, start)
	}
	label := start[:4]
	var n int64
	err := tx.QueryRowContext(ctx, `INSERT INTO number_series (id, prefix, fiscal_year_id, label, last_value, updated_at)
		VALUES (?, ?, ?, ?, 1, ?)
		ON CONFLICT (prefix, fiscal_year_id) DO UPDATE SET last_value = last_value + 1, updated_at = excluded.updated_at
		RETURNING last_value, label`, ids.New(), prefix, fiscalYearID, label, store.NowMS()).Scan(&n, &label)
	if err != nil {
		return "", fmt.Errorf("number series %s %s: %w", prefix, label, err)
	}
	return fmt.Sprintf("%s-%s-%06d", prefix, label, n), nil
}
