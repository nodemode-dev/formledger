package settingsapi

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/nodemode-ai/formledger/internal/app"
	"github.com/nodemode-ai/formledger/internal/audit"
	"github.com/nodemode-ai/formledger/internal/auth"
	"github.com/nodemode-ai/formledger/internal/coa"
	"github.com/nodemode-ai/formledger/internal/httpx"
	"github.com/nodemode-ai/formledger/internal/money"
	"github.com/nodemode-ai/formledger/internal/policy"
	"github.com/nodemode-ai/formledger/internal/settings"
	"github.com/nodemode-ai/formledger/internal/store"
)

const (
	companyKey = "instance.name"
	grniKey    = "purchasing.grni_account"
	maxName    = 80
)

var accountType = map[string]string{
	"sales.income_account":     coa.Income,
	"purchase.expense_account": coa.Expense,
	grniKey:                    coa.Liability,
}

type module struct {
	st   *store.Store
	auth *auth.Service
	coa  *coa.Service
}

func Module(st *store.Store, a *auth.Service) app.Module {
	return &module{st: st, auth: a, coa: coa.New(st)}
}

func (*module) ID() string { return "settings" }

func (m *module) Mount(r *httpx.Router, _ *app.Deps) error {
	r.HandleFunc("GET /api/settings", m.auth.Require(policy.ReportsRead, func(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
		return m.answer(w, r)
	}))
	r.HandleFunc("PATCH /api/settings", m.auth.Require(policy.SettingsManage, m.change))
	return nil
}

func open(key string) bool { return key == companyKey || accountType[key] != "" }

func keys() []string {
	out := []string{companyKey}
	for k := range accountType {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func read(ctx context.Context, q store.Querier, key string) (string, error) {
	var v string
	err := q.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, key).Scan(&v)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	if v = strings.TrimSpace(v); v == "" {
		v = settings.Default(key)
	}
	return v, nil
}

func (m *module) answer(w http.ResponseWriter, r *http.Request) error {
	now, usual := map[string]string{}, map[string]string{}
	for _, k := range keys() {
		v, err := read(r.Context(), m.st.R, k)
		if err != nil {
			return err
		}
		now[k], usual[k] = v, settings.Default(k)
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"settings": now, "defaults": usual})
	return nil
}

func refuse(code, message string) *httpx.APIError {
	return httpx.Fail(http.StatusUnprocessableEntity, code, message)
}

func cleanName(v string) (string, error) {
	v = strings.Join(strings.Fields(v), " ")
	if utf8.RuneCountInString(v) > maxName || strings.IndexFunc(v, unicode.IsControl) >= 0 {
		return "", refuse("bad_name", fmt.Sprintf("the company name is one line of at most %d characters", maxName))
	}
	return v, nil
}

func (m *module) checkAccount(ctx context.Context, tx *sql.Tx, key, code string) error {
	a, err := m.coa.Resolve(ctx, tx, code)
	if err != nil {
		return err
	}
	if a.Type != accountType[key] || a.IsGroup || !a.Active {
		return refuse("bad_account", fmt.Sprintf("%s needs an active account of type %s that is not a group; %s %s is not one", key, accountType[key], a.Code, a.Name))
	}
	return nil
}

func checkCleared(ctx context.Context, tx *sql.Tx, code string) error {
	var left int64
	var currency string
	err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(l.credit - l.debit), 0), a.currency FROM accounts a
		JOIN journal_lines l ON l.account_id = a.id JOIN journal_entries e ON e.id = l.entry_id
		WHERE a.code = ? AND e.status IN ('posted', 'cancelled') GROUP BY a.id`, code).Scan(&left, &currency)
	if errors.Is(err, sql.ErrNoRows) || err == nil && left == 0 {
		return nil
	}
	if err != nil {
		return err
	}
	return httpx.Fail(http.StatusConflict, "grni_in_use", fmt.Sprintf(
		"account %s still holds %s %s for goods received and not invoiced yet; post those purchase invoices first, or the amount would stay there for good", code, money.Format(left, currency), currency))
}

func (m *module) change(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	var in map[string]string
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if len(in) == 0 {
		return refuse("empty_patch", "give at least one setting: "+strings.Join(keys(), ", "))
	}
	ctx := r.Context()
	if err := m.st.Tx(ctx, func(tx *sql.Tx) error {
		detail := map[string]any{}
		for key, v := range in {
			if !open(key) {
				return refuse("unknown_setting", key+" is not one of "+strings.Join(keys(), ", "))
			}
			before, err := read(ctx, tx, key)
			if err != nil {
				return err
			}
			if v, err = cleanName(v); err != nil {
				return err
			}
			after := v
			if after == "" {
				after = settings.Default(key)
			}
			if after == before {
				continue
			}
			if accountType[key] != "" {
				if err := m.checkAccount(ctx, tx, key, after); err != nil {
					return err
				}
			}
			if key == grniKey {
				if err := checkCleared(ctx, tx, before); err != nil {
					return err
				}
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
				ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`, key, v, store.NowMS()); err != nil {
				return err
			}
			detail[key] = [2]string{before, after}
		}
		if len(detail) == 0 {
			return nil
		}
		return m.auth.Record(r, tx, m.auth.Actor(r, p), "settings.update", "setting", "company", audit.OK, detail)
	}); err != nil {
		return err
	}
	return m.answer(w, r)
}
