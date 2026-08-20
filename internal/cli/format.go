package cli

import (
	"fmt"
	"os"
	"strings"
	"time"

	"task-cli/internal/store"
)

// timeLayout is the timestamp format this app writes to the database.
const timeLayout = "2006-01-02 15:04:05"

// now returns the current time formatted for storage.
func now() string {
	return time.Now().Format(timeLayout)
}

// die prints an error message and exits with a failure status.
func die(msg string, err error) {
	fmt.Println(msg+":", err)
	os.Exit(1)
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
		timeLayout,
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

const dateLayout = "2006-01-02"

// formatDateOnly extracts the date portion from a full timestamp string.
func formatDateOnly(ts string) string {
	t, err := parseTimestamp(ts)
	if err != nil {
		return ts
	}
	return t.Format(dateLayout)
}

// tableCol describes a single column in a task table.
type tableCol struct {
	Header    string
	AlignRight bool
}

// tableRow is one row of values in column order.
type tableRow []string

// printTaskTable renders a padded, aligned table with a header, rows, and
// a pagination footer.
func printTaskTable(rows []tableRow, cols []tableCol, total, page, pageSize int) {
	if len(rows) == 0 {
		return
	}

	// Compute column widths (header vs content).
	widths := make([]int, len(cols))
	for i, col := range cols {
		widths[i] = len(col.Header)
	}
	for _, row := range rows {
		for i, val := range row {
			if len(val) > widths[i] {
				widths[i] = len(val)
			}
		}
	}

	// Print header.
	for i, col := range cols {
		if i > 0 {
			fmt.Print("  ")
		}
		fmt.Printf("%-*s", widths[i], col.Header)
	}
	fmt.Println()

	// Print rows.
	for _, row := range rows {
		for i, val := range row {
			if i > 0 {
				fmt.Print("  ")
			}
			if cols[i].AlignRight {
				fmt.Printf("%*s", widths[i], val)
			} else {
				fmt.Printf("%-*s", widths[i], val)
			}
		}
		fmt.Println()
	}

	// Print pagination footer.
	if pageSize > 0 {
		totalPages := (total + pageSize - 1) / pageSize
		fmt.Printf("\nPage %d of %d (%d task(s) total)\n", page, totalPages, total)
	}
}

// taskDisplayID returns the display id for a task view, e.g. "1" or "1.2".
func taskDisplayID(t store.TaskView) string {
	if t.IsSub {
		return fmt.Sprintf("%d.%d", t.MainID, t.SubID)
	}
	return fmt.Sprintf("%d", t.MainID)
}

// truncate cuts a string to maxLen, appending "…" if it was longer.
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-1] + "…"
}

// joinNonEmpty joins non-empty strings with a separator.
func joinNonEmpty(parts ...string) string {
	var out []string
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, " ")
}
