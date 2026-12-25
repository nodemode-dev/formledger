package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	_ "time/tzdata"

	"github.com/nodemode-ai/formledger"
	"github.com/nodemode-ai/formledger/internal/app"
	"github.com/nodemode-ai/formledger/internal/auth"
	"github.com/nodemode-ai/formledger/internal/cli"
	"github.com/nodemode-ai/formledger/internal/config"
	"github.com/nodemode-ai/formledger/internal/crypt"
	"github.com/nodemode-ai/formledger/internal/nowindow"
	"github.com/nodemode-ai/formledger/internal/printout"
	"github.com/nodemode-ai/formledger/internal/server"
	"github.com/nodemode-ai/formledger/internal/snapshot"
	"github.com/nodemode-ai/formledger/internal/startup"
	"github.com/nodemode-ai/formledger/internal/store"
)

const keyExit = 3

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	cmd := "serve"
	if len(args) > 0 {
		cmd = args[0]
	}
	if len(args) > 1 && cmd == "run" && args[1] == "mcp" {
		cmd, args = "mcp", args[1:]
	}
	switch cmd {
	case "serve":
		return serve()
	case "mcp", "--mcp":
		return cli.Run(append([]string{"mcp"}, args[1:]...), os.Stdout, os.Stderr)
	case "cli":
		return cli.Run(args[1:], os.Stdout, os.Stderr)
	case "report":
		return snapshot.Main(args[1:], os.Stdout, os.Stderr)
	case "formtxt-template":
		if err := printout.TemplateCommand(args[1:], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "formledger:", err)
			return 2
		}
		return 0
	case "keygen":
		fmt.Println(crypt.Generate())
		return 0
	case "encrypt":
		return encrypt()
	case "version", "--version", "-v":
		fmt.Println(app.Version)
		return 0
	case "help", "--help", "-h":
		usage(os.Stdout)
		return 0
	default:
		fmt.Fprintf(os.Stderr, "formledger: unknown command %q\n\n", cmd)
		usage(os.Stderr)
		return 2
	}
}

func encrypt() int {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "formledger:", err)
		return 2
	}
	release, _, err := startup.Claim(cfg.DataDir, 0)
	if err != nil {
		fmt.Fprintln(os.Stderr, "formledger encrypt:", err)
		return 2
	}
	defer release()
	copyPath, err := store.Encrypt(context.Background(), cfg.DataDir, cfg.KeyFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "formledger encrypt:", err)
		return 1
	}
	if copyPath == "" {
		fmt.Println("the database was already encrypted with this key; nothing changed")
		return 0
	}
	fmt.Println("encrypted the database; start FormLedger with the same FORMLEDGER_KEY_FILE")
	fmt.Println("the old plain database was kept at:", copyPath)
	fmt.Println(store.PlainCopyNote)
	fmt.Println(crypt.LossWarning)
	return 0
}

func serve() int {
	nowindow.OpenConsole()
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg, err := config.Load()
	if err != nil {
		log.Error("config", "err", err)
		return 2
	}

	stdin := bufio.NewReader(os.Stdin)
	keys, keyErr := openKeys(cfg, stdin)
	if keyErr != nil {
		if cfg.KeyPipe {
			log.Error("key store", "err", keyErr)
			return 2
		}
		log.Warn("key store not opened; provider keys cannot be used in this run", "err", keyErr)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if cfg.Desktop() {
		go func() {
			_, _ = io.Copy(io.Discard, stdin)
			log.Info("the desktop app closed its pipe; stopping")
			stop()
		}()
	}
	if shell := startup.ShellPID(); shell > 0 {
		startup.Watch(ctx, shell, func() {
			log.Info("the desktop app's process is gone; stopping", "pid", shell)
			stop()
		})
	}

	release, replaced, err := startup.Claim(cfg.DataDir, startup.ShellPID())
	if err != nil {
		var held *startup.Busy
		if errors.As(err, &held) {
			log.Error(held.Error())
			return 2
		}
		log.Error("data directory", "err", err)
		return 1
	}
	defer release()
	if replaced > 0 {
		log.Info("an engine left running by an earlier start was stopped", "pid", replaced)
	}
	sealed, err := store.Sealed(cfg.DataDir)
	if err != nil {
		log.Error("data directory", "err", err)
		return 1
	}
	keyPath := crypt.KeyPath(cfg.KeyFile)
	if keyPath == "" && cfg.KeyHome != "" {
		path, made, err := crypt.EnsureHome(cfg.KeyHome, sealed || crypt.Encrypted(cfg.DataDir))
		if errors.Is(err, crypt.ErrKeyMissing) {
			log.Error("encryption", "err", err, "expected", path)
			log.Error("put your backed-up formledger.key at that path and start FormLedger again; no new key was made and the books were not changed")
			return keyExit
		}
		if err != nil {
			log.Error("encryption", "err", fmt.Errorf("making the desktop key: %w", err))
			return keyExit
		}
		keyPath = path
		if made {
			log.Warn("made this computer's FormLedger key", "key", path)
			log.Warn(crypt.LossWarning)
		}
		if store.HasData(cfg.DataDir) && !sealed && !crypt.Encrypted(cfg.DataDir) {
			copyPath, err := store.Encrypt(ctx, cfg.DataDir, path)
			if err != nil {
				log.Error("encryption", "err", err)
				return 1
			}
			log.Warn("encrypted the existing ledger; the old plain database was kept", "copy", copyPath)
			log.Warn(store.PlainCopyNote)
		}
	}
	if keyPath != "" && sealed && !crypt.Encrypted(cfg.DataDir) {
		k, err := crypt.ReadKey(keyPath)
		if err == nil {
			err = store.Remark(cfg.DataDir, k)
		}
		if err != nil {
			log.Error("encryption", "err", err, "key", keyPath)
			return keyExit
		}
		log.Warn("an earlier start was stopped while it encrypted these books; the key opens them, so encryption.json was written again")
		log.Warn("that start may have left a formledger-plain-copy file in the data folder. " + store.PlainCopyNote)
	}
	var key *crypt.Key
	if cfg.KeyPipe {
		key, err = androidLedgerKey(keys, cfg.DataDir)
	} else {
		key, err = crypt.Load(cfg.DataDir, keyPath, store.HasData(cfg.DataDir))
	}
	if err == nil && key == nil && sealed {
		err = crypt.ErrLocked
	}
	if errors.Is(err, crypt.ErrWrongKey) && keyPath != "" {
		log.Error("encryption", "err", err, "key", keyPath)
		log.Error("put the key these books were encrypted with at that path and start FormLedger again; the books were not changed")
		return keyExit
	}
	if err != nil {
		log.Error("encryption", "err", err)
		return keyExit
	}
	st, err := store.Open(ctx, cfg.DataDir, key)
	if err != nil {
		log.Error("storage", "err", err)
		return 1
	}
	if key != nil {
		log.Info("at-rest encryption on", "database", "xts-aes-256")
	} else {
		log.Info("at-rest encryption off: set FORMLEDGER_KEY_FILE to a key from formledger keygen (an existing ledger needs formledger encrypt first)")
	}
	defer func() {
		if err := st.Close(); err != nil {
			log.Error("storage close", "err", err)
		}
	}()

	instanceID, err := st.Bootstrap(ctx, app.Version)
	if err != nil {
		log.Error("bootstrap", "err", err)
		return 1
	}

	if !cfg.Desktop() {
		silent, err := auth.SilentOwnerOnly(ctx, st)
		if err != nil {
			log.Error("accounts", "err", err)
			return 1
		}
		if silent {
			log.Error("this data folder belongs to the desktop app and its owner has not been claimed yet; open FormLedger on the desktop, set an email and password under Account, then serve it")
			return 2
		}
	}

	srv, err := server.Build(ctx, cfg, log, st, formledger.Dist(), instanceID, keys, keyErr)
	if err != nil {
		log.Error("startup", "err", err)
		return 1
	}
	if err := srv.Run(ctx); err != nil {
		log.Error("server", "err", err)
		return 1
	}
	log.Info("stopped cleanly")
	return 0
}

func usage(w io.Writer) {
	fmt.Fprintf(w, "%s %s\n\nUsage: formledger [command]\n\nCommands:\n", app.Product, app.Version)
	fmt.Fprintln(w, "  serve                 run the server (default)")
	fmt.Fprintln(w, "  cli <command>         ledger commands against the running server (formledger cli --help)")
	fmt.Fprintln(w, "  run mcp               the MCP server on standard input and output (also: mcp, --mcp, cli mcp); --check prints one line about it")
	fmt.Fprintln(w, "  report snapshot      write a plain read-only SQLite snapshot (--out FILE, --force; server stopped)")
	fmt.Fprintln(w, "  formtxt-template      write FormLedger's FormTxt template for KIND (quote, order, invoice, purchase-order, purchase-invoice, goods-receipt, statement; --a4 for non-USD pages; --out FILE), or --all --out DIR for every kind in both sizes")
	fmt.Fprintln(w, "  keygen                print a new at-rest encryption key")
	fmt.Fprintln(w, "  encrypt               encrypt an existing plain ledger with FORMLEDGER_KEY_FILE (server stopped)")
	fmt.Fprintln(w, "  version               print the version")
	fmt.Fprintln(w, "  help                  show this help")
	fmt.Fprintln(w, "\nEnvironment:")
	for _, v := range config.Vars {
		def := v.Default
		if def == "" {
			def = "unset"
		}
		fmt.Fprintf(w, "  %s%-10s %s (default: %s)\n", config.EnvPrefix, v.Name, v.Purpose, def)
	}
}
