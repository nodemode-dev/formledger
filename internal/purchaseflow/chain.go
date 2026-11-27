package purchaseflow

import (
	"context"
	"sort"

	"github.com/nodemode-ai/formledger/internal/store"
)

const chainLimit = 200

type ChainDoc struct {
	ID          string  `json:"id"`
	Kind        string  `json:"kind"`
	Number      *string `json:"number"`
	Date        string  `json:"date"`
	Status      string  `json:"status"`
	Total       int64   `json:"total"`
	Currency    string  `json:"currency"`
	SourceID    *string `json:"sourceId"`
	AmendsID    *string `json:"amendsId"`
	WarehouseID *string `json:"warehouseId"`
	EntryID     *string `json:"journalEntryId"`
	Relation    string  `json:"relation"`
	Of          string  `json:"of"`
	CreatedAt   int64   `json:"createdAt"`
}

type Chain struct {
	Doc    ChainDoc   `json:"doc"`
	Before []ChainDoc `json:"before"`
	After  []ChainDoc `json:"after"`
}

func summary(d *Doc, relation, of string) ChainDoc {
	return ChainDoc{ID: d.ID, Kind: d.Kind, Number: d.Number, Date: d.Date, Status: d.Status, Total: d.Total,
		Currency: d.Currency, SourceID: d.SourceID, AmendsID: d.AmendsID, WarehouseID: d.WarehouseID,
		EntryID: d.JournalEntryID, Relation: relation, Of: of, CreatedAt: d.CreatedAt}
}

func byCreated(rows []ChainDoc) {
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].CreatedAt < rows[j].CreatedAt })
}

func (s *Service) Chain(ctx context.Context, id string) (*Chain, error) {
	q := s.st.R
	d, err := loadHead(ctx, q, id)
	if err != nil {
		return nil, err
	}
	c := &Chain{Doc: summary(d, "self", "")}
	seen := map[string]bool{d.ID: true}
	if c.Before, err = walkBefore(ctx, q, d, seen); err != nil {
		return nil, err
	}
	if c.After, err = walkAfter(ctx, q, d, seen); err != nil {
		return nil, err
	}
	byCreated(c.Before)
	byCreated(c.After)
	return c, nil
}

func walkBefore(ctx context.Context, q store.Querier, start *Doc, seen map[string]bool) ([]ChainDoc, error) {
	out := []ChainDoc{}
	queue := []*Doc{start}
	for len(queue) > 0 && len(out) < chainLimit {
		d := queue[0]
		queue = queue[1:]
		for _, up := range []struct {
			id  *string
			rel string
		}{{d.SourceID, "source"}, {d.AmendsID, "amended"}} {
			if up.id == nil || seen[*up.id] {
				continue
			}
			seen[*up.id] = true
			p, err := loadHead(ctx, q, *up.id)
			if err != nil {
				return nil, err
			}
			out = append(out, summary(p, up.rel, d.ID))
			queue = append(queue, p)
		}
	}
	return out, nil
}

func children(ctx context.Context, q store.Querier, id string) ([]*Doc, error) {
	rows, err := q.QueryContext(ctx, `SELECT `+docColumns+` FROM purchase_docs WHERE source_id = ? OR amends_id = ?
		ORDER BY created_at, id`, id, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var found []*Doc
	for rows.Next() {
		n := &Doc{}
		if err := scanDoc(rows, n); err != nil {
			return nil, err
		}
		found = append(found, n)
	}
	return found, rows.Err()
}

func walkAfter(ctx context.Context, q store.Querier, start *Doc, seen map[string]bool) ([]ChainDoc, error) {
	out := []ChainDoc{}
	queue := []*Doc{start}
	for len(queue) > 0 && len(out) < chainLimit {
		d := queue[0]
		queue = queue[1:]
		found, err := children(ctx, q, d.ID)
		if err != nil {
			return nil, err
		}
		for _, n := range found {
			if seen[n.ID] {
				continue
			}
			seen[n.ID] = true
			rel := "made"
			if n.AmendsID != nil && *n.AmendsID == d.ID {
				rel = "amendment"
			}
			out = append(out, summary(n, rel, d.ID))
			queue = append(queue, n)
		}
	}
	return out, nil
}
