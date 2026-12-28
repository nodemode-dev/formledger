# Getting started

From a download or a fresh clone to a running ledger, on macOS, Linux or Windows.

## Download the app

The desktop apps and the Android APK are built and released by formcompiler, never by this repository. Each release `vX.Y.Z` on the Releases page carries:

| Your computer | File |
| --- | --- |
| Mac with Apple silicon | `formledger-<version>-macos-arm64.dmg` |
| Intel Mac | `formledger-<version>-macos-x64.dmg` |
| Windows 64-bit | `formledger-<version>-windows-x64-setup.exe`, or the `.msi` |
| Linux 64-bit | `formledger-<version>-linux-x64.AppImage`, `.deb` or `.rpm` |
| Android 14 or later, arm64 | `formledger-<version>-android-arm64.apk` (from v0.19.1; in testing, see [[Android]]) |

macOS 12 or later; Linux with glibc 2.35 or later. `SHA256SUMS.txt` on the same page checks each file.

## Run from source

Requires Go 1.26 (`go.mod` names 1.26.9) and Node 22. The desktop shell also needs Rust and the Tauri 2 system packages.

```sh
git clone https://github.com/nodemode-dev/formledger.git
cd formledger
./formledger_oc_install    # Go modules and the web client's packages
./formledger               # server on 127.0.0.1:8340, window dev server on 127.0.0.1:5340
```

| Task | macOS and Linux | Windows |
| --- | --- | --- |
| First install | `./formledger_oc_install` | `formledger_oc_install.bat` |
| Run in development (server and window) | `./formledger` | `formledger.bat` (opens two consoles) |
| Server only | `./formledger backend` | `go run .\cmd\formledger` |
| Window dev server only | `./formledger frontend` | `cd web` then `npm run dev` |
| Command line | `./formledger cli --help` | `formledger.bat cli --help` |
| Checks (gofmt, go vet, type check) | `./formledger check` or `make check` | `go vet ./...` and `npm run check` in `web` |
| The server binary with the window inside | `./build_app --server-only` | `build_app.bat --server-only` |
| The desktop app | `./formledger desktop build` (same as `./build_app`) | `build_app.bat` |
| The desktop app from source | `./formledger desktop dev` | not in `formledger.bat` |
| The Android APK (Linux or macOS) | `setup/build_android` | not supported |

## First run

1. Open http://127.0.0.1:5340 (development) or the desktop app.
2. **Create your account**: the first person claims the copy and becomes the owner.
3. Without `FORMLEDGER_KEY_FILE` (or the desktop's own key), the server stores the ledger plain and says so at start; see [[Security-and-Encryption]].
4. On Home, **Set up the books** adds a starter chart of accounts and the first fiscal year; nothing can be posted before that.
5. Or try a demo: copy a folder from `demos/`, start `FORMLEDGER_DATA=<the copy> ./formledger`, and sign in with the email in its `about.json` and the password `formledger-demo`.

## Ports and variables

| Port | What | Change it with |
| --- | --- | --- |
| 8340 | The server, this computer only | `FORMLEDGER_ADDR` |
| 5340 | The window's dev server | `FORMLEDGER_UI_PORT` |
| 5341 | The window's preview server | |

| Variable | Purpose |
| --- | --- |
| `FORMLEDGER_DATA` | Data folder, default `./data` |
| `FORMLEDGER_URL` | Server the command line talks to, default `http://127.0.0.1:8340` |
| `FORMLEDGER_TOKEN` | App token for the command line and MCP |
| `FORMLEDGER_KEY_FILE` | Key file that turns on encryption at rest |
| `FORMLEDGER_KEY_HOME` | Where the server makes and keeps its own key when no key file is given |
| `FORMLEDGER_TLS_CERT`, `FORMLEDGER_TLS_KEY`, `FORMLEDGER_ACME_DOMAINS` | Serve over HTTPS |

Next: [[Architecture]].
