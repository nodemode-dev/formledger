package stock

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/ids"
	"github.com/nodemode-ai/formledger/internal/money"
	"github.com/nodemode-ai/formledger/internal/store"
)

const AllowNegativeKey = "stock.allow_negative"

func invalid(code, message string) *httpx.APIError {
	return httpx.Fail(http.StatusUnprocessableEntity, code, message)
}

func fmtQty(milli int64) string {
	neg := milli < 0
	if neg {
		milli = -milli
	}
	s := strconv.FormatInt(milli/1000, 10)
	if f := milli % 1000; f != 0 {
		s += "." + strings.TrimRight(strconv.FormatInt(1000+f, 10)[1:], "0")
	}
	if neg {
		return "-" + s
	}
	return s
}

func AllowNegative(ctx context.Context, q store.Querier) (bool, error) {
	var v string
	err := q.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, AllowNegativeKey).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	b, _ := strconv.ParseBool(v)
	return b, nil
}

func SetAllowNegative(ctx context.Context, q store.Querier, on bool) error {
	_, err := q.ExecContext(ctx, `INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		AllowNegativeKey, strconv.FormatBool(on), store.NowMS())
	return err
}

type subject struct {
	itemCode, warehouseCode string
	purchasePrice           int64
}

func checkMove(ctx context.Context, tx *sql.Tx, m Move, actorID string) (subject, error) {
	var s subject
	if tx == nil {
		return s, errors.New("stock: a move needs the caller's transaction")
	}
	if strings.TrimSpace(actorID) == "" {
		return s, invalid("bad_actor", "a stock move needs the id of who made it")
	}
	if t, err := time.Parse(time.DateOnly, m.Date); err != nil || t.Format(time.DateOnly) != m.Date {
		return s, invalid("bad_date", "a stock move's date must be written YYYY-MM-DD")
	}
	if m.QtyMilli <= 0 {
		return s, invalid("bad_quantity", "a stock move's quantity must be above zero")
	}
	if strings.TrimSpace(m.SourceKind) == "" || strings.TrimSpace(m.SourceID) == "" {
		return s, invalid("bad_source", "a stock move must name the document that made it")
	}
	var stocked int
	err := tx.QueryRowContext(ctx, `SELECT i.code, COALESCE(s.stocked, 0), COALESCE(s.purchase_price, 0)
		FROM items i LEFT JOIN item_stock s ON s.item_id = i.id WHERE i.id = ?`, m.ItemID).Scan(&s.itemCode, &stocked, &s.purchasePrice)
	if errors.Is(err, sql.ErrNoRows) {
		return s, invalid("unknown_item", "no item with id "+m.ItemID)
	}
	if err != nil {
		return s, err
	}
	if stocked != 1 {
		return s, invalid("not_stocked", "item "+s.itemCode+" is not a stocked item")
	}
	var active int
	err = tx.QueryRowContext(ctx, `SELECT code, active FROM warehouses WHERE id = ?`, m.WarehouseID).Scan(&s.warehouseCode, &active)
	if errors.Is(err, sql.ErrNoRows) {
		return s, invalid("unknown_warehouse", "no warehouse with id "+m.WarehouseID)
	}
	if err != nil {
		return s, err
	}
	if active != 1 {
		return s, invalid("inactive_warehouse", "warehouse "+s.warehouseCode+" is inactive")
	}
	return s, nil
}

func itemState(ctx context.Context, q store.Querier, itemID string) (qty, value int64, err error) {
	err = q.QueryRowContext(ctx, `SELECT item_qty_after, item_value_after FROM stock_moves
		WHERE item_id = ? ORDER BY seq DESC LIMIT 1`, itemID).Scan(&qty, &value)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, 0, nil
	}
	return qty, value, err
}

func warehouseQty(ctx context.Context, q store.Querier, itemID, warehouseID string) (int64, error) {
	var qty int64
	err := q.QueryRowContext(ctx, `SELECT warehouse_qty_after FROM stock_moves
		WHERE item_id = ? AND warehouse_id = ? ORDER BY seq DESC LIMIT 1`, itemID, warehouseID).Scan(&qty)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return qty, err
}

func lastPositiveRate(ctx context.Context, q store.Querier, itemID string) (value, qty int64, ok bool, err error) {
	err = q.QueryRowContext(ctx, `SELECT item_value_after, item_qty_after FROM stock_moves
		WHERE item_id = ? AND item_qty_after > 0 AND item_value_after >= 0 ORDER BY seq DESC LIMIT 1`, itemID).Scan(&value, &qty)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, 0, false, nil
	}
	return value, qty, err == nil, err
}

func refuseNegative(ctx context.Context, tx *sql.Tx, s subject, onHand, qty int64) error {
	if onHand-qty >= 0 {
		return nil
	}
	allow, err := AllowNegative(ctx, tx)
	if err != nil || allow {
		return err
	}
	return invalid("negative_stock", "item "+s.itemCode+" in warehouse "+s.warehouseCode+" has "+fmtQty(onHand)+
		" on hand; moving "+fmtQty(qty)+" out leaves it short by "+fmtQty(qty-onHand)).
		With("item", s.itemCode).With("warehouse", s.warehouseCode).With("shortfallMilli", qty-onHand)
}

func refuseShortDay(ctx context.Context, tx *sql.Tx, s subject, itemID, warehouseID, date string, qty int64) error {
	var day string
	var held int64
	err := tx.QueryRowContext(ctx, `WITH days AS (
			SELECT move_date AS day, SUM(qty_milli) AS moved FROM stock_moves WHERE item_id = ?1 AND warehouse_id = ?2 GROUP BY move_date
			UNION ALL SELECT ?3, 0
		), running AS (SELECT day, SUM(moved) OVER (ORDER BY day) AS held FROM days)
		SELECT day, held FROM running WHERE day >= ?3 AND held < ?4 ORDER BY day LIMIT 1`, itemID, warehouseID, date, qty).Scan(&day, &held)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	allow, err := AllowNegative(ctx, tx)
	if err != nil || allow {
		return err
	}
	return invalid("negative_stock", "item "+s.itemCode+" in warehouse "+s.warehouseCode+" has "+fmtQty(held)+
		" on hand on "+day+"; moving "+fmtQty(qty)+" out on "+date+" leaves it short by "+fmtQty(qty-held)+" that day").
		With("item", s.itemCode).With("warehouse", s.warehouseCode).With("shortfallMilli", qty-held).With("date", day)
}

func refuseStrandedValue(ctx context.Context, tx *sql.Tx, s subject, moveID string, o row) error {
	qty, value, err := itemState(ctx, tx, o.itemID)
	if err != nil {
		return err
	}
	qty, value = qty-o.qty, value-o.value
	if qty < 0 || qty == 0 && value == 0 || qty > 0 && value >= 0 {
		return nil
	}
	var qtyBefore, valueBefore int64
	var currency string
	if err := tx.QueryRowContext(ctx, `SELECT m.item_qty_after - m.qty_milli, m.item_value_after - m.value, i.currency
		FROM stock_moves m JOIN items i ON i.id = m.item_id WHERE m.id = ?`, moveID).Scan(&qtyBefore, &valueBefore, &currency); err != nil {
		return err
	}
	if qty == qtyBefore && value == valueBefore {
		return nil
	}
	allow, err := AllowNegative(ctx, tx)
	if err != nil || allow {
		return err
	}
	return invalid("stock_value_left", "taking "+fmtQty(o.qty)+" of item "+s.itemCode+" back at its own cost would leave "+fmtQty(qty)+
		" on hand worth "+money.Format(value, currency)+" "+currency+", because goods have gone out at the average since; cancel the later deliveries of this item first, then this").
		With("item", s.itemCode).With("quantityMilli", qty).With("value", value)
}

type row struct {
	itemID, warehouseID, date string
	qty, unitCost, value      int64
	sourceKind, sourceID      string
	reversesID                string
}

func write(ctx context.Context, tx *sql.Tx, r row, actorID string) (*Moved, error) {
	qty, value, err := itemState(ctx, tx, r.itemID)
	if err != nil {
		return nil, err
	}
	whQty, err := warehouseQty(ctx, tx, r.itemID, r.warehouseID)
	if err != nil {
		return nil, err
	}
	qtyAfter, err := money.AddMinor(qty, r.qty)
	if err != nil {
		return nil, err
	}
	valueAfter, err := money.AddMinor(value, r.value)
	if err != nil {
		return nil, err
	}
	whAfter, err := money.AddMinor(whQty, r.qty)
	if err != nil {
		return nil, err
	}
	var seq int64
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(seq), 0) + 1 FROM stock_moves`).Scan(&seq); err != nil {
		return nil, err
	}
	var reverses any
	if r.reversesID != "" {
		reverses = r.reversesID
	}
	id := ids.New()
	_, err = tx.ExecContext(ctx, `INSERT INTO stock_moves (id, seq, item_id, warehouse_id, move_date, qty_milli, unit_cost, value,
		item_qty_after, item_value_after, warehouse_qty_after, source_kind, source_id, reverses_id, created_by, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, seq, r.itemID, r.warehouseID, r.date, r.qty, r.unitCost, r.value, qtyAfter, valueAfter, whAfter,
		r.sourceKind, r.sourceID, reverses, actorID, store.NowMS())
	if err != nil {
		return nil, err
	}
	return &Moved{MoveID: id, QtyMilli: abs(r.qty), UnitCost: r.unitCost, Value: abs(r.value)}, nil
}

func abs(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}

func unitCostOf(value, qty int64) (int64, error) {
	if qty == 0 {
		return 0, nil
	}
	return money.MulRate(abs(value), 1000, abs(qty), money.HalfUp)
}
