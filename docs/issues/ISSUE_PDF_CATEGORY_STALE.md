---
status: review
priority: low
created: 2026-12-24
version: 5.1.0
systems: [LOGBOOK, PDF_EXPORT]
---

# ISSUE: A custom field keeps its old PDF category after moving to a standard category

## 1. Problem Description

A custom field in a user-defined category can have a separate "PDF Category", which is used as the column group in the PDF export. For standard categories the input is disabled, and its tooltip says "Disabled if the category is a default category".

If the pilot moves such a field to a standard category, for example from "Water Operations" to "Landings", the old PDF category is kept and still used. The PDF shows the column under the old group instead of under "Landings". The pilot cannot correct this directly, because the input is now disabled.

Only the grouping in the PDF and in its layout editor is wrong. Values and totals are correct, and the logbook table is not affected.

## 2. Current Behavior

| Step | Location (path:line) | What happens |
|---|---|---|
| 1 | `app/ui/src/components/Settings/CustomFields/CustomFieldModal.jsx:87-99` | Changing the category updates only `category`; `pdf_category` keeps its value |
| 2 | `app/ui/src/components/Settings/CustomFields/CustomFieldModal.jsx:149-156` | The PDF Category input becomes disabled but still displays the old text |
| 3 | `internal/models/custom_fields.go:62-75` | Saving stores both values |
| 4 | `internal/pdfexport/layout.go:314-318` | The export uses `pdf_category` whenever it is not empty |
| 5 | `app/ui/src/components/PdfExport/PDFPageLayout.jsx:62-91` | The layout editor applies the same rule and lists the field under the old group |

## 3. Expected Behavior

A field in a standard category is grouped under that category in the PDF export and in the layout editor. A PDF category applies only while its input is available.

## 4. Reproduction Conditions

- App version: 5.1.0. DB engine and browser are not relevant.
- Steps:
  1. Create a custom field with the category "Water Operations" and the PDF category "WATER OPS", and add its column to the PDF layout.
  2. Edit the field, change the category to "Landings" and save.
  3. Export the PDF: the column is still under "WATER OPS".
- Workaround: switch the field back to a user-defined category, clear the PDF category, then select the standard category and save.
- Reproduced: no. Confirmed by reading the code.

## 5. Affected Systems

- `docs/architecture/ARCHITECTURE_LOGBOOK.md`: custom-field management.
- `docs/architecture/ARCHITECTURE_PDF_EXPORT.md`: column groups.

## 6. Dependency Map

- The standard categories come from `useCustomFields` (`app/ui/src/hooks/useCustomFields.jsx:29-42`): "Custom" plus the names of the standard column groups, which the pilot can rename in Settings.
- The Go exporter knows the built-in names and the PDF headers (`matchStandardCategory`, `internal/pdfexport/layout.go:131-175`), but not the renamed logbook headers.

## 7. Root Cause Hypothesis

| # | Hypothesis | Evidence (`path:line`) | Status | What would confirm or refute it |
|---|---|---|---|---|
| H1 | The value is not cleared when its input becomes disabled, and the export does not check the category | `CustomFieldModal.jsx:87-99`, `internal/pdfexport/layout.go:314-318` | Confirmed | — |

## 8. Risks

- Fields already saved in this state keep the old value until they are saved again, unless the export handles them as well.
- Clearing the value immediately while the pilot is still choosing a category would lose the text if they change their mind. Clearing it on Save avoids this.
- A rule in the Go exporter can miss renamed standard categories, because it does not receive the renamed logbook headers.

## 9. Assumptions

- A PDF category on a field in a standard category is never intended, as the tooltip states.
- Open question: is it enough to correct existing fields on their next save, or should the export ignore the old value too? This document proposes the first, simpler option.

## 10. Proposed Investigation / Fix Steps

1. In `CustomFieldModal`, derive one flag from the category: "PDF category not applicable".
2. While it is set, show the input empty and send an empty `pdf_category` on Save. The typed text stays in the form state, so switching back before saving restores it.
3. Opening and saving an affected field then repairs it. Mention this in the release notes.
4. Extract the rule into a small pure helper and cover it with Vitest: user-defined category, standard category, renamed standard category, "Custom".

Complexity: low. Risk: low.

**Draft CHANGELOG line** (under `## [Unreleased]` in `CHANGELOG.md` and its copy in `README.md`): `- Fix: The PDF category of a custom field is cleared when the field moves to a standard category.`

| Pkg | Goal | New files | Modified files | Depends | Validation |
|---|---|---|---|---|---|
| P1 | Clear the value when it does not apply | `app/ui/src/components/Settings/CustomFields/helpers.jsx`, `app/ui/src/components/Settings/CustomFields/helpers.test.jsx` | `app/ui/src/components/Settings/CustomFields/CustomFieldModal.jsx` | — | `npm run test:run`, `npm run lint`, manual check of the steps in §4 |
| P2 | Changelog | — | `CHANGELOG.md`, `README.md` | P1 | both `[Unreleased]` blocks identical |

## 11. Result

Fixed on 2026-12-24 in PR #625. There is no separate task file.

**Changes**

- While the category is a standard one, the PDF category is shown empty and saved as empty. The typed text comes back if the category is switched back before saving.
- The PDF export now knows renamed standard categories, for example "Landings" renamed to "LDG", and groups such fields as the layout editor does. Without this, clearing the PDF category would have moved them into a separate group.

**Files**

- `app/ui/src/components/Settings/CustomFields/CustomFieldModal.jsx`
- `app/ui/src/components/Settings/CustomFields/helpers.jsx`
- `app/ui/src/components/Settings/CustomFields/helpers.test.jsx`
- `internal/pdfexport/layout.go`
- `internal/pdfexport/pdfexport.go`
- `internal/pdfexport/category_test.go`
- `app/handlers_export.go`

**Verification**

- New Vitest cases for the category rule
- New Go tests for renamed, padded and user-defined categories
- Not verified: Manual check in a browser with a real PDF

**Changelog**

- `- Fix: The PDF category of a custom field is cleared when the field moves to a standard category. To correct an existing field, open it and save it again.`
- `- Fix: Custom fields in a renamed standard category are grouped under that category in the PDF export.`
