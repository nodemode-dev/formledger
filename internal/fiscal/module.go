package fiscal

import (
	"net/http"

	"github.com/nodemode-ai/formledger/internal/app"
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
