package store

import "database/sql"

// GetCurrentMainID returns the main task id currently "set" as context,
// or (0, false) if no context is set (i.e. we're at root level).
func GetCurrentMainID(db *sql.DB) (int, bool, error) {
	var current sql.NullInt64
	row := db.QueryRow(`SELECT current_main_id FROM state WHERE id = 1`)
	err := row.Scan(&current)
	if err != nil {
		return 0, false, err
	}
	if !current.Valid {
		return 0, false, nil
	}
	return int(current.Int64), true, nil
}

func SetCurrentMainID(db *sql.DB, mainID int) error {
	_, err := db.Exec(`UPDATE state SET current_main_id = ? WHERE id = 1`, mainID)
	return err
}

func ClearCurrentMainID(db *sql.DB) error {
	_, err := db.Exec(`UPDATE state SET current_main_id = NULL WHERE id = 1`)
	return err
}
