CREATE TABLE tax_rates (
	id TEXT PRIMARY KEY,
	code TEXT NOT NULL UNIQUE,
	name TEXT NOT NULL,
	rate_bp INTEGER NOT NULL CHECK (rate_bp >= 0),
	payable_account_id TEXT NOT NULL REFERENCES accounts (id),
	active INTEGER NOT NULL DEFAULT 1,
	created_at INTEGER NOT NULL,
	updated_at INTEGER NOT NULL
) STRICT;

CREATE INDEX tax_rates_payable ON tax_rates (payable_account_id);
CREATE INDEX tax_rates_active ON tax_rates (active);

CREATE TABLE items (
	id TEXT PRIMARY KEY,
	code TEXT NOT NULL UNIQUE,
	name TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	unit TEXT NOT NULL DEFAULT 'each',
	sale_price INTEGER NOT NULL DEFAULT 0 CHECK (sale_price >= 0),
	currency TEXT NOT NULL,
	income_account_id TEXT NOT NULL REFERENCES accounts (id),
	tax_rate_id TEXT REFERENCES tax_rates (id),
	active INTEGER NOT NULL DEFAULT 1,
	created_at INTEGER NOT NULL,
	updated_at INTEGER NOT NULL
) STRICT;

CREATE INDEX items_income_account ON items (income_account_id);
CREATE INDEX items_tax_rate ON items (tax_rate_id);
CREATE INDEX items_active_code ON items (active, code);
