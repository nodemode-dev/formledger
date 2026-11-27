package delivery

import (
	"context"
	"net/http"
	"strconv"
	"strings"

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

func (s *Service) List(ctx context.Context, status, order string, limit int, after httpx.Cursor) ([]Note, string, error) {
	rows, err := s.st.R.QueryContext(ctx, `SELECT `+noteColumns+` FROM delivery_notes
		WHERE (? = '' OR status = ?) AND (? = '' OR sales_order_id = ?)
		AND (? = '' OR (doc_date, created_at, id) < (?, ?, ?))
		ORDER BY doc_date DESC, created_at DESC, id DESC LIMIT ?`,
		status, status, order, order, after.ID, afterDate(after), after.At, afterID(after), limit+1)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	out := []Note{}
	for rows.Next() {
		var n Note
		if err := scanNote(rows, &n); err != nil {
			return nil, "", err
		}
		out = append(out, n)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	next := ""
	if len(out) > limit {
		out = out[:limit]
		last := out[len(out)-1]
		next = httpx.EncodeCursor(httpx.Cursor{At: last.CreatedAt, ID: last.Date + "|" + last.ID})
	}
	return out, next, nil
}

func afterDate(c httpx.Cursor) string {
	d, _, _ := strings.Cut(c.ID, "|")
	return d
}

func afterID(c httpx.Cursor) string {
	_, id, _ := strings.Cut(c.ID, "|")
	return id
}

func parseCursor(s string) (httpx.Cursor, error) {
	c, err := httpx.DecodeCursor(s)
	if err != nil {
		return c, err
	}
	if c.ID != "" {
		if d, _, ok := strings.Cut(c.ID, "|"); !ok || len(d) != 10 {
			return c, httpx.Fail(http.StatusBadRequest, "bad_cursor", "the cursor is not one this server gave out")
		}
	}
	return c, nil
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
		after, err := parseCursor(q.Get("cursor"))
		if err != nil {
			return err
		}
		list, next, err := m.svc.List(r.Context(), q.Get("status"), q.Get("order"), limit, after)
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, map[string]any{"notes": list, "nextCursor": next})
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
