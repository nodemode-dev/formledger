package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/policy"
)

const (
	defaultLimit = 50
	maxLimit     = 500
	textCap      = 4000
)

var (
	blockedPrefixes = []string{"/api/auth/", "/api/setup", "/api/desktop/", "/api/account/claim", "/api/me/tokens", "/api/me/key-backed-up", "/api/terminal", "/api/agent", "/api/live", "/api/providers", "/api/assistant"}
	inviteAccept    = regexp.MustCompile(`^/api/invites/[^/]+/accept$`)
	blockedCommands = map[string]bool{"session.setup": true, "session.login": true, "session.unlock": true, "invite.accept": true, "account.claim": true, "tokens.create": true, "tokens.revoke": true}
	riskyCommands   = map[string]bool{"invites.create": true, "invites.revoke": true, "account.lock": true, "session.logout": true, "app.quit": true, "window.close": true, "app.reload": true}
	riskyWords      = []string{"post", "cancel", "delete", "allocate", "amend", "confirm", "lock", "unlock"}
)

var (
	readCommands     = map[string]bool{"view.current": true, "prefs.get": true, "cash.get": true, "template.use": true}
	readPrefixes     = []string{"report.", "dashboard."}
	readLastSegments = map[string]bool{"get": true, "list": true, "openInvoices": true}
)

func readCommand(id string) bool {
	if readCommands[id] {
		return true
	}
	for _, p := range readPrefixes {
		if strings.HasPrefix(id, p) {
			return true
		}
	}
	return readLastSegments[id[strings.LastIndex(id, ".")+1:]]
}

func blocked(path string) bool {
	for _, p := range blockedPrefixes {
		if strings.HasPrefix(path, p) {
			return true
		}
	}
	return inviteAccept.MatchString(path)
}

func routePath(raw string) (path, target string, ok bool) {
	parts := strings.Split(strings.TrimLeft(strings.TrimSpace(raw), "/"), "/")
	for i, part := range parts {
		plain, err := url.PathUnescape(part)
		if err != nil || strings.Contains(plain, "..") || strings.ContainsAny(part, "?#") {
			return "", "", false
		}
		path += "/" + plain
		parts[i] = url.PathEscape(plain)
	}
	return path, "/" + strings.Join(parts, "/"), strings.HasPrefix(path, "/api/")
}

func routeClass(method, path string) string {
	if !httpx.IsUnsafe(method) {
		return ""
	}
	if method == http.MethodDelete {
		return "delete"
	}
	last := path[strings.LastIndex(path, "/")+1:]
	for _, w := range riskyWords {
		if last == w {
			return w
		}
	}
	switch {
	case path == "/api/invites":
		return "invite"
	case path == "/api/account/lock":
		return "app lock"
	}
	return ""
}

func commandClass(c Command) string {
	if riskyCommands[c.ID] {
		return c.ID
	}
	parts := strings.FieldsFunc(c.ID, func(r rune) bool { return r == '.' || r == '-' })
	for _, p := range parts[min(1, len(parts)):] {
		for _, w := range riskyWords {
			if strings.EqualFold(p, w) {
				return w
			}
		}
	}
	if c.Risky {
		return c.ID
	}
	return ""
}

func (m *module) routes(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
	type row struct {
		Route   string `json:"route"`
		Approve string `json:"approval,omitempty"`
	}
	var out []row
	text := strings.ToLower(r.URL.Query().Get("text"))
	for _, pat := range m.router.Patterns() {
		method, path, ok := strings.Cut(pat, " ")
		if !ok || !strings.HasPrefix(path, "/api/") || blocked(path) {
			continue
		}
		if text != "" && !strings.Contains(strings.ToLower(pat), text) {
			continue
		}
		out = append(out, row{Route: pat, Approve: routeClass(method, path)})
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := strings.SplitN(out[i].Route, " ", 2), strings.SplitN(out[j].Route, " ", 2)
		if a[1] != b[1] {
			return a[1] < b[1]
		}
		return a[0] < b[0]
	})
	httpx.JSON(w, http.StatusOK, map[string]any{"routes": out, "count": len(out),
		"note": "Call any route with POST /api/agent/call (MCP: ledger_call). Routes with an approval class wait for the owner's yes in the window. Docs: docs/ledger, docs/selling, docs/buying, docs/stock."})
	return nil
}

type callIn struct {
	Method string            `json:"method"`
	Path   string            `json:"path"`
	Query  map[string]string `json:"query"`
	Body   json.RawMessage   `json:"body"`
	Limit  int               `json:"limit"`
	Wait   float64           `json:"wait"`
}

func (m *module) inner() http.Handler {
	m.once.Do(func() { m.handler = m.router.Handler() })
	return m.handler
}

func (m *module) call(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	var in callIn
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	in.Method = strings.ToUpper(strings.TrimSpace(in.Method))
	if in.Method == "" {
		in.Method = http.MethodGet
	}
	switch in.Method {
	case http.MethodGet, http.MethodPost, http.MethodPatch, http.MethodPut, http.MethodDelete:
	default:
		return httpx.Fail(http.StatusBadRequest, "bad_method", "method must be GET, POST, PATCH, PUT or DELETE")
	}
	path, target, ok := routePath(in.Path)
	if !ok {
		return httpx.Fail(http.StatusBadRequest, "bad_path", "path must be an /api/ route without a query string; pass query separately (see ledger_routes)")
	}
	if blocked(path) {
		return httpx.Fail(http.StatusForbidden, "agent_blocked", "agents may not call "+path+": sign-in, tokens, terminals, AI provider keys and claiming stay with the person at the window")
	}
	if p.ReadOnly && httpx.IsUnsafe(in.Method) {
		return httpx.ErrReadOnly
	}
	limit := in.Limit
	if limit <= 0 {
		limit = defaultLimit
	}
	limit = min(limit, maxLimit)
	q := make([]string, 0, len(in.Query))
	for k, v := range in.Query {
		q = append(q, urlEscape(k)+"="+urlEscape(v))
	}
	sort.Strings(q)
	if len(q) > 0 {
		target += "?" + strings.Join(q, "&")
	}
	what := in.Method + " " + target
	x := m.jobs.start(p.UserID, "call", what)
	class := routeClass(in.Method, path)
	auth, cookie, agentName, remote, host := r.Header.Get("Authorization"), r.Header.Values("Cookie"), "", r.RemoteAddr, r.Host
	_, agentName = m.agentOf(r, p)
	ctx := context.WithoutCancel(r.Context())
	go func() {
		if class != "" {
			if err := m.ask(r.WithContext(ctx), p, x, class, what, []string{describeBody(in.Body)}); err != nil {
				m.jobs.finish(x, deniedOr(err), nil, err.Error())
				return
			}
			ctx = context.WithValue(ctx, approvedKey{}, class)
		}
		var body *bytes.Reader
		if len(in.Body) > 0 && string(in.Body) != "null" {
			body = bytes.NewReader(in.Body)
		} else {
			body = bytes.NewReader(nil)
		}
		req, err := http.NewRequestWithContext(ctx, in.Method, target, body)
		if err != nil {
			m.jobs.finish(x, "failed", nil, err.Error())
			return
		}
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		for _, c := range cookie {
			req.Header.Add("Cookie", c)
		}
		req.Header.Set("Accept", "application/json")
		if body.Len() > 0 {
			req.Header.Set("Content-Type", "application/json")
		}
		req.Header.Set(AgentHeader, agentName)
		req.RemoteAddr, req.Host = remote, host
		rec := httptest.NewRecorder()
		m.inner().ServeHTTP(rec, req)
		res := compactResponse(rec, limit)
		if rec.Code >= 400 {
			m.jobs.finish(x, "failed", res, fmt.Sprintf("%s answered %d", what, rec.Code))
			return
		}
		m.jobs.finish(x, "done", res, "")
	}()
	j := m.jobs.wait(x, waitOf(r, in.Wait))
	if j.State == "failed" && j.Result != nil {
		httpx.JSON(w, http.StatusOK, map[string]any{"job": j.ID, "state": j.State, "what": j.What, "error": j.Error, "result": j.Result})
		return nil
	}
	m.reply(w, j)
	return nil
}

func deniedOr(err error) string {
	var api *httpx.APIError
	if errors.As(err, &api) && (api.Code == "consent_denied" || api.Code == "consent_timeout" || api.Code == "consent_needs_window") {
		return "denied"
	}
	return "failed"
}

func describeBody(raw json.RawMessage) string {
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" {
		return "No request body."
	}
	return "Body: " + clip(s, 400)
}

func urlEscape(s string) string {
	var b strings.Builder
	for _, c := range []byte(s) {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.' || c == '~' {
			b.WriteByte(c)
			continue
		}
		fmt.Fprintf(&b, "%%%02X", c)
	}
	return b.String()
}

func compactResponse(rec *httptest.ResponseRecorder, limit int) json.RawMessage {
	ct := rec.Header().Get("Content-Type")
	raw := rec.Body.Bytes()
	out := map[string]any{"status": rec.Code}
	switch {
	case strings.Contains(ct, "json"):
		var v any
		if json.Unmarshal(raw, &v) == nil {
			cut := map[string]int{}
			out["data"] = compactValue(v, limit, "", cut)
			if len(cut) > 0 {
				out["truncated"] = cut
				out["note"] = fmt.Sprintf("lists longer than %d were cut; the counts are their full lengths. Ask with a larger limit (up to %d), a filter or a cursor.", limit, maxLimit)
			}
		}
	case strings.HasPrefix(ct, "text/"):
		lines := strings.Split(string(raw), "\n")
		keep := min(len(lines), limit+1)
		text := strings.Join(lines[:keep], "\n")
		out["contentType"], out["lines"], out["text"] = ct, len(lines), clip(text, textCap)
	default:
		out["contentType"], out["bytes"] = ct, len(raw)
		out["note"] = "binary output is not sent to agents; save it with ./formledger cli print or export --out FILE"
	}
	b, _ := json.Marshal(out)
	return b
}

func compactRaw(raw json.RawMessage, limit int) json.RawMessage {
	if len(raw) == 0 {
		return nil
	}
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return nil
	}
	cut := map[string]int{}
	v = compactValue(v, limit, "", cut)
	if len(cut) > 0 {
		v = map[string]any{"data": v, "truncated": cut}
	}
	b, _ := json.Marshal(v)
	return b
}

func compactValue(v any, limit int, at string, cut map[string]int) any {
	switch t := v.(type) {
	case []any:
		if len(t) > limit {
			cut[strings.TrimPrefix(at, ".")+"[]"] = len(t)
			t = t[:limit]
		}
		for i := range t {
			t[i] = compactValue(t[i], limit, at, cut)
		}
		return t
	case map[string]any:
		for k, x := range t {
			t[k] = compactValue(x, limit, at+"."+k, cut)
		}
		return t
	case string:
		return clip(t, textCap)
	}
	return v
}

func (m *module) commandsOf(user string) []Command {
	m.catMu.Lock()
	defer m.catMu.Unlock()
	return append([]Command(nil), m.catalogue[user]...)
}

func (m *module) find(user, id string) (Command, bool) {
	for _, c := range m.commandsOf(user) {
		if c.ID == id {
			return c, true
		}
	}
	return Command{}, false
}

func (m *module) near(user, id string) []string {
	word := strings.ToLower(id[strings.LastIndexAny(id, ".-")+1:])
	var out []string
	for _, c := range m.commandsOf(user) {
		if word != "" && strings.Contains(strings.ToLower(c.ID), word) && len(out) < 5 {
			out = append(out, c.ID)
		}
	}
	return out
}

func (m *module) noWindow(user string) error {
	if m.hub.windows(user) > 0 {
		return nil
	}
	return httpx.Fail(http.StatusConflict, "no_window", "no FormLedger window is open for this user: open the app (./formledger, or the desktop app) and sign in, then retry. Headless work goes through ledger_call.")
}

func (m *module) listCommands(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	group := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("group")))
	text := strings.Fields(strings.ToLower(r.URL.Query().Get("text")))
	type row struct {
		ID       string `json:"id"`
		Label    string `json:"label"`
		Group    string `json:"group"`
		Args     string `json:"args,omitempty"`
		Approval string `json:"approval,omitempty"`
		Off      bool   `json:"unavailable,omitempty"`
	}
	all := m.commandsOf(p.UserID)
	groups := map[string]bool{}
	var out []row
	for _, c := range all {
		if blockedCommands[c.ID] {
			continue
		}
		groups[c.Group] = true
		if group != "" && strings.ToLower(c.Group) != group {
			continue
		}
		hay := strings.ToLower(c.ID + " " + c.Label + " " + c.Group + " " + c.Description)
		ok := true
		for _, t := range text {
			ok = ok && strings.Contains(hay, t)
		}
		if !ok {
			continue
		}
		names := make([]string, 0, len(c.Params))
		for k := range c.Params {
			names = append(names, k)
		}
		sort.Strings(names)
		out = append(out, row{ID: c.ID, Label: c.Label, Group: c.Group, Args: strings.Join(names, ","), Approval: commandClass(c), Off: c.Enabled != nil && !*c.Enabled})
	}
	gl := make([]string, 0, len(groups))
	for g := range groups {
		gl = append(gl, g)
	}
	sort.Strings(gl)
	res := map[string]any{"size": len(all), "shown": len(out), "groups": gl, "windows": m.hub.windows(p.UserID), "commands": out}
	if len(all) == 0 {
		res["hint"] = "the catalogue is empty: open the FormLedger window and sign in; it sends its commands within a second"
	}
	httpx.JSON(w, http.StatusOK, res)
	return nil
}

func (m *module) describeCommand(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	id := r.PathValue("id")
	c, ok := m.find(p.UserID, id)
	if !ok || blockedCommands[id] {
		return httpx.Fail(http.StatusNotFound, "no_command", "no command has the id "+id+nearText(m.near(p.UserID, id)))
	}
	out := map[string]any{"command": c}
	if cl := commandClass(c); cl != "" {
		out["approval"] = cl
	}
	httpx.JSON(w, http.StatusOK, out)
	return nil
}

func nearText(ids []string) string {
	if len(ids) == 0 {
		return "; search with app_commands"
	}
	return "; did you mean " + strings.Join(ids, ", ") + "?"
}

func (m *module) runCommand(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	id := r.PathValue("id")
	var in struct {
		Params map[string]any `json:"params"`
		Wait   float64        `json:"wait"`
	}
	if r.ContentLength != 0 {
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
	}
	if blockedCommands[id] {
		return httpx.Fail(http.StatusForbidden, "agent_blocked", id+" handles a password or claims the books; it stays with the person at the window")
	}
	if err := m.noWindow(p.UserID); err != nil {
		return err
	}
	c, ok := m.find(p.UserID, id)
	if !ok {
		return httpx.Fail(http.StatusNotFound, "no_command", "no command has the id "+id+nearText(m.near(p.UserID, id)))
	}
	if p.ReadOnly && (c.Mutates || !readCommand(id)) {
		return httpx.Fail(http.StatusForbidden, "read_only", "this credential is read-only: "+id+" changes the books or the window; a read-only token may run only read commands such as view.current, prefs.get, lists and reports")
	}
	if in.Params == nil {
		in.Params = map[string]any{}
	}
	what := c.Label + " (" + id + ")"
	x := m.jobs.start(p.UserID, "command", what)
	class := commandClass(c)
	ctx := context.WithoutCancel(r.Context())
	go func() {
		if class != "" {
			pj, _ := json.Marshal(in.Params)
			if err := m.ask(r.WithContext(ctx), p, x, class, what, []string{"Arguments: " + clip(string(pj), 400)}); err != nil {
				m.jobs.finish(x, deniedOr(err), nil, err.Error())
				return
			}
		}
		if !m.hub.toNewestWindow(p.UserID, "command", map[string]any{"job": x.ID, "id": id, "params": in.Params}) {
			m.jobs.finish(x, "failed", nil, "no FormLedger window took the command; open the app and retry")
			return
		}
		select {
		case <-x.done:
		case <-time.After(windowWait):
			m.jobs.finish(x, "failed", nil, "the window did not answer within two minutes")
		case <-m.quit:
		}
	}()
	m.reply(w, m.jobs.wait(x, waitOf(r, in.Wait)))
	return nil
}
