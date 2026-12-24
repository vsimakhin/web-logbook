package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vsimakhin/web-logbook/internal/driver"
	"github.com/vsimakhin/web-logbook/internal/models"
)

func newTestAppWithAuth(t *testing.T) *application {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "test.sql")
	db, err := driver.OpenDB("sqlite", dbPath)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	app := &application{
		db:         models.DBModel{DB: db},
		infoLog:    log.New(io.Discard, "", 0),
		errorLog:   log.New(io.Discard, "", 0),
		warningLog: log.New(io.Discard, "", 0),
	}

	settings, err := app.db.GetSettings()
	require.NoError(t, err)
	settings.AuthEnabled = true
	settings.Login = "pilot"
	settings.Password = "secret-password"
	settings.SecretKey = "test-secret-key"
	require.NoError(t, app.db.UpdateSettings(settings))

	return app
}

func TestIsAPIKeyRestrictedPath(t *testing.T) {
	cases := []struct {
		path       string
		restricted bool
	}{
		{"/api/settings/list", true},
		{"/api/settings/general", true},
		{"/api/db/download-db", true},
		{"/api/db/upload-db", true},
		{"/api/auth/api-keys", true},
		{"/api/auth/api-keys/123", true},
		{"/api/logout", true},
		{"/api/logbook/data", false},
		{"/api/logbook/new", false},
		{"/api/aircraft/list", false},
		{"/api/auth-enabled", false},
	}

	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			assert.Equal(t, tc.restricted, isAPIKeyRestrictedPath(tc.path))
		})
	}
}

func TestAuthMiddlewareWithAPIKeys(t *testing.T) {
	app := newTestAppWithAuth(t)

	// Create a read-write API key and a read-only API key
	rwRaw, rwPrefix, rwHash, err := models.GenerateAPIKey()
	require.NoError(t, err)
	require.NoError(t, app.db.InsertAPIKey(models.APIKey{
		UUID:      "rw-uuid",
		Name:      "AirTrail",
		KeyPrefix: rwPrefix,
		Scope:     models.APIKeyScopeReadWrite,
		CreatedAt: "2026-12-23 12:00:00",
	}, rwHash))

	roRaw, roPrefix, roHash, err := models.GenerateAPIKey()
	require.NoError(t, err)
	require.NoError(t, app.db.InsertAPIKey(models.APIKey{
		UUID:      "ro-uuid",
		Name:      "Stats Reader",
		KeyPrefix: roPrefix,
		Scope:     models.APIKeyScopeReadOnly,
		CreatedAt: "2026-12-23 12:00:00",
	}, roHash))

	okHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	protected := app.Auth(okHandler)

	cases := []struct {
		name   string
		method string
		path   string
		auth   string
		status int
	}{
		{"missing header", http.MethodGet, "/api/logbook/data", "", http.StatusUnauthorized},
		{"short header no panic", http.MethodGet, "/api/logbook/data", "Bad", http.StatusUnauthorized},
		{"unknown api key", http.MethodGet, "/api/logbook/data", "Bearer wlb_invalidkey", http.StatusUnauthorized},
		{"rw key GET logbook", http.MethodGet, "/api/logbook/data", "Bearer " + rwRaw, http.StatusOK},
		{"rw key POST logbook", http.MethodPost, "/api/logbook/new", "Bearer " + rwRaw, http.StatusOK},
		{"rw key blocked on settings", http.MethodGet, "/api/settings/list", "Bearer " + rwRaw, http.StatusForbidden},
		{"rw key blocked on db download", http.MethodGet, "/api/db/download-db", "Bearer " + rwRaw, http.StatusForbidden},
		{"rw key blocked on api-keys", http.MethodGet, "/api/auth/api-keys", "Bearer " + rwRaw, http.StatusForbidden},
		{"rw key blocked on logout", http.MethodPost, "/api/logout", "Bearer " + rwRaw, http.StatusForbidden},
		{"ro key GET logbook", http.MethodGet, "/api/logbook/data", "Bearer " + roRaw, http.StatusOK},
		{"ro key POST logbook blocked", http.MethodPost, "/api/logbook/new", "Bearer " + roRaw, http.StatusForbidden},
		{"ro key POST night blocked", http.MethodPost, "/api/logbook/night", "Bearer " + roRaw, http.StatusForbidden},
		{"ro key PUT logbook blocked", http.MethodPut, "/api/logbook/123", "Bearer " + roRaw, http.StatusForbidden},
		{"ro key DELETE logbook blocked", http.MethodDelete, "/api/logbook/123", "Bearer " + roRaw, http.StatusForbidden},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			if tc.auth != "" {
				req.Header.Set("Authorization", tc.auth)
			}
			rr := httptest.NewRecorder()
			protected.ServeHTTP(rr, req)
			assert.Equal(t, tc.status, rr.Code)
		})
	}

	// Revoking the key must take effect immediately
	require.NoError(t, app.db.DeleteAPIKey("rw-uuid"))
	req := httptest.NewRequest(http.MethodGet, "/api/logbook/data", nil)
	req.Header.Set("Authorization", "Bearer "+rwRaw)
	rr := httptest.NewRecorder()
	protected.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusUnauthorized, rr.Code)
}

func TestAPIKeyHandlersWithJWT(t *testing.T) {
	app := newTestAppWithAuth(t)
	router := app.routes()

	jwtToken, err := app.createToken("pilot")
	require.NoError(t, err)
	require.NoError(t, app.db.AddToken(jwtToken, "pilot"))

	// Create key
	body := bytes.NewBufferString(`{"name":"Crew App","scope":"read_only"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/api-keys", body)
	req.Header.Set("Authorization", "Bearer "+jwtToken)
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	require.Equal(t, http.StatusOK, rr.Code)

	var createResp models.JSONResponse
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &createResp))
	assert.True(t, createResp.OK)
	assert.NotEmpty(t, createResp.Data)

	// List keys
	req = httptest.NewRequest(http.MethodGet, "/api/auth/api-keys", nil)
	req.Header.Set("Authorization", "Bearer "+jwtToken)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	require.Equal(t, http.StatusOK, rr.Code)

	var keys []models.APIKey
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &keys))
	require.Len(t, keys, 1)
	assert.Equal(t, "Crew App", keys[0].Name)
	assert.Equal(t, models.APIKeyScopeReadOnly, keys[0].Scope)

	// Revoke key
	req = httptest.NewRequest(http.MethodDelete, "/api/auth/api-keys/"+keys[0].UUID, nil)
	req.Header.Set("Authorization", "Bearer "+jwtToken)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	require.Equal(t, http.StatusOK, rr.Code)

	// List again -> empty
	req = httptest.NewRequest(http.MethodGet, "/api/auth/api-keys", nil)
	req.Header.Set("Authorization", "Bearer "+jwtToken)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	require.Equal(t, http.StatusOK, rr.Code)

	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &keys))
	assert.Empty(t, keys)
}

// apiKeyRequest sends a request to the key management routes; an empty token sends no Authorization header.
func apiKeyRequest(app *application, method, path, body, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rr := httptest.NewRecorder()
	app.routes().ServeHTTP(rr, req)
	return rr
}

func TestAPIKeyManagementByAuthState(t *testing.T) {
	cases := []struct {
		name         string
		authEnabled  bool
		body         string
		createStatus int
		message      string
	}{
		{"auth on creates a key", true, `{"name":"New"}`, http.StatusOK, "API key created"},
		{"auth off refuses a key", false, `{"name":"New"}`, http.StatusForbidden, "Enable authentication before creating API keys"},
		{"auth off is checked before the body", false, `not json`, http.StatusForbidden, "Enable authentication before creating API keys"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := newTestAppWithAuth(t)

			token := ""
			if tc.authEnabled {
				var err error
				token, err = app.createToken("pilot")
				require.NoError(t, err)
				require.NoError(t, app.db.AddToken(token, "pilot"))
			} else {
				settings, err := app.db.GetSettings()
				require.NoError(t, err)
				settings.AuthEnabled = false
				require.NoError(t, app.db.UpdateSettings(settings))
			}

			// a key that was created earlier
			_, keyPrefix, keyHash, err := models.GenerateAPIKey()
			require.NoError(t, err)
			require.NoError(t, app.db.InsertAPIKey(models.APIKey{
				UUID:      "existing-uuid",
				Name:      "Existing",
				KeyPrefix: keyPrefix,
				Scope:     models.APIKeyScopeReadWrite,
				CreatedAt: "2026-12-23 12:00:00",
			}, keyHash))

			// Create key
			rr := apiKeyRequest(app, http.MethodPost, "/api/auth/api-keys", tc.body, token)
			require.Equal(t, tc.createStatus, rr.Code)

			created := tc.createStatus == http.StatusOK
			var resp models.JSONResponse
			require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
			assert.Equal(t, created, resp.OK)
			assert.Equal(t, tc.message, resp.Message)

			// List keys: the existing key stays, a refused one is not stored
			rr = apiKeyRequest(app, http.MethodGet, "/api/auth/api-keys", "", token)
			require.Equal(t, http.StatusOK, rr.Code)

			var keys []models.APIKey
			require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &keys))
			names := make([]string, 0, len(keys))
			for _, key := range keys {
				names = append(names, key.Name)
			}
			if created {
				assert.ElementsMatch(t, []string{"Existing", "New"}, names)
			} else {
				assert.Equal(t, []string{"Existing"}, names)
			}

			// Revoke the existing key
			rr = apiKeyRequest(app, http.MethodDelete, "/api/auth/api-keys/existing-uuid", "", token)
			require.Equal(t, http.StatusOK, rr.Code)

			remaining, err := app.db.GetAPIKeys()
			require.NoError(t, err)
			assert.Len(t, remaining, len(keys)-1)
		})
	}
}

func TestAPIKeyNewAuthCheckError(t *testing.T) {
	app := newTestAppWithAuth(t)
	require.NoError(t, app.db.DB.Close())

	// call the handler directly, Auth would already stop on the same error
	req := httptest.NewRequest(http.MethodPost, "/api/auth/api-keys", strings.NewReader(`{"name":"New"}`))
	rr := httptest.NewRecorder()
	app.HandlerApiAPIKeyNew(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	// a single JSON document: nothing is written after the error
	var resp models.JSONResponse
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	assert.False(t, resp.OK)
}
