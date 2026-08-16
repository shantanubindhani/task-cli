package cli

import (
	"database/sql"
	"fmt"
	"os"
	"strconv"

	"task-cli/internal/store"
)

func handleList(db *sql.DB, args []string) {
	page := 1
	if len(args) > 0 {
		p, err := strconv.Atoi(args[0])
		if err != nil || p < 1 {
			fmt.Println("invalid page number")
			return
		}
		page = p
	}

	mains, subs, total, err := store.TasksTreePage(db, page, store.ListPageSize)
	if err != nil {
		die("error fetching tasks", err)
	}

	if total == 0 {
		fmt.Println("No tasks yet")
		return
	}

	totalPages := (total + store.ListPageSize - 1) / store.ListPageSize

	if len(mains) == 0 {
		fmt.Printf("No tasks on this page (page %d of %d)\n", page, totalPages)
		return
	}

	for _, m := range mains {
		printTask(m, "")
		for _, s := range subs[m.MainID] {
			printTask(s, "  ")
		}
	}

	fmt.Printf("\nPage %d of %d (%d main task(s) total)\n", page, totalPages, total)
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
