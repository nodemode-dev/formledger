package settings

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/nodemode-ai/formledger/internal/secrets"
	"github.com/nodemode-ai/formledger/internal/store"
)

type Kind int

const (
	Text Kind = iota
	Bool
	Int
	Secret
	Enum
)

type Def struct {
	Key     string
	Kind    Kind
	Default string
	Env     string
	Min     int
	Max     int
	Options []string
}

var Defs = []Def{
	{Key: "instance.name", Kind: Text, Default: "FormLedger"},
	{Key: "stock.allow_negative", Kind: Bool, Default: "false"},
	{Key: "purchasing.grni_account", Kind: Text, Default: "2140"},
	{Key: "purchase.expense_account", Kind: Text, Default: "5100"},
}

var byKey = func() map[string]Def {
	m := make(map[string]Def, len(Defs))
	for _, d := range Defs {
		m[d.Key] = d
	}
	return m
}()

const SecretSet = "\x00set"

func IsSecret(key string) bool { return byKey[key].Kind == Secret }

type Service struct {
	st    *store.Store
	box   *secrets.Box
	mu    sync.RWMutex
	value map[string]string
	subs  []func(keys []string)
}

func New(ctx context.Context, st *store.Store, box *secrets.Box) (*Service, error) {
	s := &Service{st: st, box: box, value: map[string]string{}}
	rows, err := st.R.QueryContext(ctx, "SELECT key, value FROM settings")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		s.value[k] = v
	}
	return s, rows.Err()
}

func (s *Service) raw(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.value[key]
	return v, ok
}

func (s *Service) Get(key string) string {
	d, known := byKey[key]
	if v, ok := s.raw(key); ok {
		if d.Kind == Secret {
			plain, err := s.box.Unseal(v)
			if err != nil {
				return ""
			}
			return plain
		}
		return v
	}
	if known && d.Env != "" {
		if v := strings.TrimSpace(os.Getenv(d.Env)); v != "" {
			return v
		}
	}
	return d.Default
}

func (s *Service) Bool(key string) bool {
	v, _ := strconv.ParseBool(s.Get(key))
	return v
}

func (s *Service) Int(key string) int {
	v, err := strconv.Atoi(s.Get(key))
	if err != nil {
		v, _ = strconv.Atoi(byKey[key].Default)
	}
	return v
}

func (s *Service) Has(key string) bool {
	return s.Get(key) != ""
}

func (s *Service) Snapshot(prefixes ...string) map[string]string {
	out := map[string]string{}
	for _, d := range Defs {
		if !matches(d.Key, prefixes) {
			continue
		}
		if d.Kind == Secret {
			if s.Get(d.Key) != "" {
				out[d.Key] = SecretSet
			} else {
				out[d.Key] = ""
			}
			continue
		}
		out[d.Key] = s.Get(d.Key)
	}
	return out
}

func matches(key string, prefixes []string) bool {
	if len(prefixes) == 0 {
		return true
	}
	for _, p := range prefixes {
		if strings.HasPrefix(key, p) {
			return true
		}
	}
	return false
}

type FieldError struct {
	Key     string
	Problem string
}

func (e *FieldError) Error() string { return e.Key + ": " + e.Problem }

func normalize(d Def, v string) (string, error) {
	v = strings.TrimSpace(v)
	switch d.Kind {
	case Bool:
		b, err := strconv.ParseBool(v)
		if err != nil {
			return "", &FieldError{d.Key, "expected true or false"}
		}
		return strconv.FormatBool(b), nil
	case Int:
		n, err := strconv.Atoi(v)
		if err != nil || n < d.Min || n > d.Max {
			return "", &FieldError{d.Key, fmt.Sprintf("expected a whole number from %d to %d", d.Min, d.Max)}
		}
		return strconv.Itoa(n), nil
	case Enum:
		for _, o := range d.Options {
			if v == o {
				return v, nil
			}
		}
		return "", &FieldError{d.Key, "expected one of " + strings.Join(d.Options, ", ")}
	}
	return v, nil
}

func (s *Service) Set(ctx context.Context, changes map[string]string) error {
	stored := map[string]string{}
	for key, v := range changes {
		d, ok := byKey[key]
		if !ok {
			return &FieldError{key, "unknown setting"}
		}
		if d.Kind == Secret {
			if v == SecretSet {
				continue
			}
			stored[key] = s.box.Seal(strings.TrimSpace(v))
			continue
		}
		n, err := normalize(d, v)
		if err != nil {
			return err
		}
		stored[key] = n
	}
	if len(stored) == 0 {
		return nil
	}
	now := store.NowMS()
	err := s.st.Tx(ctx, func(tx *sql.Tx) error {
		for k, v := range stored {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
				 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`, k, v, now); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	keys := make([]string, 0, len(stored))
	s.mu.Lock()
	for k, v := range stored {
		s.value[k] = v
		keys = append(keys, k)
	}
	subs := append([]func([]string){}, s.subs...)
	s.mu.Unlock()
	for _, fn := range subs {
		fn(keys)
	}
	return nil
}

func (s *Service) OnChange(fn func(keys []string)) {
	s.mu.Lock()
	s.subs = append(s.subs, fn)
	s.mu.Unlock()
}
