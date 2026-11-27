package paymentsmade

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/store"
)

const (
	Draft     = "draft"
	Posted    = "posted"
	Cancelled = "cancelled"

	maxMemo = 1000

	Prefix = "PM"
)

type Allocation struct {
	ID            string  `json:"id"`
	PaymentID     string  `json:"paymentId"`
	PaymentNumber *string `json:"paymentNumber,omitempty"`
	PaymentStatus string  `json:"paymentStatus,omitempty"`
	InvoiceID     string  `json:"invoiceId"`
	InvoiceNumber *string `json:"invoiceNumber"`
	Amount        int64   `json:"amount"`
	CreatedAt     int64   `json:"createdAt"`
}

type Payment struct {
	ID                string       `json:"id"`
	Number            *string      `json:"number"`
	Date              string       `json:"date"`
	SupplierID        string       `json:"supplierId"`
	Supplier          string       `json:"supplier"`
	Currency          string       `json:"currency"`
	Amount            int64        `json:"amount"`
	PaidFromAccountID string       `json:"paidFromAccountId"`
	PaidFrom          string       `json:"paidFrom"`
	Status            string       `json:"status"`
	JournalEntryID    *string      `json:"journalEntryId"`
	Memo              string       `json:"memo"`
	CreatedBy         string       `json:"createdBy"`
	CreatedAt         int64        `json:"createdAt"`
	PostedBy          *string      `json:"postedBy"`
	PostedAt          *int64       `json:"postedAt"`
	CancelledBy       *string      `json:"cancelledBy"`
	CancelledAt       *int64       `json:"cancelledAt"`
	Allocated         int64        `json:"allocated"`
	Unallocated       int64        `json:"unallocated"`
	Allocations       []Allocation `json:"allocations,omitempty"`
	PaidFromBalance   *int64       `json:"paidFromBalance,omitempty"`
	Overdrawn         bool         `json:"overdrawn,omitempty"`
}

const paymentCols = `p.id, p.number, p.pay_date, p.supplier_id, s.code, p.currency, p.amount, p.paid_from_account_id, a.code,
	p.status, p.journal_entry_id, p.memo, p.created_by, p.created_at, p.posted_by, p.posted_at, p.cancelled_by, p.cancelled_at,
	(SELECT coalesce(sum(x.amount), 0) FROM payment_made_allocations x WHERE x.payment_id = p.id)`

const paymentFrom = ` FROM payments_made p JOIN suppliers s ON s.id = p.supplier_id JOIN accounts a ON a.id = p.paid_from_account_id`

type scanner interface{ Scan(dest ...any) error }

func scanPayment(s scanner) (Payment, error) {
	var p Payment
	err := s.Scan(&p.ID, &p.Number, &p.Date, &p.SupplierID, &p.Supplier, &p.Currency, &p.Amount, &p.PaidFromAccountID, &p.PaidFrom,
		&p.Status, &p.JournalEntryID, &p.Memo, &p.CreatedBy, &p.CreatedAt, &p.PostedBy, &p.PostedAt, &p.CancelledBy, &p.CancelledAt,
		&p.Allocated)
	p.Unallocated = p.Amount - p.Allocated
	return p, err
}

func refuse(code, msg string) *httpx.APIError {
	return httpx.Fail(http.StatusUnprocessableEntity, code, msg)
}

func bad(code, msg string) *httpx.APIError {
	return httpx.Fail(http.StatusBadRequest, code, msg)
}

func Get(ctx context.Context, q store.Querier, id string) (*Payment, error) {
	p, err := scanPayment(q.QueryRowContext(ctx, "SELECT "+paymentCols+paymentFrom+" WHERE p.id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, httpx.Fail(http.StatusNotFound, "payment_not_found", "no payment made with id "+id)
	}
	if err != nil {
		return nil, err
	}
	if p.Allocations, err = PaymentAllocations(ctx, q, id); err != nil {
		return nil, err
	}
	return &p, nil
}
