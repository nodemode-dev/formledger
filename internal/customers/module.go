package customers

import (
	"database/sql"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/app"
	"github.com/nodemode-ai/formledger/internal/audit"
	"github.com/nodemode-ai/formledger/internal/auth"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/policy"
	"github.com/nodemode-ai/formledger/internal/store"
)

type module struct {
	svc  *Service
	st   *store.Store
	auth *auth.Service
}

func Module(st *store.Store, a *auth.Service) app.Module {
	return module{svc: New(st), st: st, auth: a}
}

func (module) ID() string { return "customers" }

func (m module) Mount(r *httpx.Router, _ *app.Deps) error {
	r.HandleFunc("GET /api/customers", m.auth.Require(policy.ReportsRead, m.list))
	r.HandleFunc("POST /api/customers", m.auth.Require(policy.SalesDraft, m.create))
	r.HandleFunc("GET /api/customers/{id}", m.auth.Require(policy.ReportsRead, m.get))
	r.HandleFunc("PATCH /api/customers/{id}", m.auth.Require(policy.SalesDraft, m.update))
	return nil
}

func (m module) list(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
	f, err := ParseFilter(r.URL.Query().Get)
	if err != nil {
		return err
	}
	list, next, err := m.svc.List(r.Context(), nil, f)
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"customers": list, "next": next})
	return nil
}

func (m module) get(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
	c, err := m.svc.Get(r.Context(), nil, r.PathValue("id"))
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, c)
	return nil
}

func (m module) create(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	var in NewCustomer
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	var out Customer
	err := m.st.Tx(r.Context(), func(tx *sql.Tx) error {
		c, err := m.svc.Create(r.Context(), tx, in)
		if err != nil {
			return err
		}
		out = c
		return m.auth.Record(r, tx, m.auth.Actor(r, p), "customer.create", "customer", c.ID, audit.OK,
			map[string]any{"code": c.Code, "name": c.Name, "currency": c.Currency, "receivableAccount": c.ReceivableCode, "paymentTermsDays": c.PaymentTermsDays})
	})
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusCreated, out)
	return nil
}

func (m module) update(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	var in Patch
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	var out Customer
	err := m.st.Tx(r.Context(), func(tx *sql.Tx) error {
		before, after, err := m.svc.Update(r.Context(), tx, r.PathValue("id"), in)
		if err != nil {
			return err
		}
		out = after
		return m.auth.Record(r, tx, m.auth.Actor(r, p), "customer.update", "customer", after.ID, audit.OK,
			map[string]any{"code": after.Code, "changes": Changes(before, after)})
	})
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, out)
	return nil
}
