package delivery

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/audit"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/posting"
	"github.com/nodemode-ai/formledger/internal/stock"
	"github.com/nodemode-ai/formledger/internal/store"
)

func noteMoves(ctx context.Context, q store.Querier, noteID string) ([]string, error) {
	rows, err := q.QueryContext(ctx, `SELECT id FROM stock_moves WHERE source_kind = ? AND source_id = ? AND reverses_id IS NULL
		AND id NOT IN (SELECT reverses_id FROM stock_moves WHERE reverses_id IS NOT NULL) ORDER BY seq`, SourceKind, noteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func (s *Service) Cancel(ctx context.Context, noteID string, a posting.Actor, date, memo string) (*Note, *posting.Entry, error) {
	var out *Note
	var rev *posting.Entry
	err := s.st.Tx(ctx, func(tx *sql.Tx) error {
		n, err := loadNote(ctx, tx, noteID)
		if err != nil {
			return err
		}
		switch {
		case n.Status == "cancelled":
			return httpx.Fail(http.StatusConflict, "already_cancelled", fmt.Sprintf("delivery note %s is already cancelled", n.ID))
		case n.Status != "posted":
			return httpx.Fail(http.StatusConflict, "not_posted", fmt.Sprintf("delivery note %s is a draft; delete a draft instead of cancelling it", n.ID))
		case n.JournalEntryID == nil:
			return fmt.Errorf("delivery note %s is posted without a journal entry", n.ID)
		}
		done, err := posting.ReversalOf(ctx, tx, *n.JournalEntryID)
		if err != nil {
			return err
		}
		if done != nil {
			date = max(done.Date, n.Date)
		} else if date, err = posting.ReversalDate(date, n.Date); err != nil {
			return err
		}
		moves, err := noteMoves(ctx, tx, n.ID)
		if err != nil {
			return err
		}
		for _, id := range moves {
			if _, err := stock.ReverseIn(ctx, tx, id, a.Who.ID, date); err != nil {
				return err
			}
		}
		if memo == "" {
			memo = "Cancellation of delivery note " + *n.Number
		}
		if rev, err = posting.ReverseForDocument(ctx, tx, *n.JournalEntryID, a, date, memo); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE delivery_notes SET status = 'cancelled', cancelled_by = ?, cancelled_at = ?
			WHERE id = ? AND status = 'posted'`, a.Who.ID, store.NowMS(), n.ID); err != nil {
			return err
		}
		if out, err = loadNote(ctx, tx, n.ID); err != nil {
			return err
		}
		return s.record(ctx, tx, a, "delivery.cancel", n.ID, audit.OK, map[string]any{
			"number": *n.Number, "movesReversed": len(moves), "reversalId": rev.ID, "reversalNumber": *rev.Number,
		})
	})
	if err != nil {
		return nil, nil, s.refused(ctx, a, "delivery.cancel", noteID, err)
	}
	return out, rev, nil
}

func (s *Service) Delete(ctx context.Context, noteID string, a posting.Actor) error {
	err := s.st.Tx(ctx, func(tx *sql.Tx) error {
		n, err := loadNote(ctx, tx, noteID)
		if err != nil {
			return err
		}
		if n.Status != "draft" {
			return httpx.Fail(http.StatusConflict, "not_draft", fmt.Sprintf("delivery note %s is %s; only a draft can be deleted", n.ID, n.Status))
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM delivery_lines WHERE note_id = ?`, n.ID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM delivery_notes WHERE id = ? AND status = 'draft'`, n.ID); err != nil {
			return err
		}
		return s.record(ctx, tx, a, "delivery.delete", n.ID, audit.OK, map[string]any{"orderId": n.SalesOrderID})
	})
	if err != nil {
		return s.refused(ctx, a, "delivery.delete", noteID, err)
	}
	return nil
}
