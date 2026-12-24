package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vsimakhin/web-logbook/internal/models"
)

// newUserProfileApp returns the app with customized settings, so any reset to
// the zero or default values is visible
func newUserProfileApp(t *testing.T) *application {
	t.Helper()

	app := newTestAppWithAuth(t)
	require.NoError(t, app.db.CheckDefaultValues())

	s, err := app.db.GetSettings()
	require.NoError(t, err)

	s.OwnerName = "Test Pilot"
	s.LicenseNumber = "LIC-1"
	s.Address = "Test address"
	s.SignatureText = "stored signature text"
	s.SignatureImage = "stored signature image"
	s.PreviousExperience.Total = 600
	s.ExportA4.LogbookRows = 18
	s.ExportA4.Fill = 2
	s.ExportA5.LogbookRows = 15
	s.ExportA5.Fill = 4
	s.LogbookPagination = "5, 10"
	s.SelfPICLabel = "Self"
	s.LogbookTotalsView = 1
	s.TimeFieldsAutoFormat = 2
	s.DateFieldsFormat = "YYYY-MM-DD"
	s.EnableCustomNames = true
	s.StandardFieldsHeaders.Date = "Stored date"
	s.LicensesExpiration.ShowExpired = true
	s.LicensesExpiration.ShowWarning = true
	s.LicensesExpiration.WarningPeriod = 45
	s.LogbookProfile.FieldsVisibility = map[string]bool{"remarks": false, "tags": false}
	s.LogbookProfile.TableColumns = []string{"date", "remarks"}
	require.NoError(t, app.db.UpdateSettings(s))
	app.timeFieldsAutoFormat = s.TimeFieldsAutoFormat

	return app
}

func userProfileSettings(t *testing.T, app *application) models.Settings {
	t.Helper()

	s, err := app.db.GetSettings()
	require.NoError(t, err)

	return s
}

func uploadUserProfile(t *testing.T, app *application, body string) (int, models.JSONResponse) {
	t.Helper()

	req := httptest.NewRequest(http.MethodPut, "/api/settings/user-profile", strings.NewReader(body))
	rr := httptest.NewRecorder()
	app.HandlerApiUpdateUserProfile(rr, req)

	var resp models.JSONResponse
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))

	return rr.Code, resp
}

// TestUserProfileUploadFullFile uploads a file with the same keys as a downloaded profile
// (see ProfileDownloadButton.jsx), the format has not changed since 5.0.0
func TestUserProfileUploadFullFile(t *testing.T) {
	app := newUserProfileApp(t)
	expected := userProfileSettings(t, app)

	expected.SignatureText = "new signature text"
	expected.ExportA4.LogbookRows = 25
	expected.ExportA4.Fill = 5
	expected.ExportA4.TableProfile.TableColumns = []string{"date", "total"}
	expected.ExportA5.LogbookRows = 22
	expected.ExportA5.Fill = 1
	expected.LogbookPagination = "20, 40"
	expected.SelfPICLabel = "PIC"
	expected.LogbookTotalsView = 0
	expected.TimeFieldsAutoFormat = 3
	expected.DateFieldsFormat = "MM/DD/YYYY"
	expected.EnableCustomNames = false
	expected.StandardFieldsHeaders.Date = "New date"
	expected.LicensesExpiration.ShowExpired = false
	expected.LicensesExpiration.ShowWarning = false
	expected.LicensesExpiration.WarningPeriod = 30
	expected.LogbookProfile = models.Profile{
		FieldsVisibility:   map[string]bool{"remarks": true},
		FlightRecordLayout: models.FlightRecordLayout{"lg": {{I: "remarks", X: 1, Y: 2, W: 3, H: 4}}},
		TableColumns:       []string{"date", "total"},
	}

	out, err := json.Marshal(expected)
	require.NoError(t, err)

	var file map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(out, &file))
	for _, key := range []string{
		"owner_name", "address", "license_number", "signature_image", "aircraft_classes",
		"auth_enabled", "login", "password", "secret_key", "hash",
		"previous_experience", "airports_db_source", "no_icao_filter",
	} {
		delete(file, key)
	}
	require.Len(t, file, 12)

	body, err := json.Marshal(file)
	require.NoError(t, err)

	status, resp := uploadUserProfile(t, app, string(body))
	assert.Equal(t, http.StatusOK, status)
	assert.True(t, resp.OK)
	assert.Equal(t, expected, userProfileSettings(t, app))
	assert.Equal(t, byte(3), app.timeFieldsAutoFormat)
}

func TestUserProfileUploadPartialFile(t *testing.T) {
	cases := []struct {
		name  string
		body  string
		apply func(s *models.Settings)
	}{
		{
			name:  "missing keys keep the stored values",
			body:  `{"self_pic_label":"PIC"}`,
			apply: func(s *models.Settings) { s.SelfPICLabel = "PIC" },
		},
		{
			name:  "null is the same as missing",
			body:  `{"self_pic_label":"PIC","export_a4":null,"logbook_profile":null,"signature_text":null}`,
			apply: func(s *models.Settings) { s.SelfPICLabel = "PIC" },
		},
		{
			name: "present empty values are applied",
			body: `{"signature_text":"","enable_custom_names":false,"logbook_totals_view":0}`,
			apply: func(s *models.Settings) {
				s.SignatureText = ""
				s.EnableCustomNames = false
				s.LogbookTotalsView = 0
			},
		},
		{
			name: "present setting is replaced as a whole",
			body: `{"logbook_profile":{"fields_visibility":{"remarks":true}}}`,
			apply: func(s *models.Settings) {
				s.LogbookProfile = models.Profile{FieldsVisibility: map[string]bool{"remarks": true}}
			},
		},
		{
			name: "export block without optional keys",
			body: `{"export_a4":{"logbook_rows":1,"fill":1}}`,
			apply: func(s *models.Settings) {
				s.ExportA4 = models.ExportPDF{LogbookRows: 1, Fill: 1}
			},
		},
		{
			name: "protected and unknown keys are ignored",
			body: `{
				"self_pic_label":"PIC",
				"owner_name":"x", "license_number":"x", "address":"x", "signature_image":"x",
				"aircraft_classes":{"x":"x"},
				"auth_enabled":false, "login":"x", "password":"x", "hash":"x", "secret_key":"x",
				"previous_experience":{"total_time":1},
				"airports_db_source":"x", "no_icao_filter":true,
				"some_new_setting":"x"
			}`,
			apply: func(s *models.Settings) { s.SelfPICLabel = "PIC" },
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := newUserProfileApp(t)
			expected := userProfileSettings(t, app)
			tc.apply(&expected)

			status, resp := uploadUserProfile(t, app, tc.body)
			assert.Equal(t, http.StatusOK, status)
			assert.True(t, resp.OK)
			assert.Equal(t, expected, userProfileSettings(t, app))
			assert.Equal(t, byte(2), app.timeFieldsAutoFormat)
		})
	}
}

func TestUserProfileUploadRejected(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		message string
	}{
		{"empty body", ``, "JSON object"},
		{"not JSON", `profile`, "JSON object"},
		{"array", `[{"self_pic_label":"PIC"}]`, "JSON object"},
		{"null", `null`, "JSON object"},
		{"data after the object", `{"self_pic_label":"PIC"} x`, "JSON object"},
		{"empty object", `{}`, "no known settings"},
		{"unknown keys only", `{"type":"FeatureCollection","features":[]}`, "no known settings"},
		{"protected keys only", `{"owner_name":"x","password":"x"}`, "no known settings"},
		{"known key is null", `{"self_pic_label":null}`, "no known settings"},
		{"wrong type", `{"self_pic_label":"PIC","enable_custom_names":"yes"}`, "enable_custom_names"},
		{"wrong type inside a block", `{"export_a4":{"logbook_rows":"20","fill":3}}`, "export_a4"},
		{"empty export block", `{"export_a4":{}}`, "export_a4"},
		{"no logbook_rows", `{"export_a4":{"fill":3}}`, "logbook_rows"},
		{"no fill", `{"export_a5":{"logbook_rows":20}}`, "export_a5"},
		{"negative fill", `{"export_a5":{"logbook_rows":20,"fill":-1}}`, "fill"},
		{
			"valid settings with an invalid export block",
			`{"self_pic_label":"PIC","time_fields_auto_format":3,"export_a4":{"logbook_rows":20,"fill":3},"export_a5":{"logbook_rows":0,"fill":3}}`,
			"export_a5",
		},
	}

	app := newUserProfileApp(t)
	before := userProfileSettings(t, app)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, resp := uploadUserProfile(t, app, tc.body)
			assert.Equal(t, http.StatusBadRequest, status)
			assert.False(t, resp.OK)
			assert.Contains(t, resp.Message, tc.message)
			assert.Equal(t, before, userProfileSettings(t, app))
			assert.Equal(t, byte(2), app.timeFieldsAutoFormat)
		})
	}
}
