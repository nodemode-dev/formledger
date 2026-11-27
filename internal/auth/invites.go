package auth

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/nodemode-ai/formledger/internal/audit"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/ids"
	"github.com/nodemode-ai/formledger/internal/policy"
	"github.com/nodemode-ai/formledger/internal/secrets"
	"github.com/nodemode-ai/formledger/internal/store"
)

const inviteTTL = 14 * 24 * time.Hour

type Invite struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	CreatedBy string `json:"createdBy"`
	CreatedAt int64  `json:"createdAt"`
	ExpiresAt int64  `json:"expiresAt"`
}

func invitableRole(r string) bool {
	return policy.ValidRole(r) && r != string(policy.Owner)
}

func (s *Service) handleCreateInvite(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	ctx := r.Context()
	if claim, err := s.claimRequired(ctx); err != nil {
		return err
	} else if claim {
		return errClaim
	}
	var in struct {
		Email string `json:"email"`
		Role  string `json:"role"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if !invitableRole(in.Role) {
		return httpx.Fail(http.StatusBadRequest, "bad_role", "role must be accountant, sales, purchasing, stock or viewer")
	}
	email := ""
	if strings.TrimSpace(in.Email) != "" {
		var err error
		if email, err = NormalizeEmail(in.Email); err != nil {
			return err
		}
	}
	token := secrets.Token("", 24)
	now := time.Now()
	inv := Invite{ID: ids.New(), Email: email, Role: in.Role, CreatedBy: p.UserID, CreatedAt: now.UnixMilli(), ExpiresAt: now.Add(inviteTTL).UnixMilli()}
	if err := s.st.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO invites (id, token_hash, email, role, created_by, created_at, expires_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, inv.ID, secrets.Hash(token), inv.Email, inv.Role, inv.CreatedBy, inv.CreatedAt, inv.ExpiresAt); err != nil {
			return err
		}
		return s.Record(r, tx, s.Actor(r, p), "invite.create", "invite", inv.ID, audit.OK,
			map[string]any{"email": inv.Email, "role": inv.Role, "expiresAt": inv.ExpiresAt})
	}); err != nil {
		return err
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"invite": inv, "token": token, "url": "/invite/" + token})
	return nil
}

func (s *Service) handleListInvites(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
	rows, err := s.st.R.QueryContext(r.Context(), `SELECT id, email, role, COALESCE(created_by, ''), created_at, expires_at
		FROM invites WHERE accepted_at = 0 AND expires_at > ? ORDER BY created_at DESC`, store.NowMS())
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []Invite{}
	for rows.Next() {
		var i Invite
		if err := rows.Scan(&i.ID, &i.Email, &i.Role, &i.CreatedBy, &i.CreatedAt, &i.ExpiresAt); err != nil {
			return err
		}
		out = append(out, i)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"invites": out})
	return nil
}

func (s *Service) handleDeleteInvite(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	ctx := r.Context()
	id := r.PathValue("id")
	if err := s.st.Tx(ctx, func(tx *sql.Tx) error {
		var email, role string
		if err := tx.QueryRowContext(ctx, "DELETE FROM invites WHERE id = ? AND accepted_at = 0 RETURNING email, role", id).Scan(&email, &role); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return httpx.ErrNotFound
			}
			return err
		}
		return s.Record(r, tx, s.Actor(r, p), "invite.revoke", "invite", id, audit.OK, map[string]any{"email": email, "role": role})
	}); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Service) openInvite(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, token string) (*Invite, error) {
	var i Invite
	err := q.QueryRowContext(ctx, `SELECT id, email, role, COALESCE(created_by, ''), created_at, expires_at
		FROM invites WHERE token_hash = ? AND accepted_at = 0 AND expires_at > ?`, secrets.Hash(token), store.NowMS()).
		Scan(&i.ID, &i.Email, &i.Role, &i.CreatedBy, &i.CreatedAt, &i.ExpiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, httpx.Fail(http.StatusNotFound, "invite_gone", "this invitation was used, withdrawn or has expired")
	}
	return &i, err
}

func (s *Service) handleGetInvite(w http.ResponseWriter, r *http.Request) error {
	i, err := s.openInvite(r.Context(), s.st.R, r.PathValue("token"))
	if err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"email": i.Email, "role": i.Role, "expiresAt": i.ExpiresAt})
	return nil
}

func (s *Service) handleAcceptInvite(w http.ResponseWriter, r *http.Request) error {
	var in credentials
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if err := in.clean(true); err != nil {
		return err
	}
	ctx := r.Context()
	token := r.PathValue("token")
	var id string
	err := s.st.Tx(ctx, func(tx *sql.Tx) error {
		i, err := s.openInvite(ctx, tx, token)
		if err != nil {
			return err
		}
		if i.Email != "" && !strings.EqualFold(i.Email, in.Email) {
			return httpx.Fail(http.StatusForbidden, "wrong_email", "this invitation is for another email address")
		}
		if id, err = s.createUser(ctx, tx, in.Email, in.Name, in.Password, i.Role); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "UPDATE invites SET accepted_at = ?, accepted_by = ? WHERE id = ?", store.NowMS(), id, i.ID); err != nil {
			return err
		}
		return s.Record(r, tx, audit.Actor{Kind: audit.KindUser, ID: id, Name: in.Email, Role: i.Role}, "invite.accept", "invite", i.ID, audit.OK,
			map[string]any{"userId": id, "role": i.Role, "invitedBy": i.CreatedBy})
	})
	if err != nil {
		return err
	}
	return s.signedIn(w, r, id)
}
