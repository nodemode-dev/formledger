package providers

import (
	"context"
	"errors"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/app"
	"github.com/nodemode-ai/formledger/internal/auth"
	"github.com/nodemode-ai/formledger/internal/formsecrets"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/policy"
	"github.com/nodemode-ai/formledger/internal/settings"
)

var errOwner = httpx.Fail(http.StatusForbidden, "providers_owner_only", "only the owner of these books may change the AI providers or use the assistant")

type module struct {
	svc  *Service
	auth *auth.Service
}

// Module mounts the routes in the package comment. Each needs the owner's
// signed-in window session; app tokens and other roles are refused.
func Module(s *Service, a *auth.Service) app.Module { return &module{svc: s, auth: a} }

func (m *module) ID() string { return "providers" }

func (m *module) Mount(r *httpx.Router, d *app.Deps) error {
	set, err := settings.New(context.Background(), d.Store)
	if err != nil {
		return err
	}
	m.svc.file = set
	g := func(h auth.PrincipalHandler) http.HandlerFunc {
		return m.auth.Session(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
			if p.Role != policy.Owner {
				return errOwner
			}
			return h(w, r, p)
		})
	}
	r.HandleFunc("GET /api/providers", g(m.get))
	r.HandleFunc("PUT /api/providers", g(m.put))
	r.HandleFunc("PUT /api/providers/{id}/key", g(m.key))
	r.HandleFunc("GET /api/providers/{id}/models", g(m.models))
	r.HandleFunc("POST /api/assistant", g(m.turn))
	return nil
}

func refuse(err error) error {
	var api *httpx.APIError
	var keyErr *formsecrets.Error
	var provErr *ProviderError
	switch {
	case errors.As(err, &api):
		return api
	case errors.As(err, &keyErr):
		return httpx.Fail(http.StatusInternalServerError, "key_store", err.Error())
	case errors.As(err, &provErr):
		return httpx.Fail(http.StatusBadGateway, "provider_refused", err.Error())
	}
	return httpx.Fail(http.StatusBadRequest, "providers_invalid", err.Error())
}

func (m *module) where() map[string]string {
	if m.svc.keys == nil {
		return map[string]string{"store": "none", "backend": ""}
	}
	return m.svc.keys.Where()
}

func (m *module) get(w http.ResponseWriter, _ *http.Request, _ *policy.Principal) error {
	p, a := m.svc.Setting()
	has, ends, err := m.svc.HasKey(p)
	out := map[string]any{"providers": p, "assistant": a, "presets": Presets, "keys": m.where(), "has_key": has, "key_last4": ends, "error": ""}
	if err != nil {
		out["error"] = err.Error()
	}
	httpx.JSON(w, http.StatusOK, out)
	return nil
}

func (m *module) put(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	var in struct {
		Providers settings.Providers `json:"providers"`
		Assistant settings.Assistant `json:"assistant"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if err := m.svc.Save(r.Context(), in.Providers, in.Assistant); err != nil {
		return refuse(err)
	}
	return m.get(w, r, p)
}

func (m *module) key(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	var in struct {
		Key string `json:"key"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return httpx.Fail(http.StatusBadRequest, "bad_json", `body must be JSON: {"key"}`)
	}
	if err := m.svc.SetKey(r.PathValue("id"), in.Key); err != nil {
		return refuse(err)
	}
	return m.get(w, r, p)
}

func (m *module) models(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
	list, err := m.svc.Models(r.Context(), r.PathValue("id"))
	if err != nil {
		return refuse(err)
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"models": list})
	return nil
}

func (m *module) turn(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
	var in struct {
		Messages []Message `json:"messages"`
		Tools    []Tool    `json:"tools"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	out, err := m.svc.Turn(r.Context(), in.Messages, in.Tools)
	if err != nil {
		return refuse(err)
	}
	httpx.JSON(w, http.StatusOK, out)
	return nil
}
