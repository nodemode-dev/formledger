package invoicing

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
	"github.com/nodemode-ai/formledger/internal/store"
)

type customer struct {
	code, name, currency, receivable string
	active                           bool
}

func loadCustomer(ctx context.Context, q store.Querier, id string) (*customer, error) {
	c := &customer{}
	err := q.QueryRowContext(ctx, `SELECT code, name, currency, receivable_account_id, active FROM customers WHERE id = ?`, id).Scan(
		&c.code, &c.name, &c.currency, &c.receivable, &c.active)
	if err != nil {
		return nil, fmt.Errorf("customer %s: %w", id, err)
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

func ledgerLines(ctx context.Context, q store.Querier, d *Doc, c *customer, number string) ([]posting.NewLine, error) {
	var income, tax sums
	for _, l := range d.Lines {
		income.add(l.IncomeAccountID, l.Subtotal)
		if l.Tax != 0 {
			if l.TaxRateID == nil {
				return nil, refuse("tax_without_rate", fmt.Sprintf("line %d carries tax but names no tax rate", l.LineNo))
			}
			var payable string
			if err := q.QueryRowContext(ctx, `SELECT payable_account_id FROM tax_rates WHERE id = ?`, *l.TaxRateID).Scan(&payable); err != nil {
				return nil, fmt.Errorf("tax rate %s: %w", *l.TaxRateID, err)
			}
			tax.add(payable, l.Tax)
		}
	}
	out := []posting.NewLine{{AccountID: c.receivable, Debit: d.Total, Memo: number + " " + c.code}}
	for _, set := range []*sums{&income, &tax} {
		for _, acct := range set.order {
			if v := set.by[acct]; v != 0 {
				out = append(out, posting.NewLine{AccountID: acct, Credit: v, Memo: number})
			}
		}
	}
	return out, nil
}

func checkPostable(d *Doc, c *customer) error {
	switch {
	case d.Status != "draft":
		return httpx.Fail(http.StatusConflict, "not_draft", fmt.Sprintf("invoice %s is %s; only a draft invoice can be posted", d.ID, d.Status))
	case len(d.Lines) == 0:
		return refuse("no_lines", "an invoice needs at least one line to post")
	case d.Total <= 0:
		return refuse("not_positive", fmt.Sprintf("an invoice's total must be above zero; this one is %d", d.Total))
	case !c.active:
		return refuse("customer_inactive", fmt.Sprintf("customer %s is inactive", c.code))
	case d.Currency != c.currency:
		return refuse("currency_mismatch", fmt.Sprintf("the invoice is in %s but customer %s uses %s", d.Currency, c.code, c.currency))
	}
	return nil
}

func (s *Service) Post(ctx context.Context, invoiceID string, a posting.Actor) (*Doc, error) {
	var out *Doc
	err := s.st.Tx(ctx, func(tx *sql.Tx) error {
		d, err := loadInvoice(ctx, tx, invoiceID)
		if err != nil {
			return err
		}
		c, err := loadCustomer(ctx, tx, d.CustomerID)
		if err != nil {
			return err
		}
		if err := checkPostable(d, c); err != nil {
			return err
		}
		if err := orderlink.Sales.CheckWithinOrder(ctx, tx, d.ID); err != nil {
			return err
		}
		number, err := series.Next(ctx, tx, series.Invoice, "", d.Date)
		if err != nil {
			return err
		}
		lines, err := ledgerLines(ctx, tx, d, c, number)
		if err != nil {
			return err
		}
		e, err := posting.PostNew(ctx, tx, posting.NewEntry{
			Date: d.Date, Currency: d.Currency, Lines: lines,
			Memo: fmt.Sprintf("Invoice %s · %s %s", number, c.code, c.name),
		}, a)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE sales_docs SET status = 'posted', number = ?, journal_entry_id = ?, posted_by = ?, posted_at = ?
			WHERE id = ? AND status = 'draft'`, number, e.ID, a.Who.ID, store.NowMS(), d.ID); err != nil {
			return err
		}
		if out, err = loadDoc(ctx, tx, d.ID); err != nil {
			return err
		}
		return s.record(ctx, tx, a, "invoice.post", d.ID, audit.OK, map[string]any{
			"number": number, "entryId": e.ID, "entryNumber": *e.Number, "total": d.Total,
		})
	})
	if err != nil {
		return nil, s.refused(ctx, a, "invoice.post", invoiceID, err)
	}
	return out, nil
}
