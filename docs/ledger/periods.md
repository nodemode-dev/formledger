# Fiscal years and periods

The package `internal/fiscal` keeps the company's fiscal years, their monthly periods and the period lock. It covers B-PERIOD-01, B-PERIOD-02 and B-PERIOD-04 in `docs/BEHAVIOURS.md`. Year-end closing (B-PERIOD-05) is not built yet. In the window, Go > Setup > Fiscal Years and Periods shows the years, adds one and locks or unlocks a period; the first year of new books can be added from Home.

## The model

Migration `internal/store/migrations/0006_fiscal.sql` adds two `STRICT` tables.

- `fiscal_years`: `id`, `name` (unique), `start_date`, `end_date`, `created_at`. Dates are `YYYY-MM-DD` text.
- `periods`: `id`, `fiscal_year_id`, `name`, `start_date`, `end_date`, `status` (`open` or `locked`), `locked_by` (a user id), `locked_at` (Unix milliseconds).

A new year gets one period per calendar month it touches. The first period starts on the year's start date and the last ends on its end date, so a year from 2029-01-15 to 2029-04-10 has periods `2029-01` (01-15 to 01-31), `2029-02`, `2029-03` and `2029-04` (04-01 to 04-10). A period's name is the year and month of its start, `YYYY-MM`.

## The rules

Enforced by the database itself:

- each date has the `YYYY-MM-DD` shape; a year ends after it starts; a period does not end before it starts;
- `status` is `open` or `locked`; an open period has no `locked_by` or `locked_at`, a locked one has both;
- a new year may not overlap another year; a new period must lie inside its year and may not overlap another period of that year;
- the dates of a year or a period never change after they are written.

Enforced by the service, with a readable error:

- a date is a real calendar day written `YYYY-MM-DD` (`bad_date`, 422);
- the end date is after the start date (`bad_range`, 422);
- a year is at most 18 months long (`too_long`, 422);
- the name is 1 to 64 characters and not taken (`bad_name` 422, `name_taken` 409);
- the year does not overlap another year (`year_overlap`, 409, naming that year).

The lock runs in order through the year:

- Locking a period needs every earlier period of the same year to be locked already. Otherwise the answer is `earlier_open` (409) with the names of the periods still open.
- Unlocking runs the other way: a period can be reopened only when no later period of the same year is locked (`later_locked`, 409, with their names). So the locked periods of a year are always one unbroken run from its first period.
- Locking a locked period or unlocking an open one answers `already_locked` or `already_open` (409).
- Years do not chain: locking the first period of a year does not look at the year before.

For the posting step:

- `fiscal.PeriodFor(ctx, q, date)` returns the period holding the date, or `fiscal.ErrNoPeriod` (`no_period`, 422).
- `fiscal.RequireOpen(ctx, q, date)` returns nil, `ErrNoPeriod`, or a `period_locked` error (409) whose message and data name the period.

## The routes

All answer JSON; errors answer `{"error":{"code","message"}}`.

| Route | Guard | Answer | Audit action |
|---|---|---|---|
| `GET /api/fiscal-years` | `reports.read` | `{years}` | none |
| `POST /api/fiscal-years` `{name,startDate,endDate}` | `ledger.post` | 201 `{year,periods}` | `fiscal.year_create` |
| `GET /api/periods?year=ID` | `reports.read` | `{year,periods}` | none |
| `POST /api/periods/{id}/lock` | `ledger.post` | `{period}` | `period.lock` |
| `POST /api/periods/{id}/unlock` | `ledger.post` | `{period}` | `period.unlock` |

`ledger.post` is held by the owner and the accountant only. Each change and its audit row are written in one transaction, so a change never commits without its row. The `period.unlock` row keeps who locked the period and when, in `wasLockedBy` and `wasLockedAt`.
