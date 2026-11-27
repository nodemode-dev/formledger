package paymentsmade

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/app"
	"github.com/nodemode-ai/formledger/internal/audit"
	"github.com/nodemode-ai/formledger/internal/auth"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/policy"
	"github.com/nodemode-ai/formledger/internal/posting"
	"github.com/nodemode-ai/formledger/internal/store"
)

type module struct {
	auth *auth.Service
}

func Module(a *auth.Service) app.Module { return module{a} }

func (module) ID() string { return "paymentsmade" }

const target = "payment_made"

type allocBody struct {
	Allocations []AllocationInput `json:"allocations"`
}

type cancelBody struct {
	Date string `json:"date"`
	Memo string `json:"memo"`
}

func (m module) actor(r *http.Request, p *policy.Principal) posting.Actor {
	return posting.Actor{Who: m.auth.Actor(r, p), Peer: m.auth.ClientIP(r)}
}

func (m module) refused(r *http.Request, p *policy.Principal, action, id string, err error) error {
	if rf, ok := posting.IsRefusal(err); ok {
		if rerr := m.auth.Record(r, nil, m.auth.Actor(r, p), action, target, id, audit.Refused,
			map[string]any{"code": rf.Code, "message": rf.Message}); rerr != nil {
			return rerr
		}
	}
	return err
}

func optional(r *http.Request, v any) error {
	if r.ContentLength == 0 {
		return nil
	}
	return httpx.Decode(r, v)
}

func (m module) Mount(r *httpx.Router, d *app.Deps) error {
	st := d.Store
	read := func(h auth.PrincipalHandler) http.HandlerFunc { return m.auth.Require(policy.ReportsRead, h) }
	draft := func(h auth.PrincipalHandler) http.HandlerFunc { return m.auth.Require(policy.PurchaseDraft, h) }
	post := func(h auth.PrincipalHandler) http.HandlerFunc { return m.auth.Require(policy.PurchasePost, h) }

	r.HandleFunc("GET /api/purchase/payments", read(func(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
		f, err := ParseFilter(r.URL.Query().Get)
		if err != nil {
			return err
		}
		list, next, err := List(r.Context(), st.R, f)
		if err != nil {
			return err
		}
		httpx.JSONZ(w, r, http.StatusOK, map[string]any{"payments": list, "nextCursor": next})
		return nil
	}))

	r.HandleFunc("GET /api/purchase/payments/{id}", read(func(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
		p, err := Get(r.Context(), st.R, r.PathValue("id"))
		if err != nil {
			return err
		}
		httpx.JSONZ(w, r, http.StatusOK, p)
		return nil
	}))

	r.HandleFunc("GET /api/purchase/invoices/{id}/allocations", read(func(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
		id := r.PathValue("id")
		out, err := Outstanding(r.Context(), st.R, id)
		if err != nil {
			if err == store.ErrNotFound {
				return httpx.Fail(http.StatusNotFound, "invoice_not_found", "no invoice with id "+id)
			}
			return err
		}
		list, err := InvoiceAllocations(r.Context(), st.R, id)
		if err != nil {
			return err
		}
		httpx.JSONZ(w, r, http.StatusOK, map[string]any{"invoiceId": id, "outstanding": out, "allocations": list})
		return nil
	}))

	r.HandleFunc("POST /api/purchase/payments", draft(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in DraftInput
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		var out *Payment
		err := st.Tx(r.Context(), func(tx *sql.Tx) error {
			id, err := Create(r.Context(), tx, in, p.UserID)
			if err != nil {
				return err
			}
			if out, err = Get(r.Context(), tx, id); err != nil {
				return err
			}
			return m.auth.Record(r, tx, m.auth.Actor(r, p), "payment_made.draft_create", target, id, audit.OK,
				map[string]any{"supplier": out.Supplier, "date": out.Date, "amount": out.Amount, "paidFrom": out.PaidFrom})
		})
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusCreated, out)
		return nil
	}))

	r.HandleFunc("PATCH /api/purchase/payments/{id}", draft(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in DraftInput
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		id := r.PathValue("id")
		var out *Payment
		err := st.Tx(r.Context(), func(tx *sql.Tx) error {
			if err := Replace(r.Context(), tx, id, in); err != nil {
				return err
			}
			var err error
			if out, err = Get(r.Context(), tx, id); err != nil {
				return err
			}
			return m.auth.Record(r, tx, m.auth.Actor(r, p), "payment_made.draft_update", target, id, audit.OK,
				map[string]any{"supplier": out.Supplier, "date": out.Date, "amount": out.Amount, "paidFrom": out.PaidFrom})
		})
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, out)
		return nil
	}))

	r.HandleFunc("DELETE /api/purchase/payments/{id}", draft(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		id := r.PathValue("id")
		err := st.Tx(r.Context(), func(tx *sql.Tx) error {
			old, err := Delete(r.Context(), tx, id)
			if err != nil {
				return err
			}
			return m.auth.Record(r, tx, m.auth.Actor(r, p), "payment_made.draft_delete", target, id, audit.OK,
				map[string]any{"supplier": old.Supplier, "date": old.Date, "amount": old.Amount})
		})
		if err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))

	r.HandleFunc("POST /api/purchase/payments/{id}/post", post(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var b allocBody
		if err := optional(r, &b); err != nil {
			return err
		}
		return m.change(w, r, p, st, "payment_made.post", func(ctx context.Context, tx *sql.Tx, id string) (*Payment, []checkedAllocation, error) {
			return Post(ctx, tx, id, b.Allocations, m.actor(r, p))
		})
	}))

	r.HandleFunc("POST /api/purchase/payments/{id}/allocate", post(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var b allocBody
		if err := httpx.Decode(r, &b); err != nil {
			return err
		}
		return m.change(w, r, p, st, "payment_made.allocate", func(ctx context.Context, tx *sql.Tx, id string) (*Payment, []checkedAllocation, error) {
			return Allocate(ctx, tx, id, b.Allocations)
		})
	}))

	r.HandleFunc("POST /api/purchase/payments/{id}/cancel", post(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var b cancelBody
		if err := optional(r, &b); err != nil {
			return err
		}
		id := r.PathValue("id")
		var out *Payment
		var rev *posting.Entry
		err := st.Tx(r.Context(), func(tx *sql.Tx) error {
			var err error
			if out, rev, err = Cancel(r.Context(), tx, id, m.actor(r, p), b.Date, b.Memo); err != nil {
				return err
			}
			return m.auth.Record(r, tx, m.auth.Actor(r, p), "payment_made.cancel", target, id, audit.OK,
				map[string]any{"number": out.Number, "reversalId": rev.ID, "reversalNumber": rev.Number})
		})
		if err != nil {
			return m.refused(r, p, "payment_made.cancel", id, err)
		}
		httpx.JSON(w, http.StatusOK, map[string]any{"payment": out, "reversal": rev})
		return nil
	}))
	return nil
}

func (m module) change(w http.ResponseWriter, r *http.Request, p *policy.Principal, st *store.Store, action string,
	fn func(ctx context.Context, tx *sql.Tx, id string) (*Payment, []checkedAllocation, error)) error {
	id := r.PathValue("id")
	var out *Payment
	err := st.Tx(r.Context(), func(tx *sql.Tx) error {
		var list []checkedAllocation
		var err error
		if out, list, err = fn(r.Context(), tx, id); err != nil {
			return err
		}
		return m.auth.Record(r, tx, m.auth.Actor(r, p), action, target, id, audit.OK,
			map[string]any{"number": out.Number, "amount": out.Amount, "journalEntryId": out.JournalEntryID,
				"allocations": allocationDetail(list), "unallocated": out.Unallocated, "paidFromBalance": out.PaidFromBalance})
	})
	if err != nil {
		return m.refused(r, p, action, id, err)
	}
	httpx.JSON(w, http.StatusOK, out)
	return nil
}
