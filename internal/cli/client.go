package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	DefaultURL = "http://127.0.0.1:8340"
	URLEnv     = "FORMLEDGER_URL"
	TokenEnv   = "FORMLEDGER_TOKEN"

	answerLimit = 30 * time.Second
	agentLimit  = 75 * time.Second
	pollWait    = 25 * time.Second
	shellWait   = 150 * time.Second
	mcpWait     = 50 * time.Second

	needsConsent = "consent_required"
)

type Client struct {
	Base  string
	Token string
	HTTP  *http.Client
	Agent string
	Wait  time.Duration
}

type userError struct{ msg, code string }

func (e *userError) Error() string { return e.msg }

func plain(format string, a ...any) error { return &userError{msg: fmt.Sprintf(format, a...)} }

func NewClient(tokenFile string) (*Client, error) {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv(URLEnv)), "/")
	if base == "" {
		base = strings.TrimRight(strings.TrimSpace(os.Getenv("FORMLEDGER_ENGINE_URL")), "/")
	}
	if base == "" {
		base = DefaultURL
	}
	token := strings.TrimSpace(os.Getenv(TokenEnv))
	if tokenFile != "" {
		b, err := os.ReadFile(tokenFile)
		if err != nil {
			return nil, plain("cannot read the token file %s: %v", tokenFile, err)
		}
		token = strings.TrimSpace(string(b))
	}
	if token == "" {
		return nil, plain("no app token: set %s or pass --token-file; make one under Account in the web app (see docs/ledger/cli.md)", TokenEnv)
	}
	return &Client{Base: base, Token: token, HTTP: &http.Client{}, Agent: strings.TrimSpace(os.Getenv(AgentEnv)), Wait: shellWait}, nil
}

func (c *Client) Do(method, path string, q url.Values, body any) (json.RawMessage, error) {
	if c.Agent != "" && method != http.MethodGet && method != http.MethodHead {
		return c.viaAgent(method, path, q, body)
	}
	raw, err := c.direct(method, path, q, body)
	var refused *userError
	if errors.As(err, &refused) && refused.code == needsConsent {
		return c.viaAgent(method, path, q, body)
	}
	return raw, err
}

func (c *Client) direct(method, path string, q url.Values, body any) (json.RawMessage, error) {
	u := c.Base + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		rd = bytes.NewReader(b)
	}
	limit := answerLimit
	if strings.HasPrefix(path, "/api/agent/") {
		limit = agentLimit
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, u, rd)
	if err != nil {
		return nil, plain("bad server address %q: %v", c.Base, err)
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Accept", "application/json")
	if c.Agent != "" {
		req.Header.Set("X-FormLedger-Agent", c.Agent)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.HTTP.Do(req)
	if errors.Is(err, context.DeadlineExceeded) {
		return nil, plain("the FormLedger server at %s took longer than %s over %s %s; it may still carry it out, so look at the books before you try again", c.Base, limit, method, path)
	}
	if err != nil {
		return nil, plain("the FormLedger server at %s does not answer; start it with ./formledger backend or set %s", c.Base, URLEnv)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, plain("the server's answer was cut off: %v", err)
	}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if ct := resp.Header.Get("Content-Type"); len(bytes.TrimSpace(raw)) > 0 && !strings.Contains(ct, "json") {
			return nil, plain("the server does not know this command yet (%s %s answered %s, not JSON); check %s", method, path, orText(ct, "no content type"), URLEnv)
		}
		if len(bytes.TrimSpace(raw)) == 0 {
			raw = []byte("{}")
		}
		return raw, nil
	}
	return nil, apiFailure(resp.StatusCode, method, path, raw)
}

func apiFailure(status int, method, path string, raw []byte) error {
	var e struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.Unmarshal(raw, &e)
	code, msg := e.Error.Code, e.Error.Message
	switch {
	case status == http.StatusUnauthorized:
		return plain("the server refused the app token; check %s or the token file, or make a new token under Account", TokenEnv)
	case status == http.StatusForbidden && code == "read_only":
		return plain("this app token is read-only, so it may not change anything")
	case code == needsConsent:
		return &userError{msg: msg, code: code}
	case code == "agent_blocked" || strings.HasPrefix(code, "consent_") || code == "no_window" || code == "no_command":
		return plain("%s", msg)
	case status == http.StatusForbidden && code == "session_only":
		return plain("this needs a signed-in browser session; an app token may not do it")
	case status == http.StatusForbidden:
		return plain("your role may not do this: %s", orText(msg, "not allowed"))
	case (status == http.StatusNotFound || status == http.StatusMethodNotAllowed) && (code == "" || msg == "no such endpoint"):
		return plain("the server does not know this command yet (%s %s answered %d); it may be older than this command line", method, path, status)
	case msg != "":
		return plain("%s (%s)", msg, code)
	}
	return plain("the server answered %d to %s %s", status, method, path)
}

func orText(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

func isUserError(err error) bool {
	var u *userError
	return errors.As(err, &u)
}
