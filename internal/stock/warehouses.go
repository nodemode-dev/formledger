package stock

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/ids"
	"github.com/nodemode-ai/formledger/internal/store"
)

type Warehouse struct {
	ID        string `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Active    bool   `json:"active"`
	CreatedAt int64  `json:"createdAt"`
	UpdatedAt int64  `json:"updatedAt"`
}

type NewWarehouse struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type WarehousePatch struct {
	Name   *string `json:"name,omitempty"`
	Active *bool   `json:"active,omitempty"`
}

const selectWarehouse = `SELECT id, code, name, active, created_at, updated_at FROM warehouses`

func scanWarehouse(r interface{ Scan(...any) error }) (Warehouse, error) {
	var w Warehouse
	var active int
	err := r.Scan(&w.ID, &w.Code, &w.Name, &active, &w.CreatedAt, &w.UpdatedAt)
	w.Active = active == 1
	return w, err
}

func cleanCode(code string) (string, error) {
	code = strings.TrimSpace(code)
	if code == "" || len(code) > 40 {
		return "", invalid("bad_code", "code must be 1 to 40 characters")
	}
	for _, c := range code {
		if !(c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c == '.' || c == '-' || c == '_') {
			return "", invalid("bad_code", "code may hold only letters, digits, dots, hyphens and underscores")
		}
	}
	return code, nil
}

func cleanName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if n := len([]rune(name)); n < 1 || n > 120 {
		return "", invalid("bad_name", "name must be 1 to 120 characters")
	}
	return name, nil
}

func Warehouses(ctx context.Context, q store.Querier) ([]Warehouse, error) {
	rows, err := q.QueryContext(ctx, selectWarehouse+` ORDER BY code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Warehouse{}
	for rows.Next() {
		w, err := scanWarehouse(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

func GetWarehouse(ctx context.Context, q store.Querier, id string) (Warehouse, error) {
	w, err := scanWarehouse(q.QueryRowContext(ctx, selectWarehouse+` WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return w, httpx.Fail(http.StatusNotFound, "warehouse_not_found", "no warehouse with id "+id)
	}
	return w, err
}

func ResolveWarehouse(ctx context.Context, q store.Querier, code string) (Warehouse, error) {
	w, err := scanWarehouse(q.QueryRowContext(ctx, selectWarehouse+` WHERE code = ? OR id = ?`, code, code))
	if errors.Is(err, sql.ErrNoRows) {
		return w, invalid("unknown_warehouse", "no warehouse with code "+code)
	}
	return w, err
}

func CreateWarehouse(ctx context.Context, q store.Querier, in NewWarehouse) (Warehouse, error) {
	code, err := cleanCode(in.Code)
	if err != nil {
		return Warehouse{}, err
	}
	name, err := cleanName(in.Name)
	if err != nil {
		return Warehouse{}, err
	}
	var n int
	if err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM warehouses WHERE code = ?`, code).Scan(&n); err != nil {
		return Warehouse{}, err
	}
	if n > 0 {
		return Warehouse{}, httpx.Fail(http.StatusConflict, "code_taken", "a warehouse with code "+code+" already exists")
	}
	id, now := ids.New(), store.NowMS()
	if _, err := q.ExecContext(ctx, `INSERT INTO warehouses (id, code, name, active, created_at, updated_at) VALUES (?, ?, ?, 1, ?, ?)`,
		id, code, name, now, now); err != nil {
		return Warehouse{}, err
	}
	return GetWarehouse(ctx, q, id)
}

func warehouseHolds(ctx context.Context, q store.Querier, id string) (bool, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM (SELECT item_id FROM stock_moves WHERE warehouse_id = ?
		GROUP BY item_id HAVING SUM(qty_milli) <> 0)`, id).Scan(&n)
	return n > 0, err
}

func UpdateWarehouse(ctx context.Context, q store.Querier, id string, p WarehousePatch) (before, after Warehouse, err error) {
	before, err = GetWarehouse(ctx, q, id)
	if err != nil {
		return
	}
	after = before
	if p.Name != nil {
		if after.Name, err = cleanName(*p.Name); err != nil {
			return
		}
	}
	if p.Active != nil {
		if before.Active && !*p.Active {
			holds, herr := warehouseHolds(ctx, q, id)
			if herr != nil {
				return before, after, herr
			}
			if holds {
				return before, after, invalid("warehouse_holds_stock", "warehouse "+before.Code+" still holds stock; move or issue it before deactivating")
			}
		}
		after.Active = *p.Active
	}
	if _, err = q.ExecContext(ctx, `UPDATE warehouses SET name = ?, active = ?, updated_at = ? WHERE id = ?`,
		after.Name, store.Bool(after.Active), store.NowMS(), id); err != nil {
		return
	}
	after, err = GetWarehouse(ctx, q, id)
	return
}
