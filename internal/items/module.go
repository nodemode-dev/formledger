package items

import (
	"database/sql"
	"net/http"
	"strconv"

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

func (module) ID() string { return "items" }

func (m module) Mount(r *httpx.Router, d *app.Deps) error {
	svc := New(d.Store)
	r.HandleFunc("GET /api/items", m.auth.Require(policy.ReportsRead, func(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
		q := r.URL.Query()
		f := Filter{Q: q.Get("q"), Cursor: q.Get("cursor")}
		switch q.Get("active") {
		case "":
		case "1", "true":
			t := true
			f.Active = &t
		case "0", "false":
			t := false
			f.Active = &t
		default:
			return httpx.Fail(http.StatusBadRequest, "bad_active", "active must be 1 or 0")
		}
		if l := q.Get("limit"); l != "" {
			n, err := strconv.Atoi(l)
			if err != nil || n < 1 {
				return httpx.Fail(http.StatusBadRequest, "bad_limit", "limit must be a positive whole number")
			}
			f.Limit = n
		}
		list, next, err := svc.List(r.Context(), f)
		if err != nil {
			return err
		}
		w.Header().Set("Cache-Control", "no-store")
		httpx.JSON(w, http.StatusOK, map[string]any{"items": list, "nextCursor": next})
		return nil
	}))
	r.HandleFunc("GET /api/items/{id}", m.auth.Require(policy.ReportsRead, func(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
		it, err := svc.Get(r.Context(), nil, r.PathValue("id"))
		if err != nil {
			return err
		}
		w.Header().Set("Cache-Control", "no-store")
		httpx.JSON(w, http.StatusOK, it)
		return nil
	}))
	r.HandleFunc("POST /api/items", m.auth.Require(policy.SalesPost, func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in NewItem
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		var out Item
		err := d.Store.Tx(r.Context(), func(tx *sql.Tx) error {
			it, err := svc.Create(r.Context(), tx, in)
			if err != nil {
				return err
			}
			out = it
			return m.auth.Record(r, tx, m.auth.Actor(r, p), "item.create", "item", it.ID, audit.OK,
				map[string]any{"code": it.Code, "name": it.Name, "salePrice": it.SalePrice, "currency": it.Currency,
					"incomeAccount": it.IncomeAccount, "taxRate": it.TaxRate})
		})
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusCreated, out)
		return nil
	}))
	r.HandleFunc("PATCH /api/items/{id}", m.auth.Require(policy.SalesPost, func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in Patch
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		var out Item
		err := d.Store.Tx(r.Context(), func(tx *sql.Tx) error {
			before, after, err := svc.Update(r.Context(), tx, r.PathValue("id"), in)
			if err != nil {
				return err
			}
			out = after
			return m.auth.Record(r, tx, m.auth.Actor(r, p), "item.update", "item", after.ID, audit.OK,
				map[string]any{"code": after.Code, "name": [2]string{before.Name, after.Name},
					"salePrice": [2]int64{before.SalePrice, after.SalePrice}, "unit": [2]string{before.Unit, after.Unit},
					"incomeAccount": [2]string{before.IncomeAccount, after.IncomeAccount},
					"taxRate":       [2]string{before.TaxRate, after.TaxRate}, "active": [2]bool{before.Active, after.Active}})
		})
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, out)
		return nil
	}))
	return nil
}
