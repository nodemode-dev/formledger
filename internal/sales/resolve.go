package sales

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/nodemode-ai/formledger/internal/store"
)

const defaultIncomeCode = "4100"

func incomeSetting(ctx context.Context, q store.Querier) string {
	var code string
	err := q.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = 'sales.income_account'`).Scan(&code)
	if err != nil || strings.TrimSpace(code) == "" {
		return defaultIncomeCode
	}
	return strings.TrimSpace(code)
}

type customer struct {
	id       string
	code     string
	currency string
	terms    int64
}

func findCustomer(ctx context.Context, q store.Querier, ref string) (customer, error) {
	var c customer
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return c, bad("no_customer", "a document needs a customer code or id")
	}
	var active int64
	err := q.QueryRowContext(ctx, `SELECT id, code, currency, payment_terms_days, active FROM customers WHERE code = ? OR id = ? ORDER BY code = ? DESC LIMIT 1`,
		ref, ref, ref).Scan(&c.id, &c.code, &c.currency, &c.terms, &active)
	if errors.Is(err, sql.ErrNoRows) {
		return c, refuse("unknown_customer", "no customer has the code or id "+ref)
	}
	if err != nil {
		return c, err
	}
	if active == 0 {
		return c, refuse("inactive_customer", "customer "+c.code+" is inactive")
	}
	return c, nil
}

func findAccount(ctx context.Context, q store.Querier, code, where string) (string, error) {
	var id string
	var active, group int64
	err := q.QueryRowContext(ctx, `SELECT id, active, is_group FROM accounts WHERE code = ?`, code).Scan(&id, &active, &group)
	if errors.Is(err, sql.ErrNoRows) {
		return "", refuse("unknown_account", where+"names income account "+code+", which does not exist")
	}
	if err != nil {
		return "", err
	}
	if active == 0 || group == 1 {
		return "", refuse("bad_account", where+"names income account "+code+", which is inactive or a group")
	}
	return id, nil
}

func findTaxRate(ctx context.Context, q store.Querier, ref, where string) (string, int64, error) {
	var id string
	var bp, active int64
	err := q.QueryRowContext(ctx, `SELECT id, rate_bp, active FROM tax_rates WHERE code = ? OR id = ? ORDER BY code = ? DESC LIMIT 1`,
		ref, ref, ref).Scan(&id, &bp, &active)
	if errors.Is(err, sql.ErrNoRows) {
		return "", 0, refuse("unknown_tax_rate", where+"names tax rate "+ref+", which does not exist")
	}
	if err != nil {
		return "", 0, err
	}
	if active == 0 {
		return "", 0, refuse("inactive_tax_rate", where+"names tax rate "+ref+", which is inactive")
	}
	return id, bp, nil
}

func resolveLines(ctx context.Context, q store.Querier, in []LineInput, currency string) ([]Line, error) {
	if len(in) == 0 {
		return nil, bad("no_lines", "a document needs at least one line")
	}
	if len(in) > maxLines {
		return nil, bad("too_many_lines", fmt.Sprintf("a document has at most %d lines", maxLines))
	}
	out := make([]Line, 0, len(in))
	for i, li := range in {
		n := fmt.Sprintf("line %d ", i+1)
		var l Line
		qty, ok, err := wholeNumber(li.QuantityMilli, n+"quantityMilli")
		if err != nil {
			return nil, err
		}
		if !ok || qty == 0 {
			return nil, bad("bad_quantity", n+"needs a quantityMilli above zero, in thousandths")
		}
		l.QuantityMilli = qty
		price, hasPrice, err := wholeNumber(li.UnitPrice, n+"unitPrice")
		if err != nil {
			return nil, err
		}
		var defaultTax sql.NullString
		if ref := strings.TrimSpace(li.Item); ref != "" {
			var active int64
			var itemCur string
			err := q.QueryRowContext(ctx, `SELECT i.id, i.code, CASE WHEN i.description = '' THEN i.name ELSE i.description END,
				i.sale_price, i.currency, i.income_account_id, a.code, i.tax_rate_id, i.active
				FROM items i JOIN accounts a ON a.id = i.income_account_id
				WHERE i.code = ? OR i.id = ? ORDER BY i.code = ? DESC LIMIT 1`, ref, ref, ref).Scan(
				&l.ItemID, &l.Item, &l.Description, &l.UnitPrice, &itemCur, &l.IncomeAccountID, &l.IncomeAccount, &defaultTax, &active)
			if errors.Is(err, sql.ErrNoRows) {
				return nil, refuse("unknown_item", n+"names item "+ref+", which does not exist")
			}
			if err != nil {
				return nil, err
			}
			if active == 0 {
				return nil, refuse("inactive_item", n+"names item "+l.Item+", which is inactive")
			}
			if !hasPrice && itemCur != currency {
				return nil, refuse("currency_mismatch", n+"item "+l.Item+" is priced in "+itemCur+"; give a unitPrice in "+currency)
			}
		} else {
			if li.Description == nil || strings.TrimSpace(*li.Description) == "" {
				return nil, bad("no_description", n+"has no item, so it needs a description")
			}
			if !hasPrice {
				return nil, bad("no_price", n+"has no item, so it needs a unitPrice")
			}
			if strings.TrimSpace(li.IncomeAccount) == "" {
				code := incomeSetting(ctx, q)
				if l.IncomeAccountID, err = findAccount(ctx, q, code, n); err != nil {
					return nil, refuse("no_income_account", n+"has no item and the chart has no usable sales account "+code+"; add account "+code+" to the chart or pick an item for this line")
				}
				l.IncomeAccount = code
			}
		}
		if li.Description != nil {
			l.Description = strings.TrimSpace(*li.Description)
		}
		if utf8.RuneCountInString(l.Description) > maxDesc {
			return nil, bad("bad_description", fmt.Sprintf(n+"description is at most %d characters", maxDesc))
		}
		if hasPrice {
			l.UnitPrice = price
		}
		if code := strings.TrimSpace(li.IncomeAccount); code != "" {
			if l.IncomeAccountID, err = findAccount(ctx, q, code, n); err != nil {
				return nil, err
			}
			l.IncomeAccount = code
		}
		taxRef := ""
		if li.TaxRate != nil {
			taxRef = strings.TrimSpace(*li.TaxRate)
		} else if defaultTax.Valid {
			taxRef = defaultTax.String
		}
		if taxRef != "" {
			if l.TaxRateID, l.RateBP, err = findTaxRate(ctx, q, taxRef, n); err != nil {
				return nil, err
			}
		}
		out = append(out, l)
	}
	return out, nil
}
