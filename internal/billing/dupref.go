package billing

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/nodemode-ai/formledger/internal/store"
)

func checkSupplierRef(ctx context.Context, q store.Querier, supplierID, ref, selfID string) error {
	if ref == "" {
		return nil
	}
	var otherID string
	var number *string
	err := q.QueryRowContext(ctx, `SELECT id, number FROM purchase_docs WHERE kind = 'invoice' AND supplier_id = ? AND supplier_ref = ?
		AND status <> 'cancelled' AND id <> ? LIMIT 1`, supplierID, ref, selfID).Scan(&otherID, &number)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	name := otherID
	if number != nil {
		name = *number
	}
	return refuse("duplicate_supplier_ref", fmt.Sprintf("this supplier's invoice %q is already recorded as purchase invoice %s; cancel that one before recording it again", ref, name))
}
