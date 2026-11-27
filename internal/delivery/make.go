package delivery

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"

	"github.com/nodemode-ai/formledger/internal/audit"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/ids"
	"github.com/nodemode-ai/formledger/internal/posting"
	"github.com/nodemode-ai/formledger/internal/stock"
	"github.com/nodemode-ai/formledger/internal/store"
)

func findWarehouse(ctx context.Context, q store.Querier, ref string) (string, error) {
	if ref == "" {
		return "", httpx.Fail(http.StatusBadRequest, "warehouse_required", "name the warehouse the goods leave from")
	}
	var id string
	var active bool
	err := q.QueryRowContext(ctx, `SELECT id, active FROM warehouses WHERE code = ? OR id = ? ORDER BY code = ? DESC LIMIT 1`,
		ref, ref, ref).Scan(&id, &active)
	if errors.Is(err, sql.ErrNoRows) {
		return "", refuse("warehouse_not_found", "no warehouse with code or id "+ref)
	}
	if err != nil {
		return "", err
	}
	if !active {
		return "", refuse("warehouse_inactive", "warehouse "+ref+" is inactive")
	}
	return id, nil
}

type orderLine struct {
	id, item, description string
	qty                   int64
}

func orderHead(ctx context.Context, q store.Querier, id string) (kind, status, customer string, number *string, err error) {
	err = q.QueryRowContext(ctx, `SELECT kind, status, customer_id, number FROM sales_docs WHERE id = ?`, id).Scan(&kind, &status, &customer, &number)
	if errors.Is(err, sql.ErrNoRows) {
		err = httpx.Fail(http.StatusNotFound, "doc_not_found", "no sales document with id "+id)
	}
	return
}

func orderLines(ctx context.Context, q store.Querier, orderID string) ([]orderLine, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, item_id, description, quantity_milli FROM sales_lines
		WHERE doc_id = ? AND item_id IS NOT NULL ORDER BY line_no`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []orderLine
	for rows.Next() {
		var l orderLine
		if err := rows.Scan(&l.id, &l.item, &l.description, &l.qty); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (s *Service) Make(ctx context.Context, orderID, warehouse, date string, a posting.Actor) (*Note, error) {
	if date == "" {
		date = posting.Today()
	}
	if !posting.ValidDate(date) {
		return nil, httpx.Fail(http.StatusBadRequest, "bad_date", "date must be a calendar date written YYYY-MM-DD")
	}
	var out *Note
	err := s.st.Tx(ctx, func(tx *sql.Tx) error {
		kind, status, customer, number, err := orderHead(ctx, tx, orderID)
		if err != nil {
			return err
		}
		if kind != "order" || status != "posted" {
			return refuse("not_confirmed_order", fmt.Sprintf("document %s is a %s %s; a delivery note is made from a confirmed order", orderID, status, kind))
		}
		var existing string
		err = tx.QueryRowContext(ctx, `SELECT id FROM delivery_notes WHERE sales_order_id = ? AND status <> 'cancelled' LIMIT 1`, orderID).Scan(&existing)
		if err == nil {
			return refuse("already_delivered", fmt.Sprintf("order %s already has delivery note %s; part deliveries are not in this phase, so cancel or delete it before making another", orderID, existing))
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		wh, err := findWarehouse(ctx, tx, warehouse)
		if err != nil {
			return err
		}
		lines, err := orderLines(ctx, tx, orderID)
		if err != nil {
			return err
		}
		var stocked []orderLine
		for _, l := range lines {
			_, _, ok, err := stock.IsStocked(ctx, tx, l.item)
			if err != nil {
				return err
			}
			if ok {
				stocked = append(stocked, l)
			}
		}
		if len(stocked) == 0 {
			return refuse("nothing_to_deliver", fmt.Sprintf("order %s has no line whose item is stocked", orderID))
		}
		id := ids.New()
		if _, err := tx.ExecContext(ctx, `INSERT INTO delivery_notes (id, doc_date, sales_order_id, customer_id, warehouse_id, status, created_by, created_at)
			VALUES (?, ?, ?, ?, ?, 'draft', ?, ?)`, id, date, orderID, customer, wh, a.Who.ID, store.NowMS()); err != nil {
			return err
		}
		for i, l := range stocked {
			if _, err := tx.ExecContext(ctx, `INSERT INTO delivery_lines (id, note_id, line_no, sales_line_id, item_id, description, quantity_milli)
				VALUES (?, ?, ?, ?, ?, ?, ?)`, ids.New(), id, i+1, l.id, l.item, l.description, l.qty); err != nil {
				return err
			}
		}
		if out, err = loadNote(ctx, tx, id); err != nil {
			return err
		}
		return s.record(ctx, tx, a, "delivery.make", id, audit.OK, map[string]any{"orderId": orderID, "orderNumber": number, "warehouseId": wh})
	})
	if err != nil {
		return nil, s.refused(ctx, a, "delivery.make", orderID, err)
	}
	return out, nil
}
