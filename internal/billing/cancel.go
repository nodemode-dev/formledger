package billing

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/audit"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/posting"
	"github.com/nodemode-ai/formledger/internal/store"
)

func checkCancellable(d *Doc) error {
	switch {
	case d.Status == "cancelled":
		return httpx.Fail(http.StatusConflict, "already_cancelled", fmt.Sprintf("purchase invoice %s is already cancelled", d.ID))
	case d.Status != "posted":
		return httpx.Fail(http.StatusConflict, "not_posted", fmt.Sprintf("purchase invoice %s is a draft; delete a draft instead of cancelling it", d.ID))
	case d.JournalEntryID == nil:
		return fmt.Errorf("purchase invoice %s is posted without a journal entry", d.ID)
	}
	return nil
}

func (s *Service) Cancel(ctx context.Context, invoiceID string, a posting.Actor, date, memo string) (*Doc, *posting.Entry, error) {
	var out *Doc
	var rev *posting.Entry
	err := s.st.Tx(ctx, func(tx *sql.Tx) error {
		d, err := loadInvoice(ctx, tx, invoiceID)
		if err != nil {
			return err
		}
		if err := checkCancellable(d); err != nil {
			return err
		}
		paid, err := allocated(ctx, tx, d.ID)
		if err != nil {
			return err
		}
		if paid > 0 {
			return refuse("has_allocations", fmt.Sprintf("purchase invoice %s has %d minor units allocated from posted payments made; cancel those payments first", *d.Number, paid))
		}
		if memo == "" {
			memo = "Cancellation of purchase invoice " + *d.Number
		}
		if rev, err = posting.ReverseForDocument(ctx, tx, *d.JournalEntryID, a, date, memo); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE purchase_docs SET status = 'cancelled', cancelled_by = ?, cancelled_at = ?
			WHERE id = ? AND status = 'posted'`, a.Who.ID, store.NowMS(), d.ID); err != nil {
			return err
		}
		if out, err = loadDoc(ctx, tx, d.ID); err != nil {
			return err
		}
		return s.record(ctx, tx, a, "bill.cancel", d.ID, audit.OK, map[string]any{
			"number": *d.Number, "reversalId": rev.ID, "reversalNumber": *rev.Number,
		})
	})
	if err != nil {
		return nil, nil, s.refused(ctx, a, "bill.cancel", invoiceID, err)
	}
	return out, rev, nil
}
