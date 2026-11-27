package journal

import (
	"database/sql"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/app"
	"github.com/nodemode-ai/formledger/internal/audit"
	"github.com/nodemode-ai/formledger/internal/auth"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/policy"
)

type module struct {
	auth *auth.Service
}

func Module(a *auth.Service) app.Module { return module{a} }

func (module) ID() string { return "journal" }

func (m module) Mount(r *httpx.Router, d *app.Deps) error {
	st := d.Store
	read := func(h auth.PrincipalHandler) http.HandlerFunc { return m.auth.Require(policy.ReportsRead, h) }
	draft := func(h auth.PrincipalHandler) http.HandlerFunc { return m.auth.Require(policy.LedgerDraft, h) }

	r.HandleFunc("GET /api/journal", read(func(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
		f, err := ParseFilter(r.URL.Query().Get)
		if err != nil {
			return err
		}
		entries, next, err := List(r.Context(), st.R, f)
		if err != nil {
			return err
		}
		httpx.JSONZ(w, r, http.StatusOK, map[string]any{"entries": entries, "nextCursor": next})
		return nil
	}))

	r.HandleFunc("GET /api/journal/{id}", read(func(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
		e, err := Get(r.Context(), st.R, r.PathValue("id"))
		if err != nil {
			return err
		}
		httpx.JSONZ(w, r, http.StatusOK, e)
		return nil
	}))

	r.HandleFunc("POST /api/journal", draft(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in DraftInput
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		var e Entry
		err := st.Tx(r.Context(), func(tx *sql.Tx) error {
			id, err := Create(r.Context(), tx, in, p.UserID)
			if err != nil {
				return err
			}
			if e, err = Get(r.Context(), tx, id); err != nil {
				return err
			}
			return m.auth.Record(r, tx, m.auth.Actor(r, p), "journal.draft_create", "journal_entry", id, audit.OK,
				map[string]any{"date": e.Date, "lines": e.LineCount, "debit": e.TotalDebit, "credit": e.TotalCredit})
		})
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusCreated, e)
		return nil
	}))

	r.HandleFunc("PATCH /api/journal/{id}", draft(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in DraftInput
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		id := r.PathValue("id")
		var e Entry
		err := st.Tx(r.Context(), func(tx *sql.Tx) error {
			if err := Update(r.Context(), tx, id, in); err != nil {
				return err
			}
			var err error
			if e, err = Get(r.Context(), tx, id); err != nil {
				return err
			}
			return m.auth.Record(r, tx, m.auth.Actor(r, p), "journal.draft_update", "journal_entry", id, audit.OK,
				map[string]any{"date": e.Date, "lines": e.LineCount, "debit": e.TotalDebit, "credit": e.TotalCredit, "linesReplaced": in.Lines != nil})
		})
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, e)
		return nil
	}))

	r.HandleFunc("DELETE /api/journal/{id}", draft(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		id := r.PathValue("id")
		err := st.Tx(r.Context(), func(tx *sql.Tx) error {
			if err := Delete(r.Context(), tx, id); err != nil {
				return err
			}
			return m.auth.Record(r, tx, m.auth.Actor(r, p), "journal.draft_delete", "journal_entry", id, audit.OK, nil)
		})
		if err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))
	return nil
}
