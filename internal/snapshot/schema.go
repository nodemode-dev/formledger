package snapshot

const SchemaVersion = 1

const schemaSQL = `
CREATE TABLE meta (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);

CREATE TABLE currencies (
	code TEXT PRIMARY KEY,
	exponent INTEGER NOT NULL,
	scale INTEGER NOT NULL
);

CREATE TABLE accounts (
	code TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	type TEXT NOT NULL,
	normal_side TEXT NOT NULL,
	parent_code TEXT,
	is_group INTEGER NOT NULL,
	currency TEXT NOT NULL,
	active INTEGER NOT NULL,
	is_cash INTEGER NOT NULL
);

CREATE TABLE fiscal_periods (
	fiscal_year TEXT NOT NULL,
	period TEXT NOT NULL,
	start_date TEXT NOT NULL,
	end_date TEXT NOT NULL,
	status TEXT NOT NULL,
	PRIMARY KEY (fiscal_year, period)
);

CREATE TABLE warehouses (
	code TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	active INTEGER NOT NULL
);

CREATE TABLE parties (
	kind TEXT NOT NULL,
	code TEXT NOT NULL,
	name TEXT NOT NULL,
	email TEXT NOT NULL,
	phone TEXT NOT NULL,
	address TEXT NOT NULL,
	tax_id TEXT NOT NULL,
	currency TEXT NOT NULL,
	account_code TEXT NOT NULL,
	payment_terms_days INTEGER NOT NULL,
	active INTEGER NOT NULL,
	PRIMARY KEY (kind, code)
);

CREATE TABLE items (
	code TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	description TEXT NOT NULL,
	unit TEXT NOT NULL,
	currency TEXT NOT NULL,
	sale_price REAL,
	sale_price_minor INTEGER NOT NULL,
	purchase_price REAL,
	purchase_price_minor INTEGER,
	income_account_code TEXT NOT NULL,
	tax_code TEXT,
	tax_rate_percent REAL,
	stocked INTEGER NOT NULL,
	inventory_account_code TEXT,
	cogs_account_code TEXT,
	active INTEGER NOT NULL
);

CREATE TABLE ledger_lines (
	entry_number TEXT,
	entry_date TEXT NOT NULL,
	month TEXT NOT NULL,
	fiscal_year TEXT,
	period TEXT,
	line_no INTEGER NOT NULL,
	account_code TEXT NOT NULL,
	account_name TEXT NOT NULL,
	account_type TEXT NOT NULL,
	doc_type TEXT NOT NULL,
	doc_number TEXT,
	party_kind TEXT,
	party_code TEXT,
	party_name TEXT,
	description TEXT NOT NULL,
	currency TEXT NOT NULL,
	debit REAL,
	credit REAL,
	amount REAL,
	debit_minor INTEGER NOT NULL,
	credit_minor INTEGER NOT NULL,
	amount_minor INTEGER NOT NULL,
	entry_status TEXT NOT NULL,
	is_reversal INTEGER NOT NULL
);

CREATE TABLE documents (
	doc_id TEXT PRIMARY KEY,
	doc_type TEXT NOT NULL,
	number TEXT,
	doc_date TEXT NOT NULL,
	month TEXT NOT NULL,
	due_date TEXT,
	party_kind TEXT NOT NULL,
	party_code TEXT NOT NULL,
	party_name TEXT NOT NULL,
	warehouse_code TEXT,
	source_number TEXT,
	status TEXT NOT NULL,
	currency TEXT NOT NULL,
	subtotal REAL,
	tax_total REAL,
	total REAL,
	subtotal_minor INTEGER NOT NULL,
	tax_total_minor INTEGER NOT NULL,
	total_minor INTEGER NOT NULL,
	memo TEXT NOT NULL
);

CREATE TABLE document_lines (
	doc_id TEXT NOT NULL,
	doc_type TEXT NOT NULL,
	doc_number TEXT,
	doc_date TEXT NOT NULL,
	month TEXT NOT NULL,
	status TEXT NOT NULL,
	party_kind TEXT NOT NULL,
	party_code TEXT NOT NULL,
	line_no INTEGER NOT NULL,
	item_code TEXT,
	item_name TEXT,
	description TEXT NOT NULL,
	account_code TEXT,
	tax_code TEXT,
	currency TEXT NOT NULL,
	quantity REAL,
	quantity_milli INTEGER NOT NULL,
	unit_price REAL,
	line_subtotal REAL,
	line_tax REAL,
	line_total REAL,
	unit_price_minor INTEGER NOT NULL,
	line_subtotal_minor INTEGER NOT NULL,
	line_tax_minor INTEGER NOT NULL,
	line_total_minor INTEGER NOT NULL,
	PRIMARY KEY (doc_id, line_no)
);

CREATE TABLE payments (
	payment_id TEXT PRIMARY KEY,
	direction TEXT NOT NULL,
	number TEXT,
	pay_date TEXT NOT NULL,
	month TEXT NOT NULL,
	party_kind TEXT NOT NULL,
	party_code TEXT NOT NULL,
	party_name TEXT NOT NULL,
	account_code TEXT NOT NULL,
	status TEXT NOT NULL,
	currency TEXT NOT NULL,
	amount REAL,
	allocated REAL,
	unallocated REAL,
	amount_minor INTEGER NOT NULL,
	allocated_minor INTEGER NOT NULL,
	unallocated_minor INTEGER NOT NULL,
	memo TEXT NOT NULL
);

CREATE TABLE allocations (
	direction TEXT NOT NULL,
	payment_id TEXT NOT NULL,
	payment_number TEXT,
	payment_status TEXT NOT NULL,
	pay_date TEXT NOT NULL,
	invoice_id TEXT NOT NULL,
	invoice_number TEXT,
	party_kind TEXT NOT NULL,
	party_code TEXT NOT NULL,
	currency TEXT NOT NULL,
	amount REAL,
	amount_minor INTEGER NOT NULL
);

CREATE TABLE stock_moves (
	seq INTEGER PRIMARY KEY,
	move_date TEXT NOT NULL,
	month TEXT NOT NULL,
	item_code TEXT NOT NULL,
	item_name TEXT NOT NULL,
	warehouse_code TEXT NOT NULL,
	warehouse_name TEXT NOT NULL,
	source_kind TEXT NOT NULL,
	source_number TEXT,
	is_reversal INTEGER NOT NULL,
	currency TEXT NOT NULL,
	quantity REAL,
	quantity_milli INTEGER NOT NULL,
	unit_cost REAL,
	value REAL,
	unit_cost_minor INTEGER NOT NULL,
	value_minor INTEGER NOT NULL
);

CREATE INDEX ledger_lines_date ON ledger_lines (entry_date);
CREATE INDEX ledger_lines_account ON ledger_lines (account_code, entry_date);
CREATE INDEX ledger_lines_month ON ledger_lines (month, account_code);
CREATE INDEX ledger_lines_party ON ledger_lines (party_kind, party_code);
CREATE INDEX documents_date ON documents (doc_date);
CREATE INDEX documents_party ON documents (party_kind, party_code);
CREATE INDEX document_lines_date ON document_lines (doc_date);
CREATE INDEX document_lines_item ON document_lines (item_code);
CREATE INDEX payments_date ON payments (pay_date);
CREATE INDEX allocations_invoice ON allocations (invoice_id);
CREATE INDEX stock_moves_date ON stock_moves (move_date);
CREATE INDEX stock_moves_item ON stock_moves (item_code, warehouse_code);
`

var majorColumns = map[string][]string{
	"items":          {"sale_price", "purchase_price"},
	"ledger_lines":   {"debit", "credit", "amount"},
	"documents":      {"subtotal", "tax_total", "total"},
	"document_lines": {"unit_price", "line_subtotal", "line_tax", "line_total"},
	"payments":       {"amount", "allocated", "unallocated"},
	"allocations":    {"amount"},
	"stock_moves":    {"unit_cost", "value"},
}

var quantityColumns = map[string]string{
	"document_lines": "quantity",
	"stock_moves":    "quantity",
}
