CREATE TABLE payments (
	id TEXT PRIMARY KEY,
	number TEXT UNIQUE,
	pay_date TEXT NOT NULL,
	customer_id TEXT NOT NULL REFERENCES customers (id),
	currency TEXT NOT NULL,
	amount INTEGER NOT NULL CHECK (amount > 0),
	deposit_account_id TEXT NOT NULL REFERENCES accounts (id),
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

CREATE INDEX payments_customer ON payments (customer_id, pay_date, id);
CREATE INDEX payments_status ON payments (status, pay_date, id);

CREATE TABLE payment_allocations (
	id TEXT PRIMARY KEY,
	payment_id TEXT NOT NULL REFERENCES payments (id),
	invoice_id TEXT NOT NULL REFERENCES sales_docs (id),
	amount INTEGER NOT NULL CHECK (amount > 0),
	created_at INTEGER NOT NULL,
	UNIQUE (payment_id, invoice_id)
) STRICT;

CREATE INDEX payment_allocations_invoice ON payment_allocations (invoice_id);

CREATE TRIGGER payment_allocations_no_insert BEFORE INSERT ON payment_allocations
WHEN (SELECT status FROM payments WHERE id = NEW.payment_id) IS NOT 'draft'
	AND NOT (
		(SELECT status FROM payments WHERE id = NEW.payment_id) = 'posted'
		AND (SELECT coalesce(sum(amount), 0) FROM payment_allocations WHERE payment_id = NEW.payment_id) + NEW.amount
			<= (SELECT amount FROM payments WHERE id = NEW.payment_id)
	)
BEGIN
	SELECT RAISE(ABORT, 'payments: an allocation is added only to a draft, or to a posted payment within its unallocated remainder');
END;

CREATE TRIGGER payment_allocations_no_update BEFORE UPDATE ON payment_allocations
WHEN (SELECT status FROM payments WHERE id = OLD.payment_id) IS NOT 'draft'
	OR (SELECT status FROM payments WHERE id = NEW.payment_id) IS NOT 'draft'
BEGIN
	SELECT RAISE(ABORT, 'payments: an allocation of a posted or cancelled payment cannot be changed');
END;

CREATE TRIGGER payment_allocations_no_delete BEFORE DELETE ON payment_allocations
WHEN (SELECT status FROM payments WHERE id = OLD.payment_id) IS NOT 'draft'
BEGIN
	SELECT RAISE(ABORT, 'payments: an allocation of a posted or cancelled payment cannot be removed');
END;

CREATE TRIGGER payments_no_delete BEFORE DELETE ON payments
WHEN OLD.status <> 'draft'
BEGIN
	SELECT RAISE(ABORT, 'payments: a posted or cancelled payment cannot be deleted');
END;
