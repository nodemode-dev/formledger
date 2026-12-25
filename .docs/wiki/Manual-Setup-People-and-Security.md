# Manual: Setup, people and security

The lists that every document draws on, the people who may use the books and what each may do, app tokens, the app lock, and encryption at rest. Deeper notes: `docs/selling/customers.md`, `docs/selling/items.md`, `docs/selling/tax.md`, `docs/buying/suppliers.md`, `docs/ROLES.md` and `docs/ENCRYPTION.md`.

## Setup lists

**Go > Setup > All Setup**, or Setup at the foot of the sidebar. Each list has **New** and a small form to add one or edit the opened row; **Save** keeps it ("Nothing has changed." when nothing did). Linked accounts and tax rates are typed as codes. The lists have no delete, because the server keeps every record a document may point to; untick Active instead. Code, Currency and the linked account are set when a record is made and cannot change afterwards.

| List | Main fields |
| --- | --- |
| Customers | Code, Name, Currency, Email, Phone, Address, Tax id, Terms (days), Receivable account, Active |
| Suppliers | Code, Name, Currency, Email, Phone, Address, Tax id, Terms (days), Payable account, Active |
| Items | Code, Name, Description, Unit, Sale price, Currency, Income account, Tax rate, Purchase price, Stocked (receipts and deliveries count it), Active; other inventory and cost accounts than the usual ones are set on the command line |
| Tax rates | Code, Name, Rate (basis points: 800 is 8%), Payable account |
| Warehouses | Code, Name |
| Chart of accounts | Code, Name, Type, Parent, Group account, Cash or bank account (see [[Manual-Ledger-and-Reports]]) |
| Fiscal years and periods | Name, First day, Last day; Lock and Unlock for the months (see [[Manual-Ledger-and-Reports]]) |

New books have no accounts and no fiscal year, and nothing can be posted until they do. Home then shows **Set up the books** to the owner and the accountant: choose the first and last day of your fiscal year and the currency of the accounts, and press the button. It adds a starter chart of accounts and the year. An account keeps its currency for good.

## People and roles

Every user has one role. The owner is the person who claimed this copy, and invites the others.

| Role | May |
| --- | --- |
| owner | Everything, including people, settings and the app lock |
| accountant | Draft and post in every book, read the audit trail and reports |
| sales | Draft sales documents and read reports; cannot post |
| purchasing | Draft purchase documents and read reports; cannot post |
| stock | Draft stock documents and read reports; cannot post |
| viewer | Read reports only |

To invite someone: open **Account** (from the user chip's menu, or FormLedger > Account on a Mac), under People choose a **Role** and press **Invite**, then **Copy link** and send it. Anyone with the link can join with that role (**Join these books**), so send it privately; **Withdraw** cancels an open invitation. A screen shows only the actions your role allows.

Every change is written to an audit trail that the database will not let anyone edit; the owner and accountants can read it.

## App tokens

Account > App tokens: **Make token** with a Name and a Scope: read, write, or "write, for an agent", with which posting, cancelling and deleting wait for your yes in the window. The token is shown once: **Copy token** and keep it. **Revoke** ends it.

## The app lock

Preferences > Security > App lock: "Ask for the owner's password when the window opens". With it on, the window opens on Locked and asks for the owner's password (**Unlock**). Only the owner can turn it on or off.

## Encryption at rest

When the server has a key, every page of the database is encrypted on disk. The desktop and Android apps make and keep their own key; a server you run yourself encrypts when you give it a key file (`formledger keygen`, then `FORMLEDGER_KEY_FILE`), and `formledger encrypt` converts an existing ledger. Without a key the books are stored plain and the server says so when it starts.

When FormLedger made the key, a notice says "Your books are encrypted. Back up the key." and where it keeps it. Back it up, then press **I have backed up the key**. Losing the key loses the books: nobody, including you, can read them without it. If you move to a new computer, bring the key as well as the books: without it FormLedger does not start, makes no new key, and says where to put the one you backed up. A snapshot you write is never encrypted.

## Sign out

The user chip at the foot of the sidebar opens a menu with Account, Preferences, System theme, Light, Dark and **Sign out**. Signing in again needs the email and password.

## Related

[[User-Manual]] · [[Security-and-Encryption]] · [[Manual-Agents-and-Assistant]]
