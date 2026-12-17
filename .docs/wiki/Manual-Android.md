# Manual: FormLedger on Android

FormLedger for Android is the same server and window as the desktop app, on Android 14 or later with a 64-bit ARM processor (arm64). The Go server runs inside the app on the device and the books stay there, encrypted. It came with v0.19.0, but that release had no APK; v0.19.1 is the first with one. It is in testing: the APK is built and signed by the release pipeline but had not been run on a device when this page was written. For how it is built, see [[Android]].

## Install

Download `formledger-<version>-android-arm64.apk` from the `vX.Y.Z` release and open it on the device; Android asks you to allow installs from the app you opened it with. If an older FormLedger was signed with a different key, remove it first (and keep a snapshot or CSV of the books, since removing the app removes its data).

## Layout

| Device | Layout |
| --- | --- |
| A wide window (1024 dp or more) with a mouse or touchpad | The desktop layout |
| A tablet (600 dp or more) | Touch-sized controls |
| A phone | One column |

The full menu row is always there and scrolls sideways when narrow. Everything else (selling, buying, stock, the ledger, reports, setup, people, the app lock) works as on a computer.

## Keys and encryption

The books are encrypted at rest. Their key and your provider keys are sealed with a key held by the Android Keystore. If Android can no longer open it, FormLedger says so and does not start, rather than make a new key and lose the books. Nothing is replaced.

## Saving and printing

Every CSV export, document PDF and snapshot is saved through Android's save sheet (ACTION_CREATE_DOCUMENT): you choose the folder and the name. Files up to 50 MB can be saved this way; a larger one says it is too large to save on this device from here. **Print** opens Android's print service.

FormLedger has no file type of its own, so it does not open files from other apps.

## Agents on Android

Terminals do not run on Android. The agent dock offers:

| Tab | What it does |
| --- | --- |
| Assistant | Chat with the provider chosen in Preferences > Assistant |
| Ollama | An Ollama server by its Server address, on a computer on your network or in Termux; **Show its models** |
| Termux agents | Claude Code, Codex, OpenCode and Grok Build installed inside Termux, each with **Start**. Without Termux or its permission it shows the two setup steps ("Allow FormLedger to run commands in Termux." and `allow-external-apps=true` in Termux); **Check again** asks once more |

## Related

[[User-Manual]] · [[Android]] · [[Manual-Agents-and-Assistant]]
