# AGENTS.md

Guidance for Codex, Cursor and other agents that read `AGENTS.md`. Claude Code reads `CLAUDE.md`, which says the same in fewer words.

## What this repo is

FormLedger: a local-first business app that is the system of record for a small company, built and released for macOS, Windows and Linux. Go server under `cmd/formledger/` and `internal/`, vanilla TypeScript and Vite client under `web/`, embedded into the binary by `embed.go`, and a Tauri 2 shell under `src-tauri/`.

## Read first

`.claude/skills/formledger-harness/SKILL.md` holds the repo map, the commands, the ports, the rules of the build, the ledger invariants and the hand-back. Read it before changing anything. `docs/BEHAVIOURS.md` is the specification.

Agents that use FormLedger (not change it) connect with `./formledger cli mcp`, an MCP server on stdio that is a client of the running server with an app token. It reaches every engine route, every `formledger cli` command and every command of the open window, and the window shows their changes live. Posting, cancelling, allocating, amending, confirming, deleting, period locks, invitations and the app lock wait for the owner's approval in the window; sign-in, tokens and terminals are never reachable. `docs/ledger/agents.md` lists the tools. When you add a user action to the window, register it as a command with typed params in the engine's registry so agents get it too.

## Build and check

- `go build ./...` and `go vet ./...` from the root.
- `npm run check` and `npm run build` inside `web/`.
- `./formledger` serves on `http://127.0.0.1:8340` (`FORMLEDGER_ADDR` moves it); `GET /api/health` answers when it is up.

## Ledger invariants

One server process is the only writer. Money is whole minor units plus a currency code, never a float. Every posting balances and runs in one transaction. Posted rows are never edited or deleted; cancelling writes a reversal. A locked period refuses postings. The form.md connection only creates drafts.

## Rules for changes

- Edit existing files by hand, one region at a time; no sed, scripts, patches or codemods.
- No tests unless the owner asks. No emoji anywhere, no em dash in Markdown. Near-zero comments; context goes in the `HASHOUT_LOG.md` beside the code.
- Every dependency is licence-checked and listed in `NOTICE.md`; never GPL or AGPL.
- Commits of nodemode-ai's own work have one author and committer, `nodemode-ai <mackin@nodemode.ai>`, unsigned, with no attribution trailer, on a working branch, never `main` (see Commits in `CLAUDE.md`). A contributor, and any chat or agent working for one, commits under the contributor's own name and GitHub email instead, and nobody else's commits are re-authored, re-signed, squashed or rebased.
