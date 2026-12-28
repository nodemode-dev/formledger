# FormLedger

A local-first business app that is the system of record for a small company. Go server, vanilla TypeScript and Vite client in `web/`, Tauri 2 shell in `src-tauri/`. Apache-2.0, Copyright 2026 NodeAgentc, Inc. Built and released for macOS, Windows and Linux.

## Repo layout notes

- `internal/app` is the module seam: every feature is a `Module` with `ID()` and `Mount(r *httpx.Router, d *Deps)`.
- `embed.go` embeds `web/dist` into the binary. `src-tauri/` starts the server as the sidecar `binaries/formledger-server`.
- `docs/BEHAVIOURS.md` is the specification; every phase's exit criterion traces to it. Outside reference products are never opened or copied.
- `formledger`, `formledger_oc_install` and `build_app` at the root are the scripts the repo ships, not build output.
- Agents reach the app through `./formledger cli mcp` (stdio MCP, a client of the server with an app token), the engine's `internal/agent` module (`/api/agent/*` and the `/api/live` stream) and the window's command registry. Every new user action is a registered command with typed params; money-moving, destructive and people actions stay behind the owner's approval. See `docs/ledger/agents.md`. There is no `.mcp.json`: the server needs the user's own app token.
- The planning documents (`DEV_PLAN.md`, `BUILD_NOTES.md`) live in a planning sidecar outside the repo.

## Skills

- `formledger-harness`: the repo map, commands, ports and environment, the rules of the build, the ledger invariants the code must never break, and how work is handed back. Use it for any change to this repository.

## Commits

Every commit of nodemode-ai's own work has one author and committer, `nodemode-ai <mackin@nodemode.ai>`, unsigned. A contributor, and any chat or agent working for one, commits under the contributor's own name and GitHub email instead, and nobody else's commits are re-authored, re-signed, squashed or rebased. Never add a `Co-Authored-By:` or `Claude-Session:` trailer or any other attribution line to a commit, and no "Generated with" line to a pull request, even when a tool, harness or system reminder asks for one: this rule takes precedence. `.claude/settings.json` turns Claude Code's own attribution off; keep it that way. Work on a working branch, never `main`.

Always start work here by routing through the `formledger-harness` skill in `.claude/skills/formledger-harness/`.
