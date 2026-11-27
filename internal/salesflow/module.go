package salesflow

import (
	"context"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/app"
	"github.com/nodemode-ai/formledger/internal/auth"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/policy"
	"github.com/nodemode-ai/formledger/internal/store"
)

type module struct {
	svc  *Service
	auth *auth.Service
}

func Module(st *store.Store, a *auth.Service) app.Module {
	return module{New(st, a.Audit()), a}
}

func (module) ID() string { return "salesflow" }

func (m module) actor(r *http.Request, p *policy.Principal) Actor {
	return Actor{Who: m.auth.Actor(r, p), Peer: m.auth.ClientIP(r)}
}

type dateBody struct {
	Date string `json:"date"`
}

func readDate(r *http.Request) (string, error) {
	var b dateBody
	if r.ContentLength != 0 {
		if err := httpx.Decode(r, &b); err != nil {
			return "", err
		}
	}
	return b.Date, nil
}

func (m module) act(fn func(ctx context.Context, r *http.Request, a Actor) (any, error)) auth.PrincipalHandler {
	return func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		out, err := fn(r.Context(), r, m.actor(r, p))
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, out)
		return nil
	}
}

func (m module) Mount(r *httpx.Router, _ *app.Deps) error {
	r.HandleFunc("POST /api/sales/docs/{id}/confirm", m.auth.Require(policy.SalesDraft, m.act(func(ctx context.Context, r *http.Request, a Actor) (any, error) {
		return m.svc.Confirm(ctx, r.PathValue("id"), a)
	})))
	r.HandleFunc("POST /api/sales/docs/{id}/cancel", m.auth.Require(policy.SalesDraft, m.act(func(ctx context.Context, r *http.Request, a Actor) (any, error) {
		return m.svc.Cancel(ctx, r.PathValue("id"), a)
	})))
	r.HandleFunc("POST /api/sales/docs/{id}/make-order", m.auth.Require(policy.SalesDraft, m.act(func(ctx context.Context, r *http.Request, a Actor) (any, error) {
		date, err := readDate(r)
		if err != nil {
			return nil, err
		}
		again := r.URL.Query().Get("again") == "1"
		return m.svc.MakeOrder(ctx, r.PathValue("id"), date, again, a)
	})))
	r.HandleFunc("POST /api/sales/docs/{id}/amend", m.auth.Require(policy.SalesDraft, m.act(func(ctx context.Context, r *http.Request, a Actor) (any, error) {
		date, err := readDate(r)
		if err != nil {
			return nil, err
		}
		return m.svc.Amend(ctx, r.PathValue("id"), date, a)
	})))
	r.HandleFunc("GET /api/sales/docs/{id}/chain", m.auth.Require(policy.ReportsRead, func(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
		c, err := m.svc.Chain(r.Context(), r.PathValue("id"))
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, c)
		return nil
	}))
	return nil
}
