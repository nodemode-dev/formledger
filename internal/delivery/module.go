package delivery

import (
	"context"
	"net/http"
	"strconv"

	"github.com/nodemode-ai/formledger/internal/app"
	"github.com/nodemode-ai/formledger/internal/auth"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/policy"
	"github.com/nodemode-ai/formledger/internal/posting"
	"github.com/nodemode-ai/formledger/internal/store"
)

type module struct {
	svc  *Service
	auth *auth.Service
}

func Module(st *store.Store, a *auth.Service) app.Module {
	return module{New(st, a.Audit()), a}
}

func (module) ID() string { return "delivery" }

func (m module) actor(r *http.Request, p *policy.Principal) posting.Actor {
	return posting.Actor{Who: m.auth.Actor(r, p), Peer: m.auth.ClientIP(r)}
}

type body struct {
	Warehouse string `json:"warehouse"`
	Date      string `json:"date"`
	Memo      string `json:"memo"`
}

func optional(r *http.Request) (body, error) {
	var b body
	if r.ContentLength != 0 {
		return b, httpx.Decode(r, &b)
	}
	return b, nil
}

func (s *Service) List(ctx context.Context, status, order string, limit int) ([]Note, error) {
	rows, err := s.st.R.QueryContext(ctx, `SELECT `+noteColumns+` FROM delivery_notes
		WHERE (? = '' OR status = ?) AND (? = '' OR sales_order_id = ?) ORDER BY doc_date DESC, created_at DESC LIMIT ?`,
		status, status, order, order, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Note{}
	for rows.Next() {
		var n Note
		if err := scanNote(rows, &n); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func (m module) Mount(r *httpx.Router, _ *app.Deps) error {
	r.HandleFunc("GET /api/delivery/notes", m.auth.Require(policy.ReportsRead, func(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
		q := r.URL.Query()
		limit := 100
		if v := q.Get("limit"); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil || n < 1 || n > 500 {
				return httpx.Fail(http.StatusBadRequest, "bad_limit", "limit must be a whole number from 1 to 500")
			}
			limit = n
		}
		list, err := m.svc.List(r.Context(), q.Get("status"), q.Get("order"), limit)
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, map[string]any{"notes": list})
		return nil
	}))
	r.HandleFunc("GET /api/delivery/notes/{id}", m.auth.Require(policy.ReportsRead, func(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
		n, err := loadNote(r.Context(), m.svc.st.R, r.PathValue("id"))
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, n)
		return nil
	}))
	r.HandleFunc("DELETE /api/delivery/notes/{id}", m.auth.Require(policy.StockDraft, func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := m.svc.Delete(r.Context(), r.PathValue("id"), m.actor(r, p)); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))
	r.HandleFunc("POST /api/sales/docs/{id}/make-delivery", m.auth.Require(policy.StockDraft, func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		b, err := optional(r)
		if err != nil {
			return err
		}
		n, err := m.svc.Make(r.Context(), r.PathValue("id"), b.Warehouse, b.Date, m.actor(r, p))
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusCreated, n)
		return nil
	}))
	r.HandleFunc("POST /api/delivery/notes/{id}/post", m.auth.Require(policy.StockPost, func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		n, err := m.svc.Post(r.Context(), r.PathValue("id"), m.actor(r, p))
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, n)
		return nil
	}))
	r.HandleFunc("POST /api/delivery/notes/{id}/cancel", m.auth.Require(policy.StockPost, func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		b, err := optional(r)
		if err != nil {
			return err
		}
		n, rev, err := m.svc.Cancel(r.Context(), r.PathValue("id"), m.actor(r, p), b.Date, b.Memo)
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, map[string]any{"note": n, "reversal": rev})
		return nil
	}))
	return nil
}
