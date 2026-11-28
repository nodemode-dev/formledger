package purchase

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/nodemode-ai/formledger/internal/store"
)

const defaultExpenseCode = "5100"

type supplier struct {
	id       string
	code     string
	currency string
	terms    int64
}

func findSupplier(ctx context.Context, q store.Querier, ref string) (supplier, error) {
	var s supplier
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return s, bad("no_supplier", "a document needs a supplier code or id")
	}
	var active int64
	err := q.QueryRowContext(ctx, `SELECT id, code, currency, payment_terms_days, active FROM suppliers WHERE code = ? OR id = ? ORDER BY code = ? DESC LIMIT 1`,
		ref, ref, ref).Scan(&s.id, &s.code, &s.currency, &s.terms, &active)
	if errors.Is(err, sql.ErrNoRows) {
		return s, refuse("unknown_supplier", "no supplier has the code or id "+ref)
	}
	if err != nil {
		return s, err
	}
	if active == 0 {
		return s, refuse("inactive_supplier", "supplier "+s.code+" is inactive")
	}
	return s, nil
}

func findWarehouse(ctx context.Context, q store.Querier, ref string) (string, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return "", nil
	}
	var id, code string
	var active int64
	err := q.QueryRowContext(ctx, `SELECT id, code, active FROM warehouses WHERE code = ? OR id = ? ORDER BY code = ? DESC LIMIT 1`,
		ref, ref, ref).Scan(&id, &code, &active)
	if errors.Is(err, sql.ErrNoRows) {
		return "", refuse("unknown_warehouse", "no warehouse has the code or id "+ref)
	}
	if err != nil {
		return "", err
	}
	if active == 0 {
		return "", refuse("inactive_warehouse", "warehouse "+code+" is inactive")
	}
	return id, nil
}

func expenseSetting(ctx context.Context, q store.Querier) string {
	var code string
	err := q.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = 'purchase.expense_account'`).Scan(&code)
	if err != nil || strings.TrimSpace(code) == "" {
		return defaultExpenseCode
	}
	return strings.TrimSpace(code)
}

func purchasePrice(ctx context.Context, q store.Querier, itemID string) (int64, bool, error) {
	var n int64
	if err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'item_stock'`).Scan(&n); err != nil || n == 0 {
		return 0, false, err
	}
	var price int64
	err := q.QueryRowContext(ctx, `SELECT purchase_price FROM item_stock WHERE item_id = ?`, itemID).Scan(&price)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	return price, err == nil, err
}

func findAccount(ctx context.Context, q store.Querier, code, where string) (string, error) {
	var id string
	var active, group int64
	err := q.QueryRowContext(ctx, `SELECT id, active, is_group FROM accounts WHERE code = ?`, code).Scan(&id, &active, &group)
	if errors.Is(err, sql.ErrNoRows) {
		return "", refuse("unknown_account", where+"names expense account "+code+", which does not exist")
	}
	if err != nil {
		return "", err
	}
	if active == 0 || group == 1 {
		return "", refuse("bad_account", where+"names expense account "+code+", which is inactive or a group")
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
				i.currency, i.tax_rate_id, i.active
				FROM items i WHERE i.code = ? OR i.id = ? ORDER BY i.code = ? DESC LIMIT 1`, ref, ref, ref).Scan(
				&l.ItemID, &l.Item, &l.Description, &itemCur, &defaultTax, &active)
			if errors.Is(err, sql.ErrNoRows) {
				return nil, refuse("unknown_item", n+"names item "+ref+", which does not exist")
			}
			if err != nil {
				return nil, err
			}
			if active == 0 {
				return nil, refuse("inactive_item", n+"names item "+l.Item+", which is inactive")
			}
			if !hasPrice {
				pp, found, err := purchasePrice(ctx, q, l.ItemID)
				if err != nil {
					return nil, err
				}
				if found && itemCur != currency {
					return nil, refuse("currency_mismatch", n+"item "+l.Item+" is priced in "+itemCur+"; give a unitPrice in "+currency)
				}
				l.UnitPrice = pp
			}
			if strings.TrimSpace(li.ExpenseAccount) == "" {
				code := expenseSetting(ctx, q)
				if l.ExpenseAccountID, err = findAccount(ctx, q, code, n); err != nil {
					return nil, err
				}
				l.ExpenseAccount = code
			}
		} else {
			if li.Description == nil || strings.TrimSpace(*li.Description) == "" {
				return nil, bad("no_description", n+"has no item, so it needs a description")
			}
			if !hasPrice {
				return nil, bad("no_price", n+"has no item, so it needs a unitPrice")
			}
			if strings.TrimSpace(li.ExpenseAccount) == "" {
				code := expenseSetting(ctx, q)
				if l.ExpenseAccountID, err = findAccount(ctx, q, code, n); err != nil {
					return nil, refuse("no_expense_account", n+"has no item and the chart has no usable purchases account "+code+"; add account "+code+" to the chart or pick an item for this line")
				}
				l.ExpenseAccount = code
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
		if code := strings.TrimSpace(li.ExpenseAccount); code != "" {
			if l.ExpenseAccountID, err = findAccount(ctx, q, code, n); err != nil {
				return nil, err
			}
			l.ExpenseAccount = code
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
