package models_test

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vsimakhin/web-logbook/internal/driver"
	"github.com/vsimakhin/web-logbook/internal/models"
)

const visitedEnrouteField = "enroute-field-uuid"

// visitedFlight is a logbook row; customFields is nil for NULL
type visitedFlight struct {
	departure    string
	arrival      string
	customFields any
}

// newVisitedAirportsDB creates a temporary SQLite database with a few airports
func newVisitedAirportsDB(t *testing.T) *models.DBModel {
	t.Helper()

	db, err := driver.OpenDB("sqlite", filepath.Join(t.TempDir(), "visited.sql"))
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })

	airports := []models.Airport{
		{ICAO: "EDDF", IATA: "FRA", Country: "DE"},
		{ICAO: "EGLL", IATA: "LHR", Country: "GB"},
		{ICAO: "LFPG", IATA: "CDG", Country: "FR"},
		{ICAO: "LIRF", IATA: "FCO", Country: "IT"},
		{ICAO: "LKPR", IATA: "PRG", Country: "CZ"},
		{ICAO: "LOWW", IATA: "", Country: "AT"},
		{ICAO: "LSZH", IATA: "", Country: "CH"},
	}
	for _, a := range airports {
		_, err := db.Exec("INSERT INTO airports (icao, iata, name, city, country, elevation, lat, lon) "+
			"VALUES (?, ?, ?, ?, ?, ?, ?, ?)", a.ICAO, a.IATA, a.Name, a.City, a.Country, a.Elevation, a.Lat, a.Lon)
		require.NoError(t, err)
	}

	return &models.DBModel{DB: db}
}

// addVisitedFlights inserts the flights directly, without the distance calculation and its caches
func addVisitedFlights(t *testing.T, db *models.DBModel, flights []visitedFlight) {
	t.Helper()

	for i, f := range flights {
		_, err := db.DB.Exec("INSERT INTO logbook (uuid, date, departure_place, arrival_place, custom_fields) VALUES (?, ?, ?, ?, ?)",
			fmt.Sprintf("flight-%d", i), "2026-12-24", f.departure, f.arrival, f.customFields)
		require.NoError(t, err)
	}
}

// addVisitedEnrouteField creates the custom field of type enroute
func addVisitedEnrouteField(t *testing.T, db *models.DBModel) {
	t.Helper()

	err := db.InsertCustomField(models.CustomField{
		UUID: visitedEnrouteField, Name: "Enroute", Category: "Custom", Type: "enroute", StatsFunction: "none",
	})
	require.NoError(t, err)
}

// visitedEnroute returns the custom fields JSON with the enroute value
func visitedEnroute(t *testing.T, value any) string {
	t.Helper()

	data, err := json.Marshal(map[string]any{"other-field-uuid": "LSZH", visitedEnrouteField: value})
	require.NoError(t, err)
	return string(data)
}

func visitedCodes(airports []models.Airport) []string {
	codes := []string{}
	for _, a := range airports {
		codes = append(codes, a.ICAO)
	}
	return codes
}

func TestGetVisitedAirportsNoMatch(t *testing.T) {
	tests := []struct {
		name    string
		flights []visitedFlight
	}{
		{name: "empty logbook"},
		{name: "unknown and empty places", flights: []visitedFlight{{departure: "XXXX", arrival: ""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := newVisitedAirportsDB(t)
			addVisitedFlights(t, db, tt.flights)

			airports, err := db.GetVisitedAirports()
			require.NoError(t, err)

			// the map expects an array, not null
			data, err := json.Marshal(airports)
			require.NoError(t, err)
			assert.Equal(t, "[]", string(data))
		})
	}
}

func TestGetVisitedAirports(t *testing.T) {
	tests := []struct {
		name      string
		noEnroute bool // no custom field of type enroute
		flights   []visitedFlight
		expected  []string
	}{
		{
			name:     "departure and arrival by ICAO and IATA",
			flights:  []visitedFlight{{departure: "LKPR", arrival: "FRA"}, {departure: "LHR", arrival: "LOWW"}},
			expected: []string{"LKPR", "EDDF", "EGLL", "LOWW"},
		},
		{
			name: "no duplicates",
			flights: []visitedFlight{
				{departure: "LKPR", arrival: "PRG", customFields: visitedEnroute(t, "LKPR PRG EDDF")},
				{departure: "PRG", arrival: "LKPR", customFields: visitedEnroute(t, "FRA")},
			},
			expected: []string{"LKPR", "EDDF"},
		},
		{
			name:     "enroute with every separator",
			flights:  []visitedFlight{{departure: "LKPR", arrival: "LKPR", customFields: visitedEnroute(t, "EDDF,EGLL;LFPG LIRF-LOWW")}},
			expected: []string{"LKPR", "EDDF", "EGLL", "LFPG", "LIRF", "LOWW"},
		},
		{
			name:     "enroute with mixed separators, tab and line break",
			flights:  []visitedFlight{{departure: "LKPR", arrival: "LKPR", customFields: visitedEnroute(t, " ,EDDF ; EGLL\tLFPG\nLIRF - LOWW, ")}},
			expected: []string{"LKPR", "EDDF", "EGLL", "LFPG", "LIRF", "LOWW"},
		},
		{
			name:     "enroute with whitespace known only to JavaScript",
			flights:  []visitedFlight{{departure: "LKPR", arrival: "LKPR", customFields: visitedEnroute(t, "EDDF\u00a0EGLL\u2003LFPG\ufeffLIRF\vLOWW")}},
			expected: []string{"LKPR", "EDDF", "EGLL", "LFPG", "LIRF", "LOWW"},
		},
		{
			name:     "enroute in lower case and by IATA",
			flights:  []visitedFlight{{departure: "LKPR", arrival: "LKPR", customFields: visitedEnroute(t, "eddf, cdg")}},
			expected: []string{"LKPR", "EDDF", "LFPG"},
		},
		{
			name: "invalid or empty custom fields are skipped",
			flights: []visitedFlight{
				{departure: "LKPR", arrival: "LKPR", customFields: nil},
				{departure: "LKPR", arrival: "LKPR", customFields: ""},
				{departure: "LKPR", arrival: "LKPR", customFields: "{}"},
				{departure: "LKPR", arrival: "LKPR", customFields: "null"},
				{departure: "LKPR", arrival: "LKPR", customFields: "[]"},
				{departure: "LKPR", arrival: "LKPR", customFields: `{"` + visitedEnrouteField + `":"EGLL"`},
				{departure: "LKPR", arrival: "LKPR", customFields: visitedEnroute(t, 42)},
				{departure: "LKPR", arrival: "LKPR", customFields: visitedEnroute(t, "EDDF")},
			},
			expected: []string{"LKPR", "EDDF"},
		},
		{
			name:      "no enroute field",
			noEnroute: true,
			flights:   []visitedFlight{{departure: "LKPR", arrival: "LKPR", customFields: visitedEnroute(t, "EDDF")}},
			expected:  []string{"LKPR"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := newVisitedAirportsDB(t)
			if !tt.noEnroute {
				addVisitedEnrouteField(t, db)
			}
			addVisitedFlights(t, db, tt.flights)

			airports, err := db.GetVisitedAirports()
			require.NoError(t, err)
			assert.ElementsMatch(t, tt.expected, visitedCodes(airports))
		})
	}
}

// The UI keeps the last airport for a code, so the order must be the same as in the full list
func TestGetVisitedAirportsCustomAirports(t *testing.T) {
	db := newVisitedAirportsDB(t)
	addVisitedEnrouteField(t, db)
	require.NoError(t, db.AddCustomAirport(models.Airport{ICAO: "strip1", Country: "SK"}))
	require.NoError(t, db.AddCustomAirport(models.Airport{ICAO: "FRA", Country: "PL"}))
	addVisitedFlights(t, db, []visitedFlight{
		{departure: "LKPR", arrival: "FRA", customFields: visitedEnroute(t, "Strip1")},
	})

	all, err := db.GetAllAirports()
	require.NoError(t, err)
	expected := []models.Airport{}
	for _, a := range all {
		switch a.ICAO {
		case "LKPR", "EDDF", "FRA", "STRIP1":
			expected = append(expected, a)
		}
	}
	require.Len(t, expected, 4)

	airports, err := db.GetVisitedAirports()
	require.NoError(t, err)
	assert.Equal(t, expected, airports)
}
