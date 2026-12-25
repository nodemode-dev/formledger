package templates

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/nodemode-ai/formledger/internal/app"
	"github.com/nodemode-ai/formledger/internal/audit"
	"github.com/nodemode-ai/formledger/internal/auth"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/policy"
)

type module struct {
	auth *auth.Service
}

func Module(a *auth.Service) app.Module { return module{auth: a} }

func (module) ID() string { return "templates" }

func canWrite(p *policy.Principal, kind string) error {
	info, ok := kinds[kind]
	if !ok {
		return invalid("bad_kind", "kind must be quote, sales-order, sales-invoice, purchase-order or purchase-invoice")
	}
	if !policy.Can(p, info.draft) {
		return fail(http.StatusForbidden, "forbidden", "you cannot create "+kind+" documents")
	}
	return nil
}

func (m module) Mount(r *httpx.Router, d *app.Deps) error {
	svc := New(d.Store)
	read := func(h auth.PrincipalHandler) http.HandlerFunc { return m.auth.Require(policy.ReportsRead, h) }
	r.HandleFunc("GET /api/templates", read(func(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
		q := r.URL.Query()
		list, err := svc.List(r.Context(), q.Get("kind"), q.Get("q"))
		if err != nil {
			return err
		}
		w.Header().Set("Cache-Control", "no-store")
		httpx.JSON(w, http.StatusOK, map[string]any{"templates": list})
		return nil
	}))
	r.HandleFunc("GET /api/templates/{id}", read(func(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
		t, err := svc.Get(r.Context(), r.PathValue("id"))
		if err != nil {
			return err
		}
		w.Header().Set("Cache-Control", "no-store")
		httpx.JSON(w, http.StatusOK, t)
		return nil
	}))
	write := func(action string, status int, fn func(tx *sql.Tx, r *http.Request, p *policy.Principal) (Template, error)) http.HandlerFunc {
		return read(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
			var out Template
			err := d.Store.Tx(r.Context(), func(tx *sql.Tx) error {
				t, err := fn(tx, r, p)
				if err != nil {
					return err
				}
				out = t
				return m.auth.Record(r, tx, m.auth.Actor(r, p), action, "template", t.ID, audit.OK,
					map[string]any{"kind": t.Kind, "name": t.Name, "lines": len(t.Lines)})
			})
			if err != nil {
				return err
			}
			if status == http.StatusNoContent {
				w.WriteHeader(status)
				return nil
			}
			httpx.JSON(w, status, out)
			return nil
		})
	}
	r.HandleFunc("POST /api/templates", write("template.create", http.StatusCreated, func(tx *sql.Tx, r *http.Request, p *policy.Principal) (Template, error) {
		var in Template
		if err := httpx.Decode(r, &in); err != nil {
			return in, err
		}
		if err := canWrite(p, in.Kind); err != nil {
			return in, err
		}
		return svc.Create(r.Context(), tx, in)
	}))
	r.HandleFunc("PUT /api/templates/{id}", write("template.update", http.StatusOK, func(tx *sql.Tx, r *http.Request, p *policy.Principal) (Template, error) {
		var in Template
		if err := httpx.Decode(r, &in); err != nil {
			return in, err
		}
		if err := canWrite(p, in.Kind); err != nil {
			return in, err
		}
		if before, err := svc.Get(r.Context(), r.PathValue("id")); err == nil && !before.BuiltIn {
			if err := canWrite(p, before.Kind); err != nil {
				return in, err
			}
		}
		return svc.Update(r.Context(), tx, r.PathValue("id"), in)
	}))
	r.HandleFunc("DELETE /api/templates/{id}", write("template.delete", http.StatusNoContent, func(tx *sql.Tx, r *http.Request, p *policy.Principal) (Template, error) {
		before, err := svc.Get(r.Context(), r.PathValue("id"))
		if err != nil {
			return before, err
		}
		if !before.BuiltIn {
			if err := canWrite(p, before.Kind); err != nil {
				return before, err
			}
		}
		return svc.Delete(r.Context(), tx, r.PathValue("id"))
	}))
	r.HandleFunc("POST /api/templates/{id}/use", read(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		t, err := svc.Get(r.Context(), r.PathValue("id"))
		if err != nil {
			return err
		}
		if err := canWrite(p, t.Kind); err != nil {
			return err
		}
		var in struct {
			Date string `json:"date"`
		}
		if r.ContentLength != 0 {
			if err := httpx.Decode(r, &in); err != nil {
				return err
			}
		}
		day := time.Now()
		if in.Date != "" {
			if day, err = time.Parse(time.DateOnly, in.Date); err != nil {
				return fail(http.StatusBadRequest, "bad_date", "date must be a calendar date written YYYY-MM-DD")
			}
		}
		body, err := svc.Use(r.Context(), t, day)
		if err != nil {
			return err
		}
		w.Header().Set("Cache-Control", "no-store")
		httpx.JSON(w, http.StatusOK, body)
		return nil
	}))
	return nil
}
