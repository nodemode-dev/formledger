# Android

FormLedger for Android packs the same Go server and window into an APK for Android 14 or later on arm64. Unlike the Python apps of the family it needs no Chaquopy: the server is cross-compiled for `android/arm64` with cgo against the NDK (so host names resolve through Android's resolver), ships as `lib/arm64-v8a/libformledger_server.so`, and runs as its own process on 127.0.0.1:8340; an Android WebView shows the window. The APK is built by formcompiler's experimental `android` extra with `setup/build_android`. v0.19.0 shipped without an APK (Gradle could not reach Maven Central); v0.19.1 exists to build it. It has not been run on a device from this repository. The user's view is [[Manual-Android]].

## Layout

| Path | What lives there |
| --- | --- |
| `setup/build_android` | Four steps: the window, the server for `android/arm64`, the notices, Gradle; writes `release-dist/formledger-<version>-android-arm64.apk`. The version defaults to the Makefile's |
| `android/app/build.gradle.kts` | `ai.nodemode.formledger`, `minSdk 34`, `targetSdk 35`, `arm64-v8a` |
| `android/app/src/main/java/ai/nodemode/formledger/Engine.kt` | Starts the server with `FORMLEDGER_DESKTOP=1`, hands it the data key on standard input (`FORMLEDGER_KEY_PIPE=1`), reads its address and window key |
| `android/app/src/main/java/ai/nodemode/formledger/MainActivity.kt` | The WebView, the form factor (`window.__FORM_PLATFORM__`), the save sheet, printing, the Termux bridge calls |
| `android/app/src/main/java/ai/nodemode/formledger/Files.kt` | Writes the bytes from the window to the place the save sheet chose |
| `android/app/src/main/java/ai/nodemode/formledger/SecretKey.kt` | The family's Keystore-wrapped data key (unchanged but for its package line) |
| `android/app/src/main/java/ai/nodemode/formledger/Termux.kt`, `EngineProvider.kt` | The family's shared Termux bridge and engine discovery |
| `web/src/android.ts`, `web/src/ui/save-file.ts` | The window's side: the form factor, `saveOnAndroid`, the 50 MB limit |
| `android/README.md`, `android/HASHOUT_LOG.md` | The shell's notes and decisions |

## How it works

1. `FormSecretKey.load(context, "formledger-secrets")` unwraps the 32-byte data key before the server starts; `Engine.kt` writes it in hex as the first line of the server's standard input and wipes its copy. If it cannot be unwrapped, the start stops with a plain sentence and nothing is replaced.
2. The server seals provider keys and the ledger's at-rest key with it in `files/formledger/secrets.sealed`; no key file exists on the device.
3. The window downloads CSV, PDFs and snapshots as blobs; on Android it hands the bytes (base64, up to 50 MB) to the shell's `saveFile`, which opens `ACTION_CREATE_DOCUMENT`; the answer (saved, cancelled or failed) returns through `__formledgerAndroidDone`.
4. `window.print()` does nothing in a WebView, so Print hands the page to Android's `PrintManager`.
5. The dock offers the Assistant, Ollama by its address, and Termux agents; terminals do not run.

## The contract

1. Every save goes through ACTION_CREATE_DOCUMENT (this app follows it).
2. Keep `Termux.kt`, `EngineProvider.kt` and `SecretKey.kt` identical to the family's copies apart from the package line.
3. Never make a new key where the old one cannot be unwrapped.
4. FormLedger has no document type of its own, so it registers no VIEW or SEND filter.

## Gotchas

- The build needs Java 17, `ANDROID_SDK_ROOT`, Go (go.mod's version) and Node 22 with npm; it installs the NDK unless `NDK_HOME` names one. No Python and no Rust.
- Without the four `FORMAI_ANDROID_*` variables the APK is signed with the debug key, which cannot update a release-signed install (or the reverse).
- A green Android extra means the APK built and was signed, not that it starts on a device.

## Related

[[Architecture]] · [[Desktop-Shell]] · [[Releasing]] · [[Manual-Android]]
