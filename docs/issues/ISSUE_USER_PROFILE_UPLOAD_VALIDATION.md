---
status: review
priority: medium
created: 2026-12-24
version: 5.1.0
systems: [SETTINGS, PDF_EXPORT]
---

# ISSUE: Uploading an incomplete user profile resets settings and can break the PDF export

## 1. Problem Description

The user profile upload (Settings → General → Profile actions) accepts any JSON object. Settings missing from the file are not kept: they are overwritten with empty values. If the PDF export blocks are missing, the next PDF export fails until the app is restarted or valid export settings are saved.

A file downloaded from the same version contains all keys and works. The problem appears with a file that was edited by hand, produced by another version, or is not a profile at all. The previous settings cannot be restored without a backup.

## 2. Current Behavior

| Step | Location (path:line) | What happens |
|---|---|---|
| 1 | `app/ui/src/components/Settings/GeneralSettings/ProfileControl/ProfileUploadButton.jsx:10-26` | The file is only checked for valid JSON and passed to `updateUserProfile` |
| 2 | `app/ui/src/util/http/settings.jsx:28-37` | `settings.licenses_expiration.warning_period` is read without a check. A file without `licenses_expiration` stops here with a technical `TypeError` message |
| 3 | `app/handlers_settings.go:207-212` | The body is decoded into an empty `models.Settings`; missing keys become zero values |
| 4 | `app/handlers_settings.go:214-225` | Twelve fields are copied over the stored settings, whether or not they were present in the file |
| 5 | `internal/pdfexport/pdfexport.go:397-398` | With `fill = 0` the export divides by zero (`rowCounter % Fill`) and the handler panics, so the download fails |

At the next start `CheckDefaultValues` replaces a block with `logbook_rows = 0` by the defaults (`internal/models/models_defaults.go:227-244`). The export then works again, but the pilot's own PDF layout is lost.

Fields copied by the handler: `signature_text`, `export_a4`, `export_a5`, `logbook_pagination`, `logbook_totals_view`, `time_fields_auto_format`, `date_fields_format`, `enable_custom_names`, `standard_fields_headers`, `licenses_expiration`, `logbook_profile`, `self_pic_label`.

## 3. Expected Behavior

- Only settings that are present in the file are changed; all others keep their stored values.
- A file without any known profile setting, or with unusable PDF values, is rejected with a clear message, and nothing is stored.

## 4. Reproduction Conditions

- App version: 5.1.0. DB engine and browser are not relevant.
- Steps (on a copy of the database):
  1. Customize the PDF export settings and download the profile.
  2. Remove `export_a4` from the JSON file and upload it. The upload reports success.
  3. Export the logbook as A4 PDF: the request fails.
  4. Restart the app: the export works, but with default settings.
- Reproduced: no. Confirmed by reading the code.

## 5. Affected Systems

- `docs/architecture/ARCHITECTURE_SETTINGS.md`: `PUT /api/settings/user-profile` and the Profile actions menu.
- `docs/architecture/ARCHITECTURE_PDF_EXPORT.md`: consumer of `export_a4` and `export_a5`.

## 6. Dependency Map

- `HandlerApiUpdateUserProfile` (`app/handlers_settings.go:200-236`, route `app/routes.go:101`) is called only by the profile upload.
- The copied settings are used by the PDF export, the logbook table, the flight record form, the licensing warnings and all time and date formatting.

## 7. Root Cause Hypothesis

| # | Hypothesis | Evidence (`path:line`) | Status | What would confirm or refute it |
|---|---|---|---|---|
| H1 | Decoding into a zero-valued struct makes "missing" and "empty" indistinguishable, and all fields are copied regardless | `app/handlers_settings.go:207-225` | Confirmed | — |
| H2 | No layer checks the PDF values that the export depends on | `app/handlers_settings.go:215-216`, `internal/pdfexport/pdfexport.go:397-398` | Confirmed | — |

## 8. Risks

- Decoding the file directly over the current settings would merge maps, for example `logbook_profile.fields_visibility`, so entries missing from the file would survive. A setting that is present should be replaced as a whole.
- Fields outside the shareable set (owner data, credentials, signature image, previous experience) must stay ignored even if the file contains them.
- Stricter checks must still accept files downloaded from 5.0.0 and later.

## 9. Assumptions

- A JSON `null` value means "not present".
- Open question: should an invalid PDF block reject the whole file, or only be skipped with a warning? This document assumes rejection.

## 10. Proposed Investigation / Fix Steps

1. Decode the body into `map[string]json.RawMessage` and apply each of the twelve known keys only when it is present and not `null`, always into a fresh value.
2. Return `400` with a readable message when the body is not a JSON object, contains no known key, or has an export block with `logbook_rows` or `fill` below 1.
3. In `updateUserProfile`, normalize `warning_period` only when `licenses_expiration` exists.
4. Add Go tests with the temporary SQLite fixture from `app/handlers_auth_test.go`: full file, missing keys, unknown file, invalid export block, protected fields ignored.

The export itself does not protect against `fill = 0` from other sources. This is a separate, already documented weakness and is not part of this issue.

Complexity: low. Risk: low.

**Draft CHANGELOG line** (under `## [Unreleased]` in `CHANGELOG.md` and its copy in `README.md`): `- Fix: Uploading an incomplete user profile no longer resets other settings or breaks the PDF export.`

| Pkg | Goal | New files | Modified files | Depends | Validation |
|---|---|---|---|---|---|
| P1 | Apply only present keys and validate them | `app/handlers_settings_test.go` | `app/handlers_settings.go` | — | `go vet ./...`, `make test` |
| P2 | Tolerate a missing `licenses_expiration` | — | `app/ui/src/util/http/settings.jsx` | — | `npm run lint`, manual upload of a partial file |
| P3 | Changelog | — | `CHANGELOG.md`, `README.md` | P1, P2 | both `[Unreleased]` blocks identical |

## 11. Result

Fixed on 2026-12-24 in PR #622. There is no separate task file.

**Changes**

- Only the twelve shareable settings that are present in the file and not `null` are applied. Each one is replaced as a whole.
- The whole file is checked before anything is stored. The server answers `400` with a readable message if the file is not a JSON object, has no known setting, has a value of the wrong type, or has a PDF block with `logbook_rows` or `fill` below 1.
- Owner data, credentials, signature image and previous experience stay ignored.
- The UI no longer fails on a file without `licenses_expiration`.

**Files**

- `app/handlers_settings.go`
- `app/handlers_settings_test.go`
- `app/ui/src/util/http/settings.jsx`

**Verification**

- New `app/handlers_settings_test.go`: full file, partial files, rejected files, protected settings
- Smoke test with the built binary: rejected files return 400, and a partial file changes only its own setting
- Not verified: Manual upload in a browser

**Changelog**

- `- Fix: Uploading an incomplete user profile no longer resets other settings or breaks the PDF export.`
