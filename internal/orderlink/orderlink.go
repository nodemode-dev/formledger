package orderlink

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/store"
)

type Side struct {
	party, orderSQL, overSQL string
}

func side(party, parties, docs, lines string) Side {
	return Side{
		party: party,
		orderSQL: `SELECT d.kind, d.` + party + `_id, o.` + party + `_id, COALESCE(o.number, o.id), p.code
			FROM ` + docs + ` d JOIN ` + docs + ` o ON o.id = d.source_id AND o.kind = 'order' JOIN ` + parties + ` p ON p.id = o.` + party + `_id
			WHERE d.id = ? AND d.kind <> 'order'`,
		overSQL: `SELECT i.code, ` + shown("SUM(x.made)") + `, ` + shown("SUM(x.ordered)") + ` FROM (
				SELECT item_id, quantity_milli AS made, 0 AS ordered FROM ` + lines + ` WHERE doc_id = ?1 AND item_id IS NOT NULL
				UNION ALL
				SELECT l.item_id, 0, l.quantity_milli FROM ` + lines + ` l JOIN ` + docs + ` d ON d.source_id = l.doc_id
				WHERE d.id = ?1 AND l.item_id IS NOT NULL
			) x JOIN items i ON i.id = x.item_id
			GROUP BY x.item_id HAVING SUM(x.made) > SUM(x.ordered) ORDER BY i.code LIMIT 1`,
	}
}

func shown(milli string) string {
	return `rtrim(rtrim(printf('%d.%03d', ` + milli + ` / 1000, ` + milli + ` % 1000), '0'), '.')`
}

var (
	Sales    = side("customer", "customers", "sales_docs", "sales_lines")
	Purchase = side("supplier", "suppliers", "purchase_docs", "purchase_lines")
)

func refuse(code, message string) *httpx.APIError {
	return httpx.Fail(http.StatusUnprocessableEntity, code, message)
}

func (s Side) order(ctx context.Context, q store.Querier, docID, partyID string) (kind, order string, err error) {
	var own, ordered, code string
	err = q.QueryRowContext(ctx, s.orderSQL, docID).Scan(&kind, &own, &ordered, &order, &code)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", nil
	}
	if err != nil {
		return "", "", err
	}
	if partyID == "" {
		partyID = own
	}
	if partyID != ordered {
		return "", "", refuse("source_party", fmt.Sprintf("this %s is made from order %s, which is for %s %s; it cannot name another %s",
			kind, order, s.party, code, s.party))
	}
	return kind, order, nil
}

func (s Side) CheckParty(ctx context.Context, q store.Querier, docID, partyID string) error {
	_, _, err := s.order(ctx, q, docID, partyID)
	return err
}

func (s Side) CheckWithinOrder(ctx context.Context, q store.Querier, docID string) error {
	kind, order, err := s.order(ctx, q, docID, "")
	if err != nil || order == "" {
		return err
	}
	var item, made, ordered string
	err = q.QueryRowContext(ctx, s.overSQL, docID).Scan(&item, &made, &ordered)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return refuse("over_ordered", fmt.Sprintf("this %s is for %s of item %s, but order %s is for %s; put what was not ordered on a document of its own",
		kind, made, item, order, ordered))
}
