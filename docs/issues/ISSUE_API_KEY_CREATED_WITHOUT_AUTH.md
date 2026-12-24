---
status: review
priority: medium
created: 2026-12-24
version: 5.1.0
systems: [AUTH, SETTINGS]
---

# ISSUE: API keys created while authentication is off stay valid after it is enabled

## 1. Problem Description

Authentication is off by default, and the whole API is then open to everyone who can reach the server. This is known behaviour. Since 5.1.0 it includes creating API keys. A key created in this phase has no expiry and keeps working after the pilot enables authentication.

A pilot who turns authentication on expects that from then on only people with the password have access. A key created earlier by someone else on the same network still opens the logbook. It is visible in the key list, but nothing points the pilot to it.

The impact is limited: the instance was already open when the key was created, and API keys cannot reach settings, database files, key management or logout.

## 2. Current Behavior

| Step | Location (path:line) | What happens |
|---|---|---|
| 1 | `app/handlers_auth.go:117-127` | With authentication off, `Auth` passes every request through |
| 2 | `app/routes.go:33-37` | The key management routes sit in the same group, so they are open as well |
| 3 | `app/handlers_api_keys.go:29-85` | `HandlerApiAPIKeyNew` creates the key without checking whether authentication is enabled |
| 4 | `internal/models/settings.go:31-68` | Enabling authentication stores the settings and clears the auth cache, but does not look at existing keys |
| 5 | `app/handlers_auth.go:141-164` | The key is accepted like any other |

The UI allows this too: `APIKeysSection` only shows the note "Authentication is currently disabled. Enable authentication above to enforce API keys." (`app/ui/src/components/Settings/GeneralSettings/APIKeys/APIKeysSection.jsx:84-88`).

## 3. Expected Behavior

Enabling authentication closes all access that was not granted by the authenticated pilot. A key can be created only while authentication is on.

## 4. Reproduction Conditions

- App version: 5.1.0, authentication off (the default). DB engine and browser are not relevant.
- Steps:
  1. Send `POST /api/auth/api-keys` with the body `{"name": "test"}` and no `Authorization` header. The response contains a key.
  2. Enable authentication in Settings and sign in.
  3. Request `/api/logbook/data` with `Authorization: Bearer <key>`: the logbook is returned.
- Reproduced: no. Confirmed by reading the code.

## 5. Affected Systems

- `docs/architecture/ARCHITECTURE_AUTH.md`: API keys and the `Auth` middleware.
- `docs/architecture/ARCHITECTURE_SETTINGS.md`: the API Keys section on the General settings page.

## 6. Dependency Map

- `HandlerApiAPIKeyNew` is called by `CreateAPIKeyModal` and can be called by any HTTP client.
- `VerifyAPIKey` (`internal/models/api_keys.go:82-108`) is the only place where a key is checked.
- `README.md` documents key creation under Settings → Authentication → API Keys.

## 7. Root Cause Hypothesis

| # | Hypothesis | Evidence (`path:line`) | Status | What would confirm or refute it |
|---|---|---|---|---|
| H1 | Key creation relies on `Auth` alone, which does nothing while authentication is off | `app/handlers_auth.go:123-127`, `app/handlers_api_keys.go:29-85` | Confirmed | — |
| H2 | A website opened in the pilot's browser could create such a key, because CORS allows every origin | `app/routes.go:16-22` | Suspected | A cross-origin request from a test page to a local instance with authentication off |

## 8. Risks

- Some pilots may create keys first and enable authentication afterwards. With the proposed change they have to do it in the opposite order, so the message must say so.
- Keys that already exist keep working. Deleting them automatically would break integrations that were set up on purpose.

## 9. Assumptions

- With authentication off, API keys have no function, so refusing to create them removes nothing useful.
- Open question: should enabling authentication also warn about keys that already exist?

## 10. Proposed Investigation / Fix Steps

1. In `HandlerApiAPIKeyNew`, check `IsAuthEnabled` first and answer `403` with "Enable authentication before creating API keys" when it is off. Handle an error from the check before continuing.
2. Disable the "New API Key" button while authentication is off, and extend the existing note accordingly. The button should follow the saved state, not the unsaved switch on the page.
3. Mention in the release notes that keys created earlier should be reviewed.
4. Add Go tests: creation is refused with authentication off, works with it on, and listing and revoking stay possible in both states.

Alternative: revoke all keys when authentication changes from off to on. It also covers existing keys, but silently breaks integrations, so it is not recommended.

Complexity: low. Risk: low; it changes behaviour for clients that create keys without authentication.

**Draft CHANGELOG line** (under `## [Unreleased]` in `CHANGELOG.md` and its copy in `README.md`): `- Fix: API keys can only be created while authentication is enabled.`

| Pkg | Goal | New files | Modified files | Depends | Validation |
|---|---|---|---|---|---|
| P1 | Refuse creation without authentication | — | `app/handlers_api_keys.go`, `app/handlers_auth_test.go` | — | `go vet ./...`, `make test` |
| P2 | Reflect the rule in the UI | — | `app/ui/src/components/Settings/GeneralSettings/APIKeys/APIKeysSection.jsx`, `app/ui/src/components/Settings/GeneralSettings/APIKeys/NewAPIKeyButton.jsx` | P1 | `npm run lint`, manual check with the switch on and off |
| P3 | Changelog and API section | — | `CHANGELOG.md`, `README.md` | P1 | both `[Unreleased]` blocks identical |

## 11. Result

Fixed on 2026-12-24 in PR #623. There is no separate task file.

**Changes**

- `POST /api/auth/api-keys` answers `403` with "Enable authentication before creating API keys" while authentication is off.
- The "New API Key" button follows the saved setting, not the unsaved switch, and the note explains what to do.
- Listing and revoking keys work in both states.

**Files**

- `app/handlers_api_keys.go`
- `app/handlers_auth_test.go`
- `app/ui/src/components/Settings/GeneralSettings/APIKeys/APIKeysSection.jsx`
- `app/ui/src/components/Settings/GeneralSettings/APIKeys/APIKeysSection.test.jsx`
- `app/ui/src/components/Settings/GeneralSettings/APIKeys/NewAPIKeyButton.jsx`
- `app/ui/src/components/Settings/GeneralSettings/AuthSettings.jsx`

**Verification**

- New Go tests: create, list and revoke with authentication on and off, and an error during the check
- New UI test for the button and the note
- Smoke test with the built binary: `403` on a fresh database
- Not verified: Manual check in a browser

**Changelog**

- `- Fix: API keys can only be created while authentication is enabled. Please review the keys that were created earlier.`
