# Security and encryption

How FormLedger decides who may do what, keeps an audit trail no one can edit, encrypts the books at rest, and keeps provider keys. The deeper notes are `docs/ROLES.md`, `docs/ENCRYPTION.md` and `SECURITY.md`.

## Layout

| Path | What lives there |
| --- | --- |
| `internal/policy/policy.go` | The one table of roles (owner, accountant, sales, purchasing, stock, viewer) and actions; `Can` |
| `internal/auth/` | Users and passwords, sessions, invitations, app tokens, dock tab tokens, the desktop claim (`desktop.go`), the key notice (`keynotice.go`) |
| `internal/audit/`, `internal/auditapi/` | The append-only audit trail and its read route (`audit.read`) |
| `internal/crypt/key.go` | The 256-bit master key and HKDF-SHA256 sub-keys; key files and `encryption.json` |
| `internal/cryptvfs/vfs.go` | The `formledger-crypt` SQLite VFS: XTS-AES-256 per 4096-byte page for the database, the WAL and the journal |
| `internal/store/encrypt.go` | Opening the store encrypted, and the `encrypt` conversion |
| `internal/formsecrets/` | The family's shared key store: OS keychain first, else an AES-GCM sealed file whose key lives in the user config folder; on Android the data key comes from the app |
| `internal/secrets/`, `internal/settings/` | Sealed settings secrets |
| `internal/userfile/` | Files only the current user can read (mode 0600 and the Windows equivalent) |
| `internal/netguard/` | An outbound HTTP client that refuses private addresses |

## How it works

1. **Roles.** Each route is mounted with `auth.Require(policy.Action, ...)`. The owner claims the copy at first start; everyone else joins by an invitation link with a role. A screen shows only the actions the role allows, but the server is what refuses.
2. **Audit.** Every change writes an audit row; the database refuses updates and deletes on that table.
3. **Encryption at rest.** With a key (`FORMLEDGER_KEY_FILE`, or a key the desktop or Android app makes, `FORMLEDGER_KEY_HOME`), every database page is encrypted with XTS-AES-256 through the VFS. `encryption.json` records the format and a key check, never the key. Without a key the books are stored plain and the server says so at start. `formledger keygen` makes a key; `formledger encrypt` converts a plain ledger and keeps a `formledger-plain-copy-*.db`.
4. **The key notice.** When the app made the key itself, the window shows where it is until the owner presses "I have backed up the key".
5. **Provider keys** for the Assistant go through `internal/formsecrets`: never logged, never in an environment variable, never in an error.
6. **App lock.** The owner can make the window ask for the owner's password whenever it opens.
7. **Own window only.** `httpx.SameOrigin` refuses every changing request that a browser marks as coming from another page (403 `cross_origin`). The command line and MCP send no such marks and pass. While the server listens on loopback, the first owner can only be made under a loopback address.

## The contract

1. A new action is a new row in `internal/policy/policy.go` and `docs/ROLES.md`, with the behaviour it serves.
2. Never write a key, a token or a password into a log, an error, the environment or a file outside `internal/userfile`.
3. Losing the key loses the books: nothing may silently make a new key where an old one cannot be read. The desktop's server and the Android shell stop rather than do so.
4. Agents never reach sign-in, set-up, unlock, invitation acceptance, the claim, app tokens or the dock's terminals (`blockedPrefixes` in `internal/agent/call.go`).
5. The server listens on loopback by default; serving other machines (`FORMLEDGER_ADDR`, with `FORMLEDGER_TLS_CERT` and `FORMLEDGER_TLS_KEY` or `FORMLEDGER_ACME_DOMAINS`) is the operator's choice.

## Gotchas

- XTS has no authentication tag: a page changed on disk decrypts to noise and SQLite reports a damaged database.
- Not encrypted: `encryption.json`, the lock file, file sizes and times, WAL headers, the `-shm` file, snapshots, and any copy made before encryption was turned on.
- A snapshot is plain by design; treat it as the books.

## Related

[[Architecture]] · [[Server-and-Modules]] · [[Manual-Setup-People-and-Security]]
