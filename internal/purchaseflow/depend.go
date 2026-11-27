package purchaseflow

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/nodemode-ai/formledger/internal/store"
)

func liveMadeFrom(ctx context.Context, q store.Querier, d *Doc, kinds ...string) (*Doc, error) {
	if d.Kind != "order" {
		return nil, nil
	}
	if len(kinds) == 0 {
		kinds = []string{"receipt", "invoice"}
	}
	for _, k := range kinds {
		dep := &Doc{}
		err := scanDoc(q.QueryRowContext(ctx, `SELECT `+docColumns+` FROM purchase_docs
			WHERE source_id = ? AND kind = ? AND status <> 'cancelled' ORDER BY created_at, id LIMIT 1`, d.ID, k), dep)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		return dep, nil
	}
	return nil, nil
}

func checkNoLiveDependent(ctx context.Context, q store.Querier, d *Doc, code string, kinds ...string) error {
	dep, err := liveMadeFrom(ctx, q, d, kinds...)
	if err != nil || dep == nil {
		return err
	}
	c := CodeHasReceipt
	if dep.Kind == "invoice" {
		c = CodeHasInvoice
	}
	if code != "" {
		c = code
	}
	return refuse(c, fmt.Sprintf("%s has %s %s (%s); cancel that first", label(d), dep.Kind, label(dep), dep.Status))
}

func checkOrder(d *Doc) error {
	if d.Kind != "order" {
		return refuse(CodeWrongKind, fmt.Sprintf("%s is a %s; this action is for purchase orders", label(d), d.Kind))
	}
	return nil
}

func checkReceipt(d *Doc) error {
	if d.Kind != "receipt" {
		return refuse(CodeWrongKind, fmt.Sprintf("%s is a %s; this action is for goods receipts", label(d), d.Kind))
	}
	return nil
}
