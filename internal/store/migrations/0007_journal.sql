CREATE TABLE journal_entries (
	id TEXT PRIMARY KEY,
	number TEXT UNIQUE,
	entry_date TEXT NOT NULL,
	period_id TEXT REFERENCES periods (id),
	memo TEXT NOT NULL DEFAULT '',
	currency TEXT NOT NULL,
	status TEXT NOT NULL CHECK (status IN ('draft', 'posted', 'cancelled')),
	reverses_id TEXT REFERENCES journal_entries (id),
	reversed_by_id TEXT REFERENCES journal_entries (id),
	created_by TEXT NOT NULL,
	created_at INTEGER NOT NULL,
	posted_by TEXT,
	posted_at INTEGER
) STRICT;

CREATE INDEX journal_entries_date ON journal_entries (entry_date, id);
CREATE INDEX journal_entries_status ON journal_entries (status, entry_date, id);

CREATE TABLE journal_lines (
	id TEXT PRIMARY KEY,
	entry_id TEXT NOT NULL REFERENCES journal_entries (id),
	line_no INTEGER NOT NULL,
	account_id TEXT NOT NULL REFERENCES accounts (id),
	debit INTEGER NOT NULL DEFAULT 0,
	credit INTEGER NOT NULL DEFAULT 0,
	memo TEXT NOT NULL DEFAULT '',
	CHECK (debit >= 0 AND credit >= 0 AND NOT (debit > 0 AND credit > 0))
) STRICT;

CREATE UNIQUE INDEX journal_lines_entry ON journal_lines (entry_id, line_no);
CREATE INDEX journal_lines_account ON journal_lines (account_id);

CREATE TRIGGER journal_lines_no_update BEFORE UPDATE ON journal_lines
WHEN (SELECT status FROM journal_entries WHERE id = OLD.entry_id) <> 'draft'
	OR (SELECT status FROM journal_entries WHERE id = NEW.entry_id) <> 'draft'
BEGIN
	SELECT RAISE(ABORT, 'journal: a line of a posted or cancelled entry cannot be changed');
END;

CREATE TRIGGER journal_lines_no_delete BEFORE DELETE ON journal_lines
WHEN (SELECT status FROM journal_entries WHERE id = OLD.entry_id) <> 'draft'
BEGIN
	SELECT RAISE(ABORT, 'journal: a line of a posted or cancelled entry cannot be deleted');
END;

CREATE TRIGGER journal_lines_no_insert BEFORE INSERT ON journal_lines
WHEN (SELECT status FROM journal_entries WHERE id = NEW.entry_id) <> 'draft'
BEGIN
	SELECT RAISE(ABORT, 'journal: a line can only be added to a draft entry');
END;

CREATE TRIGGER journal_entries_no_delete BEFORE DELETE ON journal_entries
WHEN OLD.status <> 'draft'
BEGIN
	SELECT RAISE(ABORT, 'journal: a posted or cancelled entry cannot be deleted');
END;

CREATE TRIGGER journal_entries_posted_frozen BEFORE UPDATE ON journal_entries
WHEN OLD.status = 'posted' AND NOT (
	NEW.status = 'cancelled'
	AND OLD.reversed_by_id IS NULL
	AND NEW.reversed_by_id IS NOT NULL
	AND NEW.id IS OLD.id
	AND NEW.number IS OLD.number
	AND NEW.entry_date IS OLD.entry_date
	AND NEW.period_id IS OLD.period_id
	AND NEW.memo IS OLD.memo
	AND NEW.currency IS OLD.currency
	AND NEW.reverses_id IS OLD.reverses_id
	AND NEW.created_by IS OLD.created_by
	AND NEW.created_at IS OLD.created_at
	AND NEW.posted_by IS OLD.posted_by
	AND NEW.posted_at IS OLD.posted_at
)
BEGIN
	SELECT RAISE(ABORT, 'journal: a posted entry can only change to cancelled with its reversal');
END;

CREATE TRIGGER journal_entries_cancelled_frozen BEFORE UPDATE ON journal_entries
WHEN OLD.status = 'cancelled'
BEGIN
	SELECT RAISE(ABORT, 'journal: a cancelled entry cannot be changed');
END;
