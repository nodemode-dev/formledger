CREATE TABLE purchase_docs (
	id TEXT PRIMARY KEY,
	kind TEXT NOT NULL CHECK (kind IN ('order', 'receipt', 'invoice')),
	number TEXT UNIQUE,
	doc_date TEXT NOT NULL,
	due_date TEXT,
	supplier_id TEXT NOT NULL REFERENCES suppliers (id),
	currency TEXT NOT NULL,
	status TEXT NOT NULL CHECK (status IN ('draft', 'posted', 'cancelled')),
	source_id TEXT REFERENCES purchase_docs (id),
	amends_id TEXT REFERENCES purchase_docs (id),
	warehouse_id TEXT REFERENCES warehouses (id),
	supplier_ref TEXT NOT NULL DEFAULT '',
	subtotal INTEGER NOT NULL DEFAULT 0,
	tax_total INTEGER NOT NULL DEFAULT 0,
	total INTEGER NOT NULL DEFAULT 0,
	journal_entry_id TEXT REFERENCES journal_entries (id),
	memo TEXT NOT NULL DEFAULT '',
	created_by TEXT NOT NULL,
	created_at INTEGER NOT NULL,
	posted_by TEXT,
	posted_at INTEGER,
	cancelled_by TEXT,
	cancelled_at INTEGER
) STRICT;

CREATE INDEX purchase_docs_list ON purchase_docs (kind, status, doc_date, id);
CREATE INDEX purchase_docs_supplier ON purchase_docs (supplier_id, doc_date, id);
CREATE INDEX purchase_docs_source ON purchase_docs (source_id);

CREATE TABLE purchase_lines (
	id TEXT PRIMARY KEY,
	doc_id TEXT NOT NULL REFERENCES purchase_docs (id),
	line_no INTEGER NOT NULL,
	item_id TEXT REFERENCES items (id),
	description TEXT NOT NULL DEFAULT '',
	quantity_milli INTEGER NOT NULL CHECK (quantity_milli > 0),
	unit_price INTEGER NOT NULL CHECK (unit_price >= 0),
	tax_rate_id TEXT REFERENCES tax_rates (id),
	expense_account_id TEXT NOT NULL REFERENCES accounts (id),
	line_subtotal INTEGER NOT NULL,
	line_tax INTEGER NOT NULL,
	line_total INTEGER NOT NULL
) STRICT;

CREATE UNIQUE INDEX purchase_lines_doc ON purchase_lines (doc_id, line_no);

CREATE TRIGGER purchase_lines_no_insert BEFORE INSERT ON purchase_lines
WHEN (SELECT status FROM purchase_docs WHERE id = NEW.doc_id) <> 'draft'
BEGIN
	SELECT RAISE(ABORT, 'purchase: a line can only be added to a draft document');
END;

CREATE TRIGGER purchase_lines_no_update BEFORE UPDATE ON purchase_lines
WHEN (SELECT status FROM purchase_docs WHERE id = OLD.doc_id) <> 'draft'
	OR (SELECT status FROM purchase_docs WHERE id = NEW.doc_id) <> 'draft'
BEGIN
	SELECT RAISE(ABORT, 'purchase: a line of a posted or cancelled document cannot be changed');
END;

CREATE TRIGGER purchase_lines_no_delete BEFORE DELETE ON purchase_lines
WHEN (SELECT status FROM purchase_docs WHERE id = OLD.doc_id) <> 'draft'
BEGIN
	SELECT RAISE(ABORT, 'purchase: a line of a posted or cancelled document cannot be deleted');
END;

CREATE TRIGGER purchase_docs_no_delete BEFORE DELETE ON purchase_docs
WHEN OLD.status <> 'draft'
BEGIN
	SELECT RAISE(ABORT, 'purchase: a posted or cancelled document cannot be deleted');
END;
