package config

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
)

const EnvPrefix = "FORMLEDGER_"

type Config struct {
	Addr    string
	DataDir string
	TLSCert string
	TLSKey  string

	KeyFile string
	KeyHome string

	ACMEDomains   []string
	ACMEEmail     string
	ACMEDirectory string
	HTTPAddr      string

	DesktopKey string
	KeyPipe    bool
}

type Var struct {
	Name    string
	Default string
	Purpose string
}

var Vars = []Var{
	{"ADDR", "127.0.0.1:8340", "listen address; set 0.0.0.0:8340 to accept connections from other machines"},
	{"DATA", "./data", "data directory holding the database"},
	{"TLS_CERT", "", "path to a TLS certificate; set together with FORMLEDGER_TLS_KEY"},
	{"TLS_KEY", "", "path to the TLS private key; set together with FORMLEDGER_TLS_CERT"},
	{"KEY_FILE", "", "path to the at-rest encryption key (formledger keygen makes one); keep it outside the data directory. A systemd credential named formledger.key is used when this is unset"},
	{"KEY_HOME", "", "set by the desktop app to its own data folder: with no key file given, the server makes a key there once (owner-only) and encrypts the ledger with it. Leave unset"},
	{"ACME_DOMAINS", "", "comma-separated host names to get certificates for automatically (Let's Encrypt by default); needs ports 443 and 80 reachable"},
	{"ACME_EMAIL", "", "contact address given to the certificate authority"},
	{"ACME_DIRECTORY", "https://acme-v02.api.letsencrypt.org/directory", "ACME directory URL; point it at a staging or private CA to test"},
	{"HTTP_ADDR", ":80", "with ACME on, the plain HTTP listener that answers challenges and redirects to HTTPS"},
	{"DESKTOP", "", "set to 1 by the desktop app for the server it starts: the server makes a key at start and gives it once to the app's window, and stays on this computer. Leave unset"},
	{"KEY_PIPE", "", "set to 1 by the Android app with FORMLEDGER_DESKTOP: the first line of standard input is the key store's data key, which also seals the ledger's at-rest key. Leave unset"},
}

func Load() (Config, error) {
	c := Config{
		Addr:    get("ADDR"),
		DataDir: get("DATA"),
		TLSCert: get("TLS_CERT"),
		TLSKey:  get("TLS_KEY"),
		KeyFile: get("KEY_FILE"),
		KeyHome: get("KEY_HOME"),

		ACMEEmail:     get("ACME_EMAIL"),
		ACMEDirectory: get("ACME_DIRECTORY"),
		HTTPAddr:      get("HTTP_ADDR"),
	}
	if get("DESKTOP") == "1" {
		c.DesktopKey = windowKey()
	}
	c.KeyPipe = get("KEY_PIPE") == "1"
	if c.KeyPipe && c.DesktopKey == "" {
		return c, errors.New(EnvPrefix + "KEY_PIPE is only for the app that starts the server with " + EnvPrefix + "DESKTOP=1")
	}
	for _, d := range strings.Split(get("ACME_DOMAINS"), ",") {
		if d = strings.ToLower(strings.TrimSpace(d)); d != "" {
			c.ACMEDomains = append(c.ACMEDomains, d)
		}
	}
	if len(c.ACMEDomains) > 0 && c.TLSCert != "" {
		return c, errors.New(EnvPrefix + "ACME_DOMAINS and " + EnvPrefix + "TLS_CERT cannot both be set")
	}
	host, _, err := net.SplitHostPort(c.Addr)
	if err != nil {
		return c, fmt.Errorf("%sADDR %q: %w", EnvPrefix, c.Addr, err)
	}
	if c.DesktopKey != "" {
		if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() || c.TLS() {
			return c, errors.New(EnvPrefix + "DESKTOP needs a loopback " + EnvPrefix + "ADDR without TLS")
		}
	}
	if (c.TLSCert == "") != (c.TLSKey == "") {
		return c, errors.New(EnvPrefix + "TLS_CERT and " + EnvPrefix + "TLS_KEY must be set together")
	}
	abs, err := filepath.Abs(c.DataDir)
	if err != nil {
		return c, fmt.Errorf("%sDATA %q: %w", EnvPrefix, c.DataDir, err)
	}
	c.DataDir = abs
	return c, nil
}

func (c Config) TLS() bool {
	return c.TLSCert != "" || len(c.ACMEDomains) > 0
}

func (c Config) ACME() bool {
	return len(c.ACMEDomains) > 0
}

func (c Config) Desktop() bool {
	return c.DesktopKey != ""
}

const WindowKeyLine = "formledger-window-key: "

func windowKey() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

func get(name string) string {
	if v, ok := os.LookupEnv(EnvPrefix + name); ok && v != "" {
		return v
	}
	for _, v := range Vars {
		if v.Name == name {
			return v.Default
		}
	}
	return ""
}
