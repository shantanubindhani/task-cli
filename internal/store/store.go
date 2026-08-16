package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	_ "modernc.org/sqlite"
)

// ParsedID represents a task id from the command line, e.g. "1" or "1.2"
type ParsedID struct {
	MainID int
	SubID  int // 0 means "no subtask, this is a main task id"
	IsSub  bool
}

func ParseTaskID(raw string) (ParsedID, error) {
	parts := strings.Split(raw, ".")

	if len(parts) == 1 {
		mainID, err := strconv.Atoi(parts[0])
		if err != nil {
			return ParsedID{}, fmt.Errorf("invalid task id: %s", raw)
		}
		return ParsedID{MainID: mainID, IsSub: false}, nil
	}

	if len(parts) == 2 {
		mainID, err1 := strconv.Atoi(parts[0])
		subID, err2 := strconv.Atoi(parts[1])
		if err1 != nil || err2 != nil {
			return ParsedID{}, fmt.Errorf("invalid task id: %s", raw)
		}
		return ParsedID{MainID: mainID, SubID: subID, IsSub: true}, nil
	}

	return ParsedID{}, fmt.Errorf("invalid task id: %s", raw)
}

func InitDB() (*sql.DB, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	taskDir := filepath.Join(homeDir, ".task")
	err = os.MkdirAll(taskDir, 0755)
	if err != nil {
		return nil, err
	}

	dbPath := filepath.Join(taskDir, "tasks.db")

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	schema := `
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

	_, err = db.Exec(schema)
	if err != nil {
		return nil, err
	}

	return db, nil
}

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

func NextMainID(db *sql.DB) (int, error) {
	var next int
	row := db.QueryRow(`SELECT COALESCE(MAX(main_id), 0) + 1 FROM tasks WHERE sub_id IS NULL`)
	err := row.Scan(&next)
	return next, err
}

func NextSubID(db *sql.DB, mainID int) (int, error) {
	var next int
	row := db.QueryRow(`SELECT COALESCE(MAX(sub_id), 0) + 1 FROM tasks WHERE main_id = ? AND sub_id IS NOT NULL`, mainID)
	err := row.Scan(&next)
	return next, err
}

func InsertMainTask(db *sql.DB, mainID int, name string, createdAt string) error {
	_, err := db.Exec(
		`INSERT INTO tasks (main_id, sub_id, name, status, created_at, updated_at) VALUES (?, NULL, ?, 'pending', ?, ?)`,
		mainID, name, createdAt, createdAt,
	)
	return err
}

func InsertSubTask(db *sql.DB, mainID int, subID int, name string, createdAt string) error {
	_, err := db.Exec(
		`INSERT INTO tasks (main_id, sub_id, name, status, created_at, updated_at) VALUES (?, ?, ?, 'pending', ?, ?)`,
		mainID, subID, name, createdAt, createdAt,
	)
	return err
}

func GetMainTaskName(db *sql.DB, mainID int) (string, error) {
	var name string
	row := db.QueryRow(`SELECT name FROM tasks WHERE main_id = ? AND sub_id IS NULL`, mainID)
	err := row.Scan(&name)
	return name, err
}

func SetCurrentMainID(db *sql.DB, mainID int) error {
	_, err := db.Exec(`UPDATE state SET current_main_id = ? WHERE id = 1`, mainID)
	return err
}

func ClearCurrentMainID(db *sql.DB) error {
	_, err := db.Exec(`UPDATE state SET current_main_id = NULL WHERE id = 1`)
	return err
}

// MainTaskExists checks whether a given id actually belongs to a main task
// (not a subtask, not nonexistent).
func MainTaskExists(db *sql.DB, mainID int) (bool, error) {
	var count int
	row := db.QueryRow(`SELECT COUNT(*) FROM tasks WHERE main_id = ? AND sub_id IS NULL`, mainID)
	err := row.Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// GetTaskName returns the name of a task (main or sub) given a parsed id.
func GetTaskName(db *sql.DB, parsed ParsedID) (string, error) {
	var name string
	var err error

	if parsed.IsSub {
		err = db.QueryRow(
			`SELECT name FROM tasks WHERE main_id = ? AND sub_id = ?`,
			parsed.MainID, parsed.SubID,
		).Scan(&name)
	} else {
		err = db.QueryRow(
			`SELECT name FROM tasks WHERE main_id = ? AND sub_id IS NULL`,
			parsed.MainID,
		).Scan(&name)
	}

	return name, err
}

func RenameTask(db *sql.DB, parsed ParsedID, newName string, updatedAt string) (bool, error) {
	var result sql.Result
	var err error

	if parsed.IsSub {
		result, err = db.Exec(
			`UPDATE tasks SET name = ?, updated_at = ? WHERE main_id = ? AND sub_id = ?`,
			newName, updatedAt, parsed.MainID, parsed.SubID,
		)
	} else {
		result, err = db.Exec(
			`UPDATE tasks SET name = ?, updated_at = ? WHERE main_id = ? AND sub_id IS NULL`,
			newName, updatedAt, parsed.MainID,
		)
	}
	if err != nil {
		return false, err
	}
	rows, err := result.RowsAffected()
	return rows > 0, err
}

// GetTaskStatus returns the status ('pending' or 'done') of a task.
func GetTaskStatus(db *sql.DB, parsed ParsedID) (string, error) {
	var status string
	var err error

	if parsed.IsSub {
		err = db.QueryRow(
			`SELECT status FROM tasks WHERE main_id = ? AND sub_id = ?`,
			parsed.MainID, parsed.SubID,
		).Scan(&status)
	} else {
		err = db.QueryRow(
			`SELECT status FROM tasks WHERE main_id = ? AND sub_id IS NULL`,
			parsed.MainID,
		).Scan(&status)
	}

	return status, err
}

func MarkDone(db *sql.DB, parsed ParsedID, completedAt string) (bool, error) {
	var result sql.Result
	var err error

	if parsed.IsSub {
		result, err = db.Exec(
			`UPDATE tasks SET status = 'done', completed_at = ?, updated_at = ? WHERE main_id = ? AND sub_id = ?`,
			completedAt, completedAt, parsed.MainID, parsed.SubID,
		)
	} else {
		result, err = db.Exec(
			`UPDATE tasks SET status = 'done', completed_at = ?, updated_at = ? WHERE main_id = ? AND sub_id IS NULL`,
			completedAt, completedAt, parsed.MainID,
		)
	}
	if err != nil {
		return false, err
	}
	rows, err := result.RowsAffected()
	return rows > 0, err
}

// MarkAllSubtasksDone marks every still-open subtask under mainID as done,
// stamping them all with the same completedAt time as the parent.
func MarkAllSubtasksDone(db *sql.DB, mainID int, completedAt string) (int, error) {
	result, err := db.Exec(
		`UPDATE tasks SET status = 'done', completed_at = ?, updated_at = ?
		 WHERE main_id = ? AND sub_id IS NOT NULL AND status != 'done'`,
		completedAt, completedAt, mainID,
	)
	if err != nil {
		return 0, err
	}
	rows, err := result.RowsAffected()
	return int(rows), err
}

// SubtaskProgress returns (doneCount, totalCount) for a given main task's subtasks.
func SubtaskProgress(db *sql.DB, mainID int) (int, int, error) {
	var done, total int
	row := db.QueryRow(
		`SELECT COUNT(CASE WHEN status = 'done' THEN 1 END), COUNT(*)
		 FROM tasks WHERE main_id = ? AND sub_id IS NOT NULL`,
		mainID,
	)
	err := row.Scan(&done, &total)
	return done, total, err
}

// RestoreTask sets a task back to pending, clearing its completed_at.
func RestoreTask(db *sql.DB, parsed ParsedID, updatedAt string) (bool, error) {
	var result sql.Result
	var err error

	if parsed.IsSub {
		result, err = db.Exec(
			`UPDATE tasks SET status = 'pending', completed_at = NULL, updated_at = ? WHERE main_id = ? AND sub_id = ?`,
			updatedAt, parsed.MainID, parsed.SubID,
		)
	} else {
		result, err = db.Exec(
			`UPDATE tasks SET status = 'pending', completed_at = NULL, updated_at = ? WHERE main_id = ? AND sub_id IS NULL`,
			updatedAt, parsed.MainID,
		)
	}
	if err != nil {
		return false, err
	}
	rows, err := result.RowsAffected()
	return rows > 0, err
}

// ArchiveTask moves a single task row (by ParsedID) into the archive table, then deletes it from tasks.
func ArchiveTask(db *sql.DB, parsed ParsedID, deletedAt string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() // no-op if we already committed

	var mainID int
	var subID sql.NullInt64
	var name string
	var status string
	var createdAt string
	var completedAt sql.NullString

	var row *sql.Row
	if parsed.IsSub {
		row = tx.QueryRow(
			`SELECT main_id, sub_id, name, status, created_at, completed_at FROM tasks WHERE main_id = ? AND sub_id = ?`,
			parsed.MainID, parsed.SubID,
		)
	} else {
		row = tx.QueryRow(
			`SELECT main_id, sub_id, name, status, created_at, completed_at FROM tasks WHERE main_id = ? AND sub_id IS NULL`,
			parsed.MainID,
		)
	}

	if err := row.Scan(&mainID, &subID, &name, &status, &createdAt, &completedAt); err != nil {
		return err
	}

	wasCompleted := status == "done"

	_, err = tx.Exec(
		`INSERT INTO archive (main_id, sub_id, name, was_completed, created_at, completed_at, deleted_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		mainID, subID, name, wasCompleted, createdAt, completedAt, deletedAt,
	)
	if err != nil {
		return err
	}

	if parsed.IsSub {
		_, err = tx.Exec(`DELETE FROM tasks WHERE main_id = ? AND sub_id = ?`, parsed.MainID, parsed.SubID)
	} else {
		_, err = tx.Exec(`DELETE FROM tasks WHERE main_id = ? AND sub_id IS NULL`, parsed.MainID)
	}
	if err != nil {
		return err
	}

	return tx.Commit()
}

// OpenSubtaskCount returns how many subtasks under mainID are NOT done.
func OpenSubtaskCount(db *sql.DB, mainID int) (int, error) {
	var count int
	row := db.QueryRow(
		`SELECT COUNT(*) FROM tasks WHERE main_id = ? AND sub_id IS NOT NULL AND status != 'done'`,
		mainID,
	)
	err := row.Scan(&count)
	return count, err
}

// GetSubtaskIDs returns the sub_ids of all subtasks under a main task.
func GetSubtaskIDs(db *sql.DB, mainID int) ([]int, error) {
	rows, err := db.Query(`SELECT sub_id FROM tasks WHERE main_id = ? AND sub_id IS NOT NULL`, mainID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// MostRecentTaskID returns the ParsedID of the most recently created task overall.
func MostRecentTaskID(db *sql.DB) (ParsedID, bool, error) {
	var mainID int
	var subID sql.NullInt64

	row := db.QueryRow(`SELECT main_id, sub_id FROM tasks ORDER BY created_at DESC, row_id DESC LIMIT 1`)
	err := row.Scan(&mainID, &subID)
	if err == sql.ErrNoRows {
		return ParsedID{}, false, nil
	}
	if err != nil {
		return ParsedID{}, false, err
	}

	if subID.Valid {
		return ParsedID{MainID: mainID, SubID: int(subID.Int64), IsSub: true}, true, nil
	}
	return ParsedID{MainID: mainID, IsSub: false}, true, nil
}

const ListPageSize = 5

type TaskView struct {
	MainID      int
	SubID       int
	IsSub       bool
	Name        string
	Status      string
	CreatedAt   string
	UpdatedAt   string
	CompletedAt sql.NullString
}

// AllTasksTree returns all main tasks (in creation order) with their subtasks
// (also in creation order) nested under each.
func AllTasksTree(db *sql.DB) ([]TaskView, map[int][]TaskView, error) {
	mainRows, err := db.Query(
		`SELECT main_id, name, status, created_at, updated_at, completed_at FROM tasks WHERE sub_id IS NULL ORDER BY created_at ASC, row_id ASC`,
	)
	if err != nil {
		return nil, nil, err
	}
	defer mainRows.Close()

	var mains []TaskView
	for mainRows.Next() {
		var t TaskView
		if err := mainRows.Scan(&t.MainID, &t.Name, &t.Status, &t.CreatedAt, &t.UpdatedAt, &t.CompletedAt); err != nil {
			return nil, nil, err
		}
		mains = append(mains, t)
	}
	if err := mainRows.Err(); err != nil {
		return nil, nil, err
	}

	subRows, err := db.Query(
		`SELECT main_id, sub_id, name, status, created_at, updated_at, completed_at FROM tasks WHERE sub_id IS NOT NULL ORDER BY created_at ASC, row_id ASC`,
	)
	if err != nil {
		return nil, nil, err
	}
	defer subRows.Close()

	subsByMain := make(map[int][]TaskView)
	for subRows.Next() {
		var t TaskView
		t.IsSub = true
		if err := subRows.Scan(&t.MainID, &t.SubID, &t.Name, &t.Status, &t.CreatedAt, &t.UpdatedAt, &t.CompletedAt); err != nil {
			return nil, nil, err
		}
		subsByMain[t.MainID] = append(subsByMain[t.MainID], t)
	}
	if err := subRows.Err(); err != nil {
		return nil, nil, err
	}

	return mains, subsByMain, nil
}

func CountMainTasks(db *sql.DB) (int, error) {
	var count int
	err := db.QueryRow(`SELECT COUNT(*) FROM tasks WHERE sub_id IS NULL`).Scan(&count)
	return count, err
}

// TasksTreePage returns one page of main tasks (with their subtasks nested),
// plus the total main task count for computing page info.
func TasksTreePage(db *sql.DB, page int, pageSize int) ([]TaskView, map[int][]TaskView, int, error) {
	total, err := CountMainTasks(db)
	if err != nil {
		return nil, nil, 0, err
	}

	offset := (page - 1) * pageSize

	mainRows, err := db.Query(
		`SELECT main_id, name, status, created_at, updated_at, completed_at FROM tasks WHERE sub_id IS NULL
		 ORDER BY created_at ASC, row_id ASC LIMIT ? OFFSET ?`,
		pageSize, offset,
	)
	if err != nil {
		return nil, nil, 0, err
	}
	defer mainRows.Close()

	var mains []TaskView
	var mainIDs []int
	for mainRows.Next() {
		var t TaskView
		if err := mainRows.Scan(&t.MainID, &t.Name, &t.Status, &t.CreatedAt, &t.UpdatedAt, &t.CompletedAt); err != nil {
			return nil, nil, 0, err
		}
		mains = append(mains, t)
		mainIDs = append(mainIDs, t.MainID)
	}
	if err := mainRows.Err(); err != nil {
		return nil, nil, 0, err
	}

	subsByMain := make(map[int][]TaskView)
	if len(mainIDs) > 0 {
		placeholders := make([]string, len(mainIDs))
		args := make([]interface{}, len(mainIDs))
		for i, id := range mainIDs {
			placeholders[i] = "?"
			args[i] = id
		}

		query := fmt.Sprintf(
			`SELECT main_id, sub_id, name, status, created_at, updated_at, completed_at FROM tasks
			 WHERE sub_id IS NOT NULL AND main_id IN (%s)
			 ORDER BY created_at ASC, row_id ASC`,
			strings.Join(placeholders, ","),
		)

		subRows, err := db.Query(query, args...)
		if err != nil {
			return nil, nil, 0, err
		}
		defer subRows.Close()

		for subRows.Next() {
			var t TaskView
			t.IsSub = true
			if err := subRows.Scan(&t.MainID, &t.SubID, &t.Name, &t.Status, &t.CreatedAt, &t.UpdatedAt, &t.CompletedAt); err != nil {
				return nil, nil, 0, err
			}
			subsByMain[t.MainID] = append(subsByMain[t.MainID], t)
		}
		if err := subRows.Err(); err != nil {
			return nil, nil, 0, err
		}
	}

	return mains, subsByMain, total, nil
}

// ReportEntry represents one completed task for reporting purposes.
type ReportEntry struct {
	DisplayID   string
	Name        string
	CreatedAt   string
	CompletedAt string
	WasDeleted  bool
}

const ReportPageSize = 10

// CompletedTasksSince returns completed tasks (from both live 'tasks' and 'archive')
// whose completed_at is on or after the given cutoff, newest first, paginated.
func CompletedTasksSince(db *sql.DB, cutoff string, page int, pageSize int) ([]ReportEntry, int, error) {
	query := `
	SELECT display_id, name, created_at, completed_at, was_deleted FROM (
		SELECT
			CASE WHEN sub_id IS NULL THEN CAST(main_id AS TEXT)
			     ELSE CAST(main_id AS TEXT) || '.' || CAST(sub_id AS TEXT) END AS display_id,
			name, created_at, completed_at, 0 AS was_deleted
		FROM tasks
		WHERE status = 'done' AND completed_at >= ?

		UNION ALL

		SELECT
			CASE WHEN sub_id IS NULL THEN CAST(main_id AS TEXT)
			     ELSE CAST(main_id AS TEXT) || '.' || CAST(sub_id AS TEXT) END AS display_id,
			name, created_at, completed_at, 1 AS was_deleted
		FROM archive
		WHERE was_completed = 1 AND completed_at >= ?
	)
	ORDER BY completed_at DESC
	`

	var total int
	countRow := db.QueryRow(fmt.Sprintf(`SELECT COUNT(*) FROM (%s)`, query), cutoff, cutoff)
	if err := countRow.Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	rows, err := db.Query(query+` LIMIT ? OFFSET ?`, cutoff, cutoff, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var entries []ReportEntry
	for rows.Next() {
		var e ReportEntry
		var wasDeletedInt int
		if err := rows.Scan(&e.DisplayID, &e.Name, &e.CreatedAt, &e.CompletedAt, &wasDeletedInt); err != nil {
			return nil, 0, err
		}
		e.WasDeleted = wasDeletedInt == 1
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return entries, total, nil
}
