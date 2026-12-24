package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/vsimakhin/web-logbook/internal/models"
)

func (app *application) HandlerApiSettingsList(w http.ResponseWriter, r *http.Request) {
	settings, err := app.db.GetSettings()
	if err != nil {
		app.handleError(w, err)
		return
	}

	settings.Hash = ""
	app.writeJSON(w, http.StatusOK, settings)
}

func (app *application) HandlerApiSettingsUpdate(w http.ResponseWriter, r *http.Request) {
	oldsettings, err := app.db.GetSettings()
	if err != nil {
		app.handleError(w, err)
		return
	}

	var settings models.Settings
	err = json.NewDecoder(r.Body).Decode(&settings)
	if err != nil {
		app.handleError(w, err)
		return
	}

	// rewrite export settings since they are set from /export page
	settings.ExportA4 = oldsettings.ExportA4
	settings.ExportA5 = oldsettings.ExportA5
	// Signature image is also updated separately
	settings.SignatureImage = oldsettings.SignatureImage

	err = app.db.UpdateSettings(settings)
	if err != nil {
		app.handleError(w, err)
		return
	}

	app.timeFieldsAutoFormat = settings.TimeFieldsAutoFormat

	app.writeOkResponse(w, "Settings updated")
}

func (app *application) HandlerApiSettingsSignature(w http.ResponseWriter, r *http.Request) {
	oldsettings, err := app.db.GetSettings()
	if err != nil {
		app.handleError(w, err)
		return
	}

	var settings models.Settings
	err = json.NewDecoder(r.Body).Decode(&settings)
	if err != nil {
		app.handleError(w, err)
		return
	}

	oldsettings.SignatureImage = settings.SignatureImage
	err = app.db.UpdateSettings(oldsettings)
	if err != nil {
		app.handleError(w, err)
		return
	}

	app.writeOkResponse(w, "Signature updated")
}

func (app *application) HandlerApiSettingsAirports(w http.ResponseWriter, r *http.Request) {
	oldsettings, err := app.db.GetSettings()
	if err != nil {
		app.handleError(w, err)
		return
	}

	var settings models.Settings
	err = json.NewDecoder(r.Body).Decode(&settings)
	if err != nil {
		app.handleError(w, err)
		return
	}

	oldsettings.AirportDBSource = settings.AirportDBSource
	oldsettings.NoICAOFilter = settings.NoICAOFilter
	err = app.db.UpdateSettings(oldsettings)
	if err != nil {
		app.handleError(w, err)
		return
	}

	app.writeOkResponse(w, "Airports DB Settings updated")
}

func (app *application) HandlerApiSettingsExportDefaults(w http.ResponseWriter, r *http.Request) {
	format := chi.URLParam(r, "format")
	defaults := app.db.GetPdfDefaults(format)
	app.writeJSON(w, http.StatusOK, defaults)
}

func (app *application) HandlerApiSettingsExportUpdate(w http.ResponseWriter, r *http.Request) {
	format := chi.URLParam(r, "format")

	s, err := app.db.GetSettings()
	if err != nil {
		app.handleError(w, err)
		return
	}

	var updated models.ExportPDF
	err = json.NewDecoder(r.Body).Decode(&updated)
	if err != nil {
		app.handleError(w, err)
		return
	}

	var targetExport *models.ExportPDF
	switch format {
	case "A4":
		targetExport = &s.ExportA4
	case "A5":
		targetExport = &s.ExportA5
	}

	if format == "A4" {
		var cleanCols []string
		for _, col := range updated.TableProfile.TableColumns {
			if col != "PAGE_DIVIDER" {
				cleanCols = append(cleanCols, col)
			}
		}
		updated.TableProfile.TableColumns = cleanCols
		if updated.TableProfile.TableColumnWidths != nil {
			delete(updated.TableProfile.TableColumnWidths, "PAGE_DIVIDER")
		}
	}

	targetExport.LogbookRows = updated.LogbookRows
	targetExport.Fill = updated.Fill
	targetExport.LeftMargin = updated.LeftMargin
	targetExport.TopMargin = updated.TopMargin
	targetExport.BodyRow = updated.BodyRow
	targetExport.FooterRow = updated.FooterRow
	targetExport.LeftMarginA = updated.LeftMarginA
	targetExport.LeftMarginB = updated.LeftMarginB
	targetExport.Headers = updated.Headers
	targetExport.PageBreaks = updated.PageBreaks
	targetExport.ReplaceSPTime = updated.ReplaceSPTime
	targetExport.IncludeSignature = updated.IncludeSignature
	targetExport.IsExtended = updated.IsExtended
	targetExport.TimeFieldsAutoFormat = updated.TimeFieldsAutoFormat
	targetExport.TableProfile = updated.TableProfile
	targetExport.DateFieldsFormat = updated.DateFieldsFormat

	err = app.db.UpdateSettings(s)
	if err != nil {
		app.handleError(w, err)
		return
	}

	app.writeOkResponse(w, "Export settings updated")
}

func (app *application) HandlerApiSettingsFieldsDefaults(w http.ResponseWriter, r *http.Request) {
	defaults := app.db.GetStandardFieldsHeaders()
	app.writeJSON(w, http.StatusOK, defaults)
}

func (app *application) HandlerApiSettingsProfile(w http.ResponseWriter, r *http.Request) {
	oldsettings, err := app.db.GetSettings()
	if err != nil {
		app.handleError(w, err)
		return
	}

	var settings models.Settings
	err = json.NewDecoder(r.Body).Decode(&settings)
	if err != nil {
		app.handleError(w, err)
		return
	}

	oldsettings.LogbookProfile = settings.LogbookProfile
	err = app.db.UpdateSettings(oldsettings)
	if err != nil {
		app.handleError(w, err)
		return
	}

	app.writeOkResponse(w, "Profile settings updated")
}

// replaceSetting returns a setter which decodes a raw JSON value and stores it in target.
// The value is decoded into a new variable, so nothing of the old value (e.g. map entries) survives
func replaceSetting[T any](target *T) func(json.RawMessage) error {
	return func(raw json.RawMessage) error {
		var value T
		if err := json.Unmarshal(raw, &value); err != nil {
			return errors.New("wrong value type")
		}

		*target = value
		return nil
	}
}

// replaceExportSetting is replaceSetting for the PDF export blocks, it refuses
// the values which make the PDF export fail
func replaceExportSetting(target *models.ExportPDF) func(json.RawMessage) error {
	return func(raw json.RawMessage) error {
		var value models.ExportPDF
		if err := replaceSetting(&value)(raw); err != nil {
			return err
		}
		if value.LogbookRows < 1 || value.Fill < 1 {
			return errors.New("logbook_rows and fill must be 1 or more")
		}

		*target = value
		return nil
	}
}

// applyUserProfile returns the settings updated with the shareable settings from the uploaded profile.
// Settings which are missing in the profile (or null) are not changed, all other keys are ignored
func applyUserProfile(settings models.Settings, data []byte) (models.Settings, error) {
	var profile map[string]json.RawMessage
	if err := json.Unmarshal(data, &profile); err != nil || profile == nil {
		return settings, errors.New("the file is not a user profile, a JSON object is expected")
	}

	shareable := []struct {
		key string
		set func(json.RawMessage) error
	}{
		{"signature_text", replaceSetting(&settings.SignatureText)},
		{"export_a4", replaceExportSetting(&settings.ExportA4)},
		{"export_a5", replaceExportSetting(&settings.ExportA5)},
		{"logbook_pagination", replaceSetting(&settings.LogbookPagination)},
		{"logbook_totals_view", replaceSetting(&settings.LogbookTotalsView)},
		{"time_fields_auto_format", replaceSetting(&settings.TimeFieldsAutoFormat)},
		{"date_fields_format", replaceSetting(&settings.DateFieldsFormat)},
		{"enable_custom_names", replaceSetting(&settings.EnableCustomNames)},
		{"standard_fields_headers", replaceSetting(&settings.StandardFieldsHeaders)},
		{"licenses_expiration", replaceSetting(&settings.LicensesExpiration)},
		{"logbook_profile", replaceSetting(&settings.LogbookProfile)},
		{"self_pic_label", replaceSetting(&settings.SelfPICLabel)},
	}

	found := false
	for _, s := range shareable {
		raw, ok := profile[s.key]
		if !ok || string(raw) == "null" {
			continue
		}

		if err := s.set(raw); err != nil {
			return settings, fmt.Errorf("invalid setting %s in the user profile: %w", s.key, err)
		}
		found = true
	}

	if !found {
		return settings, errors.New("the file is not a user profile, no known settings found")
	}

	return settings, nil
}

// HandlerApiUpdateUserProfile updates the settings with the uploaded user profile
func (app *application) HandlerApiUpdateUserProfile(w http.ResponseWriter, r *http.Request) {
	oldsettings, err := app.db.GetSettings()
	if err != nil {
		app.handleError(w, err)
		return
	}

	data, err := io.ReadAll(r.Body)
	if err != nil {
		app.handleError(w, err)
		return
	}

	// nothing is stored if any part of the profile is invalid
	settings, err := applyUserProfile(oldsettings, data)
	if err != nil {
		app.writeErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	err = app.db.UpdateSettings(settings)
	if err != nil {
		app.handleError(w, err)
		return
	}

	app.timeFieldsAutoFormat = settings.TimeFieldsAutoFormat

	app.writeOkResponse(w, "Profile updated")
}
