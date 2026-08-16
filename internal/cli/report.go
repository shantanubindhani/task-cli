package cli

import (
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"time"

	"task-cli/internal/store"
)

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
	cutoff := cutoffTime.Format(timeLayout)

	entries, total, err := store.CompletedTasksSince(db, cutoff, page, store.ReportPageSize)
	if err != nil {
		die("error generating report", err)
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
