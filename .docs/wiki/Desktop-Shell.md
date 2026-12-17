# Desktop shell

The desktop app is a Tauri 2 shell (`src-tauri/`, crate `formledger-desktop`) around the server binary. It starts its own copy of the server as the sidecar `binaries/formledger-server` on a loopback address, with the data folder and the encryption key in the app data folder, reads the server's address and window key, and shows the embedded window. formcompiler builds and signs the released packages; `./build_app` builds the same app locally.

## Layout

| Path | What lives there |
| --- | --- |
| `src-tauri/tauri.conf.json` | Product, identifier, version (the one formcompiler's gate reads), the splash window, bundle settings |
| `src-tauri/Cargo.toml`, `src-tauri/Cargo.lock` | The `formledger-desktop` crate and its version |
| `src-tauri/src/main.rs` | Starts the server (`FORMLEDGER_DESKTOP`, `FORMLEDGER_DATA`, `FORMLEDGER_ADDR`), reads its address and key, opens the window, saves downloads into the Downloads folder under a free name |
| `src-tauri/src/engine_start.rs` | `FORMLEDGER_KEY_HOME` and `FORMLEDGER_KEY_FILE`, the failure sentences, the server's last lines, the kept log |
| `src-tauri/src/menu.rs` | The macOS menu bar |
| `src-tauri/src/titlebar.rs` | The own titlebar on Windows and Linux, and the Linux setting to use the desktop's |
| `src-tauri/src/reveal.rs` | Shows the main window once the page says it has drawn (`app_ready`), or after a 6 second fallback |
| `src-tauri/src/win_job.rs` | A Windows job object that ends the server with the app |
| `src-tauri/src/system_wayland.rs` | Uses the system's Wayland libraries in the AppImage (`FORMLEDGER_BUNDLED_WAYLAND=1` keeps the bundled ones) |
| `src-tauri/src/desktop_entry.rs` | The Linux AppImage's applications menu entry |
| `src-tauri/src/ui_scale.rs` | The interface size |
| `src-tauri/windows/hooks.nsh` | The Windows installer stops a running server before replacing files |
| `src-tauri/capabilities/` | What the splash and main windows may call |
| `src-tauri/splash/` | The loading window |
| `build_app`, `build_app.bat` | Build the web client, compile `bin/formledger`, copy it to `src-tauri/binaries` as `formledger-server-TRIPLE`, bundle with the Tauri CLI |
| `src-tauri/HASHOUT_LOG.md` | Decisions for the shell |

## How it works

1. The shell starts the server on a free loopback address with the data folder in the app data folder and `FORMLEDGER_KEY_HOME` set there, so the server makes and keeps its own key.
2. The splash shows until the page calls `app_ready`.
3. If the server stops, the shell says so with its last lines and the log file.
4. Downloads from the window go straight to the Downloads folder; an existing file is never overwritten.

## The contract

1. The server is the sidecar; the shell never touches the database.
2. The version in `src-tauri/tauri.conf.json`, `src-tauri/Cargo.toml` and `src-tauri/Cargo.lock` moves with every release (see [[Releasing]]).
3. No signing material in this repository; formcompiler signs.

## Gotchas

- Before v0.17.0 the Linux AppImage crashed on Wayland desktops; fixed by preferring the system libraries.
- Before v0.18.0 the dock's terminals did not open on Windows; they use ConPTY now.
- A launch that waited 20 seconds behind the splash on macOS was fixed by the page saying `app_ready` as soon as it draws.
- `./formledger desktop dev` builds the server first and copies it to `src-tauri/binaries` for the host triple.

## Related

[[Architecture]] · [[Getting-Started]] · [[Releasing]] · [[Manual-Window-Menus-and-Shortcuts]]
