package auth

import (
	"crypto/subtle"
	"database/sql"
	"net"
	"net/http"
	"os/user"
	"strings"

	"github.com/nodemode-ai/formledger/internal/audit"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/policy"
)

const desktopEmail = "owner@localhost"

func (s *Service) SetDesktopKey(key string) { s.desktopKey = key }

func (s *Service) Desktop() bool { return s.desktopKey != "" }

func desktopName() string {
	if u, err := user.Current(); err == nil {
		for _, n := range []string{u.Name, u.Username} {
			if name, err := cleanName(strings.Split(n, ",")[0]); err == nil {
				return name
			}
		}
	}
	return "Owner"
}

func loopbackPeer(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func (s *Service) desktopOwner(r *http.Request) (string, error) {
	ctx := r.Context()
	s.setupMu.Lock()
	defer s.setupMu.Unlock()
	var id string
	err := s.st.R.QueryRowContext(ctx, "SELECT id FROM users WHERE role = 'owner' AND disabled = 0 ORDER BY created_at LIMIT 1").Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return "", err
	}
	need, err := s.SetupRequired(ctx)
	if err != nil {
		return "", err
	}
	if !need {
		return "", httpx.Fail(http.StatusConflict, "no_owner", "this data folder has accounts but no owner")
	}
	err = s.st.Tx(ctx, func(tx *sql.Tx) error {
		if id, err = s.createUser(ctx, tx, desktopEmail, desktopName(), "", string(policy.Owner)); err != nil {
			return err
		}
		return s.Record(r, tx, audit.Actor{Kind: audit.KindUser, ID: id, Name: desktopEmail, Role: string(policy.Owner)},
			"account.setup", "user", id, audit.OK, map[string]any{"desktop": true})
	})
	return id, err
}

func (s *Service) desktopRefused(r *http.Request, code string, e *httpx.APIError) error {
	if err := s.Record(r, nil, audit.Anonymous(""), "desktop.enter", "", "", audit.Refused, map[string]any{"code": code}); err != nil {
		return err
	}
	return e
}

func (s *Service) handleDesktopEnter(w http.ResponseWriter, r *http.Request) error {
	key := r.URL.Query().Get("key")
	if s.desktopKey == "" || !loopbackPeer(r) || subtle.ConstantTimeCompare([]byte(key), []byte(s.desktopKey)) != 1 {
		s.authFailure(r, "desktop_key")
		return s.desktopRefused(r, "desktop_key", httpx.Fail(http.StatusNotFound, "not_found", "not found"))
	}
	ctx := r.Context()
	id, err := s.desktopOwner(r)
	if err != nil {
		return err
	}
	_, locked, err := s.ownerLock(ctx)
	if err != nil {
		return err
	}
	s.claimMu.Lock()
	defer s.claimMu.Unlock()
	target := "/"
	session := "kept"
	if p, err := s.fromSession(ctx, r); err != nil || p == nil || p.UserID != id {
		if s.desktopClaimed {
			s.authFailure(r, "desktop_second_claim")
			return s.desktopRefused(r, "already_claimed", httpx.Fail(http.StatusConflict, "already_claimed", "the desktop window has already signed in; open FormLedger again to start a new window"))
		}
		session = "started"
		if locked {
			session = "unlock_pending"
		}
		a, err := s.userActor(ctx, s.st.W, id)
		if err != nil {
			return err
		}
		if err := s.Record(r, nil, a, "desktop.enter", "user", id, audit.OK, map[string]any{"session": session}); err != nil {
			return err
		}
		if locked {
			s.unlockPending = true
			target = "/?unlock=1"
		} else if err := s.StartSession(ctx, w, r, id); err != nil {
			return err
		}
	}
	s.desktopClaimed = true
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, target, http.StatusSeeOther)
	return nil
}

func (s *Service) handleDesktopUnlock(w http.ResponseWriter, r *http.Request) error {
	if s.desktopKey == "" || !loopbackPeer(r) {
		return httpx.ErrNotFound
	}
	var in struct {
		Password string `json:"password"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	s.claimMu.Lock()
	pending := s.unlockPending
	s.claimMu.Unlock()
	if !pending {
		return httpx.Fail(http.StatusConflict, "not_locked", "nothing to unlock; open the window from the desktop app")
	}
	var email string
	if err := s.st.R.QueryRowContext(ctx, "SELECT email FROM users WHERE role = 'owner' AND disabled = 0").Scan(&email); err != nil {
		return err
	}
	id, err := s.checkPassword(r, email, in.Password)
	if err != nil {
		return err
	}
	if err := s.recordSignin(r, id, "desktop.unlock", nil); err != nil {
		return err
	}
	s.claimMu.Lock()
	s.unlockPending = false
	s.claimMu.Unlock()
	return s.signedIn(w, r, id)
}
