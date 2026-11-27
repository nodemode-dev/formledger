package paymentsmade

import (
	"context"

	"github.com/nodemode-ai/formledger/internal/store"
)

const allocCols = `x.id, x.payment_id, p.number, p.status, x.invoice_id, d.number, x.amount, x.created_at`

const allocFrom = ` FROM payment_made_allocations x JOIN payments_made p ON p.id = x.payment_id JOIN purchase_docs d ON d.id = x.invoice_id`

func queryAllocations(ctx context.Context, q store.Querier, where string, arg any) ([]Allocation, error) {
	rows, err := q.QueryContext(ctx, "SELECT "+allocCols+allocFrom+" WHERE "+where+" ORDER BY x.created_at, x.id", arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Allocation{}
	for rows.Next() {
		var a Allocation
		if err := rows.Scan(&a.ID, &a.PaymentID, &a.PaymentNumber, &a.PaymentStatus, &a.InvoiceID, &a.InvoiceNumber, &a.Amount, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func PaymentAllocations(ctx context.Context, q store.Querier, paymentID string) ([]Allocation, error) {
	return queryAllocations(ctx, q, "x.payment_id = ?", paymentID)
}

func InvoiceAllocations(ctx context.Context, q store.Querier, invoiceID string) ([]Allocation, error) {
	return queryAllocations(ctx, q, "x.invoice_id = ?", invoiceID)
}

func Unallocated(ctx context.Context, q store.Querier, paymentID string) (int64, error) {
	var n int64
	err := q.QueryRowContext(ctx, `SELECT p.amount - coalesce((SELECT sum(x.amount) FROM payment_made_allocations x WHERE x.payment_id = p.id), 0)
		FROM payments_made p WHERE p.id = ?`, paymentID).Scan(&n)
	return n, store.NoRows(err)
}

func Outstanding(ctx context.Context, q store.Querier, invoiceID string) (int64, error) {
	var n int64
	err := q.QueryRowContext(ctx, `SELECT d.total - coalesce((SELECT sum(x.amount) FROM payment_made_allocations x
		JOIN payments_made p ON p.id = x.payment_id WHERE x.invoice_id = d.id AND p.status = 'posted'), 0)
		FROM purchase_docs d WHERE d.id = ? AND d.kind = 'invoice'`, invoiceID).Scan(&n)
	return n, store.NoRows(err)
}

func AccountBalance(ctx context.Context, q store.Querier, accountID string) (int64, error) {
	var n int64
	err := q.QueryRowContext(ctx, `SELECT coalesce(sum(l.debit - l.credit), 0) FROM journal_lines l
		JOIN journal_entries e ON e.id = l.entry_id WHERE l.account_id = ? AND e.status IN ('posted', 'cancelled')`, accountID).Scan(&n)
	return n, err
}
