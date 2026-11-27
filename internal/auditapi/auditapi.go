package auditapi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/nodemode-ai/formledger/internal/app"
	"github.com/nodemode-ai/formledger/internal/audit"
	"github.com/nodemode-ai/formledger/internal/auth"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/policy"
)

type module struct {
	log  *audit.Log
	auth *auth.Service
}

func Module(l *audit.Log, a *auth.Service) app.Module {
	return module{l, a}
}

func (module) ID() string { return "auditapi" }

func when(q, k string) (int64, error) {
	if q == "" {
		return 0, nil
	}
	if n, err := strconv.ParseInt(q, 10, 64); err == nil && n >= 0 {
		return n, nil
	}
	t, err := time.Parse(time.RFC3339, q)
	if err != nil {
		return 0, httpx.Fail(http.StatusBadRequest, "bad_"+k, k+" must be unix milliseconds or an RFC 3339 time")
	}
	return t.UnixMilli(), nil
}

func filter(r *http.Request) (audit.Filter, error) {
	q := r.URL.Query()
	f := audit.Filter{Actor: q.Get("actor"), Action: q.Get("action"), Limit: 50}
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 200 {
			return f, httpx.Fail(http.StatusBadRequest, "bad_limit", "limit must be 1 to 200")
		}
		f.Limit = n
	}
	var err error
	if f.From, err = when(q.Get("from"), "from"); err != nil {
		return f, err
	}
	if f.To, err = when(q.Get("to"), "to"); err != nil {
		return f, err
	}
	c, err := httpx.DecodeCursor(q.Get("cursor"))
	if err != nil {
		return f, err
	}
	f.Before = c.At
	return f, nil
}

func (m module) Mount(r *httpx.Router, _ *app.Deps) error {
	r.HandleFunc("GET /api/audit", m.auth.Require(policy.AuditRead, func(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
		f, err := filter(r)
		if err != nil {
			return err
		}
		rows, next, err := m.log.Query(r.Context(), f)
		if err != nil {
			return err
		}
		out := map[string]any{"entries": rows, "nextCursor": ""}
		if next > 0 {
			out["nextCursor"] = httpx.EncodeCursor(httpx.Cursor{At: next})
		}
		w.Header().Set("Cache-Control", "no-store")
		httpx.JSON(w, http.StatusOK, out)
		return nil
	}))
	return nil
}
