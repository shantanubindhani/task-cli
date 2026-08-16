package cli

import (
	"database/sql"
	"fmt"
	"os"

	"task-cli/internal/store"
)

func handleRestore(db *sql.DB, args []string) {
	if len(args) < 1 {
		fmt.Println("usage: task restore <task_id>")
		os.Exit(1)
	}

	parsed, err := store.ParseTaskID(args[0])
	if err != nil {
		fmt.Println(err)
		return
	}

	name, err := store.GetTaskName(db, parsed)
	if err != nil {
		fmt.Println("No task with this ID")
		return
	}

	status, err := store.GetTaskStatus(db, parsed)
	if err != nil {
		fmt.Println("No task with this ID")
		return
	}
	if status != "done" {
		fmt.Printf("Task [%s] : '%s' is not marked done\n", args[0], name)
		return
	}

	now := now()

	_, err = store.RestoreTask(db, parsed, now)
	if err != nil {
		die("error restoring task", err)
	}

	if parsed.IsSub {
		parentParsed := store.ParsedID{MainID: parsed.MainID, IsSub: false}
		parentStatus, err := store.GetTaskStatus(db, parentParsed)
		if err != nil {
			die("error checking parent status", err)
		}
		if parentStatus == "done" {
			parentName, _ := store.GetTaskName(db, parentParsed)
			_, err := store.RestoreTask(db, parentParsed, now)
			if err != nil {
				die("error restoring parent task", err)
			}
			fmt.Printf("Task [%s] : '%s' restored to open (parent [%d] : '%s' also reopened)\n",
				args[0], name, parsed.MainID, parentName)
			return
		}
	}

	fmt.Printf("Task [%s] : '%s' restored to open\n", args[0], name)
}
