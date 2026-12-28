package posting

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/nodemode-ai/formledger/internal/series"
)

const JournalPrefix = "JE"

func nextNumber(ctx context.Context, tx *sql.Tx, prefix, fiscalYearID string) (string, error) {
	var start string
	if err := tx.QueryRowContext(ctx, `SELECT start_date FROM fiscal_years WHERE id = ?`, fiscalYearID).Scan(&start); err != nil {
		return "", fmt.Errorf("fiscal year %s: %w", fiscalYearID, err)
	}
	return series.InYear(ctx, tx, prefix, "", fiscalYearID, start)
}
