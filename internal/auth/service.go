package auth

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/nodemode-ai/formledger/internal/audit"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/policy"
	"github.com/nodemode-ai/formledger/internal/secrets"
	"github.com/nodemode-ai/formledger/internal/store"
)

const (
	SessionCookie = "formledger_session"
	TokenPrefix   = "fl_"
	sessionTTL    = 30 * 24 * time.Hour
)

type Service struct {
	st         *store.Store
	log        *slog.Logger
	audit      *audit.Log
	trustProxy bool

	loginLimit    *httpx.Limiter
	badTokenLimit *httpx.Limiter
	setupMu       sync.Mutex
	localOnly     bool

	desktopKey     string
	claimMu        sync.Mutex
	desktopClaimed bool
	unlockPending  bool
}

func New(st *store.Store, log *slog.Logger) *Service {
	return &Service{
		st:            st,
		log:           log,
		audit:         audit.New(st, log),
		loginLimit:    httpx.NewLimiter(30, 10),
		badTokenLimit: httpx.NewLimiter(60, 20),
	}
}

func (s *Service) SetLocalOnly(on bool) { s.localOnly = on }

func (s *Service) Audit() *audit.Log { return s.audit }

func (s *Service) Actor(r *http.Request, p *policy.Principal) audit.Actor {
	if t, ok := r.Context().Value(tokenKey{}).(tokenRef); ok && p != nil && p.AppToken {
		return audit.AppToken(p, t.id, t.name)
	}
	return audit.User(p)
}

func (s *Service) Record(r *http.Request, q store.Querier, actor audit.Actor, action, objKind, objID, outcome string, detail map[string]any) error {
	return s.audit.Record(r.Context(), q, audit.Entry{
		Actor: actor, Action: action, ObjectKind: objKind, ObjectID: objID,
		Outcome: outcome, Peer: s.ClientIP(r), Detail: detail,
	})
}

func (s *Service) ClientIP(r *http.Request) string { return httpx.ClientIP(r, s.trustProxy) }

func (s *Service) authFailure(r *http.Request, kind string) {
	s.log.Warn("formledger auth failure", "kind", kind, "ip", s.ClientIP(r))
}

func (s *Service) secureCookie(r *http.Request) bool {
	return httpx.RequestScheme(r, s.trustProxy) == "https"
}

func (s *Service) StartSession(ctx context.Context, w http.ResponseWriter, r *http.Request, userID string) error {
	token := secrets.Token("", 32)
	now := time.Now()
	exp := now.Add(sessionTTL)
	ua := r.UserAgent()
	if len(ua) > 300 {
		ua = ua[:300]
	}
	if _, err := s.st.W.ExecContext(ctx, `
		INSERT INTO sessions (id, token_hash, user_id, created_at, expires_at, last_seen_at, user_agent, ip)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		secrets.Token("", 12), secrets.Hash(token), userID, now.UnixMilli(), exp.UnixMilli(), now.UnixMilli(), ua, s.ClientIP(r)); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name: SessionCookie, Value: token, Path: "/", Expires: exp,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: s.secureCookie(r),
	})
	return nil
}

func (s *Service) clearCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name: SessionCookie, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: s.secureCookie(r),
	})
}

func (s *Service) EndSession(ctx context.Context, w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(SessionCookie); err == nil && c.Value != "" {
		_, _ = s.st.W.ExecContext(ctx, "DELETE FROM sessions WHERE token_hash = ?", secrets.Hash(c.Value))
	}
	s.clearCookie(w, r)
}

const principalCols = "u.id, u.email, u.name, u.role"

func scanPrincipal(row *sql.Row) (*policy.Principal, error) {
	p := &policy.Principal{}
	var role string
	if err := row.Scan(&p.UserID, &p.Email, &p.Name, &role); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	p.Role = policy.Role(role)
	return p, nil
}

func (s *Service) fromSession(ctx context.Context, r *http.Request) (*policy.Principal, error) {
	c, err := r.Cookie(SessionCookie)
	if err != nil || c.Value == "" {
		return nil, nil
	}
	return scanPrincipal(s.st.R.QueryRowContext(ctx, `
		SELECT `+principalCols+` FROM sessions x JOIN users u ON u.id = x.user_id
		WHERE x.token_hash = ? AND x.expires_at > ? AND u.disabled = 0`, secrets.Hash(c.Value), store.NowMS()))
}

type tokenRef struct {
	id, name string
	agent    bool
}

type tokenKey struct{}

func AgentToken(ctx context.Context) bool {
	t, _ := ctx.Value(tokenKey{}).(tokenRef)
	return t.agent
}

func (s *Service) fromToken(ctx context.Context, bearer string) (*policy.Principal, tokenRef, error) {
	var t tokenRef
	if !strings.HasPrefix(bearer, TokenPrefix) {
		return nil, t, nil
	}
	row := s.st.R.QueryRowContext(ctx, `
		SELECT `+principalCols+`, t.scope, t.id, t.name, t.agent FROM api_tokens t JOIN users u ON u.id = t.user_id
		WHERE t.token_hash = ? AND u.disabled = 0`, secrets.Hash(bearer))
	p := &policy.Principal{AppToken: true}
	var role, scope string
	if err := row.Scan(&p.UserID, &p.Email, &p.Name, &role, &scope, &t.id, &t.name, &t.agent); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, t, nil
		}
		return nil, t, err
	}
	p.Role = policy.Role(role)
	p.ReadOnly = scope == "read"
	_, _ = s.st.W.ExecContext(ctx, "UPDATE api_tokens SET last_used_at = ? WHERE id = ?", store.NowMS(), t.id)
	return p, t, nil
}

func bearerToken(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if len(h) > 7 && strings.EqualFold(h[:7], "Bearer ") {
		return strings.TrimSpace(h[7:])
	}
	return ""
}

func (s *Service) Principal(r *http.Request) (*policy.Principal, error) {
	p, _, err := s.principal(r)
	return p, err
}

func (s *Service) principal(r *http.Request) (*policy.Principal, tokenRef, error) {
	ctx := r.Context()
	if b := bearerToken(r); b != "" {
		ip := s.ClientIP(r)
		if s.badTokenLimit.Exhausted(ip) {
			return nil, tokenRef{}, httpx.Fail(http.StatusTooManyRequests, "rate_limited", "too many failed attempts")
		}
		p, t, err := s.fromToken(ctx, b)
		if err != nil {
			return nil, t, err
		}
		if p == nil {
			s.badTokenLimit.Spend(ip)
			s.authFailure(r, "bad_token")
			return nil, t, httpx.ErrUnauthorized
		}
		return p, t, nil
	}
	p, err := s.fromSession(ctx, r)
	return p, tokenRef{}, err
}

type principalKey struct{}

func PrincipalFrom(ctx context.Context) *policy.Principal {
	p, _ := ctx.Value(principalKey{}).(*policy.Principal)
	return p
}

func (s *Service) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, t, err := s.principal(r)
		if err != nil {
			httpx.Problem(w, r, s.log, err)
			return
		}
		if p != nil {
			ctx := context.WithValue(r.Context(), principalKey{}, p)
			if p.AppToken {
				ctx = context.WithValue(ctx, tokenKey{}, t)
			}
			r = r.WithContext(ctx)
		}
		next.ServeHTTP(w, r)
	})
}

type Handler func(w http.ResponseWriter, r *http.Request) error

type PrincipalHandler func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error

func (s *Service) Public(h Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			httpx.Problem(w, r, s.log, err)
		}
	}
}

func (s *Service) Signed(h PrincipalHandler) http.HandlerFunc {
	return s.Public(func(w http.ResponseWriter, r *http.Request) error {
		p := PrincipalFrom(r.Context())
		if p == nil {
			return httpx.ErrUnauthorized
		}
		if p.ReadOnly && httpx.IsUnsafe(r.Method) {
			return httpx.ErrReadOnly
		}
		return h(w, r, p)
	})
}

func (s *Service) Session(h PrincipalHandler) http.HandlerFunc {
	return s.Signed(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if p.AppToken {
			return httpx.ErrSessionOnly
		}
		return h(w, r, p)
	})
}

func (s *Service) Require(a policy.Action, h PrincipalHandler) http.HandlerFunc {
	return s.Public(func(w http.ResponseWriter, r *http.Request) error {
		p := PrincipalFrom(r.Context())
		var refusal *httpx.APIError
		switch {
		case p == nil:
			refusal = httpx.ErrUnauthorized
		case p.ReadOnly && httpx.IsUnsafe(r.Method):
			refusal = httpx.ErrReadOnly
		case !policy.Can(p, a):
			refusal = httpx.ErrForbidden
		}
		if refusal == nil {
			return h(w, r, p)
		}
		if err := s.Record(r, nil, s.Actor(r, p), "access.refused", "", "", audit.Refused, map[string]any{
			"asked": string(a), "status": refusal.Status, "code": refusal.Code, "method": r.Method, "path": r.URL.Path,
		}); err != nil {
			return err
		}
		return refusal
	})
}
