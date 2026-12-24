package driver

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vsimakhin/web-logbook/internal/models"
)

type downgradeStamp struct {
	version   string
	createdAt string
}

// openDowngradeDB opens the database the same way the app does at startup
func openDowngradeDB(t *testing.T, dbPath string) *sql.DB {
	t.Helper()

	db, err := OpenDB(SQLite, dbPath)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	return db
}

func addDowngradeStamp(t *testing.T, db *sql.DB, stamp downgradeStamp) {
	t.Helper()

	_, err := db.Exec("INSERT INTO metadata (version, created_at) VALUES (?,?)", stamp.version, stamp.createdAt)
	require.NoError(t, err)
}

func downgradeVersions(t *testing.T, db *sql.DB) []string {
	t.Helper()

	rows, err := db.Query("SELECT version FROM metadata ORDER BY id")
	require.NoError(t, err)
	defer rows.Close()

	var versions []string
	for rows.Next() {
		var version string
		require.NoError(t, rows.Scan(&version))
		versions = append(versions, version)
	}
	require.NoError(t, rows.Err())

	return versions
}

func TestOpenDBRecreatesViewsAfterDowngrade(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.sql")
	db := openDowngradeDB(t, dbPath)
	m := models.DBModel{DB: db}
	require.NoError(t, m.InsertFlightRecord(models.FlightRecord{UUID: "flight", Date: "2026-12-24"}))

	// an older version leaves its own view without new_pdf_page and its own stamp
	_, err := db.Exec("DROP VIEW logbook_view")
	require.NoError(t, err)
	_, err = db.Exec("CREATE VIEW logbook_view AS SELECT uuid, date FROM logbook")
	require.NoError(t, err)
	addDowngradeStamp(t, db, downgradeStamp{"103", "20261224 10:00:00"})
	_, err = m.GetFlightRecords()
	require.Error(t, err)
	require.NoError(t, db.Close())

	db = openDowngradeDB(t, dbPath)
	m = models.DBModel{DB: db}

	_, err = db.Exec("SELECT new_pdf_page FROM logbook_view")
	require.NoError(t, err)

	records, err := m.GetFlightRecords()
	require.NoError(t, err)
	require.Len(t, records, 1)
	assert.Equal(t, "2026-12-24", records[0].Date)

	_, err = m.GetFlightRecordByID("flight")
	assert.NoError(t, err)
	_, err = m.GetFlightRecordsForExport()
	assert.NoError(t, err)

	assert.Equal(t, []string{schemaVersion, "103", schemaVersion}, downgradeVersions(t, db))
}

func TestOpenDBConvertsOldRecordsAfterDowngrade(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.sql")
	db := openDowngradeDB(t, dbPath)
	m := models.DBModel{DB: db}

	require.NoError(t, m.InsertCustomField(models.CustomField{UUID: "field", Name: "Duration", Type: "duration"}))

	// record of the current version, it must not be changed by the repeated migration
	current := models.FlightRecord{UUID: "current", Date: "2026-12-23", CustomFields: `{"field":135}`}
	current.Time.Total = 90
	require.NoError(t, m.InsertFlightRecord(current))

	// record of an older version
	require.NoError(t, m.InsertFlightRecord(models.FlightRecord{UUID: "old", CustomFields: `{"field":"2:15"}`}))
	_, err := db.Exec("UPDATE logbook SET date = ?, total_time = ?, pic_time = ? WHERE uuid = ?", "24/12/2026", "1:30", "", "old")
	require.NoError(t, err)
	addDowngradeStamp(t, db, downgradeStamp{"45", "20261224 10:00:00"})
	require.NoError(t, db.Close())

	db = openDowngradeDB(t, dbPath)
	m = models.DBModel{DB: db}

	for uuid, date := range map[string]string{"current": "2026-12-23", "old": "2026-12-24"} {
		record, err := m.GetFlightRecordByID(uuid)
		require.NoError(t, err)
		assert.Equal(t, date, record.Date)
		assert.Equal(t, 90, record.Time.Total)
		assert.Equal(t, 0, record.Time.PIC)
		assert.JSONEq(t, `{"field":135}`, record.CustomFields)
	}

	assert.Equal(t, []string{schemaVersion, "45", schemaVersion}, downgradeVersions(t, db))
}

func TestOpenDBStampsOnceOverHigherVersion(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.sql")
	db := openDowngradeDB(t, dbPath)
	addDowngradeStamp(t, db, downgradeStamp{"9999", "20261224 10:00:00"})
	require.NoError(t, db.Close())

	want := []string{schemaVersion, "9999", schemaVersion}

	// the first start takes the database over, the second one has nothing to do
	for range 2 {
		db = openDowngradeDB(t, dbPath)
		assert.Equal(t, want, downgradeVersions(t, db))
		require.NoError(t, db.Close())
	}
}

func TestGetSchemaVersion(t *testing.T) {
	cases := []struct {
		name   string
		stamps []downgradeStamp
		want   string
	}{
		{"empty table", nil, "unknown"},
		{"only invalid versions", []downgradeStamp{{"", ""}, {"not-a-version", ""}}, "unknown"},
		{"dotted version", []downgradeStamp{{"2.0.3", ""}}, "2.0.3"},
		{"dotted pre-release version", []downgradeStamp{{"2.0.3", ""}, {"3.0.0-beta3", ""}}, "3.0.0-beta3"},
		{"integer after dotted versions", []downgradeStamp{{"2.0.3", ""}, {"3.1.0", ""}, {"45", ""}}, "45"},
		{"invalid row in the middle", []downgradeStamp{{"45", ""}, {"not-a-version", ""}, {"107", ""}}, "107"},
		{"invalid last row", []downgradeStamp{{"45", ""}, {"not-a-version", ""}}, "45"},
		{"created_at in different formats", []downgradeStamp{{"2.0.3", "31.12.2024 10:00:00"}, {"45", "20260924 10:00:00"}}, "45"},
		{"lower version stored last", []downgradeStamp{{"107", "20261223 10:00:00"}, {"103", "20261224 10:00:00"}}, "103"},
		{"higher version stored first", []downgradeStamp{{"9999", "20261223 10:00:00"}, {"107", "20261224 10:00:00"}}, "107"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db, err := sql.Open(SQLite, filepath.Join(t.TempDir(), "test.sql"))
			require.NoError(t, err)
			t.Cleanup(func() { _ = db.Close() })
			require.NoError(t, metadataTable.initTable(db, SQLite))

			for _, stamp := range tc.stamps {
				addDowngradeStamp(t, db, stamp)
			}

			assert.Equal(t, tc.want, getSchemaVersion(db))
		})
	}
}
