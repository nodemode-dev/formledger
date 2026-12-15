package dock

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/nodemode-ai/formledger/internal/config"
)

func opencodeConfig(dataDir, url, token string) (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	folder := filepath.Join(dataDir, "agent-tabs", "opencode", newID())
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return "", err
	}
	entry := map[string]any{"type": "local", "command": []string{exe, "cli", "mcp"}, "enabled": true,
		"environment": map[string]string{config.EnvPrefix + "URL": url, config.EnvPrefix + "TOKEN": token, config.EnvPrefix + "AGENT": "OpenCode"}}
	raw, err := json.MarshalIndent(map[string]any{"$schema": "https://opencode.ai/config.json", "mcp": map[string]any{tabServer: entry}}, "", "  ")
	if err != nil {
		return "", err
	}
	return folder, writePrivate(filepath.Join(folder, "opencode.json"), raw)
}

func opencodeForget(folder string) {
	_ = os.Remove(filepath.Join(folder, "opencode.json"))
	_ = os.Remove(folder)
}

const ollamaAddr = "http://127.0.0.1:11434"

func ollamaModel() string {
	addr := strings.TrimSpace(os.Getenv("OLLAMA_HOST"))
	switch {
	case addr == "":
		addr = ollamaAddr
	case !strings.HasPrefix(addr, "http://") && !strings.HasPrefix(addr, "https://"):
		addr = "http://" + addr
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(addr, "/")+"/api/tags", nil)
	if err != nil {
		return ""
	}
	resp, err := (&http.Client{Transport: &http.Transport{Proxy: nil}}).Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	var tags struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&tags) != nil || len(tags.Models) == 0 {
		return ""
	}
	return tags.Models[0].Name
}
