package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/nodemode-ai/formledger/internal/app"
	"github.com/nodemode-ai/formledger/internal/export"
	"github.com/nodemode-ai/formledger/internal/printout"
)

const (
	mcpProtocol = "2025-06-18"
	mcpTextCap  = 24000
	AgentEnv    = "FORMLEDGER_AGENT"
)

const mcpInstructions = `FormLedger is a local-first business ledger: selling, buying, stock, the general ledger and reports. This server is a client of the running FormLedger server with your app token (FORMLEDGER_TOKEN); it never opens the database.

Two ways in, same rules:
- Headless, over the books: ledger_routes lists every engine route; ledger_get reads one; ledger_call writes; ledger_cli runs any "formledger cli" command (accounts, customers, sales, invoice, payment, purchase, bill, pay, receipt, delivery, stock, report, statement, receivables, payables). Money is whole minor units plus a currency code; never send a float.
- The open window: app_commands lists every command of the FormLedger window (menus, buttons, pages, Preferences) with typed arguments; app_command describes one; app_run runs it in the window. view.open moves the window to any page or document, view.current says what is on screen.

Posting, cancelling, allocating, amending, confirming, deleting, period locks, invitations and the app lock wait for the owner to say yes in the FormLedger window (Deny, Allow once, Always allow for this agent). Without an open window they are refused, so ask the person to open FormLedger. Sign-in, passwords, tokens, terminals and claiming the books are never reachable from here.

Every change shows live in the open window. Results are compact: lists longer than the limit are cut and their full length is reported; pass limit (up to 500), a filter or a cursor for more. Anything slower than the wait (default 15 s) answers a job id; poll it with job_status.`

type mcpTool struct {
	Name        string         `json:"name"`
	Title       string         `json:"title,omitempty"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
	Annotations map[string]any `json:"annotations,omitempty"`
}

func obj(props map[string]any, required ...string) map[string]any {
	s := map[string]any{"type": "object", "properties": props, "additionalProperties": false}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}

func prop(kind, desc string) map[string]any { return map[string]any{"type": kind, "description": desc} }

func hints(read, destructive bool) map[string]any {
	return map[string]any{"readOnlyHint": read, "destructiveHint": destructive, "openWorldHint": false}
}

var (
	limitProp = prop("integer", "Cut lists to this many rows (default 50, at most 500); the full length is reported.")
	waitProp  = prop("number", "Seconds to wait before answering a job id instead (default 15, at most 60).")
	queryProp = map[string]any{"type": "object", "description": "Query parameters, for example {\"status\":\"draft\",\"from\":\"2026-01-01\"}.", "additionalProperties": map[string]any{"type": "string"}}
)

func mcpTools() []mcpTool {
	return []mcpTool{
		{Name: "ledger_overview", Title: "Who and what", Description: "The user and role behind the token, whether it is read-only, how many FormLedger windows are open and how many window commands they offer.", InputSchema: obj(map[string]any{}), Annotations: hints(true, false)},
		{Name: "ledger_routes", Title: "Engine routes", Description: "Every engine route an agent may call, with the approval class of those that wait for the owner (post, cancel, delete, allocate, amend, confirm, lock, invite, app lock).", InputSchema: obj(map[string]any{"text": prop("string", "Only routes containing this text, for example 'sales' or 'payments'.")}), Annotations: hints(true, false)},
		{Name: "ledger_get", Title: "Read the books", Description: "GET one engine route, for example /api/sales/docs with query {\"kind\":\"invoice\",\"status\":\"posted\"}, /api/reports/trial-balance or /api/customers/{id}. Compact JSON.", InputSchema: obj(map[string]any{"path": prop("string", "An /api/ path from ledger_routes, with ids filled in."), "query": queryProp, "limit": limitProp}, "path"), Annotations: hints(true, false)},
		{Name: "ledger_call", Title: "Change the books", Description: "POST, PATCH, PUT or DELETE one engine route with a JSON body. Drafts and master data change at once; posting, cancelling, allocating, amending, confirming, deleting, period locks and invitations wait for the owner's yes in the window. Answers the result, or a job id while it waits.", InputSchema: obj(map[string]any{"method": map[string]any{"type": "string", "enum": []string{"POST", "PATCH", "PUT", "DELETE"}}, "path": prop("string", "An /api/ path from ledger_routes."), "query": queryProp, "body": map[string]any{"type": "object", "description": "The JSON body. Money is integer minor units."}, "limit": limitProp, "wait": waitProp}, "method", "path"), Annotations: hints(false, true)},
		{Name: "ledger_cli", Title: "Run a cli command", Description: "Run one 'formledger cli' command, for example [\"sales\",\"list\",\"--kind\",\"invoice\"], [\"report\",\"trial-balance\"] or [\"invoice\",\"post\",\"SINV-0001\"]. [\"help\"] or [GROUP,\"help\"] lists them. Writes go through the same approval as ledger_call. When the owner has not answered within 50 seconds it names a job id: poll that with job_status and do not run the command again.", InputSchema: obj(map[string]any{"args": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "The words after 'formledger cli'."}}, "args"), Annotations: hints(false, true)},
		{Name: "ledger_export", Title: "Export CSV to a file", Description: "Write one export (any list or report) as CSV to a file on this computer, the same bytes as File, Export CSV. Names: " + strings.Join(export.Names(), ", ") + ".", InputSchema: obj(map[string]any{"name": prop("string", "The export name."), "out": prop("string", "Absolute path of the CSV file to write."), "query": queryProp}, "name", "out"), Annotations: hints(false, false)},
		{Name: "ledger_print", Title: "Print a document to PDF", Description: "Write a quote, order, invoice, purchase document or statement as a PDF file on this computer, the same as the Print button.", InputSchema: obj(map[string]any{"kind": prop("string", "Document kind, for example invoice, quote, order, purchase-order, purchase-invoice, goods-receipt, or statement."), "number": prop("string", "The document number (or the customer for a statement)."), "out": prop("string", "Absolute path of the PDF file to write.")}, "kind", "number", "out"), Annotations: hints(false, false)},
		{Name: "app_commands", Title: "Window commands", Description: "List the FormLedger window's commands: every menu item, button, page action and Preference, with argument names and approval class. Needs the window open.", InputSchema: obj(map[string]any{"text": prop("string", "Words that must all appear in the id, label or group."), "group": prop("string", "Only this group, for example Navigation, Sales, Payments, Preferences.")}), Annotations: hints(true, false)},
		{Name: "app_command", Title: "Describe a window command", Description: "One window command with its typed arguments (type, required, enum, min, max).", InputSchema: obj(map[string]any{"id": prop("string", "The command id from app_commands.")}, "id"), Annotations: hints(true, false)},
		{Name: "app_run", Title: "Run a window command", Description: "Run one command in the open FormLedger window, as if the person clicked it, and answer its compact result. Approval-class commands wait for the owner's yes.", InputSchema: obj(map[string]any{"id": prop("string", "The command id."), "params": map[string]any{"type": "object", "description": "The command's arguments."}, "wait": waitProp}, "id"), Annotations: hints(false, true)},
		{Name: "job_status", Title: "Poll a job", Description: "The state of a job id answered by ledger_call, ledger_get, ledger_cli or app_run: running, waiting_consent, done (with result), failed or denied.", InputSchema: obj(map[string]any{"job": prop("string", "The job id."), "wait": waitProp}, "job"), Annotations: hints(true, false)},
	}
}

type rpcIn struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type mcpServer struct {
	tokenFile string
	agent     string
	mu        sync.Mutex
	out       io.Writer
	client    *Client
}

func mcpVerb() verb {
	return verb{"mcp", "", "serve MCP on standard input and output; add it to Claude Code with: claude mcp add formledger -e FORMLEDGER_TOKEN=... -- /path/to/formledger run mcp (--check prints its name, version and tool count)", func(e *env, args []string) error {
		if len(args) > 0 && args[0] == "--check" {
			return json.NewEncoder(e.out).Encode(struct {
				App        string   `json:"app"`
				Version    string   `json:"version"`
				Tools      int      `json:"tools"`
				Transports []string `json:"transports"`
			}{"formledger", app.Version, len(mcpTools()), []string{"stdio"}})
		}
		if _, err := e.parse(e.flags("mcp"), args, 0, 0); err != nil {
			return err
		}
		agent := strings.TrimSpace(os.Getenv(AgentEnv))
		if agent == "" {
			agent = "MCP agent"
		}
		s := &mcpServer{tokenFile: e.tokenFile, agent: agent, out: e.out}
		return s.serve(os.Stdin)
	}}
}

func (s *mcpServer) serve(in io.Reader) error {
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 0, 1<<16), 16<<20)
	var wg sync.WaitGroup
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		var msg rpcIn
		if err := json.Unmarshal(line, &msg); err != nil {
			s.send(map[string]any{"jsonrpc": "2.0", "id": nil, "error": map[string]any{"code": -32700, "message": "parse error"}})
			continue
		}
		if len(msg.ID) == 0 {
			continue
		}
		wg.Add(1)
		go func(m rpcIn) {
			defer wg.Done()
			s.handle(m)
		}(msg)
	}
	wg.Wait()
	return sc.Err()
}

func (s *mcpServer) send(v any) {
	b, _ := json.Marshal(v)
	s.mu.Lock()
	defer s.mu.Unlock()
	_, _ = s.out.Write(append(b, '\n'))
}

func (s *mcpServer) handle(m rpcIn) {
	reply := func(result any) { s.send(map[string]any{"jsonrpc": "2.0", "id": m.ID, "result": result}) }
	switch m.Method {
	case "initialize":
		go s.announce()
		var p struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(m.Params, &p)
		version := mcpProtocol
		if p.ProtocolVersion != "" {
			version = p.ProtocolVersion
		}
		reply(map[string]any{"protocolVersion": version, "capabilities": map[string]any{"tools": map[string]any{"listChanged": false}},
			"serverInfo": map[string]any{"name": "formledger", "title": "FormLedger", "version": app.Version}, "instructions": mcpInstructions})
	case "ping":
		reply(map[string]any{})
	case "tools/list":
		reply(map[string]any{"tools": mcpTools()})
	case "resources/list":
		reply(map[string]any{"resources": []any{}})
	case "prompts/list":
		reply(map[string]any{"prompts": []any{}})
	case "tools/call":
		var p struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			s.send(map[string]any{"jsonrpc": "2.0", "id": m.ID, "error": map[string]any{"code": -32602, "message": "bad params"}})
			return
		}
		text, err := s.tool(p.Name, p.Arguments)
		if err != nil {
			reply(map[string]any{"content": []any{map[string]any{"type": "text", "text": err.Error()}}, "isError": true})
			return
		}
		reply(map[string]any{"content": []any{map[string]any{"type": "text", "text": capText(text)}}})
	default:
		s.send(map[string]any{"jsonrpc": "2.0", "id": m.ID, "error": map[string]any{"code": -32601, "message": "method not found: " + m.Method}})
	}
}

func capText(s string) string {
	if len(s) <= mcpTextCap {
		return s
	}
	return s[:mcpTextCap] + fmt.Sprintf("\n[cut at %d of %d characters; narrow the request or lower the limit]", mcpTextCap, len(s))
}

func (s *mcpServer) api() (*Client, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.client != nil {
		return s.client, nil
	}
	c, err := NewClient(s.tokenFile)
	if err != nil {
		return nil, err
	}
	c.Agent, c.Wait = s.agent, mcpWait
	s.client = c
	return c, nil
}

func (s *mcpServer) announce() {
	if c, err := s.api(); err == nil {
		_, _ = c.direct(http.MethodGet, "/api/agent", nil, nil)
	}
}

func sArg(a map[string]any, k string) string {
	v, _ := a[k].(string)
	return strings.TrimSpace(v)
}

func queryArg(a map[string]any) url.Values {
	q := url.Values{}
	if m, ok := a["query"].(map[string]any); ok {
		for k, v := range m {
			q.Set(k, fmt.Sprint(v))
		}
	}
	return q
}

func waitQuery(a map[string]any) url.Values {
	q := url.Values{}
	if w, ok := a["wait"].(float64); ok && w > 0 {
		q.Set("wait", fmt.Sprint(w))
	}
	return q
}

func (s *mcpServer) tool(name string, a map[string]any) (string, error) {
	if a == nil {
		a = map[string]any{}
	}
	c, err := s.api()
	if err != nil {
		return "", err
	}
	raw := func(r json.RawMessage, err error) (string, error) {
		if err != nil {
			return "", err
		}
		return string(r), nil
	}
	switch name {
	case "ledger_overview":
		return raw(c.direct(http.MethodGet, "/api/agent", nil, nil))
	case "ledger_routes":
		q := url.Values{}
		if t := sArg(a, "text"); t != "" {
			q.Set("text", t)
		}
		return raw(c.direct(http.MethodGet, "/api/agent/routes", q, nil))
	case "ledger_get", "ledger_call":
		method := http.MethodGet
		if name == "ledger_call" {
			method = strings.ToUpper(sArg(a, "method"))
			if method == "" || method == http.MethodGet {
				return "", plain("ledger_call changes the books; use ledger_get to read")
			}
		}
		query := map[string]string{}
		for k, v := range queryArg(a) {
			query[k] = v[0]
		}
		body := map[string]any{"method": method, "path": sArg(a, "path"), "query": query, "limit": a["limit"], "wait": a["wait"]}
		if b, ok := a["body"]; ok {
			body["body"] = b
		}
		return raw(c.direct(http.MethodPost, "/api/agent/call", nil, body))
	case "ledger_cli":
		var args []string
		if xs, ok := a["args"].([]any); ok {
			for _, x := range xs {
				args = append(args, fmt.Sprint(x))
			}
		}
		if len(args) > 0 && args[0] == "mcp" {
			return "", plain("the mcp command is this server")
		}
		var out, errw bytes.Buffer
		e := &env{out: &out, errw: &errw, client: c}
		code := e.run(args)
		text := strings.TrimSpace(out.String())
		if code != 0 {
			return "", plain("%s", strings.TrimSpace(errw.String()+"\n"+text))
		}
		return text, nil
	case "ledger_export":
		args := []string{sArg(a, "name"), "--out", sArg(a, "out")}
		for k, v := range queryArg(a) {
			args = append(args, "--"+k, v[0])
		}
		if s.tokenFile != "" {
			args = append(args, "--token-file", s.tokenFile)
		}
		if err := export.Command(args, io.Discard); err != nil {
			return "", err
		}
		return fmt.Sprintf(`{"ok":true,"wrote":%q}`, sArg(a, "out")), nil
	case "ledger_print":
		args := []string{sArg(a, "kind"), sArg(a, "number"), "--out", sArg(a, "out")}
		if s.tokenFile != "" {
			args = append(args, "--token-file", s.tokenFile)
		}
		if err := printout.Command(args, io.Discard); err != nil {
			return "", err
		}
		return fmt.Sprintf(`{"ok":true,"wrote":%q}`, sArg(a, "out")), nil
	case "app_commands":
		q := url.Values{}
		for _, k := range []string{"text", "group"} {
			if v := sArg(a, k); v != "" {
				q.Set(k, v)
			}
		}
		return raw(c.direct(http.MethodGet, "/api/agent/commands", q, nil))
	case "app_command":
		return raw(c.direct(http.MethodGet, "/api/agent/commands/"+url.PathEscape(sArg(a, "id")), nil, nil))
	case "app_run":
		params, _ := a["params"].(map[string]any)
		return raw(c.direct(http.MethodPost, "/api/agent/commands/"+url.PathEscape(sArg(a, "id")), nil, map[string]any{"params": params, "wait": a["wait"]}))
	case "job_status":
		return raw(c.direct(http.MethodGet, "/api/agent/jobs/"+url.PathEscape(sArg(a, "job")), waitQuery(a), nil))
	}
	return "", plain("no tool named %s", name)
}

func (c *Client) viaAgent(method, path string, q url.Values, body any) (json.RawMessage, error) {
	query := map[string]string{}
	for k, v := range q {
		if len(v) > 0 {
			query[k] = v[0]
		}
	}
	in := map[string]any{"method": method, "path": path, "query": query, "limit": 500, "wait": pollWait.Seconds()}
	if body != nil {
		in["body"] = body
	}
	until := time.Now().Add(c.Wait)
	raw, err := c.direct(http.MethodPost, "/api/agent/call", nil, in)
	if err != nil {
		return nil, err
	}
	type job struct {
		Job    string `json:"job"`
		State  string `json:"state"`
		Error  string `json:"error"`
		Result struct {
			Status int             `json:"status"`
			Data   json.RawMessage `json:"data"`
		} `json:"result"`
	}
	var j job
	for {
		j = job{Job: j.Job}
		if err := json.Unmarshal(raw, &j); err != nil {
			return nil, plain("the server's answer to %s %s was not understood", method, path)
		}
		left := min(time.Until(until), pollWait)
		if (j.State != "running" && j.State != "waiting_consent") || left < time.Second {
			break
		}
		if raw, err = c.direct(http.MethodGet, "/api/agent/jobs/"+url.PathEscape(j.Job), url.Values{"wait": {fmt.Sprint(left.Seconds())}}, nil); err != nil {
			return nil, plain("%s %s was waiting as job %s when the server stopped answering: %v", method, path, j.Job, err)
		}
	}
	switch j.State {
	case "done":
		if len(j.Result.Data) == 0 {
			return json.RawMessage("{}"), nil
		}
		return j.Result.Data, nil
	case "failed":
		if j.Result.Status >= 400 {
			return nil, apiFailure(j.Result.Status, method, path, j.Result.Data)
		}
		return nil, plain("%s", j.Error)
	case "denied":
		return nil, plain("%s", j.Error)
	}
	return nil, plain("%s %s is waiting for the owner's approval in the FormLedger window; poll job %s with job_status", method, path, j.Job)
}
