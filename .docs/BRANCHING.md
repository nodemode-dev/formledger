# Branching model

The wiki's copy of FormLedger's branch model. The repository's own `BRANCHING.md` at the root is the fuller version and wins where they differ. The process is light: one protected long-lived branch, short-lived work branches, and every change lands on `main` through a pull request that CI has built, with a merge commit. Packaging and releases are done by formcompiler.

## The branches

```
main ───●────●────●────●────●───────●──────── protected, always builds, tags vX.Y.Z
         \       /      \          /
          feature/[area]-[slug]    fix/[area]-[slug]      work branches, short-lived,
                                                          deleted after merge
```

`main` is the only long-lived branch and the release branch. There is no `dev` branch.

| Branch | Role | Rules |
| --- | --- | --- |
| `main` | The code, always buildable, released from | Protected. Changes only through pull requests merged with a merge commit. CI (`web` and `server`) runs on every pull request and every push |
| `feature/[area]-[slug]` | New capability | From `main`, pull request back to `main` |
| `fix/[area]-[slug]` | Bug fix | From `main`, pull request back to `main` |
| `docs/[slug]` | README, wiki and HASHOUT logs | From `main`, pull request back to `main` |
| `chore/[slug]` | Tooling, scripts, dependencies, CI, releases (`chore/release-...`) | From `main`, pull request back to `main` |
| `experiment/[slug]` | Spikes | Never merged directly; delete when done |

formcompiler makes its own `compile_vX.Y.Z` branches through the owner's `formai-build`.

## Area prefixes

`server` · `web` · `desktop` · `api` · `ops` · `docs`

## Workflow

1. `git switch main && git pull`, then `git switch -c feature/[area]-[slug]`.
2. Commit in small steps: `type(scope): summary (x.y.z)`, no emoji. nodemode-ai's own work is committed as `nodemode-ai <mackin@nodemode.ai>`; a contributor, and any chat or agent working for one, commits under the contributor's own name and GitHub email, and nobody else's commits are re-authored, re-signed, squashed or rebased.
3. Run `make check` and `make build` before pushing.
4. Open a pull request into `main`; CI must pass; say what was verified.
5. The owner's `fpush` signs and merges with a merge commit. Never squash, never rebase.

## Versioning and tags

Semver. Tags read `v` then three dot-separated integers (`v0.19.1`), always with dots. Tags live on `main` only and are made by formcompiler's release (the draft `vX.Y.Z`), never by hand on a work branch. The release steps are on the wiki's Releasing page.

## GitHub protection settings

- Default branch `main`.
- `main`: require a pull request, require the `web` and `server` checks of `ci`, allow merge commits only, block force pushes and deletions.
- Tags `v*`: creation restricted to maintainers; no updates or deletions.
