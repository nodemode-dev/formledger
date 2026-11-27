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

type kind int

const (
	kText kind = iota
	kDate
	kMoney
	kInteger
	kQuantity
)

type col struct {
	name string
	kind kind
}

func declare(spec string) []col {
	var out []col
	for _, w := range strings.Fields(spec) {
		k := kText
		switch w[len(w)-1] {
		case '@':
			k = kDate
		case '*':
			k = kMoney
		case '#':
			k = kInteger
		case '%':
			k = kQuantity
		}
		if k != kText {
			w = w[:len(w)-1]
		}
		out = append(out, col{w, k})
	}
	return out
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
	cols  []col
	index map[string]int
	rows  []map[string]cell
}

func newTable(cols []col) *table {
	t := &table{cols: cols, index: map[string]int{}}
	for i, c := range cols {
		t.index[c.name] = i
	}
	return t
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
				if _, ok := t.index[name]; ok {
					out[name] = cell{}
				}
			case '"':
				i, ok := t.index[name]
				if !ok {
					continue
				}
				var s string
				_ = json.Unmarshal(raw, &s)
				out[name] = cell{s, t.cols[i].kind == kText}
			case 't', 'f':
				if _, ok := t.index[name]; ok {
					out[name] = cell{string(raw), false}
				}
			default:
				i, ok := t.index[name]
				if !ok {
					continue
				}
				n, err := strconv.ParseInt(string(raw), 10, 64)
				switch {
				case err == nil && t.cols[i].kind == kDate:
					if n == 0 {
						out[name] = cell{}
					} else {
						out[name] = cell{time.UnixMilli(n).In(eastern).Format("2006-01-02"), false}
					}
				case err == nil && t.cols[i].kind == kMoney:
					out[name] = cell{money.Format(n, cur), false}
				default:
					out[name] = cell{string(raw), false}
				}
			}
		}
	}
	put("", prefix)
	put("", row)
	if _, declared := t.index["currency"]; declared {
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
	head := make([]string, len(t.cols))
	for i, c := range t.cols {
		head[i] = c.name
	}
	if err := w.Write(head); err != nil {
		return nil, err
	}
	rec := make([]string, len(t.cols))
	for _, r := range t.rows {
		for i, c := range t.cols {
			rec[i] = safe(r[c.name])
		}
		if err := w.Write(rec); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}
