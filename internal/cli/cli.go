// Package cli implements the task command-line interface: dispatch,
// command handlers, and output formatting.
package cli

import (
	"fmt"
	"os"

	"task-cli/internal/store"
)

// Run dispatches a task command (the arguments after the program name)
// and executes the matching handler.
func Run(args []string) {
	if len(args) == 0 {
		printHelp()
		os.Exit(1)
	}

	command := args[0]
	rest := args[1:]

	if command == "help" || command == "-h" || command == "--help" {
		printHelp()
		return
	}

	if command == "-v" || command == "--version" {
		fmt.Printf("task %s\n", Version)
		return
	}

	db, err := store.InitDB()
	if err != nil {
		die("failed to init db", err)
	}
	defer db.Close()

	switch command {
	case "add":
		handleAdd(db, rest)
	case "set":
		handleSet(db, rest)
	case "main":
		handleMain(db)
	case "mod":
		handleMod(db, rest)
	case "done":
		handleDone(db, rest)
	case "restore":
		handleRestore(db, rest)
	case "del":
		handleDel(db, rest)
	case "list":
		handleList(db, rest)
	case "report":
		handleReport(db, rest)
	default:
		handleShow(db, command)
	}
}

func printHelp() {
	fmt.Print(`task — a command-line task manager with progress tracking

USAGE
  task <command> [arguments]

ADDING TASKS
  task <name>              Add a task.
                            - If no main task is "current", this creates a
                              new MAIN task.
                            - If a main task is current (see 'set'), this
                              creates a SUBTASK under it instead.
                            Example: task Launch website
                            Example: task Write copy   (adds as subtask, if context is set)

SWITCHING CONTEXT
  task set <id>             Set a main task as the current context, so that
                             future 'task <name>' calls add subtasks to it.
                             Only works with a MAIN task id (not a subtask id).
                             Example: task set 1

  task main                 Clear the current context back to root level.
                             Future 'task <name>' calls will create new main
                             tasks again.

MODIFYING TASKS
  task mod <id> <new name>  Rename a main task or subtask.
                             Example: task mod 1 Relaunch website
                             Example: task mod 1.2 Design mobile homepage

COMPLETING / REOPENING TASKS
  task done <id>             Mark a task complete.
                             - Subtasks: marks just that subtask done, and
                               reports the parent's updated progress.
                             - Main tasks: if it has open subtasks, you'll be
                               asked to confirm; confirming marks all open
                               subtasks done too.
                             - Already-done tasks are left alone with a notice.
                             Example: task done 1.1
                             Example: task done 1

  task restore <id>          Undo a 'done' — sets the task back to pending.
                             - Restoring a subtask also reopens its parent
                               main task, if the parent was done (a main task
                               can't be "done" while a subtask is open).
                             - Restoring a main task does NOT reopen its
                               subtasks.
                             Example: task restore 1.2

DELETING TASKS
  task del <id>               Archive (soft-delete) a task.
                             - Subtasks: archived directly.
                             - Main tasks: archived along with all of its
                               subtasks, but ONLY if every subtask is already
                               done. If any subtasks are still open, deletion
                               is refused until they're completed or deleted.
                             Example: task del 2

  task del                   Archive the single most recently created task
                             (main or sub, whichever was added last) —
                             no id needed.

VIEWING TASKS
  task <id>                  Show one task. If it's a main task, its
                             subtasks are shown nested underneath, along
                             with last-modified and completion dates.
                             Example: task 1

  task list [--all|--done] [page]
                             List tasks in a table, 5 per page.
                             Default: pending tasks only.
                             Flags:
                               --all   show all tasks (pending + done)
                               --done  show only completed tasks
                             Context-aware: when a main task is set via
                             'task set', lists its subtasks instead.
                             Example: task list
                             Example: task list --all
                             Example: task list --done 2

REPORTS
  task report <window> [page]  Show completed tasks (and how long each took)
                                within a rolling time window: day, week,
                                month, quarter, half, or year. Includes tasks
                                completed but not yet deleted, as well as
                                ones already archived (marked [deleted]).
                                Paginated, 10 per page.
                                Example: task report week
                                Example: task report month 2

VERSION
  task -v, --version         Show the current version.

HELP
  task help, -h, --help       Show this message.

NOTES
  - Task ids are numeric: main tasks are "1", "2", ...; subtasks are
    dotted, e.g. "1.1", "1.2".
  - Deleted tasks aren't gone — they're archived, preserving history for
    future reporting (e.g. tasks completed in the last week/month/etc).
`)
}
