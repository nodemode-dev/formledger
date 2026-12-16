# FormLedger for Android

The Android app is the same server and the same window as the desktop app. The Go server is cross-compiled for `android/arm64` (cgo against the NDK, API 34, so host names resolve through Android's resolver), ships inside the APK as `lib/arm64-v8a/libformledger_server.so` and runs as its own process on `127.0.0.1:8340`; an Android WebView shows its window. Android 14 (API 34) and newer, `arm64-v8a`.

Build from the repository root:

```
export ANDROID_SDK_ROOT=/path/to/sdk NDK_HOME=/path/to/sdk/ndk/28.2.13676358
setup/build_android            # release-dist/formledger-<version>-android-arm64.apk
```

Signing: the family's release key when `FORMAI_ANDROID_KEYSTORE`, `FORMAI_ANDROID_KEYSTORE_PASSWORD`, `FORMAI_ANDROID_KEY_ALIAS` and `FORMAI_ANDROID_KEY_PASSWORD` are set (FormPDF's `FORMPDF_ANDROID_*` names still work), Android's debug key otherwise.

## What runs where

| Part | File |
| --- | --- |
| Starts the server, hands it the data key on standard input, reads its address and window key | `Engine.kt` |
| The WebView, the form factor (`window.__FORM_PLATFORM__`), the save sheet, printing and the Termux bridge calls | `MainActivity.kt` |
| Bytes from the window to the place the save sheet chose | `Files.kt` |
| The data key, wrapped by an Android Keystore key (shared, unchanged but for its package line) | `SecretKey.kt` |
| Claude Code, Codex, OpenCode and Grok Build in Termux (shared) | `Termux.kt` |
| The engine's address for other Form apps signed with the same key (shared) | `EngineProvider.kt` |

## Keys

`FormSecretKey.load(context, "formledger-secrets")` unwraps the 32-byte data key; `Engine.kt` writes it in hex as the first line of the server's standard input (`FORMLEDGER_KEY_PIPE=1`) and wipes its copy. The server seals provider keys and the ledger's at-rest key with it in `files/formledger/secrets.sealed`; no key file exists on the device. If the key cannot be unwrapped, the start stops with the plain sentence and nothing is replaced.

## Not on Android

Terminals do not run on Android; the agent dock offers the Assistant, Ollama by its address and the agents Termux reports instead. FormLedger has no document type of its own, so it registers no VIEW or SEND filter; every export, PDF and snapshot is saved through Android's save sheet.
