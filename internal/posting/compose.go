package posting

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/ids"
	"github.com/nodemode-ai/formledger/internal/money"
	"github.com/nodemode-ai/formledger/internal/store"
)

type NewLine struct {
	AccountID string
	Debit     int64
	Credit    int64
	Memo      string
}

type NewEntry struct {
	Date     string
	Memo     string
	Currency string
	Lines    []NewLine
}

func PostNew(ctx context.Context, tx *sql.Tx, in NewEntry, a Actor) (*Entry, error) {
	if !ValidDate(in.Date) {
		return nil, httpx.Fail(http.StatusBadRequest, "bad_date", "date must be a calendar date written YYYY-MM-DD")
	}
	if in.Currency == "" {
		in.Currency = money.DefaultCurrency
	}
	id := ids.New()
	if _, err := tx.ExecContext(ctx, `INSERT INTO journal_entries (id, entry_date, memo, currency, status, created_by, created_at)
		VALUES (?, ?, ?, ?, 'draft', ?, ?)`, id, in.Date, in.Memo, in.Currency, a.Who.ID, store.NowMS()); err != nil {
		return nil, err
	}
	for i, l := range in.Lines {
		if _, err := tx.ExecContext(ctx, `INSERT INTO journal_lines (id, entry_id, line_no, account_id, debit, credit, memo)
			VALUES (?, ?, ?, ?, ?, ?, ?)`, ids.New(), id, i+1, l.AccountID, l.Debit, l.Credit, l.Memo); err != nil {
			return nil, err
		}
	}
	e, err := loadEntry(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if err := postInTx(ctx, tx, e, a); err != nil {
		return nil, err
	}
	return loadEntry(ctx, tx, id)
}

func ReverseIn(ctx context.Context, tx *sql.Tx, entryID string, a Actor, date, memo string) (*Entry, error) {
	if date == "" {
		date = Today()
	}
	if !ValidDate(date) {
		return nil, httpx.Fail(http.StatusBadRequest, "bad_date", "date must be a calendar date written YYYY-MM-DD")
	}
	e, err := loadEntry(ctx, tx, entryID)
	if err != nil {
		return nil, err
	}
	if err := checkCancellable(e); err != nil {
		return nil, err
	}
	if err := checkOriginalPeriodOpen(ctx, tx, e); err != nil {
		return nil, err
	}
	revID, err := writeReversal(ctx, tx, e, a, date, memo)
	if err != nil {
		return nil, err
	}
	r, err := loadEntry(ctx, tx, revID)
	if err != nil {
		return nil, err
	}
	if err := postInTx(ctx, tx, r, a); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE journal_entries SET status = 'cancelled', reversed_by_id = ?
		WHERE id = ? AND status = 'posted'`, revID, entryID); err != nil {
		return nil, err
	}
	return loadEntry(ctx, tx, revID)
}
