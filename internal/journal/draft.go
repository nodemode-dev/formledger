package journal

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/ids"
	"github.com/nodemode-ai/formledger/internal/store"
)

type line struct {
	accountID string
	debit     int64
	credit    int64
	memo      string
}

func checkMemo(s string) (string, error) {
	s = strings.TrimSpace(s)
	if len(s) > maxMemo {
		return "", bad("bad_memo", fmt.Sprintf("a memo is at most %d characters", maxMemo))
	}
	return s, nil
}

func resolveLines(ctx context.Context, q store.Querier, in []LineInput) ([]line, error) {
	if len(in) == 0 {
		return nil, bad("no_lines", "a draft needs at least one line")
	}
	if len(in) > maxLines {
		return nil, bad("too_many_lines", fmt.Sprintf("an entry has at most %d lines", maxLines))
	}
	out := make([]line, 0, len(in))
	for i, li := range in {
		n := fmt.Sprintf("line %d ", i+1)
		code := strings.TrimSpace(li.Account)
		if code == "" {
			return nil, bad("no_account", n+"needs an account code")
		}
		var l line
		err := q.QueryRowContext(ctx, "SELECT id FROM accounts WHERE code = ?", code).Scan(&l.accountID)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, httpx.Fail(http.StatusUnprocessableEntity, "unknown_account", n+"names account "+code+", which does not exist")
		}
		if err != nil {
			return nil, err
		}
		if l.debit, err = Amount(li.Debit, n+"debit"); err != nil {
			return nil, err
		}
		if l.credit, err = Amount(li.Credit, n+"credit"); err != nil {
			return nil, err
		}
		if l.debit > 0 && l.credit > 0 {
			return nil, bad("both_sides", n+"has both a debit and a credit; a line takes one side only")
		}
		if l.memo, err = checkMemo(li.Memo); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, nil
}

func writeLines(ctx context.Context, q store.Querier, entryID string, ls []line) error {
	for i, l := range ls {
		if _, err := q.ExecContext(ctx, `INSERT INTO journal_lines (id, entry_id, line_no, account_id, debit, credit, memo)
			VALUES (?, ?, ?, ?, ?, ?, ?)`, ids.New(), entryID, i+1, l.accountID, l.debit, l.credit, l.memo); err != nil {
			return err
		}
	}
	return nil
}

func Create(ctx context.Context, q store.Querier, in DraftInput, by string) (string, error) {
	if in.Date == nil || !ValidDate(*in.Date) {
		return "", bad("bad_date", "date must be a calendar date written YYYY-MM-DD")
	}
	cur := ""
	if in.Currency != nil {
		cur = *in.Currency
	}
	cur, err := Currency(cur)
	if err != nil {
		return "", err
	}
	memo := ""
	if in.Memo != nil {
		if memo, err = checkMemo(*in.Memo); err != nil {
			return "", err
		}
	}
	var ls []LineInput
	if in.Lines != nil {
		ls = *in.Lines
	}
	lines, err := resolveLines(ctx, q, ls)
	if err != nil {
		return "", err
	}
	id := ids.New()
	if _, err := q.ExecContext(ctx, `INSERT INTO journal_entries (id, entry_date, memo, currency, status, created_by, created_at)
		VALUES (?, ?, ?, ?, 'draft', ?, ?)`, id, *in.Date, memo, cur, by, store.NowMS()); err != nil {
		return "", err
	}
	return id, writeLines(ctx, q, id, lines)
}

func draftStatus(ctx context.Context, q store.Querier, id string) error {
	var status string
	err := q.QueryRowContext(ctx, "SELECT status FROM journal_entries WHERE id = ?", id).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return errNoEntry
	}
	if err != nil {
		return err
	}
	if status != Draft {
		return httpx.Fail(http.StatusConflict, "not_draft", "this entry is "+status+"; only a draft can be changed or deleted")
	}
	return nil
}

func Update(ctx context.Context, q store.Querier, id string, in DraftInput) error {
	if err := draftStatus(ctx, q, id); err != nil {
		return err
	}
	if in.Date != nil {
		if !ValidDate(*in.Date) {
			return bad("bad_date", "date must be a calendar date written YYYY-MM-DD")
		}
		if _, err := q.ExecContext(ctx, "UPDATE journal_entries SET entry_date = ? WHERE id = ?", *in.Date, id); err != nil {
			return err
		}
	}
	if in.Currency != nil {
		cur, err := Currency(*in.Currency)
		if err != nil {
			return err
		}
		if _, err := q.ExecContext(ctx, "UPDATE journal_entries SET currency = ? WHERE id = ?", cur, id); err != nil {
			return err
		}
	}
	if in.Memo != nil {
		memo, err := checkMemo(*in.Memo)
		if err != nil {
			return err
		}
		if _, err := q.ExecContext(ctx, "UPDATE journal_entries SET memo = ? WHERE id = ?", memo, id); err != nil {
			return err
		}
	}
	if in.Lines == nil {
		return nil
	}
	lines, err := resolveLines(ctx, q, *in.Lines)
	if err != nil {
		return err
	}
	if _, err := q.ExecContext(ctx, "DELETE FROM journal_lines WHERE entry_id = ?", id); err != nil {
		return err
	}
	return writeLines(ctx, q, id, lines)
}

func Delete(ctx context.Context, q store.Querier, id string) error {
	if err := draftStatus(ctx, q, id); err != nil {
		return err
	}
	if _, err := q.ExecContext(ctx, "DELETE FROM journal_lines WHERE entry_id = ?", id); err != nil {
		return err
	}
	_, err := q.ExecContext(ctx, "DELETE FROM journal_entries WHERE id = ? AND status = 'draft'", id)
	return err
}
