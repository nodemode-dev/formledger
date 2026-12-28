package cli

import (
	"encoding/json"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/nodemode-ai/formledger/internal/money"
)

func stockVerbs() []verb {
	return []verb{
		{"warehouses", "", "list the warehouses", stockWarehouses},
		{"warehouse-add", "CODE NAME", "add a warehouse", stockWarehouseAdd},
		{"item-set", "ITEMCODE [--stocked[=false]] [--price P] [--inventory CODE] [--cogs CODE]", "set an item's stock settings; P is a decimal purchase price such as 4.50", stockItemSet},
		{"balances", "[--warehouse CODE] [--item CODE] [--as-of YYYY-MM-DD]", "quantity on hand per item and warehouse", stockBalances},
		{"moves", "ITEMCODE [--warehouse CODE] [--from D] [--to D] [--limit N] [--cursor C]", "the stock ledger of one item, oldest first", stockMoves},
		{"valuation", "[--as-of YYYY-MM-DD]", "quantity, moving average cost and value per item, with the total", stockValuation},
		{"reconcile", "[--as-of YYYY-MM-DD]", "the stock ledger's total value against the inventory accounts in the journal", stockReconcile},
	}
}

func stockQty(milli int64) string {
	neg := milli < 0
	if neg {
		milli = -milli
	}
	s := strconv.FormatInt(milli/1000, 10)
	if f := milli % 1000; f != 0 {
		s += "." + strings.TrimRight(strconv.FormatInt(1000+f, 10)[1:], "0")
	}
	if neg {
		return "-" + s
	}
	return s
}

func stockObject(raw json.RawMessage) map[string]any {
	var m map[string]any
	if decode(raw, &m) != nil {
		return map[string]any{}
	}
	return m
}

func stockWarehouses(e *env, args []string) error {
	if _, err := e.parse(e.flags("stock warehouses"), args, 0, 0); err != nil {
		return err
	}
	return e.call("GET", "/api/warehouses", nil, nil, func(raw json.RawMessage) error {
		var rows [][]string
		for _, w := range listOf(raw, "warehouses") {
			rows = append(rows, []string{str(w, "code"), str(w, "name"), str(w, "active")})
		}
		return printTable(e.out, []string{"CODE", "NAME", "ACTIVE"}, rows)
	})
}

func stockWarehouseAdd(e *env, args []string) error {
	pos, err := e.parse(e.flags("stock warehouse-add"), args, 2, 2)
	if err != nil {
		return err
	}
	return e.call("POST", "/api/warehouses", nil, map[string]any{"code": pos[0], "name": pos[1]}, nil)
}

func stockItemSet(e *env, args []string) error {
	fs := e.flags("stock item-set")
	fs.Bool("stocked", true, "whether the item moves stock")
	fs.String("price", "", "purchase price, a decimal in the item's currency")
	fs.String("inventory", "", "inventory account code (an asset account, default 1300)")
	fs.String("cogs", "", "cost of sales account code (an expense account, default 5100)")
	pos, err := e.parse(fs, args, 1, 1)
	if err != nil {
		return err
	}
	set := setFlags(fs)
	path := "/api/items/" + url.PathEscape(pos[0]) + "/stock"
	body := map[string]any{}
	if s, ok := set["stocked"]; ok {
		b, err := strconv.ParseBool(s)
		if err != nil {
			return badUsage("--stocked takes true or false")
		}
		body["stocked"] = b
	}
	if s, ok := set["price"]; ok {
		c, err := e.api()
		if err != nil {
			return err
		}
		raw, err := c.Do("GET", path, nil, nil)
		if err != nil {
			return err
		}
		cur := str(stockObject(raw), "currency")
		n, err := money.Parse(s, cur)
		if err != nil {
			return plain("price %s: %v", s, err)
		}
		body["purchasePrice"] = n
	}
	for flagName, key := range map[string]string{"inventory": "inventoryAccount", "cogs": "cogsAccount"} {
		if s, ok := set[flagName]; ok && s != "" {
			body[key] = s
		}
	}
	return e.call("PUT", path, nil, body, nil)
}

func stockQuery(set map[string]string, names map[string]string) url.Values {
	v := url.Values{}
	for flagName, key := range names {
		if s := set[flagName]; s != "" {
			v.Set(key, s)
		}
	}
	return v
}

func stockBalances(e *env, args []string) error {
	fs := e.flags("stock balances")
	fs.String("warehouse", "", "warehouse code")
	fs.String("item", "", "item code")
	fs.String("as-of", "", "the day, default today")
	if _, err := e.parse(fs, args, 0, 0); err != nil {
		return err
	}
	v := stockQuery(setFlags(fs), map[string]string{"warehouse": "warehouse", "item": "item", "as-of": "asOf"})
	return e.call("GET", "/api/stock/balances", v, nil, func(raw json.RawMessage) error {
		var rows [][]string
		for _, b := range listOf(raw, "balances") {
			rows = append(rows, []string{str(b, "itemCode"), str(b, "itemName"), str(b, "warehouseCode"), stockQty(minor(b, "qtyMilli"))})
		}
		return printTable(e.out, []string{"ITEM", "NAME", "WAREHOUSE", "QUANTITY"}, rows)
	})
}

func stockMoves(e *env, args []string) error {
	fs := e.flags("stock moves")
	for _, f := range []string{"warehouse", "from", "to", "limit", "cursor"} {
		fs.String(f, "", f)
	}
	fs.String("currency", money.DefaultCurrency, "currency used to show values in a table")
	pos, err := e.parse(fs, args, 1, 1)
	if err != nil {
		return err
	}
	set := setFlags(fs)
	v := stockQuery(set, map[string]string{"warehouse": "warehouse", "from": "from", "to": "to", "limit": "limit", "cursor": "cursor"})
	v.Set("item", pos[0])
	cur := strings.ToUpper(fs.Lookup("currency").Value.String())
	return e.call("GET", "/api/stock/moves", v, nil, func(raw json.RawMessage) error {
		var rows [][]string
		for _, m := range listOf(raw, "moves") {
			rows = append(rows, []string{str(m, "seq"), str(m, "date"), str(m, "warehouseCode"), stockQty(minor(m, "qtyMilli")),
				money.Format(minor(m, "unitCost"), cur), money.Format(minor(m, "value"), cur),
				stockQty(minor(m, "itemQtyAfter")), money.Format(minor(m, "itemValueAfter"), cur), str(m, "sourceKind")})
		}
		return printTable(e.out, []string{"SEQ", "DATE", "WAREHOUSE", "QTY", "UNIT", "VALUE", "QTY AFTER", "VALUE AFTER", "SOURCE"}, rows)
	})
}

func stockValuation(e *env, args []string) error {
	fs := e.flags("stock valuation")
	fs.String("as-of", "", "the day, default today")
	if _, err := e.parse(fs, args, 0, 0); err != nil {
		return err
	}
	v := stockQuery(setFlags(fs), map[string]string{"as-of": "asOf"})
	return e.call("GET", "/api/stock/valuation", v, nil, func(raw json.RawMessage) error {
		var rows [][]string
		cur := money.DefaultCurrency
		for _, it := range listOf(raw, "items") {
			cur = str(it, "currency")
			rows = append(rows, []string{str(it, "itemCode"), str(it, "itemName"), stockQty(minor(it, "qtyMilli")),
				money.Format(minor(it, "averageCost"), cur), money.Format(minor(it, "value"), cur)})
		}
		totals, _ := stockObject(raw)["totals"].(map[string]any)
		if len(totals) == 0 {
			totals = map[string]any{cur: nil}
		}
		for _, c := range slices.Sorted(maps.Keys(totals)) {
			rows = append(rows, []string{totalLabel("TOTAL", map[string]any{"currency": c}, len(totals)), "", "", "", money.Format(minor(totals, c), c)})
		}
		return printTable(e.out, []string{"ITEM", "NAME", "QUANTITY", "AVERAGE", "VALUE"}, rows)
	})
}

func stockReconcile(e *env, args []string) error {
	fs := e.flags("stock reconcile")
	fs.String("as-of", "", "the day, default today")
	fs.String("currency", money.DefaultCurrency, "currency used to show amounts in a table")
	if _, err := e.parse(fs, args, 0, 0); err != nil {
		return err
	}
	v := stockQuery(setFlags(fs), map[string]string{"as-of": "asOf"})
	cur := strings.ToUpper(fs.Lookup("currency").Value.String())
	return e.call("GET", "/api/stock/reconcile", v, nil, func(raw json.RawMessage) error {
		var rows [][]string
		for _, a := range listOf(raw, "accounts") {
			rows = append(rows, []string{"account " + str(a, "code"), str(a, "name"), money.Format(minor(a, "balance"), str(a, "currency"))})
		}
		o := stockObject(raw)
		totals := totalsOf(raw, cur)
		for _, t := range totals {
			c := str(t, "currency")
			rows = append(rows, []string{totalLabel("ledger total", t, len(totals)), "", money.Format(minor(t, "ledgerTotal"), c)},
				[]string{totalLabel("stock total", t, len(totals)), "", money.Format(minor(t, "stockTotal"), c)},
				[]string{totalLabel("difference", t, len(totals)), str(o, "matched"), money.Format(minor(t, "difference"), c)})
		}
		return printTable(e.out, []string{"LINE", "NAME", "AMOUNT"}, rows)
	})
}
