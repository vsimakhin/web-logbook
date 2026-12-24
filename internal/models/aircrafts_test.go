package models_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vsimakhin/web-logbook/internal/driver"
	"github.com/vsimakhin/web-logbook/internal/models"
)

const aircraftTypeResetReg = "OK-ABC"

// newAircraftTypeResetDB opens a temporary SQLite database with one flight of the
// same registration per given type and generates the aircraft table
func newAircraftTypeResetDB(t *testing.T, types ...string) *models.DBModel {
	t.Helper()

	db, err := driver.OpenDB("sqlite", filepath.Join(t.TempDir(), "test.sql"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	m := &models.DBModel{DB: db}
	for i, aircraftType := range types {
		require.NoError(t, m.InsertFlightRecord(aircraftTypeResetFlight(i, aircraftType)))
	}
	require.NoError(t, m.GenerateAircraftTable())

	return m
}

// aircraftTypeResetFlight returns the flight record number i with the given type
func aircraftTypeResetFlight(i int, aircraftType string) models.FlightRecord {
	fr := models.FlightRecord{
		UUID: string(rune('a' + i)),
		Date: "2026-01-01",
	}
	fr.Aircraft.Reg = aircraftTypeResetReg
	fr.Aircraft.Model = aircraftType

	return fr
}

// setAircraftTypeResetType changes the type the same way as HandlerApiAircraftUpdate
func setAircraftTypeResetType(t *testing.T, m *models.DBModel, aircraftType string) {
	t.Helper()

	require.NoError(t, m.UpdateAircraft(models.Aircraft{Reg: aircraftTypeResetReg, Model: aircraftType}))
	require.NoError(t, m.GenerateAircraftTable())
}

func assertAircraftTypeResetType(t *testing.T, m *models.DBModel, expected string) {
	t.Helper()

	aircraft, err := m.GetAircraft(aircraftTypeResetReg)
	require.NoError(t, err)
	assert.Equal(t, expected, aircraft.Model)
}

func assertAircraftTypeResetFlights(t *testing.T, m *models.DBModel, expected ...string) {
	t.Helper()

	for i, aircraftType := range expected {
		fr, err := m.GetFlightRecordByID(aircraftTypeResetFlight(i, "").UUID)
		require.NoError(t, err)
		assert.Equal(t, aircraftType, fr.Aircraft.Model)
	}
}

func TestGenerateAircraftTableKeepsChosenType(t *testing.T) {
	cases := []struct {
		name            string
		types           []string
		initialType     string
		chosenType      string
		expectedFlights []string
	}{
		{"several types", []string{"A20N", "B738"}, "A20N", "C172", []string{"C172", "B738"}},
		{"single type", []string{"A20N", "A20N"}, "A20N", "C172", []string{"C172", "C172"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := newAircraftTypeResetDB(t, tc.types...)
			assertAircraftTypeResetType(t, m, tc.initialType)

			setAircraftTypeResetType(t, m, tc.chosenType)
			assertAircraftTypeResetType(t, m, tc.chosenType)
			// only the flights with the previous list type are rewritten
			assertAircraftTypeResetFlights(t, m, tc.expectedFlights...)

			// the next flight change runs the synchronization again
			require.NoError(t, m.GenerateAircraftTable())
			assertAircraftTypeResetType(t, m, tc.chosenType)
		})
	}
}

func TestGenerateAircraftTableFollowsLogbook(t *testing.T) {
	cases := []struct {
		name         string
		types        []string
		chosenType   string // empty: the type is not changed in the aircraft list
		logbookTypes []string
		expected     string
	}{
		{"several types, all flights changed", []string{"A20N", "B738"}, "C172", []string{"PA28", "DA40"}, "DA40"},
		{"single type, all flights changed", []string{"A20N", "A20N"}, "", []string{"B738", "B738"}, "B738"},
		{"type removed from all flights", []string{"A20N", "A20N"}, "", []string{"", ""}, "A20N"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := newAircraftTypeResetDB(t, tc.types...)
			if tc.chosenType != "" {
				setAircraftTypeResetType(t, m, tc.chosenType)
			}

			for i, aircraftType := range tc.logbookTypes {
				require.NoError(t, m.UpdateFlightRecord(aircraftTypeResetFlight(i, aircraftType)))
			}
			require.NoError(t, m.GenerateAircraftTable())
			assertAircraftTypeResetType(t, m, tc.expected)
		})
	}
}
