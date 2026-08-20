package store

import (
	"database/sql"
	"fmt"
	"strings"
)

const ListPageSize = 5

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

// MainTaskExists checks whether a given id actually belongs to a main task
// (not a subtask, not nonexistent).
func MainTaskExists(db *sql.DB, mainID int) (bool, error) {
	var count int
	row := db.QueryRow(`SELECT COUNT(*) FROM tasks WHERE main_id = ? AND sub_id IS NULL`, mainID)
	if err := row.Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

// taskWhere and taskArgs build the WHERE clause (and its bound arguments)
// that pin a query to exactly one task identified by a ParsedID.
func taskWhere(p ParsedID) string {
	if p.IsSub {
		return "main_id = ? AND sub_id = ?"
	}
	return "main_id = ? AND sub_id IS NULL"
}

func taskArgs(p ParsedID) []interface{} {
	if p.IsSub {
		return []interface{}{p.MainID, p.SubID}
	}
	return []interface{}{p.MainID}
}

func GetTaskName(db *sql.DB, p ParsedID) (string, error) {
	var name string
	err := db.QueryRow(`SELECT name FROM tasks WHERE `+taskWhere(p), taskArgs(p)...).Scan(&name)
	return name, err
}

func RenameTask(db *sql.DB, p ParsedID, newName string, updatedAt string) (bool, error) {
	result, err := db.Exec(
		`UPDATE tasks SET name = ?, updated_at = ? WHERE `+taskWhere(p),
		append([]interface{}{newName, updatedAt}, taskArgs(p)...)...,
	)
	if err != nil {
		return false, err
	}
	rows, err := result.RowsAffected()
	return rows > 0, err
}

// GetTaskStatus returns the status ('pending' or 'done') of a task.
func GetTaskStatus(db *sql.DB, p ParsedID) (string, error) {
	var status string
	err := db.QueryRow(`SELECT status FROM tasks WHERE `+taskWhere(p), taskArgs(p)...).Scan(&status)
	return status, err
}

func MarkDone(db *sql.DB, p ParsedID, completedAt string) (bool, error) {
	result, err := db.Exec(
		`UPDATE tasks SET status = 'done', completed_at = ?, updated_at = ? WHERE `+taskWhere(p),
		append([]interface{}{completedAt, completedAt}, taskArgs(p)...)...,
	)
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
func RestoreTask(db *sql.DB, p ParsedID, updatedAt string) (bool, error) {
	result, err := db.Exec(
		`UPDATE tasks SET status = 'pending', completed_at = NULL, updated_at = ? WHERE `+taskWhere(p),
		append([]interface{}{updatedAt}, taskArgs(p)...)...,
	)
	if err != nil {
		return false, err
	}
	rows, err := result.RowsAffected()
	return rows > 0, err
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

// TaskView is a task row as rendered by the CLI.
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

// fetchTasks runs a tasks-table query with the given WHERE clause (and args),
// always ordered by creation order.
func fetchTasks(db *sql.DB, where string, args ...interface{}) ([]TaskView, error) {
	query := `SELECT main_id, sub_id, name, status, created_at, updated_at, completed_at
	          FROM tasks WHERE ` + where + ` ORDER BY created_at ASC, row_id ASC`
	return scanTasks(db, query, args...)
}

// scanTasks runs an arbitrary tasks-table SELECT and turns the rows into
// TaskViews (filling IsSub/SubID from the nullable sub_id column).
func scanTasks(db *sql.DB, query string, args ...interface{}) ([]TaskView, error) {
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []TaskView
	for rows.Next() {
		var t TaskView
		var subID sql.NullInt64
		if err := rows.Scan(&t.MainID, &subID, &t.Name, &t.Status, &t.CreatedAt, &t.UpdatedAt, &t.CompletedAt); err != nil {
			return nil, err
		}
		if subID.Valid {
			t.SubID = int(subID.Int64)
			t.IsSub = true
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

// AllTasksTree returns all main tasks (in creation order) with their subtasks
// (also in creation order) nested under each.
func AllTasksTree(db *sql.DB) ([]TaskView, map[int][]TaskView, error) {
	mains, err := fetchTasks(db, "sub_id IS NULL")
	if err != nil {
		return nil, nil, err
	}

	subs, err := fetchTasks(db, "sub_id IS NOT NULL")
	if err != nil {
		return nil, nil, err
	}

	subsByMain := make(map[int][]TaskView)
	for _, s := range subs {
		subsByMain[s.MainID] = append(subsByMain[s.MainID], s)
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

	mains, err := scanTasks(
		db,
		`SELECT main_id, sub_id, name, status, created_at, updated_at, completed_at FROM tasks
		 WHERE sub_id IS NULL ORDER BY created_at ASC, row_id ASC LIMIT ? OFFSET ?`,
		pageSize, offset,
	)
	if err != nil {
		return nil, nil, 0, err
	}

	var mainIDs []int
	for _, m := range mains {
		mainIDs = append(mainIDs, m.MainID)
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

		subs, err := scanTasks(db, query, args...)
		if err != nil {
			return nil, nil, 0, err
		}
		for _, s := range subs {
			subsByMain[s.MainID] = append(subsByMain[s.MainID], s)
		}
	}

	return mains, subsByMain, total, nil
}

// ListOpts configures the filter for ListTasks.
type ListOpts struct {
	Status   string // "" = all, "pending", "done"
	ParentID *int   // nil = main tasks, non-nil = subtasks of that parent
}

// ListTasks returns a flat, paginated slice of tasks matching the filter.
func ListTasks(db *sql.DB, opts ListOpts, page, pageSize int) ([]TaskView, int, error) {
	where := `sub_id IS NULL`
	var args []interface{}

	if opts.ParentID != nil {
		where = `sub_id IS NOT NULL AND main_id = ?`
		args = append(args, *opts.ParentID)
	}

	if opts.Status != "" {
		where += ` AND status = ?`
		args = append(args, opts.Status)
	}

	var total int
	countRow := db.QueryRow(`SELECT COUNT(*) FROM tasks WHERE `+where, args...)
	if err := countRow.Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	dataQuery := `SELECT main_id, sub_id, name, status, created_at, updated_at, completed_at
	              FROM tasks WHERE ` + where + ` ORDER BY created_at ASC, row_id ASC LIMIT ? OFFSET ?`

	dataArgs := append(args, pageSize, offset)
	tasks, err := scanTasks(db, dataQuery, dataArgs...)
	if err != nil {
		return nil, 0, err
	}

	return tasks, total, nil
}
