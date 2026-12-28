package stock

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/nodemode-ai/formledger/internal/coa"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/money"
	"github.com/nodemode-ai/formledger/internal/store"
)

const (
	DefaultInventoryCode = "1300"
	DefaultCOGSCode      = "5100"
)

type ItemStock struct {
	ItemID             string `json:"itemId"`
	ItemCode           string `json:"itemCode"`
	Currency           string `json:"currency"`
	Configured         bool   `json:"configured"`
	Stocked            bool   `json:"stocked"`
	InventoryAccountID string `json:"inventoryAccountId"`
	InventoryAccount   string `json:"inventoryAccount"`
	COGSAccountID      string `json:"cogsAccountId"`
	COGSAccount        string `json:"cogsAccount"`
	PurchasePrice      int64  `json:"purchasePrice"`
	UpdatedAt          int64  `json:"updatedAt"`
}

type ItemStockInput struct {
	Stocked          *bool           `json:"stocked,omitempty"`
	InventoryAccount string          `json:"inventoryAccount,omitempty"`
	COGSAccount      string          `json:"cogsAccount,omitempty"`
	PurchasePrice    json.RawMessage `json:"purchasePrice,omitempty"`
}

type accountRule struct {
	field, kind, defaultCode, nameLike, label string
}

var (
	inventoryRule = accountRule{"inventoryAccount", coa.Asset, DefaultInventoryCode, "%inventory%", "inventory"}
	cogsRule      = accountRule{"cogsAccount", coa.Expense, DefaultCOGSCode, "%cost of%", "cost of sales"}
)

func findItem(ctx context.Context, q store.Querier, ref string) (id, code, currency string, err error) {
	err = q.QueryRowContext(ctx, `SELECT id, code, currency FROM items WHERE id = ? OR code = ? ORDER BY id = ? DESC LIMIT 1`,
		ref, ref, ref).Scan(&id, &code, &currency)
	if errors.Is(err, sql.ErrNoRows) {
		err = httpx.Fail(http.StatusNotFound, "item_not_found", "no item with id or code "+ref)
	}
	return
}

func GetItemStock(ctx context.Context, q store.Querier, ref string) (ItemStock, error) {
	var s ItemStock
	var err error
	s.ItemID, s.ItemCode, s.Currency, err = findItem(ctx, q, ref)
	if err != nil {
		return s, err
	}
	var on int
	err = q.QueryRowContext(ctx, `SELECT s.stocked, s.inventory_account_id, ia.code, s.cogs_account_id, ca.code, s.purchase_price, s.updated_at
		FROM item_stock s JOIN accounts ia ON ia.id = s.inventory_account_id JOIN accounts ca ON ca.id = s.cogs_account_id
		WHERE s.item_id = ?`, s.ItemID).Scan(&on, &s.InventoryAccountID, &s.InventoryAccount, &s.COGSAccountID, &s.COGSAccount,
		&s.PurchasePrice, &s.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return s, nil
	}
	s.Configured, s.Stocked = err == nil, on == 1
	return s, err
}

func checkAccount(a coa.Account, r accountRule, currency string) error {
	code := "bad_" + strings.TrimSuffix(r.field, "Account") + "_account"
	if a.Type != r.kind {
		return invalid(code, "account "+a.Code+" is "+a.Type+"; an item's "+r.label+" account must be an "+r.kind+" account")
	}
	if a.IsGroup {
		return invalid(code, "account "+a.Code+" is a group; choose an account inside it")
	}
	if !a.Active {
		return invalid(code, "account "+a.Code+" is inactive")
	}
	if a.Currency != currency {
		return invalid("currency_mismatch", "account "+a.Code+" is in "+a.Currency+", the item is in "+currency)
	}
	return nil
}

func pickAccount(ctx context.Context, q store.Querier, accounts *coa.Service, r accountRule, given, currentID, currency string) (coa.Account, error) {
	if strings.TrimSpace(given) != "" {
		a, err := accounts.Resolve(ctx, q, strings.TrimSpace(given))
		if err != nil {
			return a, err
		}
		return a, checkAccount(a, r, currency)
	}
	if currentID != "" {
		return accounts.Get(ctx, q, currentID)
	}
	if a, err := accounts.ByCode(ctx, q, r.defaultCode); err == nil && checkAccount(a, r, currency) == nil {
		return a, nil
	}
	var code string
	err := q.QueryRowContext(ctx, `SELECT code FROM accounts WHERE type = ? AND is_group = 0 AND active = 1 AND currency = ?
		AND lower(name) LIKE ? ORDER BY code LIMIT 1`, r.kind, currency, r.nameLike).Scan(&code)
	if errors.Is(err, sql.ErrNoRows) {
		return coa.Account{}, invalid("no_"+strings.ReplaceAll(r.label, " ", "_")+"_account",
			"no "+r.label+" account to default to; give "+r.field+" or add account "+r.defaultCode)
	}
	if err != nil {
		return coa.Account{}, err
	}
	return accounts.ByCode(ctx, q, code)
}

func itemQty(ctx context.Context, q store.Querier, itemID string) (int64, error) {
	var n int64
	err := q.QueryRowContext(ctx, `SELECT COALESCE(SUM(qty_milli), 0) FROM stock_moves WHERE item_id = ?`, itemID).Scan(&n)
	return n, err
}

func PutItemStock(ctx context.Context, q store.Querier, accounts *coa.Service, ref string, in ItemStockInput) (before, after ItemStock, err error) {
	before, err = GetItemStock(ctx, q, ref)
	if err != nil {
		return
	}
	stocked := true
	if before.Configured {
		stocked = before.Stocked
	}
	if in.Stocked != nil {
		stocked = *in.Stocked
	}
	if before.Stocked && !stocked {
		n, qerr := itemQty(ctx, q, before.ItemID)
		if qerr != nil {
			return before, after, qerr
		}
		if n != 0 {
			return before, after, invalid("item_holds_stock", "item "+before.ItemCode+" has "+fmtQty(n)+" on hand; it stays stocked until that is zero")
		}
	}
	price := before.PurchasePrice
	if len(in.PurchasePrice) > 0 {
		price, err = money.MinorFromJSON(in.PurchasePrice)
		if err != nil || price < 0 {
			return before, after, invalid("bad_price", "purchasePrice must be a JSON integer of minor units, zero or more (1999 is 19.99)")
		}
	}
	inv, err := pickAccount(ctx, q, accounts, inventoryRule, in.InventoryAccount, before.InventoryAccountID, before.Currency)
	if err != nil {
		return
	}
	if before.Configured && inv.ID != before.InventoryAccountID {
		n, value, serr := itemState(ctx, q, before.ItemID)
		if serr != nil {
			return before, after, serr
		}
		if n != 0 || value != 0 {
			return before, after, invalid("item_holds_stock", "item "+before.ItemCode+" has "+fmtQty(n)+" on hand worth "+
				money.Format(value, before.Currency)+" "+before.Currency+" on account "+before.InventoryAccount+
				"; its inventory account can change once that is zero")
		}
	}
	cogs, err := pickAccount(ctx, q, accounts, cogsRule, in.COGSAccount, before.COGSAccountID, before.Currency)
	if err != nil {
		return
	}
	_, err = q.ExecContext(ctx, `INSERT INTO item_stock (item_id, stocked, inventory_account_id, cogs_account_id, purchase_price, updated_at)
		VALUES (?, ?, ?, ?, ?, ?) ON CONFLICT(item_id) DO UPDATE SET stocked = excluded.stocked,
		inventory_account_id = excluded.inventory_account_id, cogs_account_id = excluded.cogs_account_id,
		purchase_price = excluded.purchase_price, updated_at = excluded.updated_at`,
		before.ItemID, store.Bool(stocked), inv.ID, cogs.ID, price, store.NowMS())
	if err != nil {
		return
	}
	after, err = GetItemStock(ctx, q, before.ItemID)
	return
}
