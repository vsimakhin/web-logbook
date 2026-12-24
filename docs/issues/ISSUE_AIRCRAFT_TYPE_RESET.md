---
status: review
priority: medium
created: 2026-12-24
version: 5.1.0
systems: [AIRCRAFT_AIRPORTS, LOGBOOK]
---

# ISSUE: Changing an aircraft type is reverted if the registration was logged under several types

## 1. Problem Description

If the same registration appears in the logbook with different aircraft types, for example `A320` and `A20N`, changing its type on the Aircrafts page may have no visible effect. The app reports success, but the list still shows another type.

The flight records with the old type are updated, so the logbook and the aircraft list no longer agree. The type from the list is also used for the aircraft categories, which feed filters, statistics and currency rules.

Registrations logged under a single type are not affected. Several types for one registration usually result from typing differences, a re-registered aircraft or an import.

## 2. Current Behavior

| Step | Location (path:line) | What happens |
|---|---|---|
| 1 | `app/handlers_aircraft.go:50-71` | The update handler calls `UpdateAircraft` and then `GenerateAircraftTable` |
| 2 | `internal/models/aircrafts.go:179-202` | `UpdateAircraft` stores the new type and rewrites the flight records that had the **previous list type**. Records with a third type stay as they are |
| 3 | `internal/models/aircrafts.go:46-62` | `GenerateAircraftTable` sets the type to `MIN(aircraft_model)`, the alphabetically first type of all records of this registration |
| 4 | Aircrafts page | If a remaining type sorts before the new one, the list shows that type |

Example: `OK-ABC` has flights as `A20N` and `B738`, and the list shows `A20N`. The pilot changes it to `C172`. The `A20N` flights become `C172`, but `B738` sorts before `C172`, so the list now shows `B738`.

## 3. Expected Behavior

The type chosen by the pilot stays in the list. The type is derived from the logbook only when the stored one no longer occurs in any flight of that registration.

## 4. Reproduction Conditions

- App version: 5.1.0. DB engine, settings and browser are not relevant.
- Steps:
  1. Log two flights with the registration `OK-ABC`, one with the type `A20N` and one with `B738`.
  2. On the Aircrafts page, change the type of `OK-ABC` to `C172` and save.
  3. The success message appears, and the list shows `B738`.
- Reproduced: no. Confirmed by reading the SQL and the handler.

## 5. Affected Systems

- `docs/architecture/ARCHITECTURE_AIRCRAFT_AIRPORTS.md`: aircraft list generation and editing.
- `docs/architecture/ARCHITECTURE_LOGBOOK.md`: flight records whose type is rewritten.

## 6. Dependency Map

- `GenerateAircraftTable` runs after every flight create, update and delete (`app/handlers_flightrecord.go:67`, `:95`, `:121`), after an import (`app/handlers_import.go:337`) and after an aircraft edit (`app/handlers_aircraft.go:64`). The next flight change would therefore revert the type as well.
- `aircrafts_view` joins the list with the categories by type and is read by the aircraft list, the filters and the currency rules.

## 7. Root Cause Hypothesis

| # | Hypothesis | Evidence (`path:line`) | Status | What would confirm or refute it |
|---|---|---|---|---|
| H1 | The synchronization always enforces the alphabetically first type, even if the stored type is still in use | `internal/models/aircrafts.go:46-62` | Confirmed | A test with two types for one registration and a type change |

Background: the rule existed before. Since commit `7d4c508` the synchronization also runs directly after an aircraft edit, so the type is reverted immediately and not only after the next flight change.

## 8. Risks

- The statement must keep correcting the type when all flights of a registration are changed in the logbook; this is its original purpose.
- It runs on SQLite and MySQL, so it has to stay within the common SQL of both.
- Lists that already show an unwanted type are not corrected automatically. The pilot has to set the type once more.

## 9. Assumptions

- One registration has one type in the aircraft list, even if the logbook contains several.
- Open question: should changing the type in the list rewrite **all** flights of the registration? This document assumes not, because different types can be intentional.

## 10. Proposed Investigation / Fix Steps

1. Change the condition of the `UPDATE` in `GenerateAircraftTable`: replace the stored type only if no flight of this registration has it (`NOT EXISTS`). The replacement value stays `MIN(aircraft_model)`.
2. Leave the insert for new registrations unchanged.
3. Add Go tests against a temporary SQLite database:
   - two types and a type change: the chosen type stays;
   - the same after a further synchronization;
   - all flights changed to another type in the logbook: the list follows;
   - a registration with a single type: unchanged behaviour.
4. Check the statement manually on MySQL.

Complexity: low. Risk: low.

**Draft CHANGELOG line** (under `## [Unreleased]` in `CHANGELOG.md` and its copy in `README.md`): `- Fix: A changed aircraft type is kept even if the registration was logged under several types.`

| Pkg | Goal | New files | Modified files | Depends | Validation |
|---|---|---|---|---|---|
| P1 | Keep a stored type that is still in use | `internal/models/aircrafts_test.go` | `internal/models/aircrafts.go` | — | `go vet ./...`, `make test`, manual check on MySQL |
| P2 | Changelog | — | `CHANGELOG.md`, `README.md` | P1 | both `[Unreleased]` blocks identical |

## 11. Result

Fixed on 2026-12-24 in PR #626. There is no separate task file.

**Changes**

- The synchronization replaces the stored type only if no flight of that registration uses it any more. The replacement rule itself is unchanged.

**Files**

- `internal/models/aircrafts.go`
- `internal/models/aircrafts_test.go`

**Verification**

- New `internal/models/aircrafts_test.go`: several types, a repeated synchronization, all flights changed in the logbook, a single type
- Smoke test with the built binary: flights as `A20N` and `B738`, type changed to `C172`, and the list shows `C172`
- Not verified: MySQL. The new condition has the same form as the existing ones, but it was only checked by reading

**Changelog**

- `- Fix: A changed aircraft type is kept even if the registration was logged under several types.`
