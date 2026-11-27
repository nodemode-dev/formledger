CREATE TABLE sales_docs (
	id TEXT PRIMARY KEY,
	kind TEXT NOT NULL CHECK (kind IN ('quote', 'order', 'invoice')),
	number TEXT UNIQUE,
	doc_date TEXT NOT NULL,
	due_date TEXT,
	customer_id TEXT NOT NULL REFERENCES customers (id),
	currency TEXT NOT NULL,
	status TEXT NOT NULL CHECK (status IN ('draft', 'posted', 'cancelled')),
	source_id TEXT REFERENCES sales_docs (id),
	amends_id TEXT REFERENCES sales_docs (id),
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

CREATE INDEX sales_docs_list ON sales_docs (kind, status, doc_date, id);
CREATE INDEX sales_docs_customer ON sales_docs (customer_id, doc_date, id);

CREATE TABLE sales_lines (
	id TEXT PRIMARY KEY,
	doc_id TEXT NOT NULL REFERENCES sales_docs (id),
	line_no INTEGER NOT NULL,
	item_id TEXT REFERENCES items (id),
	description TEXT NOT NULL DEFAULT '',
	quantity_milli INTEGER NOT NULL CHECK (quantity_milli > 0),
	unit_price INTEGER NOT NULL CHECK (unit_price >= 0),
	tax_rate_id TEXT REFERENCES tax_rates (id),
	income_account_id TEXT NOT NULL REFERENCES accounts (id),
	line_subtotal INTEGER NOT NULL,
	line_tax INTEGER NOT NULL,
	line_total INTEGER NOT NULL
) STRICT;

CREATE UNIQUE INDEX sales_lines_doc ON sales_lines (doc_id, line_no);

CREATE TRIGGER sales_lines_no_insert BEFORE INSERT ON sales_lines
WHEN (SELECT status FROM sales_docs WHERE id = NEW.doc_id) <> 'draft'
BEGIN
	SELECT RAISE(ABORT, 'sales: a line can only be added to a draft document');
END;

CREATE TRIGGER sales_lines_no_update BEFORE UPDATE ON sales_lines
WHEN (SELECT status FROM sales_docs WHERE id = OLD.doc_id) <> 'draft'
	OR (SELECT status FROM sales_docs WHERE id = NEW.doc_id) <> 'draft'
BEGIN
	SELECT RAISE(ABORT, 'sales: a line of a posted or cancelled document cannot be changed');
END;

CREATE TRIGGER sales_lines_no_delete BEFORE DELETE ON sales_lines
WHEN (SELECT status FROM sales_docs WHERE id = OLD.doc_id) <> 'draft'
BEGIN
	SELECT RAISE(ABORT, 'sales: a line of a posted or cancelled document cannot be deleted');
END;

CREATE TRIGGER sales_docs_no_delete BEFORE DELETE ON sales_docs
WHEN OLD.status <> 'draft'
BEGIN
	SELECT RAISE(ABORT, 'sales: a posted or cancelled document cannot be deleted');
END;
