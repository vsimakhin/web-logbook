---
status: review
priority: medium
created: 2026-12-24
version: 5.1.0
systems: [LOGBOOK, SETTINGS, IMPORT]
---

# ISSUE: A new custom field does not appear in the logbook table once the table layout has been customized

## 1. Problem Description

After a pilot has changed the logbook table layout (reordered, removed or added a column), every custom field created later is missing from the logbook table. The layout editor contradicts this: it lists the new field under "Visible columns". Pressing Save there does not help, so the pilot has no hint about what to do.

The field itself works: it is shown on the flight record page and its values are stored. Only the table column is missing. The import preview uses the same table and has the same problem.

## 2. Current Behavior

| Step | Location (path:line) | What happens |
|---|---|---|
| 1 | `app/ui/src/components/Settings/LogbookLayout/LogbookLayout.jsx:98-133` | Reordering, removing or adding a column writes the complete list of visible fields to `logbook_profile.table_columns` |
| 2 | Settings → Fields & Layout | The pilot creates a custom field. The saved list is not updated |
| 3 | `app/ui/src/components/Settings/LogbookLayout/LogbookLayout.jsx:81-88` | The editor appends every column that is neither saved nor hidden, so the new field is displayed as visible. This is only local display state |
| 4 | `app/ui/src/components/Logbook/LogbookTable.jsx:165-171` | The logbook table renders only the fields in `table_columns` and silently drops everything else |

## 3. Expected Behavior

The logbook table and the layout editor agree. A column that the pilot has not explicitly removed is visible, so a new custom field appears in the table right away, after the saved columns. Columns the pilot has removed stay hidden.

## 4. Reproduction Conditions

- App version: 5.1.0. DB engine, authentication and browser are not relevant.
- Steps:
  1. Open Settings → Fields & Layout, move any column in "Logbook Table Layout" and save.
  2. Add a custom field.
  3. Open the logbook: there is no column for the new field.
  4. Return to the layout editor: the field is listed under "Visible columns". Click Save without moving anything and reload the logbook: the column is still missing.
- Workaround: move any column in the editor and save, which stores the full list again.
- Reproduced: no. Confirmed by reading both components.

## 5. Affected Systems

- `docs/architecture/ARCHITECTURE_LOGBOOK.md`: logbook table columns.
- `docs/architecture/ARCHITECTURE_SETTINGS.md`: `logbook_profile` and the layout editor.
- `docs/architecture/ARCHITECTURE_IMPORT.md`: the import preview reuses `LogbookTable`.

## 6. Dependency Map

- `useSettings` exposes `logbookProfile.tableColumns` but not `table_hidden_columns` (`app/ui/src/hooks/useSettings.jsx:290-294`), so `LogbookTable` cannot tell a removed column from an unknown one.
- `LogbookTable` is used by the logbook page and by `app/ui/src/components/Import/ImportTable.jsx`.
- New standard columns added in a future release would be hidden in the same way for every pilot with a saved layout.

## 7. Root Cause Hypothesis

| # | Hypothesis | Evidence (`path:line`) | Status | What would confirm or refute it |
|---|---|---|---|---|
| H1 | The editor and the table treat columns missing from `table_columns` differently: the editor shows them, the table drops them | `LogbookLayout.jsx:81-88` against `LogbookTable.jsx:165-171` | Confirmed | — |

Background: commit `8f23847` made the table drop unlisted columns, so that removed columns really disappear. The list of removed columns was already stored in `table_hidden_columns`, but the table does not use it.

## 8. Risks

- Pilots who have a saved layout and created custom fields afterwards will see these columns after the update. This is the intended result, but it changes what they see.
- Removed columns must stay hidden. The editor always writes `table_columns` and `table_hidden_columns` together (`LogbookLayout.jsx:113-121`), and a profile upload replaces both.
- No data migration is needed.

## 9. Assumptions

- New columns belong at the end of the table, as in the editor, not next to their category.

## 10. Proposed Investigation / Fix Steps

1. Move the column resolution of the editor into a pure helper, for example `resolveVisibleColumns(columns, savedOrder, hiddenColumns)`: saved order first, then every column that is neither saved nor hidden.
2. Expose `tableHiddenColumns` in `logbookProfile` (`useSettings`).
3. Use the helper in both `LogbookTable` and `LogbookLayout`, so that they cannot diverge again.
4. Add Vitest cases: no saved layout, saved order, removed column, new custom field, saved field that no longer exists.

Complexity: low. Risk: low.

**Draft CHANGELOG line** (under `## [Unreleased]` in `CHANGELOG.md` and its copy in `README.md`): `- Fix: New custom fields are shown in the logbook table even if the table layout was customized before.`

| Pkg | Goal | New files | Modified files | Depends | Validation |
|---|---|---|---|---|---|
| P1 | Shared column resolution | — | `app/ui/src/components/Logbook/helpers.jsx`, `app/ui/src/components/Logbook/helpers.test.jsx`, `app/ui/src/components/Logbook/LogbookTable.jsx`, `app/ui/src/components/Settings/LogbookLayout/LogbookLayout.jsx`, `app/ui/src/hooks/useSettings.jsx` | — | `npm run test:run`, `npm run lint`, manual check of the steps in §4 |
| P2 | Changelog | — | `CHANGELOG.md`, `README.md` | P1 | both `[Unreleased]` blocks identical |

## 11. Result

Fixed on 2026-12-24 in PR #618. There is no separate task file.

**Changes**

- One helper, `resolveVisibleColumns`, decides the visible columns for both the table and the editor: saved columns first, then every column that was neither saved nor removed.
- Custom fields with an empty category, or with spaces around it, now get a column. Before, the editor listed them but the table never showed them.
- A field can no longer end up in two columns or two column groups, for example when two standard headers have the same custom name.

**Files**

- `app/ui/src/components/Logbook/helpers.jsx`
- `app/ui/src/components/Logbook/helpers.test.jsx`
- `app/ui/src/components/Logbook/LogbookTable.jsx`
- `app/ui/src/components/Settings/LogbookLayout/LogbookLayout.jsx`
- `app/ui/src/hooks/useSettings.jsx`
- `app/ui/src/hooks/useSettings.test.jsx`

**Verification**

- New Vitest cases for the column rules, the category rule, duplicates and `useSettings`
- Not verified: Manual check in a browser

**Changelog**

- `- Fix: New custom fields are shown in the logbook table even if the table layout was customized before.`
- `- Fix: Custom fields without a category are shown in the logbook table under "Custom".`
