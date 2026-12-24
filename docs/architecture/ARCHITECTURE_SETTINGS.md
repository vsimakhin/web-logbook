# Settings — Architecture

**Last Updated:** 2026-10-14 — initial version generated from code and fact-checked (TASK_AGENT_WORKFLOW_SETUP); 2026-10-14 — §11 #3, #7 confirmed; cross-links to PDF_EXPORT, APPLICATION, AIRCRAFT_AIRPORTS (TASK_AGENT_WORKFLOW_SETUP); 2026-11-08 — logbook_profile, PUT /settings/profile, Fields & Layout page, PDF table_profile (sync 30 days); 2026-12-24 — user-profile download/upload, API keys section, logbook column hiding fixed, line refs (sync 45 days)

## Table of Contents

1. [Overview](#1-overview)
2. [Key Concepts](#2-key-concepts)
3. [How It Works](#3-how-it-works)
4. [Components & Files](#4-components--files)
5. [Data Model & Persistence](#5-data-model--persistence)
6. [Data Flow](#6-data-flow)
7. [Config & Constants](#7-config--constants)
8. [Error Handling & Edge Cases](#8-error-handling--edge-cases)
9. [Integration Points](#9-integration-points)
10. [Testing](#10-testing)
11. [Known Issues & Tech Debt](#11-known-issues--tech-debt)
12. [Rules for Future Development](#12-rules-for-future-development)
13. [AI Notes](#13-ai-notes)

## 1. Overview

Settings holds every per-installation preference of the logbook: owner data printed on the PDF title page, the signature image, authentication credentials, PDF layout per paper format (page parameters, headers, time/date format and a column `table_profile`), the airport DB source, interface preferences (pagination, totals view, time and date display formats, custom names for standard fields), the logbook layout profile (`logbook_profile`: logbook table column order, flight record field layout and visibility), license-expiration warnings and the pilot's previous flight experience. Everything is stored as **one JSON document in one row** (`settings2`, `id = 0`). `GetSettings` / `UpdateSettings` in `internal/models/settings.go:11-68` read and write it.

The HTTP layer is `app/handlers_settings.go` (9 handlers under `/api/settings`, routed in `app/routes.go:92-102`). First-run defaults come from `internal/models/models_defaults.go`. The UI is split over two pages: `/settings` (`app/ui/src/main.jsx:91` → `app/ui/src/pages/SettingsGeneralPage.jsx` → `app/ui/src/components/Settings/Settings.jsx`) and `/fields-and-layout` (`app/ui/src/main.jsx:92` → `app/ui/src/pages/SettingsFieldsAndLayoutPage.jsx` → `app/ui/src/components/Settings/FieldsAndLayout.jsx`). Read access goes through the `useSettings` hook (`app/ui/src/hooks/useSettings.jsx:242-309`), which 36 files across the SPA use. Several settings are written through their own endpoints: the PDF export pages (`export_a4`/`export_a5`), the Airports page (`airports_db_source`/`no_icao_filter`), the signature card on the Settings page (`signature_image`) and the Logbook Table Layout card on the Fields & Layout page (`logbook_profile`). The shareable part of the document (layouts, PDF settings, display formats, header names) can be downloaded as a JSON file and uploaded again from the Settings page (`PUT /api/settings/user-profile`).

## 2. Key Concepts

| Concept | Definition / invariant | Evidence |
|---|---|---|
| Single settings document | One row `id = 0` in table `settings2`, column `settings` holds `json.Marshal(models.Settings)` | `internal/models/settings.go:17`, `internal/models/settings.go:54-60`, `internal/driver/db_structure.go:79-82` |
| Read-modify-write | Every writer does `GetSettings` → change fields → `UpdateSettings(whole struct)`. A zero value in the struct overwrites the stored value | `app/handlers_settings.go:53-75`, `internal/models/models_defaults.go:215-328` |
| Full replace on general save | `PUT /api/settings/general` stores the client's whole object, except `export_a4`, `export_a5` and `signature_image`, which it copies back from the DB. `auth_enabled`, `login`, `secret_key` and `logbook_profile` therefore come from the client; only `hash` survives a blank password | `app/handlers_settings.go:36-40`, `internal/models/settings.go:45-52` |
| Password → hash | A non-blank `password` is bcrypt-hashed into `hash` and cleared. A blank one keeps the old hash | `internal/models/settings.go:35-52` |
| Hash never leaves server | `GET /settings/list` blanks `hash` before responding (`secret_key` is **not** blanked) | `app/handlers_settings.go:18` |
| Auth cache invalidation | Every `UpdateSettings` clears the in-memory `authCache` | `internal/models/settings.go:65`, `internal/models/auth.go:11` |
| Time stored as minutes | All time values (previous experience, flight times) are integer minutes. The format setting only changes how they are **displayed** | `internal/models/structs.go:277-293`, `app/ui/src/util/helpers.jsx:4-23` |
| Time format code | `time_fields_auto_format` byte: `0` legacy, `1` HH:MM, `2` H:MM, `3` FAA decimal | `app/helpers.go:115-140`, `app/ui/src/components/Settings/GeneralSettings/OtherSettings.jsx:50-52` |
| Two time-format settings | Global `Settings.TimeFieldsAutoFormat` (UI + import log) and a separate one per PDF format, `ExportPDF.TimeFieldsAutoFormat` | `internal/models/structs.go:263`, `internal/models/structs.go:216`, `internal/pdfexport/pdfexport.go:474-493` |
| Two date-format settings, storage fixed | Global `date_fields_format` is read only by the UI. Each PDF format has its own `ExportPDF.DateFieldsFormat`, applied by `formatDate` to the date column. Dates are always stored as `YYYY-MM-DD` | UI: `app/ui/src/components/UIElements/DatePicker.jsx:10`, `app/ui/src/components/UIElements/DatePicker.jsx:22`; no Go reader of `internal/models/structs.go:264`. PDF: `internal/models/structs.go:217`, `internal/pdfexport/pdfexport.go:661-683`, `internal/pdfexport/pdfexport_a4.go:159-161`, `internal/pdfexport/pdfexport_a5.go:277` |
| Defaults are code constants | PDF defaults and standard headers are Go package vars. They are served without a DB read | `internal/models/settings.go:70-87`, `internal/models/models_defaults.go:4-211` |
| Custom field names | When `enable_custom_names` is true the UI shows `standard_fields_headers[id]`. Otherwise it uses hardcoded UI defaults | `app/ui/src/hooks/useSettings.jsx:268-286` |
| Layout profile (`Profile`) | One struct used twice: `Settings.LogbookProfile` (`logbook_profile`: logbook table and flight record page) and `ExportPDF.TableProfile` (`table_profile`: PDF columns per format). Keys: `fields_visibility`, `flight_record_layout` (breakpoint → grid items `i,x,y,w,h`), `table_columns` (ordered field ids), `table_hidden_columns`, `table_column_widths`; all `omitempty`. UI defaults for the flight record part live in `DEFAULT_PROFILE` | `internal/models/structs.go:224-240`, `internal/models/structs.go:295`, `internal/models/structs.go:221`, `app/ui/src/hooks/useSettings.jsx:81-239` |
| User profile (shareable file) | A JSON file holding a subset of `Settings`, not to be confused with the `Profile` struct above. Download removes owner data, signature image, auth fields, previous experience and airport source in the browser; upload lets the server copy a fixed list of 12 fields. Custom field **definitions** are not part of it (they live in the `custom_fields` table) | `app/ui/src/components/Settings/GeneralSettings/ProfileControl/ProfileDownloadButton.jsx:18-40`, `app/handlers_settings.go:214-225` |

## 3. How It Works

| Step | What happens | Evidence |
|---|---|---|
| 1. First DB open | `validateDB` → `checkSettingsTable` inserts row `id=0` with only `owner_name` / `signature_text` set, when the table is empty (only when the schema version changed or is unknown) | `internal/driver/driver.go:58-93`, `internal/driver/driver.go:159-188` |
| 2. App start | `CheckDefaultValues` replaces a whole PDF A4/A5 block when its `logbook_rows` is 0, fills an empty airport source, replaces the standard headers when `Date` is empty, and backfills an empty `table_profile.table_columns` per PDF format (default order, no hidden columns, widths copied from the legacy `columns` struct), then saves. It also runs after a DB upload | `app/main.go:165-170`, `internal/models/models_defaults.go:215-328`, `internal/models/models_defaults.go:257-318`, `app/handlers_db.go:60-64` |
| 3. App start | Global time format is cached in `app.timeFieldsAutoFormat` | `app/main.go:195-201`, `app/main.go:48` |
| 4. Pilot opens `/settings` or `/fields-and-layout` | `Settings` (General, Previous Experience, Signature cards) and `FieldsAndLayout` (Standard Fields, Custom Fields, Logbook Table Layout cards) each copy `useSettings().data` into their own local state. Cards edit that local copy through `handleChange(key, value)`, where `key` may be a dot-path such as `previous_experience.se_time` or `logbook_profile.table_columns` | `app/ui/src/components/Settings/Settings.jsx:11-42`, `app/ui/src/components/Settings/FieldsAndLayout.jsx:11-42` |
| 5. Pilot clicks a Save icon on the General, Previous Experience or Standard Fields card | All three use the same `SaveSettingsButton`, which PUTs the **whole local object of its page** to `/api/settings/general` | `app/ui/src/components/Settings/SaveSettingsButton.jsx:12-19`, `app/ui/src/components/Settings/GeneralSettings/GeneralSettings.jsx:16-23`, `app/ui/src/components/Settings/PreviousExperience/PreviousExperience.jsx:17-22`, `app/ui/src/components/Settings/StandardFields/StandardFields.jsx:109-115` |
| 6. Pilot draws or uploads a signature | Stored in local state on stroke end or file load. Persisted **only** by the signature card's own Save (`PUT /api/settings/signature`) | `app/ui/src/components/Settings/Signature/LogbookSignature.jsx:27-33`, `app/ui/src/components/Settings/Signature/SaveSignatureButton.jsx:11-17` |
| 7. "Restore defaults" on Standard Fields | GET `/api/settings/standard-fields`, then writes each header into local state (still needs Save) | `app/ui/src/components/Settings/StandardFields/RestoreDefaultsButton.jsx:12-22` |
| 8. Pilot edits the Logbook Table Layout card | Add, remove and drag-reorder write `logbook_profile.table_columns` / `table_hidden_columns` into the local copy; the restore icon sets both to `[]`. The card's own Save (`SaveProfileButton`) PUTs the whole local object to `/api/settings/profile`, which keeps only `logbook_profile`. A non-empty `table_columns` is then both the order and the visible set of the logbook table | `app/ui/src/components/Settings/LogbookLayout/LogbookLayout.jsx:98-138`, `app/ui/src/components/Settings/LogbookLayout/SaveProfileButton.jsx:12-25`, `app/handlers_settings.go:190`, `app/ui/src/components/Logbook/LogbookTable.jsx:165-171` |
| 9. After save | UI invalidates query key `['settings']` (and `['auth-enabled']` for general save). Every `useSettings` consumer re-renders | `app/ui/src/components/Settings/SaveSettingsButton.jsx:15-18`, `app/ui/src/components/Settings/LogbookLayout/SaveProfileButton.jsx:15-17` |
| 10. Elsewhere | The PDF Export pages save `export_a4` / `export_a5`. The Airports page autosaves `airports_db_source` / `no_icao_filter`. The flight record page saves `logbook_profile.flight_record_layout` (Layout edit) and `logbook_profile.fields_visibility` (show/hide fields) through `PUT /api/settings/general`, sending the cached `['settings']` object | `app/ui/src/components/PdfExport/MenuButtons/SaveSettingsButton.jsx:40-62`, `app/ui/src/components/Airports/AirportsDB.jsx:33-46`, `app/ui/src/components/FlightRecord/MenuButtons/SaveLayoutButton.jsx:26-34`, `app/ui/src/components/FlightRecord/MenuButtons/ShowHideFieldsButton.jsx:47-59` |
| 11. Pilot shares a profile | The Profile actions menu on the General card downloads `web-logbook-profile.json`, built in the browser from the page's **local copy** (unsaved edits included). Upload asks for confirmation, parses the file and PUTs it to `/api/settings/user-profile`, which overwrites the 12 shareable fields and saves; the UI then invalidates `['settings']` | `app/ui/src/components/Settings/GeneralSettings/ProfileControl/ProfileDownloadButton.jsx:16-40`, `app/ui/src/components/Settings/GeneralSettings/ProfileControl/ProfileUploadButton.jsx:19-57`, `app/handlers_settings.go:200-236` |

## 4. Components & Files

### 4.1 File Index

| File | Responsibility |
|---|---|
| `app/handlers_settings.go` | 9 HTTP handlers: list, general update, signature, airports, PDF defaults, PDF update, standard-field defaults, layout profile, user profile |
| `internal/models/settings.go` | `GetSettings`, `UpdateSettings` (bcrypt, JSON, cache clear), `GetPdfDefaults`, `GetStandardFieldsHeaders` |
| `internal/models/models_defaults.go` | Default PDF headers, standard field headers, legacy A4/A5 `ColumnsWidth` widths, A4/A5 page params, default PDF `table_profile` column order and width maps; `CheckDefaultValues` |
| `internal/models/structs.go:140-296` | `ColumnsWidth`, `ColumnsHeader`, `ExportPDF`, `FlightRecordLayoutItem`, `FlightRecordLayout`, `Profile`, `Settings` types (JSON contract) |
| `app/helpers.go:115-140` | `formatTimeField`: server-side time display using `app.timeFieldsAutoFormat` |
| `app/main.go:48`, `app/main.go:165-201` | In-memory `timeFieldsAutoFormat`; startup `CheckDefaultValues` and settings load |
| `internal/driver/driver.go:159-188` | `checkSettingsTable`: initial row insert |
| `app/ui/src/pages/SettingsGeneralPage.jsx` | Route element for `/settings`; renders `Settings` (the component is still exported as `SettingsPage`) |
| `app/ui/src/pages/SettingsFieldsAndLayoutPage.jsx` | Route element for `/fields-and-layout`; renders `FieldsAndLayout` |
| `app/ui/src/components/Settings/Settings.jsx` | General page layout, local editable copy, dot-path `handleChange` |
| `app/ui/src/components/Settings/FieldsAndLayout.jsx` | Fields & Layout page layout, its own local editable copy, same dot-path `handleChange` |
| `app/ui/src/components/Settings/SaveSettingsButton.jsx` | Shared mutation → `PUT /settings/general` |
| `app/ui/src/components/Settings/GeneralSettings/*` | Owner info, other settings (formats, pagination, totals view, self-PIC label), licenses expiration, auth fields, help, DB actions menu (`DBControl/`) |
| `app/ui/src/components/Settings/GeneralSettings/ProfileControl/*` | Profile actions menu: `ProfileActionsMenu`, `ProfileDownloadButton` (client-side JSON file), `ProfileUploadButton` (→ `PUT /settings/user-profile`) |
| `app/ui/src/components/Settings/GeneralSettings/APIKeys/*` | API keys table, create dialog and revoke button, hosted under the auth fields. Documented in `ARCHITECTURE_AUTH.md` |
| `app/ui/src/components/Settings/Signature/*` | Signature pad (`signature_pad` lib), upload PNG, clear, pen color, save |
| `app/ui/src/components/Settings/PreviousExperience/*` | Previous-experience time and landing inputs |
| `app/ui/src/components/Settings/StandardFields/*` | Custom header names for standard fields, restore defaults (Fields & Layout page) |
| `app/ui/src/components/Settings/CustomFields/*` | Custom fields table hosted on the Fields & Layout page. Documented in `ARCHITECTURE_LOGBOOK.md` |
| `app/ui/src/components/Settings/LogbookLayout/LogbookLayout.jsx` | Logbook Table Layout card: column catalog (standard + custom fields), available/visible lists, add/remove/reorder/reset of `logbook_profile.table_columns` / `table_hidden_columns` |
| `app/ui/src/components/Settings/LogbookLayout/SaveProfileButton.jsx` | Mutation → `PUT /settings/profile` |
| `app/ui/src/hooks/useSettings.jsx` | Query hook for `['settings']`; `fieldName`/`fieldNameF`, `paginationOptions`, `timeFieldsFormat`, `dateFieldsFormat`, `logbookProfile`; exports `DEFAULT_PROFILE` |
| `app/ui/src/util/http/settings.jsx` | Fetch functions for all `/settings/*` endpoints (plus `/version`, `/auth-enabled`, GitHub latest release) |
| `app/ui/src/util/helpers.jsx:4-47` | UI `formatTimeField` / `parseTimeToMinutes` |
| `app/ui/src/hooks/useSettings.test.jsx` | Vitest tests for `useSettings` |

### 4.2 API Endpoints

All routes are inside the `/api` group, which uses the `app.Auth` middleware (`app/routes.go:26-27`). No settings route is wrapped in `middleware.Compress(5)` (`app/routes.go:92-102`), although `GET /settings/list` can be large (base64 signature, both export blocks and `logbook_profile` with five breakpoint layouts). When authentication is enabled, requests made with an API key get 403 on every `/api/settings*` path (`isAPIKeyRestrictedPath` `app/handlers_auth.go:196-201`, applied in `Auth` `:149-152`); only login tokens reach these handlers.

| Method | Path | Handler | Notes |
|---|---|---|---|
| GET | `/api/settings/list` | `HandlerApiSettingsList` `app/handlers_settings.go:11` | Full `Settings` JSON. `hash` is blanked (`:18`); `secret_key`, `signature_image` and both export blocks are included |
| PUT | `/api/settings/general` | `HandlerApiSettingsUpdate` `app/handlers_settings.go:22` | Body = whole `Settings`. Keeps `ExportA4`/`ExportA5`/`SignatureImage` from the DB (`:36-40`) and refreshes `app.timeFieldsAutoFormat` (`:48`). Returns `{ok:true,message:"Settings updated"}` |
| PUT | `/api/settings/signature` | `HandlerApiSettingsSignature` `app/handlers_settings.go:53` | Takes only `signature_image` from the body (`:67`) |
| PUT | `/api/settings/airports` | `HandlerApiSettingsAirports` `app/handlers_settings.go:77` | Takes only `airports_db_source`, `no_icao_filter` (`:91-92`) |
| GET | `/api/settings/export/defaults/{format}` | `HandlerApiSettingsExportDefaults` `app/handlers_settings.go:102` | `A4`/`A5` page params, default headers and `table_profile.table_column_widths` from constants; `table_columns` and the legacy `columns` stay empty. Any other format → zero values plus default headers (`internal/models/settings.go:70-83`) |
| PUT | `/api/settings/export/{format}` | `HandlerApiSettingsExportUpdate` `app/handlers_settings.go:108` | Body = `ExportPDF`. For `A4` it first strips `PAGE_DIVIDER` from `table_profile.table_columns` and `table_column_widths` (`:132-143`). Then copies 16 listed fields into `ExportA4` or `ExportA5` (`:145-160`), including `page_breaks`, `table_profile` and `date_fields_format`; the legacy `columns` is **not** copied |
| GET | `/api/settings/standard-fields` | `HandlerApiSettingsFieldsDefaults` `app/handlers_settings.go:171` | Returns `standardFieldsHeaders` constant |
| PUT | `/api/settings/profile` | `HandlerApiSettingsProfile` `app/handlers_settings.go:176` | Body = whole `Settings`; takes only `logbook_profile` (`:190`) and replaces the stored one as a whole. Returns `{ok:true,message:"Profile settings updated"}` |
| PUT | `/api/settings/user-profile` | `HandlerApiUpdateUserProfile` `app/handlers_settings.go:200` | Body = uploaded profile, decoded as `Settings`. Copies 12 fields onto the stored document (`:214-225`): `signature_text`, `export_a4`, `export_a5` (whole blocks), `logbook_pagination`, `logbook_totals_view`, `time_fields_auto_format`, `date_fields_format`, `enable_custom_names`, `standard_fields_headers`, `licenses_expiration`, `logbook_profile`, `self_pic_label`. A key missing from the body becomes a zero value. Refreshes `app.timeFieldsAutoFormat` (`:233`). Returns `{ok:true,message:"Profile updated"}` |

### 4.3 Data Access

| File | Method | Purpose | Tables |
|---|---|---|---|
| `internal/models/settings.go` | `GetSettings` `:11-28` | `SELECT settings FROM settings2 WHERE id=0` + `json.Unmarshal` | `settings2` |
| `internal/models/settings.go` | `UpdateSettings` `:31-68` | Hash password (bcrypt cost 12) or keep old hash (extra `GetSettings`), marshal, `UPDATE settings2 SET settings = ? WHERE id = 0`, `authCache.Clear()` | `settings2` |
| `internal/models/settings.go` | `GetPdfDefaults` `:70-83` | Build default `ExportPDF` for `A4`/`A5` (page params, headers, `table_profile.table_column_widths`) | none |
| `internal/models/settings.go` | `GetStandardFieldsHeaders` `:85-87` | Return default `ColumnsHeader` | none |
| `internal/models/models_defaults.go` | `CheckDefaultValues` `:215-328` | Backfill of zero-valued groups and of empty PDF `table_profile`; runs at startup and after DB upload | `settings2` |
| `internal/models/auth.go` | `GetSecretKey` `:13-26`, `IsAuthEnabled` `:28-41`, `Authenticate` `:81-99`, `DisableAuthorization` `:128-142` | Auth consumers of the settings document (see `ARCHITECTURE_AUTH.md`) | `settings2` |
| `internal/driver/driver.go` | `checkSettingsTable` `:159-188` | `INSERT INTO settings2 (id, settings) VALUES (0, ?)` on empty table | `settings2` |
| `internal/driver/data_overhaul.go` | `migratePreviousExperience` `:254-324` | v5 migration: previous-experience `"H:MM"` strings → integer minutes; numeric values are kept, `null` or other types become 0 | `settings2` |

`internal/models/export.go` (`UpdateDefaults`, which had no callers) was deleted in 9bb8263; its logic was not moved anywhere (no `UpdateDefaults` in `app/` or `internal/`).

### 4.4 UI

| Item | Role | Evidence |
|---|---|---|
| Route `/settings` | `SettingsGeneralPage`; nav entry "Settings" | `app/ui/src/main.jsx:91`, `app/ui/src/components/UIElements/Dashboard/DashboardNavbar.jsx:69` |
| Route `/fields-and-layout` | `SettingsFieldsAndLayoutPage`; nav entry "Fields & Layout" | `app/ui/src/main.jsx:92`, `app/ui/src/components/UIElements/Dashboard/DashboardNavbar.jsx:70` |
| `Settings` | Two-column grid: General, then Previous Experience + Signature | `app/ui/src/components/Settings/Settings.jsx:44-58` |
| `FieldsAndLayout` | Two-column grid: Standard Fields + Custom Fields, then Logbook Table Layout | `app/ui/src/components/Settings/FieldsAndLayout.jsx:44-58` |
| `GeneralSettings` | Card header actions: Help, DB actions menu, Profile actions menu, Save | `app/ui/src/components/Settings/GeneralSettings/GeneralSettings.jsx:16-40` |
| `OwnerInfoFields` | `owner_name`, `license_number`, `address`, `signature_text` | `app/ui/src/components/Settings/GeneralSettings/OwnerInfoFields.jsx:7-34` |
| `OtherSettings` | Pagination CSV, self-PIC label, time format toggle, date format toggle, totals view toggle | `app/ui/src/components/Settings/GeneralSettings/OtherSettings.jsx:21-98` |
| `LicensesExpiration` | `licenses_expiration.warning_period/show_warning/show_expired` | `app/ui/src/components/Settings/GeneralSettings/LicensesExpiration.jsx:19-41` |
| `AuthSettings` | Toggle; switching on generates a 32-byte base64 `secret_key` in the browser; login/password/secret fields; renders `APIKeysSection` below them. API keys have their own endpoints and are not saved by the card's Save (see `ARCHITECTURE_AUTH.md`) | `app/ui/src/components/Settings/GeneralSettings/AuthSettings.jsx:9-67`, `:64` |
| `DBActionsMenu` | Upload/download DB (backend in `ARCHITECTURE_APPLICATION.md`) | `app/ui/src/components/Settings/GeneralSettings/DBControl/DBActionsMenu.jsx:11-34` |
| `ProfileActionsMenu` | Upload/download of the user profile | `app/ui/src/components/Settings/GeneralSettings/ProfileControl/ProfileActionsMenu.jsx:12-35` |
| `ProfileDownloadButton` | Strips 13 keys (owner name, address, license number, signature image, `aircraft_classes`, auth fields incl. `secret_key`/`hash`, previous experience, airport source and filter) and saves everything else, so any new settings key is exported by default | `app/ui/src/components/Settings/GeneralSettings/ProfileControl/ProfileDownloadButton.jsx:20-38` |
| `ProfileUploadButton` | Accepts `.json`, confirm dialog, `readJSONFile` → `updateUserProfile`; invalidates `['settings']` | `app/ui/src/components/Settings/GeneralSettings/ProfileControl/ProfileUploadButton.jsx:10-57` |
| `LogbookSignature` | Canvas pad; `endStroke` → `signature_image` data URL; reloads from stored data URL | `app/ui/src/components/Settings/Signature/LogbookSignature.jsx:22-74` |
| `UploadSignatureButton` | Accepts only `image/png`, reads as data URL, no size check | `app/ui/src/components/Settings/Signature/UploadSignatureButton.jsx:9-18` |
| `PreviousExperience` | 13 `TimeField`s (minutes, shown in `timeFieldsFormat`) + 2 landing fields | `app/ui/src/components/Settings/PreviousExperience/PreviousExperience.jsx:27-72` |
| `StandardFields` | Enable custom names + 32 header inputs (`HEADERS_CONFIG`) | `app/ui/src/components/Settings/StandardFields/StandardFields.jsx:16-107`, `:130-152` |
| `LogbookLayout` | Catalog of 27 standard logbook columns (labels from `fieldName`) plus one `custom_fields.<uuid>` column per custom field. Visible list = saved `table_columns` minus hidden, then every other non-hidden column; the rest is "Available". Remove adds the field to `table_hidden_columns`; add removes it; reset sets both to `[]` | `app/ui/src/components/Settings/LogbookLayout/LogbookLayout.jsx:24-52`, `:54-65`, `:70-91`, `:113-138` |
| `SaveProfileButton` | Sends the page's whole local copy to `PUT /settings/profile`, invalidates `['settings']` | `app/ui/src/components/Settings/LogbookLayout/SaveProfileButton.jsx:12-25` |
| `useSettings` | `useQuery(['settings'])`, `staleTime`/`gcTime` 1 h, no refetch on focus | `app/ui/src/hooks/useSettings.jsx:244-250` |
| `useSettings` returns | `settings`, `data`, `isLoading`, `fieldName`, `fieldNameF`, `paginationOptions`, `timeFieldsFormat` (default 1), `dateFieldsFormat` (default `DD/MM/YYYY`), `logbookProfile` | `app/ui/src/hooks/useSettings.jsx:298-308` |
| `logbookProfile` | `fieldsVisibility` and `flightRecordLayout` fall back to `DEFAULT_PROFILE`; `tableColumns` falls back to `[]`. `table_hidden_columns` and `table_column_widths` are not exposed | `app/ui/src/hooks/useSettings.jsx:290-294` |

## 5. Data Model & Persistence

**Table** `settings2` (`internal/driver/db_structure.go:79-82`): `id` `SmallInt` (SQLite `INTEGER`, MySQL `SMALLINT`, `:11`), `settings` `FullText` (SQLite `TEXT`, MySQL `TEXT`, `:10`). Only row `id = 0` is ever read or written. The table is part of the declarative schema; adding JSON keys needs **no** DDL change.

**JSON document** (`models.Settings`, `internal/models/structs.go:243-296`):

| Group | JSON keys | Go type | Writer endpoint | Main readers |
|---|---|---|---|---|
| Owner | `owner_name`, `license_number`, `address`, `signature_text` | string | general; `signature_text` also user-profile | PDF title page `app/handlers_export.go:150-153`; `Authenticate` returns `owner_name` `internal/models/auth.go:98` |
| Signature | `signature_image` | string (data URL) | signature | PDF `app/handlers_export.go:152`, used only if `include_signature` `internal/pdfexport/pdfexport.go:174-176` |
| Legacy | `aircraft_classes` | `map[string]string` | general (pass-through) | Not found in code |
| Auth | `auth_enabled`, `login`, `password` (cleared when non-blank), `hash`, `secret_key` | bool/string | general | `internal/models/auth.go:13-99` |
| PDF | `export_a4`, `export_a5` (`ExportPDF`, `structs.go:200-221`): page params, `page_breaks`, `headers`, `replace_sp_time`, `include_signature`, `is_extended`, `time_fields_auto_format`, `date_fields_format`, `table_profile` (`table_columns`, `table_hidden_columns`, `table_column_widths`); legacy `columns` (`ColumnsWidth`) | object | export/{format}; user-profile (whole blocks); startup defaults | `app/handlers_export.go:122-128`; columns built from `table_profile` in `internal/pdfexport/layout.go:251` |
| Layout profile | `logbook_profile` (`Profile`): `fields_visibility`, `flight_record_layout`, `table_columns`, `table_hidden_columns`, `table_column_widths` | object | profile (Fields & Layout page); general (flight record page); user-profile | `useSettings().logbookProfile` (`app/ui/src/hooks/useSettings.jsx:290-294`) → logbook column order and visible set `app/ui/src/components/Logbook/LogbookTable.jsx:165-171`, flight record grid `app/ui/src/components/FlightRecord/FlightRecordDetails.jsx:98`, field visibility `app/ui/src/components/FlightRecord/FlightRecordLayout.jsx:73`. `table_hidden_columns` is read only by `app/ui/src/components/Settings/LogbookLayout/LogbookLayout.jsx:68`; `table_column_widths`: Not found in code (no reader or writer for `logbook_profile`) |
| Interface | `logbook_pagination` (CSV string), `self_pic_label`, `logbook_totals_view` (0 standard / 1 paper), `time_fields_auto_format` (0–3), `date_fields_format`, `enable_custom_names`, `standard_fields_headers` (`ColumnsHeader`) | mixed | general; user-profile | `useSettings` consumers; `self_pic_label` also `app/handlers_import.go:141-146` |
| Licenses | `licenses_expiration.{show_expired,show_warning,warning_period}` | bool/int | general; user-profile | `app/ui/src/components/Licensing/LicensingNavTitle.jsx:16`, `app/ui/src/components/Licensing/LicensingTable.jsx:22` |
| Airports | `airports_db_source`, `no_icao_filter` | string/bool | airports | `HandlerApiAirportDBUpdate` `app/handlers_airport.go:205-218` |
| Previous experience | `previous_experience.{total_time,se_time,me_time,mcc_time,night_time,ifr_time,pic_time,co_pilot_time,dual_time,instructor_time,me_total_time,cc_time,sim_time}` (minutes), `landings_day`, `landings_night` | int | general | PDF `app/handlers_export.go:130-143` (all except `me_total_time`, `cc_time`); logbook totals `app/ui/src/components/Logbook/LogbookTable.jsx:340`; dashboard `app/ui/src/components/Stats/Dashboard/TotalsDashboard.jsx:32-34` |

`ExportPDF.CustomTitleBlob` (`internal/models/structs.go:219`) has no JSON tag. It is only filled transiently at export time (`app/handlers_export.go:148`); the custom title PDF itself lives in the attachments table under id `custom_title_a4|a5` (`app/handlers_export.go:146-147`).

**In-memory state:**

| State | Where | Refreshed by |
|---|---|---|
| `app.timeFieldsAutoFormat` | `app/main.go:48` | startup `app/main.go:201`; `PUT /settings/general` `app/handlers_settings.go:48`; `PUT /settings/user-profile` `app/handlers_settings.go:233` |
| `authCache` (`secretKey`, `isAuthEnabled`, `token`) | `internal/models/auth.go:11` | cleared by every `UpdateSettings` `internal/models/settings.go:65` |
| React Query `['settings']` | `app/ui/src/hooks/useSettings.jsx:245`; the PDF Export page reads it through `useSettings` too (`app/ui/src/components/PdfExport/PdfExport.jsx:14`) | invalidated after every settings mutation |

## 6. Data Flow

| Operation | Path |
|---|---|
| Load | `useSettings` → `fetchSettings` `app/ui/src/util/http/settings.jsx:5-13` → `GET /api/settings/list` → `Auth` → `HandlerApiSettingsList` → `GetSettings` → `SELECT … settings2 WHERE id=0` → `json.Unmarshal` → blank `hash` → `writeJSON` |
| General save | `SaveSettingsButton` → `updateSettings` `app/ui/src/util/http/settings.jsx:15-26` (coerces `warning_period`, `landings_day/night` to int) → `PUT /api/settings/general` → `HandlerApiSettingsUpdate`: `GetSettings` (old) → decode body → restore export/signature → `UpdateSettings` (bcrypt or keep hash → marshal → `UPDATE` → `authCache.Clear`) → set `app.timeFieldsAutoFormat` → `writeOkResponse` → UI invalidates `['settings']`, `['auth-enabled']` |
| Signature save | `SaveSignatureButton` → `updateSignature` `app/ui/src/util/http/settings.jsx:39-47` (sends the whole local object) → `HandlerApiSettingsSignature` → old settings + new `SignatureImage` → `UpdateSettings` → invalidate `['settings']` |
| Airports source | `AirportsDB.handleChange` → `updateAirportsDBSettings` `app/ui/src/util/http/settings.jsx:49-57` → `HandlerApiSettingsAirports` → old settings + 2 fields → `UpdateSettings` |
| PDF layout save | `PdfExport/MenuButtons/SaveSettingsButton` (parses `INT_FIELDS`, 23 legacy columns, `table_profile.table_column_widths` to numbers) → `updatePdfSettings` `app/ui/src/util/http/settings.jsx:69-77` → `HandlerApiSettingsExportUpdate` → (A4: strip `PAGE_DIVIDER`) → copy 16 fields into `ExportA4`/`ExportA5` → `UpdateSettings` |
| Logbook layout save | `SaveProfileButton` → `updateProfileSettings` `app/ui/src/util/http/settings.jsx:118-126` (sends the whole Fields & Layout local object) → `PUT /api/settings/profile` → `HandlerApiSettingsProfile`: `GetSettings` (old) → decode body → replace `LogbookProfile` → `UpdateSettings` → `writeOkResponse` → UI invalidates `['settings']` |
| Flight record layout / visibility save | `SaveLayoutButton` / `ShowHideFieldsModal` build `{...settings, logbook_profile: {...settings.logbook_profile, flight_record_layout \| fields_visibility}}` from the cached `['settings']` → `updateSettings` → `PUT /api/settings/general` (same path as General save) → invalidate `['settings']` (`app/ui/src/components/FlightRecord/MenuButtons/SaveLayoutButton.jsx:17-34`, `app/ui/src/components/FlightRecord/MenuButtons/ShowHideFieldsButton.jsx:38-59`) |
| User profile download | `ProfileDownloadButton.handleDownload` → drop 13 keys from the page's local settings → `downloadJSON` → `web-logbook-profile.json` (no server call, `app/ui/src/components/Settings/GeneralSettings/ProfileControl/ProfileDownloadButton.jsx:4-40`) |
| User profile upload | `ProfileUploadButton` → confirm → `readJSONFile` → `updateUserProfile` `app/ui/src/util/http/settings.jsx:28-37` (coerces `warning_period` to int) → `PUT /api/settings/user-profile` → `HandlerApiUpdateUserProfile`: `GetSettings` → decode body → copy 12 fields → `UpdateSettings` → set `app.timeFieldsAutoFormat` → `writeOkResponse` → UI invalidates `['settings']` |
| Defaults | `fetchStandardFields` → `GetStandardFieldsHeaders`; `fetchPdfDefaults` → `GetPdfDefaults` (constants, no DB) |
| Time display (UI) | `useSettings().timeFieldsFormat` (`data.time_fields_auto_format || 1`) → `formatTimeField(minutes, format)` `app/ui/src/util/helpers.jsx:4-23` in tables, `TimeField` inputs parse back with `parseTimeToMinutes` `app/ui/src/util/helpers.jsx:26-47` |
| Time display (server) | `app.formatTimeField` `app/helpers.go:115-140`, used only in the import log `app/handlers_import.go:204`; PDF uses its own `formatTimeFieldOptions` with the per-format code `internal/pdfexport/pdfexport.go:459-494` |
| Date display (UI) | `useSettings().dateFieldsFormat` → `dayjs(value).format(fmt)` in tables (`app/ui/src/components/Logbook/helpers.jsx:59`) and `format` prop of the MUI DatePicker (`app/ui/src/components/UIElements/DatePicker.jsx:22`); storage stays `YYYY-MM-DD` (`:10`) |
| Date display (PDF) | `export_aX.date_fields_format` → `formatDate(value, p.Export.DateFieldsFormat)` for the `date` column (`internal/pdfexport/pdfexport_a4.go:159-161`, `internal/pdfexport/pdfexport_a5.go:277`); unknown or empty format → `DD/MM/YYYY`, unparsable date → printed as stored (`internal/pdfexport/pdfexport.go:661-683`) |

## 7. Config & Constants

| Constant | Value | Where | Kind |
|---|---|---|---|
| Settings row id | `0` | `internal/models/settings.go:17`, `:59` | hardcoded |
| DB query timeout | 60 s (`DefaultTimeout`) | `internal/models/helpers.go:14` | hardcoded |
| bcrypt cost | 12 | `internal/models/settings.go:38` | hardcoded |
| Initial owner / signature text | `"Owner Name"`, `"I certify that the entries in this log are true."` | `internal/driver/driver.go:21-22` | hardcoded (editable afterwards) |
| Default airport DB source | `https://github.com/vsimakhin/Airports/raw/master/airports.json`, `no_icao_filter=false` | `internal/models/models_defaults.go:246-250` | hardcoded (default; the setting is user-editable on the Airports page) |
| Airport source options (UI) | vsimakhin, mwgg JSON, ourairports CSV | `app/ui/src/components/Airports/AirportsDB.jsx:16-20` | hardcoded |
| A4 defaults | rows 23, fill 3, left 10.0, top 30.0, body 5.0, footer 6.0 | `internal/models/models_defaults.go:129-136` | hardcoded (default; the setting is user-editable on the PDF Export page) |
| A5 defaults | rows 20, fill 3, left A 6.0, left B 14.0, top 9.0, body 5.0, footer 5.0 | `internal/models/models_defaults.go:139-147` | hardcoded (default; the setting is user-editable on the PDF Export page) |
| Column widths (legacy `columns`) | 23 columns A4 / A5 as `ColumnsWidth` (`Col1`..`Col23`); now used only as the source for the `table_profile` backfill | `internal/models/models_defaults.go:75-126`, `:261-285`, `:292-316` | hardcoded (default) |
| PDF table column order | `pdfA4TableColumns` (23 standard ids), `pdfA5TableColumns` (24: same plus `PAGE_DIVIDER` after `land_night`) | `internal/models/models_defaults.go:149-159` | hardcoded (default; the order is user-editable on the PDF Export page) |
| PDF table column widths | `pdfA4TableColumnWidth` / `pdfA5TableColumnWidth` maps keyed by column id (same values as the legacy A4/A5 widths) | `internal/models/models_defaults.go:161-211` | hardcoded (default; the setting is user-editable on the PDF Export page) |
| PDF date format default | `DD/MM/YYYY` when `export_aX.date_fields_format` is empty or unknown | `internal/pdfexport/pdfexport.go:667-680`, `app/ui/src/components/PdfExport/OtherSettings.jsx:74` | hardcoded (fallback; the setting is user-editable per format) |
| Flight record layout defaults | `DEFAULT_PROFILE`: 23 `fieldsVisibility` keys (all `true`) and `flightRecordLayout` grids for `xl`, `lg`, `md`, `sm`, `xs` | `app/ui/src/hooks/useSettings.jsx:81-239` | hardcoded (fallback; `logbook_profile` is user-editable) |
| PDF / table header defaults | `pdfDefaultHeaders` (31 keys), `standardFieldsHeaders` (32 keys incl. `Tags`) | `internal/models/models_defaults.go:4-36`, `:39-72` | hardcoded (default; the settings are user-editable on the PDF Export page / Standard Fields card) |
| UI field-name defaults | `DEFAULT_FIELD_NAMES.table` / `.flightRecord` (incl. `cc: "XC Time"`) | `app/ui/src/hooks/useSettings.jsx:6-77` | hardcoded |
| Pagination default | `[5, 10, 15, 20, 25, 30, 50, 100]` | `app/ui/src/hooks/useSettings.jsx:79` | hardcoded (fallback; `logbook_pagination` is user-editable) |
| Time format default (UI read) | `1` (HH:MM) when stored 0 | `app/ui/src/hooks/useSettings.jsx:305` | hardcoded (fallback; the setting is user-editable) |
| Time format default (toggle display) | `2` (H:MM) when stored 0 | `app/ui/src/components/Settings/GeneralSettings/OtherSettings.jsx:46` | hardcoded (fallback; the setting is user-editable) |
| Date formats | `DD/MM/YYYY` (default), `YYYY-MM-DD`, `MM/DD/YYYY` | `app/ui/src/components/Settings/GeneralSettings/OtherSettings.jsx:66-72`, `app/ui/src/hooks/useSettings.jsx:306` | hardcoded (option list and fallback; the choice is user-editable) |
| Self PIC label default | `"Self"` | `app/ui/src/components/Settings/GeneralSettings/OtherSettings.jsx:36`, `app/handlers_import.go:141` | hardcoded (fallback; the setting is user-editable) |
| License warning period default | 90 days | `app/ui/src/components/Settings/GeneralSettings/LicensesExpiration.jsx:23`, `app/ui/src/util/http/settings.jsx:17`, `:30` | hardcoded (fallback; the setting is user-editable) |
| Secret key generation | 32 random bytes, base64, in browser | `app/ui/src/components/Settings/GeneralSettings/AuthSettings.jsx:15-19` | hardcoded |
| Profile download file name | `web-logbook-profile.json` | `app/ui/src/components/Settings/GeneralSettings/ProfileControl/ProfileDownloadButton.jsx:38` | hardcoded |
| Settings query cache | `staleTime`/`gcTime` 3 600 000 ms, `refetchOnWindowFocus: false` | `app/ui/src/hooks/useSettings.jsx:247-249` | hardcoded |
| Signature pen color / canvas height | `#000000` / 150 px | `app/ui/src/components/Settings/Signature/LogbookSignature.jsx:25`, `:85` | hardcoded (color pickable) |
| Previous-experience input max length | 9 chars | `app/ui/src/components/Settings/PreviousExperience/PreviousExperience.jsx:63` | hardcoded |
| MySQL `settings` column | `TEXT` (64 KB limit is a MySQL property) | `internal/driver/db_structure.go:10` | hardcoded |

**Time format codes:**

| Code | UI label | Go `app/helpers.go` | Go PDF `internal/pdfexport/pdfexport.go` | UI `app/ui/src/util/helpers.jsx` |
|---|---|---|---|---|
| 0 | (legacy, never offered) | H:MM `:132-136` | H:MM `:486-490` | H:MM `:19-21`, but `useSettings` maps 0 → 1 first |
| 1 | HH:MM | `%02d:%02d` `:129-131` | `:483-485` | `:16-18` |
| 2 | H:MM | `%d:%02d` `:132-136` | `:486-490` | `:19-21` |
| 3 | FAA | `%.1f` hours `:120-123` | `:474-477` | `toFixed(1)` `:8-11` |

Zero handling differs: `app.formatTimeField` never blanks 0 (it prints `0:00`, `00:00` or `0.0` depending on the code, `app/helpers.go:115-140`). The UI returns `""` unless `formatZero` (`app/ui/src/util/helpers.jsx:6`). The PDF returns `""` except in totals rows (`internal/pdfexport/pdfexport.go:470-472`).

## 8. Error Handling & Edge Cases

| Case | Behaviour | Evidence |
|---|---|---|
| DB / JSON error in any handler | `handleError` → HTTP 500 `{ok:false,message}` and an error log with caller file:line | `app/helpers.go:53-63` |
| Stored JSON no longer unmarshals into `Settings` | `GetSettings` errors. `Auth` middleware calls `IsAuthEnabled` → `GetSettings` on a cold cache, so every `/api` call returns 500 | `internal/models/settings.go:23-25`, `app/handlers_auth.go:118-122`, `internal/models/auth.go:28-41` |
| Body field has the wrong JSON type (e.g. `"5"` for an int) | `json.Decode` fails → 500. This is why the UI coerces ints before PUT | `app/handlers_settings.go:30-34`, `app/ui/src/util/http/settings.jsx:17-19`, `app/ui/src/components/PdfExport/MenuButtons/SaveSettingsButton.jsx:11-38` |
| `null` for a string (cleared signature) | Decodes to `""`, so the signature is removed | `app/ui/src/components/Settings/Signature/ClearSignatureButton.jsx:10`, `app/handlers_settings.go:67` |
| Deselecting an exclusive toggle | MUI passes `null`; `parseInt(null)` → `NaN` → JSON `null` → stored `0` / `""`, so the next load falls back to defaults | `app/ui/src/components/Settings/GeneralSettings/OtherSettings.jsx:17-19` |
| Blank password on save | Old hash is kept (requires a second `GetSettings`) | `internal/models/settings.go:45-52` |
| Password with surrounding spaces | Trimmed before hashing; login compares untrimmed input | `internal/models/settings.go:36`, `internal/models/auth.go:91` |
| `PUT /settings/export/{format}` with format ≠ `A4`/`A5` | `targetExport` stays nil → nil-pointer panic at the first copy (`:145`); no chi `Recoverer` in `app/routes.go:12-22` | `app/handlers_settings.go:124-145` |
| `PUT /settings/export/A4` with `PAGE_DIVIDER` in the column list | Removed from `table_profile.table_columns` and `table_column_widths` before saving; A5 keeps it (it splits the two pages) | `app/handlers_settings.go:132-143` |
| `GET /settings/export/defaults/{format}` unknown format | 200 with zeroed page params + default headers | `internal/models/settings.go:70-83` |
| `CheckDefaultValues` fails at startup | Logged; app continues | `app/main.go:166-170` |
| `CheckDefaultValues` fails after DB upload | 500 to the client, but `app.db` already points to the uploaded DB | `app/handlers_db.go:53-64` |
| Settings load fails at startup | Logged; `main` returns (server never starts) | `app/main.go:196-200` |
| Saving general settings while a signature is drawn but unsaved | Server discards `signature_image` from this endpoint. The refetch can replace the local copy and lose the drawing | `app/handlers_settings.go:40`, `app/ui/src/components/Settings/Settings.jsx:15-20` |
| Saving the signature while other cards have unsaved edits | The server takes only `signature_image`; the `['settings']` refetch then replaces the local copy (`Settings.jsx:15-20`), discarding the unsaved General and Previous Experience edits | `app/handlers_settings.go:67`, `app/ui/src/components/Settings/Signature/SaveSignatureButton.jsx:14-16`, `app/ui/src/components/Settings/Settings.jsx:15-20` |
| Saving the Logbook Table Layout while Standard Fields has unsaved edits | The server takes only `logbook_profile`; the refetch replaces the Fields & Layout local copy and discards the unsaved header edits | `app/handlers_settings.go:190`, `app/ui/src/components/Settings/LogbookLayout/SaveProfileButton.jsx:14-17`, `app/ui/src/components/Settings/FieldsAndLayout.jsx:15-20` |
| Saving Standard Fields while the Logbook Table Layout has unsaved edits | General save stores the whole local object, so the unsaved column order/visibility is persisted too | `app/ui/src/components/Settings/StandardFields/StandardFields.jsx:113`, `app/handlers_settings.go:36-42` |
| Logbook Table Layout reset | Both arrays become `[]`; `logbookProfile.tableColumns` is `[]` and the logbook shows all its columns in the built-in order | `app/ui/src/components/Settings/LogbookLayout/LogbookLayout.jsx:135-138`, `app/ui/src/components/Logbook/LogbookTable.jsx:167` |
| `updateSettings` mutates its argument | Coercion writes into the React state object in place. From the flight record page the argument is a shallow copy of the cached `['settings']` data, so the nested `licenses_expiration` / `previous_experience` objects of the query cache are mutated | `app/ui/src/util/http/settings.jsx:17-19`, `app/ui/src/components/FlightRecord/MenuButtons/SaveLayoutButton.jsx:27-33`, `app/ui/src/components/FlightRecord/MenuButtons/ShowHideFieldsButton.jsx:51-57` |
| Uploaded profile is not valid JSON | `readJSONFile` throws "File is not valid JSON"; an error notification is shown and nothing is sent | `app/ui/src/components/Settings/GeneralSettings/ProfileControl/ProfileUploadButton.jsx:10-17`, `:48-52` |
| Uploaded profile has no `licenses_expiration` object | `updateUserProfile` throws a `TypeError` before the request; its raw message is shown as the notification | `app/ui/src/util/http/settings.jsx:30`, `app/ui/src/hooks/useAppNotifications.jsx:9` |
| Uploaded profile lacks other shareable keys | Accepted; the missing fields are stored as zero values (issue #22) | `app/handlers_settings.go:207-225` |
| Profile uploaded from another installation | `custom_fields.<uuid>` column ids unknown to this installation are ignored by the logbook and by the PDF layout | `app/ui/src/components/Logbook/LogbookTable.jsx:169-170`, `internal/pdfexport/layout.go:264-273` |
| Settings request made with an API key (auth enabled) | 403 "API keys cannot access this endpoint" | `app/handlers_auth.go:149-152`, `:196-201` |

## 9. Integration Points

| System | What crosses the boundary |
|---|---|
| `ARCHITECTURE_AUTH.md` | `auth_enabled`, `login`, `hash`, `secret_key` live in this document. `UpdateSettings` clears `authCache`. `GetSecretKey`/`IsAuthEnabled`/`Authenticate`/`DisableAuthorization` read or write it (`internal/models/auth.go:13-142`). General save invalidates `['auth-enabled']` (`app/ui/src/components/Settings/SaveSettingsButton.jsx:17`). `-disable-authentication` runs before `CheckDefaultValues` (`app/main.go:155-170`). The API keys table is hosted in the General card (`app/ui/src/components/Settings/GeneralSettings/AuthSettings.jsx:64`), but keys live in the `api_keys` table behind `/api/auth/api-keys` (`app/routes.go:33-37`), not in this document; API keys cannot call `/api/settings*` (`app/handlers_auth.go:196-201`) |
| `ARCHITECTURE_PDF_EXPORT.md` | `export_a4`/`export_a5` blocks, defaults endpoint, per-format time and date format, `table_profile` (column order, hidden columns, widths; `PAGE_DIVIDER` only for A5); owner info, signature, previous experience and custom fields passed to `NewPDFExporter` (`app/handlers_export.go:102-155`). The exporter builds its columns from `table_profile` (`internal/pdfexport/layout.go:251`) and formats the date column with the per-format `date_fields_format`, ignoring the global one (`internal/pdfexport/pdfexport_a4.go:159-161`, `internal/pdfexport/pdfexport_a5.go:277`). UI: `app/ui/src/components/PdfExport/PdfExport.jsx:12-41`, `app/ui/src/components/PdfExport/PDFPageLayout.jsx`, `app/ui/src/components/PdfExport/MenuButtons/SaveSettingsButton.jsx`, `app/ui/src/components/PdfExport/MenuButtons/RestoreDefaultsButton.jsx`, `app/ui/src/components/PdfExport/MenuButtons/RestoreColumnsButton.jsx` |
| `ARCHITECTURE_AIRCRAFT_AIRPORTS.md` | `airports_db_source`/`no_icao_filter` written from `app/ui/src/components/Airports/AirportsDB.jsx:33-46`, read by `HandlerApiAirportDBUpdate` (`app/handlers_airport.go:205-218`). `AircraftsTable`/`CategoriesTable` format totals with `timeFieldsFormat` |
| `ARCHITECTURE_LOGBOOK.md` | `fieldName`, `paginationOptions`, `timeFieldsFormat`, `dateFieldsFormat`, `logbookProfile`, `logbook_totals_view`, `previous_experience` in `app/ui/src/components/Logbook/LogbookTable.jsx:34`, `:339-340`; `logbook_profile.table_columns` orders the logbook columns and, when not empty, hides every column it does not list (`app/ui/src/components/Logbook/LogbookTable.jsx:165-171`); `logbook_profile.flight_record_layout` / `fields_visibility` drive the flight record page (`app/ui/src/components/FlightRecord/FlightRecordDetails.jsx:98`, `app/ui/src/components/FlightRecord/FlightRecordLayout.jsx:73`) and are saved from it (`app/ui/src/components/FlightRecord/MenuButtons/SaveLayoutButton.jsx`, `app/ui/src/components/FlightRecord/MenuButtons/ShowHideFieldsButton.jsx`; reset uses `DEFAULT_PROFILE` in `app/ui/src/components/FlightRecord/MenuButtons/ResetLayoutButton.jsx:16-18`); `self_pic_label` in `app/ui/src/components/FlightRecord/PICNameField.jsx:22`; Custom Fields card rendered on the Fields & Layout page (`app/ui/src/components/Settings/FieldsAndLayout.jsx:50`). `CustomFieldModal` offers categories from `useCustomFields().customFieldsCategories.allCategories` (`app/ui/src/components/Settings/CustomFields/CustomFieldModal.jsx:143`), whose predefined entries are header **display text** from `fieldName()` (`app/ui/src/hooks/useCustomFields.jsx:29-49`), and the logbook matches columns by that text (`app/ui/src/components/Logbook/helpers.jsx:131`). A change to `standard_fields_headers` or `enable_custom_names` that changes the display text therefore leaves existing custom fields in no column group (see `ARCHITECTURE_LOGBOOK.md` §11 #7) |
| `ARCHITECTURE_IMPORT.md` | `self_pic_label` (`app/handlers_import.go:140-146`); `app.formatTimeField` for night-time change log (`app/handlers_import.go:204`) |
| `ARCHITECTURE_STATS_AND_MAP.md` | `previous_experience` added to dashboard totals (`app/ui/src/components/Stats/Dashboard/TotalsDashboard.jsx:30-38`); `timeFieldsFormat` in `app/ui/src/components/Map/SummaryStats.jsx:11`, `:13` |
| `ARCHITECTURE_CURRENCY_LICENSING.md` | `licenses_expiration` (nav badges, table colors); `dateFieldsFormat` in `LicensingTable`, `AttachmentsTable`, `CurrencyTable`; `fieldNameF("cc")` (`app/ui/src/components/Currency/CurrencyTable.jsx:168`) |
| `ARCHITECTURE_PERSONS.md` | `timeFieldsFormat`/`dateFieldsFormat` in `app/ui/src/components/Persons/PersonViewFlightsTable.jsx:21` |
| `ARCHITECTURE_DATABASE.md` | `settings2` DDL, `checkSettingsTable`, `migratePreviousExperience`, `DefaultTimeout`, schema version |
| `ARCHITECTURE_APPLICATION.md` | Startup order (`app/main.go:155-220`), routes, `writeJSON`/`handleError`, DB upload/download (UI hosted in the General page's `DBActionsMenu`; backend `HandlerApiUploadDB` `app/handlers_db.go:16-67`, which now runs `CheckDefaultValues` on the uploaded DB (`:60-64`), `HandlerApiDownloadDB` `app/handlers_db.go:69-94`) |
| `ARCHITECTURE_FRONTEND.md` | `queryClient`/`handleFetch` (`app/ui/src/util/http/http.jsx:4-31`), `API_URL` (`app/ui/src/constants/constants.jsx:9-12`), `TextField`/`TimeField`/`DatePicker` UI elements |

## 10. Testing

| Area | Tests | How to run |
|---|---|---|
| Go handlers / models for settings | None. Closest coverage: `app/routes_test.go:31-70`, `:105-146` checks that `GET /api/settings/list` stays registered and behind the auth middleware (an iOS client uses it); `app/handlers_auth_test.go:45-68`, `:111` checks that API keys are refused on `/api/settings*`; `internal/pdfexport/layout_test.go` builds `ExportPDF.TableProfile` values to test the exporter's `PAGE_DIVIDER` handling (A4 drops it, A5 keeps it, `internal/pdfexport/layout_test.go:43-106`) but does not touch the settings handlers or `CheckDefaultValues` | `make test` (`Makefile:32-33`; requires `make build_ui` first) |
| `useSettings` | `app/ui/src/hooks/useSettings.test.jsx`: pagination parsing, `fieldName` fallbacks, return shape | `cd app/ui && npm run test:run` (`app/ui/package.json:12`) |
| CI | `.github/workflows/go.yml:21-31` runs `make npm_install build_ui` (= `npm run build` = `npm run test:run && vite build`, `Makefile:26-28`, `app/ui/package.json:8`), so Vitest runs in CI and a failing UI test fails the job. It then runs `go vet`, `make test` and the backend build. ESLint is not run in CI | — |

Gaps: no test covers the protected-field logic of `HandlerApiSettingsUpdate`, `HandlerApiSettingsProfile`, the field list of `HandlerApiUpdateUserProfile` and its counterpart in `ProfileDownloadButton`, password hashing/keep-hash, `CheckDefaultValues` (including the `table_profile` backfill), the export-field copy list and its A4 `PAGE_DIVIDER` stripping, `logbookProfile` defaults, `LogbookLayout` column logic, or `formatTimeField` (Go or UI). Several `useSettings` assertions are not enforced (issue #15).

## 11. Known Issues & Tech Debt

| # | Issue | Location | Status (Confirmed/Suspected) | Severity | verified: 2026-12-24 |
|---|---|---|---|---|---|
| 1 | **Fixed in 9bb8263 (Custom fields refactoring, #568).** Was: `page_breaks` was editable on the PDF Export page but `HandlerApiSettingsExportUpdate` did not copy `PageBreaks`, so it was never saved. The handler now copies it, and the exporter reads it from the stored block. Same issue: `ARCHITECTURE_PDF_EXPORT.md` §11 #1. | `app/handlers_settings.go:154`; UI `app/ui/src/components/PdfExport/PageSettings.jsx:25`; reader `internal/pdfexport/pdfexport.go:172` | Fixed: `targetExport.PageBreaks = updated.PageBreaks` is now in the copy list | — | ✓ |
| 2 | Auth can be enabled with an empty login/password. There is no server or UI validation, the old (empty) hash is kept and every request then requires a token that cannot be obtained. Recovery requires shell access to run the binary with `-disable-authentication`, so the pilot is locked out of all data until then. Same issue: `ARCHITECTURE_AUTH.md` §11 #10. | `app/handlers_settings.go:22-51`, `internal/models/settings.go:45-52`, `internal/models/auth.go:87-96`, `app/ui/src/components/Settings/GeneralSettings/AuthSettings.jsx:11-21`, `app/main.go:156-163` | Confirmed: code path has no check; `bcrypt.CompareHashAndPassword` against an empty hash returns an error | MAJOR | ✓ |
| 3 | Airports DB settings autosave sends the **previous** value. `handleChange` calls `setSettings` and then immediately `saveSettings()`, whose `mutationFn` closes over `settings` from the last render. Same issue: `ARCHITECTURE_AIRCRAFT_AIRPORTS.md` §11 #3. | `app/ui/src/components/Airports/AirportsDB.jsx:34-46` | Confirmed: deterministic. The `mutationFn` (`app/ui/src/components/Airports/AirportsDB.jsx:35`) captures the render's `settings`, and `handleChange` (`:44-45`) calls `saveSettings()` before React re-renders with the new state | MAJOR | ✓ |
| 4 | On MySQL the whole document (including the base64 `signature_image` and, since 9bb8263, `logbook_profile` with five breakpoint layouts and both PDF `table_profile`s) must fit in `TEXT` (64 KB). Uploaded PNGs have no size check. | `internal/driver/db_structure.go:10`, `:79-82`; `app/ui/src/components/Settings/Signature/UploadSignatureButton.jsx:9-18`; `internal/models/structs.go:221`, `:295` | Suspected: confirm by uploading a PNG over ~45 KB on MySQL (strict mode → save error; non-strict → truncated JSON → `GetSettings` fails app-wide) | MAJOR | ✓ |
| 5 | Settings-derived in-memory state is not refreshed after DB upload. `app.timeFieldsAutoFormat` keeps the old DB's value until restart or the next general save. `authCache` (auth on/off, secret key) is cleared only if `CheckDefaultValues`, which now runs after the upload (9bb8263), finds something to backfill and calls `UpdateSettings`; otherwise it keeps the old DB's values too. | `app/handlers_db.go:53-64`, `internal/models/models_defaults.go:320-325`, `internal/models/auth.go:28-41`, `app/main.go:201` | Confirmed: the upload handler swaps `app.db` and calls `CheckDefaultValues`, but never sets `app.timeFieldsAutoFormat`, and `authCache.Clear()` is called only from `UpdateSettings` | MAJOR | ✓ |
| 6 | Default time format diverges when stored value is 0 (fresh DB; never set by defaults): tables use HH:MM (`|| 1`), the Settings toggle highlights H:MM (`|| 2`), server/PDF use H:MM. | `app/ui/src/hooks/useSettings.jsx:305`, `app/ui/src/components/Settings/GeneralSettings/OtherSettings.jsx:46`, `app/helpers.go:132`, `internal/models/models_defaults.go:215-328` | Confirmed: three different fallbacks for the same value | MINOR | ✓ |
| 7 | FAA decimal rounding differs: Go `fmt.Sprintf("%.1f")` (round-half-even on exact ties) vs JS `toFixed(1)` (ties go up). E.g. 15 min → UI `0.3`, PDF `0.2`. | `app/helpers.go:122`, `internal/pdfexport/pdfexport.go:476`, `app/ui/src/util/helpers.jsx:10` | Confirmed: language semantics. Go `%.1f` formats through `strconv`'s exact-decimal path, which rounds exact halves to even; ECMAScript `toFixed` picks the larger value on ties. 15 min = 0.25 h is an exact binary tie, so x.25 h differs (x.75 h does not) | MINOR | ✓ |
| 8 | Unknown `{format}` in `PUT /settings/export/{format}` dereferences a nil pointer (panic, connection dropped) instead of returning 400. Same issue: `ARCHITECTURE_PDF_EXPORT.md` §11 #8; shared root cause (no `Recoverer`): `ARCHITECTURE_APPLICATION.md` §11 #19. | `app/handlers_settings.go:124-145` | Confirmed: `targetExport` is nil outside `A4`/`A5` and is first dereferenced at `:145` | MINOR | ✓ |
| 9 | Password is trimmed before hashing but not at login. A password set with leading/trailing spaces is rejected when typed the same way; only the trimmed form logs in. Same issue: `ARCHITECTURE_AUTH.md` §11 #9. | `internal/models/settings.go:36-38`, `internal/models/auth.go:91`, `app/ui/src/components/UIElements/TextField.jsx:7-9`, `app/ui/src/components/SignIn.jsx:36` | Confirmed: `UpdateSettings` hashes `strings.TrimSpace(password)`, `Authenticate` compares the raw input, and neither `TextField` nor `SignIn` trims | MINOR | ✓ |
| 10 | `GET /settings/list` returns `secret_key` (the JWT signing key) to the browser; only `hash` is blanked. | `app/handlers_settings.go:18`, `internal/models/structs.go:255`, `app/ui/src/components/Settings/GeneralSettings/AuthSettings.jsx:54-62` | Confirmed: by design for UI round-trip; exposure limited to clients with a login token when auth is enabled (API keys get 403, `app/handlers_auth.go:196-201`). The profile download strips it (`app/ui/src/components/Settings/GeneralSettings/ProfileControl/ProfileDownloadButton.jsx:30`) | MINOR | ✓ |
| 11 | General save is a full-document replace from the client copy, with read-modify-write and no locking. Fields owned by other screens (`airports_db_source`, `no_icao_filter`, `logbook_profile`) are overwritten by whatever the saving tab holds. `logbook_profile` cannot simply be protected like the export blocks, because the flight record page saves its layout and field visibility through this endpoint. | `app/handlers_settings.go:22-46`; `app/ui/src/components/FlightRecord/MenuButtons/SaveLayoutButton.jsx:26-34`, `app/ui/src/components/FlightRecord/MenuButtons/ShowHideFieldsButton.jsx:47-59` | Confirmed: only export blocks and signature are protected (`app/handlers_settings.go:36-40`) | MINOR | ✓ |
| 12 | No `cc` key in `ColumnsHeader` / the Standard Fields form. With custom names enabled, `fieldNameF("cc")` returns `"cc"` and logs a warning. | `internal/models/structs.go:166-199`, `app/ui/src/hooks/useSettings.jsx:279-285`, `app/ui/src/components/Currency/CurrencyTable.jsx:168`, `app/ui/src/components/Currency/CurrencyModal.jsx:93` | Confirmed | MINOR | ✓ |
| 13 | `CheckDefaultValues` backfills `standard_fields_headers` only when `Date` is empty. Headers added later (e.g. `Tags`, PR #436) stay empty on older DBs and show the raw id when custom names are on. | `internal/models/models_defaults.go:252-255`, `app/ui/src/hooks/useSettings.jsx:279-285`, `app/ui/src/components/Logbook/LogbookTable.jsx:159` | Confirmed (logic); actual occurrence depends on the user's DB history | MINOR | ✓ |
| 14 | `app.timeFieldsAutoFormat` is written by a request goroutine and read by others without synchronization (data race). | `app/handlers_settings.go:48`, `app/handlers_settings.go:233`, `app/helpers.go:120`, `:128` | Confirmed: plain field, no mutex; impact negligible (single byte) | MINOR | ✓ |
| 15 | `useSettings.test.jsx` imports `defaultFieldNames`, which does not exist as an export (the constant is now named `DEFAULT_FIELD_NAMES` and is still not exported, so the import is `undefined`), and wraps assertions in non-awaited `waitFor`. The tests do run in CI (via `npm run build`), but a failing assertion inside a non-awaited `waitFor` does not fail its test, because the test returns before the `waitFor` promise settles. | `app/ui/src/hooks/useSettings.test.jsx:3`, `:57`, `:69`, `:92`, `:107`, `:122`, `:143`; `app/ui/src/hooks/useSettings.jsx:6` | Confirmed (non-export, no `await`) | MINOR | ✓ |
| 16 | Airports DB settings error notification never shows: the hook receives `isSaveError`/`saveError` but reads `isError`/`error`. | `app/ui/src/components/Airports/AirportsDB.jsx:40`, `app/ui/src/hooks/useAppNotifications.jsx:4` | Confirmed | MINOR | ✓ |
| 17 | If the initial settings load fails, `useSettings` returns a new default object every render. `Settings.jsx` and `FieldsAndLayout.jsx` then call `setSettings(data)` in an effect on every render, which can loop. | `app/ui/src/hooks/useSettings.jsx:244`, `app/ui/src/components/Settings/Settings.jsx:15-20`, `app/ui/src/components/Settings/FieldsAndLayout.jsx:15-20` | Suspected: confirm by making `/api/settings/list` fail on first load and watching for React's "Maximum update depth" warning | MINOR | ✓ |
| 18 | Dead code: `Settings.AircraftClasses` has no readers. `ExportPDF.CustomTitle` (`custom_title`) is never read or written; the custom title lives in the attachments table and reaches the exporter only as `CustomTitleBlob` (also `ARCHITECTURE_PDF_EXPORT.md` §11 #15). `ExportPDF.Columns` (`columns`) is now legacy: the export update handler no longer copies it (a user-profile upload still replaces it with the rest of the block, `app/handlers_settings.go:215-216`) and the exporter no longer reads it; only `CheckDefaultValues` reads it as the `table_profile` backfill source, yet the PDF Save still parses and sends it. `UpdateDefaults` (no callers) was removed with `internal/models/export.go` in 9bb8263. | `internal/models/structs.go:249`, `internal/models/structs.go:218`, `app/handlers_export.go:146-148`, `internal/models/structs.go:211`, `internal/models/models_defaults.go:261-285`, `app/ui/src/components/PdfExport/MenuButtons/SaveSettingsButton.jsx:23-30`, `:54` | Confirmed (grep over `app/`, `internal/`, `app/ui/src`; the UI's `custom_title_a4/a5` strings are attachment ids, not this field) | MINOR | ✓ |
| 19 | **Fixed in 8f23847 (fix table add/remove/reorder, #584).** Was: removing a column in the Logbook Table Layout card did not hide it, because `LogbookTable` only sorted by `tableColumns` and put unlisted columns at the end. `LogbookTable` now renders only the columns listed in a non-empty `table_columns`; `table_hidden_columns` is still read only by the card itself. Side effect: issue #21. | `app/ui/src/components/Logbook/LogbookTable.jsx:165-171`, `app/ui/src/components/Settings/LogbookLayout/LogbookLayout.jsx:113-120` | Fixed: `order.map(...).filter(Boolean)` drops unlisted columns | — | ✓ |
| 20 | An empty PDF `table_profile.table_columns` is treated as "not migrated" at every startup. After "Restore column order" (which saves `table_columns: []`), any later width edit is overwritten on the next start: `CheckDefaultValues` replaces `table_column_widths` with the 23 legacy `columns` values (dropping custom-field widths) and resets `table_hidden_columns`. | `app/ui/src/components/PdfExport/MenuButtons/RestoreColumnsButton.jsx:19-22`, `app/ui/src/components/PdfExport/PDFPageLayout.jsx:215-228`, `internal/models/models_defaults.go:258-318` | Confirmed (logic): the width editor never writes `table_columns`, and the backfill keys only on `len(TableColumns) == 0` | MINOR | ✓ |
| 21 | A custom field created after the logbook layout was customized does not appear in the logbook table. The Logbook Table Layout card lists it under "Visible columns" (every non-hidden column is appended), but the logbook shows only fields stored in `table_columns`. Pressing Save alone does not help, because the stored list changes only on add, remove or reorder. | `app/ui/src/components/Settings/LogbookLayout/LogbookLayout.jsx:81-88`, `:98-133`; `app/ui/src/components/Logbook/LogbookTable.jsx:165-171` | Confirmed (logic): the card and the table treat unlisted columns differently; workaround is to move any column in the card and save | MINOR | ✓ |
| 22 | A user-profile upload is not validated. The server copies all 12 fields from the decoded body, so keys missing from the file (hand-edited, or written by another version) silently reset the stored values. A missing `export_a4`/`export_a5` stores `logbook_rows: 0`, which makes `CheckDefaultValues` replace that PDF block with the defaults at the next start. | `app/handlers_settings.go:207-227`, `app/ui/src/components/Settings/GeneralSettings/ProfileControl/ProfileUploadButton.jsx:10-26`, `internal/models/models_defaults.go:227-244` | Confirmed: no presence check on either side; the UI only fails when `licenses_expiration` is missing (`app/ui/src/util/http/settings.jsx:30`) | MINOR | ✓ |

## 12. Rules for Future Development

**Recipe A: add a general setting (e.g. a new interface preference)**

1. Add the field to `Settings` in `internal/models/structs.go:243-296` with a snake_case JSON tag. Do not change the type of an existing key (see Recipe F).
2. If it needs a non-zero default, backfill it in `CheckDefaultValues` (`internal/models/models_defaults.go:215-328`) behind its own zero-value check. Do not hang it off an existing group check (issue #13).
3. If the backend needs it per request, read it with `GetSettings` inside the handler. If you cache it like `timeFieldsAutoFormat` (`app/main.go:48`, `:201`, `app/handlers_settings.go:48`), also refresh it after DB upload (`app/handlers_db.go:58-64`; that handler already runs `CheckDefaultValues` but refreshes no cache).
4. UI input goes in the matching card: general preferences under `app/ui/src/components/Settings/GeneralSettings/` (`/settings`), field names and layout under the Fields & Layout page (`app/ui/src/components/Settings/FieldsAndLayout.jsx`). Use `handleChange("<key or dot.path>", value)`. Numeric values must reach the server as numbers: coerce them in the input or in `updateSettings` (`app/ui/src/util/http/settings.jsx:15-26`).
5. Expose a read helper with the **same default as the backend** in `useSettings` (`app/ui/src/hooks/useSettings.jsx:298-308`). Do not add a third fallback (issue #6).
6. Add help text in `app/ui/src/components/Settings/GeneralSettings/HelpButton.jsx:8-46`.
7. Decide whether the setting belongs in a shared user profile. If yes, add a copy line in `HandlerApiUpdateUserProfile` (`app/handlers_settings.go:214-225`). If no (personal or secret data), add the key to the removal list in `ProfileDownloadButton` (`app/ui/src/components/Settings/GeneralSettings/ProfileControl/ProfileDownloadButton.jsx:20-36`), because every key not listed there is written to the downloaded file.

**Recipe B: a setting edited outside the Settings page**

1. Add a partial-update handler modelled on `HandlerApiSettingsSignature` (`app/handlers_settings.go:53-75`) or `HandlerApiSettingsProfile` (`app/handlers_settings.go:176-198`): `GetSettings` → copy only the owned fields → `UpdateSettings`. Follow every `app.handleError(w, err)` with `return`, because the helper only writes the 500 response (`app/helpers.go:53-63`). Answer with `app.writeOkResponse` (`app/helpers.go:45`).
2. Register it inside `r.Route("/settings", …)` (`app/routes.go:92-102`), which is under `app.Auth` (`app/routes.go:27`).
3. Protect the field from the general save by restoring it from `oldsettings` in `HandlerApiSettingsUpdate` (`app/handlers_settings.go:36-40`), unless another screen still writes it through the general endpoint (as the flight record page does for `logbook_profile`, issue #11).
4. Add a fetch function in `app/ui/src/util/http/settings.jsx`. Its mutation must `invalidateQueries({ queryKey: ['settings'] })`. Pass the new value to `mutate(vars)` instead of relying on a closure (issue #3).

**Recipe C: add a PDF export option**

1. Add the field to `ExportPDF` (`internal/models/structs.go:201-222`) and a default in `pdfA4Defaults`/`pdfA5Defaults` (`internal/models/models_defaults.go:129-147`). These defaults reach only DBs whose block has `logbook_rows == 0`, because `CheckDefaultValues` then replaces the whole block (`internal/models/models_defaults.go:227-244`). For existing DBs, backfill the new field in `CheckDefaultValues` behind its own zero-value check (or make the zero value the safe default).
2. **Add the copy line** in `HandlerApiSettingsExportUpdate` (`app/handlers_settings.go:145-160`). Without it the value is silently dropped (as `page_breaks` was, issue #1).
3. UI: the input goes in `app/ui/src/components/PdfExport/*`. If it is an integer, add it to `INT_FIELDS` (`app/ui/src/components/PdfExport/MenuButtons/SaveSettingsButton.jsx:11-14`). Parse float (mm) values with `parseFloat`, because `INT_FIELDS` goes through `parseInt` (`:53`) and truncates them (see `ARCHITECTURE_PDF_EXPORT.md` §11 #5). If it should restore, add it to `PageSettingsFields` (`app/ui/src/components/PdfExport/MenuButtons/RestoreDefaultsButton.jsx:17-20`).
4. Consume it in `internal/pdfexport` through `p.Export.<Field>`; the exporter reads only the stored block (for example `init` `internal/pdfexport/pdfexport.go:166-179` and `buildLayout` `internal/pdfexport/layout.go:251`). Full steps: `ARCHITECTURE_PDF_EXPORT.md` §12 Recipe A.

**Recipe D: add a standard field header**

1. `ColumnsHeader` (`internal/models/structs.go:166-199`), `standardFieldsHeaders` (`internal/models/models_defaults.go:39-72`), and `pdfDefaultHeaders` (`:4-36`) if it appears in the PDF.
2. `DEFAULT_FIELD_NAMES.table` and `.flightRecord` (`app/ui/src/hooks/useSettings.jsx:6-77`), `HEADERS_CONFIG` (`app/ui/src/components/Settings/StandardFields/StandardFields.jsx:16-107`), and the logbook column catalog of the Logbook Table Layout card if it is a logbook column (`app/ui/src/components/Settings/LogbookLayout/LogbookLayout.jsx:24-52`).
3. Backfill the new key for existing DBs in `CheckDefaultValues`. The current check only fires on an empty `Date` (`internal/models/models_defaults.go:252`).
4. If it appears in the PDF: add it to the PDF header editor `HEADERS_CONFIG` (`app/ui/src/components/PdfExport/PageSettings.jsx:28-116`), define the column in `standardColumns` and `standardOrder` (`internal/pdfexport/layout.go:64-100`, `:115-129`; headers are looked up by JSON tag through `headerMap`, `:103-113`), add it to the default order and width maps (`internal/models/models_defaults.go:149-211`), and backfill the key into `export_a4.headers`/`export_a5.headers` in `CheckDefaultValues`, because the block reset (`internal/models/models_defaults.go:227-244`) does not fire for existing DBs. Full PDF steps: `ARCHITECTURE_PDF_EXPORT.md` §12 Recipe B.

**Recipe E: add a time or date display format**

- Time: change all four formatters together: `app/helpers.go:115-140`, `internal/pdfexport/pdfexport.go:459-494`, `app/ui/src/util/helpers.jsx:4-23`, and `parseTimeToMinutes` (`:26-47`). Also update the `TimeField` input masks (`app/ui/src/components/UIElements/TimeField.jsx:17-53`) and both toggles (`app/ui/src/components/Settings/GeneralSettings/OtherSettings.jsx:50-52`, `app/ui/src/components/PdfExport/OtherSettings.jsx:59-61`). Use identical rounding (issue #7).
- Date: add a toggle in `app/ui/src/components/Settings/GeneralSettings/OtherSettings.jsx:70-72` and in the PDF toggle (`app/ui/src/components/PdfExport/OtherSettings.jsx:78-80`), and a Go layout in `formatDate` (`internal/pdfexport/pdfexport.go:671-675`), which otherwise falls back to `DD/MM/YYYY`. The UI string must be a valid dayjs format, because it is passed to the MUI DatePicker `format` prop (`app/ui/src/components/UIElements/DatePicker.jsx:22`). Storage stays `YYYY-MM-DD` (`:10`). Import date recognition is separate (`convertToDate` `app/ui/src/components/Import/helpers.jsx:6-19`).

**Recipe F: change the type or meaning of an existing key**

`json.Unmarshal` failure breaks `GetSettings`, and with it every `/api` call. Write a migration that rewrites the JSON in `settings2`, modelled on `migratePreviousExperience` (`internal/driver/data_overhaul.go:254-324`). Bump `schemaVersion` (`internal/driver/db_structure.go:4`) and call the migration from `validateDB` behind a version check, as `dataOverhaulMigration` is called for versions below 100 (`internal/driver/driver.go:49-56`). See `ARCHITECTURE_DATABASE.md`.

**Cross-check list (every settings change)**

- [ ] Both engines: the MySQL `settings` column is `TEXT` (`internal/driver/db_structure.go:10`). Keep blobs out of the document (use the attachments table, as the custom title does).
- [ ] `schemaVersion` (`internal/driver/db_structure.go:4`): bump only for DDL or data migrations, not for new JSON keys.
- [ ] Route under the `/api` group (Auth) in `app/routes.go`; `hash` stays blanked in `HandlerApiSettingsList`.
- [ ] New key: either copied in `HandlerApiUpdateUserProfile` or removed in `ProfileDownloadButton` (Recipe A step 7).
- [ ] Never call `UpdateSettings` with a partially filled `Settings`; always `GetSettings` first.
- [ ] Every `app.handleError(w, err)` is followed by `return` (`app/helpers.go:53-63`); mutations answer with `app.writeOkResponse`.
- [ ] UI invalidates `['settings']` (and `['auth-enabled']` for auth fields) after the mutation.
- [ ] Backend and UI defaults match (fresh DB stores zero values).
- [ ] `useSettings` consumers (36 files) still work if the new key is missing (older DB).
- [ ] Tests: extend `app/ui/src/hooks/useSettings.test.jsx` with awaited assertions; add Go tests for new handler logic; run `make test` and `cd app/ui && npm run test:run`.
- [ ] `CHANGELOG.md` `[Unreleased]` bullet (`- New:` / `- Update:` / `- Fix:`) and the same bullet in the README copy (an `## [Unreleased]` block under `# Changelog`, `README.md:68`); update the README Settings feature list (`README.md:351-359`) if user-visible.

## 13. AI Notes

### Mental Model

One JSON document in one DB row, written by six HTTP endpoints, each owning a slice. The general save replaces everything except the PDF blocks and the signature. The signature, airports, per-format PDF and layout-profile endpoints patch only their own fields onto a fresh `GetSettings`; the user-profile endpoint does the same for the 12 shareable fields, including both PDF blocks. The UI edits it from two pages (General, Fields & Layout), each with its own local copy, plus the PDF Export, Airports and flight record pages. Reads are cached in the browser for an hour under `['settings']`. On the server, only the global time format and the auth values are cached in memory.

### Gotchas

- The Save icons on the General and Previous Experience cards (`/settings`) and on the Standard Fields card (`/fields-and-layout`) are the same component and save **all** cards of their page at once, including the page's copy of `logbook_profile`. The Signature card (`PUT /signature`) and the Logbook Table Layout card (`PUT /profile`) have their own endpoints; each of those saves refetches `['settings']` and discards unsaved edits on the other cards of its page (§8).
- `logbook_profile` has three writers: the Logbook Table Layout card (`PUT /settings/profile`, column order), the flight record page (`PUT /settings/general`, layout and field visibility) and a profile upload (`PUT /settings/user-profile`, everything). The logbook table hides a column because it is missing from a non-empty `table_columns`, not because it is in `table_hidden_columns` (issues #19, #21).
- `/settings/profile` and `/settings/user-profile` are different: the first stores only `logbook_profile`, the second imports the shared profile file.
- The API keys table sits in the Settings page but is not part of the settings document; its changes are saved immediately, without the card's Save (`ARCHITECTURE_AUTH.md`).
- Custom fields store their `category` as the standard header's **display text** (predefined categories come from `fieldName()` in `app/ui/src/hooks/useCustomFields.jsx:29-42`). Renaming a header in `standard_fields_headers`, or toggling `enable_custom_names` when the custom and default names differ, drops those fields out of their logbook column group (`app/ui/src/components/Logbook/helpers.jsx:131`; `ARCHITECTURE_LOGBOOK.md` §11 #7).
- `time_fields_auto_format` exists twice: globally (UI tables, import log) and inside `export_a4`/`export_a5` (PDF only).
- `date_fields_format` also exists twice: globally (UI only; Go never reads it) and inside `export_a4`/`export_a5` (PDF date column, default `DD/MM/YYYY`).
- `app.formatTimeField` is used only by the import log. UI formatting is in `app/ui/src/util/helpers.jsx`, PDF formatting in `internal/pdfexport/pdfexport.go`.
- `checkSettingsTable` runs only when the schema version changes. `CheckDefaultValues` runs at startup and after DB upload; neither path refreshes `app.timeFieldsAutoFormat` after an upload (issue #5).
- PDF column layout lives in `export_aX.table_profile`; the legacy `export_aX.columns` widths are only a migration source (issue #18). An empty `table_profile.table_columns` re-triggers that migration at every start (issue #20).
- `penColor` lives only in local UI state. It is sent with saves but ignored by Go (no struct field).

### File Quick Reference

| Need | File |
|---|---|
| Endpoints | `app/handlers_settings.go`, routes `app/routes.go:92-102` |
| Persistence / hashing | `internal/models/settings.go` |
| Defaults / startup backfill | `internal/models/models_defaults.go` |
| JSON contract | `internal/models/structs.go:140-296` |
| Server time formatting | `app/helpers.go:115-140` |
| Pages + local state | `app/ui/src/components/Settings/Settings.jsx`, `app/ui/src/components/Settings/FieldsAndLayout.jsx` |
| Profile download / upload | `app/ui/src/components/Settings/GeneralSettings/ProfileControl/ProfileDownloadButton.jsx`, `app/ui/src/components/Settings/GeneralSettings/ProfileControl/ProfileUploadButton.jsx` |
| Logbook table layout | `app/ui/src/components/Settings/LogbookLayout/LogbookLayout.jsx` |
| Read hook | `app/ui/src/hooks/useSettings.jsx` |
| HTTP client | `app/ui/src/util/http/settings.jsx` |
| UI time/date formatting | `app/ui/src/util/helpers.jsx:4-47`, `app/ui/src/components/UIElements/DatePicker.jsx` |

> **AI Usage Instructions**
> - Always read this file before modifying this system
> - Do not refactor without impact analysis
> - Ask if information is missing
