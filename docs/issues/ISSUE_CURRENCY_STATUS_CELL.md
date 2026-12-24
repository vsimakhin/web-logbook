---
status: review
priority: medium
created: 2026-12-24
version: 5.1.0
systems: [CURRENCY_LICENSING]
---

# ISSUE: The Currency page crashes with an empty logbook and shows wrong sub-metric targets

## 1. Problem Description

Two display errors in the Currency table:

1. **Crash:** if at least one currency rule exists and the logbook is empty, the Status cell throws an error while rendering, so the page cannot be displayed. This affects a new user who sets up rules before entering flights.
2. **Wrong target:** for a rule with a time-based sub-metric, the tooltip of the Status bar shows a target that is 60 times too high. "3 hours" is shown as `180:00`. The Metric column has the opposite error and shows the same target as `00:03`.

The evaluation itself is correct: percentage, colour, check mark and expiry date are not affected.

## 2. Current Behavior

**Crash with an empty logbook**

| Step | Location (path:line) | What happens |
|---|---|---|
| 1 | `app/ui/src/hooks/queries/useLogbookQuery.js` | An empty logbook arrives as `null` and is turned into `[]` |
| 2 | `app/ui/src/components/Currency/CurrencyTable.jsx:176-186` | `[]` passes the `!logbookData` check, so a result is stored for every rule |
| 3 | `app/ui/src/components/Currency/helpers.jsx:126` | `evaluateCurrency` returns `null` for an empty list, so the stored entry is `{ status: null, expiry }` |
| 4 | `app/ui/src/components/Currency/CurrencyTable.jsx:103` | The `??` fallback covers only a missing entry, not an entry whose `status` is `null` |
| 5 | `app/ui/src/components/Currency/CurrencyTable.jsx:105` | `status.current` throws a `TypeError` |

**Wrong sub-metric target**

| Step | Location (path:line) | What happens |
|---|---|---|
| 1 | `app/ui/src/components/Currency/helpers.jsx:151-158` | `evaluateCurrency` converts the sub-metric target from hours to minutes and returns it as `target_value` |
| 2 | `app/ui/src/components/Currency/CurrencyTable.jsx:120-123` | The tooltip multiplies the converted value by 60 again |
| 3 | `app/ui/src/components/Currency/CurrencyTable.jsx:52` | The Metric column formats the stored hours as if they were minutes, without any conversion |

## 3. Expected Behavior

- With an empty logbook the page opens and every rule shows 0 and "not met".
- A sub-metric target of 3 hours is shown as 3 hours in the Metric column and in the tooltip, in the time format selected by the pilot.

## 4. Reproduction Conditions

- App version: 5.1.0. DB engine and authentication are not relevant.
- Crash: use an empty logbook, create any currency rule and open the Currency page.
- Wrong target: create a rule with metric Total ≥ 10 and a sub-metric PIC ≥ 3. Compare the Metric column (`00:03`) with the tooltip of the Status bar (`180:00`).
- Reproduced: no. Confirmed by reading the code.

## 5. Affected Systems

- `docs/architecture/ARCHITECTURE_CURRENCY_LICENSING.md`: currency evaluation and the Currency table.

## 6. Dependency Map

- `evaluateCurrency` and `isTimeMetric` are defined in `app/ui/src/components/Currency/helpers.jsx` and used by `CurrencyTable`.
- `ExpireCell` reads the same results and already handles a missing `status` (`app/ui/src/components/Currency/CurrencyTable.jsx:64-71`).
- `app/ui/src/components/Currency/helpers.test.jsx` covers the evaluation, but no test renders the cells.

## 7. Root Cause Hypothesis

| # | Hypothesis | Evidence (`path:line`) | Status | What would confirm or refute it |
|---|---|---|---|---|
| H1 | The fallback does not cover `status: null` | `CurrencyTable.jsx:103`, `helpers.jsx:126` | Confirmed | — |
| H2 | It is unclear whether a sub-metric target is in hours or minutes: the stored value is in hours, the evaluated one in minutes, and both use the name `target_value` | `helpers.jsx:151-158`, `CurrencyTable.jsx:52`, `:120` | Confirmed | — |

## 8. Risks

- Low. Only the display changes; stored rules and the evaluation stay as they are.
- `evaluateCurrency` has tests that define its return values, so its contract should stay unchanged or be updated together with them.

## 9. Assumptions

- An empty logbook should look the same as a logbook without qualifying flights.

## 10. Proposed Investigation / Fix Steps

1. In `StatusCell`, use `currencyResults.get(row.uuid)?.status ?? EMPTY_STATUS`.
2. In the tooltip, format `sub.target_value` directly, because it is already in minutes.
3. In `MetricCell`, convert the stored target with `isTimeMetric` before formatting, and pass the selected time format.
4. Add Vitest cases that render both cells: empty logbook, time-based sub-metric, landing-based sub-metric.

Complexity: low. Risk: low.

**Draft CHANGELOG line** (under `## [Unreleased]` in `CHANGELOG.md` and its copy in `README.md`): `- Fix: The Currency page opens with an empty logbook and shows correct time targets for sub-metrics.`

| Pkg | Goal | New files | Modified files | Depends | Validation |
|---|---|---|---|---|---|
| P1 | Correct both cells | `app/ui/src/components/Currency/CurrencyTable.test.jsx` | `app/ui/src/components/Currency/CurrencyTable.jsx` | — | `npm run test:run`, `npm run lint`, manual check of the steps in §4 |
| P2 | Changelog | — | `CHANGELOG.md`, `README.md` | P1 | both `[Unreleased]` blocks identical |

## 11. Result

Fixed on 2026-12-24 in PR #621. There is no separate task file.

**Changes**

- `evaluateCurrency` evaluates an empty logbook like a logbook without qualifying flights, so the tooltip, the colour and the check mark agree.
- Sub-metric targets are converted exactly once, and the Metric column uses the selected time format.
- Zero times on this page are shown as `00:00` instead of nothing.

**Files**

- `app/ui/src/components/Currency/CurrencyTable.jsx`
- `app/ui/src/components/Currency/CurrencyTable.test.jsx`
- `app/ui/src/components/Currency/helpers.jsx`
- `app/ui/src/components/Currency/helpers.test.jsx`

**Verification**

- New component tests that render the real table cells, and new cases for the helpers
- Not verified: Manual check in a browser

**Changelog**

- `- Fix: The Currency page opens with an empty logbook and shows correct time targets for sub-metrics.`
- `- Fix: The Currency page no longer crashes for landing rules with a target of 0.`
