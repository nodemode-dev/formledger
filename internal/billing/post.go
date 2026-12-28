package billing

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/audit"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/orderlink"
	"github.com/nodemode-ai/formledger/internal/posting"
	"github.com/nodemode-ai/formledger/internal/series"
	"github.com/nodemode-ai/formledger/internal/stock"
	"github.com/nodemode-ai/formledger/internal/store"
)

const InvoicePrefix = "PI"

type supplier struct {
	code, name, currency, payable string
	active                        bool
}

func loadSupplier(ctx context.Context, q store.Querier, id string) (*supplier, error) {
	c := &supplier{}
	err := q.QueryRowContext(ctx, `SELECT code, name, currency, payable_account_id, active FROM suppliers WHERE id = ?`, id).Scan(
		&c.code, &c.name, &c.currency, &c.payable, &c.active)
	if err != nil {
		return nil, fmt.Errorf("supplier %s: %w", id, err)
	}
	return c, nil
}

type sums struct {
	order []string
	by    map[string]int64
}

func (s *sums) add(key string, v int64) {
	if s.by == nil {
		s.by = map[string]int64{}
	}
	if _, ok := s.by[key]; !ok {
		s.order = append(s.order, key)
	}
	s.by[key] += v
}

func ledgerLines(ctx context.Context, q store.Querier, d *Doc, c *supplier, number, grniCode string) ([]posting.NewLine, error) {
	var goods, tax sums
	for _, l := range d.Lines {
		acct := l.ExpenseAccountID
		if l.ItemID != nil {
			_, _, stocked, err := stock.IsStocked(ctx, q, *l.ItemID)
			if err != nil {
				return nil, err
			}
			if stocked {
				if acct, err = grniAccount(ctx, q, grniCode); err != nil {
					return nil, err
				}
			}
		}
		goods.add(acct, l.Subtotal)
		if l.Tax != 0 {
			if l.TaxRateID == nil {
				return nil, refuse("tax_without_rate", fmt.Sprintf("line %d carries tax but names no tax rate", l.LineNo))
			}
			var taxAcct string
			if err := q.QueryRowContext(ctx, `SELECT payable_account_id FROM tax_rates WHERE id = ?`, *l.TaxRateID).Scan(&taxAcct); err != nil {
				return nil, fmt.Errorf("tax rate %s: %w", *l.TaxRateID, err)
			}
			tax.add(taxAcct, l.Tax)
		}
	}
	var out []posting.NewLine
	for _, set := range []*sums{&goods, &tax} {
		for _, acct := range set.order {
			if v := set.by[acct]; v != 0 {
				out = append(out, posting.NewLine{AccountID: acct, Debit: v, Memo: number})
			}
		}
	}
	return append(out, posting.NewLine{AccountID: c.payable, Credit: d.Total, Memo: number + " " + c.code}), nil
}

func checkPostable(d *Doc, c *supplier) error {
	switch {
	case d.Status != "draft":
		return httpx.Fail(http.StatusConflict, "not_draft", fmt.Sprintf("purchase invoice %s is %s; only a draft invoice can be posted", d.ID, d.Status))
	case len(d.Lines) == 0:
		return refuse("no_lines", "a purchase invoice needs at least one line to post")
	case d.Total <= 0:
		return refuse("not_positive", fmt.Sprintf("a purchase invoice's total must be above zero; this one is %d", d.Total))
	case !c.active:
		return refuse("supplier_inactive", fmt.Sprintf("supplier %s is inactive", c.code))
	case d.Currency != c.currency:
		return refuse("currency_mismatch", fmt.Sprintf("the invoice is in %s but supplier %s uses %s", d.Currency, c.code, c.currency))
	}
	return nil
}

func (s *Service) Post(ctx context.Context, invoiceID string, a posting.Actor) (*Doc, error) {
	grniCode, err := s.grniCode(ctx)
	if err != nil {
		return nil, err
	}
	var out *Doc
	err = s.st.Tx(ctx, func(tx *sql.Tx) error {
		d, err := loadInvoice(ctx, tx, invoiceID)
		if err != nil {
			return err
		}
		c, err := loadSupplier(ctx, tx, d.SupplierID)
		if err != nil {
			return err
		}
		if err := checkPostable(d, c); err != nil {
			return err
		}
		if err := orderlink.Purchase.CheckWithinOrder(ctx, tx, d.ID); err != nil {
			return err
		}
		if err := checkSupplierRef(ctx, tx, d.SupplierID, d.SupplierRef, d.ID); err != nil {
			return err
		}
		number, err := series.Next(ctx, tx, InvoicePrefix, "", d.Date)
		if err != nil {
			return err
		}
		lines, err := ledgerLines(ctx, tx, d, c, number, grniCode)
		if err != nil {
			return err
		}
		memo := fmt.Sprintf("Purchase invoice %s · %s %s", number, c.code, c.name)
		if d.SupplierRef != "" {
			memo += " · their ref " + d.SupplierRef
		}
		e, err := posting.PostNew(ctx, tx, posting.NewEntry{Date: d.Date, Currency: d.Currency, Lines: lines, Memo: memo}, a)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE purchase_docs SET status = 'posted', number = ?, journal_entry_id = ?, posted_by = ?, posted_at = ?
			WHERE id = ? AND status = 'draft'`, number, e.ID, a.Who.ID, store.NowMS(), d.ID); err != nil {
			return err
		}
		if out, err = loadDoc(ctx, tx, d.ID); err != nil {
			return err
		}
		return s.record(ctx, tx, a, "bill.post", d.ID, audit.OK, map[string]any{
			"number": number, "entryId": e.ID, "entryNumber": *e.Number, "total": d.Total, "supplierRef": d.SupplierRef,
		})
	})
	if err != nil {
		return nil, s.refused(ctx, a, "bill.post", invoiceID, err)
	}
	return out, nil
}
