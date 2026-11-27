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
	cols  []col
}

const (
	stamps     = "created_by created_at@ posted_by posted_at@ cancelled_by cancelled_at@"
	salesCols  = "id kind number date@ due_date@ customer_id customer customer_name currency status source_id amends_id subtotal* tax_total* total* journal_entry_id memo " + stamps + " line_count#"
	buyCols    = "id kind number date@ due_date@ supplier_id supplier supplier_name currency status source_id amends_id warehouse_id warehouse supplier_ref subtotal* tax_total* total* journal_entry_id memo " + stamps + " line_count#"
	payInCols  = "id number date@ customer_id customer currency amount* deposit_account_id deposit status journal_entry_id memo " + stamps + " allocated* unallocated*"
	payOutCols = "id number date@ supplier_id supplier currency amount* paid_from_account_id paid_from status journal_entry_id memo " + stamps + " allocated* unallocated*"
	ageCols    = "current* days_1_to_30* days_31_to_60* days_61_to_90* over_90* unallocated* total*"
)

var specs = map[string]spec{
	"quotes":            {path: "/api/sales/docs", fixed: map[string]string{"kind": "quote"}, rows: "docs", cols: declare(salesCols)},
	"sales-orders":      {path: "/api/sales/docs", fixed: map[string]string{"kind": "order"}, rows: "docs", cols: declare(salesCols)},
	"sales-invoices":    {path: "/api/sales/docs", fixed: map[string]string{"kind": "invoice"}, rows: "docs", cols: declare(salesCols)},
	"purchase-orders":   {path: "/api/purchase/docs", fixed: map[string]string{"kind": "order"}, rows: "docs", cols: declare(buyCols)},
	"purchase-invoices": {path: "/api/purchase/docs", fixed: map[string]string{"kind": "invoice"}, rows: "docs", cols: declare(buyCols)},
	"goods-receipts":    {path: "/api/purchase/docs", fixed: map[string]string{"kind": "receipt"}, rows: "docs", cols: declare(buyCols)},
	"delivery-notes": {path: "/api/delivery/notes", fixed: map[string]string{"limit": "500"}, rows: "notes",
		cols: declare("id number date@ sales_order_id customer_id warehouse_id status journal_entry_id memo " + stamps + " value* currency")},
	"payments-in":  {path: "/api/sales/payments", rows: "payments", cols: declare(payInCols)},
	"payments-out": {path: "/api/purchase/payments", rows: "payments", cols: declare(payOutCols)},
	"customers": {path: "/api/customers", rows: "customers",
		cols: declare("id code name email phone address tax_id currency receivable_account_id receivable_account payment_terms_days# active# created_at@ updated_at@")},
	"suppliers": {path: "/api/suppliers", rows: "suppliers",
		cols: declare("id code name email phone address tax_id currency payable_account_id payable_account payment_terms_days# active# created_at@ updated_at@")},
	"items": {path: "/api/items", rows: "items",
		cols: declare("id code name description unit sale_price* currency income_account_id income_account tax_rate_id tax_rate active# created_at@ updated_at@")},
	"tax-rates": {path: "/api/tax-rates", rows: "taxRates",
		cols: declare("id code name rate_bp# payable_account_id payable_account active# created_at@ updated_at@")},
	"warehouses": {path: "/api/warehouses", rows: "warehouses", cols: declare("id code name active# created_at@ updated_at@")},
	"accounts": {path: "/api/accounts", rows: "accounts",
		cols: declare("id code name type parent_id parent_code is_group# currency active# created_at@ updated_at@")},
	"trial-balance": {path: "/api/reports/trial-balance", rows: "rows", top: []string{"asOf"},
		cols: declare("as_of@ account_id code name type currency is_group# parent_id debit* credit*")},
	"general-ledger": {path: "/api/reports/general-ledger", rows: "lines", top: []string{"account", "from", "to"},
		cols: declare("account_account_id account_code account_name account_type account_currency account_is_group# from@ to@ date@ number entry_id line_no# memo debit* credit* balance* currency")},
	"receivables-ageing": {path: "/api/receivables/ageing", rows: "rows", top: []string{"asOf", "by"},
		cols: declare("as_of@ by customer_id code name currency " + ageCols)},
	"payables-ageing": {path: "/api/payables/ageing", rows: "rows", top: []string{"asOf", "by"},
		cols: declare("as_of@ by supplier_id code name currency " + ageCols)},
	"stock-balance": {path: "/api/stock/balances", rows: "balances", top: []string{"asOf"},
		cols: declare("as_of@ item_id item_code item_name warehouse_id warehouse_code qty_milli%")},
	"profit-and-loss": {path: "/api/reports/profit-and-loss", parts: true, top: []string{"from", "to"},
		cols: declare("from@ to@ section account_id code name currency amount*")},
	"balance-sheet": {path: "/api/reports/balance-sheet", parts: true, top: []string{"asOf"},
		cols: declare("as_of@ section account_id code name currency amount*")},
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
	t := newTable(sp.cols)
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
