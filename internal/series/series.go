package series

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/ids"
	"github.com/nodemode-ai/formledger/internal/store"
)

const (
	Quote   = "SQ"
	Order   = "SO"
	Invoice = "SI"
	Payment = "PR"
)

func Next(ctx context.Context, tx *sql.Tx, prefix, label, date string) (string, error) {
	var yearID, start string
	err := tx.QueryRowContext(ctx, `SELECT id, start_date FROM fiscal_years WHERE start_date <= ? AND end_date >= ? ORDER BY start_date LIMIT 1`, date, date).Scan(&yearID, &start)
	if errors.Is(err, sql.ErrNoRows) {
		return "", &httpx.APIError{Status: http.StatusUnprocessableEntity, Code: "no_fiscal_year", Message: fmt.Sprintf("no fiscal year holds %s", date)}
	}
	if err != nil {
		return "", fmt.Errorf("fiscal year for %s: %w", date, err)
	}
	if label == "" {
		if len(start) < 4 {
			return "", fmt.Errorf("fiscal year %s: bad start date %q", yearID, start)
		}
		label = start[:4]
	}
	var n int64
	err = tx.QueryRowContext(ctx, `INSERT INTO number_series (id, prefix, fiscal_year_id, label, last_value, updated_at)
		VALUES (?, ?, ?, ?, 1, ?)
		ON CONFLICT (prefix, fiscal_year_id) DO UPDATE SET last_value = last_value + 1, updated_at = excluded.updated_at
		RETURNING last_value, label`, ids.New(), prefix, yearID, label, store.NowMS()).Scan(&n, &label)
	if err != nil {
		return "", fmt.Errorf("number series %s %s: %w", prefix, label, err)
	}
	return fmt.Sprintf("%s-%s-%06d", prefix, label, n), nil
}
