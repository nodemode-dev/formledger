package suppliers

import (
	"context"

	"github.com/nodemode-ai/formledger/internal/store"
)

var documentTables = []string{"purchase_docs", "payments_made"}

func (s *Service) HasDocuments(ctx context.Context, q store.Querier, id string) (bool, error) {
	q = s.reader(q)
	for _, t := range documentTables {
		var n int
		if err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, t).Scan(&n); err != nil {
			return false, err
		}
		if n == 0 {
			continue
		}
		if err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM `+t+` WHERE supplier_id = ?)`, id).Scan(&n); err != nil {
			return false, err
		}
		if n == 1 {
			return true, nil
		}
	}
	return false, nil
}
