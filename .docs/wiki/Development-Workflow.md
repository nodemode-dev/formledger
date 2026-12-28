# Development workflow

How changes are made and checked in FormLedger. The branch model is in `.docs/BRANCHING.md` (and the root `BRANCHING.md`); the rules for agents are in `CLAUDE.md`, `AGENTS.md` and the `formledger-harness` skill in `.claude/skills/formledger-harness/`. The specification every change traces to is `docs/BEHAVIOURS.md`.

## Conventions

- **HASHOUT logs.** Source files stay nearly comment-free; the reasons live in the `HASHOUT_LOG.md` beside the code: `internal/HASHOUT_LOG.md`, `cmd/HASHOUT_LOG.md`, `web/HASHOUT_LOG.md`, `src-tauri/HASHOUT_LOG.md`, `android/HASHOUT_LOG.md`. Read the log before editing, and add to it in the same commit. Dates are US Eastern.
- **Surgical edits.** Edit existing files by hand, one region at a time; no sed, scripts, patches or codemods.
- **Versions** are written with dots (`v0.19.1`), and every version site moves in the release commit (see [[Releasing]]).
- **Commits** read `type(scope): summary (x.y.z)` and are made on a working branch, never `main`, with no attribution trailer. nodemode-ai's own work has one author and committer, `nodemode-ai <mackin@nodemode.ai>`, unsigned; a contributor, and any chat or agent working for one, commits under the contributor's own name and GitHub email, and nobody else's commits are re-authored, re-signed, squashed or rebased.
- **No tests** unless the owner asks. No emoji anywhere, no em dash in Markdown.
- **Dependencies** are licence-checked and listed in `NOTICE.md` first; never GPL or AGPL.
- **Ledger invariants** (one writer, minor units, balanced single-transaction postings, reversal instead of edits, locked periods) are never broken; see [[Ledger-and-Posting]].

## Checks before a pull request

| Check | Command |
| --- | --- |
| Format, vet and the window's type check | `./formledger check` (`make check`) |
| Build everything | `make build`, or `./build_app --server-only` for the server with the window |
| The server answers | `./formledger`, then `GET /api/health` on 127.0.0.1:8340 |
| A layout change | Reload under CPU and network throttling and watch nothing move |

## What CI runs

`.github/workflows/ci.yml` runs on pull requests, on pushes to `main` and `compile_v*`, and by hand:

| Job | Steps |
| --- | --- |
| `web` | Node 22.22.0, `npm ci`, `npm run check`, `npm run build` in `web/` |
| `server` | Go from `go.mod`, build the window, `go build ./...`, `go vet ./...`, then a smoke check: start `bin/formledger` on an empty data folder and wait for `/api/health` within 30 seconds |

CI builds no desktop package and no APK; formcompiler does. A green run on the release commit is what formcompiler's gate checks.

## Related

[[Releasing]] · [[Troubleshooting]] · `.docs/BRANCHING.md`
