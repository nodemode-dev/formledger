CREATE TABLE payments_made (
	id TEXT PRIMARY KEY,
	number TEXT UNIQUE,
	pay_date TEXT NOT NULL,
	supplier_id TEXT NOT NULL REFERENCES suppliers (id),
	currency TEXT NOT NULL,
	amount INTEGER NOT NULL CHECK (amount > 0),
	paid_from_account_id TEXT NOT NULL REFERENCES accounts (id),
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

CREATE INDEX payments_made_supplier ON payments_made (supplier_id, pay_date, id);
CREATE INDEX payments_made_status ON payments_made (status, pay_date, id);

CREATE TABLE payment_made_allocations (
	id TEXT PRIMARY KEY,
	payment_id TEXT NOT NULL REFERENCES payments_made (id),
	invoice_id TEXT NOT NULL REFERENCES purchase_docs (id),
	amount INTEGER NOT NULL CHECK (amount > 0),
	created_at INTEGER NOT NULL,
	UNIQUE (payment_id, invoice_id)
) STRICT;

CREATE INDEX payment_made_allocations_invoice ON payment_made_allocations (invoice_id);
