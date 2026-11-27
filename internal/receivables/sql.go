package receivables

const baseCTE = `
inv AS (
	SELECT d.id, d.customer_id, COALESCE(d.number, '') AS number, d.doc_date, COALESCE(d.due_date, d.doc_date) AS due_date,
		d.total, d.currency, COALESCE(d.posted_at, d.created_at) AS posted_key, COALESCE(d.cancelled_at, 0) AS cancel_key,
		CASE WHEN d.status = 'cancelled' THEN COALESCE(r.entry_date, date(COALESCE(d.cancelled_at, 0) / 1000, 'unixepoch')) END AS cancel_date
	FROM sales_docs d
	LEFT JOIN journal_entries e ON e.id = d.journal_entry_id
	LEFT JOIN journal_entries r ON r.id = e.reversed_by_id
	WHERE d.kind = 'invoice' AND d.status IN ('posted', 'cancelled')
), pay AS (
	SELECT p.id, p.customer_id, COALESCE(p.number, '') AS number, p.pay_date, p.amount, p.currency, COALESCE(p.posted_at, p.created_at) AS posted_key, COALESCE(p.cancelled_at, 0) AS cancel_key,
		CASE WHEN p.status = 'cancelled' THEN COALESCE(r.entry_date, date(COALESCE(p.cancelled_at, 0) / 1000, 'unixepoch')) END AS cancel_date
	FROM payments p
	LEFT JOIN journal_entries e ON e.id = p.journal_entry_id
	LEFT JOIN journal_entries r ON r.id = e.reversed_by_id
	WHERE p.status IN ('posted', 'cancelled')
)`

const liveCTE = baseCTE + `, live_inv AS (
	SELECT * FROM inv WHERE doc_date <= ?1 AND (cancel_date IS NULL OR cancel_date > ?1)
), live_pay AS (
	SELECT * FROM pay WHERE pay_date <= ?1 AND (cancel_date IS NULL OR cancel_date > ?1)
), alloc AS (
	SELECT a.payment_id, a.invoice_id, a.amount FROM payment_allocations a
	JOIN live_pay p ON p.id = a.payment_id
	JOIN live_inv i ON i.id = a.invoice_id
	WHERE a.created_at <= ?2
), open_inv AS (
	SELECT i.id, i.customer_id, i.number, i.doc_date, i.due_date, i.total, i.currency,
		COALESCE(SUM(a.amount), 0) AS allocated, i.total - COALESCE(SUM(a.amount), 0) AS outstanding
	FROM live_inv i LEFT JOIN alloc a ON a.invoice_id = i.id
	GROUP BY i.id
), open_pay AS (
	SELECT p.id, p.customer_id, p.number, p.pay_date, p.amount, p.currency,
		COALESCE(SUM(a.amount), 0) AS allocated, p.amount - COALESCE(SUM(a.amount), 0) AS unallocated
	FROM live_pay p LEFT JOIN alloc a ON a.payment_id = p.id
	GROUP BY p.id
)`
