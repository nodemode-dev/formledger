package export

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/nodemode-ai/formledger/internal/money"
)

type field struct {
	Key string
	Raw json.RawMessage
}

func ordered(raw json.RawMessage) ([]field, bool) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	t, err := dec.Token()
	if err != nil || t != json.Delim('{') {
		return nil, false
	}
	var out []field
	for dec.More() {
		k, err := dec.Token()
		if err != nil {
			return nil, false
		}
		var v json.RawMessage
		if err := dec.Decode(&v); err != nil {
			return nil, false
		}
		out = append(out, field{k.(string), v})
	}
	return out, true
}

func lookup(fs []field, key string) json.RawMessage {
	for _, f := range fs {
		if f.Key == key {
			return f.Raw
		}
	}
	return nil
}

func snake(s string) string {
	var b strings.Builder
	rs := []rune(s)
	for i, r := range rs {
		if unicode.IsUpper(r) {
			if i > 0 && (unicode.IsLower(rs[i-1]) || unicode.IsDigit(rs[i-1]) || (i+1 < len(rs) && unicode.IsLower(rs[i+1]))) {
				b.WriteByte('_')
			}
			r = unicode.ToLower(r)
		} else if i > 0 && unicode.IsDigit(r) != unicode.IsDigit(rs[i-1]) && unicode.IsLetter(rs[i-1]) != unicode.IsLetter(r) {
			b.WriteByte('_')
		}
		b.WriteRune(r)
	}
	return b.String()
}

var moneyKeys = map[string]bool{
	"debit": true, "credit": true, "balance": true, "amount": true, "total": true, "subtotal": true,
	"taxTotal": true, "salePrice": true, "purchasePrice": true, "unitPrice": true, "unitCost": true,
	"value": true, "lineSubtotal": true, "lineTax": true, "lineTotal": true, "current": true,
	"days1to30": true, "days31to60": true, "days61to90": true, "over90": true, "unallocated": true,
	"allocated": true, "outstanding": true, "opening": true, "closing": true, "itemValueAfter": true,
	"totalDebit": true, "totalCredit": true, "avgCost": true, "averageCost": true, "openAmount": true,
}

func isMoney(key string) bool {
	if moneyKeys[key] {
		return true
	}
	l := strings.ToLower(key)
	return strings.HasSuffix(l, "price") || strings.HasSuffix(l, "amount")
}

var eastern = func() *time.Location {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		return time.Local
	}
	return loc
}()

func Today() string { return time.Now().In(eastern).Format("2006-01-02") }

type cell struct {
	text   string
	isText bool
}

type table struct {
	cols  []string
	index map[string]int
	rows  []map[string]cell
}

func newTable() *table { return &table{index: map[string]int{}} }

func (t *table) col(name string) {
	if _, ok := t.index[name]; !ok {
		t.index[name] = len(t.cols)
		t.cols = append(t.cols, name)
	}
}

func (t *table) add(prefix []field, row []field, currency string) {
	out := map[string]cell{}
	cur := currency
	for _, f := range append(append([]field(nil), prefix...), row...) {
		if f.Key == "currency" {
			var s string
			if json.Unmarshal(f.Raw, &s) == nil && s != "" {
				cur = s
			}
		}
	}
	hasMoney := false
	var put func(prefix string, fs []field)
	put = func(p string, fs []field) {
		for _, f := range fs {
			name := p + snake(f.Key)
			raw := bytes.TrimSpace(f.Raw)
			if len(raw) == 0 {
				continue
			}
			switch raw[0] {
			case '[':
				continue
			case '{':
				if sub, ok := ordered(raw); ok {
					put(name+"_", sub)
				}
				continue
			case 'n':
				t.col(name)
				out[name] = cell{}
			case '"':
				var s string
				_ = json.Unmarshal(raw, &s)
				t.col(name)
				out[name] = cell{s, true}
			case 't', 'f':
				t.col(name)
				out[name] = cell{string(raw), false}
			default:
				t.col(name)
				n, err := strconv.ParseInt(string(raw), 10, 64)
				switch {
				case err == nil && strings.HasSuffix(f.Key, "At"):
					if n == 0 {
						out[name] = cell{}
					} else {
						out[name] = cell{time.UnixMilli(n).In(eastern).Format("2006-01-02"), false}
					}
				case err == nil && isMoney(f.Key):
					hasMoney = true
					out[name] = cell{money.Format(n, cur), false}
				default:
					out[name] = cell{string(raw), false}
				}
			}
		}
	}
	put("", prefix)
	put("", row)
	if hasMoney {
		t.col("currency")
		if _, ok := out["currency"]; !ok {
			out["currency"] = cell{cur, true}
		}
	}
	t.rows = append(t.rows, out)
}

func safe(c cell) string {
	if c.isText && c.text != "" && strings.ContainsRune("=+-@", rune(c.text[0])) {
		return "'" + c.text
	}
	return c.text
}

func (t *table) bytes() ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	w.UseCRLF = true
	if err := w.Write(t.cols); err != nil {
		return nil, err
	}
	rec := make([]string, len(t.cols))
	for _, r := range t.rows {
		for i, c := range t.cols {
			rec[i] = safe(r[c])
		}
		if err := w.Write(rec); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}
