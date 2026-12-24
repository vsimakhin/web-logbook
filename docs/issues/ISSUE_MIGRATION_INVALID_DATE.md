---
status: open
priority: high
created: 2026-12-24
version: 5.1.0
systems: [DATABASE, LOGBOOK, CURRENCY_LICENSING, IMPORT]
---

# ISSUE: The app does not start after an upgrade from 4.x if one record has an invalid date

## 1. Problem Description

When a 4.x database is opened with 5.x for the first time, all dates are converted to a new format. If one flight, licence or currency rule has a date that cannot be read, the whole conversion is cancelled and the app exits. Every further start fails in the same way. The pilot has no access to the logbook until the record is corrected with an SQL tool or in the old version.

Such a date can come from normal use. If a pilot types a date that does not exist, for example `31/02/2026`, the date field passes the text `Invalid Date` to the form, and nothing checks it when the record is saved. Both 4.x and 5.1.0 behave this way.

No data is lost at startup, because the conversion runs in one transaction. Uploading such a database through Settings is worse: the current database file has already been replaced when the app exits (see §2).

## 2. Current Behavior

**How an invalid date is stored**

| Step | Location (path:line) | What happens |
|---|---|---|
| 1 | `app/ui/src/components/UIElements/DatePicker.jsx:9-11` | For a date that does not exist, the MUI picker returns an invalid dayjs object. `format()` turns it into the text `Invalid Date`, which goes into the form |
| 2 | `app/ui/src/components/FlightRecord/MenuButtons/SaveFlightRecordButton.jsx:54-60` | Save sends the form without checking the date |
| 3 | `app/handlers_flightrecord.go:73-103`, `:106-124` | The handlers store the date as received |

In 4.x the date field has the same code with the format `DD/MM/YYYY` (`git show 8b2fa8d^:app/ui/src/components/UIElements/DatePicker.jsx`). Licences, currency rules and the bulk edit of the logbook use the same component.

The import is a second source: a date in an unknown format is kept as it is (`app/ui/src/components/Import/helpers.jsx:18`; the 4.x version returns the original text as well).

**Why the app does not start**

| Step | Location (path:line) | What happens |
|---|---|---|
| 1 | `app/main.go:140` | The app opens the database at startup |
| 2 | `internal/driver/driver.go:49-56` | The stored schema version is an integer below `100`, so the data overhaul runs |
| 3 | `internal/driver/data_overhaul.go:38-53` | `convertDate` accepts an empty value, `YYYY-MM-DD` and `DD/MM/YYYY`. Anything else is an error |
| 4 | `internal/driver/data_overhaul.go:171-174`, `:344-347`, `:386-402` | One error in a flight, currency rule or licence cancels the overhaul |
| 5 | `app/main.go:141-143` | The app logs the error and exits. The version is not updated, so the next start fails again |

Error text on SQLite:

```
migration failed: invalid flight date "Invalid Date" for <uuid>: parsing time "Invalid Date" as "02/01/2006": cannot parse "Invalid Date" as "02"
```

**Database upload:** `app/handlers_db.go:36-56` closes the current database, overwrites its file with the uploaded one and only then opens it. If the uploaded 4.x database has an invalid date, the app exits, and the previous database is gone unless there is a backup.

## 3. Expected Behavior

- One unreadable date does not stop the app. All other records are converted, and the log names every record that needs attention.
- The pilot can open the affected record and correct its date.
- A date that does not exist can no longer be saved.

## 4. Reproduction Conditions

- App version: 5.1.0, any way of running it. DB engine: SQLite or MySQL. Authentication and browser are not relevant.
- Steps (on a copy of the database):
  1. In 4.x, open a flight record dated 31/01/2026 and change the month to `02` with the keyboard, so that the field shows `31/02/2026`. Save.
  2. Start 5.1.0 on this database.
- Reproduced: partly, in two separate tests.
  - Startup: yes, on SQLite. A temporary Go test stored a flight with an invalid date, stamped the schema version `45` and called `driver.OpenDB`, which failed with the error above. `5/1/2026` (without leading zeros) and `2026-01-05T00:00:00Z` fail in the same way.
  - Date field: yes, in a component test with the 5.1.0 `DatePicker`. Changing 31 January to February passed `Invalid Date` to the form.
  - Not reproduced: the complete path with a real 4.x binary, MySQL, and the database upload (read in the code only).

## 5. Affected Systems

- `docs/architecture/ARCHITECTURE_DATABASE.md`: v5 data overhaul, startup and database upload.
- `docs/architecture/ARCHITECTURE_LOGBOOK.md`: flight record form, bulk edit and the flight record API.
- `docs/architecture/ARCHITECTURE_CURRENCY_LICENSING.md`: licence dates and the "since" date of currency rules.
- `docs/architecture/ARCHITECTURE_IMPORT.md`: dates in an unknown format.

## 6. Dependency Map

- `convertDate` is used only by the overhaul: flights, currency rules and licences.
- `validateDB` runs at startup and after a database upload.
- `DatePicker` is used by the flight record page, the bulk edit, the licence form and the currency form.
- PR #617 makes the overhaul run again after the database has been used with 4.x. The "Return" button of 4.x reads dates as `DD/MM/YYYY`, so for a record already converted to `YYYY-MM-DD` it produces `Invalid Date` as well. With #617 this case also ends in the failed startup; without it, the app starts but the logbook cannot be read.

## 7. Root Cause Hypothesis

| # | Hypothesis | Evidence (`path:line`) | Status | What would confirm or refute it |
|---|---|---|---|---|
| H1 | One unreadable date cancels the conversion of the whole database | `internal/driver/data_overhaul.go:47-50`, `:171-174`; `internal/driver/driver.go:52-54` | Confirmed: reproduced on SQLite | — |
| H2 | The date field passes `Invalid Date` to the form for a date that does not exist | `app/ui/src/components/UIElements/DatePicker.jsx:10` | Confirmed: component test | — |
| H3 | The API stores any text as a date | `app/handlers_flightrecord.go:73-124` | Confirmed: there is no check in the handlers | — |
| H4 | 4.x stores `Invalid Date` in the same way | Same code in the 4.10.0 date field | Suspected | Steps 1 and 2 of §4 with a real 4.x binary |

## 8. Risks

- Continuing after an error must not hide it. Without a clear log entry the pilot would not notice that a record has no valid date.
- A record with an unreadable date does not match a date filter or a currency period, and it is not sorted by its real date. The PDF export prints the stored text (`internal/pdfexport/pdfexport.go:661-665`).
- Replacing the value with an empty date would lose the original text, which may help the pilot to find the right date (`5/1/2026`).
- Stricter checks in the API can reject requests of external clients that send other formats today.

## 9. Assumptions

- Keeping the original text is better than an empty date or a guessed one.
- Open question: should the migration also accept close variants such as `5/1/2026` or a date with a time? They are readable, but day and month could be confused. This document proposes not to guess.
- Open question: should the pilot also see a message in the app, or is the log enough?

## 10. Proposed Investigation / Fix Steps

1. In the overhaul, keep a date that cannot be read unchanged, print a warning with the table, the UUID and the value, and continue. Report the number of such records at the end. Database errors still cancel the overhaul.
2. In `DatePicker`, do not pass `Invalid Date` to the form. The invalid state has to stay visible, and Save must not silently store the previous or an empty date.
3. In the API, answer `400` with a readable message if a flight, licence or currency date is neither empty nor `YYYY-MM-DD`. This also covers the import and external clients. Check first which of these dates may be empty.
4. Add Go tests: a 4.x database with one invalid date in each table starts, the other records are converted, and the invalid value is unchanged; a second start works; the API rejects an invalid date. Add a Vitest case for the date field with 31 February.
5. Check the upgrade manually on MySQL.

Step 1 alone removes the failed startup and can be delivered first, ideally together with or before #617.

The order of the database upload (replace the file first, then check it) is a separate weakness. Checking the uploaded file before replacing the current one would deserve its own issue.

Workaround until then: correct the date in the old version, or set it with an SQL tool. The UUID is in the error message.

Complexity: low for step 1, medium for steps 2 and 3. Risk: medium, because the change is part of the data migration.

**Draft CHANGELOG line** (under `## [Unreleased]` in `CHANGELOG.md` and its copy in `README.md`): `- Fix: The app starts after an upgrade from 4.x even if a record has an invalid date, and invalid dates can no longer be saved.`

| Pkg | Goal | New files | Modified files | Depends | Validation |
|---|---|---|---|---|---|
| P1 | Keep unreadable dates and continue the migration | `internal/driver/data_overhaul_test.go` | `internal/driver/data_overhaul.go` | — | `go vet ./...`, `make test`, manual upgrade on MySQL |
| P2 | Reject invalid dates in the API | `app/dates_test.go` | `app/helpers.go`, `app/handlers_flightrecord.go`, `app/handlers_licensing.go`, `app/handlers_currency.go`, `app/handlers_import.go` | — | `go vet ./...`, `make test` |
| P3 | Do not pass invalid dates to the forms | `app/ui/src/components/UIElements/DatePicker.test.jsx` | `app/ui/src/components/UIElements/DatePicker.jsx` | — | `npm run test:run`, `npm run lint`, manual check in all four forms |
| P4 | Changelog | — | `CHANGELOG.md`, `README.md` | P1, P2, P3 | both `[Unreleased]` blocks identical |

## 11. Result

<!-- Filled when the issue is closed: the fix task (docs/tasks/_old/TASK_<NAME>.md), confirmed root cause
(`path:line`), files changed, test added, how it was verified, changelog bullet, date. If closed without a fix,
say why. -->
