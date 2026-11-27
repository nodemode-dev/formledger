package taxrates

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

func Module(a *auth.Service) app.Module { return module{auth: a} }

func (module) ID() string { return "taxrates" }

func (m module) Mount(r *httpx.Router, d *app.Deps) error {
	svc := New(d.Store)
	r.HandleFunc("GET /api/tax-rates", m.auth.Require(policy.ReportsRead, func(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
		list, err := svc.List(r.Context(), nil)
		if err != nil {
			return err
		}
		w.Header().Set("Cache-Control", "no-store")
		httpx.JSON(w, http.StatusOK, map[string]any{"taxRates": list})
		return nil
	}))
	r.HandleFunc("POST /api/tax-rates", m.auth.Require(policy.SalesPost, func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in NewTaxRate
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		var out TaxRate
		err := d.Store.Tx(r.Context(), func(tx *sql.Tx) error {
			t, err := svc.Create(r.Context(), tx, in)
			if err != nil {
				return err
			}
			out = t
			return m.auth.Record(r, tx, m.auth.Actor(r, p), "taxrate.create", "tax_rate", t.ID, audit.OK,
				map[string]any{"code": t.Code, "name": t.Name, "rateBp": t.RateBP, "payableAccount": t.PayableAccount})
		})
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusCreated, out)
		return nil
	}))
	r.HandleFunc("PATCH /api/tax-rates/{id}", m.auth.Require(policy.SalesPost, func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in Patch
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		var out TaxRate
		err := d.Store.Tx(r.Context(), func(tx *sql.Tx) error {
			before, after, err := svc.Update(r.Context(), tx, r.PathValue("id"), in)
			if err != nil {
				return err
			}
			out = after
			return m.auth.Record(r, tx, m.auth.Actor(r, p), "taxrate.update", "tax_rate", after.ID, audit.OK,
				map[string]any{"code": after.Code, "name": [2]string{before.Name, after.Name},
					"active": [2]bool{before.Active, after.Active}, "rateBp": [2]int64{before.RateBP, after.RateBP}})
		})
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, out)
		return nil
	}))
	return nil
}
