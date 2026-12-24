package models

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
)

var airportCache sync.Map

// enrouteSeparator must split like getEnroute in app/ui/src/hooks/useCustomFields.jsx.
// \v, \p{Z} and U+FEFF are whitespace (\s) in JavaScript, but not in Go
var enrouteSeparator = regexp.MustCompile(`[,;\s\v\p{Z}\x{FEFF}-]+`)

// GetAirportByID return airport record by ID (ICAO or IATA)
func (m *DBModel) GetAirportByID(id string) (airport Airport, err error) {
	// check airport id in cache first
	id = strings.TrimSpace(id)
	if cachedAirport, ok := airportCache.Load(id); ok {
		return cachedAirport.(Airport), nil
	}

	ctx, cancel := m.ContextWithDefaultTimeout()
	defer cancel()

	query := "SELECT icao, iata, name, city, country, elevation, lat, lon " +
		"FROM airports_view WHERE icao = ? or iata = ?"
	row := m.DB.QueryRowContext(ctx, query, id, id)
	err = row.Scan(&airport.ICAO, &airport.IATA, &airport.Name, &airport.City,
		&airport.Country, &airport.Elevation, &airport.Lat, &airport.Lon)

	if err != nil {
		if err == sql.ErrNoRows {
			return airport, nil
		}
		return airport, err
	}

	// add to cache
	airportCache.Store(id, airport)

	return airport, nil
}

// GetAirportDBRecordsCount returns the number of records in the airports table
func (m *DBModel) GetAirportDBRecordsCount() (count int, err error) {
	ctx, cancel := m.ContextWithDefaultTimeout()
	defer cancel()

	err = m.DB.QueryRowContext(ctx, "SELECT COUNT(*) FROM airports").Scan(&count)
	return count, nil
}

// UpdateAirportDB updates airports table
func (m *DBModel) UpdateAirportDB(airports []Airport, noICAOFilter bool) (err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second)
	defer cancel()

	// let's make it in transaction
	tx, err := m.DB.Begin()
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, "DELETE FROM airports;")
	if err != nil {
		tx.Rollback()
		return err
	}

	isAlpha := regexp.MustCompile(`^[A-Z]+$`).MatchString
	for _, airport := range airports {
		if !noICAOFilter && (!isAlpha(airport.ICAO) || len(airport.ICAO) != 4) {
			// Skip invalid ICAO codes
			continue
		}

		query := "INSERT INTO airports (icao, iata, name, city, country, elevation, lat, lon) " +
			"VALUES (?, ?, ?, ?, ?, ?, ?, ?)"

		if _, err = tx.ExecContext(ctx, query,
			airport.ICAO, airport.IATA, airport.Name, airport.City,
			airport.Country, airport.Elevation, airport.Lat, airport.Lon); err != nil {
			tx.Rollback()
			return err
		}
	}

	// commit transaction
	if err = tx.Commit(); err != nil {
		return err
	}

	// clear cache
	airportCache.Clear()
	go m.CreateDistanceCache()

	return err
}

// fetchAirports is a helper function to fetch airports based on a query and a scan function
func (m *DBModel) fetchAirports(query string) (airports []Airport, err error) {
	ctx, cancel := m.ContextWithDefaultTimeout()
	defer cancel()

	rows, err := m.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var airport Airport
		if err = rows.Scan(&airport.ICAO, &airport.IATA, &airport.Name, &airport.City,
			&airport.Country, &airport.Elevation, &airport.Lat, &airport.Lon); err != nil {
			return airports, err
		}
		airports = append(airports, airport)
	}
	if err = rows.Err(); err != nil {
		return airports, err
	}

	return airports, nil
}

// GetAllAirports returns all airports
func (m *DBModel) GetAllAirports() (airports []Airport, err error) {
	query := "SELECT icao, iata, name, city, country, elevation, lat, lon FROM airports_view"
	return m.fetchAirports(query)
}

// fetchStrings is a helper function to fetch the values of a query with a single text column
func (m *DBModel) fetchStrings(query string) (values []string, err error) {
	ctx, cancel := m.ContextWithDefaultTimeout()
	defer cancel()

	rows, err := m.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var value string
		if err = rows.Scan(&value); err != nil {
			return values, err
		}
		values = append(values, value)
	}
	if err = rows.Err(); err != nil {
		return values, err
	}

	return values, nil
}

// parseEnroute splits the value of an enroute custom field into upper case airport codes
func parseEnroute(value string) (codes []string) {
	for _, code := range enrouteSeparator.Split(value, -1) {
		if code != "" {
			codes = append(codes, strings.ToUpper(code))
		}
	}
	return codes
}

// getVisitedPlaces returns the departure, arrival and enroute codes used in the logbook
func (m *DBModel) getVisitedPlaces() (map[string]bool, error) {
	places := make(map[string]bool)

	codes, err := m.fetchStrings(`SELECT departure_place FROM logbook WHERE departure_place <> ''
		UNION
		SELECT arrival_place FROM logbook WHERE arrival_place <> ''`)
	if err != nil {
		return nil, err
	}
	for _, code := range codes {
		places[code] = true
	}

	enrouteFields, err := m.fetchStrings("SELECT uuid FROM custom_fields WHERE type = 'enroute'")
	if err != nil {
		return nil, err
	}
	if len(enrouteFields) == 0 {
		return places, nil
	}

	// the values are parsed here, because SQLite and MySQL have different JSON functions
	records, err := m.fetchStrings("SELECT custom_fields FROM logbook WHERE custom_fields <> ''")
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		var values map[string]any
		if err := json.Unmarshal([]byte(record), &values); err != nil {
			// the UI also treats invalid custom fields as empty
			continue
		}
		for _, field := range enrouteFields {
			value, _ := values[field].(string)
			for _, code := range parseEnroute(value) {
				places[code] = true
			}
		}
	}

	return places, nil
}

// GetVisitedAirports returns the airports used in the logbook as departure, arrival or enroute.
// The result is never nil, so it is always sent as a JSON array
func (m *DBModel) GetVisitedAirports() (airports []Airport, err error) {
	airports = []Airport{}

	places, err := m.getVisitedPlaces()
	if err != nil || len(places) == 0 {
		return airports, err
	}

	// filter the full list to keep its order: if several airports share a code,
	// the map must pick the same one as the dashboard
	allAirports, err := m.GetAllAirports()
	if err != nil {
		return airports, err
	}
	for _, airport := range allAirports {
		if places[airport.ICAO] || places[airport.IATA] {
			airports = append(airports, airport)
		}
	}

	return airports, nil
}

// GetStandardAirports returns a list of Standard Airports
func (m *DBModel) GetStandardAirports() (airports []Airport, err error) {
	query := "SELECT icao, iata, name, city, country, elevation, lat, lon FROM airports"
	return m.fetchAirports(query)
}

// GetCustomAirports returns a list of Custom Airports
func (m *DBModel) GetCustomAirports() (airports []Airport, err error) {
	query := "SELECT name as icao, name as iata, full_name as name, city, country, elevation, lat, lon FROM airports_custom"
	return m.fetchAirports(query)
}

// AddCustomAirport adds new custom/user airport
func (m *DBModel) AddCustomAirport(arpt Airport) error {
	ctx, cancel := m.ContextWithDefaultTimeout()
	defer cancel()

	// check if custom airport already exists
	query := "SELECT name FROM airports_custom WHERE name = ?"
	row := m.DB.QueryRowContext(ctx, query, arpt.ICAO)
	if err := row.Scan(&arpt.Name); err == nil {
		return fmt.Errorf("custom airport %s already exists", arpt.ICAO)
	}

	query = `INSERT INTO airports_custom (name, full_name, city, country, elevation, lat, lon)
		VALUES (?, ?, ?, ?, ?, ?, ?)`
	_, err := m.DB.ExecContext(ctx, query,
		arpt.ICAO, arpt.Name, arpt.City, arpt.Country, arpt.Elevation, arpt.Lat, arpt.Lon,
	)

	if err != nil {
		return err
	}

	return nil
}

// UpdateCustomAirport updates custom/user airport
func (m *DBModel) UpdateCustomAirport(arpt Airport) error {
	ctx, cancel := m.ContextWithDefaultTimeout()
	defer cancel()

	query := "UPDATE airports_custom SET full_name = ?, city = ?, country = ?, elevation = ?, lat = ?, lon = ? WHERE name = ?"
	_, err := m.DB.ExecContext(ctx, query, arpt.Name, arpt.City, arpt.Country, arpt.Elevation, arpt.Lat, arpt.Lon, arpt.ICAO)
	return err
}

// RemoveCustomAirport removes custom/user airport
func (m *DBModel) RemoveCustomAirport(airport string) (err error) {
	ctx, cancel := m.ContextWithDefaultTimeout()
	defer cancel()

	_, err = m.DB.ExecContext(ctx, "DELETE FROM airports_custom WHERE name = ?", airport)
	return err
}
