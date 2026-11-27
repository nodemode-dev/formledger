package paymentsmade

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/nodemode-ai/formledger/internal/ids"
	"github.com/nodemode-ai/formledger/internal/journal"
	"github.com/nodemode-ai/formledger/internal/store"
)

type AllocationInput struct {
	Invoice string          `json:"invoice"`
	Amount  json.RawMessage `json:"amount"`
}

type checkedAllocation struct {
	InvoiceID string
	Number    string
	Amount    int64
}

type invoice struct {
	ID, Kind, Status, SupplierID, Currency string
	Number                                 sql.NullString
}

func findInvoice(ctx context.Context, q store.Querier, ref string) (*invoice, error) {
	var v invoice
	err := q.QueryRowContext(ctx, `SELECT id, kind, status, supplier_id, currency, number FROM purchase_docs WHERE id = ? OR number = ?`, ref, ref).
		Scan(&v.ID, &v.Kind, &v.Status, &v.SupplierID, &v.Currency, &v.Number)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, refuse("unknown_invoice", "no purchase invoice with id or number "+ref)
	}
	return &v, err
}

func checkAllocations(ctx context.Context, q store.Querier, p *Payment, in []AllocationInput) ([]checkedAllocation, error) {
	seen := map[string]bool{}
	for _, a := range p.Allocations {
		seen[a.InvoiceID] = true
	}
	total := p.Allocated
	out := make([]checkedAllocation, 0, len(in))
	for _, a := range in {
		ref := strings.TrimSpace(a.Invoice)
		if ref == "" {
			return nil, bad("invoice_required", "each allocation needs an invoice (its id or number)")
		}
		amount, err := journal.Amount(a.Amount, "allocation amount")
		if err != nil {
			return nil, err
		}
		if amount <= 0 {
			return nil, refuse("bad_allocation_amount", "the allocation to "+ref+" must be more than zero")
		}
		v, err := findInvoice(ctx, q, ref)
		if err != nil {
			return nil, err
		}
		switch {
		case v.Kind != "invoice":
			return nil, refuse("not_an_invoice", fmt.Sprintf("%s is a %s, not an invoice", ref, v.Kind))
		case v.Status != Posted:
			return nil, refuse("invoice_not_posted", fmt.Sprintf("invoice %s is %s; only a posted invoice takes a payment", ref, v.Status))
		case v.SupplierID != p.SupplierID:
			return nil, refuse("other_supplier", fmt.Sprintf("invoice %s belongs to another supplier than payment %s", ref, p.ID))
		case v.Currency != p.Currency:
			return nil, refuse("currency_mismatch", fmt.Sprintf("invoice %s is in %s, the payment in %s", ref, v.Currency, p.Currency))
		case seen[v.ID]:
			return nil, refuse("duplicate_invoice", fmt.Sprintf("payment %s already allocates to invoice %s", p.ID, ref))
		}
		seen[v.ID] = true
		outstanding, err := Outstanding(ctx, q, v.ID)
		if err != nil {
			return nil, err
		}
		if amount > outstanding {
			return nil, refuse("over_outstanding", fmt.Sprintf("allocation %d to invoice %s is more than its outstanding %d", amount, ref, outstanding))
		}
		total += amount
		if total > p.Amount {
			return nil, refuse("over_payment", fmt.Sprintf("allocations total %d, more than the payment's %d", total, p.Amount))
		}
		out = append(out, checkedAllocation{InvoiceID: v.ID, Number: v.Number.String, Amount: amount})
	}
	return out, nil
}

func insertAllocations(ctx context.Context, tx *sql.Tx, paymentID string, list []checkedAllocation) error {
	now := store.NowMS()
	for _, a := range list {
		if _, err := tx.ExecContext(ctx, `INSERT INTO payment_made_allocations (id, payment_id, invoice_id, amount, created_at) VALUES (?, ?, ?, ?, ?)`,
			ids.New(), paymentID, a.InvoiceID, a.Amount, now); err != nil {
			return err
		}
	}
	return nil
}

func allocationDetail(list []checkedAllocation) []map[string]any {
	out := make([]map[string]any, 0, len(list))
	for _, a := range list {
		out = append(out, map[string]any{"invoiceId": a.InvoiceID, "invoice": a.Number, "amount": a.Amount})
	}
	return out
}
