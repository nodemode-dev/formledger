package purchaseflow

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/nodemode-ai/formledger/internal/store"
)

func checkConfirmed(d *Doc) error {
	switch d.Status {
	case "cancelled":
		return refuse(CodeAlreadyCancelled, fmt.Sprintf("%s is already cancelled", label(d)))
	case "draft":
		return refuse(CodeNotConfirmed, fmt.Sprintf("%s is a draft; delete a draft instead of cancelling it", label(d)))
	}
	return nil
}

func cancelInTx(ctx context.Context, tx *sql.Tx, d *Doc, a Actor) error {
	if err := checkOrder(d); err != nil {
		return err
	}
	if err := checkConfirmed(d); err != nil {
		return err
	}
	if err := checkNoLiveDependent(ctx, tx, d, ""); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE purchase_docs SET status = 'cancelled', cancelled_by = ?, cancelled_at = ?
		WHERE id = ? AND status = 'posted'`, a.Who.ID, store.NowMS(), d.ID)
	return err
}

func (s *Service) Cancel(ctx context.Context, id string, a Actor) (*Doc, error) {
	return s.run(ctx, a, "purchase.cancel", id, func(tx *sql.Tx) (*Doc, map[string]any, error) {
		d, err := loadHead(ctx, tx, id)
		if err != nil {
			return nil, nil, err
		}
		if err := cancelInTx(ctx, tx, d, a); err != nil {
			return nil, nil, err
		}
		out, err := loadDoc(ctx, tx, id)
		return out, map[string]any{"kind": d.Kind, "number": label(d)}, err
	})
}
