package coa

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
	st   *store.Store
	auth *auth.Service
}

func Module(st *store.Store, a *auth.Service) app.Module {
	return module{svc: New(st), st: st, auth: a}
}

func (module) ID() string { return "coa" }

func (m module) Mount(r *httpx.Router, _ *app.Deps) error {
	r.HandleFunc("GET /api/accounts", m.auth.Require(policy.ReportsRead, m.list))
	return nil
}

func (m module) list(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
	list, err := m.svc.List(r.Context(), nil)
	if err != nil {
		return err
	}
	w.Header().Set("Cache-Control", "no-store")
	if r.URL.Query().Get("tree") == "1" {
		httpx.JSON(w, http.StatusOK, map[string]any{"accounts": Tree(list)})
		return nil
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"accounts": list})
	return nil
}
