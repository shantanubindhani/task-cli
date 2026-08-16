package cli

import (
	"database/sql"
	"fmt"
	"strings"

	"task-cli/internal/store"
)

func handleAdd(db *sql.DB, args []string) {
	name := strings.Join(args, " ")
	now := now()

	currentMainID, isSet, err := store.GetCurrentMainID(db)
	if err != nil {
		die("error reading current context", err)
	}

	if !isSet {
		nextID, err := store.NextMainID(db)
		if err != nil {
			die("error generating id", err)
		}
		if err := store.InsertMainTask(db, nextID, name, now); err != nil {
			die("error saving task", err)
		}
		fmt.Printf("[%d] : task '%s' added\n", nextID, name)
		return
	}

	mainName, err := store.GetMainTaskName(db, currentMainID)
	if err != nil {
		die("error: current main task not found", err)
	}

	nextSubID, err := store.NextSubID(db, currentMainID)
	if err != nil {
		die("error generating subtask id", err)
	}

	if err := store.InsertSubTask(db, currentMainID, nextSubID, name, now); err != nil {
		die("error saving subtask", err)
	}
	fmt.Printf("[%d.%d]: task '%s' added to '%s'\n", currentMainID, nextSubID, name, mainName)
}
