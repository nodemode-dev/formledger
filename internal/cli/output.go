package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

func printJSON(w io.Writer, raw json.RawMessage) error {
	var buf bytes.Buffer
	if err := json.Indent(&buf, raw, "", "  "); err != nil {
		_, err = w.Write(append(raw, '\n'))
		return err
	}
	buf.WriteByte('\n')
	_, err := w.Write(buf.Bytes())
	return err
}

func printTable(w io.Writer, head []string, rows [][]string) error {
	tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, strings.Join(head, "\t"))
	for _, r := range rows {
		fmt.Fprintln(tw, strings.Join(r, "\t"))
	}
	return tw.Flush()
}

func decode(raw json.RawMessage, v any) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if err := d.Decode(v); err != nil {
		return plain("the server's answer was not the expected shape: %v", err)
	}
	return nil
}

func listOf(raw json.RawMessage, keys ...string) []map[string]any {
	var arr []map[string]any
	if decode(raw, &arr) == nil {
		return arr
	}
	var obj map[string]json.RawMessage
	if decode(raw, &obj) != nil {
		return nil
	}
	for _, k := range keys {
		if v, ok := obj[k]; ok && decode(v, &arr) == nil {
			return arr
		}
	}
	return nil
}

func totalsOf(raw json.RawMessage, currency string) []map[string]any {
	if t := listOf(raw, "totals"); len(t) > 0 {
		return t
	}
	return []map[string]any{{"currency": currency}}
}

func totalLabel(label string, t map[string]any, of int) string {
	if of > 1 {
		return label + " " + str(t, "currency")
	}
	return label
}

func str(m map[string]any, keys ...string) string {
	for _, k := range keys {
		switch v := m[k].(type) {
		case string:
			return v
		case json.Number:
			return v.String()
		case bool:
			if v {
				return "yes"
			}
			return "no"
		}
	}
	return ""
}

func minor(m map[string]any, key string) int64 {
	if n, ok := m[key].(json.Number); ok {
		v, err := n.Int64()
		if err == nil {
			return v
		}
	}
	return 0
}
