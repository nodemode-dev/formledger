# Changelog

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
