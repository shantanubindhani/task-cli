package cli

import (
	"fmt"
	"os"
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
