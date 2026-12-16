package dock

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/nodemode-ai/formledger/internal/config"
)

const tabServer = "formledger"

func writePrivate(path string, raw []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_ = f.Chmod(0o600)
	_, err = f.Write(raw)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

func mcpServers(path string) (map[string]any, map[string]any, error) {
	current := map[string]any{}
	raw, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, nil, err
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &current); err != nil {
			return nil, nil, errors.New(path + " is not valid JSON, so the Grok Build tab's FormLedger entry was not added to it")
		}
	}
	servers, _ := current["mcpServers"].(map[string]any)
	if servers == nil {
		servers = map[string]any{}
	}
	return current, servers, nil
}

func sweepTabFiles(dataDir string) {
	if dataDir != "" {
		_ = os.RemoveAll(filepath.Join(dataDir, "agent-tabs"))
	}
}

func grokConfig(dataDir, url, token string) (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	folder := filepath.Join(dataDir, "agent-tabs", "grok", newID())
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(folder, ".mcp.json")
	current, servers, err := mcpServers(path)
	if err != nil {
		return "", err
	}
	servers[tabServer] = map[string]any{"type": "stdio", "command": exe, "args": []string{"cli", "mcp"},
		"env": map[string]string{config.EnvPrefix + "URL": url, config.EnvPrefix + "TOKEN": token, config.EnvPrefix + "AGENT": "Grok Build"}}
	current["mcpServers"] = servers
	raw, err := json.MarshalIndent(current, "", "  ")
	if err != nil {
		return "", err
	}
	return folder, writePrivate(path, raw)
}

func grokForget(folder, token string) {
	path := filepath.Join(folder, ".mcp.json")
	current, servers, err := mcpServers(path)
	if err != nil {
		return
	}
	entry, _ := servers[tabServer].(map[string]any)
	env, _ := entry["env"].(map[string]any)
	if env[config.EnvPrefix+"TOKEN"] != token {
		return
	}
	delete(servers, tabServer)
	if len(servers) == 0 && len(current) == 1 {
		_ = os.Remove(path)
		_ = os.Remove(folder)
		return
	}
	current["mcpServers"] = servers
	if raw, err := json.MarshalIndent(current, "", "  "); err == nil {
		_ = writePrivate(path, raw)
	}
}
