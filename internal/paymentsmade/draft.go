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

const DefaultPaidFromCode = "1120"

type DraftInput struct {
	Supplier string          `json:"supplier"`
	Date     string          `json:"date"`
	Amount   json.RawMessage `json:"amount"`
	PaidFrom string          `json:"paidFrom"`
	Memo     string          `json:"memo"`
}

type supplier struct {
	ID, Code, Currency, PayableID string
	Active                        bool
}

func supplierByCode(ctx context.Context, q store.Querier, code string) (*supplier, error) {
	var s supplier
	var active int
	err := q.QueryRowContext(ctx, `SELECT id, code, currency, payable_account_id, active FROM suppliers WHERE code = ?`, code).
		Scan(&s.ID, &s.Code, &s.Currency, &s.PayableID, &active)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, refuse("unknown_supplier", "no supplier with code "+code)
	}
	s.Active = active == 1
	return &s, err
}

func paidFromAccount(ctx context.Context, q store.Querier, code, currency string) (string, error) {
	explicit := code != ""
	if !explicit {
		code = DefaultPaidFromCode
	}
	var id, typ, cur string
	var group, active int
	err := q.QueryRowContext(ctx, `SELECT id, type, currency, is_group, active FROM accounts WHERE code = ?`, code).
		Scan(&id, &typ, &cur, &group, &active)
	if errors.Is(err, sql.ErrNoRows) {
		if !explicit {
			return "", refuse("paid_from_required", "no account "+DefaultPaidFromCode+" (the starter chart's bank account); name the account paid from")
		}
		return "", refuse("unknown_account", "no account with code "+code)
	}
	switch {
	case err != nil:
		return "", err
	case typ != "asset" || group == 1:
		return "", refuse("bad_paid_from_account", "account "+code+" must be an asset account that is not a group")
	case active != 1:
		return "", refuse("inactive_account", "account "+code+" is inactive")
	case cur != currency:
		return "", refuse("currency_mismatch", fmt.Sprintf("account %s is in %s, the payment in %s", code, cur, currency))
	}
	return id, nil
}

type draftRow struct {
	SupplierID, Currency, Date, PaidFromID, Memo string
	Amount                                       int64
}

func checkDraft(ctx context.Context, q store.Querier, in DraftInput) (draftRow, error) {
	var d draftRow
	code := strings.TrimSpace(in.Supplier)
	if code == "" {
		return d, bad("supplier_required", "supplier is required (its code)")
	}
	if !journal.ValidDate(in.Date) {
		return d, bad("bad_date", "date must be a calendar date written YYYY-MM-DD")
	}
	amount, err := journal.Amount(in.Amount, "amount")
	if err != nil {
		return d, err
	}
	if amount <= 0 {
		return d, bad("bad_amount", "amount must be a positive whole number of minor units")
	}
	if len(in.Memo) > maxMemo {
		return d, bad("too_long", "memo is longer than 1000 characters")
	}
	s, err := supplierByCode(ctx, q, code)
	if err != nil {
		return d, err
	}
	if !s.Active {
		return d, refuse("inactive_supplier", "supplier "+code+" is inactive")
	}
	from, err := paidFromAccount(ctx, q, strings.TrimSpace(in.PaidFrom), s.Currency)
	if err != nil {
		return d, err
	}
	return draftRow{SupplierID: s.ID, Currency: s.Currency, Date: in.Date, PaidFromID: from, Memo: in.Memo, Amount: amount}, nil
}

func Create(ctx context.Context, tx *sql.Tx, in DraftInput, userID string) (string, error) {
	d, err := checkDraft(ctx, tx, in)
	if err != nil {
		return "", err
	}
	id := ids.New()
	_, err = tx.ExecContext(ctx, `INSERT INTO payments_made (id, pay_date, supplier_id, currency, amount, paid_from_account_id, status, memo, created_by, created_at)
		VALUES (?, ?, ?, ?, ?, ?, 'draft', ?, ?, ?)`, id, d.Date, d.SupplierID, d.Currency, d.Amount, d.PaidFromID, d.Memo, userID, store.NowMS())
	return id, err
}

func requireDraft(p *Payment) error {
	if p.Status != Draft {
		return refuse("not_draft", fmt.Sprintf("payment %s is %s; only a draft can be changed or deleted", p.ID, p.Status))
	}
	return nil
}

func Replace(ctx context.Context, tx *sql.Tx, id string, in DraftInput) error {
	p, err := Get(ctx, tx, id)
	if err != nil {
		return err
	}
	if err := requireDraft(p); err != nil {
		return err
	}
	d, err := checkDraft(ctx, tx, in)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE payments_made SET pay_date = ?, supplier_id = ?, currency = ?, amount = ?, paid_from_account_id = ?, memo = ?
		WHERE id = ? AND status = 'draft'`, d.Date, d.SupplierID, d.Currency, d.Amount, d.PaidFromID, d.Memo, id)
	return err
}

func Delete(ctx context.Context, tx *sql.Tx, id string) (*Payment, error) {
	p, err := Get(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if err := requireDraft(p); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM payment_made_allocations WHERE payment_id = ?`, id); err != nil {
		return nil, err
	}
	_, err = tx.ExecContext(ctx, `DELETE FROM payments_made WHERE id = ? AND status = 'draft'`, id)
	return p, err
}
