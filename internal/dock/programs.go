package dock

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/nodemode-ai/formledger/internal/config"
)

const (
	checkWait   = 5 * time.Second
	statusFresh = 30 * time.Second
)

type program struct {
	kind, bin, title, install, installWin string
	also, home, win                       []string
}

var programs = []program{
	{kind: "claude", bin: "claude", title: "Claude Code", install: "curl -fsSL https://claude.ai/install.sh | bash", installWin: "irm https://claude.ai/install.ps1 | iex",
		home: []string{".claude/local", ".claude/bin"}, win: []string{"home:.claude/local", "home:.claude/bin", "local:Programs/claude", "roaming:Programs/claude"}},
	{kind: "codex", bin: "codex", title: "Codex", install: "npm install -g @openai/codex", win: []string{"local:Programs/OpenAI/Codex/bin"}},
	{kind: "opencode", bin: "opencode", title: "OpenCode", install: "curl -fsSL https://opencode.ai/install | bash", installWin: "npm install -g opencode-ai",
		home: []string{".opencode/bin"}, win: []string{"home:.opencode/bin"}},
	{kind: "grok", bin: "grok", title: "Grok Build", install: "curl -fsSL https://x.ai/cli/install.sh | bash", installWin: "irm https://x.ai/cli/install.ps1 | iex",
		home: []string{".grok/bin"}, win: []string{"home:.grok/bin", "local:Programs/grok"}},
	{kind: "cursor", bin: "cursor-agent", also: []string{"cursor"}, title: "Cursor", install: "curl https://cursor.com/install -fsS | bash", installWin: "irm 'https://cursor.com/install?win32=true' | iex",
		home: []string{".cursor/bin"}, win: []string{"local:cursor-agent"}},
	{kind: "antigravity", bin: "agy", also: []string{"antigravity"}, title: "Antigravity", install: "curl -fsSL https://antigravity.google/cli/install.sh | bash", installWin: "irm https://antigravity.google/cli/install.ps1 | iex"},
	{kind: "ollama", bin: "ollama", title: "Ollama", install: "curl -fsSL https://ollama.com/install.sh | sh", installWin: "irm https://ollama.com/install.ps1 | iex",
		win: []string{"local:Programs/Ollama"}},
}

func (p program) line() string {
	if runtime.GOOS == "windows" && p.installWin != "" {
		return p.installWin
	}
	return p.install
}

func (p program) installArgv() []string {
	line := p.line()
	if line == "" {
		return nil
	}
	if runtime.GOOS == "windows" {
		return []string{"powershell.exe", "-NoLogo", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", line}
	}
	return append(loginShell()[:1:1], "-l", "-c", line)
}

func (p program) dirs() []string {
	home := homeDir()
	if home == "" {
		return nil
	}
	if runtime.GOOS != "windows" {
		out := make([]string, 0, len(p.home))
		for _, rel := range p.home {
			out = append(out, beside(home, rel))
		}
		return out
	}
	roots := map[string]string{"home": home, "roaming": os.Getenv("APPDATA"), "local": os.Getenv("LOCALAPPDATA")}
	if roots["roaming"] == "" {
		roots["roaming"] = filepath.Join(home, "AppData", "Roaming")
	}
	if roots["local"] == "" {
		roots["local"] = filepath.Join(home, "AppData", "Local")
	}
	out := make([]string, 0, len(p.win))
	for _, place := range p.win {
		root, rel, _ := strings.Cut(place, ":")
		out = append(out, beside(roots[root], rel))
	}
	return out
}

func programFor(kind string) (program, bool) {
	for _, p := range programs {
		if p.kind == kind {
			return p, true
		}
	}
	return program{}, false
}

type programStatus struct {
	Installed bool    `json:"installed"`
	Version   *string `json:"version"`
	Install   string  `json:"install"`
	SignedIn  *bool   `json:"signedIn"`
	Said      string  `json:"said,omitempty"`
	Title     string  `json:"title"`
	path      string
}

var versionPattern = regexp.MustCompile(`\d+\.\d+(?:\.\d+)?(?:[-+.][0-9A-Za-z.]+)?`)

func homeDir() string {
	if h, err := os.UserHomeDir(); err == nil {
		return h
	}
	return ""
}

func extraDirs() []string {
	home := homeDir()
	var dirs []string
	if home != "" {
		dirs = append(dirs, filepath.Join(home, ".local", "bin"), filepath.Join(home, ".claude", "local"), filepath.Join(home, ".npm-global", "bin"),
			filepath.Join(home, ".bun", "bin"), filepath.Join(home, ".volta", "bin"), filepath.Join(home, ".cursor", "bin"))
	}
	if runtime.GOOS == "windows" {
		if ad := os.Getenv("APPDATA"); ad != "" {
			dirs = append(dirs, filepath.Join(ad, "npm"))
		}
		return dirs
	}
	return append(dirs, "/opt/homebrew/bin", "/usr/local/bin")
}

func searchDirs() []string {
	return append(filepath.SplitList(os.Getenv("PATH")), extraDirs()...)
}

func runnable(path string) bool {
	st, err := os.Stat(path)
	if err != nil || !st.Mode().IsRegular() {
		return false
	}
	return runtime.GOOS == "windows" || st.Mode().Perm()&0o111 != 0
}

func locate(p program) string {
	exts := []string{""}
	if runtime.GOOS == "windows" {
		exts = []string{".exe", ".cmd", ".bat", ""}
	}
	for _, bin := range append([]string{p.bin}, p.also...) {
		for _, dir := range append(searchDirs(), p.dirs()...) {
			if dir == "" {
				continue
			}
			for _, ext := range exts {
				if p := filepath.Join(dir, bin+ext); runnable(p) {
					return p
				}
			}
		}
	}
	return ""
}

func childEnv(engineURL, programPath string) []string {
	var out []string
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		switch {
		case strings.HasPrefix(strings.ToUpper(name), config.EnvPrefix), strings.EqualFold(name, "PATH"), name == "TERM", name == "COLORTERM":
			continue
		}
		out = append(out, kv)
	}
	dirs := searchDirs()
	if programPath != "" {
		dirs = append([]string{filepath.Dir(programPath)}, dirs...)
	}
	return append(out, "PATH="+strings.Join(dirs, string(os.PathListSeparator)), "TERM=xterm-256color", "COLORTERM=truecolor",
		config.EnvPrefix+"TERMINAL=1", config.EnvPrefix+"ENGINE_URL="+engineURL)
}

func run(path string, args ...string) (string, int, error) {
	env := childEnv("", path)
	argv, err := startArgv(append([]string{path}, args...), env)
	if err != nil {
		return "", -1, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), checkWait)
	defer cancel()
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Env = env
	cmd.WaitDelay = time.Second
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err = cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) && ctx.Err() == nil {
		return out.String(), exit.ExitCode(), nil
	}
	if err != nil {
		return out.String(), -1, err
	}
	return out.String(), 0, nil
}

func signedIn(kind, path string) *bool {
	yes, no := true, false
	switch kind {
	case "claude":
		if os.Getenv("ANTHROPIC_API_KEY") != "" || os.Getenv("CLAUDE_CODE_OAUTH_TOKEN") != "" {
			return &yes
		}
		out, _, err := run(path, "auth", "status")
		if err != nil {
			return nil
		}
		var said struct {
			LoggedIn *bool `json:"loggedIn"`
		}
		if json.Unmarshal([]byte(strings.TrimSpace(out)), &said) == nil && said.LoggedIn != nil {
			return said.LoggedIn
		}
	case "codex":
		out, code, err := run(path, "login", "status")
		if err != nil {
			return nil
		}
		if code == 0 && strings.Contains(strings.ToLower(out), "logged in") {
			return &yes
		}
		if strings.Contains(strings.ToLower(out), "not logged in") {
			return &no
		}
	case "cursor":
		out, _, err := run(path, "status")
		if err != nil {
			return nil
		}
		low := strings.ToLower(out)
		if strings.Contains(low, "not logged in") || strings.Contains(low, "not authenticated") {
			return &no
		}
		if strings.Contains(low, "logged in") {
			return &yes
		}
	}
	return nil
}

type versionKey struct {
	path string
	mod  time.Time
	size int64
}

type statusCache struct {
	mu       sync.Mutex
	versions map[versionKey]*string
	at       time.Time
	last     map[string]programStatus
}

func (c *statusCache) version(path string) (*string, bool) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, false
	}
	key := versionKey{path, st.ModTime(), st.Size()}
	c.mu.Lock()
	v, ok := c.versions[key]
	c.mu.Unlock()
	if ok {
		return v, v != nil
	}
	out, code, err := run(path, "--version")
	if err == nil && code == 0 {
		if m := versionPattern.FindString(out); m != "" {
			v = &m
		} else {
			s := strings.TrimSpace(strings.SplitN(out, "\n", 2)[0])
			v = &s
		}
	}
	c.mu.Lock()
	if c.versions == nil {
		c.versions = map[versionKey]*string{}
	}
	c.versions[key] = v
	c.mu.Unlock()
	return v, v != nil
}

func (c *statusCache) one(p program) programStatus {
	st := programStatus{Install: p.line(), Title: p.title}
	path := locate(p)
	if path == "" {
		return st
	}
	st.path = path
	v, ok := c.version(path)
	if !ok {
		st.Said = p.title + " was found at " + path + " but does not start."
		return st
	}
	st.Installed, st.Version, st.Install = true, v, ""
	st.SignedIn = signedIn(p.kind, path)
	return st
}

func (c *statusCache) all(fresh bool) map[string]programStatus {
	c.mu.Lock()
	if !fresh && c.last != nil && time.Since(c.at) < statusFresh {
		out := c.last
		c.mu.Unlock()
		return out
	}
	c.mu.Unlock()
	out := make(map[string]programStatus, len(programs))
	var wg sync.WaitGroup
	var mu sync.Mutex
	for _, p := range programs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			st := c.one(p)
			mu.Lock()
			out[p.kind] = st
			mu.Unlock()
		}()
	}
	wg.Wait()
	c.mu.Lock()
	c.last, c.at = out, time.Now()
	c.mu.Unlock()
	return out
}
