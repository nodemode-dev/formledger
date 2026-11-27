package purchaseflow

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/nodemode-ai/formledger/internal/store"
)

func liveAmendment(ctx context.Context, q store.Querier, d *Doc) (string, error) {
	var id string
	err := q.QueryRowContext(ctx, `SELECT id FROM purchase_docs WHERE amends_id = ? AND status <> 'cancelled' ORDER BY created_at, id LIMIT 1`, d.ID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return id, err
}

func checkAmendable(ctx context.Context, q store.Querier, d *Doc) error {
	if err := checkOrder(d); err != nil {
		return err
	}
	if d.Status == "draft" {
		return refuse(CodeIsDraft, fmt.Sprintf("%s is a draft; edit it instead of amending it", label(d)))
	}
	other, err := liveAmendment(ctx, q, d)
	if err != nil {
		return err
	}
	if other != "" {
		return refuse(CodeAlreadyAmended, fmt.Sprintf("%s already has amendment %s that is not cancelled", label(d), other))
	}
	if d.Status == "posted" {
		return checkNoLiveDependent(ctx, q, d, "")
	}
	return nil
}

func amendedToReplace(ctx context.Context, q store.Querier, amendment *Doc) (*Doc, error) {
	orig, err := loadHead(ctx, q, *amendment.AmendsID)
	if err != nil {
		return nil, err
	}
	if orig.Status != "posted" {
		return nil, nil
	}
	if err := checkNoLiveDependent(ctx, q, orig, CodeAmendedDependent); err != nil {
		return nil, err
	}
	return orig, nil
}

func (s *Service) Amend(ctx context.Context, id, date string, a Actor) (*Doc, error) {
	return s.run(ctx, a, "purchase.amend", id, func(tx *sql.Tx) (*Doc, map[string]any, error) {
		d, err := loadDoc(ctx, tx, id)
		if err != nil {
			return nil, nil, err
		}
		if err := checkAmendable(ctx, tx, d); err != nil {
			return nil, nil, err
		}
		when := d.Date
		if date != "" {
			if when, err = pickDate(date); err != nil {
				return nil, nil, err
			}
		}
		nid, err := copyDoc(ctx, tx, d, link{kind: d.Kind, date: when, sourceID: d.SourceID, amendsID: &d.ID, warehouseID: d.WarehouseID}, a)
		if err != nil {
			return nil, nil, err
		}
		out, err := loadDoc(ctx, tx, nid)
		return out, map[string]any{"amendment": nid, "amends": label(d)}, err
	})
}
