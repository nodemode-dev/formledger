package coa

import (
	"context"
	_ "embed"
	"encoding/json"

	"github.com/nodemode-ai/formledger/internal/store"
)

//go:embed starter.json
var starterJSON []byte

func StarterChart() ([]NewAccount, error) {
	var list []NewAccount
	err := json.Unmarshal(starterJSON, &list)
	return list, err
}

func (s *Service) LoadStarter(ctx context.Context, q store.Querier, currency string) (int, error) {
	n, err := s.count(ctx, q)
	if err != nil || n > 0 {
		return 0, err
	}
	list, err := StarterChart()
	if err != nil {
		return 0, err
	}
	for _, in := range list {
		in.Currency = currency
		if _, err := s.Create(ctx, q, in); err != nil {
			return 0, err
		}
	}
	return len(list), nil
}
