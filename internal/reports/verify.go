package reports

import (
	"context"
	"database/sql"
	"net/http"
)

type check struct {
	Name     string   `json:"name"`
	OK       bool     `json:"ok"`
	Message  string   `json:"message"`
	EntryIDs []string `json:"entryIds"`
}

type integrity struct {
	OK          bool    `json:"ok"`
	Checks      []check `json:"checks"`
	TotalDebit  int64   `json:"totalDebit"`
	TotalCredit int64   `json:"totalCredit"`
}

var entryChecks = []struct{ name, message, sql string }{
	{"entries_balance", "every posted or cancelled entry has equal debits and credits", `
SELECT e.id FROM journal_entries e JOIN journal_lines l ON l.entry_id = e.id
WHERE ` + counted + ` GROUP BY e.id HAVING SUM(l.debit) <> SUM(l.credit) ORDER BY e.id`},
	{"lines_have_accounts", "every line points at an existing account", `
SELECT DISTINCT l.entry_id FROM journal_lines l LEFT JOIN accounts a ON a.id = l.account_id
WHERE a.id IS NULL ORDER BY l.entry_id`},
	{"posted_have_number_and_period", "every posted or cancelled entry has a number and a period", `
SELECT e.id FROM journal_entries e LEFT JOIN periods p ON p.id = e.period_id
WHERE ` + counted + ` AND (e.number IS NULL OR e.number = '' OR p.id IS NULL) ORDER BY e.id`},
	{"cancelled_have_reversal", "every cancelled entry has a posted reversal that points back at it", `
SELECT e.id FROM journal_entries e LEFT JOIN journal_entries r ON r.id = e.reversed_by_id
WHERE e.status = 'cancelled' AND (r.id IS NULL OR r.status <> 'posted' OR COALESCE(r.reverses_id, '') <> e.id) ORDER BY e.id`},
	{"documents_have_live_entries", "every posted document's entry is still posted; where an entry was cancelled on its own, cancel its document to set it right", `
SELECT e.id FROM journal_entries e WHERE e.status <> 'posted' AND e.id IN (
	SELECT journal_entry_id FROM sales_docs WHERE status = 'posted'
	UNION ALL SELECT journal_entry_id FROM purchase_docs WHERE status = 'posted'
	UNION ALL SELECT journal_entry_id FROM payments WHERE status = 'posted'
	UNION ALL SELECT journal_entry_id FROM payments_made WHERE status = 'posted'
	UNION ALL SELECT journal_entry_id FROM delivery_notes WHERE status = 'posted'
) ORDER BY e.id`},
}

const grandTotalsSQL = `
SELECT COALESCE(SUM(l.debit), 0), COALESCE(SUM(l.credit), 0)
FROM journal_lines l JOIN journal_entries e ON e.id = l.entry_id
WHERE ` + counted

func runCheck(ctx context.Context, db *sql.DB, name, message, query string) (check, error) {
	c := check{Name: name, Message: message, EntryIDs: []string{}}
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return c, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return c, err
		}
		c.EntryIDs = append(c.EntryIDs, id)
	}
	c.OK = len(c.EntryIDs) == 0
	return c, rows.Err()
}

func verify(ctx context.Context, db *sql.DB, _ *http.Request) (any, error) {
	out := &integrity{OK: true, Checks: []check{}}
	for _, ec := range entryChecks {
		c, err := runCheck(ctx, db, ec.name, ec.message, ec.sql)
		if err != nil {
			return nil, err
		}
		out.OK = out.OK && c.OK
		out.Checks = append(out.Checks, c)
	}
	if err := db.QueryRowContext(ctx, grandTotalsSQL).Scan(&out.TotalDebit, &out.TotalCredit); err != nil {
		return nil, err
	}
	totals := check{Name: "grand_totals_agree", Message: "total debits equal total credits over all posted and cancelled entries",
		OK: out.TotalDebit == out.TotalCredit, EntryIDs: []string{}}
	out.OK = out.OK && totals.OK
	out.Checks = append(out.Checks, totals)
	return out, nil
}
