package billing

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/store"
)

func hasTable(ctx context.Context, q store.Querier, name string) (bool, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, name).Scan(&n)
	return n > 0, err
}

func allocated(ctx context.Context, q store.Querier, invoiceID string) (int64, error) {
	ok, err := hasTable(ctx, q, "payment_made_allocations")
	if err != nil || !ok {
		return 0, err
	}
	if ok, err = hasTable(ctx, q, "payments_made"); err != nil || !ok {
		return 0, err
	}
	var sum int64
	err = q.QueryRowContext(ctx, `SELECT coalesce(sum(pa.amount), 0) FROM payment_made_allocations pa
		JOIN payments_made p ON p.id = pa.payment_id WHERE pa.invoice_id = ? AND p.status = 'posted'`, invoiceID).Scan(&sum)
	return sum, err
}

func Outstanding(ctx context.Context, q store.Querier, invoiceID string) (int64, error) {
	var status string
	var total int64
	err := q.QueryRowContext(ctx, `SELECT status, total FROM purchase_docs WHERE id = ? AND kind = 'invoice'`, invoiceID).Scan(&status, &total)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, httpx.Fail(http.StatusNotFound, "invoice_not_found", "no purchase invoice with id "+invoiceID)
	}
	if err != nil || status == "cancelled" {
		return 0, err
	}
	a, err := allocated(ctx, q, invoiceID)
	if err != nil {
		return 0, err
	}
	return total - a, nil
}
