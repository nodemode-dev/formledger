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
		return "", &httpx.APIError{Status: http.StatusUnprocessableEntity, Code: "no_fiscal_year", Message: fmt.Sprintf("no fiscal year holds %s; add the year under Setup, Fiscal Years and Periods", date)}
	}
	if err != nil {
		return "", fmt.Errorf("fiscal year for %s: %w", date, err)
	}
	return InYear(ctx, tx, prefix, label, yearID, start)
}

func InYear(ctx context.Context, tx *sql.Tx, prefix, label, yearID, start string) (string, error) {
	if len(start) != len("2006-01-02") {
		return "", fmt.Errorf("fiscal year %s: bad start date %q", yearID, start)
	}
	var n int64
	err := tx.QueryRowContext(ctx, `UPDATE number_series SET last_value = last_value + 1, updated_at = ?
		WHERE prefix = ? AND fiscal_year_id = ? RETURNING last_value, label`, store.NowMS(), prefix, yearID).Scan(&n, &label)
	if errors.Is(err, sql.ErrNoRows) {
		if label == "" {
			if label, err = freeLabel(ctx, tx, prefix, start); err != nil {
				return "", err
			}
		}
		err = tx.QueryRowContext(ctx, `INSERT INTO number_series (id, prefix, fiscal_year_id, label, last_value, updated_at)
			VALUES (?, ?, ?, ?, 1, ?) RETURNING last_value`, ids.New(), prefix, yearID, label, store.NowMS()).Scan(&n)
	}
	if err != nil {
		return "", fmt.Errorf("number series %s %s: %w", prefix, label, err)
	}
	return fmt.Sprintf("%s-%s-%06d", prefix, label, n), nil
}

func freeLabel(ctx context.Context, tx *sql.Tx, prefix, start string) (string, error) {
	for _, label := range []string{start[:4], start[:7]} {
		var taken bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM number_series WHERE prefix = ? AND label = ?)
			OR EXISTS (SELECT 1 FROM fiscal_years WHERE start_date < ? AND substr(start_date, 1, ?) = ?)`,
			prefix, label, start, len(label), label).Scan(&taken); err != nil {
			return "", fmt.Errorf("number series %s %s: %w", prefix, label, err)
		}
		if !taken {
			return label, nil
		}
	}
	return start, nil
}
