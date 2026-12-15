# android HASHOUT log

### android/app/src/main/java/ai/nodemode/formledger/Engine.kt · Engine.launch

- refers-to: android/app/src/main/java/ai/nodemode/formledger/Engine.kt :: launch, whenReady; SecretKey.kt :: FormSecretKey.load; EngineProvider.kt :: publish, clear
- kind: rationale
- logged: v0.19.0 · 2026-12-15 (EST)

Contract C5, group C. The server is `libformledger_server.so` in `nativeLibraryDir` (`extractNativeLibs`, legacy packaging), started with `ProcessBuilder` and `FORMLEDGER_DESKTOP=1`, so it prints `formledger-window-key: ` and `formledger desktop ready http://127.0.0.1:<port>` exactly as for the desktop shell and stops when its standard input closes. `FORMLEDGER_KEY_PIPE=1` makes the first line of that input the data key from `SecretKey.kt`; the hex buffer is wiped once written. A `SecretKeyError` becomes a plain start error shown as written, and the key is never made again. The provider publishes only after the server said ready and is still alive, and `EngineProvider.clear()` runs on a failed start, when the server stops, and when a start's process is no longer the current one. The address is fixed at `127.0.0.1:8340` so the window's local storage (theme, dock, interface size) keeps one origin between starts.

### android/app/src/main/java/ai/nodemode/formledger/MainActivity.kt · Bridge

- refers-to: android/app/src/main/java/ai/nodemode/formledger/MainActivity.kt :: Bridge.saveFile, Bridge.print, open; web/src/android.ts; web/src/ui/save-file.ts
- kind: rationale
- logged: v0.19.0 · 2026-12-15 (EST)

The window downloads its CSV exports, PDFs and snapshots as blobs, which a WebView download listener cannot fetch, so the window hands the bytes to `saveFile` (base64, 50 MB at most) and the shell opens `ACTION_CREATE_DOCUMENT`; the result returns through `__formledgerAndroidDone` as saved, cancelled or failed. `window.print()` does nothing in a WebView, so `print` hands the page to Android's `PrintManager`. Every bridge call answers only while the WebView shows the server's own origin. The window is entered through `/desktop/enter?key=`, the same one-time key route the desktop shell uses. FormLedger has no document type of its own, so the manifest has no VIEW or SEND filter and no file arrives from other apps.
