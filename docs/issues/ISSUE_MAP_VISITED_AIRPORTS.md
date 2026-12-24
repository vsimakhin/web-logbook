---
status: review
priority: medium
created: 2026-12-24
version: 5.1.0
systems: [STATS_AND_MAP, AIRCRAFT_AIRPORTS]
---

# ISSUE: The Map page hangs on an empty logbook and shows too few countries

## 1. Problem Description

The Map page loads only the airports that occur in the logbook. Three problems come from this list:

1. **Empty logbook:** if no departure or arrival place matches a known airport, the request fails internally. The page shows a progress bar and no map until the automatic retries are over, and no error is displayed.
2. **Enroute airports:** the "Countries" tile does not count countries that were visited only as an enroute stop. The Dashboard counts them, so the two pages show different numbers for the same flights.
3. **Outdated list:** after a flight to a new airport is saved, the "Countries" tile can stay too low for up to one hour.

Routes and markers are drawn correctly in cases 2 and 3, because missing airports are requested one by one. No stored data is affected.

## 2. Current Behavior

| Step | Location (path:line) | What happens |
|---|---|---|
| 1 | `app/ui/src/components/Map/SummaryFlightMap.jsx:30-43` | The page requests the visited airports with the query key `['airports', 'visited']` |
| 2 | `app/handlers_airport.go:72-80` | The handler returns the result of `GetVisitedAirports` |
| 3 | `internal/models/airports.go:134-149` | The SQL collects only `departure_place` and `arrival_place`; enroute codes live in the custom-field JSON and are ignored (problem 2) |
| 4 | `internal/models/airports.go:102-125` | With no match the slice stays `nil`, which is sent as JSON `null` |
| 5 | `app/ui/src/components/Map/SummaryFlightMap.jsx:35` | `list.forEach` throws on `null`, so the query fails and is retried (problem 1) |
| 6 | `app/ui/src/components/Map/SummaryFlightMap.jsx:76` | The map is rendered only after the query has settled; `isError` is not used |
| 7 | `app/ui/src/components/FlightRecord/MenuButtons/SaveFlightRecordButton.jsx:41-47` | Saving a flight does not invalidate `['airports', 'visited']`, which stays fresh for one hour (problem 3) |

## 3. Expected Behavior

- An empty logbook shows an empty map immediately.
- The Map and the Dashboard report the same number of countries for the same flights.
- A newly saved flight is reflected in the tile the next time the Map page is opened.

## 4. Reproduction Conditions

- App version: 5.1.0. DB engine and browser are not relevant.
- Problem 1: start with an empty logbook and open the Map page.
- Problem 2: create a custom field of type `enroute`, enter an airport of a country that is not used as a departure or arrival, and compare "Countries" on the Map and on the Dashboard without filters.
- Problem 3: open the Map page, save a flight to an airport in a new country, and return to the Map page without reloading the browser.
- Reproduced: no. Confirmed by reading the code.

## 5. Affected Systems

- `docs/architecture/ARCHITECTURE_STATS_AND_MAP.md`: Map page and summary statistics.
- `docs/architecture/ARCHITECTURE_AIRCRAFT_AIRPORTS.md`: `GET /api/airport/visited-list` and `GetVisitedAirports`.

## 6. Dependency Map

- `/api/airport/visited-list` (`app/routes.go:109`) is used only by the Map page.
- `getStats` (`app/ui/src/util/helpers.jsx:120-190`) looks up departure, arrival and enroute codes in the airport map. The Dashboard passes the full airport list, the Map only the visited one.
- `getEnroute` (`app/ui/src/hooks/useCustomFields.jsx:67-76`) defines how enroute codes are split: comma, semicolon, whitespace or hyphen, in upper case.
- Flight records are changed by Save, Delete, bulk edit and import. Import already invalidates all queries.

## 7. Root Cause Hypothesis

| # | Hypothesis | Evidence (`path:line`) | Status | What would confirm or refute it |
|---|---|---|---|---|
| H1 | An empty result is sent as `null`, and the client expects an array | `internal/models/airports.go:102-125`, `SummaryFlightMap.jsx:35` | Confirmed | — |
| H2 | The visited list leaves out enroute codes | `internal/models/airports.go:135-139`, `app/ui/src/util/helpers.jsx:168-175` | Confirmed | — |
| H3 | Flight mutations do not invalidate the visited list | `SaveFlightRecordButton.jsx:41-47`, `DeleteFlightRecordButton.jsx`, `app/ui/src/components/Logbook/BulkEditButtons.jsx:47-53` | Confirmed | — |

## 8. Risks

- Custom fields are stored as JSON text. SQLite and MySQL have different JSON functions, so parsing should happen in Go to keep one query for both engines.
- Reading the custom fields of all flights adds work to the endpoint. Skip it when no `enroute` field exists.
- The splitting rules in Go must match `getEnroute`, otherwise the numbers differ again.

## 9. Assumptions

- Returning `[]` instead of `null` from the visited list is safe, because only the Map page uses it. The other airport endpoints keep their behaviour, since external clients may rely on it.

## 10. Proposed Investigation / Fix Steps

1. Return an empty array from `GetVisitedAirports` when nothing matches, and guard the client with `list ?? []`.
2. In `GetVisitedAirports`, read the UUIDs of custom fields with type `enroute`, collect their codes from the logbook, and add the matching airports without duplicates.
3. Invalidate `['airports', 'visited']` after saving, deleting and bulk-editing flights.
4. Add Go tests against a temporary SQLite database: empty logbook, departure and arrival by ICAO and IATA, enroute codes with every separator, no duplicates.

Steps 1 and 3 are independent of step 2 and can be delivered first.

Complexity: medium. Risk: low.

**Draft CHANGELOG line** (under `## [Unreleased]` in `CHANGELOG.md` and its copy in `README.md`): `- Fix: The map opens with an empty logbook, and its country counter includes enroute airports and new flights.`

| Pkg | Goal | New files | Modified files | Depends | Validation |
|---|---|---|---|---|---|
| P1 | Complete, never-`null` visited list | `internal/models/airports_test.go` | `internal/models/airports.go` | — | `go vet ./...`, `make test` |
| P2 | Null guard and cache invalidation | — | `app/ui/src/components/Map/SummaryFlightMap.jsx`, `app/ui/src/components/FlightRecord/MenuButtons/SaveFlightRecordButton.jsx`, `app/ui/src/components/FlightRecord/MenuButtons/DeleteFlightRecordButton.jsx`, `app/ui/src/components/Logbook/BulkEditButtons.jsx` | — | `npm run test:run`, `npm run lint`, manual check of the steps in §4 |
| P3 | Changelog | — | `CHANGELOG.md`, `README.md` | P1, P2 | both `[Unreleased]` blocks identical |

## 11. Result

Fixed on 2026-12-24 in PR #620. There is no separate task file.

**Changes**

- `GET /api/airport/visited-list` returns `[]` instead of `null` when nothing matches, and the page also accepts `null`.
- The list includes the airports from `enroute` custom fields, split by the same rules as in the UI. They are parsed in Go, so the SQL is the same for SQLite and MySQL.
- Saving, deleting and bulk-editing flights refresh the list.

**Files**

- `internal/models/airports.go`
- `internal/models/airports_test.go`
- `app/ui/src/components/Map/SummaryFlightMap.jsx`
- `app/ui/src/components/FlightRecord/MenuButtons/SaveFlightRecordButton.jsx`
- `app/ui/src/components/FlightRecord/MenuButtons/DeleteFlightRecordButton.jsx`
- `app/ui/src/components/Logbook/BulkEditButtons.jsx`

**Verification**

- New `internal/models/airports_test.go`: empty logbook, ICAO and IATA, every separator, duplicates, invalid custom-field JSON, custom airports
- Smoke test with the built binary: `[]` on an empty database, and all four airports for a flight with two enroute stops
- Not verified: MySQL
- Not verified: Manual check in a browser

**Changelog**

- `- Fix: The map opens with an empty logbook, and its country counter includes enroute airports and new flights.`
