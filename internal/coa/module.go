package coa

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

func (module) ID() string { return "coa" }

func (m module) Mount(r *httpx.Router, _ *app.Deps) error {
	r.HandleFunc("GET /api/accounts", m.auth.Require(policy.ReportsRead, m.list))
	r.HandleFunc("POST /api/accounts", m.auth.Require(policy.LedgerPost, m.create))
	r.HandleFunc("PATCH /api/accounts/{id}", m.auth.Require(policy.LedgerPost, m.update))
	r.HandleFunc("POST /api/accounts/starter", m.auth.Require(policy.LedgerPost, m.starter))
	return nil
}

func (m module) starter(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	var in struct {
		Currency string `json:"currency"`
	}
	if r.ContentLength != 0 {
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
	}
	var created int
	err := m.st.Tx(r.Context(), func(tx *sql.Tx) error {
		n, err := m.svc.LoadStarter(r.Context(), tx, in.Currency)
		if err != nil || n == 0 {
			return err
		}
		created = n
		return m.auth.Record(r, tx, m.auth.Actor(r, p), "account.starter", "account", "", audit.OK,
			map[string]any{"created": n})
	})
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"created": created})
	return nil
}

func (m module) update(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	var in Patch
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	var out Account
	err := m.st.Tx(r.Context(), func(tx *sql.Tx) error {
		before, after, err := m.svc.Update(r.Context(), tx, r.PathValue("id"), in)
		if err != nil {
			return err
		}
		out = after
		return m.auth.Record(r, tx, m.auth.Actor(r, p), "account.update", "account", after.ID, audit.OK,
			map[string]any{"code": after.Code, "name": [2]string{before.Name, after.Name}, "active": [2]bool{before.Active, after.Active}, "isCash": [2]bool{before.IsCash, after.IsCash}})
	})
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, out)
	return nil
}

func (m module) create(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	var in NewAccount
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	var out Account
	err := m.st.Tx(r.Context(), func(tx *sql.Tx) error {
		a, err := m.svc.Create(r.Context(), tx, in)
		if err != nil {
			return err
		}
		out = a
		return m.auth.Record(r, tx, m.auth.Actor(r, p), "account.create", "account", a.ID, audit.OK,
			map[string]any{"code": a.Code, "name": a.Name, "type": a.Type, "parent": a.ParentCode, "isGroup": a.IsGroup, "isCash": a.IsCash, "currency": a.Currency})
	})
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusCreated, out)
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
