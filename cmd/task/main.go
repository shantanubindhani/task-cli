package main

import (
	"bufio"
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"task-cli/internal/store"
)

func main() {
	if len(os.Args) < 2 {
		printHelp()
		os.Exit(1)
	}

	command := os.Args[1]
	rest := os.Args[2:]

	if command == "help" || command == "-h" || command == "--help" {
		printHelp()
		return
	}

	db, err := store.InitDB()
	if err != nil {
		fmt.Println("failed to init db:", err)
		os.Exit(1)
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

  task list [page]           List all active main tasks (with subtasks
                             nested), in creation order, 5 main tasks per
                             page. Defaults to page 1.
                             Example: task list
                             Example: task list 2

REPORTS
  task report <window> [page]  Show completed tasks (and how long each took)
                                within a rolling time window: day, week,
                                month, quarter, half, or year. Includes tasks
                                completed but not yet deleted, as well as
                                ones already archived (marked [deleted]).
                                Paginated, 10 per page.
                                Example: task report week
                                Example: task report month 2

HELP
  task help, -h, --help       Show this message.

NOTES
  - Task ids are numeric: main tasks are "1", "2", ...; subtasks are
    dotted, e.g. "1.1", "1.2".
  - Deleted tasks aren't gone — they're archived, preserving history for
    future reporting (e.g. tasks completed in the last week/month/etc).
`)
}

func handleAdd(db *sql.DB, args []string) {
	name := strings.Join(args, " ")
	now := time.Now().Format("2006-01-02 15:04:05")

	currentMainID, isSet, err := store.GetCurrentMainID(db)
	if err != nil {
		fmt.Println("error reading current context:", err)
		os.Exit(1)
	}

	if !isSet {
		nextID, err := store.NextMainID(db)
		if err != nil {
			fmt.Println("error generating id:", err)
			os.Exit(1)
		}
		if err := store.InsertMainTask(db, nextID, name, now); err != nil {
			fmt.Println("error saving task:", err)
			os.Exit(1)
		}
		fmt.Printf("[%d] : task '%s' added\n", nextID, name)
		return
	}

	mainName, err := store.GetMainTaskName(db, currentMainID)
	if err != nil {
		fmt.Println("error: current main task not found:", err)
		os.Exit(1)
	}

	nextSubID, err := store.NextSubID(db, currentMainID)
	if err != nil {
		fmt.Println("error generating subtask id:", err)
		os.Exit(1)
	}

	if err := store.InsertSubTask(db, currentMainID, nextSubID, name, now); err != nil {
		fmt.Println("error saving subtask:", err)
		os.Exit(1)
	}
	fmt.Printf("[%d.%d]: task '%s' added to '%s'\n", currentMainID, nextSubID, name, mainName)
}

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
		fmt.Println("error checking task:", err)
		os.Exit(1)
	}
	if !exists {
		fmt.Println("No main task with this ID")
		return
	}

	name, err := store.GetMainTaskName(db, mainID)
	if err != nil {
		fmt.Println("error fetching task:", err)
		os.Exit(1)
	}

	if err := store.SetCurrentMainID(db, mainID); err != nil {
		fmt.Println("error setting context:", err)
		os.Exit(1)
	}

	fmt.Printf("current: [%d] : '%s'\n", mainID, name)
}

func handleMain(db *sql.DB) {
	if err := store.ClearCurrentMainID(db); err != nil {
		fmt.Println("error clearing context:", err)
		os.Exit(1)
	}
	fmt.Println("current: main")
}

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
	now := time.Now().Format("2006-01-02 15:04:05")

	found, err := store.RenameTask(db, parsed, newName, now)
	if err != nil {
		fmt.Println("error renaming task:", err)
		os.Exit(1)
	}
	if !found {
		fmt.Println("No task with this ID")
		return
	}

	fmt.Printf("Modified Task [%s] : '%s' -> '%s'\n", args[0], oldName, newName)
}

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

	now := time.Now().Format("2006-01-02 15:04:05")
	cascaded := 0

	if !parsed.IsSub {
		done, total, err := store.SubtaskProgress(db, parsed.MainID)
		if err != nil {
			fmt.Println("error checking subtasks:", err)
			os.Exit(1)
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
				fmt.Println("error marking subtasks done:", err)
				os.Exit(1)
			}
		}
	}

	found, err := store.MarkDone(db, parsed, now)
	if err != nil {
		fmt.Println("error marking done:", err)
		os.Exit(1)
	}
	if !found {
		fmt.Println("No task with this ID")
		return
	}

	if parsed.IsSub {
		done, total, err := store.SubtaskProgress(db, parsed.MainID)
		if err != nil {
			fmt.Println("error computing progress:", err)
			os.Exit(1)
		}
		fmt.Printf("Task [%s] : '%s' marked done (%d/%d subtasks complete)\n", args[0], name, done, total)
	} else if cascaded > 0 {
		fmt.Printf("Task [%s] : '%s' marked done (%d subtask(s) also marked done)\n", args[0], name, cascaded)
	} else {
		fmt.Printf("Task [%s] : '%s' marked done\n", args[0], name)
	}
}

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

	now := time.Now().Format("2006-01-02 15:04:05")

	_, err = store.RestoreTask(db, parsed, now)
	if err != nil {
		fmt.Println("error restoring task:", err)
		os.Exit(1)
	}

	if parsed.IsSub {
		parentParsed := store.ParsedID{MainID: parsed.MainID, IsSub: false}
		parentStatus, err := store.GetTaskStatus(db, parentParsed)
		if err != nil {
			fmt.Println("error checking parent status:", err)
			os.Exit(1)
		}
		if parentStatus == "done" {
			parentName, _ := store.GetTaskName(db, parentParsed)
			_, err := store.RestoreTask(db, parentParsed, now)
			if err != nil {
				fmt.Println("error restoring parent task:", err)
				os.Exit(1)
			}
			fmt.Printf("Task [%s] : '%s' restored to open (parent [%d] : '%s' also reopened)\n",
				args[0], name, parsed.MainID, parentName)
			return
		}
	}

	fmt.Printf("Task [%s] : '%s' restored to open\n", args[0], name)
}

func handleDel(db *sql.DB, args []string) {
	now := time.Now().Format("2006-01-02 15:04:05")

	var parsed store.ParsedID

	if len(args) == 0 {
		recent, found, err := store.MostRecentTaskID(db)
		if err != nil {
			fmt.Println("error finding most recent task:", err)
			os.Exit(1)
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

	displayID := strconv.Itoa(parsed.MainID)
	if parsed.IsSub {
		displayID = fmt.Sprintf("%d.%d", parsed.MainID, parsed.SubID)
	}

	if !parsed.IsSub {
		openCount, err := store.OpenSubtaskCount(db, parsed.MainID)
		if err != nil {
			fmt.Println("error checking subtasks:", err)
			os.Exit(1)
		}
		if openCount > 0 {
			fmt.Printf("Cannot delete: %d subtask(s) still open. Complete or delete them first.\n", openCount)
			return
		}

		subIDs, err := store.GetSubtaskIDs(db, parsed.MainID)
		if err != nil {
			fmt.Println("error fetching subtasks:", err)
			os.Exit(1)
		}
		for _, sid := range subIDs {
			subParsed := store.ParsedID{MainID: parsed.MainID, SubID: sid, IsSub: true}
			if err := store.ArchiveTask(db, subParsed, now); err != nil {
				fmt.Println("error archiving subtask:", err)
				os.Exit(1)
			}
		}
	}

	if err := store.ArchiveTask(db, parsed, now); err != nil {
		fmt.Println("error archiving task:", err)
		os.Exit(1)
	}

	fmt.Printf("Task [%s] : '%s' deleted (archived)\n", displayID, name)
}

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
		fmt.Println("error fetching tasks:", err)
		os.Exit(1)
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
		fmt.Println("error fetching tasks:", err)
		os.Exit(1)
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

func handleReport(db *sql.DB, args []string) {
	if len(args) < 1 {
		fmt.Println("usage: task report <day|week|month|quarter|half|year> [page]")
		os.Exit(1)
	}

	window := args[0]
	var lookback time.Duration
	switch window {
	case "day":
		lookback = 24 * time.Hour
	case "week":
		lookback = 7 * 24 * time.Hour
	case "month":
		lookback = 30 * 24 * time.Hour
	case "quarter":
		lookback = 90 * 24 * time.Hour
	case "half":
		lookback = 180 * 24 * time.Hour
	case "year":
		lookback = 365 * 24 * time.Hour
	default:
		fmt.Println("unknown window: use one of day, week, month, quarter, half, year")
		return
	}

	page := 1
	if len(args) > 1 {
		p, err := strconv.Atoi(args[1])
		if err != nil || p < 1 {
			fmt.Println("invalid page number")
			return
		}
		page = p
	}

	cutoffTime := time.Now().Add(-lookback)
	cutoff := cutoffTime.Format("2006-01-02 15:04:05")

	entries, total, err := store.CompletedTasksSince(db, cutoff, page, store.ReportPageSize)
	if err != nil {
		fmt.Println("error generating report:", err)
		os.Exit(1)
	}

	if total == 0 {
		fmt.Printf("No tasks completed in the last %s\n", window)
		return
	}

	totalPages := (total + store.ReportPageSize - 1) / store.ReportPageSize

	fmt.Printf("Tasks completed in the last %s:\n\n", window)
	for _, e := range entries {
		duration := formatDuration(e.CreatedAt, e.CompletedAt)
		tag := ""
		if e.WasDeleted {
			tag = " [deleted]"
		}
		fmt.Printf("[%s] %s%s\n", e.DisplayID, e.Name, tag)
		fmt.Printf("    completed: %s -> %s (took %s)\n", e.CreatedAt, e.CompletedAt, duration)
	}

	fmt.Printf("\nPage %d of %d (%d task(s) total)\n", page, totalPages, total)
}

func formatDuration(createdAt, completedAt string) string {
	created, err1 := parseTimestamp(createdAt)
	completed, err2 := parseTimestamp(completedAt)
	if err1 != nil || err2 != nil {
		return "unknown"
	}

	d := completed.Sub(created)
	if d < 0 {
		d = 0
	}

	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	minutes := int(d.Minutes()) % 60

	if days > 0 {
		return fmt.Sprintf("%dd %dh", days, hours)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	}
	return fmt.Sprintf("%dm", minutes)
}

// parseTimestamp tries the known timestamp formats this app has stored over time.
func parseTimestamp(value string) (time.Time, error) {
	layouts := []string{
		time.RFC3339,
		"2006-01-02 15:04:05",
	}
	var lastErr error
	for _, layout := range layouts {
		t, err := time.Parse(layout, value)
		if err == nil {
			return t, nil
		}
		lastErr = err
	}
	return time.Time{}, lastErr
}

func printTask(t store.TaskView, indent string) {
	label := fmt.Sprintf("%d", t.MainID)
	if t.IsSub {
		label = fmt.Sprintf("%d.%d", t.MainID, t.SubID)
	}

	fmt.Printf("%s[%s] %s (%s)\n", indent, label, t.Name, t.Status)
	fmt.Printf("%s    last modified: %s\n", indent, t.UpdatedAt)
	if t.Status == "done" && t.CompletedAt.Valid {
		fmt.Printf("%s    completed: %s -> %s\n", indent, t.CreatedAt, t.CompletedAt.String)
	}
}

func confirm(prompt string) bool {
	fmt.Print(prompt + " (y/n): ")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	response := strings.ToLower(strings.TrimSpace(scanner.Text()))
	return response == "y" || response == "yes"
}
