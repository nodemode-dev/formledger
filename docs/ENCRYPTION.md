# Encryption at rest

FormLedger can encrypt its data directory at rest with a 256-bit key that you hold outside the data directory. The wiring is ported from form.md (`internal/crypt/key.go`, `internal/cryptvfs/vfs.go`, `internal/store/store.go`, `internal/ops/encrypt.go`, `cmd/form-md/main.go`, `cmd/form-md/tool.go` and `.docs/wiki/Encryption.md`), changing only names. On a server, as in form.md, encryption is on when FormLedger is given a key and off when it is not. The desktop app makes and keeps its own key, so a desktop ledger is always encrypted (below).

**Losing the key loses the books.** There is no recovery without the key: if it is lost, the ledger cannot be read by anyone, including you. Back the key up before you put data in (see "Backing up the key").

## What is encrypted, and with what

| Data | How |
|---|---|
| `formledger.db` | Every page, in 4096-byte units, with XTS-AES-256 (`golang.org/x/crypto/xts`) tweaked by its file offset, through the `formledger-crypt` SQLite VFS (`internal/cryptvfs/vfs.go`, from form.md's `internal/cryptvfs/vfs.go`) |
| `formledger.db-wal` | The page inside every WAL frame, with its own XTS key |
| Rollback journal | Page records, with their own XTS key |
| SQLite temporary files | AES-CTR with a random key per open file; temporary storage is kept in memory |

The database, WAL and journal keys and the key check are derived from the one master key with HKDF-SHA256 (`internal/crypt/key.go`, from form.md's `internal/crypt/key.go`). `encryption.json` in the data directory records the format and a key check value, never the key. It still names `aes-256-gcm in 64 KiB chunks` for files, as form.md writes it; FormLedger keeps no uploaded files today, so nothing uses that format yet.

## What is not encrypted

- `encryption.json`, the lock file, file sizes and timestamps.
- The WAL file header and each WAL frame header, and the `-shm` file.
- Tampering is not detected as such: XTS carries no authentication tag, so a page changed on disk decrypts to noise, which SQLite reports as a damaged database.
- Anything outside the data directory: memory, network traffic (use TLS), and any snapshot you write (below).
- Copies made before encryption was turned on, and the `formledger-plain-copy-*.db` that `formledger encrypt` keeps.

## Where the key is

FormLedger looks for the key in this order:

1. `FORMLEDGER_KEY_FILE`, when set.
2. Otherwise a systemd credential named `formledger.key`, that is `$CREDENTIALS_DIRECTORY/formledger.key`, when that file exists.

With neither, the ledger is stored plain and the server says so at start: `at-rest encryption off`. The key file holds 32 bytes written as 64 hex characters or as base64.

**In the desktop app**, the app keeps its own key. When it starts its server and no `FORMLEDGER_KEY_FILE` is set, it hands the server `FORMLEDGER_KEY_HOME`, the app's own data folder (not the `~/FormLedger` books folder). The server then:

1. makes `formledger.key` in that folder once, unless the books are encrypted already (then their key is missing, see "Missing or wrong key"), readable and writable by you only (mode 0600 on macOS and Linux; on Windows the folder is under your user profile, which only your account can read), and logs `made this computer's FormLedger key` with the path and the warning that losing the key loses the books;
2. uses that same key on every later start;
3. if the books folder still holds a plain ledger from an earlier version, encrypts it before opening, keeping the plain database beside it as described in "Turning it on for an existing ledger", and logs where the copy is.

A fresh desktop install is therefore encrypted from its first database. (In this build the server side was run and checked; the shell's line that passes the folder, `engine_start::key_home` in `src-tauri/src/main.rs`, is written but the desktop app was not compiled for this version.) Where the app data folder is:

| System | Folder |
|---|---|
| macOS | `~/Library/Application Support/[app identifier]/` |
| Linux | `~/.local/share/[app identifier]/` |
| Windows | `%APPDATA%\[app identifier]\` |

The app identifier is `identifier` in `src-tauri/tauri.conf.json`, today `ai.nodemode.formledger`. Set `FORMLEDGER_KEY_FILE` before starting the app to use a key of your own instead; the app then makes none.

**Running the server yourself on a desktop**, make a key and keep it outside the data directory, readable only by you:

```
formledger keygen > ~/formledger.key && chmod 600 ~/formledger.key
FORMLEDGER_KEY_FILE=~/formledger.key formledger
```

**On a server**, keep the key readable by root only and hand it to the service as a systemd credential:

```
sudo sh -c 'umask 077; formledger keygen > /etc/formledger/formledger.key'
# in the unit:
LoadCredential=formledger.key:/etc/formledger/formledger.key
```

## Backing up the key

Copy the key file to somewhere that is not the data directory and not the same disk: a password manager or an offline drive. A backup of the data directory without the key is useless; a key kept beside the data directory protects nothing.

The key is one line of 64 hex characters, so it can be kept as text:

- **Password manager:** open the key file in a text editor (on the desktop, the `formledger.key` in the app data folder above), copy the line into a secure note, and check that the note shows the same 64 characters.
- **Offline drive:** copy the file, for example `cp ~/.local/share/[app identifier]/formledger.key /media/usb/`, and keep the drive apart from the computer.
- **To restore:** put the file back where it was with mode 0600 (`chmod 600 formledger.key`), or point `FORMLEDGER_KEY_FILE` at it.

Back the key up again only if you replace it; it never changes on its own. Every backup of the books (`~/FormLedger`) needs that key to open.

**The window tells the owner.** When the server made the key itself (`FORMLEDGER_KEY_HOME`, the desktop app) and the owner has not yet confirmed a backup, the owner sees a notice at the bottom of the window: the books are encrypted, the key file's path, that losing it loses the books, and how to back it up. It stays until the owner presses "I have backed up the key", which calls `POST /api/me/key-backed-up`; the server then writes `formledger.key.backed-up` (the time of the confirmation) beside the key, and the notice never shows again. Delete that file to see the notice again. The Setup hub always lists the same facts under Encryption: encrypted or not, the key file and whether a backup was confirmed. Only the owner sees either, and only the key's path is sent to the window, never the key. With your own `FORMLEDGER_KEY_FILE` there is no notice: you made the key, so its backup is yours. (In this build the route line in `internal/auth/module.go` and the notice's mount in `web/src/ui/app.ts` are with their owners; both were run and checked in a private copy.)

## Turning it on for an existing ledger

A key given to a plain ledger is refused, so a plain ledger is never opened as if it were encrypted:

```
a key is set but this FormLedger data directory is not encrypted: stop FormLedger and run formledger encrypt first
```

Stop FormLedger, then run:

```
FORMLEDGER_KEY_FILE=~/formledger.key formledger encrypt
```

It copies the database with `VACUUM INTO` to `formledger.db.encrypting` through the encrypting VFS, opens the copy and runs `PRAGMA integrity_check`, and only when that says `ok` renames the copy over `formledger.db` and writes `encryption.json`. If anything fails, the copy is removed and the plain database is left as it was. If the computer stops after the rename and before `encryption.json` is written, the next start (or the next `formledger encrypt`) sees that `formledger.db` is encrypted already, checks that the key opens its first page, and writes `encryption.json` again. With another key it changes nothing and says so.

Unlike form.md, the old plain database is kept. Before the swap, `formledger encrypt` writes it with `VACUUM INTO` beside the ledger as `formledger-plain-copy-YYYY-MM-DD.db` (mode 0600). It never overwrites a copy that is already there: a second copy on the same day is `formledger-plain-copy-YYYY-MM-DD-2.db`, and so on. It then prints:

```
encrypted the database; start FormLedger with the same FORMLEDGER_KEY_FILE
the old plain database was kept at: /path/to/data/formledger-plain-copy-2026-11-27.db
This copy is NOT encrypted: anyone who can read the file can read your books. Delete it or move it somewhere safe once you are sure the encrypted ledger opens.
Losing the key loses the books: without it nobody can read this ledger, not even you. Back the key file up now to a password manager or an offline drive.
```

Run on a ledger that is already encrypted with the same key, it changes nothing and says so. The plain copy is in the clear, like a snapshot: once the encrypted ledger opens with the key, delete the copy or move it somewhere as safe as the key.

## Missing or wrong key

The server exits with status 3 and logs `encryption`; no database is opened or created. The desktop app then says that the key of your books is missing or does not open them, with the server's lines below it.

| Situation | Message |
|---|---|
| Desktop app: the books are encrypted and `formledger.key` is not in the app data folder | `the key of these books is missing`, with the path where the key is expected. No new key is made. Put the backed-up key there and start again |
| Directory is encrypted, no key given | `this FormLedger data directory is encrypted: set FORMLEDGER_KEY_FILE to the key file` |
| Key does not match the directory | `the key does not match this data directory`, with the path of the key that was tried |
| Key file is not 32 bytes of hex or base64 | `the key file must hold 32 bytes as 64 hex characters or base64 (formledger keygen makes one)` |
| Key given to a plain directory | `a key is set but this FormLedger data directory is not encrypted: stop FormLedger and run formledger encrypt first` |

## The snapshot is plain by design

`formledger report snapshot` reads the ledger through the key and writes a **plain** SQLite file, so any SQLite tool can open it. With encryption on, it is the only plain route to the data. Treat every snapshot as sensitive: it holds every customer, amount and ledger line in the clear. Keep it where the ledger itself would be safe, and delete it when you are done with it.
