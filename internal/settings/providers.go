package settings

import (
	"context"
	"encoding/json"
)

// Providers is the family's providers setting (CONTRACTS.md C2), kept in the
// settings table under "providers". It never holds a key: key_ref names the
// entry in the key store (internal/formsecrets).
type Providers struct {
	Active string          `json:"active"`
	List   []ProviderEntry `json:"list"`
}

// ProviderEntry is one preset or custom provider.
type ProviderEntry struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Name    string `json:"name"`
	BaseURL string `json:"base_url"`
	Model   string `json:"model"`
	KeyRef  string `json:"key_ref"`
}

// Assistant is the assistant panel's switch, off unless the owner turns it on.
type Assistant struct {
	Enabled bool `json:"enabled"`
}

const (
	providersKey = "providers"
	assistantKey = "assistant"
)

// ProviderSetting reads both values; a missing or damaged value reads as empty.
func (s *Service) ProviderSetting() (Providers, Assistant) {
	var p Providers
	var a Assistant
	if raw, ok := s.raw(providersKey); ok {
		_ = json.Unmarshal([]byte(raw), &p)
	}
	if raw, ok := s.raw(assistantKey); ok {
		_ = json.Unmarshal([]byte(raw), &a)
	}
	return p, a
}

// SetProviders keeps the providers setting and the assistant switch together.
func (s *Service) SetProviders(ctx context.Context, p Providers, a Assistant) error {
	if p.List == nil {
		p.List = []ProviderEntry{}
	}
	pr, err := json.Marshal(p)
	if err != nil {
		return err
	}
	ar, err := json.Marshal(a)
	if err != nil {
		return err
	}
	return s.Set(ctx, map[string]string{providersKey: string(pr), assistantKey: string(ar)})
}
