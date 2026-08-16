package cli

import (
	"database/sql"
	"fmt"

	"task-cli/internal/store"
)

func handleDel(db *sql.DB, args []string) {
	now := now()

	var parsed store.ParsedID

	if len(args) == 0 {
		recent, found, err := store.MostRecentTaskID(db)
		if err != nil {
			die("error finding most recent task", err)
		}
		if !found {
			fmt.Println("No tasks to delete")
			return
		}
		parsed = recent
	} else {
		p, err := store.ParseTaskID(args[0])
		if err != nil {
			fmt.Println(err)
			return
		}
		parsed = p
	}

	name, err := store.GetTaskName(db, parsed)
	if err != nil {
		fmt.Println("No task with this ID")
		return
	}

	displayID := parsed.String()

	if !parsed.IsSub {
		openCount, err := store.OpenSubtaskCount(db, parsed.MainID)
		if err != nil {
			die("error checking subtasks", err)
		}
		if openCount > 0 {
			fmt.Printf("Cannot delete: %d subtask(s) still open. Complete or delete them first.\n", openCount)
			return
		}

		subIDs, err := store.GetSubtaskIDs(db, parsed.MainID)
		if err != nil {
			die("error fetching subtasks", err)
		}
		for _, sid := range subIDs {
			subParsed := store.ParsedID{MainID: parsed.MainID, SubID: sid, IsSub: true}
			if err := store.ArchiveTask(db, subParsed, now); err != nil {
				die("error archiving subtask", err)
			}
		}
	}

	if err := store.ArchiveTask(db, parsed, now); err != nil {
		die("error archiving task", err)
	}

	fmt.Printf("Task [%s] : '%s' deleted (archived)\n", displayID, name)
}
