package driver

var (
	schemaVersion = "108"

	UUID      = ColumnType{SQLite: "TEXT", MySQL: "VARCHAR(36)"}
	DateTime  = ColumnType{SQLite: "TEXT", MySQL: "VARCHAR(32)"}
	SmallText = ColumnType{SQLite: "TEXT", MySQL: "VARCHAR(255)"}
	BigText   = ColumnType{SQLite: "TEXT", MySQL: "VARCHAR(512)"}
	FullText  = ColumnType{SQLite: "TEXT", MySQL: "TEXT"}
	SmallInt  = ColumnType{SQLite: "INTEGER", MySQL: "SMALLINT"}
	Int       = ColumnType{SQLite: "INTEGER", MySQL: "INT"}
	Real      = ColumnType{SQLite: "REAL", MySQL: "FLOAT"}
	Blob      = ColumnType{SQLite: "BLOB", MySQL: "LONGBLOB"}
	Bool      = ColumnType{SQLite: "BOOLEAN", MySQL: "BOOLEAN"}
)

var metadataTable = NewTable("metadata", "id", ColumnType{SQLite: "INTEGER", MySQL: "INT UNSIGNED AUTO_INCREMENT"},
	[]Column{
		{Name: "version", Type: ColumnType{SQLite: "VARCHAR(32)", MySQL: "VARCHAR(32)"}, Properties: "NOT NULL"},
		{Name: "created_at", Type: DateTime},
	})

var logbookTable = NewTable("logbook", "uuid", UUID,
	[]Column{
		{Name: "date", Type: DateTime, Properties: "NOT NULL"},
		{Name: "departure_place", Type: SmallText},
		{Name: "departure_time", Type: DateTime},
		{Name: "arrival_place", Type: SmallText},
		{Name: "arrival_time", Type: DateTime},
		{Name: "aircraft_model", Type: SmallText},
		{Name: "reg_name", Type: SmallText},
		{Name: "se_time", Type: SmallInt, Properties: "NOT NULL DEFAULT 0"},
		{Name: "me_time", Type: SmallInt, Properties: "NOT NULL DEFAULT 0"},
		{Name: "mcc_time", Type: SmallInt, Properties: "NOT NULL DEFAULT 0"},
		{Name: "total_time", Type: SmallInt, Properties: "NOT NULL DEFAULT 0"},
		{Name: "day_landings", Type: SmallInt, Properties: "NOT NULL DEFAULT 0"},
		{Name: "night_landings", Type: SmallInt, Properties: "NOT NULL DEFAULT 0"},
		{Name: "night_time", Type: SmallInt, Properties: "NOT NULL DEFAULT 0"},
		{Name: "ifr_time", Type: SmallInt, Properties: "NOT NULL DEFAULT 0"},
		{Name: "pic_time", Type: SmallInt, Properties: "NOT NULL DEFAULT 0"},
		{Name: "co_pilot_time", Type: SmallInt, Properties: "NOT NULL DEFAULT 0"},
		{Name: "dual_time", Type: SmallInt, Properties: "NOT NULL DEFAULT 0"},
		{Name: "instructor_time", Type: SmallInt, Properties: "NOT NULL DEFAULT 0"},
		{Name: "sim_type", Type: SmallText},
		{Name: "sim_time", Type: SmallInt, Properties: "NOT NULL DEFAULT 0"},
		{Name: "pic_name", Type: SmallText},
		{Name: "remarks", Type: FullText},
		{Name: "distance", Type: Real},
		{Name: "track", Type: Blob},
		{Name: "custom_fields", Type: FullText},
		{Name: "tags", Type: BigText, Properties: "NOT NULL DEFAULT ''"},
		{Name: "signature", Type: FullText},
		{Name: "new_pdf_page", Type: Bool, Properties: "NOT NULL DEFAULT FALSE"},
	})

var airportsTable = NewTable("airports", "icao", SmallText,
	[]Column{
		{Name: "icao", Type: SmallText, Properties: "NOT NULL"},
		{Name: "iata", Type: SmallText, Index: true},
		{Name: "name", Type: SmallText},
		{Name: "city", Type: SmallText},
		{Name: "country", Type: SmallText},
		{Name: "elevation", Type: SmallInt},
		{Name: "lat", Type: Real},
		{Name: "lon", Type: Real},
	})

var customAirportsTable = NewTable("airports_custom", "name", SmallText, // icao/iata code, keeping "name" for back compatibility
	[]Column{
		{Name: "full_name", Type: SmallText, Properties: "NOT NULL DEFAULT ''"},
		{Name: "city", Type: SmallText},
		{Name: "country", Type: SmallText},
		{Name: "elevation", Type: SmallInt},
		{Name: "lat", Type: Real},
		{Name: "lon", Type: Real},
	})

var settingsTable = NewTable("settings2", "id", SmallInt,
	[]Column{
		{Name: "settings", Type: FullText},
	})

var licensingTable = NewTable("licensing", "uuid", UUID,
	[]Column{
		{Name: "category", Type: SmallText},
		{Name: "name", Type: SmallText},
		{Name: "number", Type: SmallText},
		{Name: "issued", Type: DateTime},
		{Name: "valid_from", Type: DateTime},
		{Name: "valid_until", Type: DateTime},
		{Name: "document_name", Type: BigText},
		{Name: "document", Type: Blob},
		{Name: "remarks", Type: FullText},
	})

var attachmentsTable = NewTable("attachments", "uuid", UUID,
	[]Column{
		{Name: "record_id", Type: UUID},
		{Name: "document_name", Type: BigText},
		{Name: "document", Type: Blob},
	})

var tokensTable = NewTable("tokens", "id", ColumnType{SQLite: "INTEGER", MySQL: "INT UNSIGNED AUTO_INCREMENT"},
	[]Column{
		{Name: "username", Type: UUID, Properties: "NOT NULL", Index: true},
		{Name: "token", Type: BigText, Properties: "NOT NULL"},
		{Name: "created_at", Type: DateTime, Properties: "NOT NULL"},
	})

var apiKeysTable = NewTable("api_keys", "uuid", UUID,
	[]Column{
		{Name: "name", Type: SmallText, Properties: "NOT NULL"},
		{Name: "key_hash", Type: SmallText, Properties: "NOT NULL", Index: true},
		{Name: "key_prefix", Type: SmallText, Properties: "NOT NULL"},
		{Name: "scope", Type: SmallText, Properties: "NOT NULL"},
		{Name: "created_at", Type: DateTime, Properties: "NOT NULL"},
		{Name: "last_used_at", Type: DateTime},
	})

var aircraftsTable = NewTable("aircrafts", "reg_name", SmallText,
	[]Column{
		{Name: "aircraft_model", Type: SmallText, Properties: "NOT NULL"},
		{Name: "custom_categories", Type: BigText, Properties: "NOT NULL DEFAULT ''"},
	})

var aircraftCategoriesTable = NewTable("aircraft_categories", "model", SmallText,
	[]Column{
		{Name: "categories", Type: BigText, Properties: "NOT NULL"},
		{Name: "time_fields_auto_fill", Type: FullText},
	})

var currencyTable = NewTable("currency", "uuid", UUID,
	[]Column{
		{Name: "name", Type: SmallText, Properties: "NOT NULL"},
		{Name: "metric", Type: SmallText, Properties: "NOT NULL"},
		{Name: "target_value", Type: Int, Properties: "NOT NULL"},
		{Name: "time_frame_unit", Type: SmallText, Properties: "NOT NULL"},
		{Name: "time_frame_value", Type: Int, Properties: "NOT NULL"},
		{Name: "time_frame_since", Type: DateTime, Properties: "NOT NULL DEFAULT ''"},
		{Name: "comparison", Type: SmallText, Properties: "NOT NULL"},
		{Name: "filters", Type: FullText}, // category filter
		{Name: "aircraft_types", Type: FullText},
		{Name: "sub_metrics", Type: FullText},
	})

var customFieldsTable = NewTable("custom_fields", "uuid", UUID,
	[]Column{
		{Name: "name", Type: SmallText, Properties: "NOT NULL"},
		{Name: "description", Type: SmallText, Properties: "NOT NULL DEFAULT ''"},
		{Name: "category", Type: SmallText, Properties: "NOT NULL DEFAULT 'Custom'"},
		{Name: "type", Type: SmallText, Properties: "NOT NULL"},
		{Name: "stats_function", Type: SmallText, Properties: "NOT NULL"},
		{Name: "pdf_header", Type: SmallText, Properties: "NOT NULL DEFAULT ''"},
		{Name: "pdf_category", Type: SmallText, Properties: "NOT NULL DEFAULT ''"},
	}).WithRemovedColumns("size_xs", "size_md", "size_lg", "display_order")

var personsTable = NewTable("persons", "uuid", UUID,
	[]Column{
		{Name: "first_name", Type: SmallText, Properties: "NOT NULL"},
		{Name: "middle_name", Type: SmallText, Properties: "NOT NULL"},
		{Name: "last_name", Type: SmallText, Properties: "NOT NULL"},
		{Name: "phone", Type: SmallText, Properties: "NOT NULL DEFAULT ''"},
		{Name: "email", Type: SmallText, Properties: "NOT NULL DEFAULT ''"},
		{Name: "remarks", Type: BigText, Properties: "NOT NULL DEFAULT ''"},
	})

// TODO: currently the table has an index of uuid. But this is not necessary as
// person_uuid + log_uuid together can function as an index (also unique). But
// current setup doesn't allow that as-is. For now the uuid is just generated on
// the fly and then never used again.
var personToLogTable = NewTable("person_to_log", "uuid", UUID,
	[]Column{
		{Name: "person_uuid", Type: UUID, Properties: "NOT NULL"},
		{Name: "log_uuid", Type: UUID, Properties: "NOT NULL"},
		{Name: "role", Type: SmallText, Properties: "NOT NULL"},
	})

var logbookView = NewView("logbook_view",
	SQLQuery{
		SQLite: `
			WITH base AS (
				SELECT
					uuid,
					date,
					ROW_NUMBER() OVER (ORDER BY date, departure_time) AS rn,
					departure_place, departure_time, arrival_place, arrival_time,
					aircraft_model, reg_name, se_time, me_time, mcc_time, total_time,
					IFNULL(NULLIF(day_landings, ''), 0) as day_landings,
					IFNULL(NULLIF(night_landings, ''), 0) as night_landings,
					night_time, ifr_time, pic_time, co_pilot_time, dual_time,
					instructor_time, sim_type, sim_time, pic_name, remarks,
					IFNULL(distance, 0) distance,
					track,
					IFNULL(custom_fields, '{}') as custom_fields,
					CASE WHEN track IS NULL THEN 0 ELSE 1 END AS has_track,
					IFNULL(ac.cnt, 0) AS attachments_count,
					IFNULL(tags, '') AS tags, IFNULL(signature, '') AS signature,
					IFNULL(new_pdf_page, 0) AS new_pdf_page
				FROM logbook
				LEFT JOIN (
					SELECT record_id, COUNT(*) AS cnt FROM attachments GROUP BY record_id
				) ac ON ac.record_id = logbook.uuid
			)
			SELECT
				*,
				IFNULL(LAG(uuid) OVER (ORDER BY date, departure_time), '') AS prev_uuid,
				IFNULL(LEAD(uuid) OVER (ORDER BY date, departure_time), '') AS next_uuid
			FROM base
			`,
		MySQL: `
			WITH base AS (
				SELECT
					uuid,
					date,
					ROW_NUMBER() OVER (ORDER BY date, departure_time) AS rn,
					departure_place, departure_time, arrival_place, arrival_time,
					aircraft_model, reg_name, se_time, me_time, mcc_time, total_time,
					IFNULL(day_landings, 0) as day_landings,
					IFNULL(night_landings, 0) as night_landings,
					night_time, ifr_time, pic_time, co_pilot_time, dual_time,
					instructor_time, sim_type, sim_time, pic_name, remarks,
					IFNULL(distance, 0) distance, track, IFNULL(custom_fields, '{}') as custom_fields,
					CASE WHEN track IS NULL THEN 0 ELSE 1 END AS has_track,
					IFNULL(ac.cnt, 0) AS attachments_count,
					IFNULL(tags, '') AS tags, IFNULL(signature, '') AS signature,
					IFNULL(new_pdf_page, FALSE) AS new_pdf_page
				FROM logbook
				LEFT JOIN (
					SELECT record_id, COUNT(*) AS cnt FROM attachments GROUP BY record_id
				) ac ON ac.record_id = logbook.uuid
			)
			SELECT
				*,
				IFNULL(LAG(uuid) OVER (ORDER BY date, departure_time), '') AS prev_uuid,
				IFNULL(LEAD(uuid) OVER (ORDER BY date, departure_time), '') AS next_uuid
			FROM base
		`,
	},
)

var airportsView = NewView("airports_view",
	SQLQuery{
		SQLite: `
			SELECT icao, iata, name, city, country, elevation, lat, lon FROM airports
			UNION
			SELECT UPPER(name) as icao, UPPER(name) as iata, full_name, city, country, elevation, lat, lon FROM airports_custom
			`,
		MySQL: `
			SELECT icao, iata, name, city, country, elevation, lat, lon FROM airports
			UNION
			SELECT UPPER(name) as icao, UPPER(name) as iata, full_name, city, country, elevation, lat, lon FROM airports_custom
			`,
	},
)

var aircraftsView = NewView("aircrafts_view",
	SQLQuery{
		SQLite: `SELECT
					a.reg_name,
					a.aircraft_model,
					TRIM(
						TRIM(
							IFNULL(ac.categories, '')
						) ||
						CASE
							WHEN ac.categories IS NOT NULL AND ac.categories <> ''
								AND a.custom_categories <> '' THEN ', ' || a.custom_categories
							WHEN (ac.categories IS NULL OR ac.categories = '')
								AND a.custom_categories <> '' THEN a.custom_categories
							ELSE ''
						END
					) AS categories,
					IFNULL(ac.categories,'') AS model_categories,
					a.custom_categories,
					SUM(l.total_time) AS total_time
				FROM aircrafts a
				LEFT JOIN aircraft_categories ac ON a.aircraft_model = ac.model
				LEFT JOIN logbook l on a.reg_name = l.reg_name
				GROUP BY a.reg_name, a.aircraft_model, ac.categories, a.custom_categories
				ORDER BY a.aircraft_model, a.reg_name`,
		MySQL: `SELECT 
					a.reg_name,
					a.aircraft_model,
					TRIM(
						CONCAT(
							IFNULL(ac.categories, ''),
							CASE
								WHEN ac.categories IS NOT NULL AND ac.categories <> ''
									AND a.custom_categories <> '' THEN CONCAT(', ', a.custom_categories)
								WHEN (ac.categories IS NULL OR ac.categories = '')
									AND a.custom_categories <> '' THEN a.custom_categories
								ELSE ''
							END
						)
					) AS categories,
					IFNULL(ac.categories,'') AS model_categories,
					a.custom_categories,
					SUM(l.total_time) AS total_time
				FROM aircrafts a
				LEFT JOIN aircraft_categories ac ON a.aircraft_model = ac.model
				LEFT JOIN logbook l on a.reg_name = l.reg_name
				GROUP BY a.reg_name, a.aircraft_model, ac.categories, a.custom_categories
				ORDER BY a.aircraft_model, a.reg_name`,
	},
)

var attachmentsView = NewView("attachments_view",
	SQLQuery{
		SQLite: `SELECT 
					a.uuid,
					a.record_id,
					a.document_name,
					a.document,
					ROUND(LENGTH(a.document)/1024, 0) AS document_size,
					IFNULL(l.date, '') AS flight_date,
					CASE
						WHEN l.departure_place IS NOT NULL AND l.departure_place <> ''
						THEN CONCAT(
							IFNULL(l.departure_place, ''),
							' ',
							IFNULL(l.departure_time, ''),
							' - ',
							IFNULL(l.arrival_place, ''),
							' ',
							IFNULL(l.arrival_time, '')
						)
						ELSE ''
					END AS flight_info
				FROM attachments a
				LEFT JOIN logbook l ON l.uuid = a.record_id`,
		MySQL: `SELECT 
					a.uuid,
					a.record_id,
					a.document_name,
					a.document,
					ROUND(LENGTH(a.document)/1024, 0) AS document_size,
					IFNULL(l.date, '') AS flight_date,
					CASE
						WHEN l.departure_place IS NOT NULL AND l.departure_place <> ''
						THEN CONCAT(
							IFNULL(l.departure_place, ''),
							' ',
							IFNULL(l.departure_time, ''),
							' - ',
							IFNULL(l.arrival_place, ''),
							' ',
							IFNULL(l.arrival_time, '')
						)
						ELSE ''
					END AS flight_info
				FROM attachments a
				LEFT JOIN logbook l ON l.uuid = a.record_id`,
	},
)
