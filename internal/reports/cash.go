package reports

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"github.com/nodemode-ai/formledger/internal/audit"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/policy"
	"github.com/nodemode-ai/formledger/internal/store"
)

const (
	CashKey     = "cash.accounts"
	CashFlagged = "flagged"
	CashNamed   = "named"
	CashAuto    = "auto"
)

var cashRules = []string{CashAuto, CashFlagged, CashNamed}

type cashAccount struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Currency string `json:"currency"`
	Balance  int64  `json:"balance"`
}

type cashFigure struct {
	Preference string        `json:"preference"`
	Rule       string        `json:"rule"`
	Total      *int64        `json:"total,omitempty"`
	Totals     []cashTotal   `json:"totals"`
	Accounts   []cashAccount `json:"accounts"`
	by         perCurrency
}

type cashTotal struct {
	Currency string `json:"currency"`
	Total    int64  `json:"total"`
}

func cashPreference(ctx context.Context, q store.Querier) (string, error) {
	var v string
	err := q.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, CashKey).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return CashAuto, nil
	}
	if err != nil {
		return "", err
	}
	for _, r := range cashRules {
		if v == r {
			return v, nil
		}
	}
	return CashAuto, nil
}

func namedCash(b balanceRow) bool {
	n := strings.ToLower(b.Name)
	return b.Type == "asset" && !b.IsGroup && (strings.Contains(n, "cash") || strings.Contains(n, "bank"))
}

func cashOf(pref string, rows []balanceRow) cashFigure {
	rule := pref
	if rule == CashAuto {
		rule = CashNamed
		for _, b := range rows {
			if b.IsCash {
				rule = CashFlagged
				break
			}
		}
	}
	out := cashFigure{Preference: pref, Rule: rule, Totals: []cashTotal{}, Accounts: []cashAccount{}, by: perCurrency{}}
	for _, b := range rows {
		if rule == CashFlagged && !b.IsCash || rule == CashNamed && !namedCash(b) {
			continue
		}
		if b.Balance != 0 {
			out.by[b.Currency] += b.Balance
		}
		out.Accounts = append(out.Accounts, cashAccount{b.Code, b.Name, b.Currency, b.Balance})
	}
	var one int64
	for _, c := range currencies(out.by) {
		one = out.by[c]
		out.Totals = append(out.Totals, cashTotal{c, one})
	}
	if len(out.Totals) < 2 {
		out.Total = &one
	}
	return out
}

func (m module) mountCash(rt *httpx.Router, st *store.Store) {
	rt.HandleFunc("GET /api/reports/cash-rule", m.auth.Require(policy.ReportsRead, func(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
		v, err := cashPreference(r.Context(), st.R)
		if err != nil {
			return err
		}
		w.Header().Set("Cache-Control", "no-store")
		httpx.JSON(w, http.StatusOK, map[string]any{"preference": v, "options": cashRules})
		return nil
	}))
	rt.HandleFunc("PUT /api/reports/cash-rule", m.auth.Require(policy.SettingsManage, func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in struct {
			Preference string `json:"preference"`
		}
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		ok := false
		for _, x := range cashRules {
			ok = ok || x == in.Preference
		}
		if !ok {
			return httpx.Fail(http.StatusUnprocessableEntity, "bad_preference", "preference must be one of auto, flagged, named")
		}
		err := st.Tx(r.Context(), func(tx *sql.Tx) error {
			before, err := cashPreference(r.Context(), tx)
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(r.Context(), `INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
				ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`, CashKey, in.Preference, store.NowMS()); err != nil {
				return err
			}
			return m.auth.Record(r, tx, m.auth.Actor(r, p), "settings.update", "setting", CashKey, audit.OK,
				map[string]any{CashKey: [2]string{before, in.Preference}})
		})
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, map[string]any{"preference": in.Preference, "options": cashRules})
		return nil
	}))
}
