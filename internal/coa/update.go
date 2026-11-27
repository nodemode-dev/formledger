package coa

import (
	"context"

	"github.com/nodemode-ai/formledger/internal/store"
)

type Patch struct {
	Name   *string `json:"name,omitempty"`
	Active *bool   `json:"active,omitempty"`
}

func (s *Service) Update(ctx context.Context, q store.Querier, id string, p Patch) (before, after Account, err error) {
	before, err = s.Get(ctx, q, id)
	if err != nil {
		return
	}
	if p.Name == nil && p.Active == nil {
		return before, before, invalid("empty_patch", "give name or active")
	}
	name, active := before.Name, before.Active
	if p.Name != nil {
		if name, err = cleanName(*p.Name); err != nil {
			return
		}
	}
	if p.Active != nil {
		active = *p.Active
	}
	_, err = q.ExecContext(ctx, `UPDATE accounts SET name = ?, active = ?, updated_at = ? WHERE id = ?`,
		name, store.Bool(active), store.NowMS(), id)
	if err != nil {
		return
	}
	after, err = s.Get(ctx, q, id)
	return
}
