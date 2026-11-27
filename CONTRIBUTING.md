# Contributing to FormLedger

Thank you for helping. FormLedger is a local-first business app. It is a scaffold for
now: a Go server and a web client that start, and a desktop shell around them. It grows
through real use and real contributions.

## Where to start

- **Use it and report what goes wrong.** A clear bug report, with steps, the version
  and your platform, is one of the most useful things you can give.
- **Look at the open issues.** Comment on one before starting larger work, so nobody
  builds the same thing twice.

## Setting up

Clone the repository and run `./formledger_oc_install`, then `./formledger` (or
`formledger_oc_install.bat` and `formledger.bat` on Windows). The first downloads the
Go modules and installs the web client's packages; the second starts the server on
`127.0.0.1:8340` and the web client's dev server on port 5340. `./formledger --help`
lists the other commands. You need Go and Node 22.

The code lives in:

| Folder | What is there |
| --- | --- |
| `cmd/formledger` | the server binary |
| `internal` | the server's packages (Go) |
| `web` | the client (TypeScript and Vite), embedded into the server when built |
| `src-tauri` | the desktop shell (Rust, Tauri), which starts the server as a sidecar |
| `.github` | the CI workflow and the code owners |

## Before you open a pull request

Run the same checks CI runs:

```sh
(cd web && npm ci --no-audit --no-fund && npm run check && npm run build)
go build ./...
go vet ./...
```

CI also starts the server and waits for `http://127.0.0.1:8340/api/health` to answer.
There are no automated tests yet.

- Keep each pull request to one change.
- Write commit subjects the way the history does: `feat(web): ...`,
  `fix(server): ...`, `docs(...)`, with the scopes listed in [BRANCHING.md](BRANCHING.md).
  Leave the version alone; a maintainer bumps it when releasing.

## Maintainers

FormLedger is maintained by:

- the [nodemode-dev](https://github.com/nodemode-dev) organisation on GitHub
- [@nodemode-ai](https://github.com/nodemode-ai)
- [@gbarnai](https://github.com/gbarnai)

Reach them through issues and pull requests.

## How changes land

Work reaches `main` only through a pull request from a working branch; nobody pushes to `main` directly. Contributors without write access fork the repository and work on a branch there. A pull request merges when the `web` and `server` checks pass on an up-to-date branch and a maintainer has approved it after its last push. Pull requests are merged with a merge commit, never squashed and never rebased.

## Releases

Packaging and releases are done by FormCompiler (`nodemode-dev/formcompiler`), not in
this repository, and only a maintainer starts one. No push from a contributor starts a
release. See [BRANCHING.md](BRANCHING.md).

## Licensing

FormLedger is licensed under the Apache License 2.0 ([LICENSE](LICENSE), SPDX
`Apache-2.0`). By contributing, you agree that your contribution is licensed under the
same terms. Only add code you have the right to contribute, and name any third-party
code and its licence in the pull request.

### Rules for every contribution

- Patents: do not add a feature, or a dependency that provides one, that reproduces a method you know to be patented. If you are unsure, open an issue that describes what the feature does, not which patent it resembles. Patent numbers stay out of code, commits, comments, logs and changelogs.
- Trademarks: other vendors' product and feature names appear only to name a file format or compatibility ("opens <format> files", "for use with"). No command, menu, panel or tool takes another product's feature name, and no text says "like X" or "the way X does it". Describe what the feature does.
- Copyright: never copy another product's help, tooltip, dialog or documentation text (link to it instead); never trace or import vendor icons; never bundle vendor templates, themes, sample files, stock media or fonts.
- Licences: every new dependency, binary or data file gets a row in `NOTICE.md` before it is used. GPL stays outside the distributed bundle, AGPL nowhere, LGPL dynamically linked and replaceable, MPL files unedited. CC BY credited, CC BY-SA only unmodified, CC NC and ND never.

## Conduct

Everyone taking part follows the [code of conduct](CODE_OF_CONDUCT.md). Security
problems go through [SECURITY.md](SECURITY.md), never a public issue.
