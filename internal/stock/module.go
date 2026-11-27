package stock

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"github.com/nodemode-ai/formledger/internal/app"
	"github.com/nodemode-ai/formledger/internal/audit"
	"github.com/nodemode-ai/formledger/internal/auth"
	"github.com/nodemode-ai/formledger/internal/coa"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/policy"
	"github.com/nodemode-ai/formledger/internal/store"
)

type module struct {
	st   *store.Store
	auth *auth.Service
}

func Module(st *store.Store, a *auth.Service) app.Module { return module{st: st, auth: a} }

func (module) ID() string { return "stock" }

func today() string {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		loc = time.Local
	}
	return time.Now().In(loc).Format(time.DateOnly)
}

func dateParam(r *http.Request, key, fallback string) (string, error) {
	v := r.URL.Query().Get(key)
	if v == "" {
		return fallback, nil
	}
	if t, err := time.Parse(time.DateOnly, v); err != nil || t.Format(time.DateOnly) != v {
		return "", httpx.Fail(http.StatusBadRequest, "bad_"+key, key+" must be a date written YYYY-MM-DD")
	}
	return v, nil
}

func (m module) refs(r *http.Request) (warehouseID, itemID string, err error) {
	q := r.URL.Query()
	if c := q.Get("warehouse"); c != "" {
		w, err := ResolveWarehouse(r.Context(), m.st.R, c)
		if err != nil {
			return "", "", err
		}
		warehouseID = w.ID
	}
	if c := q.Get("item"); c != "" {
		itemID, _, _, err = findItem(r.Context(), m.st.R, c)
	}
	return
}

func send(w http.ResponseWriter, status int, v any) error {
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, status, v)
	return nil
}

func (m module) Mount(r *httpx.Router, d *app.Deps) error {
	accounts := coa.New(m.st)
	read := func(h func(w http.ResponseWriter, r *http.Request) error) http.HandlerFunc {
		return m.auth.Require(policy.ReportsRead, func(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error { return h(w, r) })
	}
	r.HandleFunc("GET /api/warehouses", read(func(w http.ResponseWriter, r *http.Request) error {
		list, err := Warehouses(r.Context(), m.st.R)
		if err != nil {
			return err
		}
		return send(w, http.StatusOK, map[string]any{"warehouses": list})
	}))
	r.HandleFunc("POST /api/warehouses", m.auth.Require(policy.StockPost, func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in NewWarehouse
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		var out Warehouse
		err := m.st.Tx(r.Context(), func(tx *sql.Tx) error {
			var err error
			if out, err = CreateWarehouse(r.Context(), tx, in); err != nil {
				return err
			}
			return m.auth.Record(r, tx, m.auth.Actor(r, p), "warehouse.create", "warehouse", out.ID, audit.OK,
				map[string]any{"code": out.Code, "name": out.Name})
		})
		if err != nil {
			return err
		}
		return send(w, http.StatusCreated, out)
	}))
	r.HandleFunc("PATCH /api/warehouses/{id}", m.auth.Require(policy.StockPost, func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in WarehousePatch
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		var out Warehouse
		err := m.st.Tx(r.Context(), func(tx *sql.Tx) error {
			wh, err := ResolveWarehouse(r.Context(), tx, r.PathValue("id"))
			if err != nil {
				return err
			}
			before, after, err := UpdateWarehouse(r.Context(), tx, wh.ID, in)
			if err != nil {
				return err
			}
			out = after
			return m.auth.Record(r, tx, m.auth.Actor(r, p), "warehouse.update", "warehouse", after.ID, audit.OK,
				map[string]any{"code": after.Code, "name": [2]string{before.Name, after.Name}, "active": [2]bool{before.Active, after.Active}})
		})
		if err != nil {
			return err
		}
		return send(w, http.StatusOK, out)
	}))
	r.HandleFunc("GET /api/items/{id}/stock", read(func(w http.ResponseWriter, r *http.Request) error {
		s, err := GetItemStock(r.Context(), m.st.R, r.PathValue("id"))
		if err != nil {
			return err
		}
		return send(w, http.StatusOK, s)
	}))
	r.HandleFunc("PUT /api/items/{id}/stock", m.auth.Require(policy.StockPost, func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in ItemStockInput
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		var out ItemStock
		err := m.st.Tx(r.Context(), func(tx *sql.Tx) error {
			before, after, err := PutItemStock(r.Context(), tx, accounts, r.PathValue("id"), in)
			if err != nil {
				return err
			}
			out = after
			return m.auth.Record(r, tx, m.auth.Actor(r, p), "item.stock", "item", after.ItemID, audit.OK,
				map[string]any{"code": after.ItemCode, "stocked": [2]bool{before.Stocked, after.Stocked},
					"inventoryAccount": [2]string{before.InventoryAccount, after.InventoryAccount},
					"cogsAccount":      [2]string{before.COGSAccount, after.COGSAccount},
					"purchasePrice":    [2]int64{before.PurchasePrice, after.PurchasePrice}})
		})
		if err != nil {
			return err
		}
		return send(w, http.StatusOK, out)
	}))
	r.HandleFunc("GET /api/stock/balances", read(func(w http.ResponseWriter, r *http.Request) error {
		asOf, err := dateParam(r, "asOf", today())
		if err != nil {
			return err
		}
		wh, item, err := m.refs(r)
		if err != nil {
			return err
		}
		list, err := Balances(r.Context(), m.st.R, asOf, wh, item)
		if err != nil {
			return err
		}
		return send(w, http.StatusOK, map[string]any{"asOf": asOf, "balances": list})
	}))
	r.HandleFunc("GET /api/stock/moves", read(func(w http.ResponseWriter, r *http.Request) error {
		q := r.URL.Query()
		f := MoveFilter{Cursor: q.Get("cursor")}
		var err error
		if f.WarehouseID, f.ItemID, err = m.refs(r); err != nil {
			return err
		}
		if f.From, err = dateParam(r, "from", ""); err != nil {
			return err
		}
		if f.To, err = dateParam(r, "to", ""); err != nil {
			return err
		}
		if l := q.Get("limit"); l != "" {
			if f.Limit, err = strconv.Atoi(l); err != nil || f.Limit < 1 {
				return httpx.Fail(http.StatusBadRequest, "bad_limit", "limit must be a positive whole number")
			}
		}
		list, next, err := Moves(r.Context(), m.st.R, f)
		if err != nil {
			return err
		}
		return send(w, http.StatusOK, map[string]any{"moves": list, "nextCursor": next})
	}))
	r.HandleFunc("GET /api/stock/valuation", read(func(w http.ResponseWriter, r *http.Request) error {
		asOf, err := dateParam(r, "asOf", today())
		if err != nil {
			return err
		}
		v, err := Value(r.Context(), m.st.R, asOf)
		if err != nil {
			return err
		}
		return send(w, http.StatusOK, v)
	}))
	r.HandleFunc("GET /api/stock/reconcile", read(func(w http.ResponseWriter, r *http.Request) error {
		asOf, err := dateParam(r, "asOf", today())
		if err != nil {
			return err
		}
		rc, err := ReconcileAt(r.Context(), m.st.R, asOf)
		if err != nil {
			return err
		}
		return send(w, http.StatusOK, rc)
	}))
	r.HandleFunc("GET /api/stock/settings", read(func(w http.ResponseWriter, r *http.Request) error {
		on, err := AllowNegative(r.Context(), m.st.R)
		if err != nil {
			return err
		}
		return send(w, http.StatusOK, map[string]any{"allowNegative": on})
	}))
	r.HandleFunc("PUT /api/stock/settings", m.auth.Require(policy.StockPost, func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in struct {
			AllowNegative *bool `json:"allowNegative"`
		}
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		if in.AllowNegative == nil {
			return invalid("bad_allow_negative", "allowNegative must be true or false")
		}
		err := m.st.Tx(r.Context(), func(tx *sql.Tx) error {
			before, err := AllowNegative(r.Context(), tx)
			if err != nil {
				return err
			}
			if err := SetAllowNegative(r.Context(), tx, *in.AllowNegative); err != nil {
				return err
			}
			return m.auth.Record(r, tx, m.auth.Actor(r, p), "stock.settings", "setting", AllowNegativeKey, audit.OK,
				map[string]any{"allowNegative": [2]bool{before, *in.AllowNegative}})
		})
		if err != nil {
			return err
		}
		return send(w, http.StatusOK, map[string]any{"allowNegative": *in.AllowNegative})
	}))
	return nil
}
