# The journal

A journal entry is a dated set of debit and credit lines in one currency. Every entry is a draft, posted or cancelled (B-DOC-01). This page covers the tables, what the database itself refuses, and the draft routes. Posting and cancelling (`POST /api/journal/{id}/post` and `/cancel`) belong to the posting module and are described with it.

## Tables

Migration `internal/store/migrations/0007_journal.sql`.

`journal_entries`

| column | type | notes |
| --- | --- | --- |
| id | TEXT PK | random id |
| number | TEXT UNIQUE | empty (NULL) in a draft; given at posting |
| entry_date | TEXT | `YYYY-MM-DD` |
| period_id | TEXT, references periods | NULL in a draft; set at posting |
| memo | TEXT | default empty |
| currency | TEXT | ISO 4217 code, default `USD` |
| status | TEXT | `draft`, `posted` or `cancelled` |
| reverses_id | TEXT, references journal_entries | set on a reversal, naming the entry it reverses |
| reversed_by_id | TEXT, references journal_entries | set on a cancelled entry, naming its reversal |
| created_by, created_at | TEXT, INTEGER | user id, unix milliseconds |
| posted_by, posted_at | TEXT, INTEGER | NULL until posted |

`journal_lines`

| column | type | notes |
| --- | --- | --- |
| id | TEXT PK | random id |
| entry_id | TEXT, references journal_entries | |
| line_no | INTEGER | 1 to n, unique within the entry |
| account_id | TEXT, references accounts | |
| debit, credit | INTEGER | whole minor units, never negative, never both above zero |
| memo | TEXT | default empty |

## What the database refuses

These are triggers, so they hold whatever code writes to the tables. Each answers with the message shown.

| refused | message |
| --- | --- |
| UPDATE of a line whose entry is posted or cancelled | `journal: a line of a posted or cancelled entry cannot be changed` |
| DELETE of a line whose entry is posted or cancelled | `journal: a line of a posted or cancelled entry cannot be deleted` |
| INSERT of a line into an entry that is not a draft | `journal: a line can only be added to a draft entry` |
| DELETE of an entry that is not a draft | `journal: a posted or cancelled entry cannot be deleted` |
| any UPDATE of a posted entry other than the cancel below | `journal: a posted entry can only change to cancelled with its reversal` |
| any UPDATE of a cancelled entry | `journal: a cancelled entry cannot be changed` |

What stays allowed:

- Posting a draft: `UPDATE journal_entries SET status = 'posted', number = ?, period_id = ?, posted_by = ?, posted_at = ? WHERE id = ? AND status = 'draft'`.
- Writing a reversal: insert it as a draft with `reverses_id`, insert its lines, then post it as above.
- Cancelling a posted entry: `UPDATE journal_entries SET status = 'cancelled', reversed_by_id = ? WHERE id = ? AND status = 'posted'`, with no other column changed and `reversed_by_id` empty before.

## Routes

Amounts are JSON integers of minor units. A `debit` or `credit` written as a decimal (`12.5`) or as text (`"1250"`) answers 400 `bad_amount`. Errors answer `{"error":{"code","message"}}`.

| route | needs | does |
| --- | --- | --- |
| `GET /api/journal?status=&from=&to=&limit=&cursor=` | reports.read | entries newest first, with totals and line count, no lines; `limit` 1 to 200, default 50; answers `{entries, nextCursor}` |
| `GET /api/journal/{id}` | reports.read | one entry with its lines |
| `POST /api/journal` `{date, memo?, currency?, lines:[{account, debit, credit, memo?}]}` | ledger.draft | creates a draft, answers 201 with the entry |
| `PATCH /api/journal/{id}` `{date?, memo?, currency?, lines?}` | ledger.draft | changes a draft; `lines`, when sent, replaces every line |
| `DELETE /api/journal/{id}` | ledger.draft | deletes a draft and its lines, answers 204 |

`account` is the account code. A draft needs a valid date and at least one line, each naming an account that exists, with debit and credit not both set. A draft does not need to balance; posting checks that. PATCH or DELETE of an entry that is not a draft answers 409 `not_draft`. Each change writes an audit row: `journal.draft_create`, `journal.draft_update`, `journal.draft_delete`.
