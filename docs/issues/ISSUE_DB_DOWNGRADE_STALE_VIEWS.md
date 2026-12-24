---
status: review
priority: high
created: 2026-12-24
version: 5.1.0
systems: [DATABASE, LOGBOOK, PDF_EXPORT]
---

# ISSUE: The logbook cannot be read after running an older version and returning to the current one

## 1. Problem Description

If a pilot starts an older release (4.x, or a 5.0.0 pre-release up to beta2) on a database that 5.1.0 has already upgraded, and then goes back to 5.1.0, the logbook, single flight records and the PDF export stop loading. The old release leaves its own database views behind, and the current one does not notice that they need to be recreated.

Restarting does not help: the state is permanent until the next schema change or a manual repair. Records are not deleted, but the app looks broken. Flights entered in 4.x in the meantime also stay in the old date and time format.

## 2. Current Behavior

| Step | Location (path:line) | What happens |
|---|---|---|
| 1 | `internal/driver/driver.go:149-156` | 5.1.0 has upgraded the database and appended version `107` to `metadata` |
| 2 | older binary | It reads the newest `metadata` row, sees a version other than its own, recreates **its** views and appends its own lower version, for example `103` or `45` |
| 3 | `internal/driver/driver.go:98-147` | 5.1.0 starts again. `getSchemaVersion` returns the **highest** version of all rows, which is still `107` |
| 4 | `internal/driver/driver.go:49-58` | `107` equals `schemaVersion`, so neither the data overhaul nor the reconciliation runs |
| 5 | `internal/models/flightrecords.go:38`, `:139`, `:181` | The queries select `new_pdf_page` from `logbook_view`, but the old view has no such column, so they fail |

The affected methods are `GetFlightRecordByID`, `GetFlightRecords` and `GetFlightRecordsForExport`.

## 3. Expected Behavior

After returning to the current version, the app detects that an older version has touched the database, recreates its views, converts records written in the old format and works normally.

## 4. Reproduction Conditions

- App versions: 5.1.0 plus an older release with schema `103` or lower. Releases with schema `104` to `106` already have `new_pdf_page` in their view.
- DB engine: SQLite or MySQL, any settings and browser.
- Steps (on a copy of the database):
  1. Start 5.1.0 and stop it.
  2. Start a 4.x release on the same database and stop it.
  3. Start 5.1.0 again and open the logbook.
- Reproduced: no. Confirmed by reading the control flow of the current version check and of the check used up to commit `20839ca`.

## 5. Affected Systems

- `docs/architecture/ARCHITECTURE_DATABASE.md`: schema version check, view recreation, v5 data overhaul.
- `docs/architecture/ARCHITECTURE_LOGBOOK.md`: logbook list and flight record page.
- `docs/architecture/ARCHITECTURE_PDF_EXPORT.md`: the export reads the same view.

## 6. Dependency Map

- `getSchemaVersion` is used only by `validateDB`, which runs on every start and after a database upload.
- `logbook_view` is read by the logbook, statistics, map, currency, persons, aircraft and export code, so a stale view affects most pages.

## 7. Root Cause Hypothesis

| # | Hypothesis | Evidence (`path:line`) | Status | What would confirm or refute it |
|---|---|---|---|---|
| H1 | The highest stored version is treated as the current one, so a later stamp by an older binary is ignored | `internal/driver/driver.go:125-127` keeps the highest version, `:58` compares it with `schemaVersion` | Confirmed by control flow | A test that stamps `103` after `107`, replaces `logbook_view` with one without `new_pdf_page` and reopens the database |
| H2 | The same check makes a binary reconcile on **every** start when the database carries a higher version than its own | Its own stamp never becomes the highest, so `:58` stays true and `:89` appends another row each time | Confirmed by control flow | A test that stamps a higher version and counts `metadata` rows after two starts |

Background: commit `72b2b48` introduced the "highest version" rule to replace `ORDER BY created_at DESC`, which sorted dates in mixed formats as strings. The rule solved that problem but lost the information about which version ran last.

## 8. Risks

- A wrong version check can skip or repeat the v5 data overhaul. The overhaul is written to be re-runnable: ISO dates and numeric times pass through unchanged (`internal/driver/data_overhaul.go:38-74`).
- Very old databases contain dotted versions (`2.0.3`) and `created_at` values in two formats, which must keep working.
- An unparsable `metadata` row is skipped today and must stay harmless.

## 9. Assumptions

- `metadata.id` reflects the insertion order: it is an auto-increment key on MySQL and an integer primary key on SQLite, and the app never deletes rows from the table.
- Open question: is going back to an older version supported at all? If not, a clear startup message could replace the automatic repair.

## 10. Proposed Investigation / Fix Steps

1. Determine the current version from the most recently inserted valid row (`ORDER BY id DESC`) instead of the highest one. This keeps the fix from `72b2b48`, because `created_at` is still not used for sorting, and it also resolves H2.
2. Leave the rest of `validateDB` as it is: a different version triggers the reconciliation, and an integer version below `100` triggers the overhaul.
3. Add Go tests in `internal/driver`:
   - `107` followed by `103` with an old `logbook_view`: the view is recreated and has `new_pdf_page`;
   - `107` followed by `45` with one `H:MM` record: the record is converted;
   - a higher version stored first: the second start does not append another row;
   - dotted and invalid versions are handled as before.
4. No `schemaVersion` bump is needed, because databases already in this state are detected by the new rule.

Workaround until then: restore the backup taken before the older version was started.

Complexity: low. Risk: medium, because the check guards the data migration.

**Draft CHANGELOG line** (under `## [Unreleased]` in `CHANGELOG.md` and its copy in `README.md`): `- Fix: The logbook loads correctly after switching back from an older app version.`

| Pkg | Goal | New files | Modified files | Depends | Validation |
|---|---|---|---|---|---|
| P1 | Use the last stamped version | `internal/driver/driver_test.go` | `internal/driver/driver.go` | — | `go vet ./...`, `make test`, manual 4.x round trip on a copy |
| P2 | Changelog | — | `CHANGELOG.md`, `README.md` | P1 | both `[Unreleased]` blocks identical |

## 11. Result

Fixed on 2026-12-24 in PR #617. There is no separate task file.

**Changes**

- `getSchemaVersion` returns the most recently stored valid version (`ORDER BY id DESC`) instead of the highest one. A stamp left by an older release now triggers the reconciliation, which recreates the views and converts old-format records.
- This also stops the app from reconciling on every start when the database once carried a higher version.
- No `schemaVersion` bump. Databases already in this state are repaired at the next start.

**Files**

- `internal/driver/driver.go`
- `internal/driver/driver_test.go`

**Verification**

- New `internal/driver/driver_test.go`: stale views after a downgrade, conversion of old records, no repeated stamps, and dotted, invalid and mixed versions
- Smoke test with the built binary: replaced the view and stamped `103` after `107`. The logbook loads again, and a second start adds no row
- Not verified: A round trip with a real 4.x binary
- Not verified: MySQL

**Changelog**

- `- Fix: The logbook loads correctly after switching back from an older app version.`
