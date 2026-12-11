package dock

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/nodemode-ai/formledger/internal/config"
)

const (
	besideDir = ".formledger-tab"
	pasteOn   = "\x1b[200~"
	pasteOff  = "\x1b[201~"
)

func refused(err error) bool {
	var r *refusedError
	return errors.As(err, &r)
}

func privateFile(dir, name string, raw []byte) (string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, name)
	return path, writePrivate(path, raw)
}

func forgetFiles(files []string) {
	for _, f := range files {
		_ = os.Remove(f)
		if filepath.Base(filepath.Dir(f)) == besideDir {
			_ = os.Remove(filepath.Dir(f))
		}
	}
}

func claudeConfig(url string) ([]byte, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	return json.Marshal(map[string]any{"mcpServers": map[string]any{tabServer: map[string]any{
		"type": "stdio", "command": exe, "args": []string{"cli", "mcp"},
		"env": map[string]string{config.EnvPrefix + "URL": url, config.EnvPrefix + "TOKEN": "${" + config.EnvPrefix + "TOKEN}", config.EnvPrefix + "AGENT": "Claude Code"},
	}}})
}

type claudeWords struct {
	path, cfg, resume, prompt string
	env                       []string
}

func (w claudeWords) argv(noteFlag, note string, prompt bool) ([]string, error) {
	argv := []string{w.path, "--mcp-config", w.cfg, noteFlag, note}
	if w.resume != "" {
		argv = append(argv, "--resume", w.resume)
	}
	if prompt && w.prompt != "" {
		argv = append(argv, "--", w.prompt)
	}
	return startArgv(argv, w.env)
}

func startClaude(dataDir, cwd string, w claudeWords) ([]string, string, []string, error) {
	argv, err := w.argv("--append-system-prompt", tabNote, true)
	if err == nil || !refused(err) || runtime.GOOS != "windows" {
		return argv, "", nil, err
	}
	files := []string{}
	note, err := privateFile(filepath.Join(dataDir, "agent-tabs", "claude"), "note-"+newID()+".txt", []byte(tabNote))
	if err != nil {
		return nil, "", files, err
	}
	files = append(files, note)
	w.path, w.cfg, note = shortName(w.path), shortName(w.cfg), shortName(note)
	if spaced(w.cfg) || spaced(note) {
		for i, from := range []string{w.cfg, note} {
			raw, err := os.ReadFile(from)
			if err != nil {
				return nil, "", files, err
			}
			copied, err := privateFile(filepath.Join(cwd, besideDir), newID()+filepath.Ext(from), raw)
			if err != nil {
				return nil, "", files, err
			}
			files = append(files, copied)
			rel := filepath.Join(besideDir, filepath.Base(copied))
			if i == 0 {
				w.cfg = rel
			} else {
				note = rel
			}
		}
	}
	argv, err = w.argv("--append-system-prompt-file", note, true)
	if err == nil || w.prompt == "" || !refused(err) {
		return argv, "", files, err
	}
	argv, err = w.argv("--append-system-prompt-file", note, false)
	return argv, w.prompt, files, err
}

func (s *session) typeWhenReady(text string, limit time.Duration) {
	go func() {
		started, seen, still := time.Now(), -1, time.Duration(0)
		for time.Since(started) < limit {
			time.Sleep(300 * time.Millisecond)
			s.mu.Lock()
			alive, closed, now := s.alive, s.closed, s.total
			s.mu.Unlock()
			if !alive || closed {
				return
			}
			if now > 0 && now == seen {
				still += 300 * time.Millisecond
			} else {
				still = 0
			}
			seen = now
			if still >= 1500*time.Millisecond {
				s.write(pasteOn + text + pasteOff + "\r")
				return
			}
		}
	}()
}
