package cli

import (
	"encoding/json"
	"net/url"
	"strings"

	"github.com/nodemode-ai/formledger/internal/money"
)

func journalVerbs() []verb {
	return []verb{
		{"new", "--date D [--memo M] [--currency XXX] [--post] LINE...", "create a draft; a LINE is CODE:debit:AMOUNT or CODE:credit:AMOUNT; --post also posts it", journalNew},
		{"list", "[--status S] [--from D] [--to D] [--limit N] [--cursor C]", "list entries", journalList},
		{"show", "ID", "show one entry with its lines", journalShow},
		{"delete", "ID", "delete a draft", journalDelete},
	}
}

func postVerb() verb {
	return verb{"post", "ID", "post a draft entry", func(e *env, args []string) error {
		pos, err := e.parse(e.flags("post"), args, 1, 1)
		if err != nil {
			return err
		}
		return e.call("POST", "/api/journal/"+url.PathEscape(pos[0])+"/post", nil, map[string]any{}, e.entryTable)
	}}
}

func cancelVerb() verb {
	return verb{"cancel", "ID [--date D] [--memo M]", "cancel a posted entry; the server posts a reversal on D (default: today, US Eastern)", func(e *env, args []string) error {
		fs := e.flags("cancel")
		date := fs.String("date", "", "date of the reversal, YYYY-MM-DD")
		memo := fs.String("memo", "", "memo of the reversal")
		pos, err := e.parse(fs, args, 1, 1)
		if err != nil {
			return err
		}
		body := map[string]any{}
		if *date != "" {
			body["date"] = *date
		}
		if *memo != "" {
			body["memo"] = *memo
		}
		return e.call("POST", "/api/journal/"+url.PathEscape(pos[0])+"/cancel", nil, body, func(raw json.RawMessage) error {
			var m map[string]json.RawMessage
			if err := decode(raw, &m); err != nil {
				return err
			}
			if err := e.entryTable(m["entry"]); err != nil {
				return err
			}
			return e.entryTable(m["reversal"])
		})
	}}
}

type lineIn struct {
	Account string `json:"account"`
	Debit   int64  `json:"debit"`
	Credit  int64  `json:"credit"`
}

func parseLine(s, currency string) (lineIn, error) {
	parts := strings.Split(s, ":")
	if len(parts) != 3 || parts[0] == "" {
		return lineIn{}, badUsage("line %q is not CODE:debit:AMOUNT or CODE:credit:AMOUNT", s)
	}
	amount, err := money.Parse(parts[2], currency)
	if err != nil {
		return lineIn{}, badUsage("line %q: %v", s, err)
	}
	if amount <= 0 {
		return lineIn{}, badUsage("line %q: the amount must be more than zero", s)
	}
	l := lineIn{Account: parts[0]}
	switch strings.ToLower(parts[1]) {
	case "debit", "dr", "d":
		l.Debit = amount
	case "credit", "cr", "c":
		l.Credit = amount
	default:
		return lineIn{}, badUsage("line %q: the side must be debit or credit", s)
	}
	return l, nil
}

func journalNew(e *env, args []string) error {
	fs := e.flags("journal new")
	date := fs.String("date", "", "entry date, YYYY-MM-DD")
	memo := fs.String("memo", "", "memo")
	currency := fs.String("currency", money.DefaultCurrency, "ISO 4217 code of the entry")
	post := fs.Bool("post", false, "post the draft once it is created")
	pos, err := e.parse(fs, args, 1, -1)
	if err != nil {
		return err
	}
	if *date == "" {
		return badUsage("--date is required")
	}
	cur := strings.ToUpper(*currency)
	lines := make([]lineIn, 0, len(pos))
	for _, s := range pos {
		l, err := parseLine(s, cur)
		if err != nil {
			return err
		}
		lines = append(lines, l)
	}
	c, err := e.api()
	if err != nil {
		return err
	}
	body := map[string]any{"date": *date, "memo": *memo, "currency": cur, "lines": lines}
	raw, err := c.Do("POST", "/api/journal", nil, body)
	if err != nil {
		return err
	}
	if *post {
		var draft map[string]any
		if err := decode(raw, &draft); err != nil {
			return err
		}
		id := entryID(draft)
		if id == "" {
			return plain("the server made a draft but did not say its id; post it with formledger cli post ID")
		}
		if raw, err = c.Do("POST", "/api/journal/"+url.PathEscape(id)+"/post", nil, map[string]any{}); err != nil {
			return plain("the draft %s was saved but not posted: %v", id, err)
		}
	}
	return e.show(raw, func() error { return e.entryTable(raw) })
}

func entryID(m map[string]any) string {
	if id := str(m, "id"); id != "" {
		return id
	}
	if inner, ok := m["entry"].(map[string]any); ok {
		return str(inner, "id")
	}
	return ""
}

func journalList(e *env, args []string) error {
	fs := e.flags("journal list")
	q := url.Values{}
	vals := map[string]*string{}
	for _, k := range []string{"status", "from", "to", "limit", "cursor"} {
		vals[k] = fs.String(k, "", k)
	}
	if _, err := e.parse(fs, args, 0, 0); err != nil {
		return err
	}
	for k, v := range vals {
		if *v != "" {
			q.Set(k, *v)
		}
	}
	return e.call("GET", "/api/journal", q, nil, func(raw json.RawMessage) error {
		var rows [][]string
		for _, j := range listOf(raw, "entries", "items", "journal") {
			rows = append(rows, []string{str(j, "number"), str(j, "date", "entryDate"), str(j, "status"), str(j, "memo"), str(j, "id")})
		}
		return printTable(e.out, []string{"NUMBER", "DATE", "STATUS", "MEMO", "ID"}, rows)
	})
}

func journalShow(e *env, args []string) error {
	pos, err := e.parse(e.flags("journal show"), args, 1, 1)
	if err != nil {
		return err
	}
	return e.call("GET", "/api/journal/"+url.PathEscape(pos[0]), nil, nil, e.entryTable)
}

func journalDelete(e *env, args []string) error {
	pos, err := e.parse(e.flags("journal delete"), args, 1, 1)
	if err != nil {
		return err
	}
	return e.call("DELETE", "/api/journal/"+url.PathEscape(pos[0]), nil, nil, nil)
}

func (e *env) entryTable(raw json.RawMessage) error {
	var m map[string]any
	if err := decode(raw, &m); err != nil {
		return err
	}
	if inner, ok := m["entry"].(map[string]any); ok {
		if _, has := m["lines"]; !has {
			m = inner
		}
	}
	cur := orText(str(m, "currency"), money.DefaultCurrency)
	var rows [][]string
	if ls, ok := m["lines"].([]any); ok {
		for _, x := range ls {
			l, _ := x.(map[string]any)
			rows = append(rows, []string{str(l, "account", "accountCode", "code", "accountId"), amount(minor(l, "debit"), cur), amount(minor(l, "credit"), cur), str(l, "memo")})
		}
	}
	head := []string{"ACCOUNT", "DEBIT", "CREDIT", "MEMO"}
	if _, err := e.out.Write([]byte(strings.Join([]string{orText(str(m, "number"), "(draft)"), str(m, "date", "entryDate"), str(m, "status"), cur, str(m, "memo"), str(m, "id")}, "  ") + "\n")); err != nil {
		return err
	}
	return printTable(e.out, head, rows)
}

func amount(v int64, cur string) string {
	if v == 0 {
		return ""
	}
	return money.Format(v, cur)
}
