# AGENTS.md

Guidance for Codex, Cursor and other agents that read `AGENTS.md`. Claude Code reads `CLAUDE.md`, which says the same in fewer words.

## What this repo is

FormLedger: a local-first business app that is the system of record for a small company. Status: scaffold. Go server under `cmd/formledger/` and `internal/`, vanilla TypeScript and Vite client under `web/`, embedded into the binary by `embed.go`, and a Tauri 2 shell under `src-tauri/`.

## Read first

`.claude/skills/formledger-harness/SKILL.md` holds the repo map, the commands, the ports, the rules of the build, the ledger invariants and the hand-back. Read it before changing anything. `docs/BEHAVIOURS.md` is the specification.

There is no MCP server, CLI for agents or agent-facing tool yet.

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
- Commits have one author and committer, `nodemode-ai <mackin@nodemode.ai>`, unsigned, with no attribution trailer, on a working branch, never `main` (see Commits in `CLAUDE.md`).
