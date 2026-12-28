# Posting and cancelling journal entries

Package `internal/posting`. A journal entry is written as a draft (the journal module), then posted or cancelled here. Both actions need the `ledger.post` right.

## Routes

| Route | Body | Answer |
| --- | --- | --- |
| `POST /api/journal/{id}/post` | none | the posted entry |
| `POST /api/journal/{id}/cancel` | `{date?, memo?}`, optional | `{entry, reversal}` |

A refusal by a check answers 422 with `{"error":{"code","message"}}`. An unknown entry answers 404 `entry_not_found`; a cancel date that is not a real `YYYY-MM-DD` date answers 400 `bad_date`. A caller without the right gets 401 or 403 from the auth layer.

## One transaction

Posting runs in one transaction on the single writer connection: load the entry, run every check, take the next number, set `status`, `number`, `period_id`, `posted_by` and `posted_at`, and write the audit row `journal.post`. If any step fails the whole transaction rolls back, the number included, and nothing in the books changes. The only trace a refusal leaves is one audit row with the same action, outcome `refused` and the refusal's code and message.

## The checks, in order

| Code | Refused when |
| --- | --- |
| `entry_not_found` (404) | no entry has that id |
| `not_draft` | the entry is already posted or cancelled |
| `too_few_lines` | the entry has fewer than two lines |
| `line_sides` | a line has an amount on both sides or on neither |
| `total_too_large` | the totals would not fit in a 64-bit integer |
| `unbalanced` | total debit is not equal to total credit; the message gives both totals and the difference in minor units |
| `zero_total` | the total is zero |
| `account_missing` | a line's account does not exist |
| `account_inactive` | a line's account is inactive |
| `account_is_group` | a line's account is a group account |
| `currency_mismatch` | a line's account has another currency than the entry |
| `no_period` | the entry's date falls in no period of any fiscal year |
| `period_locked` | the period the date falls in is locked; the message names it |

The first check that fails decides the answer. Account checks run line by line.

## Numbering

A posted entry gets a number such as `JE-2026-000001`: the prefix `JE`, the year in which the entry's fiscal year starts, and a six-digit counter. Each fiscal year has its own series in the `number_series` table (migration `0008_numbering.sql`). The number is taken inside the posting transaction, so a refused or failed posting gives no number back and leaves no gap, and the single writer connection means two postings at the same time still get consecutive numbers. Database triggers let a series move forward by exactly one and never be deleted, so a number is never skipped or reused, also after its entry is cancelled. Drafts have no number.

When two fiscal years start in the same calendar year, for example a short first year and the year after it, the first keeps the plain year and the later one adds its starting month: `JE-2026-000001` and `JE-2026-07-000001`. If two years ever start in the same month, the later one adds the day as well. A series keeps the label it began with.

## Cancelling

Only a posted entry can be cancelled, and not one that is itself a reversal or is already cancelled (codes `not_posted`, `is_reversal`, `already_cancelled`). Cancelling is also refused with `period_locked` when the original's period has been locked since it posted.

An entry that belongs to a posted document (a sales or purchase invoice, a goods receipt, a delivery note, a payment received or made) is refused here with `belongs_to_document`, naming the document: cancel the document, and its entry is reversed with it. Otherwise the document would still count as posted while the ledger no longer held it.

A cancellation is never dated before what it cancels: an earlier date is refused with `reversal_before_entry`, here and for every document. The window sends the day of the person's own computer (or the document's day, if that is later) with every cancellation, so the server's US Eastern day is used only by callers that give no date.

In one transaction, cancelling:

1. writes a new entry as a draft, with the same currency and lines but debit and credit swapped, `reverses_id` set to the original, dated with the date asked for, or, when none is given, with today (US Eastern) or the original's own day if that is later, and with the memo asked for or `Reversal of <number>`;
2. posts that entry with every check above, so its date must fall in an open period and it gets its own number from its own date's fiscal year;
3. marks the original `cancelled` with `reversed_by_id` set to the reversal;
4. writes the audit row `journal.cancel` naming both numbers.

The original and its lines stay in the books. Together the two entries net to zero on every account. Because the reversal passes every posting check, an account that has become inactive or a group since the original posted must be made active again before the entry can be cancelled.

## Posting from a document: PostNew and ReverseIn

Documents that carry ledger lines (a sales invoice, a payment received) post through two functions of `internal/posting` that run inside the caller's own transaction, so the document's own change, its number and its audit row commit or roll back together with the journal entry.

- `PostNew(ctx, tx, NewEntry{Date, Memo, Currency, Lines []NewLine{AccountID, Debit, Credit, Memo}}, actor)` inserts a draft entry with its lines, numbered 1 to n in the order given, and posts it with every check above and the next `JE` number. It answers the posted entry. An empty currency means `USD`; a date not written `YYYY-MM-DD` is `bad_date` (400). An entry made for a document passes exactly what a hand-made entry passes and is refused with the same codes.
- `ReverseIn(ctx, tx, entryID, actor, date, memo)` is the cancelling described above, steps 1 to 3, inside the caller's transaction. It answers the posted reversal.
- `ReverseForDocument(ctx, tx, entryID, actor, date, memo)` is what the documents call. It is `ReverseIn`, except that an entry which already has a reversal (books from before version 0.20.2, where a document's entry could be cancelled on its own) keeps that reversal and nothing new is written, so the document can still be cancelled and the books agree again. A delivery note or a goods receipt then dates its stock moves with that reversal.

Neither writes a `journal.post` or `journal.cancel` audit row: the calling document writes its own (for example `invoice.post`). `POST /api/journal/{id}/cancel` itself runs through `ReverseIn` and then writes `journal.cancel`, so a hand-made cancel and a document's cancel share one path.

## What the database itself refuses

Migration `0007_journal.sql` (the journal module) keeps posted entries fixed: a line of a posted or cancelled entry cannot be changed or deleted, lines can only be added to a draft, and the only change allowed to a posted entry is to `cancelled` with `reversed_by_id`. A direct `UPDATE` of a posted line fails inside SQLite, whatever program sends it.
