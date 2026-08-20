package store

import (
	"database/sql"
	"fmt"
	"testing"
)

func newTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	db.SetMaxOpenConns(1) // pin to one connection so :memory: persists
	t.Cleanup(func() { db.Close() })

	if err := initSchema(db); err != nil {
		t.Fatalf("init schema: %v", err)
	}
	return db
}

func TestInsertAndReadTasks(t *testing.T) {
	db := newTestDB(t)
	now := "2026-08-16 10:00:00"

	if err := InsertMainTask(db, 1, "Launch website", now); err != nil {
		t.Fatal(err)
	}
	if err := InsertSubTask(db, 1, 1, "Write copy", now); err != nil {
		t.Fatal(err)
	}
	if err := InsertSubTask(db, 1, 2, "Design homepage", now); err != nil {
		t.Fatal(err)
	}

	name, err := GetTaskName(db, ParsedID{MainID: 1})
	if err != nil || name != "Launch website" {
		t.Fatalf("GetTaskName(main) = %q, %v; want 'Launch website'", name, err)
	}
	name, err = GetTaskName(db, ParsedID{MainID: 1, SubID: 2, IsSub: true})
	if err != nil || name != "Design homepage" {
		t.Fatalf("GetTaskName(sub) = %q, %v; want 'Design homepage'", name, err)
	}

	exists, err := MainTaskExists(db, 1)
	if err != nil || !exists {
		t.Errorf("MainTaskExists(1) = %v, %v; want true", exists, err)
	}
	exists, err = MainTaskExists(db, 2)
	if err != nil || exists {
		t.Errorf("MainTaskExists(2) = %v, %v; want false", exists, err)
	}

	next, err := NextMainID(db)
	if err != nil || next != 2 {
		t.Errorf("NextMainID = %d, %v; want 2", next, err)
	}
	next, err = NextSubID(db, 1)
	if err != nil || next != 3 {
		t.Errorf("NextSubID(1) = %d, %v; want 3", next, err)
	}
}

func TestDoneRestoreAndProgress(t *testing.T) {
	db := newTestDB(t)
	now := "2026-08-16 10:00:00"
	InsertMainTask(db, 1, "Launch website", now)
	InsertSubTask(db, 1, 1, "Write copy", now)
	InsertSubTask(db, 1, 2, "Design homepage", now)

	done, total, err := SubtaskProgress(db, 1)
	if err != nil || done != 0 || total != 2 {
		t.Fatalf("SubtaskProgress before = %d/%d, %v; want 0/2", done, total, err)
	}

	sub := ParsedID{MainID: 1, SubID: 1, IsSub: true}
	found, err := MarkDone(db, sub, "2026-08-16 11:00:00")
	if err != nil || !found {
		t.Fatalf("MarkDone(sub) = %v, %v; want true", found, err)
	}

	done, total, _ = SubtaskProgress(db, 1)
	if done != 1 || total != 2 {
		t.Errorf("SubtaskProgress after = %d/%d, want 1/2", done, total)
	}

	status, _ := GetTaskStatus(db, sub)
	if status != "done" {
		t.Errorf("sub status = %q, want 'done'", status)
	}

	cascaded, err := MarkAllSubtasksDone(db, 1, "2026-08-16 12:00:00")
	if err != nil || cascaded != 1 {
		t.Errorf("MarkAllSubtasksDone = %d, %v; want 1", cascaded, err)
	}

	found, err = MarkDone(db, ParsedID{MainID: 1}, "2026-08-16 12:00:00")
	if err != nil || !found {
		t.Fatalf("MarkDone(main) = %v, %v; want true", found, err)
	}

	restored, err := RestoreTask(db, sub, "2026-08-16 13:00:00")
	if err != nil || !restored {
		t.Fatalf("RestoreTask = %v, %v; want true", restored, err)
	}
	status, _ = GetTaskStatus(db, sub)
	if status != "pending" {
		t.Errorf("sub status after restore = %q, want 'pending'", status)
	}
}

func TestRenameTask(t *testing.T) {
	db := newTestDB(t)
	InsertMainTask(db, 1, "Launch website", "2026-08-16 10:00:00")

	found, err := RenameTask(db, ParsedID{MainID: 1}, "Relaunch website", "2026-08-16 11:00:00")
	if err != nil || !found {
		t.Fatalf("RenameTask = %v, %v; want true", found, err)
	}

	name, _ := GetTaskName(db, ParsedID{MainID: 1})
	if name != "Relaunch website" {
		t.Errorf("name after rename = %q, want 'Relaunch website'", name)
	}

	found, err = RenameTask(db, ParsedID{MainID: 999}, "Nope", "2026-08-16 11:00:00")
	if err != nil || found {
		t.Errorf("RenameTask(nonexistent) = %v, %v; want false", found, err)
	}
}

func TestState(t *testing.T) {
	db := newTestDB(t)

	id, ok, err := GetCurrentMainID(db)
	if err != nil || ok {
		t.Fatalf("initial state = %d, %v, %v; want ok=false", id, ok, err)
	}

	if err := SetCurrentMainID(db, 7); err != nil {
		t.Fatal(err)
	}
	id, ok, err = GetCurrentMainID(db)
	if err != nil || !ok || id != 7 {
		t.Fatalf("after set = %d, %v, %v; want 7, true", id, ok, err)
	}

	if err := ClearCurrentMainID(db); err != nil {
		t.Fatal(err)
	}
	id, ok, err = GetCurrentMainID(db)
	if err != nil || ok {
		t.Fatalf("after clear = %d, %v, %v; want ok=false", id, ok, err)
	}
}

func TestArchiveAndReport(t *testing.T) {
	db := newTestDB(t)
	now := "2026-08-16 10:00:00"
	InsertMainTask(db, 1, "Launch website", now)
	InsertSubTask(db, 1, 1, "Write copy", now)

	sub := ParsedID{MainID: 1, SubID: 1, IsSub: true}
	MarkDone(db, sub, "2026-08-16 11:00:00")

	main := ParsedID{MainID: 1}
	MarkDone(db, main, "2026-08-16 12:00:00")
	if err := ArchiveTask(db, main, "2026-08-16 13:00:00"); err != nil {
		t.Fatalf("ArchiveTask: %v", err)
	}

	if _, err := GetTaskName(db, main); err != sql.ErrNoRows {
		t.Errorf("GetTaskName after archive = %v, want sql.ErrNoRows", err)
	}

	entries, total, err := CompletedTasksSince(db, "2026-08-16 00:00:00", 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(entries) != 2 {
		t.Fatalf("report total = %d, entries = %d; want 2, 2", total, len(entries))
	}

	e := entries[0]
	if e.DisplayID != "1" || e.Name != "Launch website" || !e.WasDeleted {
		t.Errorf("report[0] = %+v, want archived main task 1", e)
	}
}

func TestArchiveBlocksRemovalFromReport(t *testing.T) {
	db := newTestDB(t)
	InsertMainTask(db, 1, "Pending task", "2026-08-16 10:00:00")

	if err := ArchiveTask(db, ParsedID{MainID: 1}, "2026-08-16 11:00:00"); err != nil {
		t.Fatal(err)
	}

	entries, total, err := CompletedTasksSince(db, "2026-08-16 00:00:00", 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if total != 0 || len(entries) != 0 {
		t.Errorf("report total = %d, entries = %d; want 0, 0 (task was never completed)", total, len(entries))
	}
}

func TestTasksTreePage(t *testing.T) {
	db := newTestDB(t)
	now := "2026-08-16 10:00:00"
	for i := 1; i <= 3; i++ {
		if err := InsertMainTask(db, i, fmt.Sprintf("Task %d", i), now); err != nil {
			t.Fatal(err)
		}
	}
	InsertSubTask(db, 1, 1, "sub of 1", now)
	InsertSubTask(db, 1, 2, "sub of 1", now)

	mains, subs, total, err := TasksTreePage(db, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if total != 3 || len(mains) != 2 {
		t.Fatalf("page 1: total = %d, mains = %d; want 3, 2", total, len(mains))
	}
	if len(subs[mains[0].MainID]) != 2 {
		t.Errorf("page 1 subs of first main = %d, want 2", len(subs[mains[0].MainID]))
	}

	mains, _, total, err = TasksTreePage(db, 2, 2)
	if err != nil {
		t.Fatal(err)
	}
	if total != 3 || len(mains) != 1 {
		t.Errorf("page 2: total = %d, mains = %d; want 3, 1", total, len(mains))
	}
}

func TestMostRecentTaskID(t *testing.T) {
	db := newTestDB(t)
	InsertMainTask(db, 1, "First", "2026-08-16 10:00:00")
	InsertMainTask(db, 2, "Second", "2026-08-16 11:00:00")

	id, found, err := MostRecentTaskID(db)
	if err != nil || !found {
		t.Fatalf("MostRecentTaskID = %+v, %v, %v; want found", id, found, err)
	}
	if id != (ParsedID{MainID: 2}) {
		t.Errorf("MostRecentTaskID = %+v, want main task 2", id)
	}
}

func TestListTasksPending(t *testing.T) {
	db := newTestDB(t)
	now := "2026-08-16 10:00:00"
	InsertMainTask(db, 1, "A", now)
	InsertMainTask(db, 2, "B", now)
	MarkDone(db, ParsedID{MainID: 1}, "2026-08-16 11:00:00")

	tasks, total, err := ListTasks(db, ListOpts{Status: "pending"}, 1, 5)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(tasks) != 1 {
		t.Fatalf("total = %d, len = %d; want 1, 1", total, len(tasks))
	}
	if tasks[0].Name != "B" {
		t.Errorf("task = %q, want 'B'", tasks[0].Name)
	}
}

func TestListTasksAll(t *testing.T) {
	db := newTestDB(t)
	now := "2026-08-16 10:00:00"
	InsertMainTask(db, 1, "A", now)
	InsertMainTask(db, 2, "B", now)

	tasks, total, err := ListTasks(db, ListOpts{}, 1, 5)
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(tasks) != 2 {
		t.Fatalf("total = %d, len = %d; want 2, 2", total, len(tasks))
	}
}

func TestListTasksSubContext(t *testing.T) {
	db := newTestDB(t)
	now := "2026-08-16 10:00:00"
	InsertMainTask(db, 1, "Main", now)
	InsertSubTask(db, 1, 1, "Sub A", now)
	InsertSubTask(db, 1, 2, "Sub B", now)
	MarkDone(db, ParsedID{MainID: 1, SubID: 1, IsSub: true}, "2026-08-16 11:00:00")

	mainID := 1
	tasks, total, err := ListTasks(db, ListOpts{ParentID: &mainID}, 1, 5)
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(tasks) != 2 {
		t.Fatalf("total = %d, len = %d; want 2, 2", total, len(tasks))
	}

	tasks, total, err = ListTasks(db, ListOpts{ParentID: &mainID, Status: "done"}, 1, 5)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(tasks) != 1 || tasks[0].Name != "Sub A" {
		t.Errorf("done sub filter: total = %d, len = %d, name = %q; want 1, 1, 'Sub A'", total, len(tasks), tasks[0].Name)
	}
}

func TestListTasksPagination(t *testing.T) {
	db := newTestDB(t)
	now := "2026-08-16 10:00:00"
	for i := 1; i <= 7; i++ {
		InsertMainTask(db, i, fmt.Sprintf("Task %d", i), now)
	}

	tasks, total, err := ListTasks(db, ListOpts{}, 1, 3)
	if err != nil {
		t.Fatal(err)
	}
	if total != 7 || len(tasks) != 3 {
		t.Fatalf("page 1: total = %d, len = %d; want 7, 3", total, len(tasks))
	}

	tasks, total, err = ListTasks(db, ListOpts{}, 3, 3)
	if err != nil {
		t.Fatal(err)
	}
	if total != 7 || len(tasks) != 1 {
		t.Errorf("page 3: total = %d, len = %d; want 7, 1", total, len(tasks))
	}
}
