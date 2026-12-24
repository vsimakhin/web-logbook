# Architecture Summaries

One paragraph per `ARCHITECTURE_*.md` — the routing table the `researcher` agent reads first (`.claude/prompts/research.md`). Pick the relevant systems here, then open only their documents.

**Last generated:** 2026-10-14 — initial generation from code (`docs/tasks/_old/TASK_AGENT_WORKFLOW_SETUP.md`); 2026-11-08 — sync of all 12 entries with the last 30 days of commits (`/cmd-architecture-sync 30`); 2026-12-24 — sync of all 12 entries with the commits since 2026-11-09 (`/cmd-architecture-sync 45`)  
**Total systems:** 12

**System IDs** — use these in the `systems:` frontmatter of task and issue files: `APPLICATION`, `DATABASE`, `AUTH`, `SETTINGS`, `LOGBOOK`, `STATS_AND_MAP`, `PERSONS`, `AIRCRAFT_AIRPORTS`, `CURRENCY_LICENSING`, `PDF_EXPORT`, `IMPORT`, `FRONTEND`.

| ID | System | Document |
|---|---|---|
| `APPLICATION` | Application | [ARCHITECTURE_APPLICATION.md](ARCHITECTURE_APPLICATION.md) |
| `DATABASE` | Database | [ARCHITECTURE_DATABASE.md](ARCHITECTURE_DATABASE.md) |
| `AUTH` | Authentication | [ARCHITECTURE_AUTH.md](ARCHITECTURE_AUTH.md) |
| `SETTINGS` | Settings | [ARCHITECTURE_SETTINGS.md](ARCHITECTURE_SETTINGS.md) |
| `LOGBOOK` | Logbook (Flight Records) | [ARCHITECTURE_LOGBOOK.md](ARCHITECTURE_LOGBOOK.md) |
| `STATS_AND_MAP` | Stats & Map | [ARCHITECTURE_STATS_AND_MAP.md](ARCHITECTURE_STATS_AND_MAP.md) |
| `PERSONS` | Persons | [ARCHITECTURE_PERSONS.md](ARCHITECTURE_PERSONS.md) |
| `AIRCRAFT_AIRPORTS` | Aircraft & Airports | [ARCHITECTURE_AIRCRAFT_AIRPORTS.md](ARCHITECTURE_AIRCRAFT_AIRPORTS.md) |
| `CURRENCY_LICENSING` | Currency, Licensing & Attachments | [ARCHITECTURE_CURRENCY_LICENSING.md](ARCHITECTURE_CURRENCY_LICENSING.md) |
| `PDF_EXPORT` | PDF & CSV Export | [ARCHITECTURE_PDF_EXPORT.md](ARCHITECTURE_PDF_EXPORT.md) |
| `IMPORT` | Import | [ARCHITECTURE_IMPORT.md](ARCHITECTURE_IMPORT.md) |
| `FRONTEND` | Frontend (SPA Infrastructure) | [ARCHITECTURE_FRONTEND.md](ARCHITECTURE_FRONTEND.md) |

---

## Application

**ID:** `APPLICATION` · **Doc:** [ARCHITECTURE_APPLICATION.md](ARCHITECTURE_APPLICATION.md)

The Go `package main` shell around every other system. `app/main.go` parses the CLI flags (-url/-port/-env/-engine/-dsn/-enable-https/-disable-authentication/-custom-dir), sets up the info/error/warning loggers that write to stdout and to a `weblogbook-output.log` truncated on each start, opens the DB through `driver.OpenDB` (which runs schema validation and migration), runs startup housekeeping (settings defaults, airport DB bootstrap, distance cache and back-fill), then serves. `app/routes.go` holds the whole chi route table: dev-only request logger → wildcard CORS → public `POST /api/login` → the `/api` group behind `app.Auth` (login JWT or `wlb_` API key; keys get 403 on settings, db, api-keys and logout) → optional public `/custom.css` and `/custom.js` (`HandlerCustomFile`, only with `-custom-dir`) → `/*` embedded SPA (`app/handlers_aux.go`, `//go:embed ui/dist/*`; `HandlerUI` injects the custom tags into `index.html`). The response and error helpers every handler uses live in `app/helpers.go` (`writeJSON`, `writeOkResponse`, `handleError` = always 500, plus `calculateNightTime` and `formatTimeField`). `app/handlers_db.go` provides SQLite file backup and restore (`/api/db/*`), and `app/routes_test.go` pins the routes used by the unofficial iOS client. Gotcha: DB upload closes the pool and overwrites the live file before validating it; it re-runs `CheckDefaultValues` (which clears `authCache` only when it writes a default) but does not reset `airportCache`/`distanceCache` or `timeFieldsAutoFormat`. Also, a failed airport download on an empty airports table stops startup with exit code 0, and there is no panic-recovery middleware, so a handler panic drops the connection instead of returning a 500 JSON.

**Keywords:** app/main.go, app/routes.go, startup sequence, CLI flags, chi router, CORS, Auth middleware, middleware.Compress, writeJSON, handleError, HandlerUI, go:embed ui/dist, /api/db/upload-db, /api/db/download-db, /api/version, Recoverer, -custom-dir, custom.css, HandlerCustomFile, routes_test, iosClientRoutes

---

## Database

**ID:** `DATABASE` · **Doc:** [ARCHITECTURE_DATABASE.md](ARCHITECTURE_DATABASE.md)

This is the persistence layer for the whole logbook. It runs on SQLite (modernc, the default file `web-logbook.sql`) or MySQL through `database/sql`, selected by the `-engine`/`-dsn` flags. The schema is declarative in `internal/driver/db_structure.go`: 15 tables (14 reconciled tables, incl. `api_keys`, plus `metadata`), 4 views (`logbook_view`, `airports_view`, `aircrafts_view`, `attachments_view`), with SQLite and MySQL DDL variants. `OpenDB` → `validateDB` (`internal/driver/driver.go`) reconciles it additively: it creates tables, adds columns and indexes, recreates views and seeds `settings2`, but only when the highest version stored in `metadata` differs from `schemaVersion` "107" (104–107 added `logbook.new_pdf_page`, `custom_fields.pdf_category`, `currency.aircraft_types` and `api_keys`). Type and data changes need explicit migrations; the only one is the v5 data overhaul (`internal/driver/data_overhaul.go`). It runs for integer versions < 100, converts HH:MM times to integer minutes and DD/MM/YYYY dates to ISO, is re-runnable (ISO dates pass through), and on MySQL runs the column `ALTER` after the data commit. All runtime SQL lives in engine-agnostic `DBModel` methods in `internal/models` (60 s `DefaultTimeout`, distance cache in `helpers.go`), and the logbook is read through `logbook_view`. Gotcha: a table or view edit does nothing to existing DBs unless `schemaVersion` is bumped and both engine variants are written. `validateDB` never drops columns, so columns removed from the definition stay in upgraded DBs (the legacy NOT NULL `custom_fields` columns currently break custom-field inserts there). Because the highest stored version wins, `schemaVersion` may never go down, and running an older app on a newer DB leaves its old views in place after the upgrade back (logbook reads fail); dotted versions still skip the overhaul.

**Keywords:** schemaVersion, validateDB, data_overhaul, metadata, logbook_view, aircrafts_view, airports_view, attachments_view, sqlite, mysql, dsn, ColumnType, DefaultTimeout, api_keys, new_pdf_page, aircraft_types, pdf_category, removed columns, downgrade

---

## Authentication

**ID:** `AUTH` · **Doc:** [ARCHITECTURE_AUTH.md](ARCHITECTURE_AUTH.md)

Optional single-user authentication. When enabled, it protects every /api/* route except the public POST /api/login (app/routes.go:24-27); outside /api, the SPA and, when -custom-dir is set, /custom.css and /custom.js are also served without auth (app/routes.go:175-183). `Auth` accepts either the login JWT or a long-lived API key (`wlb_...`, scope read_write or read_only, stored as a SHA-256 hash in `api_keys`, managed in Settings via /api/auth/api-keys; app/handlers_api_keys.go, internal/models/api_keys.go). Login checks the login and bcrypt hash stored in the settings2 JSON blob, issues a 24h HS256 JWT signed with a secret key that the browser generates (AuthSettings.jsx), records the token in the `tokens` table, and throttles failed attempts per IP in memory (app/handlers_auth.go, internal/models/auth.go). The UI keeps the JWT in localStorage (app/ui/src/util/auth.jsx), adds the Bearer header by hand in every API request function in app/ui/src/util/http/*.jsx, and redirects to /signin on any 401 via handleFetch/handle401. The -disable-authentication CLI flag (app/main.go:90, 156-163) turns the flag off and exits. Planner gotcha: auth state is cached in the process-wide `authCache` sync.Map, which only UpdateSettings clears. Logout and direct SQL do not clear it, DB upload clears it only when CheckDefaultValues backfills something, and PUT /api/settings/general replaces the whole Settings struct, including login/secret_key/auth_enabled. API keys are barred by a deny-list of path prefixes (`isAPIKeyRestrictedPath`: settings, db, api-keys, logout), so every new /api route is open to them by default.

**Keywords:** auth, /api/login, /api/logout, /api/auth-enabled, Auth middleware, JWT, tokens table, authCache, secret_key, bcrypt, loginAttempts, -disable-authentication, SignIn, getAuthToken, API keys, api_keys, /api/auth/api-keys, wlb_, isAPIKeyRestrictedPath, read_only

---

## Settings

**ID:** `SETTINGS` · **Doc:** [ARCHITECTURE_SETTINGS.md](ARCHITECTURE_SETTINGS.md)

Settings stores every per-installation preference as one JSON document in table settings2, row id=0: owner data, signature image, auth credentials, PDF A4/A5 layout, airport DB source, interface prefs, time/date display formats, license warnings and previous experience. GetSettings and UpdateSettings in internal/models/settings.go read and write it; UpdateSettings bcrypt-hashes the password and clears authCache. Nine handlers in app/handlers_settings.go serve /api/settings/* (including PUT /api/settings/profile for the logbook_profile layout profile: form layout, field visibility, table columns; and PUT /api/settings/user-profile, which imports a shared profile JSON that the browser builds on download), and first-run defaults come from internal/models/models_defaults.go (CheckDefaultValues at startup). In the UI there are two pages, /settings (SettingsGeneralPage → components/Settings/Settings.jsx, which edits a local copy of useSettings data, query key ['settings']) and /fields-and-layout (FieldsAndLayout: standard field names, custom fields, LogbookLayout), and about 35 files read display prefs through the useSettings hook (fieldName, timeFieldsFormat, dateFieldsFormat). Gotcha: PUT /settings/general replaces the whole document from the client copy and only protects export_a4/export_a5/signature_image, so every writer must do GetSettings, change fields, then UpdateSettings; a new PDF field (each format now has its own table_profile and date_fields_format) must also be added to the explicit copy list in HandlerApiSettingsExportUpdate or it is silently dropped, and every new settings key must be either copied in HandlerApiUpdateUserProfile or stripped in ProfileDownloadButton.jsx so that it does not leak into the shared file.

**Keywords:** settings2, /api/settings, GetSettings, UpdateSettings, CheckDefaultValues, useSettings, time_fields_auto_format, date_fields_format, formatTimeField, standard_fields_headers, enable_custom_names, previous_experience, signature_image, export_a4, logbook_profile, /settings/profile, /settings/user-profile, HandlerApiUpdateUserProfile, ProfileControl, DEFAULT_PROFILE, table_profile, Fields & Layout, LogbookLayout

---

## Logbook (Flight Records)

**ID:** `LOGBOOK` · **Doc:** [ARCHITECTURE_LOGBOOK.md](ARCHITECTURE_LOGBOOK.md)

The logbook system handles flight records: the EASA-style logbook table (MUI DataGrid with in-place bulk edit), the single-record form at /logbook/:id, create/update/delete/copy/return/sign, track upload/reset, a "New PDF Page" mark (`new_pdf_page`, own endpoint), night-time calculation and user-defined custom fields. Backend: app/handlers_flightrecord.go, app/handlers_logbook.go and app/handlers_custom_fields.go (routes under /api/logbook and /api/custom-fields behind Auth). SQL is in internal/models/flightrecords.go and custom_fields.go over table logbook and view logbook_view. Night maths (civil twilight at -6 deg) is in internal/nighttime. UI: components/Logbook (LogbookTable, BulkEditButtons, EditCells), components/FlightRecord (FlightRecord, FlightRecordDetails, FlightRecordLayout on react-grid-layout, MenuButtons/*), shared inputs UIElements/DepArrPlace, DepArrTime, LandingField, and util/http/logbook.jsx. The form layout, field visibility and table columns live server-side in settings.logbook_profile (edited from the record menu and Settings → Fields & Layout); a saved table_columns list is a whitelist, so columns missing from it, including custom fields created later, are not shown. Custom fields have a pdf_header, an optional pdf_category, an `autocomplete` type and free-text categories that become their own column groups. Gotcha: the backend does no validation and trusts the UI-shaped JSON (times in integer minutes, date as a YYYY-MM-DD string, custom_fields as a JSON string, track as base64). Update takes the uuid from the body, and create recomputes distance on the server while update trusts the client. Unknown airport codes silently produce a 0°N 0°E distance and night time that get saved, and on DBs upgraded from schema < 103 creating a custom field fails (legacy NOT NULL columns).

**Keywords:** /api/logbook, /api/custom-fields, logbook_view, logbook table, custom_fields, FlightRecord, LogbookTable, bulk edit, night time, nighttime, track log, signature, useLogbookQuery, flight record, logbook_profile, FlightRecordLayout, DepArrPlace, DepArrTime, pdf_header, pdf_category, new_pdf_page, autocomplete, table_columns, Fields & Layout

---

## Stats & Map

**ID:** `STATS_AND_MAP` · **Doc:** [ARCHITECTURE_STATS_AND_MAP.md](ARCHITECTURE_STATS_AND_MAP.md)

Stats and Map is the read-only reporting part of the logbook: Dashboard tiles, totals by year/month, by aircraft type and by category (/stats/*), plus an OpenLayers map of routes, GPS tracks and airports (/map). There is no stats endpoint. The UI downloads the whole logbook (GET /api/logbook/data, or /api/logbook/mapdata which adds tracks) plus the airport (Dashboard: full list; Map: only visited airports, GET /api/airport/visited-list), aircraft, custom-field and settings lists, and aggregates client-side in app/ui/src/util/helpers.jsx (getStats, getTotalsByMonthAndYear, getTotalsByAircraft); getStats includes enroute airports in Airports/Routes/Countries and returns flights (records with both places, used for "Total Flights") and simSessions (a Dashboard tile). The views are app/ui/src/components/Stats/*, app/ui/src/components/Map/* and app/ui/src/components/FlightMap/*; filtering is the shared UIElements/Filters.jsx. Backend: HandlerApiLogbookData/HandlerApiLogbookMapData in app/handlers_logbook.go → GetFlightRecords/GetFlightRecordsForMap on logbook_view. The map shows OSM/Esri attributions. Gotchas: times are integer minutes formatted only at display; category rows overlap, so there is no total footer; map options in localStorage replace the defaults instead of merging; the Map's Countries tile misses enroute-only airports; and the ['airports'] query key shared by the Dashboard and the Airports page plus the stale DD/MM/YYYY previous-experience date currently produce wrong dashboard numbers.

**Keywords:** stats, dashboard, map, FlightMap, TotalsDashboard, getStats, getTotalsByAircraft, getTotalsByMonthAndYear, /logbook/mapdata, /airport/list, /airport/visited-list, GetVisitedAirports, logbook_view, previous_experience, OpenLayers, track log, custom field stats_function, enroute, Sim Sessions, Total Flights, attribution

---

## Persons

**ID:** `PERSONS` · **Doc:** [ARCHITECTURE_PERSONS.md](ARCHITECTURE_PERSONS.md)

Persons keeps the pilot's directory of people (name, phone, email, remarks) and links them to flight records with a free-text role. It also shows each person's flights with a summed total-time footer. Backend: 12 handlers in app/handlers_person.go under /api/person (app/routes.go:118-131, behind app.Auth), SQL in internal/models/persons.go, tables persons and person_to_log (internal/driver/db_structure.go:158-177). UI: components/Persons (Persons.jsx list, PersonView.jsx, FlightRecordPersons.jsx card on the flight page), UIElements/PersonSelect.jsx and PersonRole.jsx, and util/http/person.jsx, with all query keys under the ["persons", ...] prefix. Roles are just SELECT DISTINCT role FROM person_to_log. Links are addressed by (log_uuid, person_uuid), not by their own uuid. Gotcha: the DB has no constraints or FKs, so uniqueness and cascade-on-person-delete live only in persons.go, and deleting a flight leaves orphan person_to_log rows. Also, GET /api/person/{uuid} panics on an unknown UUID.

**Keywords:** persons, person_to_log, /api/person, persons-for-log, logs-for-person, copy-flight-record, person roles, PersonView, FlightRecordPersons, AddEditFlightrecordPersonModal, CopyPersonsForLog, crew, return flight, create_persons import

---

## Aircraft & Airports

**ID:** `AIRCRAFT_AIRPORTS` · **Doc:** [ARCHITECTURE_AIRCRAFT_AIRPORTS.md](ARCHITECTURE_AIRCRAFT_AIRPORTS.md)

Covers two reference datasets: the aircraft list (registration to type, per-type categories with time-field auto-fill flags, per-registration custom categories) and the airport database (standard airports downloaded from a JSON or CSV source, plus custom airports), along with the great-circle distance in nautical miles derived from airport coordinates. The aircraft list is never edited directly: GenerateAircraftTable in internal/models/aircrafts.go rebuilds the aircrafts and aircraft_categories tables from the logbook after every flight create/update/delete, after import and after an aircraft edit. Airports are read through airports_view (standard UNION custom) by ICAO-or-IATA code, GET /api/airport/visited-list (GetVisitedAirports) returns only the airports in the logbook for the map, and lookups and distances go through two process-global sync.Map caches (airportCache in internal/models/airports.go, distanceCache in internal/models/helpers.go). Key files: app/handlers_aircraft.go, app/handlers_airport.go (download plus JSON/CSV parsers), internal/models/aircrafts.go, internal/models/airports.go, internal/utils/distance.go, app/main.go:172-208 (first-run download and distance jobs), and the UI under app/ui/src/components/Aircrafts and app/ui/src/components/Airports. Gotcha: GetAirportByID returns a zero-value Airport with a nil error when a code is not found, so the distance and night-time code silently treats unknown codes as 0°N 0°E and stores the result. Neither cache is invalidated by custom airport edits or by a DB upload.

**Keywords:** /api/aircraft, /api/airport, /api/distance, aircrafts_view, airports_view, aircraft_categories, airports_custom, GenerateAircraftTable, airportCache, distanceCache, time_fields_auto_fill, airports_db_source, no_icao_filter, AirportsDB, EditCategoriesModal, DepArrPlace, /api/airport/visited-list, GetVisitedAirports

---

## Currency, Licensing & Attachments

**ID:** `CURRENCY_LICENSING` · **Doc:** [ARCHITECTURE_CURRENCY_LICENSING.md](ARCHITECTURE_CURRENCY_LICENSING.md)

This system covers three features next to the flight log: currency rules (e.g. "90 h in 28 days", "3 landings in 90 days"), license and certificate records with one optional scanned document and expiry badges in the navigation, and flight-record attachments with preview, KML/GPX track import and ZIP download. The backend is thin CRUD (app/handlers_currency.go, app/handlers_licensing.go, app/handlers_attachments.go, plus internal/models/currency.go, licensing.go and attachments.go) over the tables currency, licensing and attachments and the view attachments_view, all under app.Auth. Documents are stored as DB BLOBs and sent to the UI as base64 JSON. All currency evaluation and expiry logic runs client-side in app/ui/src/components/Currency/helpers.jsx against the full logbook JSON; a rule can be filtered by aircraft category (`filters`) and aircraft type (`aircraft_types`), combined with AND. The key gotcha for planners is that currency time targets are integer hours while flight times are minutes (any metric name containing "time" is multiplied by 60). A category filter that matches no aircraft counts all flights, while an unmatched type counts none. Also, the PUT handlers ignore the {uuid} URL param, and GetAttachmentByID returns a nil error for unknown ids.

**Keywords:** currency, licensing, license expiry, attachments, attachments_view, /api/currency, /api/licensing, /api/attachment, zip-download, sub_metrics, evaluateCurrency, getCurrencyExpiryForRule, aircraft_types, filterFlightsByRule, custom_title_a4, KML GPX track

---

## PDF & CSV Export

**ID:** `PDF_EXPORT` · **Doc:** [ARCHITECTURE_PDF_EXPORT.md](ARCHITECTURE_PDF_EXPORT.md)

PDF Export renders the whole logbook as an EASA Part FCL.050-style printable logbook in landscape A4 (all columns on one page) or A5 (left page A plus right page B). Rendering uses fpdf in internal/pdfexport (pdfexport.go shared logic, layout.go column resolution, pdfexport_a4.go, pdfexport_a5.go, embedded fonts). Columns come from a per-format table_profile (order, hidden list, widths in mm) that buildLayout resolves; custom fields can be PDF columns labelled by pdf_header and grouped by pdf_category (footer totals for duration/number), a flight marked new_pdf_page closes the current page or A5 spread early, A5 splits pages at a PAGE_DIVIDER marker, and each format has its own date_fields_format. The entry point is GET /api/export/{format} -> HandlerApiExportLogbook in app/handlers_export.go, which combines GetFlightRecordsForExport (logbook_view), the export_a4/export_a5 blocks of the settings JSON, previous experience and an optional custom title PDF stored in attachments as custom_title_a4/a5. The UI is components/PdfExport, reached from /export/a4 and /export/a5: a local-state settings form (PDFPageLayout with SortableColumnList) saved via PUT /api/settings/export/{format}, client-side restore defaults and column order, custom title upload and preview, and an export button; the logbook toolbar has a PDFExportButton too. The browser-only Quick CSV export (UIElements/CSVExportButton.jsx) is offered on 10 data grids; there is no XLS export. The gotchas a planner must know: the export uses only the saved settings; a width of 0 no longer hides a column; an empty table_columns re-triggers the startup migration from the legacy columns widths; and PUT /api/settings/user-profile overwrites both export blocks without validation.

**Keywords:** /api/export/{format}, /api/export/custom-title, /api/settings/export, pdfexport, PDFExporter, ExportA4, ExportA5, export_a4, export_a5, page_breaks, custom_title_a4, PdfExport, CSVExportButton, fpdf, signature, table_profile, PAGE_DIVIDER, buildLayout, layout.go, pdf_header, pdf_category, new_pdf_page, closeSpread, trimPNG, PDFPageLayout

---

## Import

**ID:** `IMPORT` · **Doc:** [ARCHITECTURE_IMPORT.md](ARCHITECTURE_IMPORT.md)

Import loads a pilot's existing logbook from a CSV file. The browser (app/ui/src/components/Import) parses it with papaparse and maps columns with the Web Logbook or Leon presets or a custom profile kept in localStorage. It turns dates into YYYY-MM-DD and times into integer minutes, then previews the rows in the reused LogbookTable. Run Import POSTs the whole array to /api/import/run (HandlerApiImportRun in app/handlers_import.go), which streams NDJSON progress/log/result chunks. Per record it skips duplicates (flightDuplicateKey), can recalculate night time, inserts via InsertFlightRecord, and can create or link Persons (parseName, lookupCachedPersonUUID); at the end it calls GenerateAircraftTable. There is no transaction, no cancellation and no server-side backup: the "I have a logbook backup" switch only exists in the UI. Gotcha: React Query caches are invalidated only when the final result chunk has ok=true, so any skipped or failed record leaves the Logbook view stale for up to 1 h; every handler exit after the first flush must also send a result chunk, or the progress dialog can never be closed.

**Keywords:** import, /api/import/run, HandlerApiImportRun, NDJSON, CSV, papaparse, MapFieldsDialog, ImportProgressDialog, flightDuplicateKey, parseName, custom-import-profile, Leon, recalculate_night_time, create_persons, person_to_log, LogbookTable preview (isImportTable, logbook_profile columns), lookupCachedPersonUUID

---

## Frontend (SPA Infrastructure)

**ID:** `FRONTEND` · **Doc:** [ARCHITECTURE_FRONTEND.md](ARCHITECTURE_FRONTEND.md)

The React 19 + MUI 9 + TanStack Query 5 single-page app shell. It covers the router tree in app/ui/src/main.jsx (a path-less App route that holds the provider stack, the Root dashboard layout with all pages, and /signin and /logout), the HTTP layer in app/ui/src/util/http (about 80 hand-written request functions that all end in handleFetch, with 401 sending the user to /signin), and the query-hook pattern in app/ui/src/hooks/queries (1 h staleTime, invalidation by hand after mutations). It also covers browser persistence (useLocalStorageState, XDataGrid columns, sorting, filters and pagination keyed by tableId), the theme, and the shared UIElements: form fields with handleChange(id, value) (incl. DepArrPlace, DepArrTime, LandingField), CollapsibleCard, SortableColumnList (@dnd-kit), XDataGrid, Filters and CSVExportButton; react-grid-layout drives the flight-record form layout. In production the build in app/ui/dist is embedded with //go:embed ui/dist/* (app/handlers_aux.go) and served with an SPA fallback; with -custom-dir set, HandlerUI injects operator /custom.css and /custom.js tags (public routes, loaded on the login page too). In dev, `npm run dev` calls http://localhost:4000/api cross-origin (constants.jsx API_URL, CORS in app/routes.go). The gotcha a planner must know: the whole logbook is one cached query ['logbook'] that stats, currency and autocomplete all derive from, so every mutation must invalidate every dependent query key by hand. Also, app/ui/dist must be built (`npm run build` runs Vitest) before any go build, vet or test.

**Keywords:** main.jsx router, App providers, Root layout, DashboardNavbar NAV_ITEMS, handleFetch, queryClient invalidateQueries, hooks/queries query-hook pattern, API_URL dev mode :4000, go:embed ui/dist HandlerUI, XDataGrid tableId, useLocalStorageState, useDialogs useNotifications, UIElements TimeField DatePicker Select, CSVExportButton, vite.config.js eslint.config.js package.json, -custom-dir custom.css custom.js, react-grid-layout, CollapsibleCard SortableColumnList, fields-and-layout, apiKeys.jsx, XDataGrid sorting

---

## Entry template

```markdown
## <System Name>

**ID:** `<SYSTEM>` · **Doc:** [ARCHITECTURE_<SYSTEM>.md](ARCHITECTURE_<SYSTEM>.md)

<3–6 sentences: what the system does, its key files, the one gotcha a planner must know.>

**Keywords:** <5–15 routing terms: endpoint fragments, tables, components, domain words>
```
