package paymentsmade

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/nodemode-ai/formledger/internal/posting"
	"github.com/nodemode-ai/formledger/internal/series"
	"github.com/nodemode-ai/formledger/internal/store"
)

func Post(ctx context.Context, tx *sql.Tx, id string, in []AllocationInput, a posting.Actor) (*Payment, []checkedAllocation, error) {
	p, err := Get(ctx, tx, id)
	if err != nil {
		return nil, nil, err
	}
	if p.Status != Draft {
		return nil, nil, refuse("not_draft", fmt.Sprintf("payment %s is %s; only a draft can be posted", id, p.Status))
	}
	var payable string
	if err := tx.QueryRowContext(ctx, `SELECT payable_account_id FROM suppliers WHERE id = ?`, p.SupplierID).Scan(&payable); err != nil {
		return nil, nil, err
	}
	list, err := checkAllocations(ctx, tx, p, in)
	if err != nil {
		return nil, nil, err
	}
	number, err := series.Next(ctx, tx, Prefix, "", p.Date)
	if err != nil {
		return nil, nil, err
	}
	memo := fmt.Sprintf("Payment %s to %s", number, p.Supplier)
	e, err := posting.PostNew(ctx, tx, posting.NewEntry{
		Date: p.Date, Memo: memo, Currency: p.Currency,
		Lines: []posting.NewLine{
			{AccountID: payable, Debit: p.Amount, Memo: memo},
			{AccountID: p.PaidFromAccountID, Credit: p.Amount, Memo: memo},
		},
	}, a)
	if err != nil {
		return nil, nil, err
	}
	if err := insertAllocations(ctx, tx, id, list); err != nil {
		return nil, nil, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE payments_made SET status = 'posted', number = ?, journal_entry_id = ?, posted_by = ?, posted_at = ?
		WHERE id = ? AND status = 'draft'`, number, e.ID, a.Who.ID, store.NowMS(), id); err != nil {
		return nil, nil, err
	}
	out, err := Get(ctx, tx, id)
	if err != nil {
		return nil, nil, err
	}
	bal, err := AccountBalance(ctx, tx, out.PaidFromAccountID)
	if err != nil {
		return nil, nil, err
	}
	out.PaidFromBalance, out.Overdrawn = &bal, bal < 0
	return out, list, nil
}

func Allocate(ctx context.Context, tx *sql.Tx, id string, in []AllocationInput) (*Payment, []checkedAllocation, error) {
	p, err := Get(ctx, tx, id)
	if err != nil {
		return nil, nil, err
	}
	if p.Status != Posted {
		return nil, nil, refuse("not_posted", fmt.Sprintf("payment %s is %s; allocate adds to a posted payment", id, p.Status))
	}
	if len(in) == 0 {
		return nil, nil, bad("allocations_required", "name at least one allocation")
	}
	list, err := checkAllocations(ctx, tx, p, in)
	if err != nil {
		return nil, nil, err
	}
	if err := insertAllocations(ctx, tx, id, list); err != nil {
		return nil, nil, err
	}
	out, err := Get(ctx, tx, id)
	return out, list, err
}

func Cancel(ctx context.Context, tx *sql.Tx, id string, a posting.Actor, date, memo string) (*Payment, *posting.Entry, error) {
	p, err := Get(ctx, tx, id)
	if err != nil {
		return nil, nil, err
	}
	switch p.Status {
	case Cancelled:
		return nil, nil, refuse("already_cancelled", "payment "+id+" is already cancelled")
	case Draft:
		return nil, nil, refuse("not_posted", "payment "+id+" is a draft; delete it instead")
	}
	if memo == "" {
		memo = fmt.Sprintf("Cancel payment %s to %s", *p.Number, p.Supplier)
	}
	rev, err := posting.ReverseForDocument(ctx, tx, *p.JournalEntryID, a, date, memo)
	if err != nil {
		return nil, nil, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE payments_made SET status = 'cancelled', cancelled_by = ?, cancelled_at = ?
		WHERE id = ? AND status = 'posted'`, a.Who.ID, store.NowMS(), id); err != nil {
		return nil, nil, err
	}
	out, err := Get(ctx, tx, id)
	return out, rev, err
}
