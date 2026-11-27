package snapshot

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"sort"
	"time"

	"github.com/nodemode-ai/formledger/internal/config"
	"github.com/nodemode-ai/formledger/internal/crypt"
	"github.com/nodemode-ai/formledger/internal/startup"
	"github.com/nodemode-ai/formledger/internal/store"
)

func Main(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] != "snapshot" {
		fmt.Fprintln(stderr, "usage: formledger report snapshot [--out FILE] [--force]")
		if len(args) == 0 {
			return 2
		}
		if args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
			return 0
		}
		return 2
	}
	fs := flag.NewFlagSet("report snapshot", flag.ContinueOnError)
	fs.SetOutput(stderr)
	out := fs.String("out", "", "file to write (default: formledger-snapshot-YYYY-MM-DD.sqlite in the current folder)")
	force := fs.Bool("force", false, "replace the file if it exists")
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(stderr, "formledger: config:", err)
		return 2
	}
	if !store.HasData(cfg.DataDir) {
		fmt.Fprintf(stderr, "formledger: no ledger in %s\n", cfg.DataDir)
		return 1
	}
	release, _, err := startup.Claim(cfg.DataDir, 0)
	if err != nil {
		var held *startup.Busy
		if errors.As(err, &held) {
			fmt.Fprintln(stderr, "formledger:", held.Error(), "Stop it, then write the snapshot.")
			return 2
		}
		fmt.Fprintln(stderr, "formledger: data directory:", err)
		return 1
	}
	defer release()
	ctx := context.Background()
	key, err := crypt.Load(cfg.DataDir, crypt.KeyPath(cfg.KeyFile), true)
	if err != nil {
		fmt.Fprintln(stderr, "formledger: encryption:", err)
		return 2
	}
	st, err := store.Open(ctx, cfg.DataDir, key)
	if err != nil {
		fmt.Fprintln(stderr, "formledger: storage:", err)
		return 1
	}
	defer st.Close()
	now := time.Now()
	path := *out
	if path == "" {
		path = "formledger-snapshot-" + localDate(now) + ".sqlite"
	}
	res, err := Write(ctx, st, path, Options{Force: *force, Now: now})
	if err != nil {
		fmt.Fprintln(stderr, "formledger:", err)
		if errors.Is(err, ErrExists) {
			return 2
		}
		return 1
	}
	names := make([]string, 0, len(res.Tables))
	for k := range res.Tables {
		names = append(names, k)
	}
	sort.Strings(names)
	fmt.Fprintf(stdout, "wrote %s (schema %d)\n", res.Path, SchemaVersion)
	for _, k := range names {
		fmt.Fprintf(stdout, "  %-16s %d rows\n", k, res.Tables[k])
	}
	return 0
}

func localDate(t time.Time) string {
	loc, err := time.LoadLocation(TimeZone)
	if err != nil {
		loc = time.Local
	}
	return t.In(loc).Format("2006-01-02")
}
