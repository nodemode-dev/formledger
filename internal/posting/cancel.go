package posting

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"github.com/nodemode-ai/formledger/internal/audit"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/ids"
	"github.com/nodemode-ai/formledger/internal/store"
)

const dateLayout = "2006-01-02"

func Today() string {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		loc = time.Local
	}
	return time.Now().In(loc).Format(dateLayout)
}

func ValidDate(s string) bool {
	t, err := time.Parse(dateLayout, s)
	return err == nil && t.Format(dateLayout) == s
}

func checkCancellable(e *Entry) error {
	switch {
	case e.Status == "cancelled" || e.ReversedByID != nil:
		return refuse("already_cancelled", fmt.Sprintf("entry %s is already cancelled", e.ID))
	case e.Status != "posted":
		return refuse("not_posted", fmt.Sprintf("entry %s is %s; only a posted entry can be cancelled", e.ID, e.Status))
	case e.ReversesID != nil:
		return refuse("is_reversal", fmt.Sprintf("entry %s is itself a reversal and cannot be cancelled", e.ID))
	}
	return nil
}

func checkOriginalPeriodOpen(ctx context.Context, q store.Querier, e *Entry) error {
	if e.PeriodID == nil {
		return nil
	}
	p, err := periodByID(ctx, q, *e.PeriodID)
	if err != nil {
		return err
	}
	return checkPeriodOpen(p)
}

func writeReversal(ctx context.Context, tx *sql.Tx, e *Entry, a Actor, date, memo string) (string, error) {
	id := ids.New()
	if memo == "" {
		memo = "Reversal of " + *e.Number
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO journal_entries (id, entry_date, memo, currency, status, reverses_id, created_by, created_at)
		VALUES (?, ?, ?, ?, 'draft', ?, ?, ?)`, id, date, memo, e.Currency, e.ID, a.Who.ID, store.NowMS()); err != nil {
		return "", err
	}
	for _, l := range e.Lines {
		if _, err := tx.ExecContext(ctx, `INSERT INTO journal_lines (id, entry_id, line_no, account_id, debit, credit, memo)
			VALUES (?, ?, ?, ?, ?, ?, ?)`, ids.New(), id, l.LineNo, l.AccountID, l.Credit, l.Debit, l.Memo); err != nil {
			return "", err
		}
	}
	return id, nil
}

func (s *Service) Cancel(ctx context.Context, entryID string, a Actor, date, memo string) (*Entry, *Entry, error) {
	if date == "" {
		date = Today()
	}
	if !ValidDate(date) {
		return nil, nil, httpx.Fail(http.StatusBadRequest, "bad_date", "date must be a calendar date written YYYY-MM-DD")
	}
	var orig, rev *Entry
	err := s.st.Tx(ctx, func(tx *sql.Tx) error {
		e, err := loadEntry(ctx, tx, entryID)
		if err != nil {
			return err
		}
		if err := checkCancellable(e); err != nil {
			return err
		}
		if err := checkOriginalPeriodOpen(ctx, tx, e); err != nil {
			return err
		}
		revID, err := writeReversal(ctx, tx, e, a, date, memo)
		if err != nil {
			return err
		}
		r, err := loadEntry(ctx, tx, revID)
		if err != nil {
			return err
		}
		if err := postInTx(ctx, tx, r, a); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE journal_entries SET status = 'cancelled', reversed_by_id = ?
			WHERE id = ? AND status = 'posted'`, revID, entryID); err != nil {
			return err
		}
		if orig, err = loadEntry(ctx, tx, entryID); err != nil {
			return err
		}
		if rev, err = loadEntry(ctx, tx, revID); err != nil {
			return err
		}
		return s.record(ctx, tx, a, "journal.cancel", entryID, audit.OK, map[string]any{
			"number": *orig.Number, "reversalId": revID, "reversalNumber": *rev.Number,
		})
	})
	if err != nil {
		return nil, nil, s.refused(ctx, a, "journal.cancel", entryID, err)
	}
	return orig, rev, nil
}
