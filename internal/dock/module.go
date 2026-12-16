package dock

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/nodemode-ai/formledger/internal/app"
	"github.com/nodemode-ai/formledger/internal/auth"
	"github.com/nodemode-ai/formledger/internal/config"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/policy"
)

var resumeID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,200}$`)

var errMissing = func(p program) error {
	return httpx.Fail(http.StatusConflict, "program_missing", p.title+" is not installed on this computer: "+p.line())
}

type module struct {
	auth    *auth.Service
	reg     registry
	status  statusCache
	dataDir string
}

func Module(a *auth.Service) app.Module { return &module{auth: a} }

func (m *module) ID() string { return "dock" }

func (m *module) Stop() { m.reg.closeAll() }

func (m *module) Mount(r *httpx.Router, d *app.Deps) error {
	m.dataDir = d.Config.DataDir
	m.auth.SweepTabTokens(context.Background())
	sweepTabFiles(m.dataDir)
	g := func(h auth.PrincipalHandler) http.HandlerFunc { return guard(m.auth, h) }
	r.HandleFunc("GET /api/terminal", g(m.list))
	r.HandleFunc("POST /api/terminal", g(m.openShell))
	r.HandleFunc("POST /api/terminal/claude", g(m.openClaude))
	r.HandleFunc("POST /api/terminal/agent", g(m.openAgent))
	r.HandleFunc("POST /api/terminal/install", g(m.install))
	r.HandleFunc("POST /api/terminal/{id}/resize", g(m.resize))
	r.HandleFunc("POST /api/terminal/{id}/restart", g(m.restart))
	r.HandleFunc("DELETE /api/terminal/{id}", g(m.close))
	r.HandleFunc("GET /api/terminal/{id}/stream", g(m.stream))
	r.HandleFunc("GET /api/agent/status", g(m.agentStatus))
	return nil
}

func (m *module) workdir() string {
	if h := homeDir(); h != "" {
		if st, err := os.Stat(h); err == nil && st.IsDir() {
			return h
		}
	}
	return m.dataDir
}

func engineURL(r *http.Request) string {
	if r.TLS != nil {
		return "https://" + r.Host
	}
	return "http://" + r.Host
}

func loginShell() []string {
	if runtime.GOOS == "windows" {
		if c := strings.Trim(strings.TrimSpace(os.Getenv("COMSPEC")), `"`); c != "" && isFile(c) {
			return []string{c}
		}
		for _, name := range []string{"cmd.exe", "powershell.exe"} {
			if p, err := exec.LookPath(name); err == nil {
				return []string{p}
			}
		}
		return []string{"cmd.exe"}
	}
	if sh := os.Getenv("SHELL"); sh != "" && runnable(sh) {
		return []string{sh, "-l"}
	}
	for _, sh := range []string{"/bin/bash", "/bin/zsh", "/bin/sh"} {
		if runnable(sh) {
			return []string{sh, "-l"}
		}
	}
	return []string{"/bin/sh"}
}

type sizeBody struct {
	Cols int `json:"cols"`
	Rows int `json:"rows"`
}

func decodeSize(r *http.Request) (sizeBody, error) {
	b := sizeBody{Cols: 100, Rows: 30}
	if r.ContentLength == 0 {
		return b, nil
	}
	return b, httpx.Decode(r, &b)
}

func (m *module) list(w http.ResponseWriter, _ *http.Request, p *policy.Principal) error {
	httpx.JSON(w, http.StatusOK, map[string]any{"terminals": m.reg.mine(p.UserID)})
	return nil
}

func (m *module) openShell(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	b, err := decodeSize(r)
	if err != nil {
		return err
	}
	s, err := m.reg.add(p.UserID, "shell", "", launch{argv: loginShell(), env: childEnv(engineURL(r), ""), dir: m.workdir()}, b.Cols, b.Rows)
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, s.describe())
	return nil
}

func (m *module) openProgram(w http.ResponseWriter, r *http.Request, p *policy.Principal, prog program, resume, prompt string, cols, rows int) error {
	st := m.status.one(prog)
	if !st.Installed {
		m.status.mu.Lock()
		m.status.last = nil
		m.status.mu.Unlock()
		return errMissing(prog)
	}
	ctx := context.WithoutCancel(r.Context())
	tokenID, token, err := m.auth.MintTabToken(ctx, p.UserID, prog.title)
	if err != nil {
		return err
	}
	url := engineURL(r)
	dir := m.workdir()
	var forget []func()
	var files []string
	if prog.kind == "grok" {
		folder, err := grokConfig(m.dataDir, url, token)
		if err != nil {
			m.auth.RevokeTabToken(ctx, tokenID)
			return err
		}
		dir = folder
		forget = append(forget, func() { grokForget(folder, token) })
	}
	if prog.kind == "opencode" {
		folder, err := opencodeConfig(m.dataDir, url, token)
		if err != nil {
			m.auth.RevokeTabToken(ctx, tokenID)
			opencodeForget(folder)
			return err
		}
		dir = folder
		forget = append(forget, func() { opencodeForget(folder) })
	}
	revoke := func() {
		m.auth.RevokeTabToken(context.Background(), tokenID)
		for _, f := range forget {
			f()
		}
		forgetFiles(files)
	}
	env := append(childEnv(url, st.path), config.EnvPrefix+"URL="+url, config.EnvPrefix+"TOKEN="+token, config.EnvPrefix+"AGENT="+prog.title)
	var argv []string
	typed := ""
	if prog.kind == "claude" {
		raw, err := claudeConfig(url)
		var cfg string
		if err == nil {
			cfg, err = privateFile(filepath.Join(m.dataDir, "agent-tabs", "claude"), "mcp-"+newID()+".json", raw)
		}
		if err != nil {
			revoke()
			return err
		}
		files = append(files, cfg)
		var more []string
		argv, typed, more, err = startClaude(m.dataDir, dir, claudeWords{path: st.path, cfg: cfg, resume: resume, prompt: prompt, env: env})
		files = append(files, more...)
	} else {
		words := []string{st.path}
		switch base := strings.TrimSuffix(filepath.Base(st.path), filepath.Ext(st.path)); {
		case prog.kind == "cursor" && base == "cursor":
			words = append(words, "agent")
		case prog.kind == "ollama":
			if model := ollamaModel(); model != "" {
				words = append(words, "run", model)
			} else {
				words = append(words, "list")
			}
		}
		argv, err = startArgv(words, env)
	}
	if err != nil {
		revoke()
		return httpx.Fail(http.StatusBadRequest, "start_refused", err.Error())
	}
	s, err := m.reg.add(p.UserID, prog.kind, prog.title, launch{argv: argv, env: env, dir: dir}, cols, rows)
	if err != nil {
		revoke()
		return err
	}
	s.mu.Lock()
	closed := s.closed
	if !closed {
		s.onClose = append(s.onClose, revoke)
	}
	s.mu.Unlock()
	if closed {
		revoke()
	} else if typed != "" {
		s.typeWhenReady(typed, 30*time.Second)
	}
	httpx.JSON(w, http.StatusOK, s.describe())
	return nil
}

const tabNote = "You are running inside FormLedger's agent dock. FormLedger's MCP server is connected as formledger: use its tools to read and change the person's books and to drive the open FormLedger window. Posting, cancelling, deleting and similar actions wait for the owner's approval in the window."

func (m *module) openClaude(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	b := struct {
		Cols   int    `json:"cols"`
		Rows   int    `json:"rows"`
		Prompt string `json:"prompt"`
		Resume string `json:"resume"`
	}{Cols: 100, Rows: 30}
	if r.ContentLength != 0 {
		if err := httpx.Decode(r, &b); err != nil {
			return err
		}
	}
	if len(b.Prompt) > 100_000 {
		return httpx.Fail(http.StatusRequestEntityTooLarge, "prompt_too_long", "the prompt is longer than 100000 characters")
	}
	if b.Resume != "" && !resumeID.MatchString(b.Resume) {
		return httpx.Fail(http.StatusBadRequest, "bad_resume", "the session to resume is not a Claude Code session id")
	}
	if b.Resume == "" {
		if live := m.reg.liveClaude(p.UserID); live != nil {
			if b.Prompt != "" {
				live.write(pasteOn + strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(b.Prompt, "\r\n", "\n"), "\r", "\n"), pasteOff, "") + pasteOff + "\r")
			}
			httpx.JSON(w, http.StatusOK, live.describe())
			return nil
		}
	}
	prog, _ := programFor("claude")
	return m.openProgram(w, r, p, prog, b.Resume, b.Prompt, b.Cols, b.Rows)
}

func (m *module) openAgent(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	b := struct {
		Kind string `json:"kind"`
		Cols int    `json:"cols"`
		Rows int    `json:"rows"`
	}{Cols: 100, Rows: 30}
	if err := httpx.Decode(r, &b); err != nil {
		return err
	}
	prog, ok := programFor(b.Kind)
	if !ok || prog.kind == "claude" {
		return httpx.Fail(http.StatusBadRequest, "bad_kind", "the agent program must be codex, opencode, grok, cursor, antigravity or ollama")
	}
	return m.openProgram(w, r, p, prog, "", "", b.Cols, b.Rows)
}

func (m *module) forgetStatus() {
	m.status.mu.Lock()
	m.status.last = nil
	m.status.mu.Unlock()
}

func (m *module) install(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	b := struct {
		Kind string `json:"kind"`
		Cols int    `json:"cols"`
		Rows int    `json:"rows"`
	}{Cols: 100, Rows: 30}
	if err := httpx.Decode(r, &b); err != nil {
		return err
	}
	prog, ok := programFor(b.Kind)
	if !ok {
		return httpx.Fail(http.StatusBadRequest, "bad_kind", "the program to install must be claude, codex, opencode, grok, cursor, antigravity or ollama")
	}
	if running := m.reg.live(p.UserID, "install"); running != nil {
		httpx.JSON(w, http.StatusOK, running.describe())
		return nil
	}
	argv := prog.installArgv()
	if len(argv) == 0 {
		return httpx.Fail(http.StatusBadRequest, "no_install", "FormLedger has no install command for "+prog.title+" on this system")
	}
	spec := launch{argv: argv, env: childEnv(engineURL(r), ""), dir: m.workdir(), shown: "$ " + prog.line() + "\r\n", exit: m.forgetStatus}
	s, err := m.reg.add(p.UserID, "install", "Install "+prog.title, spec, b.Cols, b.Rows)
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, s.describe())
	return nil
}

func (m *module) resize(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	s, err := m.reg.get(r.PathValue("id"), p.UserID)
	if err != nil {
		return err
	}
	b, err := decodeSize(r)
	if err != nil {
		return err
	}
	s.resize(b.Cols, b.Rows)
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
	return nil
}

func (m *module) restart(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	s, err := m.reg.get(r.PathValue("id"), p.UserID)
	if err != nil {
		return err
	}
	if err := s.restart(); err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, s.describe())
	return nil
}

func (m *module) close(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	m.reg.remove(r.PathValue("id"), p.UserID)
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
	return nil
}

func (m *module) agentStatus(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
	httpx.JSON(w, http.StatusOK, m.status.all(r.URL.Query().Get("fresh") == "1"))
	return nil
}

type inbound struct {
	Type string `json:"type"`
	Data string `json:"data"`
	Cols int    `json:"cols"`
	Rows int    `json:"rows"`
}

func (m *module) stream(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	s, err := m.reg.get(r.PathValue("id"), p.UserID)
	if err != nil {
		return err
	}
	if r.Header.Get("Origin") == "" {
		return errLocal
	}
	if err := upgradeCheck(r); err != nil {
		return err
	}
	if !m.reg.takeSocket() {
		return httpx.Fail(http.StatusTooManyRequests, "too_many_streams", "too many terminal streams are open")
	}
	defer m.reg.releaseSocket()
	ws, err := upgrade(w, r)
	if err != nil {
		return nil
	}
	defer ws.close()
	x, replay, alive := s.attach()
	defer s.detach(x)
	if ws.write(opText, []byte(replay)) != nil {
		return nil
	}
	exit, _ := json.Marshal(map[string]string{"type": "exit"})
	if !alive && s.kind != "agent" {
		_ = ws.write(opBinary, exit)
	}
	go func() {
		for f := range x.ch {
			if f.exit {
				_ = ws.write(opBinary, exit)
				continue
			}
			if ws.write(opText, []byte(f.text)) != nil {
				return
			}
		}
		ws.shut()
	}()
	for {
		op, data, err := ws.read()
		if err != nil {
			return nil
		}
		if op != opText {
			continue
		}
		var msg inbound
		if json.Unmarshal(data, &msg) != nil {
			continue
		}
		switch msg.Type {
		case "input":
			s.write(msg.Data)
		case "resize":
			s.resize(msg.Cols, msg.Rows)
		}
	}
}
