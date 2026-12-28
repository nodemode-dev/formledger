package printout

import (
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"

	"github.com/nodemode-ai/formledger/internal/app"
	"github.com/nodemode-ai/formledger/internal/httpx"
)

type kindSpec struct {
	side, kind, path, table string
}

var kinds = map[string]kindSpec{
	"quote":            {"sales", "quote", "/api/sales/docs/", "sales_docs"},
	"order":            {"sales", "order", "/api/sales/docs/", "sales_docs"},
	"invoice":          {"sales", "invoice", "/api/sales/docs/", "sales_docs"},
	"purchase-order":   {"purchase", "order", "/api/purchase/docs/", "purchase_docs"},
	"purchase-invoice": {"purchase", "invoice", "/api/purchase/docs/", "purchase_docs"},
	"goods-receipt":    {"purchase", "receipt", "/api/purchase/docs/", "purchase_docs"},
}

type module struct{}

func Module() app.Module { return module{} }

func (module) ID() string { return "printout" }

func (module) Mount(rt *httpx.Router, d *app.Deps) error {
	db := d.Store.R
	rt.HandleFunc("GET /api/print/{kind}/{file}", func(w http.ResponseWriter, r *http.Request) {
		ref, isPDF := strings.CutSuffix(r.PathValue("file"), ".pdf")
		if r.PathValue("kind") == "statement" && isPDF && ref != "" {
			q := r.URL.Query()
			q.Set("customer", ref)
			raw, status := fetchQ(rt.Handler(), r, "/api/receivables/statement", q)
			if status != http.StatusOK {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(status)
				_, _ = w.Write(raw)
				return
			}
			company, err := companyName(w, r, db)
			if err != nil {
				httpx.Error(w, http.StatusInternalServerError, "internal", "the company name could not be read")
				return
			}
			st, err := DecodeStatement(raw, company)
			var body []byte
			var by, note string
			if err == nil {
				body, by, note, err = RenderStatement(st, r.URL.Query().Get("renderer") == "plain")
			}
			if err != nil {
				httpx.Error(w, http.StatusInternalServerError, "internal", "the PDF could not be drawn")
				return
			}
			w.Header().Set("X-FormLedger-Renderer", by)
			setNote(w, note)
			w.Header().Set("Content-Type", "application/pdf")
			w.Header().Set("Content-Disposition", `attachment; filename="statement-`+safeName(st.Customer.Code)+`-`+safeName(st.To)+`.pdf"`)
			_, _ = w.Write(body)
			return
		}
		ks, ok := kinds[r.PathValue("kind")]
		if !ok || !isPDF || ref == "" {
			httpx.Error(w, http.StatusNotFound, "not_found", "print kind is one of quote, order, invoice, purchase-order, purchase-invoice, goods-receipt, and the file ends in .pdf")
			return
		}
		id := ref
		var byNumber string
		if err := db.QueryRowContext(r.Context(), `SELECT id FROM `+ks.table+` WHERE number = ? AND kind = ?`, ref, ks.kind).Scan(&byNumber); err == nil {
			id = byNumber
		} else if err != sql.ErrNoRows {
			httpx.Error(w, http.StatusInternalServerError, "internal", "the document could not be found")
			return
		}
		raw, status := fetch(rt.Handler(), r, ks.path+url.PathEscape(id))
		if status != http.StatusOK {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_, _ = w.Write(raw)
			return
		}
		company, err := companyName(w, r, db)
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal", "the company name could not be read")
			return
		}
		doc, err := Decode(raw, ks.side, company)
		if err != nil || doc.Kind != ks.kind {
			httpx.Error(w, http.StatusNotFound, "not_found", "no "+r.PathValue("kind")+" with that id or number")
			return
		}
		body, by, note, err := Render(doc, r.URL.Query().Get("renderer") == "plain")
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal", "the PDF could not be drawn")
			return
		}
		w.Header().Set("X-FormLedger-Renderer", by)
		setNote(w, note)
		name := doc.Number
		if name == "" {
			name = doc.Kind + "-draft"
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", `attachment; filename="`+safeName(name)+`.pdf"`)
		_, _ = w.Write(body)
	})
	return nil
}

const companyHeader = "X-FormLedger-Company"

func companyName(w http.ResponseWriter, r *http.Request, db *sql.DB) (string, error) {
	var v string
	err := db.QueryRowContext(r.Context(), `SELECT value FROM settings WHERE key = 'instance.name'`).Scan(&v)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	if v = strings.TrimSpace(v); v == "" {
		w.Header().Set(companyHeader, "missing")
	}
	return v, nil
}

func setNote(w http.ResponseWriter, note string) {
	if note != "" {
		w.Header().Set("X-FormLedger-Renderer-Note", url.PathEscape(note))
	}
}

func safeName(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	return b.String()
}

func fetch(next http.Handler, outer *http.Request, path string) ([]byte, int) {
	return fetchQ(next, outer, path, nil)
}

func fetchQ(next http.Handler, outer *http.Request, path string, q url.Values) ([]byte, int) {
	req := outer.Clone(outer.Context())
	req.URL = &url.URL{Path: path, RawQuery: q.Encode()}
	req.RequestURI = req.URL.RequestURI()
	req.Header.Del("Accept-Encoding")
	rec := httptest.NewRecorder()
	next.ServeHTTP(rec, req)
	return rec.Body.Bytes(), rec.Code
}
