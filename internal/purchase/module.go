package purchase

import (
	"database/sql"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/app"
	"github.com/nodemode-ai/formledger/internal/audit"
	"github.com/nodemode-ai/formledger/internal/auth"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/policy"
)

type module struct {
	auth *auth.Service
}

func Module(a *auth.Service) app.Module { return module{a} }

func (module) ID() string { return "purchase" }

func summary(d Doc) map[string]any {
	return map[string]any{"kind": d.Kind, "date": d.Date, "supplier": d.Supplier, "warehouse": d.Warehouse, "lines": d.LineCount,
		"subtotal": d.Subtotal, "taxTotal": d.TaxTotal, "total": d.Total, "currency": d.Currency}
}

func (m module) Mount(r *httpx.Router, d *app.Deps) error {
	st := d.Store
	read := func(h auth.PrincipalHandler) http.HandlerFunc { return m.auth.Require(policy.ReportsRead, h) }
	draft := func(h auth.PrincipalHandler) http.HandlerFunc { return m.auth.Require(policy.PurchaseDraft, h) }

	r.HandleFunc("GET /api/purchase/docs", read(func(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
		f, err := ParseFilter(r.URL.Query().Get)
		if err != nil {
			return err
		}
		docs, next, err := List(r.Context(), st.R, f)
		if err != nil {
			return err
		}
		httpx.JSONZ(w, r, http.StatusOK, map[string]any{"docs": docs, "nextCursor": next})
		return nil
	}))

	r.HandleFunc("GET /api/purchase/docs/{id}", read(func(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
		doc, err := Get(r.Context(), st.R, r.PathValue("id"))
		if err != nil {
			return err
		}
		httpx.JSONZ(w, r, http.StatusOK, doc)
		return nil
	}))

	r.HandleFunc("POST /api/purchase/docs", draft(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in DraftInput
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		var doc Doc
		err := st.Tx(r.Context(), func(tx *sql.Tx) error {
			id, err := Create(r.Context(), tx, in, p.UserID)
			if err != nil {
				return err
			}
			if doc, err = Get(r.Context(), tx, id); err != nil {
				return err
			}
			return m.auth.Record(r, tx, m.auth.Actor(r, p), "purchase.draft_create", "purchase_doc", id, audit.OK, summary(doc))
		})
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusCreated, doc)
		return nil
	}))

	r.HandleFunc("PATCH /api/purchase/docs/{id}", draft(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in DraftInput
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		id := r.PathValue("id")
		var doc Doc
		err := st.Tx(r.Context(), func(tx *sql.Tx) error {
			if err := Update(r.Context(), tx, id, in); err != nil {
				return err
			}
			var err error
			if doc, err = Get(r.Context(), tx, id); err != nil {
				return err
			}
			s := summary(doc)
			s["linesReplaced"] = in.Lines != nil
			return m.auth.Record(r, tx, m.auth.Actor(r, p), "purchase.draft_update", "purchase_doc", id, audit.OK, s)
		})
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, doc)
		return nil
	}))

	r.HandleFunc("DELETE /api/purchase/docs/{id}", draft(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		id := r.PathValue("id")
		err := st.Tx(r.Context(), func(tx *sql.Tx) error {
			if err := Delete(r.Context(), tx, id); err != nil {
				return err
			}
			return m.auth.Record(r, tx, m.auth.Actor(r, p), "purchase.draft_delete", "purchase_doc", id, audit.OK, nil)
		})
		if err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))
	return nil
}
