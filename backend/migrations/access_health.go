package migrations

import "database/sql"

func ensureAccessHealthColumns(db *sql.DB) error {
	rows, err := db.Query("PRAGMA table_info(access)")
	if err != nil {
		return err
	}
	columns := make(map[string]bool)
	for rows.Next() {
		var cid, notNull, primaryKey int
		var name, columnType string
		var defaultValue sql.NullString
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &primaryKey); err != nil {
			rows.Close()
			return err
		}
		columns[name] = true
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}

	migrations := []struct {
		name string
		sql  string
	}{
		{"health_status", "ALTER TABLE access ADD COLUMN health_status TEXT NOT NULL DEFAULT ''"},
		{"health_test_time", "ALTER TABLE access ADD COLUMN health_test_time TEXT NOT NULL DEFAULT ''"},
		{"health_error", "ALTER TABLE access ADD COLUMN health_error TEXT NOT NULL DEFAULT ''"},
	}
	for _, migration := range migrations {
		if columns[migration.name] {
			continue
		}
		if _, err := db.Exec(migration.sql); err != nil {
			return err
		}
	}
	return nil
}
