# Security policy

## Supported versions

Security fixes go into the newest release. Please update before reporting, and
check whether the problem is still there.

| Version | Supported |
| --- | --- |
| 0.1.x (latest release) | Yes |
| Anything older | No |

## Reporting a vulnerability

**Do not open a public issue for a security problem.** Use GitHub's private
reporting instead: on the repository's **Security** tab, choose **Report a
vulnerability**. Include what you found, the steps to reproduce it, the version and
platform, and what an attacker could do with it.

You can expect an acknowledgement within a week. We will keep you informed while it
is fixed and credit you in the release notes, unless you would rather not be named.

## What counts

FormLedger is a local-first app: a Go server that listens on `127.0.0.1:8340` by
default and serves the web client, and a Tauri shell that starts that server on the
same computer. At this stage it has no accounts, sharing or network features, so the
things that matter most are:

- **Reaching the server from outside the computer**: the server answering on an
  address other than the one it was told to bind, or a web page in a browser reaching
  its local API from another origin.
- **The data directory**: reading or writing files outside the directory named by
  `FORMLEDGER_DATA`.
- **The desktop shell**: the Tauri shell running the bundled server with more
  permissions than its capability files grant, or loading content that did not come
  from the app.
- **The build**: a script, workflow or dependency in this repository that runs
  something it should not.

Bugs that need someone to already control the computer, or to run a modified build of
FormLedger, are ordinary bugs: please open an issue for those.

## Data at rest

With a key (`FORMLEDGER_KEY_FILE`, or a systemd credential named `formledger.key`),
the ledger database, its WAL and its journal are encrypted with XTS-AES-256 through the
`formledger-crypt` SQLite VFS, ported from form.md. Without a key the ledger is plain,
and the server says so at start. With `FORMLEDGER_KEY_HOME` set and no key given, the
server makes its own key once in that folder (owner-only) and uses it from then on; the
desktop app is written to set it to its app data folder, which is not the data directory.
A missing or wrong key stops the server before any
database is opened. The key is never stored in the data directory; if it is lost, the
ledger cannot be recovered by anyone. `formledger report snapshot` writes a plain copy
by design and must be treated as sensitive. See [`docs/ENCRYPTION.md`](docs/ENCRYPTION.md).

Reading the encrypted database without the key, or anything that leaves ledger data
in the clear inside an encrypted data directory, counts as a vulnerability.
