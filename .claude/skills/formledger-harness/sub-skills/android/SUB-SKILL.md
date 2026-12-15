---
name: android
description: "FormLedger's Android build for agents changing it: the Go server cross-compiled for android/arm64 and shipped as libformledger_server.so, the Kotlin shell in android/, the Keystore-wrapped data key handed in on standard input, the save sheet and print bridge, the form factor the window reads, the shared Termux.kt, SecretKey.kt and EngineProvider.kt, and setup/build_android. Use when a change touches android/, setup/build_android, web/src/android.ts, the key pipe or anything that must behave differently on Android."
---

# FormLedger on Android (for changes)

## Purpose

Change the Android build without breaking the key rule, the shared files or the desktop app.

## Layout

| Path | Holds |
| --- | --- |
| `setup/build_android [VERSION]` | Builds `web/dist`, the server with the NDK (`GOOS=android GOARCH=arm64 CGO_ENABLED=1`, API 34), the notices, then `assembleRelease`; writes `release-dist/formledger-[version]-android-arm64.apk` |
| `android/app/src/main/java/ai/nodemode/formledger/Engine.kt` | Starts `libformledger_server.so serve` with `FORMLEDGER_DESKTOP=1`, `FORMLEDGER_KEY_PIPE=1`, `FORMLEDGER_ADDR=127.0.0.1:8340`; reads the window key and ready lines |
| `MainActivity.kt` | WebView, `window.__FORM_PLATFORM__`, the `FormledgerAndroid` bridge: Termux, `saveFile`, `print` |
| `Files.kt` | Writes saved bytes to the URI the save sheet chose, 50 MB cap |
| `SecretKey.kt`, `Termux.kt`, `EngineProvider.kt` | Shared family files: copy unchanged except the package line; fixes go to the shared copy first |
| `cmd/formledger/keys.go` | `openKeys` and `androidLedgerKey`: the key store and the ledger's at-rest key on Android |
| `web/src/android.ts`, `web/src/ui/save-file.ts` | The window's side of the bridge; every save on Android goes through the save sheet |

## Rules

1. The data key arrives only as the first line of standard input. Never put it in the environment, a file or a log. A missing or bad key stops the start; nothing makes a new key over existing data.
2. `EngineProvider.clear()` on stop, failed start and unexpected exit.
3. No custom permission in the manifest. Only `content:` URIs, with a size cap, if a VIEW or SEND filter is ever added; FormLedger has none today because it has no document type.
4. Terminals are refused on Android (`internal/dock/guard.go`); the dock offers Assistant, Ollama by address and Termux agents.
5. Compile check: `cd android && FORMAI_ANDROID_ALLOW_MISSING_BINARIES=1 ./gradlew :app:compileReleaseKotlin` under the build lock, then delete `android/.gradle`, `android/build` and `android/app/build`.
