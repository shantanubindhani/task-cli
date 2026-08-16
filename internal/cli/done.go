package cli

import (
	"bufio"
	"database/sql"
	"fmt"
	"os"
	"strings"

	"task-cli/internal/store"
)

func handleDone(db *sql.DB, args []string) {
	if len(args) < 1 {
		fmt.Println("usage: task done <task_id>")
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
	if status == "done" {
		fmt.Printf("Task [%s] : '%s' is already marked done\n", args[0], name)
		return
	}

	now := now()
	cascaded := 0

	if !parsed.IsSub {
		done, total, err := store.SubtaskProgress(db, parsed.MainID)
		if err != nil {
			die("error checking subtasks", err)
		}
		if total > 0 && done < total {
			open := total - done
			msg := fmt.Sprintf("%d subtask(s) still open. Mark this task done anyway?", open)
			if !confirm(msg) {
				fmt.Println("cancelled")
				return
			}
			cascaded, err = store.MarkAllSubtasksDone(db, parsed.MainID, now)
			if err != nil {
				die("error marking subtasks done", err)
			}
		}
	}

	found, err := store.MarkDone(db, parsed, now)
	if err != nil {
		die("error marking done", err)
	}
	if !found {
		fmt.Println("No task with this ID")
		return
	}

	if parsed.IsSub {
		done, total, err := store.SubtaskProgress(db, parsed.MainID)
		if err != nil {
			die("error computing progress", err)
		}
		fmt.Printf("Task [%s] : '%s' marked done (%d/%d subtasks complete)\n", args[0], name, done, total)
	} else if cascaded > 0 {
		fmt.Printf("Task [%s] : '%s' marked done (%d subtask(s) also marked done)\n", args[0], name, cascaded)
	} else {
		fmt.Printf("Task [%s] : '%s' marked done\n", args[0], name)
	}
}

func confirm(prompt string) bool {
	fmt.Print(prompt + " (y/n): ")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	response := strings.ToLower(strings.TrimSpace(scanner.Text()))
	return response == "y" || response == "yes"
}
