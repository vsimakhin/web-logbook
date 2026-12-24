# Logbook & Flight Records — Architecture

**Last Updated:** 2026-10-14 — initial version generated from code and fact-checked (TASK_AGENT_WORKFLOW_SETUP); 2026-10-14 — §11 cross-links to sibling docs, new #28 delete invalidation gap (consistency pass); 2026-11-08 — custom-fields refactor, server-side form layout/visibility profile, schema 103 (sync 30 days); 2026-12-24 — new-PDF-page mark, autocomplete fields, PDF category, table sorting/order, fixes (sync 45 days)

## Table of Contents

- [1. Overview](#1-overview)
- [2. Key Concepts](#2-key-concepts)
- [3. How It Works](#3-how-it-works)
- [4. Components & Files](#4-components--files)
  - [4.1 File Index](#41-file-index)
  - [4.2 API Endpoints](#42-api-endpoints)
  - [4.3 Data Access](#43-data-access)
  - [4.4 UI](#44-ui)
- [5. Data Model & Persistence](#5-data-model--persistence)
- [6. Data Flow](#6-data-flow)
- [7. Config & Constants](#7-config--constants)
- [8. Error Handling & Edge Cases](#8-error-handling--edge-cases)
- [9. Integration Points](#9-integration-points)
- [10. Testing](#10-testing)
- [11. Known Issues & Tech Debt](#11-known-issues--tech-debt)
- [12. Rules for Future Development](#12-rules-for-future-development)
- [13. AI Notes](#13-ai-notes)

## 1. Overview

The logbook is the core of the product: the pilot's list of flight records (one row per flight or simulator session) shown as an EASA-style table, plus the single-record editor. It covers creating, editing (one record or many in-place), copying, deleting and signing flight records, uploading/resetting a GPS track, automatic total-time and night-time calculation, marking a record to start a new page in the PDF export, and user-defined **custom fields** that add extra columns/inputs to every record.

Backend: HTTP handlers in `app/handlers_flightrecord.go`, `app/handlers_logbook.go`, `app/handlers_custom_fields.go` (all under the `/api` route group with the `Auth` middleware, `app/routes.go:26-27`), SQL in `internal/models/flightrecords.go` and `internal/models/custom_fields.go`, night-time maths in `internal/nighttime/nighttime.go`. Frontend: `LogbookPage.jsx` → `components/Logbook/*` (MUI DataGrid table with bulk edit) and `FlightRecordPage.jsx` → `components/FlightRecord/*` (record form + map + attachments + persons), routed at `/`, `/logbook` and `/logbook/:id` (`app/ui/src/main.jsx:50-56`). The record form's grid layout, the form-field visibility and the logbook table's column order are a per-installation **logbook profile** stored in settings (`logbook_profile`) and edited from the record page's "Fields Layout" menu and from the Settings "Fields & Layout" page (`/fields-and-layout`, `app/ui/src/main.jsx:92`).

## 2. Key Concepts

| Term | Meaning / invariant | Evidence |
|---|---|---|
| Flight record | One row of table `logbook`, keyed by `uuid` (server generates UUIDv4 on create) | `internal/driver/db_structure.go:24`, `HandlerApiFlightRecordNew` `app/handlers_flightrecord.go:81-86` |
| Time fields | All flight times (`se_time` … `sim_time`) are **integer minutes**; the UI formats them (H:MM, HH:MM or FAA decimal) | `internal/models/structs.go:40-50`, `formatTimeField` `app/ui/src/util/helpers.jsx:4` |
| Date | Stored as ISO `YYYY-MM-DD` string; display format is a setting | `internal/driver/data_overhaul.go:16`, `DatePicker` `app/ui/src/components/UIElements/DatePicker.jsx:10` |
| Departure/arrival time | 4-digit `HHMM` string (UTC assumed by night-time calc) | `TIME_SLOT_PROPS` `app/ui/src/constants/constants.jsx:70-72`, layout `"2006-01-02 1504"` `app/helpers.go:78` |
| Place | ICAO/IATA code (upper-cased in UI) resolved against `airports_view` for distance / night time | `PLACE_SLOT_PROPS` `app/ui/src/constants/constants.jsx:67`, `GetAirportByID` `internal/models/airports.go:16` |
| Cross-country time (`cc_time`) | Not stored; computed on read = `total_time` when departure ≠ arrival, else 0 | `processFlightrecord` `internal/models/helpers.go:56-63` |
| Record number / prev / next | Not stored; `ROW_NUMBER()`/`LAG`/`LEAD` over `(date, departure_time)` in view `logbook_view` | `internal/driver/db_structure.go:186`, `:207-208` |
| `has_track`, `attachments_count` | Computed in `logbook_view` | `internal/driver/db_structure.go:196-197` |
| Distance | Nautical miles, persisted in `logbook.distance`; great-circle dep→arr on create, track length after track upload | `InsertFlightRecord` `internal/models/flightrecords.go:91`, `HandlerApiTrackLogNew` `app/handlers_flightrecord.go:137-140` |
| Track | JSON `[[lat, lon], …]` in BLOB `track`; Go `[]byte` ⇒ base64 string in API JSON; UI does `JSON.parse(atob(track))` | `app/handlers_flightrecord.go:130-148`, `internal/models/structs.go:68`, `app/ui/src/components/FlightMap/helpers.jsx:74` |
| Custom fields | Definitions in table `custom_fields`; values per record in `logbook.custom_fields` as a JSON object `{ "<field uuid>": value }` (string on the wire, object in the UI). Each definition has an optional `pdf_header` used as the PDF column label (falls back to `name`) and an optional `pdf_category` used as the PDF column group (falls back to `category`) | `internal/driver/db_structure.go:147-156`, `:51`; `prepareFlightDataForAPI` `app/ui/src/util/http/logbook.jsx:16-38`; `internal/pdfexport/layout.go:310-318` |
| Custom field types | `text`, `autocomplete` (text with suggestions from the values already used in other records), `number`, `time`, `duration` (minutes), `enroute` (waypoint list used for distance) | `typeOptions` `app/ui/src/components/Settings/CustomFields/CustomFieldModal.jsx:23`, `CustomFieldAutocomplete` `app/ui/src/components/FlightRecord/FlightRecordDetails.jsx:71-91` |
| Custom field category | The logbook column group the field is rendered in; stored as the **display text** of the standard header, `"Custom"`, or any free text. A category that matches no current standard header text (and is not `"Custom"`) is a **user-defined category** and gets its own column group | Options `allCategories` `app/ui/src/hooks/useCustomFields.jsx:29-49`, `userDefinedCategories` `:51-58`; free-solo select `CustomFieldModal.jsx:136-145`; filter `app/ui/src/components/Logbook/helpers.jsx:131`; groups `app/ui/src/components/Logbook/LogbookTable.jsx:145-147`, `:277-288` |
| Logbook profile | `settings.logbook_profile` (`models.Profile`): `fields_visibility` (form field key → bool), `flight_record_layout` (react-grid-layout items per breakpoint), `table_columns` (logbook column order), `table_hidden_columns`. UI fallback `DEFAULT_PROFILE` when a key is absent | `internal/models/structs.go:224-240`, `:295`; `DEFAULT_PROFILE` `app/ui/src/hooks/useSettings.jsx:81-239`, `logbookProfile` `:290-294` |
| Night time | Time with sun centre ≤ −6° (civil twilight) along the route | `NIGHT_SUN_ELEVATION` `internal/nighttime/nighttime.go:14` |
| Signature | PNG data URL drawn with `signature_pad`, stored in `logbook.signature`, printed in PDF export | `SignModal.jsx:113`, `UpdateFlightRecordSignature` `internal/models/flightrecords.go:283` |
| New PDF page mark | Boolean `logbook.new_pdf_page` (JSON `new_pdf_page`): the PDF export starts a new page (A4) or spread (A5) before this record. Written only by its own endpoint, not by create/update | `HandlerApiMarkNewPDFPage` `app/handlers_flightrecord.go:212-233`, `internal/models/structs.go:72`, `internal/pdfexport/pdfexport_a4.go:63`, `internal/pdfexport/pdfexport_a5.go:75` |
| `"new"` uuid | UI sentinel for an unsaved record (`/logbook/new`) | `FlightRecord` `app/ui/src/components/FlightRecord/FlightRecord.jsx:22-33` |

## 3. How It Works

| Step | User action | What happens |
|---|---|---|
| 1 | Opens `/` or `/logbook` | `Logbook` loads all records via `useLogbookQuery` (key `['logbook']`) and renders `LogbookTable` (`app/ui/src/components/Logbook/Logbook.jsx:9-15`) |
| 2 | Clicks a date cell | Link to `/logbook/<uuid>` (`app/ui/src/components/Logbook/helpers.jsx:73`) → `FlightRecord` fetches `['flight', id]` |
| 3 | Clicks "Add New Flight Record" | Navigates to `/logbook/new` (`app/ui/src/components/Logbook/NewFlightRecordButton.jsx:13`); form starts from `FLIGHT_INITIAL_STATE` merged with `location.state` (`FlightRecord.jsx:26-33`) |
| 4 | Types dep/arr time and leaves the field | `DepArrTime.handleTimeChange` (only when both times have 4 digits): total time = arr − dep (+1 day if negative); every other time field except `night_time` that equalled the old non-zero total is updated; then, if date and both places are set, `POST /api/logbook/night` sets `time.night_time` (`app/ui/src/components/UIElements/DepArrTime.jsx:45-70`) |
| 5 | Leaves a place field | `DepArrPlace.handlePlaceChange`: distance recomputed client-side via `/api/distance/...` (incl. enroute waypoints) and stored only when `flight.track === null`; map redrawn (`app/ui/src/components/UIElements/DepArrPlace.jsx:30-43`) |
| 6 | Picks PIC = self label / aircraft model (new record only) | PIC time and model-configured time fields auto-filled from total (`app/ui/src/components/FlightRecord/FlightRecordDetails.jsx:143-169`) |
| 7 | Saves | `POST /api/logbook/new` or `PUT /api/logbook/{uuid}`; custom fields filtered to existing definitions; caches invalidated; new record navigates to its uuid (`app/ui/src/components/FlightRecord/MenuButtons/SaveFlightRecordButton.jsx:24-60`) |
| 8 | Menu: New / Return / Copy | Navigate to `/logbook/new` with prefilled `state` (`app/ui/src/components/FlightRecord/MenuButtons/NewFlightRecordButton.jsx:13-21`, `ReturnFlightRecordButton.jsx:20-35`, `CopyFlightRecordButton.jsx:18`) |
| 9 | Menu: Sign | `SignModal` loads/saves `/api/logbook/{uuid}/signature` |
| 10 | Menu: Delete | Confirm dialog → `DELETE /api/logbook/{uuid}` → back to `/logbook` (`app/ui/src/components/FlightRecord/MenuButtons/DeleteFlightRecordButton.jsx:18-41`) |
| 11 | Table: "Edit Logbook" | Bulk-edit mode: cells become inputs, changed row ids collected; Save sends one `PUT` per changed row sequentially (`BulkEditButtons.jsx:30-63`). Dep/arr time cells reuse `DepArrTime` (total time + night time on blur), place cells reuse `DepArrPlace` (`app/ui/src/components/Logbook/EditCells/DepArrTimeCell.jsx:12-21`, `DepArrPlaceCell.jsx:12-21`) |
| 12 | Adds a KML or GPX track (attachments card, `app/ui/src/components/FlightRecordAttachment/AddTrackButton.jsx:87`) | `POST /api/logbook/track/{uuid}` stores track + track length; "Reset track" deletes it and restores great-circle distance |
| 13 | "Fields Layout" menu (gear icon): Layout | Edit mode: fields can be dragged and resized horizontally in a react-grid-layout grid; the header shows only Reset layout (restore `DEFAULT_PROFILE` layout, local until saved) and Save layout (`PUT /api/settings/general` with `logbook_profile.flight_record_layout`) (`app/ui/src/components/FlightRecord/FlightRecordMenuButtons.jsx:30-37`, `:69-83`, `app/ui/src/components/FlightRecord/MenuButtons/ResetLayoutButton.jsx:15-31`, `app/ui/src/components/FlightRecord/MenuButtons/SaveLayoutButton.jsx:26-36`) |
| 14 | "Fields Layout" menu: Fields | Dialog of switches; each toggle immediately saves `logbook_profile.fields_visibility` via `PUT /api/settings/general` (`app/ui/src/components/FlightRecord/MenuButtons/ShowHideFieldsButton.jsx:47-59`) |
| 15 | Settings → Fields & Layout | Standard field names, the custom-field table and the "Logbook Table Layout" card (visible/available column lists); Save sends `PUT /api/settings/profile`, which stores only `logbook_profile` (`app/ui/src/components/Settings/FieldsAndLayout.jsx:47-56`, `app/ui/src/components/Settings/LogbookLayout/SaveProfileButton.jsx:13-18`, `app/handlers_settings.go:176-198`) |
| 16 | Menu: New PDF Page (saved records only) | Toggles the mark: `PUT /api/logbook/{uuid}/new-pdf-page` with a JSON boolean, then refetches `['flight', uuid]` (`app/ui/src/components/FlightRecord/MenuButtons/NewPDFPageButton.jsx:15-28`) |

## 4. Components & Files

### 4.1 File Index

| File | Responsibility |
|---|---|
| `app/handlers_flightrecord.go` | Get/create/update/delete record, night-time calc endpoint, track upload/reset, signature get/update, new-PDF-page mark |
| `app/handlers_logbook.go` | Full logbook list and map-data list |
| `app/handlers_custom_fields.go` | CRUD for custom field definitions |
| `app/helpers.go` | `calculateNightTime` (airport lookup + route build, `:67-113`), response helpers |
| `internal/models/flightrecords.go` | All SQL for `logbook` / `logbook_view`, `CalculateTotals` used by PDF export |
| `internal/models/custom_fields.go` | SQL for `custom_fields` |
| `internal/models/helpers.go` | `DefaultTimeout`, `Distance` + in-memory cache, `processFlightrecord`, startup distance backfill |
| `internal/models/structs.go` | `FlightRecord` (`:25-80`), `CustomField` (`:368-377`), `JSONResponse` (`:17-22`), logbook profile types `FlightRecordLayoutItem` / `FlightRecordLayout` / `Profile` (`:224-240`), `Settings.LogbookProfile` (`:295`) |
| `internal/nighttime/nighttime.go` | Route model, great-circle distance/midpoint, night-time and night-landing calculation |
| `internal/nighttime/nighttime_test.go` | 4 unit tests for night time |
| `app/ui/src/pages/LogbookPage.jsx`, `FlightRecordPage.jsx` | Thin page wrappers |
| `app/ui/src/components/Logbook/` | `Logbook.jsx` (data load), `LogbookTable.jsx` (columns, grouping, profile column order, toolbar), `helpers.jsx` (column factories, date sort comparator), `helpers.test.jsx`, `BulkEditButtons.jsx`, `NewFlightRecordButton.jsx`, `PDFExportButton.jsx`, `EditCells/*` (12 bulk-edit cell editors, incl. `DepArrPlaceCell.jsx` and `DepArrTimeCell.jsx`) |
| `app/ui/src/components/FlightRecord/` | `FlightRecord.jsx` (state owner), `FlightRecordDetails.jsx` (form fields incl. custom fields and the `autocomplete` input), `FlightRecordLayout.jsx` (react-grid-layout wrapper, applies layout + visibility), `PICNameField.jsx`, `FlightTitle.jsx` (prev/next), `FlightRecordMenuButtons.jsx`, `SignModal.jsx`; `MenuButtons/` holds every menu action: `SaveFlightRecordButton`, `NewFlightRecordButton`, `ReturnFlightRecordButton`, `CopyFlightRecordButton`, `DeleteFlightRecordButton`, `SignFlightRecordButton`, `NewPDFPageButton`, `ResetTrackButton`, `ShowHideFieldsButton`, `EditLayoutButton`, `SaveLayoutButton`, `ResetLayoutButton`, `HelpButton` |
| `app/ui/src/components/UIElements/` (form inputs used here) | `DepArrPlace.jsx` (place input + live distance), `DepArrTime.jsx` (time input + total/night time), `LandingField.jsx`, `TimeField.jsx` (H:MM / decimal minutes input), `DatePicker.jsx`; the first two are shared by the form and the bulk-edit cells |
| `app/ui/src/components/Settings/CustomFields/` | Custom-field management UI, rendered on the Fields & Layout settings page (`app/ui/src/components/Settings/FieldsAndLayout.jsx:50`): `CustomFieldsTable.jsx`, `NewCustomFieldButton.jsx`, `EditCustomFieldButton.jsx`, `DeleteCustomFieldButton.jsx`, `CustomFieldModal.jsx` (name/PDF header/description/category/PDF category/type/stats form), `HelpButton.jsx`; all mutations invalidate `['custom-fields']` |
| `app/ui/src/components/Settings/FieldsAndLayout.jsx`, `Settings/LogbookLayout/` | Fields & Layout page (`/fields-and-layout`, `app/ui/src/pages/SettingsFieldsAndLayoutPage.jsx`): standard field names, custom fields, and `LogbookLayout.jsx` + `SaveProfileButton.jsx` for the logbook table column order / hidden columns |
| `app/ui/src/util/http/logbook.jsx` | All logbook fetch functions + `prepareFlightDataForAPI` |
| `app/ui/src/util/http/fields.jsx` | Custom field fetch functions |
| `app/ui/src/hooks/queries/useLogbookQuery.js`, `useFlightQuery.js`, `useNightTime.js` | Query/mutation hooks |
| `app/ui/src/hooks/useCustomFields.jsx` | Custom field list query, `customFieldsCategories`, `getEnroute`, `calculateDistance` |
| `app/ui/src/hooks/useSettings.jsx` | `DEFAULT_PROFILE` and the `logbookProfile` view of `settings.logbook_profile` (owned by `ARCHITECTURE_SETTINGS.md`) |

### 4.2 API Endpoints

All under `/api` with `app.Auth` (`app/routes.go:26-27`).

| Method | Path | Handler | Notes |
|---|---|---|---|
| GET | `/api/logbook/data` | `HandlerApiLogbookData` `app/handlers_logbook.go:8` | gzip level 5 (`app/routes.go:41`); array of `FlightRecord` incl. `has_track`, `attachments_count`, `new_pdf_page`, no `track`/`signature`; `null` when empty |
| GET | `/api/logbook/mapdata` | `HandlerApiLogbookMapData` `app/handlers_logbook.go:18` | gzip (`app/routes.go:42`); includes `track` |
| GET | `/api/logbook/{uuid}` | `HandlerApiFlightRecordByID` `app/handlers_flightrecord.go:16` | Includes `track`, `prev_uuid`, `next_uuid`, `record_number`, `new_pdf_page` |
| GET | `/api/logbook/{uuid}/signature` | `HandlerApiFlightRecordSignature` `app/handlers_flightrecord.go:180` | Returns JSON string (data URL or `""`) |
| PUT | `/api/logbook/{uuid}/signature` | `HandlerApiFlightRecordSignatureUpdate` `app/handlers_flightrecord.go:193` | Body: JSON string |
| PUT | `/api/logbook/{uuid}/new-pdf-page` | `HandlerApiMarkNewPDFPage` `app/handlers_flightrecord.go:212` | Route `app/routes.go:60`; body: JSON `true`/`false`; updates only `new_pdf_page` by URL uuid |
| DELETE | `/api/logbook/{uuid}` | `HandlerApiFlightRecordDelete` `app/handlers_flightrecord.go:52` | Also deletes attachments, regenerates aircraft table |
| POST | `/api/logbook/new` | `HandlerApiFlightRecordNew` `app/handlers_flightrecord.go:73` | Body: `FlightRecord`; response `JSONResponse` with `data` = new uuid (`:97-102`) |
| PUT | `/api/logbook/{uuid}` | `HandlerApiFlightRecordUpdate` `app/handlers_flightrecord.go:106` | Uses **body** `uuid`, URL param ignored |
| POST | `/api/logbook/night` | `HandlerNightTime` `app/handlers_flightrecord.go:29` | Body: `FlightRecord`; `data` = night minutes as string (`:46`); 500 on a calculation error (`:40-43`) |
| POST | `/api/logbook/track/{uuid}` | `HandlerApiTrackLogNew` `app/handlers_flightrecord.go:127` | Body: `[[lat, lon], …]`; distance = sum of segments |
| DELETE | `/api/logbook/track/{uuid}` | `HandlerApiTrackLogReset` `app/handlers_flightrecord.go:158` | Track → NULL, distance → great-circle dep→arr |
| GET | `/api/custom-fields/list` | `HandlerApiCustomFieldsList` `app/handlers_custom_fields.go:12` | No `ORDER BY` since `display_order` was dropped (`internal/models/custom_fields.go:7-10`): order is engine-defined |
| GET | `/api/custom-fields/{uuid}` | `HandlerApiCustomFieldGet` `app/handlers_custom_fields.go:21` | |
| POST | `/api/custom-fields/new` | `HandlerApiCustomFieldNew` `app/handlers_custom_fields.go:31` | Server generates uuid; responds bare JSON string |
| PUT | `/api/custom-fields/{uuid}` | `HandlerApiCustomFieldUpdate` `app/handlers_custom_fields.go:54` | Uses body `uuid` |
| DELETE | `/api/custom-fields/{uuid}` | `HandlerApiCustomFieldDelete` `app/handlers_custom_fields.go:70` | Values in `logbook.custom_fields` are not touched |
| GET | `/api/distance/{departure}/{arrival}` | `HandlerDistance` `app/handlers_aux.go:109` | Route `app/routes.go:172`; not owned here; used by the form for live distance |

### 4.3 Data Access

**`internal/models/flightrecords.go`** (every method uses `ContextWithDefaultTimeout`)

| Method | Purpose | Tables / views |
|---|---|---|
| `CalculateTotals` `:4` | Adds one record's times/landings/distance to a totals record (PDF footers) | — |
| `GetFlightRecordByID` `:27` | One record incl. track, prev/next; applies `processFlightrecord` | `logbook_view` |
| `UpdateFlightRecord` `:61` | Updates all editable columns incl. client-sent `distance`; not `track`/`signature`/`new_pdf_page` | `logbook` |
| `InsertFlightRecord` `:87` | Inserts; **overwrites** `distance` with `m.Distance(dep, arr)` (`:91`) | `logbook` |
| `DeleteFlightRecord` `:119` | Delete by uuid | `logbook` |
| `GetFlightRecords` `:128` | Table list, `ORDER BY date desc, departure_time desc` (`:141`) | `logbook_view` |
| `GetFlightRecordsForExport` `:171` | Export list incl. `signature`, `custom_fields` and `new_pdf_page` (`:181`, `:196`) | `logbook_view` |
| `UpdateFlightRecordTrack` `:211` | Sets `distance` + `track` | `logbook` |
| `GetFlightRecordsForMap` `:224` | Map list incl. `track` | `logbook_view` |
| `GetFlightRecordSignature` `:267` / `UpdateFlightRecordSignature` `:283` | Signature read/write | `logbook_view` / `logbook` |
| `MarkNewPDFPage` `:296` | Sets `new_pdf_page` by uuid | `logbook` |

The three list methods return `rows.Err()` after the loop (`:163`, `:204`, `:259`).

**`internal/models/custom_fields.go`**: `GetCustomFields` `:3` (no `ORDER BY`; checks `rows.Err()` `:25-27`), `GetCustomField` `:31`, `InsertCustomField` `:48`, `UpdateCustomField` `:62`, `DeleteCustomField` `:77` — all on `custom_fields`, columns `uuid, name, description, category, type, stats_function, pdf_header, pdf_category`. The reads wrap `pdf_header` and `pdf_category` in `IFNULL(…, '')` (`:9`, `:37`).

**`internal/models/helpers.go`**: `Distance` `:29` (cached in package-level `sync.Map` `distanceCache` `:26`; returns 0 only when departure == arrival (`:30-31`) or on a DB error (`:45-49`); an unknown code resolves to a zero-value `Airport` (`internal/models/airports.go:33-34`), so the result is the distance from lat/lon 0,0 and is cached (`:51-52`), issue 21), `processFlightrecord` `:56`, `UpdateFlightRecordsDistance` `:65` (startup backfill of `distance IS NULL`, called from `app/main.go:208`), `CreateDistanceCache` `:106` (startup, `app/main.go:204`).

**`internal/nighttime/nighttime.go`**: `Route.NightTime` `:86` (same coordinates → `nightCircuits` minute-by-minute at arrival point `:108-121`; otherwise recursive `nightSegment` bisection until a segment ≤ 1 minute of flight, each segment counted as night if sun elevation at its end point ≤ −6° `:123-145`), `Route.IsNightLanding` `:101`, `FlightSpeed` `:82`, private `distance`/`midpoint` `:36-69`.

### 4.4 UI

| Piece | Key facts |
|---|---|
| `LogbookTable` `app/ui/src/components/Logbook/LogbookTable.jsx:32` | `XDataGrid` with `tableId='logbook'` (`:326`), EASA column groups (`:173-307`), custom-field columns inserted per category (`:71`, `:83`, …) plus one group per user-defined category (`:145-147`, `:277-288`), only `date` and `record_number` sortable (`:162`), `date` ties broken by departure time (`dateWithDepartureTimeComparator` `app/ui/src/components/Logbook/helpers.jsx:38-50`), hidden by default: `record_number`, `has_track`, `has_attachment`, `tags` (`LogbookTable.jsx:343-348`), footer totals with optional previous-pages total and previous experience (`:338-340`). A non-empty `logbookProfile.tableColumns` decides both order and presence: columns missing from that list are not rendered (`app/ui/src/components/Logbook/LogbookTable.jsx:165-171`), which also drops custom fields created after the list was saved (§11 #35). With `isImportTable` the date cell is plain text instead of a link (`:59`) |
| ME column | Shows blank / 0 when `mcc_time ≠ 0` (`LogbookTable.jsx:98-103`) |
| Column factories `app/ui/src/components/Logbook/helpers.jsx` | `createDateColumn` `:52` (date editor in bulk edit, plain text for the import preview, otherwise a link `:61-79`), `createTimeColumn` `:92`, `createLandingColumn` `:110`, `createCustomFieldColumns` `:126` (field id `custom_fields.<uuid>`, `duration`/`number` get `sum` aggregation; in bulk edit `text` and `autocomplete` use the plain `TextCell` `:163-165`), `createHasTrackColumn` `:171`, `createHasAttachmentColumn` `:185`, `updateNested` `:21` |
| Bulk edit | State `isBulkEdit`/`updatedRows` (`LogbookTable.jsx:38-44`); cells in `EditCells/` write into the grid via `params.api.updateRows` and mark the row; dep/arr cells wrap the form inputs `DepArrPlace` / `DepArrTime` (`app/ui/src/components/Logbook/EditCells/DepArrPlaceCell.jsx:12-21`, `app/ui/src/components/Logbook/EditCells/DepArrTimeCell.jsx:12-21`); Save/Cancel in `BulkEditButtons.jsx`; hidden on `< md` screens (`BulkEditButtons.jsx:80-82`) |
| Toolbar | New record, CSV export (`CSVExportButton` type `logbook`), PDF A4/A5 export (`PDFExportButton.jsx`), bulk edit (`LogbookTable.jsx:309-319`) |
| `FlightRecord` `FlightRecord.jsx:17` | Owns `flight` state; `handleChange(key, value)` with dotted keys (`:47-67`); builds an `options` object (`:69-73`) and passes it to `FlightMap` (`:86`), but `FlightMap` has ignored it since commit `2822577`: routes/tracks are drawn according to the localStorage map options (`app/ui/src/components/FlightMap/FlightMap.jsx:45-46`, issue 22); renders `FlightRecordDetails`, `Attachments`, `FlightRecordPersons`, `FlightMap` (`:80-86`) |
| `FlightRecordDetails` `app/ui/src/components/FlightRecord/FlightRecordDetails.jsx:93` | Every input is a child `<div>` whose `key` is the field id (`date`, `departure.place`, …, `time.<x>`, `sim.type`, custom field uuid) (`:182-292`); labels from `fieldNameF` (`:115-139`); custom fields rendered inline with id `custom_fields.<uuid>`, `duration` as `TimeField`, `autocomplete` as the free-solo `CustomFieldAutocomplete` whose options are the distinct values of that field in `useLogbookQuery` (`:52-91`), `enroute` recomputes distance on blur (`:246-291`, `:109-113`); holds `editingLayout` and `layouts` state, `layouts` starts from `logbookProfile.flightRecordLayout` and is re-synced from it whenever the profile changes outside layout mode (`:97-105`) |
| `FlightRecordLayout` `app/ui/src/components/FlightRecord/FlightRecordLayout.jsx:50` | react-grid-layout `Responsive` grid: breakpoints `xl/lg/md/sm/xs` = 900/600/450/300/150 px, 60 columns each (`:9-10`), row height 32, horizontal compaction, drag and east/west resize only while editing (`:101-114`). Custom fields missing from the saved layout are appended at the bottom, width 30 (`:55-69`). Children whose key is `false` in `fieldsVisibility` are dropped; unknown keys stay visible (`:72-85`) |
| `FlightRecordMenuButtons` | Normal mode: Help + Save, a "More actions" menu (Sign/New/Return/Copy/New PDF Page/Delete only for saved records, Reset track when `flight.track`) and a separate "Fields Layout" menu (Fields, Layout) (`FlightRecordMenuButtons.jsx:39-85`). Layout mode: only Reset layout / Save layout (`:30-37`) |
| `NewPDFPageButton` | Sends the inverted `flight.new_pdf_page`, updates the form state and invalidates `['flight', uuid]`; the icon shows the current state (`app/ui/src/components/FlightRecord/MenuButtons/NewPDFPageButton.jsx:13-34`). The refetch replaces the form state (§11 #36) |
| `ShowHideFieldsButton` | Switches for the 10 time fields, landings, `sim.type`, `sim.time`, remarks, tags and every custom field (`app/ui/src/components/FlightRecord/MenuButtons/ShowHideFieldsButton.jsx:61-88`); default visible (`:101`) |
| `FlightTitle` | Prev/next buttons from `prev_uuid`/`next_uuid` (`FlightTitle.jsx:17-30`) |
| `PICNameField` | Free-solo select; options = distinct PIC names from `useLogbookQuery`; double-click sets self label (`PICNameField.jsx:18-23`) |
| Custom-field management `app/ui/src/components/Settings/CustomFields/` | Rendered on the Fields & Layout settings page (`app/ui/src/components/Settings/FieldsAndLayout.jsx:50`). `CustomFieldsTable` is an `XDataGrid` with `tableId='custom-fields-2'` and columns name, PDF header, description, category, PDF category, type, stats function (`CustomFieldsTable.jsx:19-40`), Edit/Delete row actions and Help/New toolbar buttons. `NewCustomFieldButton` / `EditCustomFieldButton` open `CustomFieldModal` via `dialogs.open` (`NewCustomFieldButton.jsx:16`, `EditCustomFieldButton.jsx:15`): name, PDF header, description, free-solo category from `customFieldsCategories.allCategories` (`CustomFieldModal.jsx:115-145`), PDF category (disabled while the category is a default one, `:149-156`), type locked after creation except `text` ↔ `autocomplete` (`:83-85`, `:157-165`), stats function per type (`:26-33`; kept on a type change when still valid, `:91-95`); the body is sent as-is (`app/ui/src/util/http/fields.jsx:25-45`). `DeleteCustomFieldButton` confirms, then calls `DELETE` (`DeleteCustomFieldButton.jsx:26-39`). Every mutation invalidates `['custom-fields']` (`CustomFieldModal.jsx:47-52`, `DeleteCustomFieldButton.jsx:17-22`). `HelpButton` is static help text |
| Logbook table layout `app/ui/src/components/Settings/LogbookLayout/LogbookLayout.jsx:21` | Builds the list of standard + custom columns (`:24-65`), splits it into visible (saved order, then new columns) and available (`:70-96`); reorder/remove/add write `logbook_profile.table_columns` and `table_hidden_columns` into the page's local settings copy (`:98-138`); `SaveProfileButton` sends them with `PUT /api/settings/profile` and invalidates `['settings']` (`SaveProfileButton.jsx:13-18`). The saved `table_columns` list changes only on reorder/remove/add/reset, not when a custom field is created (§11 #35) |

Query hooks and keys:

| Hook | Key | Fetcher → path |
|---|---|---|
| `useLogbookQuery` `app/ui/src/hooks/queries/useLogbookQuery.js:4-18` | `['logbook']` | `fetchLogbookData` → `GET /logbook/data` (`app/ui/src/util/http/logbook.jsx:40`) |
| `useFlightQuery` `useFlightQuery.js:4-18` | `['flight', id]` | `fetchFlightData` → `GET /logbook/{id}` (`logbook.jsx:70`) |
| `SignModal` inline query `SignModal.jsx:100-106` | `['flight', uuid, 'signature']` | `fetchFlightRecordSignature` (`logbook.jsx:166`) |
| `useNightTime` (mutation) `useNightTime.js:6-21` | — | `fetchNightTime` → `POST /logbook/night` (`logbook.jsx:90`) |
| `useCustomFields` `app/ui/src/hooks/useCustomFields.jsx:20-26` | `['custom-fields']` | `fetchCustomFields` → `GET /custom-fields/list` (`app/ui/src/util/http/fields.jsx:5-13`) |
| `useSettings` `app/ui/src/hooks/useSettings.jsx:244-250` (source of `logbookProfile`) | `['settings']` | `fetchSettings` → `GET /settings/list` (`app/ui/src/util/http/settings.jsx:5-6`) |
| `SummaryFlightMap` (Map page) | `['logbook', 'map']` | `fetchLogbookMapData` (`logbook.jsx:55`) |

## 5. Data Model & Persistence

| Object | Columns / content | Notes |
|---|---|---|
| Table `logbook` `internal/driver/db_structure.go:24-55` | `uuid` PK (UUID: TEXT / VARCHAR(36)); `date` NOT NULL, `departure_time`, `arrival_time` (DateTime: TEXT / VARCHAR(32)); `departure_place`, `arrival_place`, `aircraft_model`, `reg_name`, `sim_type`, `pic_name` (SmallText: TEXT / VARCHAR(255)); 11 time columns + `day_landings`/`night_landings` (SmallInt NOT NULL DEFAULT 0: INTEGER / SMALLINT); `remarks`, `custom_fields`, `signature` (FullText: TEXT / TEXT); `distance` (Real: REAL / FLOAT); `track` (Blob: BLOB / LONGBLOB); `tags` (BigText: TEXT / VARCHAR(512), NOT NULL DEFAULT ''); `new_pdf_page` (Bool: BOOLEAN / BOOLEAN, NOT NULL DEFAULT FALSE) | Engine types (SQLite / MySQL) come from `ColumnType` (`db_structure.go:6-15`). MySQL time columns differ between installs: fresh installs get SMALLINT from the declarative schema, while DBs migrated from schema < 100 have INT (`migrateLogbookTimeColumns` `internal/driver/data_overhaul.go:424-446`, MySQL only, run with its own context after the data transaction commits `:481-489`, gated at `internal/driver/driver.go:51`); landings stay SMALLINT |
| Table `custom_fields` `db_structure.go:147-156` | `uuid` PK, `name`, `description`, `category` (DEFAULT 'Custom'), `type`, `stats_function`, `pdf_header`, `pdf_category` (both SmallText NOT NULL DEFAULT '') | `size_xs/md/lg` and `display_order` were removed from the definition in schema 103 (commit `9bb8263`), but `validateDB` never drops columns (`internal/driver/db_operations.go:137-185`), so upgraded databases keep them as `NOT NULL` without a default (§11 #29) |
| View `logbook_view` `db_structure.go:179-240` | All `logbook` columns + `rn`, `has_track`, `attachments_count` (LEFT JOIN `attachments`), `prev_uuid`, `next_uuid`; `IFNULL` for `distance`, `custom_fields` (→ `'{}'`), `tags`, `signature`, `new_pdf_page` (→ 0 / FALSE), landings | Separate SQLite and MySQL SQL strings; SQLite also maps `''` landings to 0 (`:189-190`) |
| `logbook.custom_fields` JSON | `{ "<custom field uuid>": value }`; `duration` values are minutes (migrated by `migrateCustomFields` `internal/driver/data_overhaul.go:102-139`) | UI parses with `jsonCodec` and re-stringifies on save (`app/ui/src/util/http/logbook.jsx:5-38`) |
| `logbook.tags` | Comma-separated string | Split in UI (`FlightRecordDetails.jsx:233`) |
| In-memory | `distanceCache` (`internal/models/helpers.go:26`) — keyed by sorted airport pair, filled at startup and on demand | Lost on restart |
| `settings.logbook_profile` (settings JSON) | `fields_visibility`, `flight_record_layout`, `table_columns`, `table_hidden_columns` (`internal/models/structs.go:224-240`) | `table_columns` is order **and** visibility of the logbook table; `table_hidden_columns` is read only by the `LogbookLayout` card. Shared by every browser of the installation. Written by `PUT /api/settings/general` (record page: layout, field visibility), `PUT /api/settings/profile` (table layout, stores only `LogbookProfile`, `app/handlers_settings.go:176-198`) and `PUT /api/settings/user-profile` (profile file upload, `app/handlers_settings.go:200-236`). No server default: the UI falls back to `DEFAULT_PROFILE` (`app/ui/src/hooks/useSettings.jsx:290-294`) |
| Browser | localStorage: grid pagination `logbook-pagination`, column widths/visibility `logbook-columns` (the column order is stripped before saving, `XDataGrid.jsx:121-125`), sorting `logbook-sorting` (`XDataGrid.jsx:111-113`), filters (`FilterContext.jsx:7-8`). The former form-visibility key `FIELDS_VISIBILITY_KEY` (`app/ui/src/constants/constants.jsx:110`) is no longer read, and its old values were not migrated into the profile | Per browser |

## 6. Data Flow

| Operation | Path |
|---|---|
| Load table | `Logbook` → `useLogbookQuery` → `fetchLogbookData` (parses `custom_fields`) → `GET /api/logbook/data` → `HandlerApiLogbookData` → `GetFlightRecords` → `logbook_view` |
| Open record | `FlightRecord` → `useFlightQuery(id)` → `fetchFlightData` → `GET /api/logbook/{id}` → `GetFlightRecordByID` → `logbook_view`; result copied into local state with a `redraw` token (`FlightRecord.jsx:36-38`) |
| Create | `SaveFlightRecordButton` → `createFlightRecord` → `prepareFlightDataForAPI` (stringify custom fields, `parseInt` landings) → `POST /api/logbook/new` → `HandlerApiFlightRecordNew` → `InsertFlightRecord` → `GenerateAircraftTable`; UI optionally copies persons (`app/ui/src/components/FlightRecord/MenuButtons/SaveFlightRecordButton.jsx:32-33`) then navigates to the new uuid |
| Update | `SaveFlightRecordButton` / `BulkEditButtons` → `updateFlightRecord` → `PUT /api/logbook/{uuid}` → `UpdateFlightRecord` → `GenerateAircraftTable` |
| Cache invalidation after save | `['flight', uuid]` (bulk: `['flight']`), `['logbook']`, `['currency']`, `['aircrafts']`, `['models-categories']` (`SaveFlightRecordButton.jsx:41-47`, `BulkEditButtons.jsx:47-53`); no `['persons', …]` key (§11 #5) |
| Delete | `DeleteFlightRecordButton` → `DELETE /api/logbook/{uuid}` → `DeleteFlightRecord` → `DeleteAttachmentsForFlightRecord` (separate call, no transaction, error only logged, §11 #24) → `GenerateAircraftTable` (error ignored); UI invalidates only `['logbook']`, `['aircrafts']` (`app/ui/src/components/FlightRecord/MenuButtons/DeleteFlightRecordButton.jsx:22-23`; missing keys: §11 #5, #28) |
| Night time | `DepArrTime.handleTimeChange` (form, and bulk-edit `DepArrTimeCell`) → `useNightTime` → `POST /api/logbook/night` → `HandlerNightTime` → `app.calculateNightTime` (`app/helpers.go:67`: `GetAirportByID` ×2, parse date+time, +24 h if arrival < departure) → `nighttime.Route.NightTime()` → rounded minutes |
| Mark new PDF page | `NewPDFPageButton` → `markNewPDFPage` (`app/ui/src/util/http/logbook.jsx:186-194`) → `PUT /api/logbook/{uuid}/new-pdf-page` → `HandlerApiMarkNewPDFPage` → `MarkNewPDFPage` → `logbook.new_pdf_page`; invalidates `['flight', uuid]` only (the list also returns the flag, but no table code reads it) |
| Track upload | `AddTrackButton` / `ConvertAttachmentToTrackButton` → `uploadTrackLog` → `POST /api/logbook/track/{uuid}` → `UpdateFlightRecordTrack(uuid, sum(segments), json)` |
| Track reset | `ResetTrackButton` → `DELETE /api/logbook/track/{uuid}` → `GetFlightRecordByID` → `Distance(dep, arr)` → `UpdateFlightRecordTrack(uuid, d, nil)` |
| Signature | `SignModal` → `PUT /api/logbook/{uuid}/signature` (JSON string) → `UpdateFlightRecordSignature`; invalidates `['flight', uuid, 'signature']` |
| Custom field definitions | Fields & Layout `CustomFieldModal` → `createCustomField`/`updateCustomField` (`app/ui/src/util/http/fields.jsx:25-45`, body sent unchanged) → `/api/custom-fields/...` → `InsertCustomField`/`UpdateCustomField` → `custom_fields`; invalidates `['custom-fields']` |
| Form layout | `SaveLayoutButton` → `updateSettings` with `{...settings, logbook_profile: {..., flight_record_layout}}` → `PUT /api/settings/general` → `HandlerApiSettingsUpdate` (replaces the whole settings object except export and signature, `app/handlers_settings.go:22-50`); invalidates `['settings']` (`app/ui/src/components/FlightRecord/MenuButtons/SaveLayoutButton.jsx:17-36`) |
| Form field visibility | `ShowHideFieldsModal` switch → same `PUT /api/settings/general` path with `logbook_profile.fields_visibility`, one request per toggle (`app/ui/src/components/FlightRecord/MenuButtons/ShowHideFieldsButton.jsx:38-59`) → `FlightRecordLayout` filters children (`app/ui/src/components/FlightRecord/FlightRecordLayout.jsx:72-85`) |
| Logbook table layout | `LogbookLayout` edits → `SaveProfileButton` → `updateProfileSettings` → `PUT /api/settings/profile` → `HandlerApiSettingsProfile` (copies only `LogbookProfile`) → `['settings']` refetch → `LogbookTable` `orderedColumns` (`app/ui/src/util/http/settings.jsx:118-126`, `app/handlers_settings.go:176-198`, `app/ui/src/components/Logbook/LogbookTable.jsx:165-171`) |

## 7. Config & Constants

| Name | Value | Where | Kind |
|---|---|---|---|
| DB query timeout | 60 s | `DefaultTimeout` `internal/models/helpers.go:14` | (hardcoded) |
| Distance backfill / cache build timeout | 60 s / 120 s | `internal/models/helpers.go:66`, `:111` | (hardcoded) |
| Night threshold | sun elevation ≤ −6° | `NIGHT_SUN_ELEVATION` `internal/nighttime/nighttime.go:14` | (hardcoded) |
| Earth radius (night-time distance) | 6378100.0 m, result in NM (÷1.852) | `internal/nighttime/nighttime.go:65-68` | (hardcoded) |
| Night segment size | 1 minute of flight at average speed | `internal/nighttime/nighttime.go:94-95` | (hardcoded) |
| Night time date/time layout | `"2006-01-02 1504"` | `app/helpers.go:78`, `:88` | (hardcoded) |
| Overnight correction | arrival + 24 h if before departure | `app/helpers.go:94-96`; UI `app/ui/src/components/UIElements/DepArrTime.jsx:24` | (hardcoded) |
| gzip level for list endpoints | 5 | `app/routes.go:41-42` | (hardcoded) |
| Query `staleTime` / `gcTime` | 3600000 ms | `useLogbookQuery.js:7-8`, `useFlightQuery.js:8-9`, `useCustomFields.jsx:23-24` | (hardcoded) |
| Grid page sizes | from setting `logbook_pagination`, fallback `[5, 10, 15, 20, 25, 30, 50, 100]` | `app/ui/src/hooks/useSettings.jsx:79`, `:253-260` | (configurable) |
| Grid default page size | 20 | `app/ui/src/components/UIElements/XDataGrid/XDataGrid.jsx:19-20` | (hardcoded) |
| Previous-pages total row | shown when `logbook_totals_view === 1` | `LogbookTable.jsx:339` | (configurable) |
| Footer initial values | `settings.previous_experience` | `LogbookTable.jsx:340` | (configurable) |
| Time display format | `time_fields_auto_format`, default 1 (HH:MM) | `useSettings.jsx:305` | (configurable) |
| Date display format | `date_fields_format`, default `DD/MM/YYYY` | `useSettings.jsx:306` | (configurable) |
| Self PIC label | `self_pic_label`, default `"Self"` | `FlightRecordDetails.jsx:145`, `PICNameField.jsx:22` | (configurable) |
| Place/time input | upper-case; time digits only, max 4 | `constants.jsx:67-72` | (hardcoded) |
| Flight-time input max length | 5 | `app/ui/src/components/UIElements/TimeField.jsx:13` | (hardcoded) |
| Earliest date | 1903-12-17 | `DatePicker.jsx:25` | (hardcoded) |
| New custom field defaults | name `New Custom Field`, category `Custom`, type `text`, stats `none`, `pdf_header` `""`, `pdf_category` `""` | `app/ui/src/constants/constants.jsx:99-108` | (hardcoded) |
| Custom field stats per type | text/autocomplete/time: none,count; number/duration: none,sum,average,count; enroute: none | `CustomFieldModal.jsx:26-33` | (hardcoded) |
| Copy/return notification | 5000 ms | `app/ui/src/components/FlightRecord/MenuButtons/CopyFlightRecordButton.jsx:20`, `ReturnFlightRecordButton.jsx:38` | (hardcoded) |
| Default form layout and field visibility | `DEFAULT_PROFILE` (all fields visible; per-breakpoint grid items) | `app/ui/src/hooks/useSettings.jsx:81-239` | (configurable: overridden by `settings.logbook_profile`) |
| Form grid | breakpoints 900/600/450/300/150 px, 60 columns, row height 32 px, margin `[6, 12]`; new custom field item width 30, `minW` 4 | `app/ui/src/components/FlightRecord/FlightRecordLayout.jsx:9-10`, `:64`, `:107-108` | (hardcoded) |
| Schema version | `"107"` | `internal/driver/db_structure.go:4` | (hardcoded) |

## 8. Error Handling & Edge Cases

| Case | Behaviour | Evidence |
|---|---|---|
| DB/JSON error in handler | `handleError` logs `file:line` and returns 500 `JSONResponse{ok:false, message}` | `app/helpers.go:53-63` |
| Night-time calc error (bad date/time format, DB error) | 500 via `handleError`; the UI shows an error notification and leaves `night_time` unchanged | `app/handlers_flightrecord.go:39-43`, `app/helpers.go:73-91`, `app/ui/src/hooks/queries/useNightTime.js:11` |
| Unknown departure/arrival airport (night time) | No error: coordinates default to lat/lon 0,0 and a wrong night time is computed; the form writes it into `time.night_time` (issue 21) | `app/helpers.go:73-91`, `internal/models/airports.go:33-34`, `app/ui/src/components/UIElements/DepArrTime.jsx:65-69` |
| Missing place/time for night time | Returns 0 without error | `app/helpers.go:69-71` |
| Same dep/arr coordinates | Minute-by-minute check at the airport (circuits) | `internal/nighttime/nighttime.go:87-89` |
| Zero flight duration with different places | Speed = +Inf → night time 0 | `nighttime.go:82-84`, `:143` |
| Unknown airport in distance | Distance is computed from lat/lon 0,0 (bogus value, cached in `distanceCache`, persisted on create); 0 only for equal codes or a DB error (issue 21) | `internal/models/airports.go:33-34`, `internal/models/helpers.go:30-31`, `:45-53` |
| Empty logbook / no custom fields | Handlers emit `null`; UI normalizes to `[]` | `useLogbookQuery.js:10`, `useCustomFields.jsx:102-103` |
| Bulk save partial failure | Failed uuids stay highlighted and edit mode stays on, but the following `['logbook']` refetch passes new `rows` to the grid, so the unsaved edits of failed rows are likely lost (issue 27, Suspected) | `BulkEditButtons.jsx:44-60`, `LogbookTable.jsx:330`, `app/ui/src/components/UIElements/XDataGrid/XDataGrid.jsx:145-149`, `:263` |
| Bulk cancel | Rows restored from the query data | `BulkEditButtons.jsx:65-76` |
| Deleted custom field still in a record | Dropped from `custom_fields` on next single-record save | `app/ui/src/components/FlightRecord/MenuButtons/SaveFlightRecordButton.jsx:53-60` |
| Custom field type change | Disabled for existing fields, except `text` ↔ `autocomplete` | `CustomFieldModal.jsx:83-85`, `:163-164` |
| Custom field created after a table layout was saved | Its column is missing from the logbook table until the layout list is changed and saved (§11 #35) | `app/ui/src/components/Logbook/LogbookTable.jsx:165-171` |
| Column in the saved table layout whose custom field no longer exists | Skipped | `app/ui/src/components/Logbook/LogbookTable.jsx:169-170` |
| New custom field on a database created before schema 103 | `INSERT` omits the old `size_xs`/`size_md`/`size_lg`/`display_order` columns, which are `NOT NULL` without a default, so the insert is expected to fail (500) on SQLite and on MySQL in strict mode (§11 #29) | `internal/models/custom_fields.go:52-57`; old definition in commit `1407f99`; no column drop in `internal/driver/db_operations.go:137-185` |
| Update/delete/new-PDF-page mark of non-existent uuid | Succeeds silently (no rows-affected check) | `internal/models/flightrecords.go:74-83`, `:123-124`, `:300-306` |
| Malformed track points | No length check on inner arrays (panic) | `app/handlers_flightrecord.go:138-140` |
| Request body size | No limit applied in these handlers | Not found in code |
| Server-side validation of date/time/place | None — the UI is the only validator | Not found in code |

## 9. Integration Points

| Other system | What crosses the boundary |
|---|---|
| `ARCHITECTURE_APPLICATION.md` | Route registration (`app/routes.go:40-61`, `:154-160`), `writeJSON`/`writeOkResponse`/`handleError` (`app/helpers.go`), startup distance tasks (`app/main.go:204-208`) |
| `ARCHITECTURE_AUTH.md` | `Auth` middleware on all endpoints here; UI fetchers send `Authorization: Bearer` from `getAuthToken()`. API keys are accepted too; a read-only key gets 403 for every method except GET/HEAD/OPTIONS, including the calculation-only `POST /api/logbook/night` (`app/handlers_auth.go:141-164`, `:203-205`) |
| `ARCHITECTURE_DATABASE.md` | `logbook`, `custom_fields` tables, `logbook_view`, `validateDB` (adds columns, never drops them, §11 #29), v5 data overhaul (dates, minutes, duration custom fields); schema 107 |
| `ARCHITECTURE_SETTINGS.md` | Header names (`fieldName`/`fieldNameF`), time/date formats, `self_pic_label`, `logbook_pagination`, `logbook_totals_view`, `previous_experience`; `settings.logbook_profile` (`Profile`, `DEFAULT_PROFILE`, `PUT /api/settings/profile` `app/handlers_settings.go:176-198`, `PUT /api/settings/general`, `PUT /api/settings/user-profile` `app/handlers_settings.go:200-236`). The custom-field UI (`app/ui/src/components/Settings/CustomFields/`) and the table layout card (`app/ui/src/components/Settings/LogbookLayout/`) are rendered on the Fields & Layout page (`app/ui/src/components/Settings/FieldsAndLayout.jsx:47-56`) and documented here in §4.4 |
| `ARCHITECTURE_AIRCRAFT_AIRPORTS.md` | `GenerateAircraftTable` after every create/update/delete; `GetAirportByID` for night time (unknown codes → lat/lon 0,0, §11 #21 and that doc's §11 #1); `Distance` + `distanceCache`; `/api/distance`; model `time_fields_auto_fill` via `useModelsCategoriesQuery` (`FlightRecordDetails.jsx:141-169`) |
| `ARCHITECTURE_PERSONS.md` | `FlightRecordPersons` card on the record page; `copyPersonsFlightRecord` after a "Return" save; `person_to_log` not cleaned on delete; record save/delete never invalidate `['persons', …]` query keys (§11 #5) |
| `ARCHITECTURE_CURRENCY_LICENSING.md` | `Attachments` card; `DeleteAttachmentsForFlightRecord` on delete (non-transactional, §11 #24); KML/GPX → track via `uploadTrackLog`; Currency page consumes `useLogbookQuery`, saves invalidate `['currency']` |
| `ARCHITECTURE_STATS_AND_MAP.md` | Stats pages and Map consume `['logbook']` / `['logbook','map']`; `FlightMap` draws the record route/track according to the localStorage map options (`MAP_OPTIONS_NAME`, `app/ui/src/components/FlightMap/FlightMap.jsx:46`), not the `options` prop `FlightRecord` passes (§11 #22); custom-field stats in `app/ui/src/components/Stats/Dashboard/CustomFieldsTiles.jsx` and `app/ui/src/components/Stats/helpers.jsx` |
| `ARCHITECTURE_PDF_EXPORT.md` | `GetFlightRecordsForExport` (`app/handlers_export.go:96`, now including `custom_fields` and `new_pdf_page`), `CalculateTotals`, signature; custom-field columns labelled by `pdf_header` or `name` and grouped by `pdf_category` or `category` (`internal/pdfexport/layout.go:306-319`); `new_pdf_page` forces a page break (`internal/pdfexport/pdfexport_a4.go:63`, `internal/pdfexport/pdfexport_a5.go:75`); `PDFExportButton`/`CSVExportButton` in the logbook toolbar |
| `ARCHITECTURE_IMPORT.md` | `InsertFlightRecord`, `calculateNightTime` with night-landing swap, `GetFlightRecords` for duplicate detection, `GetCustomFields` (`app/handlers_import.go:50`, `:150`, `:194-216`); `ImportTable` renders `LogbookTable` for the preview with `isImportTable` (date without link) but without its own `tableId` (`app/ui/src/components/Import/ImportTable.jsx:25-33`), so it shares the logbook grid's localStorage state and footer settings (§13 Gotchas) |
| `ARCHITECTURE_FRONTEND.md` | Query-hook pattern, `handleFetch`, `queryClient`, `XDataGrid`, `constants.jsx`, router (`main.jsx`) |

## 10. Testing

| Test | Covers | Run |
|---|---|---|
| `internal/nighttime/nighttime_test.go` | `TestKnownNightTime` `:11`, `TestKnownNightTime2` `:33`, `TestAllNightTime` `:55`, `TestAllDayTime` `:77` — night minutes and night landing | `make test` (`go test -v ./... -coverpkg=./...`, `Makefile:32-33`; needs `make build_ui` first) |
| `app/ui/src/components/Logbook/helpers.test.jsx` | `dateWithDepartureTimeComparator` (date order, departure-time tie-break, missing values) and its use in `createDateColumn` (`:15-46`) | `npm test` in `app/ui` |
| `app/routes_test.go` | `TestIOSClientRoutes` `:105`, `TestIOSClientRoutesAuth` `:121` — the logbook, custom-field and distance routes used by the external iOS client stay registered and behind `Auth` (list `:31-70`; `new-pdf-page` is not in it) | `make test` |
| `app/ui/src/hooks/useCustomFields.test.jsx` | `getEnroute` parsing (`:62-134`) | `npm test` in `app/ui` (vitest, `app/ui/package.json:11`) |

Gaps: no tests for the behaviour of any handler in scope, the SQL in `flightrecords.go`/`custom_fields.go` (either engine), `calculateNightTime`, `prepareFlightDataForAPI`, the `DepArrTime` total-time logic (`app/ui/src/components/UIElements/DepArrTime.jsx:15-27`, `:45-70`), `calculateDistance`, `customFieldsCategories`, bulk edit, the other `LogbookTable` column factories and profile ordering, `CustomFieldAutocomplete` options, or the form layout/visibility handling in `FlightRecordLayout`.

## 11. Known Issues & Tech Debt

| # | Issue | Location | Status (Confirmed/Suspected) | Severity | verified: 2026-12-24 |
|---|---|---|---|---|---|
| 1 | **Fixed.** "Return" put a dayjs **object** into `date`; an untouched date was stored in `logbook.date` as an ISO UTC timestamp (e.g. `2026-10-13T22:00:00.000Z`), which also broke the night-time date parsing. Regression from commit `8b2fa8d`. Records saved that way by earlier v5 builds keep the bad value: no migration rewrites them (`internal/driver/data_overhaul.go` runs only for schema < 100, `internal/driver/driver.go:51`) | `app/ui/src/components/FlightRecord/MenuButtons/ReturnFlightRecordButton.jsx:21`; no server validation `internal/models/flightrecords.go:87-116` | Fixed in commit `547db20` (v5.0.2) — `.format("YYYY-MM-DD")` restored | — (was MAJOR) | ✓ |
| 2 | **Fixed.** The night-time endpoint wrote no response on error, so the client failed on an empty 200 body. It now answers 500 through `handleError`; `handleFetch` throws and `useNightTime` shows the notification | `app/handlers_flightrecord.go:39-43`, `app/ui/src/util/http/http.jsx:16-28`, `app/ui/src/hooks/queries/useNightTime.js:11` | Fixed in commit `547db20` (v5.0.2) | — (was MINOR) | ✓ |
| 3 | Distance is inconsistent: create overwrites the UI value with the direct great-circle distance (ignores `enroute`); update stores the client value; track reset recomputes the direct distance | `internal/models/flightrecords.go:91`, `:71`; `app/handlers_flightrecord.go:168`; UI `useCustomFields.jsx:79-99` | Confirmed — `InsertFlightRecord` overwrites with `m.Distance(dep, arr)` (no enroute); `UpdateFlightRecord` binds the body `distance` | MINOR | ✓ |
| 4 | `PUT /logbook/{uuid}` and `PUT /custom-fields/{uuid}` ignore the URL param and update by body `uuid`; no rows-affected check, so a wrong or empty uuid still returns OK | `app/handlers_flightrecord.go:106-123`, `app/handlers_custom_fields.go:54-68`, `internal/models/flightrecords.go:74-83` | Confirmed — `UPDATE … WHERE uuid = ?` bound to the body uuid; `ExecContext` result ignored (`internal/models/custom_fields.go:70-72` likewise) | MINOR | ✓ |
| 5 | Deleting a flight leaves `person_to_log` rows (only attachments are cleaned); orphan roles still appear in `GetPersonsRoles`. Single-record save, bulk save and delete also never invalidate `['persons', …]` keys, so the person view (`['persons','flights',uuid]`, staleTime 1 h) shows edited or deleted flights for up to 1 h, and a Return save's `copyPersonsFlightRecord` leaves `['persons','flights']` / `['persons','roles']` stale. See `ARCHITECTURE_PERSONS.md` §11 #2, #4 | `app/handlers_flightrecord.go:52-70`, `internal/models/persons.go:213`, `app/ui/src/components/FlightRecord/MenuButtons/SaveFlightRecordButton.jsx:32-47`, `app/ui/src/components/Logbook/BulkEditButtons.jsx:47-53`, `app/ui/src/components/FlightRecord/MenuButtons/DeleteFlightRecordButton.jsx:22-23`, `app/ui/src/components/Persons/PersonView.jsx:35-41` | Confirmed — no `person_to_log` delete in the handler; no persons key in any of the three invalidation lists | MINOR | ✓ |
| 6 | Deleting a custom field leaves its values in `logbook.custom_fields`; only the single-record save filters them, bulk save does not. The delete confirmation nevertheless says it "will remove all data associated with this field" | `internal/models/custom_fields.go:77-85`, `app/ui/src/components/FlightRecord/MenuButtons/SaveFlightRecordButton.jsx:53-60`, `BulkEditButtons.jsx:32-37`, `app/ui/src/components/Settings/CustomFields/DeleteCustomFieldButton.jsx:27-28` | Confirmed — `DELETE FROM custom_fields` only; bulk save sends grid rows unfiltered | MINOR | ✓ |
| 7 | Custom field `category` stores the header **display text**. Renaming a standard group header (with `enable_custom_names` on), or toggling `enable_custom_names` when the stored headers differ from the defaults, makes fields saved under the old text match no standard group. Since commit `9bb8263` such a field no longer vanishes: the old text becomes a user-defined category and the column moves to its own group at the end of the table, named after the old header. A category with leading/trailing spaces still vanishes, because `userDefinedCategories` is trimmed while the column filter compares the raw value. Toggling alone with default headers is harmless: the backend defaults equal the UI defaults (`internal/models/models_defaults.go:39-52` vs `useSettings.jsx:7-41`) | `CustomFieldModal.jsx:136-145`, `app/ui/src/hooks/useCustomFields.jsx:29-58`, `app/ui/src/components/Logbook/helpers.jsx:131`, `LogbookTable.jsx:145-147`, `useSettings.jsx:268-286` | Confirmed — strict `field.category === category` filter against the current header text; `.trim()` only in `useCustomFields.jsx:12`, `:56` | MINOR (reduced: column moves instead of vanishing) | ✓ |
| 8 | Track upload indexes `track[i][0..1]` without checking the inner length; a malformed body panics the handler (no `Recoverer` middleware; `net/http` drops the connection) | `app/handlers_flightrecord.go:138-140`, `app/routes.go:9-22` | Confirmed — no length check before indexing; `routes()` registers no `middleware.Recoverer` | MINOR | ✓ |
| 9 | Night-time rounding differs: UI endpoint rounds, import truncates | `app/handlers_flightrecord.go:46` vs `app/handlers_import.go:202` | Confirmed — `math.Round(night.Minutes())` vs `int(night.Minutes())` | MINOR | ✓ |
| 10 | **Fixed.** `nightSegment` truncated midpoint offsets to whole minutes, so leaf timestamps drifted near twilight boundaries. It now uses a fractional duration; the expected values of two tests changed (16 → 18 and 376 → 379 minutes). Night times stored before the fix are not recalculated | `internal/nighttime/nighttime.go:130-131`, `internal/nighttime/nighttime_test.go:27`, `:49` | Fixed in commit `d61421f` (v5.0.0-beta3) | — (was MINOR) | ✓ |
| 11 | PDF export success toast is bound to `isPending`, so "PDF Exported successfully" shows when the export starts, even if it then fails. Same bug in `app/ui/src/components/PdfExport/MenuButtons/ExportButton.jsx:29`, see `ARCHITECTURE_PDF_EXPORT.md` §11 #6 | `app/ui/src/components/Logbook/PDFExportButton.jsx:34` | Confirmed — `useSuccessNotification({ isSuccess: isExporting })` | MINOR | ✓ |
| 12 | Time format setting is ignored by the bulk-edit ME and SIM cells (no `fieldFormat` → default 1) and by the SIM time input on the form | `LogbookTable.jsx:98-103`, `:135-140`; `app/ui/src/components/Logbook/helpers.jsx:92`; `FlightRecordDetails.jsx:227`; `app/ui/src/components/UIElements/TimeField.jsx:12` | Confirmed — these calls pass no `fieldFormat`, so the default 1 applies | MINOR | ✓ |
| 13 | `FLIGHT_INITIAL_STATE.date` is evaluated once at module load, so a tab left open past midnight defaults new flights to the previous day | `app/ui/src/constants/constants.jsx:16` | Confirmed — `dayjs()` is called in a module-level constant | MINOR | ✓ |
| 14 | Records started via New (toolbar/menu) or Return have no `track` key, so `flight.track === null` is false and leaving a place field never sets the live distance (the server computes it on insert). Copy inherits `track` (`CopyFlightRecordButton.jsx:18`, `null` for trackless records), and the enroute blur sets distance unconditionally (`FlightRecordDetails.jsx:109-113`) | `constants.jsx:14-52`, `app/ui/src/components/UIElements/DepArrPlace.jsx:37`, `FlightRecord.jsx:26-33` | Confirmed — strict `=== null` compared against `undefined` | MINOR | ✓ |
| 15 | `logbook_view` windows order only by `(date, departure_time)`; ties (e.g. several sim sessions with empty times on one day) may give non-deterministic `rn` and prev/next. Same issue: `ARCHITECTURE_DATABASE.md` §11 #22 | `internal/driver/db_structure.go:186`, `:207-208` | Suspected — create two tied records and compare `rn`/`prev_uuid` across requests and engines | MINOR | ✓ |
| 16 | Single-record reads (`GetFlightRecordByID`, `GetFlightRecordSignature`) go through `logbook_view`, whose window functions and attachment aggregation cover the whole table; every save also runs `GenerateAircraftTable` (N times for a bulk save of N rows) | `internal/models/flightrecords.go:39`, `:271`; `app/handlers_flightrecord.go:67`, `:95`, `:121`; `BulkEditButtons.jsx:35-42` | Suspected (performance) — time with a large logbook | MINOR | ✓ |
| 17 | `logbook_view` does not `IFNULL` the nullable text columns that are scanned into Go `string`; one NULL (legacy DB, manual edit) fails the whole list. Same issue: `ARCHITECTURE_DATABASE.md` §11 #22 | `internal/driver/db_structure.go:187-192`, `internal/models/flightrecords.go:150-156` | Suspected — set one `pic_name` to NULL and call `GET /api/logbook/data` | MINOR | ✓ |
| 18 | `number` custom values are stored as strings from the form but as ints from bulk edit (mixed JSON types; consumers currently parse both). Bulk edit also `parseInt`s every keystroke, so decimal `number` values are truncated (a stored `1.5` becomes `1` on any edit) and a `.` cannot be typed | `FlightRecordDetails.jsx:276-289`, `app/ui/src/components/UIElements/TextField.jsx:8`, `app/ui/src/components/Logbook/EditCells/NumberCell.jsx:11-14`, `app/ui/src/components/Logbook/helpers.jsx:156-157` | Confirmed — `TextField` passes `event.target.value` (string); `NumberCell` stores `parseInt(value, 10)` | MINOR | ✓ |
| 19 | Custom-field write handlers return a bare JSON string instead of `JSONResponse` | `app/handlers_custom_fields.go:51`, `:67`, `:77` | Confirmed — `writeJSON(w, http.StatusOK, "…")` | MINOR | ✓ |
| 20 | Duplicate haversine implementation | `internal/nighttime/nighttime.go:59-69` vs `internal/utils/distance.go:14-24` | Confirmed — same formula and Earth radius in both files | MINOR | ✓ |
| 21 | Unknown airport codes (a strip missing from the airport DB, a mistyped code) are not errors: `GetAirportByID` returns a zero-value `Airport` on `sql.ErrNoRows`, so `Distance` returns, and caches, the distance from lat/lon 0,0, and `calculateNightTime` computes night time at 0,0. Both values are persisted: the create distance, the live distance the form saves on update, the form's `time.night_time` and import. See also `ARCHITECTURE_AIRCRAFT_AIRPORTS.md` §11 #1, `ARCHITECTURE_DATABASE.md` §11 #6 | `internal/models/airports.go:33-34`, `internal/models/helpers.go:45-53`, `app/helpers.go:73-110`, `internal/models/flightrecords.go:91`, `app/ui/src/components/UIElements/DepArrPlace.jsx:37-38`, `app/ui/src/components/UIElements/DepArrTime.jsx:65-69`, `app/handlers_import.go:190-202` | Confirmed — `ErrNoRows` is mapped to a nil error; callers check only `err != nil` and nothing checks for zero coordinates | MAJOR | ✓ |
| 22 | `FlightRecord` builds a track/route `options` object and passes it to `FlightMap`, which has had no `options` prop since commit `2822577`. This is dead code: the record map follows the global localStorage map options | `FlightRecord.jsx:69-73`, `:86`; `app/ui/src/components/FlightMap/FlightMap.jsx:45-46` | Confirmed — `FlightMap` signature is `({ data, title, sx, airportsMap })`; `git show 2822577` removed `options = DEFAULT_OPTIONS` | MINOR | ✓ |
| 23 | Track-derived distance gets overwritten by the great-circle/enroute distance. The enroute blur sets `distance` with no track check, both in the form and in the bulk cell, and the bulk cell marks the row edited even when nothing changed. Bulk place edits (`DepArrPlaceCell` → `DepArrPlace`) pass grid rows from `GetFlightRecords`, which never selects `track`, so `track === null` is always true there. The next save persists the value via `UpdateFlightRecord` | `FlightRecordDetails.jsx:109-113`, `app/ui/src/components/Logbook/EditCells/EnrouteCell.jsx:21-25`, `app/ui/src/components/Logbook/EditCells/DepArrPlaceCell.jsx:12-21`, `app/ui/src/components/UIElements/DepArrPlace.jsx:37`, `internal/models/flightrecords.go:132-141` | Confirmed — the list SELECT has no `track`, and a nil `[]byte` encodes as JSON `null` (`internal/models/structs.go:68`) | MINOR | ✓ |
| 24 | Flight delete and attachment cleanup are two separate, non-transactional calls. An attachment-delete error is only logged and the handler still answers OK, leaving orphan `attachments` rows | `app/handlers_flightrecord.go:55-69` | Confirmed — no transaction; `errorLog.Println` then `writeOkResponse` | MINOR | ✓ |
| 25 | `LogbookTable` destructures `isSettingsLoading` from `useSettings()`, which returns it as `isLoading`. The variable is always `undefined`, so the settings-loading guards on columns and grouping never apply: columns are first built with empty header names (`fieldName` returns `""` while loading), then rebuilt | `LogbookTable.jsx:34`, `:51`, `:174`; `useSettings.jsx:244`, `:301` | Confirmed — the hook's return object has no `isSettingsLoading` key | MINOR | ✓ |
| 26 | Copy carries the source `track` into the new-record state. The map shows the copied track until save (the insert does not store it), and the menu offers "Reset track" for uuid `new`. That calls `DELETE /api/logbook/track/new`, where `GetFlightRecordByID("new")` finds no row and the handler answers 500 | `CopyFlightRecordButton.jsx:18`, `FlightRecordMenuButtons.jsx:65`, `app/handlers_flightrecord.go:161-165`, `internal/models/flightrecords.go:27-52` (`GetFlightRecordByID`: `Scan` returns `sql.ErrNoRows`) | Confirmed — every other record action in the menu is gated by `uuid !== "new"` (`isSaved`, `FlightRecordMenuButtons.jsx:39`, `:58-66`), Reset track only by `flight.track` | MINOR | ✓ |
| 27 | After a bulk save with failures, `['logbook']` is invalidated and the refetched array reaches the grid as new `rows`, replacing rows edited via `apiRef.updateRows`. The failed rows stay marked, but their unsaved edits are probably gone, so a retry would resend server data | `BulkEditButtons.jsx:44-53`, `LogbookTable.jsx:330`, `app/ui/src/components/UIElements/XDataGrid/XDataGrid.jsx:145-149`, `:263` | Suspected — fail one PUT while another succeeds, then check the failed row's cells before retrying (an unchanged refetch may keep the same array through query structural sharing) | MINOR | ✓ |
| 28 | Flight delete invalidates only `['logbook']` and `['aircrafts']`. Still stale for up to 1 h (`staleTime` 1 h): `['flight', …]` (the deleted record stays cached, so browser Back reopens it, and cached neighbours keep `prev_uuid`/`next_uuid` pointing to it, `FlightTitle.jsx:17-30`); `['models-categories']` (per-model `total_time` summed from `logbook_view`, shown on the Aircrafts categories table); `['attachments']` (the server deletes the record's attachments, but the global Attachments page still lists them, see `ARCHITECTURE_CURRENCY_LICENSING.md` §11 #13); `['persons', …]` (§11 #5). Not affected: `['currency']` holds only the currency definitions; currency values are derived from `['logbook']` | `app/ui/src/components/FlightRecord/MenuButtons/DeleteFlightRecordButton.jsx:22-23`, `app/ui/src/hooks/queries/useFlightQuery.js:8-10`, `app/ui/src/hooks/queries/useModelsCategoriesQuery.js:5-9`, `internal/models/aircrafts.go:87-98`, `app/ui/src/components/Aircrafts/CategoriesTable.jsx:53-60`, `app/handlers_flightrecord.go:61`, `app/ui/src/components/Attachments/Attachments.jsx:16-19`, `internal/models/currency.go:7-10`, `app/ui/src/components/Currency/Currency.jsx:13` | Confirmed — invalidation list read; the delete is only reachable from the record page, so `['flight', uuid]` is always cached at that point (`FlightRecord.jsx:22`) | MINOR | ✓ |
| 29 | Creating a custom field on a database whose `custom_fields` table existed before schema 103. Commit `9bb8263` removed `size_xs`, `size_md`, `size_lg` and `display_order` from the table definition and from `InsertCustomField`, but `validateDB` only adds columns. Upgraded databases keep the four columns as `NOT NULL` without a default (definition unchanged since commit `1407f99`), so the current `INSERT` that omits them should fail: SQLite raises a NOT NULL constraint error, MySQL in strict mode raises "doesn't have a default value". Updates and reads are unaffected. Fresh installs are fine. See `ARCHITECTURE_DATABASE.md` | `internal/models/custom_fields.go:48-60`, `internal/driver/db_structure.go:147-156`, `internal/driver/db_operations.go:137-185`, `git show 9bb8263 -- internal/driver/db_structure.go` | Confirmed (code path, not run) — no `DROP COLUMN` or migration for these columns anywhere in `internal/driver`; MySQL in non-strict mode would insert 0 with a warning | MAJOR | ✓ |
| 30 | **Fixed.** The Fields dialog's single "Simulator" switch saved the key `simulator`, which matched no form child. The dialog now has separate `sim.type` and `sim.time` switches | `app/ui/src/components/FlightRecord/MenuButtons/ShowHideFieldsButton.jsx:75-76`, `app/ui/src/components/FlightRecord/FlightRecordDetails.jsx:223-228` | Fixed in commit `63a80bf` (v5.0.0-beta1) | — (was MINOR) | ✓ |
| 31 | The date picker on the record form is labelled with the **Total time** header name (`fieldNameF("total")`, default "Total Time") instead of the date header. Regression from commit `9bb8263`; before it the label was `fieldNameF("date")` | `app/ui/src/components/FlightRecord/FlightRecordDetails.jsx:117`, `:184` | Confirmed — `labels.date` is built from `"total"`; `git show 4c65b86:app/ui/src/components/FlightRecord/FlightRecordDetails.jsx` used `"date"` | MINOR | ✓ |
| 32 | **Fixed.** Columns removed in Settings → Fields & Layout → "Logbook Table Layout" were only moved to the end of the table. `LogbookTable` now renders exactly the saved `table_columns` list, so removed columns disappear (side effect: #35) | `app/ui/src/components/Logbook/LogbookTable.jsx:165-171`, `app/ui/src/components/Settings/LogbookLayout/LogbookLayout.jsx:113-120` | Fixed in commit `8f23847` (v5.0.0-beta1) | — (was MINOR) | ✓ |
| 33 | Dead constant: `FIELDS_VISIBILITY_KEY` is no longer read. Field-visibility choices saved by earlier versions in localStorage were not migrated to `logbook_profile`, so every field shows again after the upgrade. The unused `CustomFields.jsx` form component, previously listed here, was deleted in commit `5ab806c` | `app/ui/src/constants/constants.jsx:110` | Confirmed — no import of `FIELDS_VISIBILITY_KEY` in `app/ui/src` | MINOR | ✓ |
| 34 | **Fixed.** The saved form layout was copied into state only on mount, so a hard reload of a record URL showed `DEFAULT_PROFILE`. An effect now re-syncs `layouts` when `logbookProfile.flightRecordLayout` changes outside layout mode | `app/ui/src/components/FlightRecord/FlightRecordDetails.jsx:97-105` | Fixed in commit `01c1d64` (v5.0.0-beta3) | — (was MINOR) | ✓ |
| 35 | A custom field created after a table layout was saved does not appear in the logbook table (nor in the import preview): `LogbookTable` renders only the fields listed in `table_columns`, and creating a field does not add it. The Logbook Table Layout card still shows the new field under "Visible columns", because it appends unsaved columns for display only, and pressing Save without reordering, adding or removing a column sends the old list. A new standard column would be dropped the same way | `app/ui/src/components/Logbook/LogbookTable.jsx:165-171`, `app/ui/src/components/Settings/LogbookLayout/LogbookLayout.jsx:81-88`, `:98-138`, `app/ui/src/components/Settings/LogbookLayout/SaveProfileButton.jsx:13-14`, `app/ui/src/components/Settings/CustomFields/CustomFieldModal.jsx:47-52` | Confirmed (code path, not run) — `order.map(…)` over the saved list; only `handleReorder`/`handleRemove`/`handleAdd`/`handleReset` write `table_columns` | MINOR | ✓ |
| 36 | Marking "New PDF Page" discards unsaved form edits: the mutation invalidates `['flight', uuid]`, the refetched record differs, and the `FlightRecord` effect replaces the whole local state with it. Track upload, conversion and reset invalidate the same key and have the same effect | `app/ui/src/components/FlightRecord/MenuButtons/NewPDFPageButton.jsx:17-20`, `app/ui/src/components/FlightRecord/FlightRecord.jsx:36-38`, `app/ui/src/components/FlightRecord/MenuButtons/ResetTrackButton.jsx:18-22`, `app/ui/src/components/FlightRecordAttachment/AddTrackButton.jsx:31-35` | Confirmed (code path, not run) — `setFlight({ ...data, redraw })` does not merge local changes | MINOR | ✓ |
| 37 | The "PDF Category" input is disabled when the category is a default one, but a value entered earlier is kept and still sent. The PDF export prefers `pdf_category` over `category`, so after moving such a field to a default category the PDF keeps grouping it under the old, now non-editable text | `app/ui/src/components/Settings/CustomFields/CustomFieldModal.jsx:87-99`, `:149-156`, `internal/pdfexport/layout.go:314-318` | Confirmed (code path, not run) — `handleChange` never clears `pdf_category` | MINOR | ✓ |

## 12. Rules for Future Development

### Recipe A — add a standard column to flight records (e.g. a new time field)

1. `internal/driver/db_structure.go`: add the column to `logbookTable` (`:24-55`) with a `ColumnType` that covers both engines. Add it to **both** SQL strings of `logbookView` (`:181-210` SQLite, `:211-238` MySQL), wrapping it in `IFNULL` if it is nullable. Bump `schemaVersion` (`:4`; the latest example of the whole path is `new_pdf_page`, commit `2f024b7`). `validateDB` only adds columns and recreates views (`internal/driver/driver.go:58-93`). A type change needs an explicit migration like `internal/driver/data_overhaul.go`.
2. `internal/models/structs.go`: add the field to `FlightRecord` with its JSON tag. If it counts toward totals, also add it to `CalculateTotals` (`internal/models/flightrecords.go:4`).
3. `internal/models/flightrecords.go`: update the SELECT + `Scan` lists in `GetFlightRecordByID`, `GetFlightRecords`, `GetFlightRecordsForMap`, `GetFlightRecordsForExport` (if exported), plus the INSERT column/placeholder lists and the UPDATE SET list. The column order must match exactly.
4. UI: `FLIGHT_INITIAL_STATE` (`app/ui/src/constants/constants.jsx:14-52`); the form: a keyed `<div>` child of `FlightRecordLayout` in `FlightRecordDetails.jsx` (for a time field add it to `TIME_FIELDS` `:47-50` and `labels` `:115-139`), a grid item for **every** breakpoint plus a `fieldsVisibility` entry in `DEFAULT_PROFILE` (`app/ui/src/hooks/useSettings.jsx:81-239`; saved profiles lack the item, see §13 Gotchas), and a switch in `ShowHideFieldsButton.jsx:62-79`; the table column + group (`LogbookTable.jsx`) and the column list of the table layout card (`app/ui/src/components/Settings/LogbookLayout/LogbookLayout.jsx:24-52`; users with a saved `table_columns` list do not see the new column until they re-save it, §11 #35); and the header name keys (see `ARCHITECTURE_SETTINGS.md`: `ColumnsHeader` `internal/models/structs.go:166-199` and the UI default names).
5. Check the consumers: import mapping (`ARCHITECTURE_IMPORT.md`), PDF/CSV export (`ARCHITECTURE_PDF_EXPORT.md`), stats `TIME_FIELDS` (`app/ui/src/util/helpers.jsx:53-57`), currency metrics.

### Recipe B — add a logbook endpoint

1. Add the handler to `app/handlers_flightrecord.go` (record-level) or `app/handlers_logbook.go` (list-level). Use `handleError` / `writeOkResponse` / `writeJSON`, and take the target uuid from `chi.URLParam`. Follow every `app.handleError(w, err)` with `return`, because the helper does not stop the handler (`app/helpers.go:53-63`). Answer mutations with `writeOkResponse`. For writes that change aircraft model/registration (or add/remove records), call `_ = app.db.GenerateAircraftTable()` before responding, as create/update/delete do (`app/handlers_flightrecord.go:67`, `:95`, `:121`).
2. Register it inside `r.Route("/logbook", …)` in `app/routes.go:40-61`, which is under `r.Use(app.Auth)`. Add `middleware.Compress(5)` for large list responses.
3. Put the SQL in a `DBModel` method in `internal/models/flightrecords.go`, using `ContextWithDefaultTimeout`, `?` placeholders and SQL valid on both engines. Read from `logbook_view` when computed fields are needed, and write to `logbook`.
4. UI: add the fetcher to `app/ui/src/util/http/logbook.jsx` (Bearer header, `handleFetch`). Add a hook in `hooks/queries/` with a key under `['logbook']` or `['flight', id]` so the existing invalidations cover it.

### Recipe C — add a custom field type

1. `CustomFieldModal.jsx:23-33`: add the type and its stats functions; decide whether existing fields may switch to it (`:83-85`). Update the help text in `app/ui/src/components/Settings/CustomFields/HelpButton.jsx:4-44` (`autocomplete` is not described there yet).
2. Form input: `getFieldProps` (`app/ui/src/components/FlightRecord/FlightRecordDetails.jsx:28-45`) and the custom-field render branch (`:246-291`). A type that needs its own component gets its own branch, like `CustomFieldAutocomplete` (`:71-91`, `:264-274`).
3. Table: aggregation and bulk-edit cell in `createCustomFieldColumns` (`app/ui/src/components/Logbook/helpers.jsx:126-169`). Add a new `EditCells/*` component if needed.
4. Stats: `updateCustomFieldTotals` (`app/ui/src/util/helpers.jsx:85-108`; types that only support `count` must be listed at `:98`), the dashboard tiles' `calculateStats` (`app/ui/src/components/Stats/Dashboard/CustomFieldsTiles.jsx:14-52`, duration vs number parsing `:26`, `:38`) and `buildCustomFieldColumns` (`app/ui/src/components/Stats/helpers.jsx:22`, `isDuration` `:27`). See `ARCHITECTURE_STATS_AND_MAP.md`.
5. If stored values need conversion, write a migration (see `migrateCustomFields`, `internal/driver/data_overhaul.go:102`). The backend stores values as opaque JSON.
6. Import: `marshallItem` copies `custom_fields.*` values raw, with no per-type conversion (`app/ui/src/components/Import/helpers.jsx:70-77`). Add a conversion there if the type needs one. See `ARCHITECTURE_IMPORT.md`.
7. PDF: `buildLayout` formats `duration` and `number` specially and prints every other type as raw text (`internal/pdfexport/layout.go:321-342`). See `ARCHITECTURE_PDF_EXPORT.md`.

### Recipe D — make a column bulk-editable

Add a `renderCell` under `isBulkEdit` in `LogbookTable.jsx`, using an `EditCells/*` component that calls `params.api.updateRows` and `callBackFunction(uuid)`. Pass `fieldFormat={timeFieldsFormat}` to time cells (see issue 12). `BulkEditButtons` saves whole rows with `updateFlightRecord`, so no backend change is needed if the field already round-trips through `UpdateFlightRecord`.

### Recipe E — change night-time logic

Edit `internal/nighttime/nighttime.go` and extend `nighttime_test.go` with a known route. Remember the two callers, `HandlerNightTime` (rounds) and `app/handlers_import.go:194-211` (truncates, swaps night landings).

### Cross-check list (every change in this system)

- [ ] SQL valid on **SQLite and MySQL**; view edited in both strings; `schemaVersion` bumped for schema/view changes
- [ ] All four SELECT/Scan lists and the INSERT/UPDATE lists still match `FlightRecord`
- [ ] New route inside the `/api` group with `Auth` (`app/routes.go:26-27`); routes in the iOS client list (`app/routes_test.go:31-70`) are not renamed or removed
- [ ] Every `handleError` followed by `return`; mutations answer with `writeOkResponse`
- [ ] UI invalidates `['logbook']` (which covers `['logbook','map']`), `['flight', uuid]`, and `['aircrafts']`/`['models-categories']`/`['currency']` when aircraft or times change, plus `['persons']` when records are deleted or persons are copied (missing today, §11 #5; see `ARCHITECTURE_PERSONS.md`)
- [ ] Time values stay integer minutes and dates stay `YYYY-MM-DD` strings (format with `dayjs(...).format('YYYY-MM-DD')`, never pass a dayjs object)
- [ ] `prepareFlightDataForAPI` still produces a Go-decodable body (ints for times and landings, string for `custom_fields`)
- [ ] Import, PDF export, CSV export and stats still handle the field
- [ ] Form field keys are the same in `FlightRecordDetails` (`<div key>`), `DEFAULT_PROFILE` (`app/ui/src/hooks/useSettings.jsx:81-239`) and the `ShowHideFieldsButton` ids (a mismatch silently hides nothing, as in the fixed §11 #30); logbook column `field` names are the same in `LogbookTable` and `LogbookLayout`
- [ ] Custom-field schema changes: `validateDB` never drops or relaxes columns, so a removed `NOT NULL` column needs an explicit migration (§11 #29)
- [ ] `go vet ./...` + `make test` (after `make build_ui`) and `npm test` / lint in `app/ui`
- [ ] `CHANGELOG.md` `[Unreleased]` bullet (`- New:` / `- Update:` / `- Fix:`) and the same bullet in the README copy (the `## [Unreleased]` block under `# Changelog`, `README.md:68`; after a release the block is absent from both files and must be recreated)

## 13. AI Notes

### Mental Model

The backend is a thin CRUD layer: handlers decode `FlightRecord` JSON and pass it straight to SQL, with no validation. The derived values (record number, prev/next, cross-country time, track flag, attachment count) come from `logbook_view` and `processFlightrecord`. Most of the logic lives in the UI: total-time calculation, propagating time to other fields, PIC/model auto-fill, client distance with enroute waypoints, and custom-field sanitising. The server adds only the UUID, the create-time distance, the track-length distance on upload and the direct distance on track reset, the night-time computation, and the aircraft-table refresh after every create/update/delete (`app/handlers_flightrecord.go:86`, `:137-140`, `:168`, `:67`, `:95`, `:121`). The `FlightRecord` page keeps one `flight` state object edited through dotted-key `handleChange`. The table's bulk edit mutates grid rows in place and saves them one by one. Presentation preferences (form grid layout, form field visibility, table column order) live in the shared settings object as `logbook_profile`; the UI falls back to `DEFAULT_PROFILE` for missing keys.

### Gotchas

- Update reads the record id from the **body**, not the URL (`app/handlers_flightrecord.go:106-114`).
- `track` is base64 in JSON because it is a Go `[]byte`. Decode it with `atob` before `JSON.parse`.
- `custom_fields` is a **string** in the API and an **object** in the UI. Only `app/ui/src/util/http/logbook.jsx` converts between the two.
- Create recomputes distance on the server; update trusts the client.
- Leaving a time field overwrites `night_time` with the computed value, even if the pilot typed one (`app/ui/src/components/UIElements/DepArrTime.jsx:65-69`). Night landings are never auto-set from the UI, because the endpoint drops `IsNightLanding` (`app/handlers_flightrecord.go:39`).
- Changing total time also rewrites every other time field (except `night_time`) that equalled the old non-zero total (`app/ui/src/components/UIElements/DepArrTime.jsx:58-62`). Bulk-edit time cells run the same code.
- Custom-field columns are matched by header **display name**; unmatched categories become their own groups (issue 7).
- Form fields are identified by the `key` of their `<div>` in `FlightRecordDetails`; layout items (`i`) and visibility flags use the same ids. Only custom fields missing from a saved layout are appended automatically (`app/ui/src/components/FlightRecord/FlightRecordLayout.jsx:55-69`); a new standard field gets no saved layout item in existing profiles, so extend that logic when adding one.
- A saved `table_columns` list is a whitelist: a column that is not in it is not rendered (issue 35). The list starts empty, and an empty list means all columns in code order (`app/ui/src/components/Logbook/LogbookTable.jsx:165-171`).
- `new_pdf_page` is not part of the record save: `InsertFlightRecord` and `UpdateFlightRecord` ignore the JSON field, so Copy and import never carry the mark.
- `PUT /api/settings/general` replaces the whole settings object (except export settings and the signature image), so the record page's layout and visibility saves send the full cached `settings` (`app/handlers_settings.go:22-50`). `PUT /api/settings/profile` replaces only `logbook_profile`. `PUT /api/settings/user-profile` (profile upload) replaces it together with other shareable settings (`app/handlers_settings.go:213-224`); custom-field definitions are not part of that file.
- Never pass a dayjs object through `navigate(..., { state })` into `flight.date`; format it as `YYYY-MM-DD` first (this caused the fixed issue 1).
- An unknown airport code is not an error: distance and night time are computed from lat/lon 0,0 and saved (issue 21).
- Grid rows from `GET /api/logbook/data` carry `track: null` even for tracked flights, so bulk place/enroute edits overwrite a track distance (issue 23).
- `LogbookTable` is also the import preview (`app/ui/src/components/Import/ImportTable.jsx:25-33`) and uses `tableId='logbook'` (`LogbookTable.jsx:326`), so both share the `logbook-pagination`, `logbook-columns`, `logbook-sorting` and `logbook-filter-model` localStorage state, the footer settings (`:339-340`) and the profile column order (`:165-171`). Test the Import page after any `LogbookTable` change.
- The `distanceCache` key joins the two codes with no separator (`internal/models/helpers.go:34-39`), so a collision is possible in principle (Suspected, `ARCHITECTURE_AIRCRAFT_AIRPORTS.md` §11 #23).

### File Quick Reference

| Need | File |
|---|---|
| Routes | `app/routes.go:40-61`, `:154-160`; profile `:100` |
| Handlers | `app/handlers_flightrecord.go`, `app/handlers_logbook.go`, `app/handlers_custom_fields.go` |
| Night-time glue | `app/helpers.go:67-113` |
| SQL | `internal/models/flightrecords.go`, `internal/models/custom_fields.go` |
| Schema + view | `internal/driver/db_structure.go:24-55`, `:147-156`, `:179-240` |
| Struct | `internal/models/structs.go:25-80`, `:368-377`; profile `:224-240` |
| Night maths | `internal/nighttime/nighttime.go` |
| Table | `app/ui/src/components/Logbook/LogbookTable.jsx`, `helpers.jsx`, `BulkEditButtons.jsx`, `EditCells/` |
| Form | `app/ui/src/components/FlightRecord/FlightRecord.jsx`, `FlightRecordDetails.jsx`, `FlightRecordLayout.jsx`, `app/ui/src/components/FlightRecord/MenuButtons/SaveFlightRecordButton.jsx`; inputs `app/ui/src/components/UIElements/DepArrPlace.jsx`, `DepArrTime.jsx` |
| Layout / visibility profile | `app/ui/src/hooks/useSettings.jsx:81-239`, `:290-294`; `app/ui/src/components/FlightRecord/MenuButtons/` (`SaveLayoutButton`, `ResetLayoutButton`, `ShowHideFieldsButton`); `app/ui/src/components/Settings/LogbookLayout/` |
| Custom-field admin | `app/ui/src/components/Settings/CustomFields/` (on `app/ui/src/components/Settings/FieldsAndLayout.jsx`) |
| HTTP | `app/ui/src/util/http/logbook.jsx`, `app/ui/src/util/http/fields.jsx` |
| Hooks | `app/ui/src/hooks/queries/useLogbookQuery.js`, `useFlightQuery.js`, `useNightTime.js`, `app/ui/src/hooks/useCustomFields.jsx` |

> **AI Usage Instructions**
> - Always read this file before modifying this system
> - Do not refactor without impact analysis
> - Ask if information is missing
