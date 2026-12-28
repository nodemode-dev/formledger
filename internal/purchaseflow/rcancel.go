package purchaseflow

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/nodemode-ai/formledger/internal/posting"
	"github.com/nodemode-ai/formledger/internal/stock"
	"github.com/nodemode-ai/formledger/internal/store"
)

type receiptMove struct {
	id, itemID, warehouseID string
	qty                     int64
}

func receiptMoves(ctx context.Context, q store.Querier, receiptID string) ([]receiptMove, error) {
	rows, err := q.QueryContext(ctx, `SELECT m.id, m.item_id, m.warehouse_id, m.qty_milli FROM stock_moves m
		WHERE m.source_kind = ? AND m.source_id = ? AND m.reverses_id IS NULL
		AND NOT EXISTS (SELECT 1 FROM stock_moves r WHERE r.reverses_id = m.id) ORDER BY m.seq`, SourceReceipt, receiptID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []receiptMove
	for rows.Next() {
		var m receiptMove
		if err := rows.Scan(&m.id, &m.itemID, &m.warehouseID, &m.qty); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func checkStockStays(ctx context.Context, q store.Querier, d *Doc, moves []receiptMove) error {
	allow, err := settingOn(ctx, q, AllowNegative)
	if err != nil || allow {
		return err
	}
	for _, m := range moves {
		var onHand int64
		err := q.QueryRowContext(ctx, `SELECT warehouse_qty_after FROM stock_moves WHERE item_id = ? AND warehouse_id = ?
			ORDER BY seq DESC LIMIT 1`, m.itemID, m.warehouseID).Scan(&onHand)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if onHand < m.qty {
			return refuse(CodeNegativeStock, fmt.Sprintf(
				"cancelling %s would take %d thousandths of item %s out of a warehouse that holds %d; stock received has already gone out",
				label(d), m.qty, m.itemID, onHand))
		}
	}
	return nil
}

func (s *Service) CancelReceipt(ctx context.Context, id, date, memo string, a Actor) (*Doc, error) {
	return s.run(ctx, a, "receipt.cancel", id, func(tx *sql.Tx) (*Doc, map[string]any, error) {
		d, err := loadHead(ctx, tx, id)
		if err != nil {
			return nil, nil, err
		}
		if err := checkReceipt(d); err != nil {
			return nil, nil, err
		}
		switch d.Status {
		case "cancelled":
			return nil, nil, refuse(CodeAlreadyCancelled, fmt.Sprintf("%s is already cancelled", label(d)))
		case "draft":
			return nil, nil, refuse(CodeNotPosted, fmt.Sprintf("%s is a draft; delete a draft instead of cancelling it", label(d)))
		}
		var done *posting.Entry
		if d.JournalEntryID != nil {
			if done, err = posting.ReversalOf(ctx, tx, *d.JournalEntryID); err != nil {
				return nil, nil, err
			}
		}
		var when string
		if done != nil {
			when = max(done.Date, d.Date)
		} else if when, err = posting.ReversalDate(date, d.Date); err != nil {
			return nil, nil, err
		}
		moves, err := receiptMoves(ctx, tx, d.ID)
		if err != nil {
			return nil, nil, err
		}
		if err := checkStockStays(ctx, tx, d, moves); err != nil {
			return nil, nil, err
		}
		for _, m := range moves {
			if _, err := stock.ReverseIn(ctx, tx, m.id, a.Who.ID, when); err != nil {
				return nil, nil, err
			}
		}
		detail := map[string]any{"number": label(d), "movesReversed": len(moves)}
		if d.JournalEntryID != nil {
			if memo == "" {
				memo = "Cancellation of goods receipt " + label(d)
			}
			rev, err := posting.ReverseForDocument(ctx, tx, *d.JournalEntryID, a, when, memo)
			if err != nil {
				return nil, nil, err
			}
			detail["reversalId"] = rev.ID
			detail["reversalNumber"] = rev.Number
		}
		if _, err := tx.ExecContext(ctx, `UPDATE purchase_docs SET status = 'cancelled', cancelled_by = ?, cancelled_at = ?
			WHERE id = ? AND status = 'posted'`, a.Who.ID, store.NowMS(), d.ID); err != nil {
			return nil, nil, err
		}
		out, err := loadDoc(ctx, tx, id)
		return out, detail, err
	})
}
