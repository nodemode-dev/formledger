CREATE TABLE suppliers (
	id TEXT PRIMARY KEY,
	code TEXT NOT NULL UNIQUE,
	name TEXT NOT NULL,
	email TEXT NOT NULL DEFAULT '',
	phone TEXT NOT NULL DEFAULT '',
	address TEXT NOT NULL DEFAULT '',
	tax_id TEXT NOT NULL DEFAULT '',
	currency TEXT NOT NULL,
	payable_account_id TEXT NOT NULL REFERENCES accounts (id),
	payment_terms_days INTEGER NOT NULL DEFAULT 30,
	active INTEGER NOT NULL DEFAULT 1,
	created_at INTEGER NOT NULL,
	updated_at INTEGER NOT NULL
) STRICT;

CREATE INDEX suppliers_name ON suppliers (name);
CREATE INDEX suppliers_active ON suppliers (active, code);
CREATE INDEX suppliers_payable ON suppliers (payable_account_id);

CREATE TRIGGER suppliers_payable_insert BEFORE INSERT ON suppliers
WHEN NOT EXISTS (SELECT 1 FROM accounts WHERE id = NEW.payable_account_id AND type = 'liability' AND is_group = 0)
BEGIN
	SELECT RAISE(ABORT, 'suppliers: the payable account must be a liability account that is not a group');
END;

CREATE TRIGGER suppliers_payable_update BEFORE UPDATE OF payable_account_id ON suppliers
WHEN NOT EXISTS (SELECT 1 FROM accounts WHERE id = NEW.payable_account_id AND type = 'liability' AND is_group = 0)
BEGIN
	SELECT RAISE(ABORT, 'suppliers: the payable account must be a liability account that is not a group');
END;
