CREATE TABLE customers (
	id TEXT PRIMARY KEY,
	code TEXT NOT NULL UNIQUE,
	name TEXT NOT NULL,
	email TEXT NOT NULL DEFAULT '',
	phone TEXT NOT NULL DEFAULT '',
	address TEXT NOT NULL DEFAULT '',
	tax_id TEXT NOT NULL DEFAULT '',
	currency TEXT NOT NULL,
	receivable_account_id TEXT NOT NULL REFERENCES accounts (id),
	payment_terms_days INTEGER NOT NULL DEFAULT 30,
	active INTEGER NOT NULL DEFAULT 1,
	created_at INTEGER NOT NULL,
	updated_at INTEGER NOT NULL
) STRICT;

CREATE INDEX customers_name ON customers (name);
CREATE INDEX customers_active ON customers (active, code);
CREATE INDEX customers_receivable ON customers (receivable_account_id);

CREATE TRIGGER customers_receivable_insert BEFORE INSERT ON customers
WHEN NOT EXISTS (SELECT 1 FROM accounts WHERE id = NEW.receivable_account_id AND type = 'asset' AND is_group = 0)
BEGIN
	SELECT RAISE(ABORT, 'customers: the receivable account must be an asset account that is not a group');
END;

CREATE TRIGGER customers_receivable_update BEFORE UPDATE OF receivable_account_id ON customers
WHEN NOT EXISTS (SELECT 1 FROM accounts WHERE id = NEW.receivable_account_id AND type = 'asset' AND is_group = 0)
BEGIN
	SELECT RAISE(ABORT, 'customers: the receivable account must be an asset account that is not a group');
END;
