package agent

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/nodemode-ai/formledger/internal/app"
	"github.com/nodemode-ai/formledger/internal/auth"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/policy"
)

const (
	AgentHeader  = "X-FormLedger-Agent"
	WindowHeader = "X-FormLedger-Window"
	keepAlive    = 20 * time.Second
)

type module struct {
	auth      *auth.Service
	hub       *hub
	jobs      *jobs
	consent   *consents
	router    *httpx.Router
	once      sync.Once
	handler   http.Handler
	quit      chan struct{}
	stopOnce  sync.Once
	catMu     sync.Mutex
	catalogue map[string][]Command
}

type Command struct {
	ID          string                     `json:"id"`
	Label       string                     `json:"label"`
	Group       string                     `json:"group"`
	Description string                     `json:"description,omitempty"`
	When        string                     `json:"when,omitempty"`
	Keys        []string                   `json:"keys,omitempty"`
	Params      map[string]json.RawMessage `json:"params,omitempty"`
	Mutates     bool                       `json:"mutates"`
	Risky       bool                       `json:"risky,omitempty"`
	Enabled     *bool                      `json:"enabled,omitempty"`
}

func Module(a *auth.Service) app.Module {
	return &module{auth: a, hub: newHub(), jobs: newJobs(), consent: newConsents(), quit: make(chan struct{}), catalogue: map[string][]Command{}}
}

func (m *module) ID() string { return "agent" }

func (m *module) Stop() { m.stopOnce.Do(func() { close(m.quit) }) }

func (m *module) Mount(r *httpx.Router, _ *app.Deps) error {
	m.router = r
	r.Use(m.changes, m.gate)
	r.HandleFunc("GET /api/live", m.auth.Session(m.live))
	r.HandleFunc("POST /api/agent/window/catalogue", m.auth.Session(m.windowOnly(m.putCatalogue)))
	r.HandleFunc("POST /api/agent/window/result", m.auth.Session(m.windowOnly(m.putResult)))
	r.HandleFunc("POST /api/agent/consent/{id}", m.auth.Session(m.windowOnly(m.answer)))
	r.HandleFunc("GET /api/agent", m.auth.Public(m.signed(m.overview)))
	r.HandleFunc("GET /api/agent/routes", m.auth.Public(m.signed(m.routes)))
	r.HandleFunc("POST /api/agent/call", m.auth.Public(m.signed(m.call)))
	r.HandleFunc("GET /api/agent/commands", m.auth.Public(m.signed(m.listCommands)))
	r.HandleFunc("GET /api/agent/commands/{id}", m.auth.Public(m.signed(m.describeCommand)))
	r.HandleFunc("POST /api/agent/commands/{id}", m.auth.Public(m.signed(m.runCommand)))
	r.HandleFunc("GET /api/agent/jobs/{id}", m.auth.Public(m.signed(m.jobStatus)))
	return nil
}

func (m *module) signed(h auth.PrincipalHandler) auth.Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		p := auth.PrincipalFrom(r.Context())
		if p == nil {
			return httpx.ErrUnauthorized
		}
		if err := m.auth.KeepForAgents(r, p); err != nil {
			return err
		}
		return h(w, r, p)
	}
}

type approvedKey struct{}

func (m *module) gate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := auth.PrincipalFrom(r.Context())
		if p == nil || !p.AppToken || p.ReadOnly || blocked(r.URL.Path) || (!auth.AgentToken(r.Context()) && r.Header.Get(AgentHeader) == "") {
			next.ServeHTTP(w, r)
			return
		}
		class := routeClass(r.Method, r.URL.Path)
		if yes, _ := r.Context().Value(approvedKey{}).(string); class == "" || class == yes {
			next.ServeHTTP(w, r)
			return
		}
		httpx.Error(w, http.StatusForbidden, "consent_required", "this app token is used by an agent, so this action ("+class+") waits for the owner's yes in the FormLedger window: send it with formledger cli, the MCP tool ledger_call or POST /api/agent/call, which ask there. A script that acts by itself needs an app token of its own, made under Account")
	})
}

func (m *module) windowOnly(h auth.PrincipalHandler) auth.PrincipalHandler {
	return func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if o := r.Header.Get("Origin"); o != "" {
			u, err := url.Parse(o)
			if err != nil || !strings.EqualFold(u.Host, r.Host) {
				return httpx.Fail(http.StatusForbidden, "window_only", "only the FormLedger window may answer here")
			}
		}
		return h(w, r, p)
	}
}

type statusWriter struct {
	http.ResponseWriter
	code int
}

func (s *statusWriter) WriteHeader(code int) {
	if s.code == 0 {
		s.code = code
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusWriter) Write(b []byte) (int, error) {
	if s.code == 0 {
		s.code = http.StatusOK
	}
	return s.ResponseWriter.Write(b)
}

func (s *statusWriter) Unwrap() http.ResponseWriter { return s.ResponseWriter }

var quietPrefixes = []string{"/api/live", "/api/agent/", "/api/terminal", "/api/auth/", "/api/me/key-backed-up"}

func quiet(path string) bool {
	for _, p := range quietPrefixes {
		if strings.HasPrefix(path, p) {
			return true
		}
	}
	return false
}

func (m *module) changes(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !httpx.IsUnsafe(r.Method) || !strings.HasPrefix(r.URL.Path, "/api/") || quiet(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		sw := &statusWriter{ResponseWriter: w}
		next.ServeHTTP(sw, r)
		if sw.code >= 400 {
			return
		}
		by := "window"
		if p := auth.PrincipalFrom(r.Context()); p != nil && p.AppToken {
			by = "token"
		}
		if r.Header.Get(AgentHeader) != "" {
			by = "agent"
		}
		m.hub.broadcast("change", map[string]any{"method": r.Method, "path": r.URL.Path, "area": area(r.URL.Path), "by": by,
			"agent": clip(r.Header.Get(AgentHeader), 80), "window": clip(r.Header.Get(WindowHeader), 64), "at": time.Now().UnixMilli()})
	})
}

func area(path string) string {
	parts := strings.Split(strings.TrimPrefix(path, "/api/"), "/")
	if len(parts) > 1 && (parts[0] == "sales" || parts[0] == "purchase" || parts[0] == "stock" || parts[0] == "delivery" || parts[0] == "reports") {
		return parts[0] + "/" + parts[1]
	}
	return parts[0]
}

func clip(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

func (m *module) live(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	rc := http.NewResponseController(w)
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	window := r.URL.Query().Get("window") == "1"
	c := m.hub.join(p.UserID, window)
	defer m.hub.leave(c)
	send := func(e event) bool {
		if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", e.name, e.data); err != nil {
			return false
		}
		return rc.Flush() == nil
	}
	if !send(encode("hello", map[string]any{"window": window, "windows": m.hub.windows(p.UserID)})) {
		return nil
	}
	if window {
		for _, a := range m.consent.mine(p.UserID) {
			if !send(encode("consent", a)) {
				return nil
			}
		}
	}
	tick := time.NewTicker(keepAlive)
	defer tick.Stop()
	for {
		select {
		case <-r.Context().Done():
			return nil
		case <-m.quit:
			return nil
		case <-tick.C:
			if _, err := fmt.Fprint(w, ": keep-alive\n\n"); err != nil || rc.Flush() != nil {
				return nil
			}
		case e := <-c.ch:
			if !send(e) {
				return nil
			}
		}
	}
}

func (m *module) putCatalogue(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	var in struct {
		Commands []Command `json:"commands"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	sort.Slice(in.Commands, func(i, j int) bool { return in.Commands[i].ID < in.Commands[j].ID })
	m.catMu.Lock()
	m.catalogue[p.UserID] = in.Commands
	m.catMu.Unlock()
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true, "size": len(in.Commands)})
	return nil
}

func (m *module) putResult(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	var in struct {
		Job    string          `json:"job"`
		OK     bool            `json:"ok"`
		Result json.RawMessage `json:"result"`
		Error  string          `json:"error"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	x := m.jobs.get(in.Job, p.UserID)
	if x == nil {
		return httpx.Fail(http.StatusNotFound, "job_gone", "no such job")
	}
	if in.OK {
		m.jobs.finish(x, "done", compactRaw(in.Result, defaultLimit), "")
	} else {
		m.jobs.finish(x, "failed", nil, clip(in.Error, 2000))
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
	return nil
}

func (m *module) answer(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	var in struct {
		Choice string `json:"choice"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if in.Choice != "deny" && in.Choice != "once" && in.Choice != "always" {
		return httpx.Fail(http.StatusBadRequest, "bad_choice", "choice must be deny, once or always")
	}
	if !m.consent.answer(r.PathValue("id"), p.UserID, in.Choice) {
		return httpx.Fail(http.StatusNotFound, "consent_gone", "this request is no longer waiting")
	}
	m.hub.toUser(p.UserID, "consent-closed", map[string]string{"id": r.PathValue("id")})
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
	return nil
}

func (m *module) agentOf(r *http.Request, p *policy.Principal) (key, name string) {
	a := m.auth.Actor(r, p)
	key = a.Kind + ":" + a.ID
	if a.Kind != "app_token" {
		key = "session:" + p.UserID
	}
	name = strings.TrimSpace(r.Header.Get(AgentHeader))
	switch {
	case name != "" && a.Kind == "app_token":
		name = clip(name, 60) + " (app token " + a.Name + ")"
	case name == "" && a.Kind == "app_token":
		name = "App token " + a.Name
	case name == "":
		name = "An agent"
	}
	return key, name
}

func (m *module) ask(r *http.Request, p *policy.Principal, x *job, class, what string, notes []string) error {
	key, name := m.agentOf(r, p)
	key += "|" + class
	if m.consent.remembered(key) {
		return nil
	}
	if m.hub.windows(p.UserID) == 0 {
		return httpx.Fail(http.StatusConflict, "consent_needs_window", "this action needs the owner's approval in the FormLedger window, and no window is open for this user: open FormLedger, then retry")
	}
	notes = append(notes, "Always allow covers "+class+" actions from this agent's credential until FormLedger restarts.")
	a := m.consent.open(p.UserID, key, name, what, notes)
	m.jobs.set(x, "waiting_consent")
	m.hub.toUser(p.UserID, "consent", a)
	select {
	case choice := <-a.answer:
		if choice == "deny" {
			return httpx.Fail(http.StatusForbidden, "consent_denied", "the person at the FormLedger window said no to: "+what)
		}
		m.jobs.set(x, "running")
		return nil
	case <-time.After(consentWait):
		m.consent.close(a.ID)
		m.hub.toUser(p.UserID, "consent-closed", map[string]string{"id": a.ID})
		return httpx.Fail(http.StatusRequestTimeout, "consent_timeout", "nobody answered the approval request in the FormLedger window within two minutes: "+what)
	case <-m.quit:
		return httpx.Fail(http.StatusServiceUnavailable, "stopping", "FormLedger is stopping")
	}
}

func waitOf(r *http.Request, asked float64) time.Duration {
	s := asked
	if q := r.URL.Query().Get("wait"); q != "" {
		fmt.Sscanf(q, "%g", &s)
	}
	if s <= 0 {
		s = 15
	}
	if s > 60 {
		s = 60
	}
	return time.Duration(s * float64(time.Second))
}

func (m *module) reply(w http.ResponseWriter, j job) {
	out := map[string]any{"job": j.ID, "state": j.State, "what": j.What}
	switch j.State {
	case "done":
		out["result"] = j.Result
	case "failed", "denied":
		out["error"] = j.Error
		if j.Result != nil {
			out["result"] = j.Result
		}
	default:
		out["hint"] = "still " + strings.ReplaceAll(j.State, "_", " ") + "; poll GET /api/agent/jobs/" + j.ID + "?wait=30 (MCP: job_status)"
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (m *module) jobStatus(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	x := m.jobs.get(r.PathValue("id"), p.UserID)
	if x == nil {
		return httpx.Fail(http.StatusNotFound, "job_gone", "no such job, or it finished more than ten minutes ago")
	}
	d := time.Duration(0)
	if r.URL.Query().Get("wait") != "" {
		d = waitOf(r, 0)
	}
	m.reply(w, m.jobs.wait(x, d))
	return nil
}

func (m *module) overview(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	m.catMu.Lock()
	n := len(m.catalogue[p.UserID])
	m.catMu.Unlock()
	httpx.JSON(w, http.StatusOK, map[string]any{
		"user": p.Email, "role": p.Role, "readOnly": p.ReadOnly, "windows": m.hub.windows(p.UserID), "commands": n,
		"read":  []string{"GET /api/agent/routes", "GET /api/agent/commands?text=word", "GET /api/agent/commands/{id}", "GET /api/agent/jobs/{id}"},
		"write": []string{"POST /api/agent/call {method, path, query, body, limit}", "POST /api/agent/commands/{id} {params, wait}"},
		"rules": "Money-moving, destructive and people actions wait for the owner's approval in the open window. Results are compact: lists over the limit are cut and counted. Long work answers a job id to poll.",
	})
	return nil
}
