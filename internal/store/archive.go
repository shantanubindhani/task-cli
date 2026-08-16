package store

import (
	"database/sql"
	"fmt"
)

const ReportPageSize = 10

// ArchiveTask moves a single task row (by ParsedID) into the archive table,
// then deletes it from tasks.
func ArchiveTask(db *sql.DB, p ParsedID, deletedAt string) error {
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

	row := tx.QueryRow(
		`SELECT main_id, sub_id, name, status, created_at, completed_at FROM tasks WHERE `+taskWhere(p),
		taskArgs(p)...,
	)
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

	_, err = tx.Exec(`DELETE FROM tasks WHERE `+taskWhere(p), taskArgs(p)...)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// ReportEntry represents one completed task for reporting purposes.
type ReportEntry struct {
	DisplayID   string
	Name        string
	CreatedAt   string
	CompletedAt string
	WasDeleted  bool
}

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
