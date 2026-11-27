package receivables

import (
	"context"
	"database/sql"
	"net/http"
)

type openInvoice struct {
	ID          string `json:"id"`
	Number      string `json:"number"`
	Date        string `json:"date"`
	DueDate     string `json:"dueDate"`
	Total       int64  `json:"total"`
	Allocated   int64  `json:"allocated"`
	Outstanding int64  `json:"outstanding"`
	DaysPastDue int64  `json:"daysPastDue"`
}

type openPayment struct {
	ID          string `json:"id"`
	Number      string `json:"number"`
	Date        string `json:"date"`
	Amount      int64  `json:"amount"`
	Allocated   int64  `json:"allocated"`
	Unallocated int64  `json:"unallocated"`
}

type customerPosition struct {
	Customer    customer      `json:"customer"`
	AsOf        string        `json:"asOf"`
	Currency    string        `json:"currency"`
	Outstanding int64         `json:"outstanding"`
	Unallocated int64         `json:"unallocated"`
	Balance     int64         `json:"balance"`
	Invoices    []openInvoice `json:"invoices"`
	Payments    []openPayment `json:"payments"`
}

const positionTotalsSQL = `WITH ` + liveCTE + `,
o AS (SELECT COALESCE(SUM(outstanding), 0) AS v FROM open_inv WHERE customer_id = ?4),
u AS (SELECT COALESCE(SUM(unallocated), 0) AS v FROM open_pay WHERE customer_id = ?4)
SELECT o.v, u.v, o.v - u.v, ?3 FROM o, u`

const positionInvoicesSQL = `WITH ` + liveCTE + `
SELECT id, number, doc_date, due_date, total, allocated, outstanding,
	MAX(0, CAST(julianday(?3) - julianday(due_date) AS INTEGER))
FROM open_inv WHERE customer_id = ?4 AND outstanding <> 0
ORDER BY due_date, number, id`

const positionPaymentsSQL = `WITH ` + liveCTE + `
SELECT id, number, pay_date, amount, allocated, unallocated
FROM open_pay WHERE customer_id = ?4 AND unallocated <> 0
ORDER BY pay_date, number, id`

func position(ctx context.Context, db *sql.DB, r *http.Request) (any, error) {
	c, err := findCustomer(ctx, db, r.PathValue("id"))
	if err != nil {
		return nil, err
	}
	asOf, err := date(r, "asOf", allTime)
	if err != nil {
		return nil, err
	}
	day := today()
	if asOf != allTime {
		day = asOf
	}
	args := []any{asOf, endOfDayMS(asOf), day, c.ID}
	p := &customerPosition{Customer: c, Currency: c.Currency, Invoices: []openInvoice{}, Payments: []openPayment{}}
	if err := db.QueryRowContext(ctx, positionTotalsSQL, args...).Scan(&p.Outstanding, &p.Unallocated, &p.Balance, &p.AsOf); err != nil {
		return nil, err
	}
	rows, err := db.QueryContext(ctx, positionInvoicesSQL, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var i openInvoice
		if err := rows.Scan(&i.ID, &i.Number, &i.Date, &i.DueDate, &i.Total, &i.Allocated, &i.Outstanding, &i.DaysPastDue); err != nil {
			return nil, err
		}
		p.Invoices = append(p.Invoices, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	prows, err := db.QueryContext(ctx, positionPaymentsSQL, args...)
	if err != nil {
		return nil, err
	}
	defer prows.Close()
	for prows.Next() {
		var o openPayment
		if err := prows.Scan(&o.ID, &o.Number, &o.Date, &o.Amount, &o.Allocated, &o.Unallocated); err != nil {
			return nil, err
		}
		p.Payments = append(p.Payments, o)
	}
	return p, prows.Err()
}
