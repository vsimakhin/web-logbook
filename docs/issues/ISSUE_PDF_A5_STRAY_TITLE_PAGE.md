---
status: review
priority: low
created: 2026-12-24
version: 5.1.0
systems: [PDF_EXPORT]
---

# ISSUE: The A5 PDF export can end with an unnecessary title page

## 1. Problem Description

The "page breaks" setting starts a new logbook, with its own title page, after given page numbers. In the A5 export, if the last page of the logbook has exactly such a number, one more title page is printed at the very end, although no records follow it.

The records and totals are correct. The extra page is wasted paper and looks like the beginning of an empty logbook. Only pilots who use page breaks with the A5 format are affected, and only for certain numbers of records.

## 2. Current Behavior

| Step | Location (path:line) | What happens |
|---|---|---|
| 1 | `internal/pdfexport/pdfexport.go:172` | The setting `page_breaks` is split into a list of page numbers |
| 2 | `internal/pdfexport/pdfexport_a5.go:68-98` | Records are collected into spreads (page A and page B). Every spread, including the last one, is finished by `closeSpread` |
| 3 | `internal/pdfexport/pdfexport_a5.go:47` | `closeSpread` always calls `checkPageBreaks` |
| 4 | `internal/pdfexport/pdfexport.go:641-651` | If the page counter equals the next configured break, a title page is printed at once, without knowing whether more records follow |

This happens both when the last spread is full (`pdfexport_a5.go:89-92`) and when it is padded with empty rows (`pdfexport_a5.go:96-98`).

## 3. Expected Behavior

A title page is printed only when at least one more record follows. Without further records the document ends with page B of the last spread.

## 4. Reproduction Conditions

- App version: 5.1.0, format A5. DB engine and browser are not relevant.
- Steps:
  1. Export the logbook as A5 and note the number printed on the last page.
  2. Enter this number as the page break in the A5 export settings and save.
  3. Export again: the document ends with an additional title page.
- Reproduced: no. Confirmed by reading the control flow.

## 5. Affected Systems

- `docs/architecture/ARCHITECTURE_PDF_EXPORT.md`: A5 page flow and page breaks.

## 6. Dependency Map

- `checkPageBreaks` is shared by both formats: `closeSpread` for A5 and `closeA4Page` for A4 (`internal/pdfexport/pdfexport_a4.go:37`).
- It also resets the page counter to 0, which `closeSpread` then increments, so the call and the increment belong together (`internal/pdfexport/pdfexport_a5.go:47-48`).
- Forced new pages (`new_pdf_page`) use `closeSpread` too (`internal/pdfexport/pdfexport_a5.go:74-78`). There a record always follows, so a title page is correct.

## 7. Root Cause Hypothesis

| # | Hypothesis | Evidence (`path:line`) | Status | What would confirm or refute it |
|---|---|---|---|---|
| H1 | The page-break check runs when a spread is closed, not when the next one is opened | `internal/pdfexport/pdfexport_a5.go:47`, `:76`, `:90`, `:97` | Confirmed | A test that counts the pages of an export whose last page number is a configured break |

## 8. Risks

- Page numbers and carried-over totals must not change for exports with several logbooks.
- The A4 export has a related flaw: a completely full last page is followed by an empty page. It has a different cause and is not covered here.

## 9. Assumptions

- A page break on the last page has no meaning until more flights are added, so ignoring it is correct.

## 10. Proposed Investigation / Fix Steps

1. Move the two lines "check page breaks" and "increment the page counter" out of `closeSpread`.
2. Run them in `ExportA5` when a new spread is opened and an earlier one exists, before `AddPage`.
3. Add table-driven tests to `internal/pdfexport/layout_test.go` that count pages:
   - break on the last page, full last spread: no title page at the end;
   - break on the last page, partly filled last spread: no title page at the end;
   - break in the middle: exactly one additional title page, numbering starts again at 1;
   - break together with `new_pdf_page`: unchanged.

Complexity: low. Risk: low.

**Draft CHANGELOG line** (under `## [Unreleased]` in `CHANGELOG.md` and its copy in `README.md`): `- Fix: The A5 PDF export no longer ends with an empty title page when the last page matches a page break.`

| Pkg | Goal | New files | Modified files | Depends | Validation |
|---|---|---|---|---|---|
| P1 | Check page breaks when a spread is opened | — | `internal/pdfexport/pdfexport_a5.go`, `internal/pdfexport/layout_test.go` | — | `go vet ./...`, `make test`, visual check of an exported file |
| P2 | Changelog | — | `CHANGELOG.md`, `README.md` | P1 | both `[Unreleased]` blocks identical |

## 11. Result

Fixed on 2026-12-24 in PR #624. There is no separate task file.

**Changes**

- The page break is checked when the next spread is opened, not when the current one is closed. A title page is printed only if another record follows.
- Page numbers, totals, forced new pages and the A4 export are unchanged.

**Files**

- `internal/pdfexport/pdfexport_a5.go`
- `internal/pdfexport/layout_test.go`

**Verification**

- New table test with 11 cases. It reads the exported PDF and compares the whole sequence of title pages and page numbers
- Not verified: Visual check of an exported file

**Changelog**

- `- Fix: The A5 PDF export no longer ends with an unnecessary title page when the last page matches a page break.`
