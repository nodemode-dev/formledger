package snapshot

type copySpec struct {
	table   string
	columns string
	query   string
}

const docRefsSQL = `
WITH refs(je, doc_type, number, party_kind, party_id) AS (
	SELECT journal_entry_id, 'sales_' || kind, number, 'customer', customer_id FROM sales_docs WHERE journal_entry_id IS NOT NULL
	UNION ALL SELECT journal_entry_id, 'purchase_' || kind, number, 'supplier', supplier_id FROM purchase_docs WHERE journal_entry_id IS NOT NULL
	UNION ALL SELECT journal_entry_id, 'payment_received', number, 'customer', customer_id FROM payments WHERE journal_entry_id IS NOT NULL
	UNION ALL SELECT journal_entry_id, 'payment_made', number, 'supplier', supplier_id FROM payments_made WHERE journal_entry_id IS NOT NULL
	UNION ALL SELECT journal_entry_id, 'delivery_note', number, 'customer', customer_id FROM delivery_notes WHERE journal_entry_id IS NOT NULL
)`

const partyNameSQL = `CASE r.party_kind WHEN 'customer' THEN c.code ELSE s.code END,
	CASE r.party_kind WHEN 'customer' THEN c.name ELSE s.name END`

var copies = []copySpec{
	{"accounts", "code, name, type, normal_side, parent_code, is_group, currency, active, is_cash", `
SELECT a.code, a.name, a.type, CASE WHEN a.type IN ('asset', 'expense') THEN 'debit' ELSE 'credit' END,
	p.code, a.is_group, a.currency, a.active, a.is_cash
FROM accounts a LEFT JOIN accounts p ON p.id = a.parent_id ORDER BY a.code`},

	{"fiscal_periods", "fiscal_year, period, start_date, end_date, status", `
SELECT y.name, p.name, p.start_date, p.end_date, p.status
FROM periods p JOIN fiscal_years y ON y.id = p.fiscal_year_id ORDER BY p.start_date`},

	{"warehouses", "code, name, active", `SELECT code, name, active FROM warehouses ORDER BY code`},

	{"parties", "kind, code, name, email, phone, address, tax_id, currency, account_code, payment_terms_days, active", `
SELECT 'customer', c.code, c.name, c.email, c.phone, c.address, c.tax_id, c.currency, a.code, c.payment_terms_days, c.active
FROM customers c JOIN accounts a ON a.id = c.receivable_account_id
UNION ALL
SELECT 'supplier', s.code, s.name, s.email, s.phone, s.address, s.tax_id, s.currency, a.code, s.payment_terms_days, s.active
FROM suppliers s JOIN accounts a ON a.id = s.payable_account_id
ORDER BY 1, 2`},

	{"items", "code, name, description, unit, currency, sale_price_minor, purchase_price_minor, income_account_code, tax_code, tax_rate_percent, stocked, inventory_account_code, cogs_account_code, active", `
SELECT i.code, i.name, i.description, i.unit, i.currency, i.sale_price, st.purchase_price, ia.code, t.code,
	CASE WHEN t.rate_bp IS NULL THEN NULL ELSE t.rate_bp / 100.0 END,
	COALESCE(st.stocked, 0), inv.code, cg.code, i.active
FROM items i
JOIN accounts ia ON ia.id = i.income_account_id
LEFT JOIN tax_rates t ON t.id = i.tax_rate_id
LEFT JOIN item_stock st ON st.item_id = i.id
LEFT JOIN accounts inv ON inv.id = st.inventory_account_id
LEFT JOIN accounts cg ON cg.id = st.cogs_account_id
ORDER BY i.code`},

	{"ledger_lines", "entry_number, entry_date, month, fiscal_year, period, line_no, account_code, account_name, account_type, doc_type, doc_number, party_kind, party_code, party_name, description, currency, debit_minor, credit_minor, amount_minor, entry_status, is_reversal", docRefsSQL + `
SELECT e.number, e.entry_date, substr(e.entry_date, 1, 7), y.name, p.name, l.line_no,
	a.code, a.name, a.type, COALESCE(r.doc_type, 'journal'), COALESCE(r.number, o.number, e.number), r.party_kind, ` + partyNameSQL + `,
	COALESCE(NULLIF(l.memo, ''), e.memo), e.currency, l.debit, l.credit, l.debit - l.credit,
	e.status, CASE WHEN e.reverses_id IS NULL THEN 0 ELSE 1 END
FROM journal_lines l
JOIN journal_entries e ON e.id = l.entry_id
JOIN accounts a ON a.id = l.account_id
LEFT JOIN periods p ON p.id = e.period_id
LEFT JOIN fiscal_years y ON y.id = p.fiscal_year_id
LEFT JOIN journal_entries o ON o.id = e.reverses_id
LEFT JOIN refs r ON r.je = COALESCE(e.reverses_id, e.id)
LEFT JOIN customers c ON r.party_kind = 'customer' AND c.id = r.party_id
LEFT JOIN suppliers s ON r.party_kind = 'supplier' AND s.id = r.party_id
WHERE e.status IN ('posted', 'cancelled')
ORDER BY e.entry_date, e.number, l.line_no`},

	{"documents", "doc_id, doc_type, number, doc_date, month, due_date, party_kind, party_code, party_name, warehouse_code, source_number, status, currency, subtotal_minor, tax_total_minor, total_minor, memo", `
SELECT d.id, 'sales_' || d.kind, d.number, d.doc_date, substr(d.doc_date, 1, 7), d.due_date, 'customer', c.code, c.name,
	NULL, src.number, d.status, d.currency, d.subtotal, d.tax_total, d.total, d.memo
FROM sales_docs d JOIN customers c ON c.id = d.customer_id LEFT JOIN sales_docs src ON src.id = d.source_id
UNION ALL
SELECT d.id, 'purchase_' || d.kind, d.number, d.doc_date, substr(d.doc_date, 1, 7), d.due_date, 'supplier', s.code, s.name,
	w.code, src.number, d.status, d.currency, d.subtotal, d.tax_total, d.total, d.memo
FROM purchase_docs d JOIN suppliers s ON s.id = d.supplier_id LEFT JOIN purchase_docs src ON src.id = d.source_id
LEFT JOIN warehouses w ON w.id = d.warehouse_id
UNION ALL
SELECT n.id, 'delivery_note', n.number, n.doc_date, substr(n.doc_date, 1, 7), NULL, 'customer', c.code, c.name,
	w.code, o.number, n.status, COALESCE(e.currency, o.currency), COALESCE(v.value, 0), 0, COALESCE(v.value, 0), n.memo
FROM delivery_notes n JOIN customers c ON c.id = n.customer_id JOIN warehouses w ON w.id = n.warehouse_id
JOIN sales_docs o ON o.id = n.sales_order_id LEFT JOIN journal_entries e ON e.id = n.journal_entry_id
LEFT JOIN (SELECT note_id, SUM(value) AS value FROM delivery_lines GROUP BY note_id) v ON v.note_id = n.id
ORDER BY 4, 2, 3`},

	{"document_lines", "doc_id, doc_type, doc_number, doc_date, month, status, party_kind, party_code, line_no, item_code, item_name, description, account_code, tax_code, currency, quantity_milli, unit_price_minor, line_subtotal_minor, line_tax_minor, line_total_minor", `
SELECT d.id, 'sales_' || d.kind, d.number, d.doc_date, substr(d.doc_date, 1, 7), d.status, 'customer', c.code, l.line_no,
	i.code, i.name, l.description, a.code, t.code, d.currency, l.quantity_milli, l.unit_price, l.line_subtotal, l.line_tax, l.line_total
FROM sales_lines l JOIN sales_docs d ON d.id = l.doc_id JOIN customers c ON c.id = d.customer_id
LEFT JOIN items i ON i.id = l.item_id LEFT JOIN accounts a ON a.id = l.income_account_id LEFT JOIN tax_rates t ON t.id = l.tax_rate_id
UNION ALL
SELECT d.id, 'purchase_' || d.kind, d.number, d.doc_date, substr(d.doc_date, 1, 7), d.status, 'supplier', s.code, l.line_no,
	i.code, i.name, l.description, a.code, t.code, d.currency, l.quantity_milli, l.unit_price, l.line_subtotal, l.line_tax, l.line_total
FROM purchase_lines l JOIN purchase_docs d ON d.id = l.doc_id JOIN suppliers s ON s.id = d.supplier_id
LEFT JOIN items i ON i.id = l.item_id LEFT JOIN accounts a ON a.id = l.expense_account_id LEFT JOIN tax_rates t ON t.id = l.tax_rate_id
UNION ALL
SELECT n.id, 'delivery_note', n.number, n.doc_date, substr(n.doc_date, 1, 7), n.status, 'customer', c.code, l.line_no,
	i.code, i.name, l.description, NULL, NULL, i.currency, l.quantity_milli, l.unit_cost, l.value, 0, l.value
FROM delivery_lines l JOIN delivery_notes n ON n.id = l.note_id JOIN customers c ON c.id = n.customer_id
JOIN items i ON i.id = l.item_id
ORDER BY 4, 1, 9`},

	{"payments", "payment_id, direction, number, pay_date, month, party_kind, party_code, party_name, account_code, status, currency, amount_minor, allocated_minor, unallocated_minor, memo", `
SELECT p.id, 'received', p.number, p.pay_date, substr(p.pay_date, 1, 7), 'customer', c.code, c.name, a.code, p.status, p.currency,
	p.amount, COALESCE(al.amount, 0), p.amount - COALESCE(al.amount, 0), p.memo
FROM payments p JOIN customers c ON c.id = p.customer_id JOIN accounts a ON a.id = p.deposit_account_id
LEFT JOIN (SELECT payment_id, SUM(amount) AS amount FROM payment_allocations GROUP BY payment_id) al ON al.payment_id = p.id
UNION ALL
SELECT p.id, 'made', p.number, p.pay_date, substr(p.pay_date, 1, 7), 'supplier', s.code, s.name, a.code, p.status, p.currency,
	p.amount, COALESCE(al.amount, 0), p.amount - COALESCE(al.amount, 0), p.memo
FROM payments_made p JOIN suppliers s ON s.id = p.supplier_id JOIN accounts a ON a.id = p.paid_from_account_id
LEFT JOIN (SELECT payment_id, SUM(amount) AS amount FROM payment_made_allocations GROUP BY payment_id) al ON al.payment_id = p.id
ORDER BY 4, 3`},

	{"allocations", "direction, payment_id, payment_number, payment_status, pay_date, invoice_id, invoice_number, party_kind, party_code, currency, amount_minor", `
SELECT 'received', p.id, p.number, p.status, p.pay_date, d.id, d.number, 'customer', c.code, p.currency, x.amount
FROM payment_allocations x JOIN payments p ON p.id = x.payment_id JOIN sales_docs d ON d.id = x.invoice_id JOIN customers c ON c.id = p.customer_id
UNION ALL
SELECT 'made', p.id, p.number, p.status, p.pay_date, d.id, d.number, 'supplier', s.code, p.currency, x.amount
FROM payment_made_allocations x JOIN payments_made p ON p.id = x.payment_id JOIN purchase_docs d ON d.id = x.invoice_id JOIN suppliers s ON s.id = p.supplier_id
ORDER BY 5, 3`},

	{"stock_moves", "seq, move_date, month, item_code, item_name, warehouse_code, warehouse_name, source_kind, source_number, is_reversal, currency, quantity_milli, unit_cost_minor, value_minor", `
SELECT m.seq, m.move_date, substr(m.move_date, 1, 7), i.code, i.name, w.code, w.name, m.source_kind,
	COALESCE(pd.number, dn.number, sd.number),
	CASE WHEN m.reverses_id IS NULL THEN 0 ELSE 1 END, i.currency, m.qty_milli, m.unit_cost, m.value
FROM stock_moves m JOIN items i ON i.id = m.item_id JOIN warehouses w ON w.id = m.warehouse_id
LEFT JOIN purchase_docs pd ON pd.id = m.source_id
LEFT JOIN delivery_notes dn ON dn.id = m.source_id
LEFT JOIN sales_docs sd ON sd.id = m.source_id
ORDER BY m.seq`},
}
