---
status: review
priority: medium
created: 2026-12-24
version: 5.1.0
systems: [LOGBOOK, CURRENCY_LICENSING]
---

# ISSUE: "New PDF Page" and the track actions discard unsaved edits on the flight record page

## 1. Problem Description

While editing a flight record, clicking More actions → New PDF Page silently throws away everything that has not been saved yet. The form jumps back to the stored values without a warning. The same happens after resetting a track, uploading a track, converting an attachment to a track, and deleting a track attachment together with its track.

These actions are independent of the Save button and give no hint that they reload the form, so typed data (times, remarks, custom fields) is lost and has to be entered again.

## 2. Current Behavior

| Step | Location (path:line) | What happens |
|---|---|---|
| 1 | `app/ui/src/components/FlightRecord/FlightRecord.jsx:19` | The form keeps the record in local state; edits exist only there until Save |
| 2 | `app/ui/src/components/FlightRecord/MenuButtons/NewPDFPageButton.jsx:17-20` | The mark is stored with its own request, then `['flight', uuid]` is invalidated |
| 3 | `app/ui/src/hooks/queries/useFlightQuery.js` | The query is active, so it refetches the record and returns new data |
| 4 | `app/ui/src/components/FlightRecord/FlightRecord.jsx:25-39` | The effect depends on `data` and replaces the whole local state with the server copy, so unsaved edits are gone |

Other actions that invalidate the same key:

- `app/ui/src/components/FlightRecord/MenuButtons/ResetTrackButton.jsx:20`
- `app/ui/src/components/FlightRecordAttachment/AddTrackButton.jsx:33`
- `app/ui/src/components/FlightRecordAttachment/ConvertAttachmentToTrackButton.jsx:22`
- `app/ui/src/components/FlightRecordAttachment/DeleteAttachmentButton.jsx:31`

## 3. Expected Behavior

An action that changes one property of the record updates that property and leaves all other unsaved edits in the form. For track actions the track and the distance come from the server.

## 4. Reproduction Conditions

- App version: 5.1.0. DB engine, settings and browser are not relevant.
- Steps:
  1. Open a saved flight record and change the remarks. Do not save.
  2. Click More actions → New PDF Page.
  3. The success message appears and the remarks are back to the stored text.
- Reproduced: no. Confirmed by reading the mutation, the query and the effect.

## 5. Affected Systems

- `docs/architecture/ARCHITECTURE_LOGBOOK.md`: flight record page, New PDF Page mark, track reset.
- `docs/architecture/ARCHITECTURE_CURRENCY_LICENSING.md`: attachment actions that change the track.

## 6. Dependency Map

- `FlightRecord` owns the state and passes `handleChange` to the form and the menu.
- The effect must keep replacing the state in three cases: first load, switching to another record, and refreshing after Save (`app/ui/src/components/FlightRecord/MenuButtons/SaveFlightRecordButton.jsx:41-47`).
- The map on the page is redrawn through the `redraw` value that the effect sets.

## 7. Root Cause Hypothesis

| # | Hypothesis | Evidence (`path:line`) | Status | What would confirm or refute it |
|---|---|---|---|---|
| H1 | Every refetch of the record overwrites the whole form state, including fields the pilot has edited | `FlightRecord.jsx:36-38` calls `setFlight({ ...data, ... })` for any new `data` | Confirmed | A component test that edits a field, changes the query data and checks the field |

## 8. Risks

- A merge that keeps too much could show stale data after Save. Saving must make the server copy the new baseline.
- Distance needs care: after a track upload it comes from the track, so a distance recalculated in the form before the upload must not win.
- Nested values (`departure`, `time`, `landings`, `custom_fields`) have to be compared by content, not by reference.

## 9. Assumptions

- Only one browser tab edits the record; concurrent editing is out of scope.

## 10. Proposed Investigation / Fix Steps

1. Keep the last server copy of the record as a baseline in `FlightRecord`.
2. When new data arrives for the same record, take the server value for every top-level property that still equals the baseline and keep the local value for those that differ. If the track changed on the server, take the track and the distance from the server.
3. For a different record, or when there is no baseline, replace the state completely, as today.
4. Put the merge into a pure helper and cover it with Vitest: edited remarks survive the page mark, a track upload updates the track and the distance, switching records resets the form, Save resets the baseline.

A smaller alternative is to stop invalidating the query in `NewPDFPageButton` and to update only the cached flag. It fixes the most visible case, but leaves the four track actions unchanged.

Complexity: low to medium. Risk: medium, because this is the main data-entry form.

**Draft CHANGELOG line** (under `## [Unreleased]` in `CHANGELOG.md` and its copy in `README.md`): `- Fix: Unsaved changes in a flight record are kept when marking a new PDF page or changing the track.`

| Pkg | Goal | New files | Modified files | Depends | Validation |
|---|---|---|---|---|---|
| P1 | Merge refetched data into the form | `app/ui/src/components/FlightRecord/helpers.jsx`, `app/ui/src/components/FlightRecord/helpers.test.jsx` | `app/ui/src/components/FlightRecord/FlightRecord.jsx` | — | `npm run test:run`, `npm run lint`, manual check of all five actions |
| P2 | Changelog | — | `CHANGELOG.md`, `README.md` | P1 | both `[Unreleased]` blocks identical |

## 11. Result

Fixed on 2026-12-24 in PR #619. There is no separate task file.

**Changes**

- The form remembers the last server copy. When new data arrives, edited values stay and all other values come from the server.
- After a track change, the track and the distance come from the server.
- If the track is removed while the route has unsaved edits, the distance is recalculated for the edited route.
- After Save, the server copy becomes the new baseline, including values the server calculates or drops. Opening another record still replaces the form completely.

**Files**

- `app/ui/src/components/FlightRecord/FlightRecord.jsx`
- `app/ui/src/components/FlightRecord/helpers.jsx`
- `app/ui/src/components/FlightRecord/helpers.test.jsx`

**Verification**

- New Vitest tests for the merge rules, plus tests of the mounted page with the real query client and router under `StrictMode`: page mark, track upload and reset, Save, a new record, switching records, and edits typed during a refetch
- Not verified: Manual check of all five actions in a browser. Please try them before merging, because this is the main data-entry form

**Changelog**

- `- Fix: Unsaved changes in a flight record are kept when marking a new PDF page or changing the track.`
