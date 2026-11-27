# Changelog

## 0.4.0

The ledger arrives. You can keep a chart of accounts, open a fiscal year, write journal entries, post them and read a trial balance, from the command line or over the server's routes. The web client does not show the ledger yet.

### New
- A chart of accounts with five account types, groups and sub-accounts. A starter chart of 33 accounts for a small trading company can be loaded into an empty company.
- Fiscal years with monthly periods. A period can be locked, and nothing can be posted into a locked period.
- Journal entries start as drafts that you can change or delete. Posting a draft gives it a number such as `JE-2026-000001`, with no gaps.
- Posting is refused, with a reason, when an entry does not balance, has fewer than two lines, uses an inactive or group account, or falls in a locked period or outside every fiscal year.
- A posted entry cannot be edited or deleted, by anyone, the database included. Cancelling it posts a reversal and marks the original as cancelled.
- Reports: a trial balance as of a date, a general ledger for one account with a running balance, balances for every account, activity for one period, and a check that the whole ledger balances.
- `./formledger cli` works with the running server through an app token: accounts, years and periods, journal entries, post, cancel and reports. `./formledger cli --help` lists the commands, and `docs/ledger/cli.md` walks from an empty company to a trial balance.
- Money is kept as whole minor units with a currency code, never as a fraction, for the 165 currencies of ISO 4217 that have minor units.
- Every change to accounts, periods and journal entries is written to the audit trail, refusals included.

### Known issues
- The web client has no ledger screens yet.
- One currency per entry, `USD` unless you say otherwise; an account's currency cannot differ from its entry's. Whether a company keeps one currency or several is still open.
- The starter chart is a default that has not been reviewed.
- Periods must be locked in order within a year, and unlocked from the latest back.
- The answers of post and cancel leave empty fields as `null` and show account ids, while reading an entry shows empty text and account codes.
- Two fiscal years that start in the same calendar year cannot both number their entries.
- There is no year-end closing yet.
- Data is still not encrypted on disk.

### Under the hood
- `docs/ledger/` describes each part: money, accounts, periods, journal, posting, reports and the command line.

## 0.3.0

Accounts arrive. People can sign in, each with a role, and the app keeps a record of who did what. There are still no ledgers or documents.

### New
- The first visit to a served copy asks you to create the owner's account. After that, people sign in with an email address and a password.
- The owner invites people by link and gives each a role: accountant, sales, purchasing, stock or viewer. Each role sees only the actions it is allowed.
- On the desktop the app opens without asking you to sign in. You can turn on an app lock that asks for your password each time it opens.
- Before you invite anyone on the desktop, the app asks you to claim the account with an email address and a password.
- App tokens let a script or another app act with your role. A token can be made read-only.
- An audit trail records setting up, signing in and out, failed sign-ins, invitations, tokens and every refused request, with who and when. Nobody can edit or delete it, the owner included. The owner and accountants can read it.
- The web client has screens for set-up, sign-in, unlock, accepting an invitation, and an Account view.

### Changed
- A copy that was only ever used on the desktop refuses to start as a server until its account has been claimed.

### Fixed
- The version showed as "vv0.2.0" in the web client.
- The "server stopped" notice now stays until the server is back.
- The built web client run with `npm run preview` could not reach the server.

### Known issues
- Each person has one role; several roles at once are not supported yet.
- The audit trail covers accounts only, because nothing else exists yet. There is no screen for reading it.
- Data is not encrypted on disk yet. The parts for it are in the code but not switched on.
- The desktop app in `src-tauri/` has not been compiled and cannot be bundled until the app has its icon set.

### Under the hood
- `docs/ROLES.md` lists the roles and what each may do.
- The server no longer lists settings it does not use in `--help`.

## 0.2.0

The first scaffold. The server starts and serves the web client; there are no ledgers or documents yet.

### New
- `./formledger_oc_install` installs what the app needs, and `./formledger` starts the server and the web client.
- `./build_app --server-only` compiles `bin/formledger`, one program with the web client inside.
- The web client opens on a Home view with a line that says whether the server answers.
- The server listens on this computer only, at `127.0.0.1:8340`, and answers a health check at `/api/health`.
- `docs/BEHAVIOURS.md` lists the 64 behaviours the app commits to, with the sources for each.

### Known issues
- The desktop app in `src-tauri/` has not been compiled and cannot be bundled until the app has its icon set.
- The desktop app's window would not open yet: the server does not answer its sign-in.
- `formledger --help` lists some settings that nothing reads yet.

## 0.1.0

- The repository's first commit: the licence, the notice and a short README.
