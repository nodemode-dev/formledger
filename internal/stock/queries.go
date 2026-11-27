package stock

import (
	"context"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/money"
	"github.com/nodemode-ai/formledger/internal/store"
)

type Balance struct {
	ItemID        string `json:"itemId"`
	ItemCode      string `json:"itemCode"`
	ItemName      string `json:"itemName"`
	WarehouseID   string `json:"warehouseId"`
	WarehouseCode string `json:"warehouseCode"`
	QtyMilli      int64  `json:"qtyMilli"`
}

func Balances(ctx context.Context, q store.Querier, asOf, warehouseID, itemID string) ([]Balance, error) {
	rows, err := q.QueryContext(ctx, `SELECT m.item_id, i.code, i.name, m.warehouse_id, w.code, SUM(m.qty_milli)
		FROM stock_moves m JOIN items i ON i.id = m.item_id JOIN warehouses w ON w.id = m.warehouse_id
		WHERE m.move_date <= ? AND (? = '' OR m.warehouse_id = ?) AND (? = '' OR m.item_id = ?)
		GROUP BY m.item_id, m.warehouse_id HAVING SUM(m.qty_milli) <> 0 ORDER BY i.code, w.code`,
		asOf, warehouseID, warehouseID, itemID, itemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Balance{}
	for rows.Next() {
		var b Balance
		if err := rows.Scan(&b.ItemID, &b.ItemCode, &b.ItemName, &b.WarehouseID, &b.WarehouseCode, &b.QtyMilli); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

type MoveRow struct {
	ID                string `json:"id"`
	Seq               int64  `json:"seq"`
	ItemID            string `json:"itemId"`
	ItemCode          string `json:"itemCode"`
	WarehouseID       string `json:"warehouseId"`
	WarehouseCode     string `json:"warehouseCode"`
	Date              string `json:"date"`
	QtyMilli          int64  `json:"qtyMilli"`
	UnitCost          int64  `json:"unitCost"`
	Value             int64  `json:"value"`
	ItemQtyAfter      int64  `json:"itemQtyAfter"`
	ItemValueAfter    int64  `json:"itemValueAfter"`
	WarehouseQtyAfter int64  `json:"warehouseQtyAfter"`
	SourceKind        string `json:"sourceKind"`
	SourceID          string `json:"sourceId"`
	ReversesID        string `json:"reversesId"`
	CreatedBy         string `json:"createdBy"`
	CreatedAt         int64  `json:"createdAt"`
}

type MoveFilter struct {
	ItemID, WarehouseID, From, To string
	Limit                         int
	Cursor                        string
}

func Moves(ctx context.Context, q store.Querier, f MoveFilter) ([]MoveRow, string, error) {
	c, err := httpx.DecodeCursor(f.Cursor)
	if err != nil {
		return nil, "", err
	}
	if f.Limit <= 0 || f.Limit > 500 {
		f.Limit = 100
	}
	rows, err := q.QueryContext(ctx, `SELECT m.id, m.seq, m.item_id, i.code, m.warehouse_id, w.code, m.move_date, m.qty_milli,
		m.unit_cost, m.value, m.item_qty_after, m.item_value_after, m.warehouse_qty_after, m.source_kind, m.source_id,
		COALESCE(m.reverses_id, ''), m.created_by, m.created_at
		FROM stock_moves m JOIN items i ON i.id = m.item_id JOIN warehouses w ON w.id = m.warehouse_id
		WHERE m.seq > ? AND (? = '' OR m.item_id = ?) AND (? = '' OR m.warehouse_id = ?)
		AND (? = '' OR m.move_date >= ?) AND (? = '' OR m.move_date <= ?)
		ORDER BY m.seq LIMIT ?`, c.At, f.ItemID, f.ItemID, f.WarehouseID, f.WarehouseID, f.From, f.From, f.To, f.To, f.Limit+1)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	out := []MoveRow{}
	for rows.Next() {
		var m MoveRow
		if err := rows.Scan(&m.ID, &m.Seq, &m.ItemID, &m.ItemCode, &m.WarehouseID, &m.WarehouseCode, &m.Date, &m.QtyMilli,
			&m.UnitCost, &m.Value, &m.ItemQtyAfter, &m.ItemValueAfter, &m.WarehouseQtyAfter, &m.SourceKind, &m.SourceID,
			&m.ReversesID, &m.CreatedBy, &m.CreatedAt); err != nil {
			return nil, "", err
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	next := ""
	if len(out) > f.Limit {
		out = out[:f.Limit]
		next = httpx.EncodeCursor(httpx.Cursor{At: out[len(out)-1].Seq})
	}
	return out, next, nil
}

type ValuationRow struct {
	ItemID      string `json:"itemId"`
	ItemCode    string `json:"itemCode"`
	ItemName    string `json:"itemName"`
	Currency    string `json:"currency"`
	QtyMilli    int64  `json:"qtyMilli"`
	AverageCost int64  `json:"averageCost"`
	Value       int64  `json:"value"`
}

type Valuation struct {
	AsOf   string           `json:"asOf"`
	Items  []ValuationRow   `json:"items"`
	Totals map[string]int64 `json:"totals"`
	Total  int64            `json:"total"`
}

func Value(ctx context.Context, q store.Querier, asOf string) (Valuation, error) {
	v := Valuation{AsOf: asOf, Items: []ValuationRow{}, Totals: map[string]int64{}}
	rows, err := q.QueryContext(ctx, `SELECT m.item_id, i.code, i.name, i.currency, SUM(m.qty_milli), SUM(m.value)
		FROM stock_moves m JOIN items i ON i.id = m.item_id WHERE m.move_date <= ?
		GROUP BY m.item_id HAVING SUM(m.qty_milli) <> 0 OR SUM(m.value) <> 0 ORDER BY i.code`, asOf)
	if err != nil {
		return v, err
	}
	defer rows.Close()
	for rows.Next() {
		var r ValuationRow
		if err := rows.Scan(&r.ItemID, &r.ItemCode, &r.ItemName, &r.Currency, &r.QtyMilli, &r.Value); err != nil {
			return v, err
		}
		if r.QtyMilli > 0 && r.Value >= 0 {
			if r.AverageCost, err = money.MulRate(r.Value, 1000, r.QtyMilli, money.HalfUp); err != nil {
				return v, err
			}
		}
		if v.Totals[r.Currency], err = money.AddMinor(v.Totals[r.Currency], r.Value); err != nil {
			return v, err
		}
		if v.Total, err = money.AddMinor(v.Total, r.Value); err != nil {
			return v, err
		}
		v.Items = append(v.Items, r)
	}
	return v, rows.Err()
}

type ReconcileAccount struct {
	AccountID string `json:"accountId"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Currency  string `json:"currency"`
	Balance   int64  `json:"balance"`
}

type Reconcile struct {
	AsOf        string             `json:"asOf"`
	Accounts    []ReconcileAccount `json:"accounts"`
	LedgerTotal int64              `json:"ledgerTotal"`
	StockTotal  int64              `json:"stockTotal"`
	Difference  int64              `json:"difference"`
	Matched     bool               `json:"matched"`
}

func ReconcileAt(ctx context.Context, q store.Querier, asOf string) (Reconcile, error) {
	r := Reconcile{AsOf: asOf, Accounts: []ReconcileAccount{}}
	v, err := Value(ctx, q, asOf)
	if err != nil {
		return r, err
	}
	r.StockTotal = v.Total
	rows, err := q.QueryContext(ctx, `SELECT a.id, a.code, a.name, a.currency, COALESCE((
		SELECT SUM(l.debit) - SUM(l.credit) FROM journal_lines l JOIN journal_entries e ON e.id = l.entry_id
		WHERE l.account_id = a.id AND e.status IN ('posted', 'cancelled') AND e.entry_date <= ?), 0)
		FROM accounts a WHERE a.id IN (SELECT inventory_account_id FROM item_stock) ORDER BY a.code`, asOf)
	if err != nil {
		return r, err
	}
	defer rows.Close()
	for rows.Next() {
		var a ReconcileAccount
		if err := rows.Scan(&a.AccountID, &a.Code, &a.Name, &a.Currency, &a.Balance); err != nil {
			return r, err
		}
		if r.LedgerTotal, err = money.AddMinor(r.LedgerTotal, a.Balance); err != nil {
			return r, err
		}
		r.Accounts = append(r.Accounts, a)
	}
	if err := rows.Err(); err != nil {
		return r, err
	}
	if r.Difference, err = money.SubMinor(r.LedgerTotal, r.StockTotal); err != nil {
		return r, err
	}
	r.Matched = r.Difference == 0
	return r, nil
}
