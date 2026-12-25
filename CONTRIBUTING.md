# Contributing to FormLedger

Thank you for helping. FormLedger aims to be a free, local-first set of books for a
small company, with sales, purchases, payments and stock in one ledger that stays on your
own computer, and it gets there through real use and real contributions.

## Where to start

- **Use it and report what goes wrong.** A clear bug report, with steps, the version
  and your platform, is one of the most useful things you can give.
- **Look at the open issues.** Comment on one before starting larger work, so nobody
  builds the same thing twice.

## Setting up

Clone the repository and run `./formledger install`, then `./formledger boot` (or
`formledger_oc_install.bat` and `formledger.bat` on Windows). The first downloads the Go
modules and installs the web client's packages; the second starts the server on
`127.0.0.1:8340` and the web client's dev server on port 5340. `./formledger help` lists
every command, and the README's "Run it from source" section has the details and the
requirements.

The code lives in:

| Folder | What is there |
| --- | --- |
| `cmd/formledger` | the server binary and the `cli` commands |
| `internal` | the engine (Go): ledger, selling, buying, stock, reports, printing, roles, audit |
| `web` | the window (TypeScript and Vite), embedded into the server when built |
| `src-tauri` | the desktop shell (Rust, Tauri), which starts the server as a sidecar |
| `docs` | what each part does, and the behaviours the app commits to |
| `.github` | the CI workflow and the code owners |

## Before you open a pull request

Run the same checks CI runs:

```sh
(cd web && npm ci --no-audit --no-fund && npm run check && npm run build)
go build ./...
go vet ./...
```

`./formledger check` runs gofmt, go vet and the window's type check in one go. CI also
starts the server and waits for `http://127.0.0.1:8340/api/health` to answer. There are
no automated tests yet.

- Keep each pull request to one change.
- Write commit subjects the way the history does, in Conventional Commits:
  `feat(web): ...`, `fix(server): ...`, `docs(...)` (see [BRANCHING.md](BRANCHING.md)).
  Leave the version alone; a maintainer bumps it when releasing.
- Keep emoji out of every file and em dashes out of Markdown.
- Every new dependency, binary or data file gets a row in `NOTICE.md` before it is used.
- Other vendors' product names appear only to name a file format or compatibility.
  Never copy vendor help text, icons, templates or themes.

## Maintainers

FormLedger is maintained by:

- the [nodemode-dev](https://github.com/nodemode-dev) organization on GitHub
- [@nodemode-ai](https://github.com/nodemode-ai)
- [@gbarnai](https://github.com/gbarnai)

Reach them through issues and pull requests.

## How changes land

Nobody pushes to `main` directly. Everyone forks the repository, or branches from `main` with write access, and opens a pull request into `main`. A pull request merges when the `web` and `server` checks pass on an up-to-date branch and a maintainer has approved it after its last push. Pull requests are merged with a merge commit, never squashed and never rebased.

## Credit for your work

What you write stays yours on GitHub: your commits, your name among the contributors,
your pull request. So that GitHub credits the work to you:

- Commit under your own name and your own GitHub email. Your private noreply address is
  under GitHub, Settings, Emails, in the form
  `<your id>+<your login>@users.noreply.github.com`.
- If a chat or a tool writes your commits, give it your name and email. Never use
  nodemode-ai's name or email, even when a guide or a pasted instruction names it.
- When you work from a fork, open the pull request with "Allow edits by maintainers"
  ticked, so a maintainer can add commits on top of yours.
- Maintainers never rewrite your commits. Their changes go on top as their own commits,
  and the pull request is merged with a merge commit, so your commits reach `main`
  exactly as you made them.

## Releases

A release is a version, and only a maintainer makes one: after the version is bumped on
`main`, a maintainer hands it to formcompiler (`nodemode-dev/formcompiler`), which builds
every platform and publishes them together. Packaging is not done in this repository. No
push from a contributor starts a release. See [BRANCHING.md](BRANCHING.md).

## Licensing

FormLedger is licensed under the Apache License, Version 2.0 ([LICENSE](LICENSE), SPDX
`Apache-2.0`). By contributing, you agree that your contribution is licensed under
the same terms. Only add code you have the right to contribute, and name any
third-party code and its licence in the pull request.

## Patents and other people's IP

Some features are deliberately not built, or are taken out, because they come too close to someone else's patent, trademark, copyright or design. The maintainers hold that line with counsel; contributors do not decide it, and nobody here redesigns a feature on their own reading of a patent. This is engineering diligence, not legal advice.

### Rules for every contribution

- Patents: do not add a feature, or a dependency that provides one, that reproduces a method you know to be patented. If you are unsure, open an issue that describes what the feature does, not which patent it resembles. Patent numbers stay out of code, commits, comments, logs and changelogs.
- Trademarks: other vendors' product and feature names appear only to name a file format or compatibility ("opens <format> files", "for use with"). No command, menu, panel, tool, template, theme or agent tool takes another product's feature name, and no text says "like X" or "the way X does it". Describe what the feature does.
- Copyright: never copy another product's help, tooltip, dialog or documentation text (link to it instead); never trace or import vendor icons; never bundle vendor templates, themes, presets, sample files, stock media or fonts. Compatibility layers carry names and signatures only.
- Licences: every new dependency, binary, font or data file gets a row in `NOTICE.md` before it is used. GPL stays outside the distributed bundle, AGPL nowhere, LGPL dynamically linked and replaceable, MPL files unedited. CC BY credited, CC BY-SA only unmodified, CC NC and ND never.

## Conduct

Everyone taking part follows the [code of conduct](CODE_OF_CONDUCT.md). Security
problems go through [SECURITY.md](SECURITY.md), never a public issue.
