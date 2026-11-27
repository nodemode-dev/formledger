package purchaseflow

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

func (module) ID() string { return "purchaseflow" }

func (m module) actor(r *http.Request, p *policy.Principal) Actor {
	return Actor{Who: m.auth.Actor(r, p), Peer: m.auth.ClientIP(r)}
}

type body struct {
	Date      string `json:"date"`
	Memo      string `json:"memo"`
	Warehouse string `json:"warehouse"`
}

func readBody(r *http.Request) (body, error) {
	var b body
	if r.ContentLength != 0 {
		if err := httpx.Decode(r, &b); err != nil {
			return b, err
		}
	}
	return b, nil
}

type action func(ctx context.Context, id string, b body, a Actor) (any, error)

func (m module) act(fn action) auth.PrincipalHandler {
	return func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		b, err := readBody(r)
		if err != nil {
			return err
		}
		out, err := fn(r.Context(), r.PathValue("id"), b, m.actor(r, p))
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, out)
		return nil
	}
}

func (m module) Mount(r *httpx.Router, _ *app.Deps) error {
	routes := []struct {
		pattern string
		need    policy.Action
		fn      action
	}{
		{"POST /api/purchase/docs/{id}/confirm", policy.PurchaseDraft, func(ctx context.Context, id string, _ body, a Actor) (any, error) {
			return m.svc.Confirm(ctx, id, a)
		}},
		{"POST /api/purchase/docs/{id}/cancel", policy.PurchaseDraft, func(ctx context.Context, id string, _ body, a Actor) (any, error) {
			return m.svc.Cancel(ctx, id, a)
		}},
		{"POST /api/purchase/docs/{id}/amend", policy.PurchaseDraft, func(ctx context.Context, id string, b body, a Actor) (any, error) {
			return m.svc.Amend(ctx, id, b.Date, a)
		}},
		{"POST /api/purchase/docs/{id}/make-receipt", policy.PurchaseDraft, func(ctx context.Context, id string, b body, a Actor) (any, error) {
			return m.svc.MakeReceipt(ctx, id, b.Warehouse, b.Date, a)
		}},
		{"POST /api/purchase/receipts/{id}/post", policy.StockPost, func(ctx context.Context, id string, _ body, a Actor) (any, error) {
			return m.svc.PostReceipt(ctx, id, a)
		}},
		{"POST /api/purchase/receipts/{id}/cancel", policy.StockPost, func(ctx context.Context, id string, b body, a Actor) (any, error) {
			return m.svc.CancelReceipt(ctx, id, b.Date, b.Memo, a)
		}},
	}
	for _, rt := range routes {
		r.HandleFunc(rt.pattern, m.auth.Require(rt.need, m.act(rt.fn)))
	}
	r.HandleFunc("GET /api/purchase/docs/{id}/chain", m.auth.Require(policy.ReportsRead, func(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
		c, err := m.svc.Chain(r.Context(), r.PathValue("id"))
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, c)
		return nil
	}))
	return nil
}
