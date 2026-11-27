package reports

import (
	"context"
	"database/sql"
	"net/http"
	"strconv"

	"github.com/nodemode-ai/formledger/internal/httpx"
)

type ledgerLine struct {
	Date    string `json:"date"`
	Number  string `json:"number"`
	EntryID string `json:"entryId"`
	LineNo  int64  `json:"lineNo"`
	Memo    string `json:"memo"`
	Debit   int64  `json:"debit"`
	Credit  int64  `json:"credit"`
	Balance int64  `json:"balance"`
}

type generalLedger struct {
	Account    account      `json:"account"`
	From       string       `json:"from"`
	To         string       `json:"to"`
	Opening    int64        `json:"opening"`
	Lines      []ledgerLine `json:"lines"`
	Closing    int64        `json:"closing"`
	TotalLines int64        `json:"totalLines"`
	NextCursor string       `json:"nextCursor"`
}

const ledgerTotalsSQL = `
SELECT
	COALESCE(SUM(CASE WHEN e.entry_date < ?1 THEN l.debit - l.credit END), 0),
	COALESCE(SUM(l.debit - l.credit), 0),
	COUNT(CASE WHEN e.entry_date >= ?1 THEN 1 END)
FROM journal_lines l JOIN journal_entries e ON e.id = l.entry_id
WHERE l.account_id = ?2 AND ` + counted + ` AND e.entry_date <= ?3`

const ledgerLinesSQL = `
SELECT entry_date, number, entry_id, line_no, memo, debit, credit, ?4 + running FROM (
	SELECT e.entry_date, COALESCE(e.number, '') AS number, e.id AS entry_id, l.line_no,
		CASE WHEN l.memo <> '' THEN l.memo ELSE e.memo END AS memo, l.debit, l.credit,
		COALESCE(e.posted_at, 0) AS posted_key,
		SUM(l.debit - l.credit) OVER (ORDER BY e.entry_date, COALESCE(e.posted_at, 0), e.id, l.line_no
			ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW) AS running
	FROM journal_lines l JOIN journal_entries e ON e.id = l.entry_id
	WHERE l.account_id = ?2 AND ` + counted + ` AND e.entry_date >= ?1 AND e.entry_date <= ?3
) ORDER BY entry_date, posted_key, entry_id, line_no LIMIT ?5 OFFSET ?6`

func ledger(ctx context.Context, db *sql.DB, r *http.Request) (any, error) {
	q := r.URL.Query()
	from, err := date(r, "from", "0000-01-01")
	if err != nil {
		return nil, err
	}
	to, err := date(r, "to", today())
	if err != nil {
		return nil, err
	}
	if from > to {
		return nil, httpx.Fail(http.StatusBadRequest, "bad_range", "from must not be after to")
	}
	a, err := findAccount(ctx, db, q.Get("account"))
	if err != nil {
		return nil, err
	}
	gl := &generalLedger{Account: a, From: q.Get("from"), To: to, Lines: []ledgerLine{}}
	var total int64
	if err := db.QueryRowContext(ctx, ledgerTotalsSQL, from, a.ID, to).Scan(&gl.Opening, &total, &gl.TotalLines); err != nil {
		return nil, err
	}
	gl.Closing = total
	limit, err := pageSize(q.Get("limit"))
	if err != nil {
		return nil, err
	}
	c, err := httpx.DecodeCursor(q.Get("cursor"))
	if err != nil {
		return nil, err
	}
	rows, err := db.QueryContext(ctx, ledgerLinesSQL, from, a.ID, to, gl.Opening, limit, c.Offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var l ledgerLine
		if err := rows.Scan(&l.Date, &l.Number, &l.EntryID, &l.LineNo, &l.Memo, &l.Debit, &l.Credit, &l.Balance); err != nil {
			return nil, err
		}
		gl.Lines = append(gl.Lines, l)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if next := c.Offset + len(gl.Lines); int64(next) < gl.TotalLines {
		gl.NextCursor = httpx.EncodeCursor(httpx.Cursor{Offset: next})
	}
	return gl, nil
}

func pageSize(v string) (int, error) {
	if v == "" {
		return 200, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 || n > 1000 {
		return 0, httpx.Fail(http.StatusBadRequest, "bad_limit", "limit must be 1 to 1000")
	}
	return n, nil
}
