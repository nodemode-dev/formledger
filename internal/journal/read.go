package journal

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/store"
)

var errNoEntry = httpx.Fail(http.StatusNotFound, "not_found", "no journal entry has that id")

const entryCols = `e.id, COALESCE(e.number, ''), e.entry_date, COALESCE(e.period_id, ''), e.memo, e.currency, e.status,
	COALESCE(e.reverses_id, ''), COALESCE(e.reversed_by_id, ''), e.created_by, e.created_at,
	COALESCE(e.posted_by, ''), COALESCE(e.posted_at, 0),
	(SELECT COALESCE(SUM(debit), 0) FROM journal_lines WHERE entry_id = e.id),
	(SELECT COALESCE(SUM(credit), 0) FROM journal_lines WHERE entry_id = e.id),
	(SELECT COUNT(*) FROM journal_lines WHERE entry_id = e.id)`

type scanner interface{ Scan(dest ...any) error }

func scanEntry(row scanner) (Entry, error) {
	var e Entry
	err := row.Scan(&e.ID, &e.Number, &e.Date, &e.PeriodID, &e.Memo, &e.Currency, &e.Status,
		&e.ReversesID, &e.ReversedByID, &e.CreatedBy, &e.CreatedAt, &e.PostedBy, &e.PostedAt,
		&e.TotalDebit, &e.TotalCredit, &e.LineCount)
	return e, err
}

func Get(ctx context.Context, q store.Querier, id string) (Entry, error) {
	e, err := scanEntry(q.QueryRowContext(ctx, "SELECT "+entryCols+" FROM journal_entries e WHERE e.id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return e, errNoEntry
	}
	if err != nil {
		return e, err
	}
	rows, err := q.QueryContext(ctx, `SELECT l.id, l.line_no, l.account_id, a.code, l.debit, l.credit, l.memo
		FROM journal_lines l JOIN accounts a ON a.id = l.account_id
		WHERE l.entry_id = ? ORDER BY l.line_no`, id)
	if err != nil {
		return e, err
	}
	defer rows.Close()
	e.Lines = []Line{}
	for rows.Next() {
		var l Line
		if err := rows.Scan(&l.ID, &l.LineNo, &l.AccountID, &l.Account, &l.Debit, &l.Credit, &l.Memo); err != nil {
			return e, err
		}
		e.Lines = append(e.Lines, l)
	}
	return e, rows.Err()
}
