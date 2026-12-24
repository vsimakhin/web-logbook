---
status: open
priority: high
created: 2026-12-24
version: 5.1.0
systems: [DATABASE, LOGBOOK]
---

# ISSUE: Creating a custom field fails on databases created before v5

## 1. Problem Description

On a database whose `custom_fields` table was created before schema `103`, saving a new custom field fails with a database error. The pilot cannot add any custom field; existing fields keep working and can still be edited or deleted.

Every upgraded installation is affected as soon as its table predates schema `103` (the table was introduced in the 3.x line, commit `1407f99`). Fresh v5 installations are not affected, which is why the problem is easy to miss in development. No data is lost.

## 2. Current Behavior

| Step | Location (path:line) | What happens |
|---|---|---|
| 1 | `app/ui/src/components/Settings/CustomFields/CustomFieldModal.jsx` | The pilot fills in the form and clicks Save, which sends the new field to `/api/custom-fields` |
| 2 | `app/handlers_custom_fields.go` (`HandlerApiCustomFieldNew`) | The body is decoded, a UUID is generated and `InsertCustomField` is called |
| 3 | `internal/models/custom_fields.go:48-60` | The `INSERT` lists `uuid, name, description, category, type, stats_function, pdf_header, pdf_category` only |
| 4 | database | The old table still has `size_xs`, `size_md`, `size_lg` and `display_order`, all `NOT NULL` without a default, so the row is rejected |
| 5 | `app/handlers_custom_fields.go` | `handleError` answers 500 with the driver message, which the UI shows as an error notification |

Error text on SQLite:

```
constraint failed: NOT NULL constraint failed: custom_fields.size_xs (1299)
```

On MySQL in strict mode the expected message is `Field 'size_xs' doesn't have a default value`. Non-strict MySQL stores `0` and the insert succeeds.

## 3. Expected Behavior

A custom field can be created on every supported database, no matter which version created it. Existing custom fields and the values stored in flight records stay unchanged.

## 4. Reproduction Conditions

- App version: 5.1.0 (schema `107`), any way of running it.
- DB engine: SQLite, or MySQL in strict mode. The `custom_fields` table must have been created by a version with a schema lower than `103`.
- Settings and browser: not relevant.
- Steps:
  1. Start a 4.x release on an empty folder so that it creates the database, then stop it.
  2. Start 5.1.0 on the same database and let the migration finish.
  3. Open Settings → Fields & Layout, add a custom field and save it.
- Reproduced: yes, on SQLite at the database level. A throwaway test opened databases with the old table layout, stamped `45`, `103` and `105`, through `driver.OpenDB` and called `InsertCustomField`; the insert failed with the error above. Not reproduced through the UI or on MySQL.

## 5. Affected Systems

- `docs/architecture/ARCHITECTURE_DATABASE.md`: additive schema reconciliation (`validateDB`, `initTable`), handling of columns removed from a table definition.
- `docs/architecture/ARCHITECTURE_LOGBOOK.md`: custom-field management.

## 6. Dependency Map

- `InsertCustomField` is called only by `HandlerApiCustomFieldNew`.
- `initTable` → `ensureColumnsExist` runs for every table in `validateDB` (`internal/driver/driver.go:62-75`), so a change there touches all tables, on both engines.
- `GetCustomFields` feeds the logbook table, the flight record form, statistics, PDF export and import mapping. None of them reads the four old columns.

## 7. Root Cause Hypothesis

| # | Hypothesis | Evidence (`path:line`) | Status | What would confirm or refute it |
|---|---|---|---|---|
| H1 | Columns removed from the definition stay in existing databases, and they are `NOT NULL` without a default | Commit `9bb8263` removed `size_xs`, `size_md`, `size_lg` and `display_order` from the definition; `ensureColumnsExist` only adds missing columns (`internal/driver/db_operations.go:137-184`); the current definition is `internal/driver/db_structure.go:147-156` | Confirmed: the insert fails on a table with the old layout | — |

## 8. Risks

- Reconciliation runs only when the stored schema version differs from `schemaVersion` (`internal/driver/driver.go:58`). Databases already stamped `107` are affected too, so the fix needs a new `schemaVersion`; gating it on "version lower than 103" would miss them.
- Dropping the columns is destructive for data that v5 no longer uses (the former form sizes and display order). A 4.x binary would not start cleanly on such a database, because it cannot add a `NOT NULL` column without a default back on SQLite. Going back from v5 to 4.x is already unsafe, since times and dates are stored in a new format.
- SQLite validates views when a column is dropped, so a broken leftover view from an old release could make the statement fail. The step should run after the views are recreated.
- MySQL and SQLite must both be covered; both support `ALTER TABLE ... DROP COLUMN`.

## 9. Assumptions

- Nobody reads the four old columns through an external tool.
- Open question: should a failed column drop stop the startup, like a failed `ADD COLUMN` does today, or only be logged?

## 10. Proposed Investigation / Fix Steps

1. Give `Table` a list of removed columns (for `custom_fields`: `size_xs`, `size_md`, `size_lg`, `display_order`).
2. During reconciliation, drop each listed column that still exists, using a new query template for both engines.
3. Bump `schemaVersion` to `108` so that databases stamped `103` to `107` are repaired at the next start.
4. Add a Go test in `internal/driver` that opens databases with the old table layout and different stamped versions, then checks that the columns are gone, the old rows survive and `InsertCustomField` works. Add a second test that a fresh database and a repeated start are unaffected.
5. Check the change manually on MySQL, which the Go tests do not cover.

Alternative considered: add defaults to the old columns instead of dropping them. MySQL can do this with `MODIFY`, but SQLite would need a table rebuild, so dropping is simpler.

Complexity: low to medium. Risk: medium, because it changes the shared reconciliation code.

**Draft CHANGELOG line** (under `## [Unreleased]` in `CHANGELOG.md` and its copy in `README.md`): `- Fix: Custom fields can be created again on databases upgraded from earlier versions.`

| Pkg | Goal | New files | Modified files | Depends | Validation |
|---|---|---|---|---|---|
| P1 | Drop removed columns, bump the schema version | `internal/driver/legacy_columns_test.go` | `internal/driver/db_operations.go`, `internal/driver/db_structure.go`, `internal/driver/driver.go` | — | `go vet ./...`, `make test`, manual start on MySQL |
| P2 | Changelog | — | `CHANGELOG.md`, `README.md` | P1 | both `[Unreleased]` blocks identical |

## 11. Result

<!-- Filled when the issue is closed: the fix task (docs/tasks/_old/TASK_<NAME>.md), confirmed root cause
(`path:line`), files changed, test added, how it was verified, changelog bullet, date. If closed without a fix,
say why. -->
