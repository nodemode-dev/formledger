package salesflow

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/nodemode-ai/formledger/internal/store"
)

func dependentKind(kind string) string {
	switch kind {
	case "quote":
		return "order"
	case "order":
		return "invoice"
	}
	return ""
}

func liveMadeFrom(ctx context.Context, q store.Querier, d *Doc) (*Doc, error) {
	next := dependentKind(d.Kind)
	if next == "" {
		return nil, nil
	}
	dep := &Doc{}
	err := scanDoc(q.QueryRowContext(ctx, `SELECT `+docColumns+` FROM sales_docs
		WHERE source_id = ? AND kind = ? AND status <> 'cancelled' ORDER BY created_at, id LIMIT 1`, d.ID, next), dep)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return dep, nil
}

func checkNoLiveDependent(ctx context.Context, q store.Querier, d *Doc, code string) error {
	dep, err := liveMadeFrom(ctx, q, d)
	if err != nil || dep == nil {
		return err
	}
	c := CodeHasOrder
	if dep.Kind == "invoice" {
		c = CodeHasInvoice
	}
	if code != "" {
		c = code
	}
	ref := dep.ID
	if dep.Number != nil {
		ref = *dep.Number
	}
	return refuse(c, fmt.Sprintf("%s has %s %s (%s); cancel that first", label(d), dep.Kind, ref, dep.Status))
}

func checkKind(d *Doc) error {
	if d.Kind != "quote" && d.Kind != "order" {
		return refuse(CodeWrongKind, fmt.Sprintf("%s is an %s; invoices are posted and cancelled under /api/sales/invoices", label(d), d.Kind))
	}
	return nil
}
