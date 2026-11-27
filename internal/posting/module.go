package posting

import (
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

func (module) ID() string { return "posting" }

func (m module) actor(r *http.Request, p *policy.Principal) Actor {
	return Actor{Who: m.auth.Actor(r, p), Peer: m.auth.ClientIP(r)}
}

type cancelBody struct {
	Date string `json:"date"`
	Memo string `json:"memo"`
}

func (m module) Mount(r *httpx.Router, _ *app.Deps) error {
	r.HandleFunc("POST /api/journal/{id}/post", m.auth.Require(policy.LedgerPost, func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		e, err := m.svc.Post(r.Context(), r.PathValue("id"), m.actor(r, p))
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, e)
		return nil
	}))
	r.HandleFunc("POST /api/journal/{id}/cancel", m.auth.Require(policy.LedgerPost, func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var b cancelBody
		if r.ContentLength != 0 {
			if err := httpx.Decode(r, &b); err != nil {
				return err
			}
		}
		e, rev, err := m.svc.Cancel(r.Context(), r.PathValue("id"), m.actor(r, p), b.Date, b.Memo)
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, map[string]any{"entry": e, "reversal": rev})
		return nil
	}))
	return nil
}
