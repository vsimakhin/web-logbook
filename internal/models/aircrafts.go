package models

import (
	"encoding/json"
)

func (m *DBModel) GenerateAircraftTable() (err error) {
	ctx, cancel := m.ContextWithDefaultTimeout()
	defer cancel()

	// let's make it in transaction
	tx, err := m.DB.Begin()
	if err != nil {
		return err
	}

	// first insert to the table missing reg numbers
	query := `INSERT INTO aircrafts (reg_name, aircraft_model)
		SELECT lv.reg_name, MIN(lv.aircraft_model)
		FROM logbook_view lv
		WHERE lv.aircraft_model <> ''
			AND lv.reg_name IS NOT NULL
			AND lv.reg_name <> ''
		GROUP BY lv.reg_name
		HAVING lv.reg_name NOT IN (SELECT reg_name FROM aircrafts)`
	_, err = tx.ExecContext(ctx, query)
	if err != nil {
		tx.Rollback()
		return err
	}

	// remove aircrafts which are not in the logbook anymore
	query = `DELETE FROM aircrafts
		WHERE reg_name NOT IN (
			SELECT DISTINCT lv.reg_name
			FROM logbook_view lv
			WHERE lv.reg_name IS NOT NULL AND lv.reg_name <> ''
		)`
	_, err = tx.ExecContext(ctx, query)
	if err != nil {
		tx.Rollback()
		return err
	}

	// update aircraft types if they were modified, but keep a type which is still
	// used by at least one flight of this registration. If none of its flights has
	// a type, MIN is NULL, the first condition is not true and the type stays as is
	query = `UPDATE aircrafts
		SET aircraft_model = (
			SELECT MIN(lv.aircraft_model)
			FROM logbook_view lv
			WHERE lv.aircraft_model <> ''
				AND lv.reg_name IS NOT NULL
				AND lv.reg_name <> ''
				AND lv.reg_name = aircrafts.reg_name
		)
		WHERE aircraft_model <> (
			SELECT MIN(lv.aircraft_model)
			FROM logbook_view lv
			WHERE lv.aircraft_model <> ''
				AND lv.reg_name IS NOT NULL
				AND lv.reg_name <> ''
				AND lv.reg_name = aircrafts.reg_name
		)
		AND NOT EXISTS (
			SELECT 1
			FROM logbook_view lv
			WHERE lv.aircraft_model <> ''
				AND lv.reg_name = aircrafts.reg_name
				AND lv.aircraft_model = aircrafts.aircraft_model
		);`
	_, err = tx.ExecContext(ctx, query)
	if err != nil {
		tx.Rollback()
		return err
	}

	// update aircraft categories table
	query = `INSERT INTO aircraft_categories (model, categories)
		SELECT DISTINCT lv.aircraft_model, ''
		FROM logbook_view lv
			LEFT JOIN aircraft_categories ac ON lv.aircraft_model = ac.model
		WHERE lv.aircraft_model <> ''
			AND ac.model IS NULL`
	_, err = tx.ExecContext(ctx, query)
	if err != nil {
		tx.Rollback()
		return err
	}

	// commit transaction
	err = tx.Commit()
	return err
}

func (m *DBModel) GetAircraftModelsCategories() (categories []Category, err error) {
	ctx, cancel := m.ContextWithDefaultTimeout()
	defer cancel()

	query := `
		SELECT
			model, categories, IFNULL(time_fields_auto_fill, '') AS time_fields_auto_fill,
			SUM(total_time) AS total_time
		FROM aircraft_categories
		INNER JOIN logbook_view lv ON aircraft_categories.model = lv.aircraft_model
		GROUP BY model, categories, time_fields_auto_fill
		ORDER BY model`
	rows, err := m.DB.QueryContext(ctx, query)
	if err != nil {
		return categories, err
	}
	defer rows.Close()

	for rows.Next() {
		var cat Category
		var autoFill string
		if err = rows.Scan(&cat.Model, &cat.Category, &autoFill, &cat.TotalTime); err != nil {
			return categories, err
		}
		if autoFill != "" {
			if err = json.Unmarshal([]byte(autoFill), &cat.TimeFieldsAutoFill); err != nil {
				return categories, err
			}
		}
		categories = append(categories, cat)
	}
	if err = rows.Err(); err != nil {
		return categories, err
	}

	return categories, nil
}

func (m *DBModel) GetAircrafts() (aircrafts []Aircraft, err error) {
	ctx, cancel := m.ContextWithDefaultTimeout()
	defer cancel()

	query := `SELECT 
				reg_name, aircraft_model, categories, model_categories, custom_categories,
				total_time
			FROM aircrafts_view av`
	rows, err := m.DB.QueryContext(ctx, query)
	if err != nil {
		return aircrafts, err
	}
	defer rows.Close()

	for rows.Next() {
		var ac Aircraft
		if err = rows.Scan(&ac.Reg, &ac.Model, &ac.Category, &ac.ModelCategory, &ac.CustomCategory, &ac.TotalTime); err != nil {
			return aircrafts, err
		}
		aircrafts = append(aircrafts, ac)
	}
	if err = rows.Err(); err != nil {
		return aircrafts, err
	}

	return aircrafts, nil
}

func (m *DBModel) UpdateAircraftModelsCategories(category Category) (err error) {
	ctx, cancel := m.ContextWithDefaultTimeout()
	defer cancel()

	autoFill, _ := json.Marshal(category.TimeFieldsAutoFill)
	query := `UPDATE aircraft_categories
		SET categories = ?, time_fields_auto_fill = ?
		WHERE model = ?`
	_, err = m.DB.ExecContext(ctx, query, category.Category, autoFill, category.Model)

	return nil
}

func (m *DBModel) GetAircraft(reg string) (aircraft Aircraft, err error) {
	ctx, cancel := m.ContextWithDefaultTimeout()
	defer cancel()
	query := `SELECT
				reg_name, aircraft_model, categories, model_categories, custom_categories
			FROM aircrafts_view
			WHERE reg_name = ?`
	row := m.DB.QueryRowContext(ctx, query, reg)

	err = row.Scan(&aircraft.Reg, &aircraft.Model, &aircraft.Category, &aircraft.ModelCategory, &aircraft.CustomCategory)
	return aircraft, err
}

func (m *DBModel) UpdateAircraft(aircraft Aircraft) (err error) {
	ctx, cancel := m.ContextWithDefaultTimeout()
	defer cancel()

	// get existing aircraft
	existingAircraft, err := m.GetAircraft(aircraft.Reg)
	if err != nil {
		return err
	}

	// update aircraft record
	query := `UPDATE aircrafts
		SET custom_categories = ?, aircraft_model = ?
		WHERE reg_name = ?`
	_, err = m.DB.ExecContext(ctx, query, aircraft.CustomCategory, aircraft.Model, aircraft.Reg)

	// if aircraft model was changed, update logbook records
	if err == nil && existingAircraft.Model != aircraft.Model {
		query = `UPDATE logbook
			SET aircraft_model = ?
			WHERE aircraft_model = ? AND reg_name = ?`
		_, err = m.DB.ExecContext(ctx, query, aircraft.Model, existingAircraft.Model, aircraft.Reg)
	}
	return err
}
