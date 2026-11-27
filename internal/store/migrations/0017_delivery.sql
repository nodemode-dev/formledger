CREATE TABLE delivery_notes (
	id TEXT PRIMARY KEY,
	number TEXT UNIQUE,
	doc_date TEXT NOT NULL,
	sales_order_id TEXT NOT NULL REFERENCES sales_docs (id),
	customer_id TEXT NOT NULL REFERENCES customers (id),
	warehouse_id TEXT NOT NULL REFERENCES warehouses (id),
	status TEXT NOT NULL CHECK (status IN ('draft', 'posted', 'cancelled')),
	journal_entry_id TEXT REFERENCES journal_entries (id),
	memo TEXT NOT NULL DEFAULT '',
	created_by TEXT NOT NULL,
	created_at INTEGER NOT NULL,
	posted_by TEXT,
	posted_at INTEGER,
	cancelled_by TEXT,
	cancelled_at INTEGER
) STRICT;

CREATE INDEX delivery_notes_list ON delivery_notes (status, doc_date, id);
CREATE INDEX delivery_notes_order ON delivery_notes (sales_order_id, status);

CREATE TABLE delivery_lines (
	id TEXT PRIMARY KEY,
	note_id TEXT NOT NULL REFERENCES delivery_notes (id),
	line_no INTEGER NOT NULL,
	sales_line_id TEXT REFERENCES sales_lines (id),
	item_id TEXT NOT NULL REFERENCES items (id),
	description TEXT NOT NULL DEFAULT '',
	quantity_milli INTEGER NOT NULL CHECK (quantity_milli > 0),
	unit_cost INTEGER NOT NULL DEFAULT 0,
	value INTEGER NOT NULL DEFAULT 0
) STRICT;

CREATE UNIQUE INDEX delivery_lines_note ON delivery_lines (note_id, line_no);

CREATE TRIGGER delivery_lines_no_insert BEFORE INSERT ON delivery_lines
WHEN (SELECT status FROM delivery_notes WHERE id = NEW.note_id) <> 'draft'
BEGIN
	SELECT RAISE(ABORT, 'delivery: a line can only be added to a draft note');
END;

CREATE TRIGGER delivery_lines_no_update BEFORE UPDATE ON delivery_lines
WHEN (SELECT status FROM delivery_notes WHERE id = OLD.note_id) <> 'draft'
	OR (SELECT status FROM delivery_notes WHERE id = NEW.note_id) <> 'draft'
BEGIN
	SELECT RAISE(ABORT, 'delivery: a line of a posted or cancelled note cannot be changed');
END;

CREATE TRIGGER delivery_lines_no_delete BEFORE DELETE ON delivery_lines
WHEN (SELECT status FROM delivery_notes WHERE id = OLD.note_id) <> 'draft'
BEGIN
	SELECT RAISE(ABORT, 'delivery: a line of a posted or cancelled note cannot be deleted');
END;

CREATE TRIGGER delivery_notes_no_delete BEFORE DELETE ON delivery_notes
WHEN OLD.status <> 'draft'
BEGIN
	SELECT RAISE(ABORT, 'delivery: a posted or cancelled note cannot be deleted');
END;

CREATE TRIGGER delivery_notes_draft_step BEFORE UPDATE ON delivery_notes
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
		AND NEW.journal_entry_id IS NOT NULL
		AND NEW.cancelled_by IS NULL
		AND NEW.cancelled_at IS NULL
		AND NEW.id IS OLD.id
		AND NEW.doc_date IS OLD.doc_date
		AND NEW.sales_order_id IS OLD.sales_order_id
		AND NEW.customer_id IS OLD.customer_id
		AND NEW.warehouse_id IS OLD.warehouse_id
		AND NEW.memo IS OLD.memo
		AND NEW.created_by IS OLD.created_by
		AND NEW.created_at IS OLD.created_at)
)
BEGIN
	SELECT RAISE(ABORT, 'delivery: a draft only changes as a draft or posts with its number, poster, time and journal entry');
END;

CREATE TRIGGER delivery_notes_posted_frozen BEFORE UPDATE ON delivery_notes
WHEN OLD.status = 'posted' AND NOT (
	NEW.status = 'cancelled'
	AND NEW.cancelled_by IS NOT NULL
	AND NEW.cancelled_at IS NOT NULL
	AND NEW.id IS OLD.id
	AND NEW.number IS OLD.number
	AND NEW.doc_date IS OLD.doc_date
	AND NEW.sales_order_id IS OLD.sales_order_id
	AND NEW.customer_id IS OLD.customer_id
	AND NEW.warehouse_id IS OLD.warehouse_id
	AND NEW.journal_entry_id IS OLD.journal_entry_id
	AND NEW.memo IS OLD.memo
	AND NEW.created_by IS OLD.created_by
	AND NEW.created_at IS OLD.created_at
	AND NEW.posted_by IS OLD.posted_by
	AND NEW.posted_at IS OLD.posted_at
)
BEGIN
	SELECT RAISE(ABORT, 'delivery: a posted note can only change to cancelled with who cancelled it and when');
END;

CREATE TRIGGER delivery_notes_cancelled_frozen BEFORE UPDATE ON delivery_notes
WHEN OLD.status = 'cancelled'
BEGIN
	SELECT RAISE(ABORT, 'delivery: a cancelled note cannot be changed');
END;
