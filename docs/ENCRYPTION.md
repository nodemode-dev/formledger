# Encryption at rest

FormLedger can encrypt its data directory at rest with a 256-bit key that you hold outside the data directory. The wiring is ported from form.md (`internal/crypt/key.go`, `internal/cryptvfs/vfs.go`, `internal/store/store.go`, `internal/ops/encrypt.go`, `cmd/form-md/main.go`, `cmd/form-md/tool.go` and `.docs/wiki/Encryption.md`), changing only names. As in form.md, encryption is on when FormLedger is given a key and off when it is not.

**There is no recovery without the key.** If the key is lost, the ledger cannot be read by anyone, including you. Back the key up before you put data in.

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
- Copies made before encryption was turned on. `formledger encrypt` converts only the data directory.

## Where the key is

FormLedger looks for the key in this order:

1. `FORMLEDGER_KEY_FILE`, when set.
2. Otherwise a systemd credential named `formledger.key`, that is `$CREDENTIALS_DIRECTORY/formledger.key`, when that file exists.

With neither, the ledger is stored plain and the server says so at start: `at-rest encryption off`. The key file holds 32 bytes written as 64 hex characters or as base64.

**On a desktop**, as in form.md, nothing makes a key for you. Make one and keep it outside the data directory, readable only by you:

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

## Turning it on for an existing ledger

A key given to a plain ledger is refused, so a plain ledger is never opened as if it were encrypted:

```
a key is set but this FormLedger data directory is not encrypted: stop FormLedger and run formledger encrypt first
```

Stop FormLedger, then run:

```
FORMLEDGER_KEY_FILE=~/formledger.key formledger encrypt
```

It copies the database with `VACUUM INTO` to `formledger.db.encrypting` through the encrypting VFS, opens the copy and runs `PRAGMA integrity_check`, and only when that says `ok` renames the copy over `formledger.db` and writes `encryption.json`. If anything fails, the copy is removed and the plain database is left as it was. As in form.md, the plain database is not kept after a successful swap: take a copy of the data directory first if you want one, and delete it once you have checked the encrypted ledger.

## Missing or wrong key

The server exits with status 2 and logs `encryption`; no database is opened or created.

| Situation | Message |
|---|---|
| Directory is encrypted, no key given | `this FormLedger data directory is encrypted: set FORMLEDGER_KEY_FILE to the key file` |
| Key does not match the directory | `the key does not match this data directory` |
| Key file is not 32 bytes of hex or base64 | `the key file must hold 32 bytes as 64 hex characters or base64 (formledger keygen makes one)` |
| Key given to a plain directory | `a key is set but this FormLedger data directory is not encrypted: stop FormLedger and run formledger encrypt first` |

## The snapshot is plain by design

`formledger report snapshot` reads the ledger through the key and writes a **plain** SQLite file, so any SQLite tool can open it. With encryption on, it is the only plain route to the data. Treat every snapshot as sensitive: it holds every customer, amount and ledger line in the clear. Keep it where the ledger itself would be safe, and delete it when you are done with it.
