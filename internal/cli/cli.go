package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/nodemode-ai/formledger/internal/export"
	"github.com/nodemode-ai/formledger/internal/printout"
)

type env struct {
	out, errw io.Writer
	table     bool
	tokenFile string
	client    *Client
}

type verb struct {
	name, args, help string
	run              func(e *env, args []string) error
}

type group struct {
	name, help string
	verbs      []verb
}

func groups() []group {
	return []group{
		{"accounts", "the chart of accounts", accountVerbs()},
		{"customers", "customers and their receivable accounts", customerVerbs()},
		{"suppliers", "suppliers and their payable accounts", supplierVerbs()},
		{"items", "items for sale", itemVerbs()}, {"tax", "tax rates in basis points", taxVerbs()},
		{"year", "fiscal years", yearVerbs()},
		{"period", "periods and their locks", periodVerbs()},
		{"journal", "journal drafts and entries", journalVerbs()},
		{"post", "post a draft entry", []verb{postVerb()}},
		{"cancel", "cancel a posted entry with a reversal", []verb{cancelVerb()}},
		{"sales", "sales document drafts: quotes, orders, invoices", append(salesVerbs(), salesFlowVerbs()...)},
		{"invoice", "sales invoices: make from an order, post, cancel, show", invoiceVerbs()},
		{"purchase", "purchase document drafts: orders, receipts, invoices", append(purchaseVerbs(), purchaseFlowVerbs()...)},
		{"receipt", "goods receipts: post into stock and the ledger, cancel", receiptVerbs()},
		{"bill", "purchase invoices: make from a purchase order, post, cancel, show", billVerbs()},
		{"payment", "payments received and their allocation to invoices", paymentVerbs()},
		{"pay", "payments made to suppliers and their allocation to purchase invoices", payVerbs()},
		{"receivables", "customer balances, statements, ageing and the tie to the ledger", receivablesVerbs()},
		{"payables", "supplier balances, statements, ageing and the tie to the ledger", payablesVerbs()},
		{"delivery", "delivery notes: stock out of a warehouse against a confirmed sales order", deliveryVerbs()},
		{"stock", "warehouses, item stock settings, balances, the stock ledger, valuation and its tie to the ledger", stockVerbs()},
		{"report", "trial balance and general ledger", reportVerbs()},
		{"export", "any list or report as CSV, the same bytes as GET /api/export/NAME.csv", []verb{{"export", export.Usage, "write one export to standard output or --out FILE", func(e *env, a []string) error { return export.Command(a, e.out) }}}},
		{"print", "a quote, order or invoice as a PDF, the same bytes as GET /api/print/KIND/NUMBER.pdf", []verb{{"print", printout.Usage, "write one PDF to standard output or --out FILE", func(e *env, a []string) error { return printout.Command(a, e.out) }}}},
		{"statement", "profit and loss and the balance sheet", statementVerbs()},
		{"settings", "the company name on printed pages and the usual accounts", settingsVerbs()},
		{"whoami", "the user and role behind the app token", []verb{whoamiVerb()}},
		{"token", "how to make an app token", []verb{tokenVerb()}},
		{"mcp", "an MCP server on standard input and output for Claude Code, Codex, Cursor and other agents", []verb{mcpVerb()}},
	}
}

func Run(args []string, out, errw io.Writer) int {
	return (&env{out: out, errw: errw}).run(args)
}

func (e *env) run(args []string) int {
	out, errw := e.out, e.errw
	if len(args) == 0 || isHelp(args[0]) || args[0] == "help" {
		usage(out)
		return 0
	}
	for _, g := range groups() {
		if g.name != args[0] {
			continue
		}
		rest := args[1:]
		if len(g.verbs) == 1 && (g.verbs[0].name == "" || g.verbs[0].name == g.name) {
			return e.exec(g.name, g.verbs[0], rest)
		}
		if len(rest) == 0 || isHelp(rest[0]) || rest[0] == "help" {
			groupUsage(out, g)
			return 0
		}
		for _, v := range g.verbs {
			if v.name == rest[0] {
				return e.exec(g.name+" "+v.name, v, rest[1:])
			}
		}
		fmt.Fprintf(errw, "formledger cli %s: unknown command %q\n\n", g.name, rest[0])
		groupUsage(errw, g)
		return 2
	}
	fmt.Fprintf(errw, "formledger cli: unknown command %q\n\n", args[0])
	usage(errw)
	return 2
}

func (e *env) exec(full string, v verb, args []string) int {
	for _, a := range args {
		if isHelp(a) {
			verbUsage(e.out, full, v)
			return 0
		}
	}
	if err := v.run(e, args); err != nil {
		var bad *usageError
		switch {
		case errors.As(err, &bad):
			fmt.Fprintf(e.errw, "formledger cli %s: %s\n", full, bad.msg)
			verbUsage(e.errw, full, v)
			return 2
		case isUserError(err):
			fmt.Fprintf(e.errw, "formledger: %s\n", err)
		default:
			fmt.Fprintf(e.errw, "formledger: %v\n", err)
		}
		return 1
	}
	return 0
}

type usageError struct{ msg string }

func (u *usageError) Error() string { return u.msg }

func badUsage(format string, a ...any) error { return &usageError{fmt.Sprintf(format, a...)} }

func isHelp(s string) bool { return s == "-h" || s == "--help" || s == "-help" }

func (e *env) flags(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.BoolVar(&e.table, "table", false, "print a table instead of JSON")
	fs.StringVar(&e.tokenFile, "token-file", "", "read the app token from this file")
	return fs
}

func (e *env) parse(fs *flag.FlagSet, args []string, min, max int) ([]string, error) {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if !strings.HasPrefix(a, "-") || a == "-" {
			pos = append(pos, a)
			continue
		}
		flags = append(flags, a)
		name := strings.TrimLeft(a, "-")
		if strings.Contains(name, "=") {
			continue
		}
		f := fs.Lookup(name)
		if f == nil {
			continue
		}
		if b, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && b.IsBoolFlag() {
			continue
		}
		if i+1 < len(args) {
			i++
			flags = append(flags, args[i])
		}
	}
	if err := fs.Parse(flags); err != nil {
		return nil, badUsage("%v", err)
	}
	if len(pos) < min || (max >= 0 && len(pos) > max) {
		return nil, badUsage("wrong number of arguments")
	}
	return pos, nil
}

func (e *env) api() (*Client, error) {
	if e.client != nil {
		return e.client, nil
	}
	c, err := NewClient(e.tokenFile)
	if err != nil {
		return nil, err
	}
	e.client = c
	return c, nil
}

func (e *env) show(raw json.RawMessage, table func() error) error {
	if e.table && table != nil {
		return table()
	}
	return printJSON(e.out, raw)
}

func usage(w io.Writer) {
	fmt.Fprintln(w, "Usage: formledger cli <command> [arguments] [--table] [--token-file FILE]")
	fmt.Fprintln(w, "\nThe command line is a client of the running FormLedger server; it never opens the database.")
	fmt.Fprintln(w, "\nCommands:")
	for _, g := range groups() {
		fmt.Fprintf(w, "  %-10s %s\n", g.name, g.help)
	}
	fmt.Fprintln(w, "\nEnvironment:")
	fmt.Fprintf(w, "  %-18s server address (default: %s)\n", URLEnv, DefaultURL)
	fmt.Fprintf(w, "  %-18s app token, fl_... (or --token-file)\n", TokenEnv)
	fmt.Fprintln(w, "\nEvery command prints JSON on stdout, or a table with --table. Run formledger cli <command> --help for more.")
}

func groupUsage(w io.Writer, g group) {
	fmt.Fprintf(w, "Usage: formledger cli %s <command>\n\n%s.\n\nCommands:\n", g.name, upperFirst(g.help))
	for _, v := range g.verbs {
		fmt.Fprintf(w, "  %-12s %-36s %s\n", v.name, v.args, v.help)
	}
}

func verbUsage(w io.Writer, full string, v verb) {
	fmt.Fprintf(w, "Usage: formledger cli %s %s\n\n%s\n\nCommon flags: --table, --token-file FILE\n", full, v.args, upperFirst(v.help))
}

func upperFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
