package store

import (
	"database/sql"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE IF NOT EXISTS tasks (
	row_id      INTEGER PRIMARY KEY AUTOINCREMENT,
	main_id     INTEGER NOT NULL,
	sub_id      INTEGER,
	name        TEXT NOT NULL,
	status      TEXT NOT NULL DEFAULT 'pending',
	created_at  TEXT NOT NULL,
	updated_at  TEXT NOT NULL,
	completed_at TEXT
);

CREATE TABLE IF NOT EXISTS archive (
	row_id        INTEGER PRIMARY KEY AUTOINCREMENT,
	main_id       INTEGER NOT NULL,
	sub_id        INTEGER,
	name          TEXT NOT NULL,
	was_completed BOOLEAN NOT NULL,
	created_at    TEXT NOT NULL,
	completed_at  TEXT,
	deleted_at    TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS state (
	id               INTEGER PRIMARY KEY CHECK (id = 1),
	current_main_id  INTEGER
);

INSERT OR IGNORE INTO state (id, current_main_id) VALUES (1, NULL);
`

// InitDB opens (creating if needed) the SQLite database under the user's
// home directory and ensures the schema exists.
func InitDB() (*sql.DB, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	taskDir := filepath.Join(homeDir, ".task")
	if err := os.MkdirAll(taskDir, 0755); err != nil {
		return nil, err
	}

	dbPath := filepath.Join(taskDir, "tasks.db")

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	if err := initSchema(db); err != nil {
		return nil, err
	}

	return db, nil
}

func initSchema(db *sql.DB) error {
	_, err := db.Exec(schema)
	return err
}
