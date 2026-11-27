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

CREATE TRIGGER sales_docs_draft_step BEFORE UPDATE ON sales_docs
WHEN OLD.status = 'draft' AND NOT (
	(NEW.status = 'draft'
		AND NEW.number IS NULL
		AND NEW.posted_by IS NULL
		AND NEW.posted_at IS NULL
		AND NEW.journal_entry_id IS NULL
		AND NEW.cancelled_by IS NULL
		AND NEW.cancelled_at IS NULL)
	OR (NEW.status = 'posted'
		AND NEW.number IS NOT NULL
		AND NEW.posted_by IS NOT NULL
		AND NEW.posted_at IS NOT NULL
		AND NEW.cancelled_by IS NULL
		AND NEW.cancelled_at IS NULL
		AND ((NEW.kind = 'invoice' AND NEW.journal_entry_id IS NOT NULL)
			OR (NEW.kind <> 'invoice' AND NEW.journal_entry_id IS NULL))
		AND NEW.id IS OLD.id
		AND NEW.kind IS OLD.kind
		AND NEW.doc_date IS OLD.doc_date
		AND NEW.due_date IS OLD.due_date
		AND NEW.customer_id IS OLD.customer_id
		AND NEW.currency IS OLD.currency
		AND NEW.source_id IS OLD.source_id
		AND NEW.amends_id IS OLD.amends_id
		AND NEW.subtotal IS OLD.subtotal
		AND NEW.tax_total IS OLD.tax_total
		AND NEW.total IS OLD.total
		AND NEW.memo IS OLD.memo
		AND NEW.created_by IS OLD.created_by
		AND NEW.created_at IS OLD.created_at)
)
BEGIN
	SELECT RAISE(ABORT, 'sales: a draft only changes as a draft or posts with its number, poster and time, and an invoice with its journal entry');
END;

CREATE TRIGGER sales_docs_posted_frozen BEFORE UPDATE ON sales_docs
WHEN OLD.status = 'posted' AND NOT (
	NEW.status = 'cancelled'
	AND NEW.cancelled_by IS NOT NULL
	AND NEW.cancelled_at IS NOT NULL
	AND NEW.id IS OLD.id
	AND NEW.kind IS OLD.kind
	AND NEW.number IS OLD.number
	AND NEW.doc_date IS OLD.doc_date
	AND NEW.due_date IS OLD.due_date
	AND NEW.customer_id IS OLD.customer_id
	AND NEW.currency IS OLD.currency
	AND NEW.source_id IS OLD.source_id
	AND NEW.amends_id IS OLD.amends_id
	AND NEW.subtotal IS OLD.subtotal
	AND NEW.tax_total IS OLD.tax_total
	AND NEW.total IS OLD.total
	AND NEW.journal_entry_id IS OLD.journal_entry_id
	AND NEW.memo IS OLD.memo
	AND NEW.created_by IS OLD.created_by
	AND NEW.created_at IS OLD.created_at
	AND NEW.posted_by IS OLD.posted_by
	AND NEW.posted_at IS OLD.posted_at
)
BEGIN
	SELECT RAISE(ABORT, 'sales: a posted document can only change to cancelled with who cancelled it and when');
END;

CREATE TRIGGER sales_docs_cancelled_frozen BEFORE UPDATE ON sales_docs
WHEN OLD.status = 'cancelled'
BEGIN
	SELECT RAISE(ABORT, 'sales: a cancelled document cannot be changed');
END;
