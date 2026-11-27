# Changelog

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
