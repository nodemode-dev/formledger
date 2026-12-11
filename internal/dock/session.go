package dock

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/creack/pty"

	"github.com/nodemode-ai/formledger/internal/httpx"
)

const (
	scrollbackMax = 256 << 10
	maxSessions   = 16
	maxSockets    = 24
	subQueue      = 1024
	minCols       = 10
	minRows       = 4
	maxCols       = 500
	maxRows       = 200
)

var (
	errNoSession = httpx.Fail(http.StatusNotFound, "no_terminal", "there is no such terminal")
	errTooMany   = httpx.Fail(http.StatusTooManyRequests, "too_many_terminals", "close a terminal tab before opening another")
	errNoPTY     = httpx.Fail(http.StatusNotImplemented, "pty_unsupported", "terminals need a pseudo-terminal, which FormLedger does not have on "+runtime.GOOS+" yet")
)

type frame struct {
	text string
	exit bool
}

type sub struct {
	ch   chan frame
	once sync.Once
}

func (s *sub) end() { s.once.Do(func() { close(s.ch) }) }

type launch struct {
	argv  []string
	env   []string
	dir   string
	shown string
	exit  func()
}

type session struct {
	id, title, kind, owner string
	spec                   launch
	onClose                []func()

	mu         sync.Mutex
	tty        *os.File
	cmd        *exec.Cmd
	gen        int
	alive      bool
	closed     bool
	cols, rows int
	back       []string
	size       int
	total      int
	subs       map[*sub]struct{}
}

type record struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Cwd   string `json:"cwd"`
	Alive bool   `json:"alive"`
	Kind  string `json:"kind"`
}

func clamp(v, lo, hi int) int { return max(lo, min(hi, v)) }

func newID() string {
	var b [6]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func (s *session) describe() record {
	s.mu.Lock()
	defer s.mu.Unlock()
	return record{ID: s.id, Title: s.title, Cwd: s.spec.dir, Alive: s.alive, Kind: s.kind}
}

func (s *session) spawn() error {
	cmd := exec.Command(s.spec.argv[0], s.spec.argv[1:]...)
	cmd.Dir = s.spec.dir
	cmd.Env = s.spec.env
	tty, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: uint16(s.cols), Rows: uint16(s.rows)})
	if errors.Is(err, pty.ErrUnsupported) {
		return errNoPTY
	}
	if err != nil {
		return err
	}
	s.tty, s.cmd, s.alive = tty, cmd, true
	go s.pump(tty, cmd, s.gen)
	return nil
}

func cut(data []byte) int {
	for i := len(data) - 1; i >= 0 && i >= len(data)-utf8.UTFMax; i-- {
		if utf8.RuneStart(data[i]) {
			if !utf8.FullRune(data[i:]) {
				return i
			}
			break
		}
	}
	return len(data)
}

func (s *session) pump(tty *os.File, cmd *exec.Cmd, gen int) {
	buf := make([]byte, 32<<10)
	var carry []byte
	for {
		n, err := tty.Read(buf)
		if n > 0 {
			data := append(carry, buf[:n]...)
			at := cut(data)
			if at > 0 {
				s.emit(gen, strings.ToValidUTF8(string(data[:at]), "�"))
			}
			carry = append([]byte(nil), data[at:]...)
		}
		if err != nil {
			break
		}
	}
	_ = cmd.Wait()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.gen != gen || s.closed {
		return
	}
	s.alive = false
	if s.spec.exit != nil {
		s.spec.exit()
	}
	s.broadcast(frame{exit: true})
}

func (s *session) keep(text string) {
	s.back = append(s.back, text)
	s.size += len(text)
	s.total += len(text)
	for s.size > scrollbackMax && len(s.back) > 1 {
		s.size -= len(s.back[0])
		s.back = s.back[1:]
	}
}

func (s *session) broadcast(f frame) {
	for x := range s.subs {
		select {
		case x.ch <- f:
		default:
			if f.exit {
				delete(s.subs, x)
				x.end()
			}
		}
	}
}

func (s *session) emit(gen int, text string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.gen != gen || s.closed {
		return
	}
	s.keep(text)
	s.broadcast(frame{text: text})
}

func (s *session) stop() {
	if s.tty != nil {
		_ = s.tty.Close()
	}
	if s.cmd != nil && s.cmd.Process != nil {
		_ = s.cmd.Process.Kill()
	}
	s.tty, s.cmd, s.alive = nil, nil, false
}

func (s *session) restart() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return errNoSession
	}
	s.gen++
	s.stop()
	s.back, s.size = nil, 0
	if err := s.spawn(); err != nil {
		return err
	}
	s.broadcast(frame{text: "\x1bc"})
	if s.spec.shown != "" {
		s.keep(s.spec.shown)
		s.broadcast(frame{text: s.spec.shown})
	}
	return nil
}

func (s *session) write(data string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.alive && s.tty != nil {
		_, _ = s.tty.WriteString(data)
	}
}

func (s *session) resize(cols, rows int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cols, s.rows = clamp(cols, minCols, maxCols), clamp(rows, minRows, maxRows)
	if s.alive && s.tty != nil {
		_ = pty.Setsize(s.tty, &pty.Winsize{Cols: uint16(s.cols), Rows: uint16(s.rows)})
	}
}

func (s *session) attach() (*sub, string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	x := &sub{ch: make(chan frame, subQueue)}
	if s.closed {
		x.end()
		return x, "", false
	}
	s.subs[x] = struct{}{}
	return x, strings.Join(s.back, ""), s.alive
}

func (s *session) detach(x *sub) {
	s.mu.Lock()
	delete(s.subs, x)
	s.mu.Unlock()
	x.end()
}

func (s *session) close() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	s.gen++
	s.stop()
	for x := range s.subs {
		select {
		case x.ch <- frame{exit: true}:
		default:
		}
		x.end()
	}
	s.subs = nil
	done := s.onClose
	s.onClose = nil
	s.mu.Unlock()
	for _, f := range done {
		f()
	}
}

type registry struct {
	mu      sync.Mutex
	list    []*session
	sockets int
}

func (g *registry) add(owner, kind, title string, spec launch, cols, rows int) (*session, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.list) >= maxSessions {
		return nil, errTooMany
	}
	if title == "" {
		n := 1
		for _, x := range g.list {
			if x.kind == "shell" && x.owner == owner {
				n++
			}
		}
		title = "Terminal " + strconv.Itoa(n)
	}
	s := &session{id: newID(), title: title, kind: kind, owner: owner, spec: spec, cols: clamp(cols, minCols, maxCols), rows: clamp(rows, minRows, maxRows), subs: map[*sub]struct{}{}}
	if spec.shown != "" {
		s.keep(spec.shown)
	}
	s.mu.Lock()
	err := s.spawn()
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	g.list = append(g.list, s)
	return s, nil
}

func (g *registry) get(id, owner string) (*session, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, s := range g.list {
		if s.id == id && s.owner == owner {
			return s, nil
		}
	}
	return nil, errNoSession
}

func (g *registry) mine(owner string) []record {
	g.mu.Lock()
	list := append([]*session(nil), g.list...)
	g.mu.Unlock()
	out := []record{}
	for _, s := range list {
		if s.owner == owner {
			out = append(out, s.describe())
		}
	}
	return out
}

func (g *registry) liveClaude(owner string) *session { return g.live(owner, "claude") }

func (g *registry) live(owner, kind string) *session {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, s := range g.list {
		if s.owner == owner && s.kind == kind && s.describe().Alive {
			return s
		}
	}
	return nil
}

func (g *registry) remove(id, owner string) {
	g.mu.Lock()
	var found *session
	for i, s := range g.list {
		if s.id == id && s.owner == owner {
			found = s
			g.list = append(g.list[:i], g.list[i+1:]...)
			break
		}
	}
	g.mu.Unlock()
	if found != nil {
		found.close()
	}
}

func (g *registry) closeAll() {
	g.mu.Lock()
	list := g.list
	g.list = nil
	g.mu.Unlock()
	for _, s := range list {
		s.close()
	}
}

func (g *registry) takeSocket() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.sockets >= maxSockets {
		return false
	}
	g.sockets++
	return true
}

func (g *registry) releaseSocket() {
	g.mu.Lock()
	g.sockets = max(0, g.sockets-1)
	g.mu.Unlock()
}
