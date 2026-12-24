package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/vsimakhin/web-logbook/internal/models"
)

// HandlerApiAPIKeysList returns all configured API keys (without secret hashes).
func (app *application) HandlerApiAPIKeysList(w http.ResponseWriter, r *http.Request) {
	keys, err := app.db.GetAPIKeys()
	if err != nil {
		app.handleError(w, err)
		return
	}
	if keys == nil {
		keys = []models.APIKey{}
	}

	app.writeJSON(w, http.StatusOK, keys)
}

// HandlerApiAPIKeyNew creates a new API key and returns the raw key once in JSONResponse.Data.
// Keys can only be created while authentication is enabled: with authentication off the API is open
// to everyone, and a key created then would stay valid after the pilot enables it.
func (app *application) HandlerApiAPIKeyNew(w http.ResponseWriter, r *http.Request) {
	isAuthEnabled, err := app.db.IsAuthEnabled()
	if err != nil {
		app.handleError(w, err)
		return
	}
	if !isAuthEnabled {
		app.writeErrorResponse(w, http.StatusForbidden, "Enable authentication before creating API keys")
		return
	}

	var req struct {
		Name  string `json:"name"`
		Scope string `json:"scope"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		app.handleError(w, err)
		return
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		app.writeErrorResponse(w, http.StatusBadRequest, "API key name is required")
		return
	}

	scope := strings.TrimSpace(req.Scope)
	if scope == "" {
		scope = models.APIKeyScopeReadWrite
	}
	if scope != models.APIKeyScopeReadWrite && scope != models.APIKeyScopeReadOnly {
		app.writeErrorResponse(w, http.StatusBadRequest, "Invalid API key scope")
		return
	}

	id, err := uuid.NewRandom()
	if err != nil {
		app.handleError(w, err)
		return
	}

	rawKey, keyPrefix, keyHash, err := models.GenerateAPIKey()
	if err != nil {
		app.handleError(w, err)
		return
	}

	key := models.APIKey{
		UUID:      id.String(),
		Name:      name,
		KeyPrefix: keyPrefix,
		Scope:     scope,
		CreatedAt: time.Now().Format("2006-01-02 15:04:05"),
	}

	if err := app.db.InsertAPIKey(key, keyHash); err != nil {
		app.handleError(w, err)
		return
	}

	app.writeJSON(w, http.StatusOK, models.JSONResponse{
		OK:      true,
		Message: "API key created",
		Data:    rawKey,
	})
}

// HandlerApiAPIKeyDelete revokes an API key by UUID.
func (app *application) HandlerApiAPIKeyDelete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "uuid")
	if id == "" {
		app.writeErrorResponse(w, http.StatusBadRequest, "API key UUID is required")
		return
	}

	if err := app.db.DeleteAPIKey(id); err != nil {
		app.handleError(w, err)
		return
	}

	app.writeOkResponse(w, "API key revoked")
}
