package auth

import (
	"context"
	"database/sql"
	"net/http"
	"strings"

	"github.com/nodemode-ai/formledger/internal/audit"
	"github.com/nodemode-ai/formledger/internal/ids"
	"github.com/nodemode-ai/formledger/internal/policy"
	"github.com/nodemode-ai/formledger/internal/secrets"
	"github.com/nodemode-ai/formledger/internal/store"
)

const TabTokenSuffix = " tab, FormLedger dock"

var dockActor = audit.Anonymous("FormLedger dock")

func (s *Service) MintTabToken(ctx context.Context, userID, program string) (id, plain string, err error) {
	name := strings.TrimSpace(program) + TabTokenSuffix
	plain = secrets.Token(TokenPrefix, 32)
	id = ids.New()
	prefix := plain[:len(TokenPrefix)+6]
	err = s.st.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO api_tokens (id, user_id, name, token_hash, prefix, scope, created_at, agent) VALUES (?, ?, ?, ?, ?, ?, ?, 1)`,
			id, userID, name, secrets.Hash(plain), prefix, "write", store.NowMS()); err != nil {
			return err
		}
		return s.audit.Record(ctx, tx, audit.Entry{Actor: dockActor, Action: "token.create", ObjectKind: "api_token", ObjectID: id,
			Detail: map[string]any{"name": name, "scope": "write", "prefix": prefix, "user": userID}})
	})
	return id, plain, err
}

func (s *Service) KeepForAgents(r *http.Request, p *policy.Principal) error {
	t, ok := r.Context().Value(tokenKey{}).(tokenRef)
	if !ok || t.agent || p.ReadOnly {
		return nil
	}
	ctx := r.Context()
	return s.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "UPDATE api_tokens SET agent = 1 WHERE id = ? AND agent = 0", t.id)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n == 0 {
			return err
		}
		return s.Record(r, tx, s.Actor(r, p), "token.agent", "api_token", t.id, audit.OK, map[string]any{"name": t.name, "why": "an agent used it"})
	})
}

func (s *Service) RevokeTabToken(ctx context.Context, id string) { s.revokeTab(ctx, id, "tab closed") }

func (s *Service) revokeTab(ctx context.Context, id, why string) {
	_ = s.st.Tx(ctx, func(tx *sql.Tx) error {
		var name string
		if err := tx.QueryRowContext(ctx, "DELETE FROM api_tokens WHERE id = ? AND name LIKE ? RETURNING name", id, "%"+TabTokenSuffix).Scan(&name); err != nil {
			return err
		}
		return s.audit.Record(ctx, tx, audit.Entry{Actor: dockActor, Action: "token.revoke", ObjectKind: "api_token", ObjectID: id, Detail: map[string]any{"name": name, "why": why}})
	})
}

func (s *Service) SweepTabTokens(ctx context.Context) {
	rows, err := s.st.R.QueryContext(ctx, "SELECT id FROM api_tokens WHERE name LIKE ?", "%"+TabTokenSuffix)
	if err != nil {
		return
	}
	var stale []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			stale = append(stale, id)
		}
	}
	rows.Close()
	for _, id := range stale {
		s.revokeTab(ctx, id, "left from an earlier run")
	}
}
