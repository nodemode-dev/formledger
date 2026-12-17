# Releasing

This repository has no release workflow and builds no release files. formcompiler, the family's release pipeline, builds the desktop packages and the experimental Android APK from its entry for FormLedger, and the owner publishes the draft it makes. A release starts with one version bump commit on `main`.

## The version sites

The release commit is `chore(release): X.Y.Z`, the last commit of a `chore/release-...` branch. The v0.19.1 release commit (`git show --stat 11c31fc`) changed these, and every release changes the same set by hand:

| File | What changes |
| --- | --- |
| `Makefile` | `VERSION := vX.Y.Z` (also the default version of `setup/build_android`) |
| `internal/app/version.go` | `Version` |
| `src-tauri/tauri.conf.json` | The version formcompiler's gate reads |
| `src-tauri/Cargo.toml`, `src-tauri/Cargo.lock` | The `formledger-desktop` crate |
| `web/package.json`, `web/package-lock.json` | The window's version (two fields in the lock) |
| `README.md` | The version badge and the status badge (`Live - vX.Y.Z`) |
| `web/HASHOUT_LOG.md` | The current build version line |
| `CHANGELOG.md` | The new `## X.Y.Z` section |
| `.docs/wiki/Home.md` | Current version (from the first release after this wiki) |

`SECURITY.md` says "Latest release" and needs no change.

## The pull request flow

The release branch reaches `main` through a pull request that the owner's `fpush` signs, opens and merges with a merge commit once CI (`web` and `server`) passes. Never squash, never rebase: the commits and their signatures stay. Commit hashes change when the owner signs, so pull request bodies leave them out.

## formcompiler builds the release

1. After the release commit merges, the owner runs `formai-build`, which creates or moves `compile_vX.Y.Z` to main's head.
2. formcompiler's gate checks that `src-tauri/tauri.conf.json` names X.Y.Z and that `ci.yml` passed on that exact commit, then runs `./build_app` with its config file on macOS and Linux and `call build_app.bat` on Windows.
3. The experimental `android` extra runs `setup/build_android "$FORMCOMPILER_VERSION"` with Node 22, Java 17 and Go 1.26.9 (no Python, no Rust), signs the APK with the family key and adds `formledger-X.Y.Z-android-arm64.apk`. An APK failure never blocks the desktop release.
4. formcompiler drafts the release `vX.Y.Z` on this repository with the installers, the APK and `SHA256SUMS.txt`. The owner publishes it; the download store and update feeds follow.

formai-build never rebuilds a version it has built already. That is why v0.19.1 exists: v0.19.0's Android extra failed in Gradle while Maven Central refused the build machine, formcompiler v0.35.2 moved Gradle to Google's mirror of Maven Central, and only a new version could be built again.

## Related

[[Development-Workflow]] · [[Desktop-Shell]] · [[Android]] · `.docs/BRANCHING.md`
