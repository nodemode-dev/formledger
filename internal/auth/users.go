package auth

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/nodemode-ai/formledger/internal/audit"
	"github.com/nodemode-ai/formledger/internal/crypt"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/ids"
	"github.com/nodemode-ai/formledger/internal/policy"
	"github.com/nodemode-ai/formledger/internal/secrets"
	"github.com/nodemode-ai/formledger/internal/store"
)

func NormalizeEmail(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	a, err := mail.ParseAddress(raw)
	if err != nil || a.Address != raw || !strings.Contains(raw, "@") || len(raw) > 254 {
		return "", httpx.Fail(http.StatusBadRequest, "bad_email", "enter a valid email address")
	}
	return strings.ToLower(raw), nil
}

func cleanName(raw string) (string, error) {
	name := strings.Join(strings.Fields(raw), " ")
	if name == "" || utf8.RuneCountInString(name) > 80 {
		return "", httpx.Fail(http.StatusBadRequest, "bad_name", "enter a name of up to 80 characters")
	}
	return name, nil
}

var errPassword = httpx.Fail(http.StatusBadRequest, "weak_password", "use at least 8 characters")

var errClaim = httpx.Fail(http.StatusConflict, "claim_required",
	"set your own email and password first (Account, Claim this copy); until then this copy has only the built-in desktop owner")

func (s *Service) createUser(ctx context.Context, tx *sql.Tx, email, name, password, role string) (string, error) {
	var hash string
	if password == "" {
		hash = "!" + secrets.Token("", 24)
	} else {
		h, err := HashPassword(ctx, password)
		if err != nil {
			return "", err
		}
		hash = h
	}
	var exists int
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM users WHERE email = ?", email).Scan(&exists); err != nil {
		return "", err
	}
	if exists > 0 {
		return "", httpx.Fail(http.StatusConflict, "email_taken", "an account with this email already exists")
	}
	id := ids.New()
	now := store.NowMS()
	_, err := tx.ExecContext(ctx, `
		INSERT INTO users (id, email, name, password_hash, role, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, id, email, name, hash, role, now, now)
	return id, err
}

func (s *Service) SetupRequired(ctx context.Context) (bool, error) {
	var n int
	err := s.st.R.QueryRowContext(ctx, "SELECT COUNT(*) FROM users").Scan(&n)
	return n == 0, err
}

func SilentOwnerOnly(ctx context.Context, st *store.Store) (bool, error) {
	var total, silent int
	err := st.R.QueryRowContext(ctx, `
		SELECT COUNT(*), COALESCE(SUM(role = 'owner' AND email = ? AND password_hash LIKE '!%'), 0) FROM users`,
		desktopEmail).Scan(&total, &silent)
	return total == 1 && silent == 1, err
}

func (s *Service) claimRequired(ctx context.Context) (bool, error) {
	var n int
	err := s.st.R.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM users WHERE role = 'owner' AND email = ? AND password_hash LIKE '!%'", desktopEmail).Scan(&n)
	return n > 0, err
}

func (s *Service) ownerLock(ctx context.Context) (id string, locked bool, err error) {
	var lock int
	var hash string
	err = s.st.R.QueryRowContext(ctx,
		"SELECT id, app_lock, password_hash FROM users WHERE role = 'owner' AND disabled = 0").Scan(&id, &lock, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	return id, lock == 1 && !strings.HasPrefix(hash, "!"), err
}

type meBody struct {
	User          *policy.Principal `json:"user"`
	Can           []policy.Action   `json:"can"`
	Desktop       bool              `json:"desktop"`
	ClaimRequired bool              `json:"claimRequired"`
	AppLock       bool              `json:"appLock"`
	Key           *crypt.HomeState  `json:"key,omitempty"`
}

func (s *Service) me(ctx context.Context, p *policy.Principal) (*meBody, error) {
	claim, err := s.claimRequired(ctx)
	if err != nil {
		return nil, err
	}
	_, locked, err := s.ownerLock(ctx)
	if err != nil {
		return nil, err
	}
	body := &meBody{User: p, Can: []policy.Action{}, Desktop: s.Desktop(), ClaimRequired: claim, AppLock: locked}
	if p.Role == policy.Owner {
		body.Key = keyState()
	}
	for _, a := range policy.AllActions {
		if policy.Can(p, a) {
			body.Can = append(body.Can, a)
		}
	}
	return body, nil
}

func (s *Service) handleState(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	setup, err := s.SetupRequired(ctx)
	if err != nil {
		return err
	}
	claim, err := s.claimRequired(ctx)
	if err != nil {
		return err
	}
	_, locked, err := s.ownerLock(ctx)
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"setupRequired": setup && !s.Desktop(), "desktop": s.Desktop(),
		"claimRequired": claim, "appLock": locked, "signedIn": PrincipalFrom(ctx) != nil,
	})
	return nil
}

type credentials struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	Password string `json:"password"`
}

func (c *credentials) clean(withName bool) error {
	email, err := NormalizeEmail(c.Email)
	if err != nil {
		return err
	}
	c.Email = email
	if withName {
		if c.Name, err = cleanName(c.Name); err != nil {
			return err
		}
	}
	if !ValidPassword(c.Password) {
		return errPassword
	}
	return nil
}

func (s *Service) handleSetup(w http.ResponseWriter, r *http.Request) error {
	if s.Desktop() {
		return httpx.Fail(http.StatusConflict, "desktop", "the desktop app creates its owner itself")
	}
	if s.localOnly && !httpx.LoopbackHost(r.Host) {
		return httpx.Fail(http.StatusForbidden, "setup_local_only", "make the owner on the computer that runs FormLedger, at http://127.0.0.1 with the server's port")
	}
	var in credentials
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if err := in.clean(true); err != nil {
		return err
	}
	ctx := r.Context()
	s.setupMu.Lock()
	defer s.setupMu.Unlock()
	need, err := s.SetupRequired(ctx)
	if err != nil {
		return err
	}
	if !need {
		return httpx.Fail(http.StatusConflict, "already_set_up", "this copy already has an owner")
	}
	var id string
	if err := s.st.Tx(ctx, func(tx *sql.Tx) error {
		if id, err = s.createUser(ctx, tx, in.Email, in.Name, in.Password, string(policy.Owner)); err != nil {
			return err
		}
		return s.Record(r, tx, audit.Actor{Kind: audit.KindUser, ID: id, Name: in.Email, Role: string(policy.Owner)},
			"account.setup", "user", id, audit.OK, map[string]any{"name": in.Name})
	}); err != nil {
		return err
	}
	return s.signedIn(w, r, id)
}

func (s *Service) userActor(ctx context.Context, q store.Querier, id string) (audit.Actor, error) {
	a := audit.Actor{Kind: audit.KindUser, ID: id}
	err := q.QueryRowContext(ctx, "SELECT email, role FROM users WHERE id = ?", id).Scan(&a.Name, &a.Role)
	return a, err
}

func (s *Service) recordSignin(r *http.Request, id, action string, detail map[string]any) error {
	a, err := s.userActor(r.Context(), s.st.W, id)
	if err != nil {
		return err
	}
	return s.Record(r, nil, a, action, "user", id, audit.OK, detail)
}

func (s *Service) signedIn(w http.ResponseWriter, r *http.Request, id string) error {
	ctx := r.Context()
	if err := s.StartSession(ctx, w, r, id); err != nil {
		return err
	}
	p, err := scanPrincipal(s.st.R.QueryRowContext(ctx, "SELECT "+principalCols+" FROM users u WHERE u.id = ?", id))
	if err != nil {
		return err
	}
	body, err := s.me(ctx, p)
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, body)
	return nil
}

func (s *Service) checkPassword(r *http.Request, email, password string) (string, error) {
	ctx := r.Context()
	ip := s.ClientIP(r)
	refuse := func(e *httpx.APIError) (string, error) {
		if err := s.Record(r, nil, audit.Anonymous(email), "auth.signin_failed", "", "", audit.Refused,
			map[string]any{"code": e.Code, "path": r.URL.Path}); err != nil {
			return "", err
		}
		return "", e
	}
	if !s.loginLimit.Allow(ip + "|" + email) {
		return refuse(httpx.Fail(http.StatusTooManyRequests, "rate_limited", "too many attempts; wait a minute"))
	}
	var id, hash string
	err := s.st.R.QueryRowContext(ctx, "SELECT id, password_hash FROM users WHERE email = ? AND disabled = 0", email).Scan(&id, &hash)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	if strings.HasPrefix(hash, "!") {
		hash = ""
	}
	ok, err := VerifyPassword(ctx, hash, password)
	if err != nil || !ok || id == "" {
		s.authFailure(r, "password")
		return refuse(httpx.Fail(http.StatusUnauthorized, "bad_credentials", "wrong email or password"))
	}
	return id, nil
}

func (s *Service) handleLogin(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	id, err := s.checkPassword(r, email, in.Password)
	if err != nil {
		return err
	}
	if err := s.recordSignin(r, id, "auth.signin", nil); err != nil {
		return err
	}
	return s.signedIn(w, r, id)
}

func (s *Service) handleLogout(w http.ResponseWriter, r *http.Request) error {
	if p := PrincipalFrom(r.Context()); p != nil && !p.AppToken {
		if err := s.Record(r, nil, s.Actor(r, p), "auth.signout", "user", p.UserID, audit.OK, nil); err != nil {
			return err
		}
	}
	s.EndSession(r.Context(), w, r)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Service) handleMe(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	body, err := s.me(r.Context(), p)
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, body)
	return nil
}

func (s *Service) handleClaim(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	ctx := r.Context()
	claim, err := s.claimRequired(ctx)
	if err != nil {
		return err
	}
	if !claim || p.Role != policy.Owner {
		return httpx.Fail(http.StatusConflict, "already_claimed", "this copy already has a claimed owner")
	}
	var in credentials
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if in.Name == "" {
		in.Name = p.Name
	}
	if err := in.clean(true); err != nil {
		return err
	}
	hash, err := HashPassword(ctx, in.Password)
	if err != nil {
		return err
	}
	if err := s.st.Tx(ctx, func(tx *sql.Tx) error {
		var taken int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM users WHERE email = ? AND id != ?", in.Email, p.UserID).Scan(&taken); err != nil {
			return err
		}
		if taken > 0 {
			return httpx.Fail(http.StatusConflict, "email_taken", "an account with this email already exists")
		}
		if _, err := tx.ExecContext(ctx, "UPDATE users SET email = ?, name = ?, password_hash = ?, updated_at = ? WHERE id = ?",
			in.Email, in.Name, hash, store.NowMS(), p.UserID); err != nil {
			return err
		}
		return s.Record(r, tx, s.Actor(r, p), "account.claim", "user", p.UserID, audit.OK,
			map[string]any{"from": p.Email, "email": in.Email, "name": in.Name})
	}); err != nil {
		return err
	}
	p.Email, p.Name = in.Email, in.Name
	return s.handleMe(w, r, p)
}

func (s *Service) handleLock(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	var in struct {
		Enabled bool `json:"enabled"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	if in.Enabled {
		if claim, err := s.claimRequired(ctx); err != nil {
			return err
		} else if claim {
			return errClaim
		}
	}
	if err := s.st.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "UPDATE users SET app_lock = ?, updated_at = ? WHERE id = ?",
			store.Bool(in.Enabled), store.NowMS(), p.UserID); err != nil {
			return err
		}
		return s.Record(r, tx, s.Actor(r, p), "account.lock", "user", p.UserID, audit.OK, map[string]any{"enabled": in.Enabled})
	}); err != nil {
		return err
	}
	return s.handleMe(w, r, p)
}

type tokenRow struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Prefix     string `json:"prefix"`
	Scope      string `json:"scope"`
	Agent      bool   `json:"agent"`
	CreatedAt  int64  `json:"createdAt"`
	LastUsedAt int64  `json:"lastUsedAt"`
	Token      string `json:"token,omitempty"`
}

func (s *Service) handleCreateToken(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	var in struct {
		Name  string `json:"name"`
		Scope string `json:"scope"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	name, err := cleanName(in.Name)
	if err != nil {
		return err
	}
	agent := in.Scope == "agent"
	if agent {
		in.Scope = "write"
	}
	if in.Scope != "read" && in.Scope != "write" {
		return httpx.Fail(http.StatusBadRequest, "bad_scope", "scope must be read, write or agent")
	}
	plain := secrets.Token(TokenPrefix, 32)
	t := tokenRow{ID: ids.New(), Name: name, Prefix: plain[:len(TokenPrefix)+6], Scope: in.Scope, Agent: agent, CreatedAt: store.NowMS(), Token: plain}
	if err := s.st.Tx(r.Context(), func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(r.Context(), `
		INSERT INTO api_tokens (id, user_id, name, token_hash, prefix, scope, created_at, agent) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			t.ID, p.UserID, t.Name, secrets.Hash(plain), t.Prefix, t.Scope, t.CreatedAt, store.Bool(agent)); err != nil {
			return err
		}
		return s.Record(r, tx, s.Actor(r, p), "token.create", "api_token", t.ID, audit.OK,
			map[string]any{"name": t.Name, "scope": t.Scope, "agent": agent, "prefix": t.Prefix})
	}); err != nil {
		return err
	}
	httpx.JSON(w, http.StatusCreated, t)
	return nil
}

func (s *Service) handleListTokens(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	rows, err := s.st.R.QueryContext(r.Context(),
		"SELECT id, name, prefix, scope, agent, created_at, last_used_at FROM api_tokens WHERE user_id = ? ORDER BY created_at", p.UserID)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []tokenRow{}
	for rows.Next() {
		var t tokenRow
		if err := rows.Scan(&t.ID, &t.Name, &t.Prefix, &t.Scope, &t.Agent, &t.CreatedAt, &t.LastUsedAt); err != nil {
			return err
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"tokens": out})
	return nil
}

func (s *Service) handleDeleteToken(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	id := r.PathValue("id")
	if err := s.st.Tx(r.Context(), func(tx *sql.Tx) error {
		var name string
		if err := tx.QueryRowContext(r.Context(), "DELETE FROM api_tokens WHERE id = ? AND user_id = ? RETURNING name", id, p.UserID).Scan(&name); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return httpx.ErrNotFound
			}
			return err
		}
		return s.Record(r, tx, s.Actor(r, p), "token.revoke", "api_token", id, audit.OK, map[string]any{"name": name})
	}); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
