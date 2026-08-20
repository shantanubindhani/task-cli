package cli

import (
	"database/sql"
	"fmt"
	"os"
	"strconv"

	"task-cli/internal/store"
)

func handleList(db *sql.DB, args []string) {
	// Parse flags and positional page number.
	var showAll bool
	var showDone bool
	pageStr := ""
	for _, arg := range args {
		switch arg {
		case "--all":
			showAll = true
		case "--done":
			showDone = true
		default:
			pageStr = arg
		}
	}

	page := 1
	if pageStr != "" {
		p, err := strconv.Atoi(pageStr)
		if err != nil || p < 1 {
			fmt.Println("invalid page number")
			return
		}
		page = p
	}

	// Status filter: --all (superset) wins over --done.
	status := "pending"
	if showAll {
		status = ""
	} else if showDone {
		status = "done"
	}

	// Context awareness.
	currentMainID, isSet, err := store.GetCurrentMainID(db)
	if err != nil {
		die("error reading context", err)
	}

	opts := store.ListOpts{Status: status}
	isSubContext := isSet
	if isSubContext {
		opts.ParentID = &currentMainID
	}

	// Resolve main task name for sub-context headers.
	var mainName string
	if isSubContext {
		mainName, err = store.GetMainTaskName(db, currentMainID)
		if err != nil {
			fmt.Printf("No main task with id %d\n", currentMainID)
			return
		}
	}

	tasks, total, err := store.ListTasks(db, opts, page, store.ListPageSize)
	if err != nil {
		die("error fetching tasks", err)
	}

	if total == 0 {
		printEmptyListMsg(isSubContext, showAll, showDone, currentMainID, mainName)
		return
	}

	// Determine header, columns, and build rows.
	header, cols, rows := buildListTable(tasks, isSubContext, showAll, showDone, db, currentMainID, mainName)

	fmt.Println(header)
	fmt.Println()
	printTaskTable(rows, cols, total, page, store.ListPageSize)
}

func printEmptyListMsg(isSubContext, showAll, showDone bool, mainID int, mainName string) {
	if isSubContext {
		switch {
		case showAll:
			fmt.Printf("No subtasks of [%d] %s\n", mainID, mainName)
		case showDone:
			fmt.Printf("No completed subtasks of [%d] %s\n", mainID, mainName)
		default:
			fmt.Printf("No pending subtasks of [%d] %s\n", mainID, mainName)
		}
		return
	}
	switch {
	case showAll:
		fmt.Println("No tasks yet")
	case showDone:
		fmt.Println("No completed tasks yet")
	default:
		fmt.Println("No pending tasks")
	}
}

func buildListTable(
	tasks []store.TaskView,
	isSubContext, showAll, showDone bool,
	db *sql.DB,
	mainID int,
	mainName string,
) (string, []tableCol, []tableRow) {
	showProgress := false
	showStatus := false
	showFinished := false
	showTimeTaken := false
	header := ""

	if isSubContext {
		switch {
		case showAll:
			header = fmt.Sprintf("All Subtasks of [%d] %s", mainID, mainName)
			showStatus = true
		case showDone:
			header = fmt.Sprintf("Completed Subtasks of [%d] %s", mainID, mainName)
			showFinished = true
			showTimeTaken = true
		default:
			header = fmt.Sprintf("Subtasks of [%d] %s", mainID, mainName)
		}
	} else {
		switch {
		case showAll:
			header = "All Tasks"
			showProgress = true
			showStatus = true
		case showDone:
			header = "Completed Tasks"
			showFinished = true
			showTimeTaken = true
		default:
			header = "Current Pending Task List"
			showProgress = true
		}
	}

	// Build column definitions.
	cols := []tableCol{
		{Header: "ID", AlignRight: true},
		{Header: "TASK"},
	}
	if showProgress {
		cols = append(cols, tableCol{Header: "PROGRESS"})
	}
	cols = append(cols, tableCol{Header: "STARTED"})
	if showFinished {
		cols = append(cols, tableCol{Header: "FINISHED"})
	}
	if showTimeTaken {
		cols = append(cols, tableCol{Header: "TIME TAKEN"})
	}
	if showStatus {
		cols = append(cols, tableCol{Header: "STATUS"})
	}

	// Build rows.
	var rows []tableRow
	for _, t := range tasks {
		row := tableRow{taskDisplayID(t), truncate(t.Name, 30)}

		if showProgress {
			progress := "-"
			done, total, _ := store.SubtaskProgress(db, t.MainID)
			if total > 0 {
				progress = fmt.Sprintf("%d/%d", done, total)
			}
			row = append(row, progress)
		}

		row = append(row, formatDateOnly(t.CreatedAt))

		if showFinished {
			row = append(row, formatDateOnly(t.CompletedAt.String))
		}
		if showTimeTaken {
			row = append(row, formatDuration(t.CreatedAt, t.CompletedAt.String))
		}
		if showStatus {
			status := t.Status
			if status == "done" {
				status = "done (" + formatDuration(t.CreatedAt, t.CompletedAt.String) + ")"
			}
			row = append(row, status)
		}

		rows = append(rows, row)
	}

	return header, cols, rows
}

func handleShow(db *sql.DB, rawID string) {
	parsed, err := store.ParseTaskID(rawID)
	if err != nil {
		fmt.Printf("unknown command: '%s'\n", rawID)
		os.Exit(1)
	}

	mains, subs, err := store.AllTasksTree(db)
	if err != nil {
		die("error fetching tasks", err)
	}

	if parsed.IsSub {
		for _, list := range subs {
			for _, s := range list {
				if s.MainID == parsed.MainID && s.SubID == parsed.SubID {
					printTask(s, "")
					return
				}
			}
		}
		fmt.Println("No task with this ID")
		return
	}

	for _, m := range mains {
		if m.MainID == parsed.MainID {
			printTask(m, "")
			for _, s := range subs[m.MainID] {
				printTask(s, "  ")
			}
			return
		}
	}
	fmt.Println("No task with this ID")
}

func hasFlag(args []string, name string) bool {
	for _, arg := range args {
		if arg == name {
			return true
		}
	}
	return false
}
