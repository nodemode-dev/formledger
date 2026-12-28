# Troubleshooting

Real failure modes from the CHANGELOG, the docs and the HASHOUT logs, each with its fix. Start with `GET /api/health` on the server (127.0.0.1:8340) and `./formledger check` in a source checkout.

## Running the app

| Symptom | Cause | Fix |
| --- | --- | --- |
| The server says the ledger is stored plain | No key was given | Expected without `FORMLEDGER_KEY_FILE`; for encryption run `formledger keygen`, set the key file, then `formledger encrypt` (see `docs/ENCRYPTION.md`) |
| The books cannot be opened after moving the data folder ("the key of these books is missing", or "the key does not match") | The key is missing or another one is in its place; without it nobody can read them | Put the key from your backup at the path the message names; there is no other recovery |
| "these books were last opened by a newer FormLedger" | An older version was started on books a newer one has changed | Install the newer version again; the older one changed nothing |
| SQLite reports a damaged database on an encrypted ledger | A page was changed on disk; XTS has no tag, so it decrypts to noise | Restore the data folder from a backup |
| `report snapshot`, `keygen` or `encrypt` says "FormLedger is already running on ..." | The server holds the data folder | Stop the server, run the command, start it again |
| An agent's action is refused with `consent_needs_window` | Money, delete and people actions need the owner's yes in an open window | Open the window and answer the Consent dialog |
| A posting is refused with `no_period` or `period_locked` | The date is in no fiscal year, or its period is locked | Add the fiscal year or unlock the period under Go > Setup > Fiscal Years and Periods, as the owner or accountant |
| A script's posting is refused with `consent_required` | Its app token is an agent's: made for one, or used by one over MCP | Make a write token for the script alone under Account > App tokens |
| Goods from a supplier in another currency are refused with `currency_mismatch` on account 2140 | The goods received account is in another currency | Add a liability account in the supplier's currency and choose it in Preferences > Company, while the present one is at zero |
| "FormLedger takes changes only from its own window" (`cross_origin`) | Another web page tried to change the books | Nothing was changed; use FormLedger's own window or the command line |
| An invoice cannot be cancelled (`has_allocations`) | Posted payments are allocated to it | Cancel the payments first, then the invoice |
| The integrity check (`GET /api/reports/verify`) lists entries under `documents_have_live_entries`, or an invoice could not be cancelled because its entry already was | Before v0.20.2 a document's journal entry could be cancelled on its own | Cancel the document each entry's memo names; it takes the reversal that is already there |
| A goods receipt cannot be cancelled (`stock_value_left`) | Goods of that item went out at the average cost since | Cancel the later delivery notes of the item, cancel the receipt, then deliver again |
| A purchase line with no item was refused for having no account (before v0.14.0) | A line with no item named no account | Fixed: such a line posts to 4100 (sales) or 5100 (purchases), or the `sales.income_account` and `purchase.expense_account` settings |

## The desktop app

| Symptom | Cause | Fix |
| --- | --- | --- |
| The macOS app waited about 20 seconds behind the splash (before v0.16.0) | The page had stopped telling the shell it was ready | Fixed: it says so as soon as it draws; the fallback is 6 seconds |
| The Linux AppImage crashed at start on Wayland (before v0.17.0) | The AppImage's own Wayland libraries | Fixed: it uses the system's; `FORMLEDGER_BUNDLED_WAYLAND=1` keeps the bundled ones |
| A Windows update stopped with an error while FormLedger was open (before v0.17.0) | The running server held its files | Fixed: the installer stops the server first |
| The dock's terminals did not open on Windows (before v0.18.0) | No pseudo console | Fixed with ConPTY; needs Windows 10 version 1809 or newer |
| Claude Code's colours were missing and the window logged "Applying inline style violates" (before v0.18.0) | The terminal drew without WebGL | Fixed: the terminals draw with WebGL where available |
| An export seems to vanish | The desktop app saves straight into Downloads | Look in Downloads; an existing file is never overwritten, the new one gets a free name |

## Android

| Symptom | Cause | Fix |
| --- | --- | --- |
| v0.19.0 has no APK | Its android extra stopped in Gradle with "Could not find org.jetbrains.kotlin:kotlin-stdlib:2.0.21" while Maven Central refused the build machine | Use v0.19.1, built after formcompiler v0.35.2 moved Gradle to Google's mirror |
| FormLedger says it cannot start because its key cannot be opened | The Android Keystore can no longer unwrap the data key | Nothing was replaced. The books on the device cannot be read without that key; restore from a snapshot or CSV kept elsewhere |
| A file larger than 50 MB will not save | The window hands files to the save sheet in one piece, up to 50 MB | Export a narrower range, or use the desktop app |
| The Termux agents tab shows steps | Termux is missing, or its permission or `allow-external-apps=true` is not set | Do the two steps, then Check again |
| The APK will not install over an older one | One was signed with the debug key, the other with the release key | Remove the old app first (keep a snapshot or CSV of the books) |

## Development

| Symptom | Cause | Fix |
| --- | --- | --- |
| `go build` succeeds but the window is blank | `web/dist` was not built before compiling | `./build_app --server-only`, which builds the window first |
| `npm run build` fails at once | It runs the type check first | Fix the type error `npm run check` reports |
| CI smoke fails | The server did not answer `/api/health` within 30 seconds | Run `./bin/formledger` with an empty `FORMLEDGER_DATA` and read its log |

## Related

[[Getting-Started]] · [[Security-and-Encryption]] · [[Android]]
