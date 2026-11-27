package purchaseflow

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/nodemode-ai/formledger/internal/store"
)

func warehouseByCode(ctx context.Context, q store.Querier, code string) (string, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return "", refuse(CodeWarehouseNeeded, "name the warehouse the goods arrive in")
	}
	var id string
	var active int64
	err := q.QueryRowContext(ctx, `SELECT id, active FROM warehouses WHERE code = ? OR id = ?`, code, code).Scan(&id, &active)
	if errors.Is(err, sql.ErrNoRows) {
		return "", refuse(CodeNoWarehouse, fmt.Sprintf("there is no warehouse %s", code))
	}
	if err != nil {
		return "", err
	}
	if active == 0 {
		return "", refuse(CodeNoWarehouse, fmt.Sprintf("warehouse %s is inactive", code))
	}
	return id, nil
}

func (s *Service) MakeReceipt(ctx context.Context, orderID, warehouse, date string, a Actor) (*Doc, error) {
	date, err := pickDate(date)
	if err != nil {
		return nil, err
	}
	return s.run(ctx, a, "purchase.make_receipt", orderID, func(tx *sql.Tx) (*Doc, map[string]any, error) {
		o, err := loadDoc(ctx, tx, orderID)
		if err != nil {
			return nil, nil, err
		}
		if err := checkOrder(o); err != nil {
			return nil, nil, err
		}
		if o.Status != "posted" {
			return nil, nil, refuse(CodeNotConfirmed, fmt.Sprintf("%s is %s; a goods receipt is made only from a confirmed order", label(o), o.Status))
		}
		if err := checkNoLiveDependent(ctx, tx, o, CodeHasReceipt, "receipt"); err != nil {
			return nil, nil, err
		}
		wh, err := warehouseByCode(ctx, tx, warehouse)
		if err != nil {
			return nil, nil, err
		}
		id, err := copyDoc(ctx, tx, o, link{kind: "receipt", date: date, sourceID: &o.ID, warehouseID: &wh}, a)
		if err != nil {
			return nil, nil, err
		}
		out, err := loadDoc(ctx, tx, id)
		return out, map[string]any{"receipt": id, "order": label(o), "warehouse": wh}, err
	})
}
