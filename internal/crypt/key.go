package crypt

import (
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const MetaFile = "encryption.json"

const CredentialName = "formledger.key"

var ErrLocked = errors.New("this FormLedger data directory is encrypted: set FORMLEDGER_KEY_FILE to the key file")

var ErrWrongKey = errors.New("the key does not match this data directory")

type Key struct {
	master []byte
}

type meta struct {
	Version   int    `json:"version"`
	Database  string `json:"database"`
	Files     string `json:"files"`
	Check     string `json:"check"`
	CreatedAt int64  `json:"created_at"`
}

func Generate() string {
	k := make([]byte, 32)
	if _, err := rand.Read(k); err != nil {
		panic(err)
	}
	return hex.EncodeToString(k)
}

func Parse(raw []byte) (*Key, error) {
	s := strings.TrimSpace(string(raw))
	if b, err := hex.DecodeString(s); err == nil && len(b) == 32 {
		return &Key{master: b}, nil
	}
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.URLEncoding, base64.RawStdEncoding, base64.RawURLEncoding} {
		if b, err := enc.DecodeString(s); err == nil && len(b) == 32 {
			return &Key{master: b}, nil
		}
	}
	return nil, errors.New("the key file must hold 32 bytes as 64 hex characters or base64 (formledger keygen makes one)")
}

func KeyPath(configured string) string {
	if configured != "" {
		return configured
	}
	if dir := os.Getenv("CREDENTIALS_DIRECTORY"); dir != "" {
		p := filepath.Join(dir, CredentialName)
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func ReadKey(path string) (*Key, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("key file: %w", err)
	}
	return Parse(raw)
}

var errNoMark = errors.New("the encryption mark is missing or was cut off")

func readMeta(dataDir string) (meta, error) {
	var m meta
	raw, err := os.ReadFile(filepath.Join(dataDir, MetaFile))
	if errors.Is(err, os.ErrNotExist) || err == nil && (json.Unmarshal(raw, &m) != nil || m.Check == "") {
		return m, errNoMark
	}
	return m, err
}

func Encrypted(dataDir string) bool {
	_, err := readMeta(dataDir)
	return !errors.Is(err, errNoMark)
}

func Load(dataDir, keyFile string, hasData bool) (*Key, error) {
	if keyFile == "" {
		if Encrypted(dataDir) {
			return nil, ErrLocked
		}
		return nil, nil
	}
	k, err := ReadKey(keyFile)
	if err != nil {
		return nil, err
	}
	return Use(dataDir, k, hasData)
}

func Use(dataDir string, k *Key, hasData bool) (*Key, error) {
	m, err := readMeta(dataDir)
	if err != nil && !errors.Is(err, errNoMark) {
		return nil, err
	}
	if err == nil {
		if !hmac.Equal([]byte(m.Check), []byte(k.check())) {
			return nil, ErrWrongKey
		}
		return k, nil
	}
	if hasData {
		return nil, errors.New("a key is set but this FormLedger data directory is not encrypted: stop FormLedger and run formledger encrypt first")
	}
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, err
	}
	if err := k.WriteMeta(dataDir); err != nil {
		return nil, err
	}
	return k, nil
}

func (k *Key) WriteMeta(dataDir string) error {
	m := meta{Version: 1, Database: "xts-aes-256 per page", Files: "aes-256-gcm in 64 KiB chunks", Check: k.check(), CreatedAt: time.Now().Unix()}
	b, _ := json.MarshalIndent(m, "", "  ")
	f, err := os.CreateTemp(dataDir, "."+MetaFile+".*")
	if err != nil {
		return err
	}
	_, err = f.Write(append(b, '\n'))
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(f.Name(), filepath.Join(dataDir, MetaFile))
	}
	if err != nil {
		os.Remove(f.Name())
	}
	return err
}

func (k *Key) check() string {
	m := hmac.New(sha256.New, k.Sub("check", 32))
	m.Write([]byte("formledger key check"))
	return hex.EncodeToString(m.Sum(nil))
}

func (k *Key) Sub(label string, n int) []byte {
	out, err := hkdf.Key(sha256.New, k.master, nil, "formledger/"+label, n)
	if err != nil {
		panic(err)
	}
	return out
}
