package auth

import (
	"github.com/nodemode-ai/formledger/internal/app"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/policy"
)

type module struct{ s *Service }

func (s *Service) Module() app.Module { return module{s} }

func (module) ID() string { return "auth" }

func (m module) Mount(r *httpx.Router, _ *app.Deps) error {
	s := m.s
	r.HandleFunc("GET /api/auth/state", s.Public(s.handleState))
	r.HandleFunc("POST /api/setup", s.Public(s.handleSetup))
	r.HandleFunc("GET /desktop/enter", s.Public(s.handleDesktopEnter))
	r.HandleFunc("POST /api/desktop/unlock", s.Public(s.handleDesktopUnlock))
	r.HandleFunc("POST /api/auth/login", s.Public(s.handleLogin))
	r.HandleFunc("POST /api/auth/logout", s.Public(s.handleLogout))

	r.HandleFunc("GET /api/me", s.Signed(s.handleMe))
	r.HandleFunc("POST /api/me/key-backed-up", s.Session(s.handleKeyBackedUp))
	r.HandleFunc("POST /api/account/claim", s.Session(s.handleClaim))
	r.HandleFunc("POST /api/account/lock", s.Require(policy.SettingsManage, s.handleLock))
	r.HandleFunc("GET /api/me/tokens", s.Session(s.handleListTokens))
	r.HandleFunc("POST /api/me/tokens", s.Session(s.handleCreateToken))
	r.HandleFunc("DELETE /api/me/tokens/{id}", s.Session(s.handleDeleteToken))

	r.HandleFunc("POST /api/invites", s.Require(policy.UsersManage, s.handleCreateInvite))
	r.HandleFunc("GET /api/invites", s.Require(policy.UsersManage, s.handleListInvites))
	r.HandleFunc("DELETE /api/invites/{id}", s.Require(policy.UsersManage, s.handleDeleteInvite))
	r.HandleFunc("GET /api/invites/{token}", s.Public(s.handleGetInvite))
	r.HandleFunc("POST /api/invites/{token}/accept", s.Public(s.handleAcceptInvite))
	return nil
}
