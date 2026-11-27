package invoicing

import (
	"context"
	"net/http"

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

func (module) ID() string { return "invoicing" }

func (m module) actor(r *http.Request, p *policy.Principal) posting.Actor {
	return posting.Actor{Who: m.auth.Actor(r, p), Peer: m.auth.ClientIP(r)}
}

type dateBody struct {
	Date string `json:"date"`
	Memo string `json:"memo"`
}

func optional(r *http.Request) (dateBody, error) {
	var b dateBody
	if r.ContentLength != 0 {
		return b, httpx.Decode(r, &b)
	}
	return b, nil
}

type View struct {
	*Doc
	Outstanding        int64   `json:"outstanding"`
	JournalEntryNumber *string `json:"journalEntryNumber"`
}

func (s *Service) Get(ctx context.Context, id string) (*View, error) {
	d, err := loadInvoice(ctx, s.st.R, id)
	if err != nil {
		return nil, err
	}
	v := &View{Doc: d}
	if v.Outstanding, err = Outstanding(ctx, s.st.R, id); err != nil {
		return nil, err
	}
	if d.JournalEntryID != nil {
		if err := s.st.R.QueryRowContext(ctx, `SELECT number FROM journal_entries WHERE id = ?`, *d.JournalEntryID).Scan(&v.JournalEntryNumber); err != nil {
			return nil, err
		}
	}
	return v, nil
}

func (m module) Mount(r *httpx.Router, _ *app.Deps) error {
	r.HandleFunc("GET /api/sales/invoices/{id}", m.auth.Require(policy.ReportsRead, func(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
		v, err := m.svc.Get(r.Context(), r.PathValue("id"))
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, v)
		return nil
	}))
	r.HandleFunc("POST /api/sales/docs/{id}/make-invoice", m.auth.Require(policy.SalesDraft, func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		b, err := optional(r)
		if err != nil {
			return err
		}
		d, err := m.svc.Make(r.Context(), r.PathValue("id"), b.Date, m.actor(r, p))
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusCreated, d)
		return nil
	}))
	r.HandleFunc("POST /api/sales/invoices/{id}/post", m.auth.Require(policy.SalesPost, func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		d, err := m.svc.Post(r.Context(), r.PathValue("id"), m.actor(r, p))
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, d)
		return nil
	}))
	r.HandleFunc("POST /api/sales/invoices/{id}/cancel", m.auth.Require(policy.SalesPost, func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		b, err := optional(r)
		if err != nil {
			return err
		}
		d, rev, err := m.svc.Cancel(r.Context(), r.PathValue("id"), m.actor(r, p), b.Date, b.Memo)
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, map[string]any{"invoice": d, "reversal": rev})
		return nil
	}))
	return nil
}
