package fiscal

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
	auth *auth.Service
	st   *store.Store
}

func Module(a *auth.Service) app.Module {
	return &module{auth: a}
}

func (*module) ID() string { return "fiscal" }

func (m *module) Mount(r *httpx.Router, d *app.Deps) error {
	m.st = d.Store
	r.HandleFunc("GET /api/fiscal-years", m.auth.Require(policy.ReportsRead, m.listYears))
	r.HandleFunc("GET /api/periods", m.auth.Require(policy.ReportsRead, m.listPeriods))
	r.HandleFunc("POST /api/fiscal-years", m.auth.Require(policy.LedgerPost, m.createYear))
	r.HandleFunc("POST /api/periods/{id}/lock", m.auth.Require(policy.LedgerPost, m.lock))
	r.HandleFunc("POST /api/periods/{id}/unlock", m.auth.Require(policy.LedgerPost, m.unlock))
	return nil
}

func (m *module) unlock(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	var out Period
	err := m.st.Tx(r.Context(), func(tx *sql.Tx) error {
		var before Period
		var err error
		if out, before, err = Unlock(r.Context(), tx, r.PathValue("id")); err != nil {
			return err
		}
		return m.auth.Record(r, tx, m.auth.Actor(r, p), "period.unlock", "period", out.ID, audit.OK, map[string]any{
			"name": out.Name, "fiscalYearId": out.FiscalYearID, "wasLockedBy": before.LockedBy, "wasLockedAt": before.LockedAt,
		})
	})
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"period": out})
	return nil
}

func (m *module) lock(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	var out Period
	err := m.st.Tx(r.Context(), func(tx *sql.Tx) error {
		var err error
		if out, err = Lock(r.Context(), tx, r.PathValue("id"), p.UserID); err != nil {
			return err
		}
		return m.auth.Record(r, tx, m.auth.Actor(r, p), "period.lock", "period", out.ID, audit.OK, map[string]any{
			"name": out.Name, "fiscalYearId": out.FiscalYearID, "startDate": out.StartDate, "endDate": out.EndDate,
		})
	})
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"period": out})
	return nil
}

func (m *module) createYear(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	var in struct {
		Name      string `json:"name"`
		StartDate string `json:"startDate"`
		EndDate   string `json:"endDate"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	var y Year
	var ps []Period
	err := m.st.Tx(r.Context(), func(tx *sql.Tx) error {
		var err error
		if y, ps, err = CreateYear(r.Context(), tx, in.Name, in.StartDate, in.EndDate); err != nil {
			return err
		}
		return m.auth.Record(r, tx, m.auth.Actor(r, p), "fiscal.year_create", "fiscal_year", y.ID, audit.OK, map[string]any{
			"name": y.Name, "startDate": y.StartDate, "endDate": y.EndDate, "periods": len(ps),
		})
	})
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"year": y, "periods": ps})
	return nil
}

func (m *module) listYears(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
	ys, err := Years(r.Context(), m.st.R)
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"years": ys})
	return nil
}

func (m *module) listPeriods(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
	id := r.URL.Query().Get("year")
	if id == "" {
		return httpx.Fail(http.StatusBadRequest, "bad_year", "year must name a fiscal year id")
	}
	y, err := YearByID(r.Context(), m.st.R, id)
	if err != nil {
		return err
	}
	ps, err := Periods(r.Context(), m.st.R, y.ID)
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"year": y, "periods": ps})
	return nil
}
