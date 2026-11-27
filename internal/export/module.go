package export

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"

	"github.com/nodemode-ai/formledger/internal/app"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/money"
)

type spec struct {
	path  string
	fixed map[string]string
	rows  string
	parts bool
	top   []string
}

var specs = map[string]spec{
	"quotes":             {path: "/api/sales/docs", fixed: map[string]string{"kind": "quote"}, rows: "docs"},
	"sales-orders":       {path: "/api/sales/docs", fixed: map[string]string{"kind": "order"}, rows: "docs"},
	"sales-invoices":     {path: "/api/sales/docs", fixed: map[string]string{"kind": "invoice"}, rows: "docs"},
	"purchase-orders":    {path: "/api/purchase/docs", fixed: map[string]string{"kind": "order"}, rows: "docs"},
	"purchase-invoices":  {path: "/api/purchase/docs", fixed: map[string]string{"kind": "invoice"}, rows: "docs"},
	"goods-receipts":     {path: "/api/purchase/docs", fixed: map[string]string{"kind": "receipt"}, rows: "docs"},
	"delivery-notes":     {path: "/api/delivery/notes", fixed: map[string]string{"limit": "500"}, rows: "notes"},
	"payments-in":        {path: "/api/sales/payments", rows: "payments"},
	"payments-out":       {path: "/api/purchase/payments", rows: "payments"},
	"customers":          {path: "/api/customers", rows: "customers"},
	"suppliers":          {path: "/api/suppliers", rows: "suppliers"},
	"items":              {path: "/api/items", rows: "items"},
	"tax-rates":          {path: "/api/tax-rates", rows: "taxRates"},
	"warehouses":         {path: "/api/warehouses", rows: "warehouses"},
	"accounts":           {path: "/api/accounts", rows: "accounts"},
	"trial-balance":      {path: "/api/reports/trial-balance", rows: "rows", top: []string{"asOf"}},
	"general-ledger":     {path: "/api/reports/general-ledger", rows: "lines", top: []string{"account", "from", "to"}},
	"receivables-ageing": {path: "/api/receivables/ageing", rows: "rows", top: []string{"asOf", "by"}},
	"payables-ageing":    {path: "/api/payables/ageing", rows: "rows", top: []string{"asOf", "by"}},
	"stock-balance":      {path: "/api/stock/balances", rows: "balances", top: []string{"asOf"}},
	"profit-and-loss":    {path: "/api/reports/profit-and-loss", parts: true, top: []string{"from", "to"}},
	"balance-sheet":      {path: "/api/reports/balance-sheet", parts: true, top: []string{"asOf"}},
}

func Names() []string {
	out := make([]string, 0, len(specs))
	for k := range specs {
		out = append(out, k)
	}
	return out
}

type module struct{}

func Module() app.Module { return module{} }

func (module) ID() string { return "export" }

func (module) Mount(rt *httpx.Router, _ *app.Deps) error {
	rt.HandleFunc("GET /api/export/{file}", func(w http.ResponseWriter, r *http.Request) {
		name, ok := strings.CutSuffix(r.PathValue("file"), ".csv")
		sp, known := specs[name]
		if !ok || !known {
			httpx.Error(w, http.StatusNotFound, "not_found", "no such export")
			return
		}
		body, status, failure := build(rt.Handler(), r, sp)
		if failure != nil {
			h := w.Header()
			h.Set("Content-Type", "application/json; charset=utf-8")
			h.Set("Cache-Control", "no-store")
			w.WriteHeader(status)
			_, _ = w.Write(failure)
			return
		}
		h := w.Header()
		h.Set("Content-Type", "text/csv; charset=utf-8")
		h.Set("Cache-Control", "no-store")
		h.Set("Content-Disposition", `attachment; filename="`+name+"-"+Today()+`.csv"`)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
	})
	return nil
}

func fetch(next http.Handler, outer *http.Request, path string, q url.Values) ([]byte, int) {
	req := outer.Clone(outer.Context())
	req.URL = &url.URL{Path: path, RawQuery: q.Encode()}
	req.RequestURI = req.URL.RequestURI()
	req.Header.Del("Accept-Encoding")
	rec := httptest.NewRecorder()
	next.ServeHTTP(rec, req)
	return rec.Body.Bytes(), rec.Code
}

func build(next http.Handler, r *http.Request, sp spec) ([]byte, int, []byte) {
	q := url.Values{}
	for k, v := range r.URL.Query() {
		if k != "cursor" {
			q[k] = v
		}
	}
	for k, v := range sp.fixed {
		if k == "limit" && q.Get("limit") != "" {
			continue
		}
		q.Set(k, v)
	}
	t := newTable()
	for pages := 0; pages < 100000; pages++ {
		raw, status := fetch(next, r, sp.path, q)
		if status != http.StatusOK {
			return nil, status, raw
		}
		top, ok := ordered(raw)
		if !ok {
			return nil, http.StatusInternalServerError, errBody("the list did not answer an object")
		}
		cur := money.DefaultCurrency
		var prefix []field
		for _, k := range sp.top {
			if v := lookup(top, k); v != nil {
				prefix = append(prefix, field{k, v})
				if sub, ok := ordered(v); ok {
					if c := lookup(sub, "currency"); c != nil {
						var s string
						if json.Unmarshal(c, &s) == nil && s != "" {
							cur = s
						}
					}
				}
			}
		}
		if sp.parts {
			for _, f := range top {
				sec, ok := ordered(f.Raw)
				if !ok || lookup(sec, "lines") == nil {
					continue
				}
				var lines []json.RawMessage
				_ = json.Unmarshal(lookup(sec, "lines"), &lines)
				pre := append(append([]field(nil), prefix...), field{"section", lookup(sec, "type")})
				for _, l := range lines {
					if row, ok := ordered(l); ok {
						t.add(pre, row, cur)
					}
				}
			}
		} else {
			var rows []json.RawMessage
			_ = json.Unmarshal(lookup(top, sp.rows), &rows)
			for _, l := range rows {
				if row, ok := ordered(l); ok {
					t.add(prefix, row, cur)
				}
			}
		}
		next := ""
		for _, k := range []string{"nextCursor", "next"} {
			if v := lookup(top, k); v != nil {
				_ = json.Unmarshal(v, &next)
			}
		}
		if next == "" {
			break
		}
		q.Set("cursor", next)
	}
	if len(t.cols) == 0 {
		t.cols = []string{"empty"}
	}
	out, err := t.bytes()
	if err != nil {
		return nil, http.StatusInternalServerError, errBody("could not write the CSV")
	}
	return out, 0, nil
}

func errBody(msg string) []byte {
	var b bytes.Buffer
	_ = json.NewEncoder(&b).Encode(map[string]any{"error": map[string]string{"code": "internal", "message": msg}})
	return b.Bytes()
}
