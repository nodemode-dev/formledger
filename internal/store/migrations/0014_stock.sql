CREATE TABLE warehouses (
	id TEXT PRIMARY KEY,
	code TEXT NOT NULL UNIQUE,
	name TEXT NOT NULL,
	active INTEGER NOT NULL DEFAULT 1,
	created_at INTEGER NOT NULL,
	updated_at INTEGER NOT NULL
) STRICT;

CREATE INDEX warehouses_active_code ON warehouses (active, code);

CREATE TABLE item_stock (
	item_id TEXT PRIMARY KEY REFERENCES items (id),
	stocked INTEGER NOT NULL DEFAULT 1,
	inventory_account_id TEXT NOT NULL REFERENCES accounts (id),
	cogs_account_id TEXT NOT NULL REFERENCES accounts (id),
	purchase_price INTEGER NOT NULL DEFAULT 0,
	updated_at INTEGER NOT NULL
) STRICT;

CREATE INDEX item_stock_inventory_account ON item_stock (inventory_account_id);
CREATE INDEX item_stock_cogs_account ON item_stock (cogs_account_id);

CREATE TABLE stock_moves (
	id TEXT PRIMARY KEY,
	seq INTEGER NOT NULL UNIQUE,
	item_id TEXT NOT NULL REFERENCES items (id),
	warehouse_id TEXT NOT NULL REFERENCES warehouses (id),
	move_date TEXT NOT NULL,
	qty_milli INTEGER NOT NULL CHECK (qty_milli <> 0),
	unit_cost INTEGER NOT NULL CHECK (unit_cost >= 0),
	value INTEGER NOT NULL,
	item_qty_after INTEGER NOT NULL,
	item_value_after INTEGER NOT NULL,
	warehouse_qty_after INTEGER NOT NULL,
	source_kind TEXT NOT NULL,
	source_id TEXT NOT NULL,
	reverses_id TEXT REFERENCES stock_moves (id),
	created_by TEXT NOT NULL,
	created_at INTEGER NOT NULL
) STRICT;

CREATE INDEX stock_moves_item_seq ON stock_moves (item_id, seq);
CREATE INDEX stock_moves_item_warehouse_seq ON stock_moves (item_id, warehouse_id, seq);
CREATE INDEX stock_moves_warehouse_seq ON stock_moves (warehouse_id, seq);
CREATE INDEX stock_moves_date_seq ON stock_moves (move_date, seq);
CREATE INDEX stock_moves_source ON stock_moves (source_kind, source_id);
CREATE UNIQUE INDEX stock_moves_reverses ON stock_moves (reverses_id) WHERE reverses_id IS NOT NULL;

CREATE TRIGGER stock_moves_no_update BEFORE UPDATE ON stock_moves
BEGIN
	SELECT RAISE(ABORT, 'stock_moves is append-only: a stock move cannot be changed');
END;

CREATE TRIGGER stock_moves_no_delete BEFORE DELETE ON stock_moves
BEGIN
	SELECT RAISE(ABORT, 'stock_moves is append-only: a stock move cannot be deleted');
END;
