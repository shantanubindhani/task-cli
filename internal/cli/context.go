package cli

import (
	"database/sql"
	"fmt"
	"os"
	"strconv"

	"task-cli/internal/store"
)

func handleSet(db *sql.DB, args []string) {
	if len(args) < 1 {
		fmt.Println("usage: task set <task_id>")
		os.Exit(1)
	}

	mainID, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Println("No main task with this ID")
		return
	}

	exists, err := store.MainTaskExists(db, mainID)
	if err != nil {
		die("error checking task", err)
	}
	if !exists {
		fmt.Println("No main task with this ID")
		return
	}

	name, err := store.GetMainTaskName(db, mainID)
	if err != nil {
		die("error fetching task", err)
	}

	if err := store.SetCurrentMainID(db, mainID); err != nil {
		die("error setting context", err)
	}

	fmt.Printf("current: [%d] : '%s'\n", mainID, name)
}

func handleMain(db *sql.DB) {
	if err := store.ClearCurrentMainID(db); err != nil {
		die("error clearing context", err)
	}
	fmt.Println("current: main")
}
