package posting

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/store"
)

type Line struct {
	ID        string `json:"id"`
	LineNo    int64  `json:"lineNo"`
	AccountID string `json:"accountId"`
	Debit     int64  `json:"debit"`
	Credit    int64  `json:"credit"`
	Memo      string `json:"memo"`
}

type Entry struct {
	ID           string  `json:"id"`
	Number       *string `json:"number"`
	Date         string  `json:"date"`
	PeriodID     *string `json:"periodId"`
	Memo         string  `json:"memo"`
	Currency     string  `json:"currency"`
	Status       string  `json:"status"`
	ReversesID   *string `json:"reversesId"`
	ReversedByID *string `json:"reversedById"`
	CreatedBy    string  `json:"createdBy"`
	CreatedAt    int64   `json:"createdAt"`
	PostedBy     *string `json:"postedBy"`
	PostedAt     *int64  `json:"postedAt"`
	Lines        []Line  `json:"lines"`
}

type Period struct {
	ID           string
	FiscalYearID string
	Name         string
	Status       string
}

func loadEntry(ctx context.Context, q store.Querier, id string) (*Entry, error) {
	e := &Entry{}
	err := q.QueryRowContext(ctx, `SELECT id, number, entry_date, period_id, memo, currency, status, reverses_id, reversed_by_id,
		created_by, created_at, posted_by, posted_at FROM journal_entries WHERE id = ?`, id).Scan(
		&e.ID, &e.Number, &e.Date, &e.PeriodID, &e.Memo, &e.Currency, &e.Status, &e.ReversesID, &e.ReversedByID,
		&e.CreatedBy, &e.CreatedAt, &e.PostedBy, &e.PostedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, httpx.Fail(http.StatusNotFound, "entry_not_found", "no journal entry with id "+id)
	}
	if err != nil {
		return nil, err
	}
	rows, err := q.QueryContext(ctx, `SELECT id, line_no, account_id, debit, credit, memo FROM journal_lines
		WHERE entry_id = ? ORDER BY line_no`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	e.Lines = []Line{}
	for rows.Next() {
		var l Line
		if err := rows.Scan(&l.ID, &l.LineNo, &l.AccountID, &l.Debit, &l.Credit, &l.Memo); err != nil {
			return nil, err
		}
		e.Lines = append(e.Lines, l)
	}
	return e, rows.Err()
}

func periodFor(ctx context.Context, q store.Querier, date string) (*Period, error) {
	p := &Period{}
	err := q.QueryRowContext(ctx, `SELECT id, fiscal_year_id, name, status FROM periods
		WHERE start_date <= ? AND end_date >= ? ORDER BY start_date LIMIT 1`, date, date).Scan(
		&p.ID, &p.FiscalYearID, &p.Name, &p.Status)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return p, err
}

func periodByID(ctx context.Context, q store.Querier, id string) (*Period, error) {
	p := &Period{}
	err := q.QueryRowContext(ctx, `SELECT id, fiscal_year_id, name, status FROM periods WHERE id = ?`, id).Scan(
		&p.ID, &p.FiscalYearID, &p.Name, &p.Status)
	return p, err
}
