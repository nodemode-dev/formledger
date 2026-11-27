package audit

import (
	"context"
	"encoding/json"
	"strings"
	"time"
)

type Object struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

type Row struct {
	ID      int64           `json:"id"`
	At      int64           `json:"at"`
	Time    string          `json:"time"`
	Actor   Actor           `json:"actor"`
	Action  string          `json:"action"`
	Object  *Object         `json:"object,omitempty"`
	Outcome string          `json:"outcome"`
	Peer    string          `json:"peer"`
	Detail  json.RawMessage `json:"detail"`
}

type Filter struct {
	Actor  string
	Action string
	From   int64
	To     int64
	Before int64
	Limit  int
}

func likeEscape(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(s, "\\", "\\\\"), "_", "\\_"), "%", "\\%")
}

func (f Filter) where() (string, []any) {
	conds := []string{"1 = 1"}
	args := []any{}
	if f.Actor != "" {
		conds = append(conds, "(a.actor_id = ? OR a.actor_name = ? COLLATE NOCASE)")
		args = append(args, f.Actor, f.Actor)
	}
	switch {
	case strings.HasSuffix(f.Action, "."):
		conds = append(conds, "a.action LIKE ? ESCAPE '\\'")
		args = append(args, likeEscape(f.Action)+"%")
	case f.Action != "":
		conds = append(conds, "(a.action = ? OR a.action LIKE ? ESCAPE '\\')")
		args = append(args, f.Action, likeEscape(f.Action)+".%")
	}
	if f.From > 0 {
		conds = append(conds, "a.at >= ?")
		args = append(args, f.From)
	}
	if f.To > 0 {
		conds = append(conds, "a.at < ?")
		args = append(args, f.To)
	}
	if f.Before > 0 {
		conds = append(conds, "a.id < ?")
		args = append(args, f.Before)
	}
	return strings.Join(conds, " AND "), args
}

func (l *Log) Query(ctx context.Context, f Filter) ([]Row, int64, error) {
	if f.Limit <= 0 || f.Limit > 100000 {
		f.Limit = 50
	}
	where, args := f.where()
	rows, err := l.st.R.QueryContext(ctx, `SELECT a.id, a.at, a.actor_kind, a.actor_id, a.actor_name, a.actor_role, a.action, a.object_kind, a.object_id, a.outcome, a.peer, a.detail
		FROM audit_log a WHERE `+where+` ORDER BY a.id DESC LIMIT ?`, append(args, f.Limit+1)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []Row{}
	for rows.Next() {
		var r Row
		var kind, id, detail string
		if err := rows.Scan(&r.ID, &r.At, &r.Actor.Kind, &r.Actor.ID, &r.Actor.Name, &r.Actor.Role, &r.Action, &kind, &id, &r.Outcome, &r.Peer, &detail); err != nil {
			return nil, 0, err
		}
		r.Time = time.UnixMilli(r.At).UTC().Format(time.RFC3339Nano)
		if kind != "" || id != "" {
			r.Object = &Object{Kind: kind, ID: id}
		}
		r.Detail = json.RawMessage(detail)
		out = append(out, r)
	}
	var next int64
	if len(out) > f.Limit {
		out = out[:f.Limit]
		next = out[len(out)-1].ID
	}
	return out, next, rows.Err()
}
