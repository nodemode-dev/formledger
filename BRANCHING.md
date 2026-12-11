# Branching Model

Branch structure for FormLedger development. The process is light: one protected long-lived branch, short-lived work branches, every change lands on `main` through a pull request that CI has built, with a merge commit, and packaging and releases are done by FormCompiler.

## The branches

```
main ───●────●────●────●────●───────●──────── protected, always builds
         \       /      \          /
          feature/[area]-[slug]    fix/[area]-[slug]      work branches, short-lived,
                                                          deleted after merge
```

`main` is the only long-lived branch. There is no `dev` or release branch.

| Branch | Role | Rules |
|---|---|---|
| `main` | The code, always buildable | Protected. Receives changes only through pull requests. CI (`.github/workflows/ci.yml`, jobs `web` and `server`) runs on every pull request and on every push to it. |
| `feature/[area]-[slug]` | New capability | Branch from `main`, pull request back to `main`. |
| `fix/[area]-[slug]` | Bug fix | Branch from `main`, pull request back to `main`. |
| `docs/[slug]` | README and HASHOUT logs | Branch from `main`, pull request back to `main`. |
| `chore/[slug]` | Tooling, scripts, dependencies, CI, releases | Branch from `main`, pull request back to `main`. |
| `experiment/[slug]` | Spikes and throwaway prototypes | Branch from `main`. Never merged directly; delete when concluded. |

## Area prefixes

Use the area the change mostly lives in, the same word as the commit scope:

`server` · `web` · `desktop` · `api` · `ops` · `docs`

Examples: `feature/server-data-dir`, `fix/web-dev-proxy-origin`, `docs/readme-quick-start`.

## Workflow

1. `git switch main && git pull`, then `git switch -c feature/[area]-[slug]`.
2. Commit in small steps. Every subject reads `type(scope): summary (x.y.z)`, where `x.y.z` is the version being built toward. No emojis in commit messages.
3. Before pushing, run `make check` and `make build`.
4. Push and open a pull request into `main`. CI must pass. Say in the pull request what was verified and how.
5. Merge with a merge commit, then delete the branch. Never squash and never rebase.

## Releases and tagging

This repository has no release workflow and builds no release artifacts: packaging and releases are done by FormCompiler (`nodemode-dev/formcompiler`). A release starts with one version bump commit on `main`.

1. On a `chore/release-vX.Y.Z` branch, bump the version everywhere it is written:
   - `VERSION := vX.Y.Z` in `Makefile`
   - `"version"` in `web/package.json` and `web/package-lock.json`
   - `"version"` in `src-tauri/tauri.conf.json`, `version` in `src-tauri/Cargo.toml` and the `formledger-desktop` entry of `src-tauri/Cargo.lock`
   - `Version` in `internal/app/version.go`
   - the version badge and the status badge (`Live - vX.Y.Z`) in `README.md`

   The supported-versions table in `SECURITY.md` says "Latest release" and needs no change.
2. Commit it as `chore(release): vX.Y.Z (x.y.z)` and merge it into `main` through a pull request.
3. A maintainer hands the new `main` to FormCompiler, which builds and publishes the release.

## Versioning

Semver: patch for fixes, minor for new features or a finished phase, major for breaking changes to the data directory, the API or the command line. Tags read `v` then three dot-separated integers, for example `v0.1.0`, always with dots and never with underscores or hyphens inside the version.

## GitHub protection settings

One-time setup in the GitHub UI under Settings:

- Default branch: `main`.
- Branch rule for `main`: require a pull request before merging, require the status checks `web` and `server` from the `ci` workflow, allow merge commits only (turn off squash merging and rebase merging), block force pushes, block deletions. With one owner, require 0 approvals; raise it to 1 when a second maintainer joins.
- Tag rule for `v*`: restrict creation to maintainers and block updates and deletions, so a published tag never changes under the release.

## Keeping branches healthy

- Merge `main` into your work branch when it drifts, never rebase it; resolve conflicts on the branch, never on `main`.
- Branches live days, not weeks. If a feature is too big, split it and land it behind inert seams.
- `experiment/*` never merges; promote a surviving idea by cherry-picking onto a fresh `feature/*` branch.
