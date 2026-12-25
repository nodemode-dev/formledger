package posting

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/nodemode-ai/formledger/internal/store"
)

const ownerSQL = `
SELECT 'sales invoice', COALESCE(number, id) FROM sales_docs WHERE journal_entry_id = ?1 AND status = 'posted'
UNION ALL SELECT CASE kind WHEN 'receipt' THEN 'goods receipt' ELSE 'purchase invoice' END, COALESCE(number, id)
	FROM purchase_docs WHERE journal_entry_id = ?1 AND status = 'posted'
UNION ALL SELECT 'payment received', COALESCE(number, id) FROM payments WHERE journal_entry_id = ?1 AND status = 'posted'
UNION ALL SELECT 'payment made', COALESCE(number, id) FROM payments_made WHERE journal_entry_id = ?1 AND status = 'posted'
UNION ALL SELECT 'delivery note', COALESCE(number, id) FROM delivery_notes WHERE journal_entry_id = ?1 AND status = 'posted'
LIMIT 1`

func checkNoOwner(ctx context.Context, q store.Querier, entryID string) error {
	var kind, number string
	err := q.QueryRowContext(ctx, ownerSQL, entryID).Scan(&kind, &number)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return refuse("belongs_to_document", fmt.Sprintf("this entry was posted by %s %s; cancel %s and its entry is reversed with it", kind, number, number))
}

func ReversalOf(ctx context.Context, q store.Querier, entryID string) (*Entry, error) {
	e, err := loadEntry(ctx, q, entryID)
	if err != nil || e.ReversedByID == nil {
		return nil, err
	}
	return loadEntry(ctx, q, *e.ReversedByID)
}

func ReverseForDocument(ctx context.Context, tx *sql.Tx, entryID string, a Actor, date, memo string) (*Entry, error) {
	if r, err := ReversalOf(ctx, tx, entryID); err != nil || r != nil {
		return r, err
	}
	return ReverseIn(ctx, tx, entryID, a, date, memo)
}
