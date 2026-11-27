CREATE TABLE doc_templates (
	id TEXT PRIMARY KEY,
	kind TEXT NOT NULL CHECK (kind IN ('quote', 'sales-order', 'sales-invoice', 'purchase-order', 'purchase-invoice')),
	name TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	category TEXT NOT NULL DEFAULT '',
	party_id TEXT NOT NULL DEFAULT '',
	currency TEXT NOT NULL DEFAULT '',
	terms_days INTEGER NOT NULL DEFAULT 0 CHECK (terms_days >= 0),
	notes TEXT NOT NULL DEFAULT '',
	lines_json TEXT NOT NULL DEFAULT '[]',
	created_at INTEGER NOT NULL,
	updated_at INTEGER NOT NULL
) STRICT;

CREATE INDEX doc_templates_kind ON doc_templates (kind);
