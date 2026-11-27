package snapshot

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/nodemode-ai/formledger/internal/app"
	"github.com/nodemode-ai/formledger/internal/money"
	"github.com/nodemode-ai/formledger/internal/store"
)

const TimeZone = "America/New_York"

var ErrExists = errors.New("snapshot: the file already exists; pass --force to replace it")

type Options struct {
	Force bool
	Now   time.Time
}

type Result struct {
	Path   string
	Tables map[string]int64
}

func Write(ctx context.Context, st *store.Store, path string, opts Options) (Result, error) {
	res := Result{Path: path, Tables: map[string]int64{}}
	abs, err := filepath.Abs(path)
	if err != nil {
		return res, err
	}
	res.Path = abs
	if same, _ := filepath.Abs(st.Path); same == abs {
		return res, errors.New("snapshot: the snapshot cannot replace the live database")
	}
	if _, err := os.Stat(abs); err == nil && !opts.Force {
		return res, ErrExists
	}
	tmp := filepath.Join(filepath.Dir(abs), "."+filepath.Base(abs)+".part"+strconv.Itoa(os.Getpid()))
	cleanup := func() {
		for _, s := range []string{"", "-journal", "-wal", "-shm"} {
			os.Remove(tmp + s)
		}
	}
	cleanup()
	defer cleanup()

	conn, err := st.R.Conn(ctx)
	if err != nil {
		return res, err
	}
	defer conn.Close()
	src, err := conn.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return res, err
	}
	defer src.Rollback()

	dst, err := sql.Open("sqlite", tmp+"?_pragma=journal_mode(DELETE)&_pragma=synchronous(FULL)")
	if err != nil {
		return res, err
	}
	defer dst.Close()
	dst.SetMaxOpenConns(1)
	if _, err := dst.ExecContext(ctx, schemaSQL); err != nil {
		return res, fmt.Errorf("snapshot schema: %w", err)
	}
	out, err := dst.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer out.Rollback()

	if err := writeMeta(ctx, src, out, opts.Now); err != nil {
		return res, err
	}
	for _, c := range copies {
		n, err := copyRows(ctx, src, out, c)
		if err != nil {
			return res, fmt.Errorf("snapshot %s: %w", c.table, err)
		}
		res.Tables[c.table] = n
	}
	if err := writeCurrencies(ctx, out); err != nil {
		return res, err
	}
	for table, cols := range majorColumns {
		for _, col := range cols {
			q := fmt.Sprintf(`UPDATE %s SET %s = %s_minor * 1.0 / (SELECT scale FROM currencies WHERE code = %s.currency) WHERE %s_minor IS NOT NULL`, table, col, col, table, col)
			if _, err := out.ExecContext(ctx, q); err != nil {
				return res, fmt.Errorf("snapshot %s.%s: %w", table, col, err)
			}
		}
	}
	for table, col := range quantityColumns {
		if _, err := out.ExecContext(ctx, fmt.Sprintf(`UPDATE %s SET %s = %s_milli / 1000.0`, table, col, col)); err != nil {
			return res, err
		}
	}
	for _, t := range []string{"meta", "currencies"} {
		var n int64
		if err := out.QueryRowContext(ctx, "SELECT count(*) FROM "+t).Scan(&n); err != nil {
			return res, err
		}
		res.Tables[t] = n
	}
	if err := out.Commit(); err != nil {
		return res, err
	}
	if err := src.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
		return res, err
	}
	for _, q := range []string{"PRAGMA user_version = " + strconv.Itoa(SchemaVersion), "ANALYZE", "VACUUM", "PRAGMA journal_mode = DELETE"} {
		if _, err := dst.ExecContext(ctx, q); err != nil {
			return res, fmt.Errorf("snapshot %s: %w", q, err)
		}
	}
	if err := dst.Close(); err != nil {
		return res, err
	}
	if err := os.Chmod(tmp, 0o600); err != nil {
		return res, err
	}
	if !opts.Force {
		if _, err := os.Stat(abs); err == nil {
			return res, ErrExists
		}
	}
	if err := os.Rename(tmp, abs); err != nil {
		return res, err
	}
	return res, nil
}

func writeMeta(ctx context.Context, src *sql.Tx, out *sql.Tx, now time.Time) error {
	if now.IsZero() {
		now = time.Now()
	}
	loc, err := time.LoadLocation(TimeZone)
	if err != nil {
		loc = time.Local
	}
	local := now.In(loc)
	company := "FormLedger"
	var v string
	if err := src.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = 'instance.name'`).Scan(&v); err == nil && strings.TrimSpace(v) != "" {
		company = v
	} else if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	base := ""
	if err := src.QueryRowContext(ctx, `SELECT currency FROM accounts GROUP BY currency ORDER BY count(*) DESC, currency LIMIT 1`).Scan(&base); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	var ledgerVersion int
	if err := src.QueryRowContext(ctx, `SELECT COALESCE(MAX(version), 0) FROM schema_migrations`).Scan(&ledgerVersion); err != nil {
		ledgerVersion = store.LatestMigration()
	}
	rows := [][2]string{
		{"schema_version", strconv.Itoa(SchemaVersion)},
		{"app_name", app.Product},
		{"app_version", app.Version},
		{"ledger_schema", strconv.Itoa(ledgerVersion)},
		{"company_name", company},
		{"base_currency", base},
		{"time_zone", loc.String()},
		{"created_at", local.Format("2006-01-02 15:04:05 MST")},
		{"created_at_iso", local.Format(time.RFC3339)},
		{"created_at_utc", now.UTC().Format(time.RFC3339)},
		{"money_rule", "*_minor columns are exact integers in minor units; the matching column without _minor is minor / currencies.scale"},
	}
	for _, r := range rows {
		if _, err := out.ExecContext(ctx, `INSERT INTO meta (key, value) VALUES (?, ?)`, r[0], r[1]); err != nil {
			return err
		}
	}
	return nil
}

func writeCurrencies(ctx context.Context, out *sql.Tx) error {
	rows, err := out.QueryContext(ctx, `
SELECT currency FROM accounts UNION SELECT currency FROM items UNION SELECT currency FROM parties
UNION SELECT currency FROM ledger_lines UNION SELECT currency FROM documents UNION SELECT currency FROM payments
UNION SELECT value FROM meta WHERE key = 'base_currency' AND value <> ''`)
	if err != nil {
		return err
	}
	var codes []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			rows.Close()
			return err
		}
		codes = append(codes, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, c := range codes {
		exp, ok := money.Exponent(c)
		if !ok {
			return fmt.Errorf("snapshot: unknown currency %q", c)
		}
		scale := int64(1)
		for range exp {
			scale *= 10
		}
		if _, err := out.ExecContext(ctx, `INSERT INTO currencies (code, exponent, scale) VALUES (?, ?, ?)`, c, exp, scale); err != nil {
			return err
		}
	}
	return nil
}

func copyRows(ctx context.Context, src *sql.Tx, out *sql.Tx, c copySpec) (int64, error) {
	rows, err := src.QueryContext(ctx, c.query)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return 0, err
	}
	want := strings.Count(c.columns, ",") + 1
	if len(cols) != want {
		return 0, fmt.Errorf("query gives %d columns, table takes %d", len(cols), want)
	}
	ins, err := out.PrepareContext(ctx, fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", c.table, c.columns, strings.TrimSuffix(strings.Repeat("?, ", want), ", ")))
	if err != nil {
		return 0, err
	}
	defer ins.Close()
	vals := make([]any, want)
	ptrs := make([]any, want)
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	var n int64
	for rows.Next() {
		if err := rows.Scan(ptrs...); err != nil {
			return n, err
		}
		if _, err := ins.ExecContext(ctx, vals...); err != nil {
			return n, err
		}
		n++
	}
	return n, rows.Err()
}
