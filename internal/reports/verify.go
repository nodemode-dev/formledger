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
}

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
	return out, nil
}
