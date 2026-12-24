package driver

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/vsimakhin/web-logbook/internal/models"
)

func seedLegacyCustomFieldsDB(t *testing.T, dsn string, stampedVersion string) {
	t.Helper()

	db, err := OpenDB(SQLite, dsn)
	if err != nil {
		t.Fatalf("OpenDB seed failed: %v", err)
	}
	defer db.Close()

	stmts := []string{
		`DROP TABLE custom_fields`,
		`CREATE TABLE custom_fields (
			uuid TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			category TEXT NOT NULL DEFAULT 'Custom',
			type TEXT NOT NULL,
			stats_function TEXT NOT NULL,
			size_xs INTEGER NOT NULL,
			size_md INTEGER NOT NULL,
			size_lg INTEGER NOT NULL,
			display_order INTEGER NOT NULL,
			pdf_header TEXT NOT NULL DEFAULT '',
			pdf_category TEXT NOT NULL DEFAULT ''
		)`,
		`INSERT INTO custom_fields (
			uuid, name, description, category, type, stats_function,
			size_xs, size_md, size_lg, display_order, pdf_header, pdf_category
		) VALUES (
			'existing-uuid', 'Legacy Field', 'Existing description', 'Custom', 'text', 'none',
			12, 6, 4, 1, 'HDR', 'CAT'
		)`,
		`DELETE FROM metadata`,
		`INSERT INTO metadata (version, created_at) VALUES ('` + stampedVersion + `', '20260101 00:00:00')`,
	}

	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("seed statement %q failed: %v", stmt, err)
		}
	}
}

func TestLegacyCustomFieldsColumnsDropped(t *testing.T) {
	versions := []string{"45", "103", "105", "107"}
	legacyCols := []string{"size_xs", "size_md", "size_lg", "display_order"}

	for _, ver := range versions {
		t.Run("from_schema_"+ver, func(t *testing.T) {
			dsn := filepath.Join(t.TempDir(), "test.sql")
			seedLegacyCustomFieldsDB(t, dsn, ver)

			db, err := OpenDB(SQLite, dsn)
			if err != nil {
				t.Fatalf("OpenDB upgrade from %s failed: %v", ver, err)
			}
			defer db.Close()

			existing, err := customFieldsTable.getExistingColumns(context.Background(), db, SQLite)
			if err != nil {
				t.Fatalf("getExistingColumns failed: %v", err)
			}
			for _, col := range legacyCols {
				if existing[col] {
					t.Errorf("expected legacy column %q to be dropped", col)
				}
			}

			if got := getSchemaVersion(db); got != schemaVersion {
				t.Errorf("schema version = %q, want %q", got, schemaVersion)
			}

			m := models.DBModel{DB: db}
			err = m.InsertCustomField(models.CustomField{
				UUID:          "new-uuid",
				Name:          "New Field",
				Description:   "New description",
				Category:      "Custom",
				Type:          "text",
				StatsFunction: "none",
				PDFHeader:     "NEW",
				PDFCategory:   "CAT",
			})
			if err != nil {
				t.Fatalf("InsertCustomField after upgrade failed: %v", err)
			}

			fields, err := m.GetCustomFields()
			if err != nil {
				t.Fatalf("GetCustomFields failed: %v", err)
			}
			if len(fields) != 2 {
				t.Fatalf("len(GetCustomFields) = %d, want 2", len(fields))
			}
			if fields[0].UUID != "existing-uuid" || fields[0].Name != "Legacy Field" {
				t.Errorf("existing row altered: %+v", fields[0])
			}
		})
	}
}

func TestFreshDBAndRepeatedStart(t *testing.T) {
	dsn := filepath.Join(t.TempDir(), "fresh.sql")

	db1, err := OpenDB(SQLite, dsn)
	if err != nil {
		t.Fatalf("first OpenDB failed: %v", err)
	}
	if got := getSchemaVersion(db1); got != schemaVersion {
		t.Fatalf("schema version = %q, want %q", got, schemaVersion)
	}
	db1.Close()

	db2, err := OpenDB(SQLite, dsn)
	if err != nil {
		t.Fatalf("second OpenDB failed: %v", err)
	}
	defer db2.Close()

	if got := getSchemaVersion(db2); got != schemaVersion {
		t.Errorf("schema version after restart = %q, want %q", got, schemaVersion)
	}

	m := models.DBModel{DB: db2}
	if err := m.InsertCustomField(models.CustomField{
		UUID:          "fresh-uuid",
		Name:          "Fresh Field",
		Category:      "Custom",
		Type:          "text",
		StatsFunction: "none",
	}); err != nil {
		t.Fatalf("InsertCustomField on fresh DB failed: %v", err)
	}

	var count int
	if err := db2.QueryRow(`SELECT COUNT(*) FROM custom_fields`).Scan(&count); err != nil {
		t.Fatalf("count custom_fields failed: %v", err)
	}
	if count != 1 {
		t.Errorf("custom_fields count = %d, want 1", count)
	}

	var _ *sql.DB = db2
}
