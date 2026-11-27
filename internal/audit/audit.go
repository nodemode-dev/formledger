package audit

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/nodemode-ai/formledger/internal/policy"
	"github.com/nodemode-ai/formledger/internal/store"
)

const (
	OK      = "ok"
	Refused = "refused"

	KindUser      = "user"
	KindAppToken  = "app_token"
	KindAnonymous = "anonymous"
)

type Actor struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

func User(p *policy.Principal) Actor {
	if p == nil {
		return Actor{Kind: KindAnonymous}
	}
	return Actor{Kind: KindUser, ID: p.UserID, Name: p.Email, Role: string(p.Role)}
}

func AppToken(p *policy.Principal, tokenID, tokenName string) Actor {
	return Actor{Kind: KindAppToken, ID: tokenID, Name: tokenName, Role: string(p.Role)}
}

func Anonymous(name string) Actor { return Actor{Kind: KindAnonymous, Name: name} }

type Entry struct {
	Actor      Actor
	Action     string
	ObjectKind string
	ObjectID   string
	Outcome    string
	Peer       string
	Detail     map[string]any
}

type Log struct {
	st  *store.Store
	log *slog.Logger
}

func New(st *store.Store, log *slog.Logger) *Log { return &Log{st: st, log: log} }

func (l *Log) Record(ctx context.Context, q store.Querier, e Entry) error {
	if q == nil {
		q = l.st.W
	}
	if e.Outcome == "" {
		e.Outcome = OK
	}
	if e.Actor.Kind == "" {
		e.Actor.Kind = KindAnonymous
	}
	detail := []byte("{}")
	if len(e.Detail) > 0 {
		b, err := json.Marshal(e.Detail)
		if err != nil {
			return l.failed(e, err)
		}
		detail = b
	}
	_, err := q.ExecContext(ctx, `INSERT INTO audit_log (at, actor_kind, actor_id, actor_name, actor_role, action, object_kind, object_id, outcome, peer, detail)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		store.NowMS(), e.Actor.Kind, e.Actor.ID, e.Actor.Name, e.Actor.Role, e.Action, e.ObjectKind, e.ObjectID, e.Outcome, e.Peer, string(detail))
	if err != nil {
		return l.failed(e, err)
	}
	return nil
}

func (l *Log) failed(e Entry, err error) error {
	l.log.Error("formledger audit write failed", "action", e.Action, "actor", e.Actor.ID, "outcome", e.Outcome, "err", err)
	return err
}
