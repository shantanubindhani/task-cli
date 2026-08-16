package cli

import (
	"database/sql"
	"fmt"
	"os"
	"strings"

	"task-cli/internal/store"
)

func handleMod(db *sql.DB, args []string) {
	if len(args) < 2 {
		fmt.Println("usage: task mod <task_id> <new name>")
		os.Exit(1)
	}

	parsed, err := store.ParseTaskID(args[0])
	if err != nil {
		fmt.Println(err)
		return
	}

	oldName, err := store.GetTaskName(db, parsed)
	if err != nil {
		fmt.Println("No task with this ID")
		return
	}

	newName := strings.Join(args[1:], " ")
	now := now()

	found, err := store.RenameTask(db, parsed, newName, now)
	if err != nil {
		die("error renaming task", err)
	}
	if !found {
		fmt.Println("No task with this ID")
		return
	}

	fmt.Printf("Modified Task [%s] : '%s' -> '%s'\n", args[0], oldName, newName)
}
