package templates

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/ids"
	"github.com/nodemode-ai/formledger/internal/items"
	"github.com/nodemode-ai/formledger/internal/policy"
	"github.com/nodemode-ai/formledger/internal/store"
)

type Line struct {
	Item          string `json:"item,omitempty"`
	Description   string `json:"description"`
	QuantityMilli int64  `json:"quantityMilli"`
	UnitPrice     int64  `json:"unitPrice"`
	CurrentPrice  bool   `json:"currentPrice"`
	TaxRate       string `json:"taxRate,omitempty"`
	Account       string `json:"account,omitempty"`
	AccountName   string `json:"accountName,omitempty"`
}

type Template struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Party       string `json:"party"`
	Currency    string `json:"currency"`
	TermsDays   int    `json:"termsDays"`
	Notes       string `json:"notes"`
	Lines       []Line `json:"lines"`
	BuiltIn     bool   `json:"builtIn"`
	CreatedAt   int64  `json:"createdAt"`
	UpdatedAt   int64  `json:"updatedAt"`
}

type kindInfo struct {
	family, docKind, partyField string
	draft                       policy.Action
}

var kinds = map[string]kindInfo{
	"quote":            {"sales", "quote", "customer", policy.SalesDraft},
	"sales-order":      {"sales", "order", "customer", policy.SalesDraft},
	"sales-invoice":    {"sales", "invoice", "customer", policy.SalesDraft},
	"purchase-order":   {"purchase", "order", "supplier", policy.PurchaseDraft},
	"purchase-invoice": {"purchase", "invoice", "supplier", policy.PurchaseDraft},
}

func fail(status int, code, msg string) *httpx.APIError { return httpx.Fail(status, code, msg) }

func invalid(code, msg string) *httpx.APIError {
	return fail(http.StatusUnprocessableEntity, code, msg)
}

func free(desc string, qty, price int64, account string) Line {
	return Line{Description: desc, QuantityMilli: qty, UnitPrice: price, Account: account}
}

var builtins = []Template{
	{ID: "builtin-service-hours", Kind: "sales-invoice", Name: "Service invoice (hours)", Category: "Services", TermsDays: 30,
		Description: "Hours worked at an hourly rate, with a line for expenses.", Notes: "Thank you for your business.",
		Lines: []Line{free("Consulting hours", 10000, 12000, "4100"), free("Project management hours", 2000, 9000, "4100"), free("Expenses at cost", 1000, 0, "4900")}},
	{ID: "builtin-product", Kind: "sales-invoice", Name: "Product invoice", Category: "Products", TermsDays: 30,
		Description: "Goods sold, with shipping on its own line.",
		Lines:       []Line{free("Product", 1000, 5000, "4100"), free("Shipping and handling", 1000, 1500, "4900")}},
	{ID: "builtin-retainer", Kind: "sales-invoice", Name: "Retainer invoice (monthly)", Category: "Services", TermsDays: 14,
		Description: "A fixed monthly fee for ongoing work.", Notes: "Monthly retainer, billed in advance.",
		Lines: []Line{free("Monthly retainer", 1000, 250000, "4100")}},
	{ID: "builtin-quote-options", Kind: "quote", Name: "Quote with options", Category: "Quotes", TermsDays: 30,
		Description: "A base offer with optional extras the customer can choose.", Notes: "This quote is valid for 30 days.",
		Lines: []Line{free("Base package", 1000, 150000, "4100"), free("Option A: extended support", 1000, 40000, "4100"), free("Option B: training session", 1000, 60000, "4100")}},
	{ID: "builtin-deposit", Kind: "sales-invoice", Name: "Deposit invoice (50 percent)", Category: "Deposits", TermsDays: 7,
		Description: "Half of the agreed price, due before work starts.", Notes: "Deposit of 50 percent; the balance is invoiced on completion.",
		Lines: []Line{free("Deposit, 50 percent of the agreed price", 1000, 100000, "4100")}},
	{ID: "builtin-po-stock", Kind: "purchase-order", Name: "Purchase order (stock)", Category: "Purchasing", TermsDays: 30,
		Description: "Restocking goods from a supplier.",
		Lines:       []Line{free("Stock item", 10000, 1200, "5100"), free("Freight", 1000, 3500, "5200")}},
	{ID: "builtin-pi-services", Kind: "purchase-invoice", Name: "Purchase invoice (services)", Category: "Purchasing", TermsDays: 30,
		Description: "A bill for services received from a supplier.",
		Lines:       []Line{free("Professional services", 1000, 80000, "5100")}},
}

func builtin(id string) (Template, bool) {
	for _, t := range builtins {
		if t.ID == id {
			t.BuiltIn = true
			return t, true
		}
	}
	return Template{}, false
}

type Service struct {
	st    *store.Store
	items *items.Service
}

func New(st *store.Store) *Service { return &Service{st: st, items: items.New(st)} }

func clean(t *Template) error {
	if _, ok := kinds[t.Kind]; !ok {
		return invalid("bad_kind", "kind must be quote, sales-order, sales-invoice, purchase-order or purchase-invoice")
	}
	t.Name = strings.TrimSpace(t.Name)
	if t.Name == "" || len([]rune(t.Name)) > 120 {
		return invalid("bad_name", "name must be 1 to 120 characters")
	}
	t.Description, t.Category, t.Notes = strings.TrimSpace(t.Description), strings.TrimSpace(t.Category), strings.TrimSpace(t.Notes)
	if len(t.Description) > 500 || len(t.Category) > 60 || len(t.Notes) > 500 {
		return invalid("too_long", "description and notes allow 500 characters, category 60")
	}
	if t.TermsDays < 0 || t.TermsDays > 3650 {
		return invalid("bad_terms", "termsDays must be 0 to 3650")
	}
	if len(t.Lines) > 200 {
		return invalid("too_many_lines", "a template holds at most 200 lines")
	}
	if t.Lines == nil {
		t.Lines = []Line{}
	}
	for i := range t.Lines {
		l := &t.Lines[i]
		l.Item, l.Description, l.AccountName = strings.TrimSpace(l.Item), strings.TrimSpace(l.Description), ""
		if l.Item == "" && l.Description == "" {
			return invalid("bad_line", "each line needs an item or a description")
		}
		if l.QuantityMilli < 0 || l.UnitPrice < 0 {
			return invalid("bad_line", "quantity and price cannot be negative")
		}
		if l.Item == "" {
			l.CurrentPrice = false
		}
	}
	return nil
}

func scan(row interface{ Scan(...any) error }) (Template, error) {
	var t Template
	var lines string
	err := row.Scan(&t.ID, &t.Kind, &t.Name, &t.Description, &t.Category, &t.Party, &t.Currency, &t.TermsDays, &t.Notes, &lines, &t.CreatedAt, &t.UpdatedAt)
	if err == nil {
		err = json.Unmarshal([]byte(lines), &t.Lines)
	}
	return t, err
}

const cols = `id, kind, name, description, category, party_id, currency, terms_days, notes, lines_json, created_at, updated_at`

func (s *Service) accountNames(ctx context.Context) (map[string]string, error) {
	rows, err := s.st.R.QueryContext(ctx, `SELECT code, name FROM accounts`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	names := map[string]string{}
	for rows.Next() {
		var code, name string
		if err := rows.Scan(&code, &name); err != nil {
			return nil, err
		}
		names[code] = name
	}
	return names, rows.Err()
}

func nameLines(t *Template, names map[string]string) {
	lines := make([]Line, len(t.Lines))
	for i, l := range t.Lines {
		l.AccountName = names[l.Account]
		lines[i] = l
	}
	t.Lines = lines
}

func (s *Service) Get(ctx context.Context, id string) (Template, error) {
	names, err := s.accountNames(ctx)
	if err != nil {
		return Template{}, err
	}
	if t, ok := builtin(id); ok {
		nameLines(&t, names)
		return t, nil
	}
	t, err := scan(s.st.R.QueryRowContext(ctx, `SELECT `+cols+` FROM doc_templates WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return t, fail(http.StatusNotFound, "template_not_found", "no template with id "+id)
	}
	nameLines(&t, names)
	return t, err
}

func matches(t Template, kind, q string) bool {
	if kind != "" && t.Kind != kind {
		return false
	}
	if q == "" {
		return true
	}
	hay := strings.ToLower(t.Name + " " + t.Description + " " + t.Category + " " + t.Kind)
	return strings.Contains(hay, q)
}

func (s *Service) List(ctx context.Context, kind, q string) ([]Template, error) {
	q = strings.ToLower(strings.TrimSpace(q))
	out := []Template{}
	for _, t := range builtins {
		t.BuiltIn = true
		if matches(t, kind, q) {
			out = append(out, t)
		}
	}
	rows, err := s.st.R.QueryContext(ctx, `SELECT `+cols+` FROM doc_templates ORDER BY name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var own []Template
	for rows.Next() {
		t, err := scan(rows)
		if err != nil {
			return nil, err
		}
		if matches(t, kind, q) {
			own = append(own, t)
		}
	}
	sort.SliceStable(own, func(i, j int) bool { return strings.ToLower(own[i].Name) < strings.ToLower(own[j].Name) })
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out = append(out, own...)
	names, err := s.accountNames(ctx)
	if err != nil {
		return nil, err
	}
	for i := range out {
		nameLines(&out[i], names)
	}
	return out, nil
}

func (s *Service) Create(ctx context.Context, q store.Querier, t Template) (Template, error) {
	if err := clean(&t); err != nil {
		return t, err
	}
	lines, _ := json.Marshal(t.Lines)
	t.ID, t.CreatedAt = ids.New(), store.NowMS()
	t.UpdatedAt, t.BuiltIn = t.CreatedAt, false
	_, err := q.ExecContext(ctx, `INSERT INTO doc_templates (`+cols+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		t.ID, t.Kind, t.Name, t.Description, t.Category, t.Party, t.Currency, t.TermsDays, t.Notes, string(lines), t.CreatedAt, t.UpdatedAt)
	return t, err
}

func (s *Service) Update(ctx context.Context, q store.Querier, id string, t Template) (Template, error) {
	if _, ok := builtin(id); ok {
		return t, fail(http.StatusConflict, "builtin_template", "built-in templates are read-only; duplicate it to change it")
	}
	before, err := s.Get(ctx, id)
	if err != nil {
		return t, err
	}
	if err := clean(&t); err != nil {
		return t, err
	}
	lines, _ := json.Marshal(t.Lines)
	t.ID, t.CreatedAt, t.UpdatedAt = id, before.CreatedAt, store.NowMS()
	_, err = q.ExecContext(ctx, `UPDATE doc_templates SET kind = ?, name = ?, description = ?, category = ?, party_id = ?, currency = ?,
		terms_days = ?, notes = ?, lines_json = ?, updated_at = ? WHERE id = ?`,
		t.Kind, t.Name, t.Description, t.Category, t.Party, t.Currency, t.TermsDays, t.Notes, string(lines), t.UpdatedAt, id)
	return t, err
}

func (s *Service) Delete(ctx context.Context, q store.Querier, id string) (Template, error) {
	if _, ok := builtin(id); ok {
		return Template{}, fail(http.StatusConflict, "builtin_template", "built-in templates cannot be deleted")
	}
	t, err := s.Get(ctx, id)
	if err != nil {
		return t, err
	}
	_, err = q.ExecContext(ctx, `DELETE FROM doc_templates WHERE id = ?`, id)
	return t, err
}

func (s *Service) Use(ctx context.Context, t Template, today time.Time) (map[string]any, error) {
	info := kinds[t.Kind]
	lines := make([]map[string]any, 0, len(t.Lines))
	for _, l := range t.Lines {
		out := map[string]any{"description": l.Description, "quantityMilli": l.QuantityMilli, "unitPrice": l.UnitPrice, "taxRate": l.TaxRate, "account": l.Account, "accountName": l.AccountName}
		if l.Item != "" {
			it, err := s.items.Get(ctx, nil, l.Item)
			if err != nil {
				it, err = s.items.ByCode(ctx, nil, l.Item)
			}
			if err != nil {
				return nil, invalid("unknown_item", "template line names item "+l.Item+", which no longer exists")
			}
			out["item"], out["itemCode"] = it.ID, it.Code
			if l.CurrentPrice {
				out["unitPrice"] = it.SalePrice
			}
			if l.TaxRate == "" {
				out["taxRate"] = it.TaxRateID
			}
		}
		lines = append(lines, out)
	}
	body := map[string]any{
		"family": info.family, "kind": info.docKind, "date": today.Format("2006-01-02"),
		info.partyField: t.Party, "currency": t.Currency, "memo": t.Notes, "lines": lines, "template": t.ID,
	}
	if t.TermsDays > 0 {
		body["dueDate"] = today.AddDate(0, 0, t.TermsDays).Format("2006-01-02")
	}
	return body, nil
}
