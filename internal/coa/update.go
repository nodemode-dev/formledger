package coa

import (
	"context"

	"github.com/nodemode-ai/formledger/internal/store"
)

type Patch struct {
	Name   *string `json:"name,omitempty"`
	Active *bool   `json:"active,omitempty"`
	IsCash *bool   `json:"isCash,omitempty"`
}

func (s *Service) Update(ctx context.Context, q store.Querier, id string, p Patch) (before, after Account, err error) {
	before, err = s.Get(ctx, q, id)
	if err != nil {
		return
	}
	if p.Name == nil && p.Active == nil && p.IsCash == nil {
		return before, before, invalid("empty_patch", "give name, active or isCash")
	}
	name, active, cash := before.Name, before.Active, before.IsCash
	if p.Name != nil {
		if name, err = cleanName(*p.Name); err != nil {
			return
		}
	}
	if p.Active != nil {
		active = *p.Active
	}
	if p.IsCash != nil {
		if err = checkCash(*p.IsCash, before.Type, before.IsGroup); err != nil {
			return
		}
		cash = *p.IsCash
	}
	_, err = q.ExecContext(ctx, `UPDATE accounts SET name = ?, active = ?, is_cash = ?, updated_at = ? WHERE id = ?`,
		name, store.Bool(active), store.Bool(cash), store.NowMS(), id)
	if err != nil {
		return
	}
	after, err = s.Get(ctx, q, id)
	return
}
