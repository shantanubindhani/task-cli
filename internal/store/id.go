package store

import (
	"fmt"
	"strconv"
	"strings"
)

// ParsedID represents a task id from the command line, e.g. "1" or "1.2".
type ParsedID struct {
	MainID int
	SubID  int // 0 means "no subtask, this is a main task id"
	IsSub  bool
}

// String renders the id the way it appears to users, e.g. "1" or "1.2".
func (p ParsedID) String() string {
	if p.IsSub {
		return fmt.Sprintf("%d.%d", p.MainID, p.SubID)
	}
	return fmt.Sprintf("%d", p.MainID)
}

// ParseTaskID parses a dotted or plain integer task id from the command line.
func ParseTaskID(raw string) (ParsedID, error) {
	parts := strings.Split(raw, ".")

	if len(parts) == 1 {
		mainID, err := strconv.Atoi(parts[0])
		if err != nil {
			return ParsedID{}, fmt.Errorf("invalid task id: %s", raw)
		}
		return ParsedID{MainID: mainID, IsSub: false}, nil
	}

	if len(parts) == 2 {
		mainID, err1 := strconv.Atoi(parts[0])
		subID, err2 := strconv.Atoi(parts[1])
		if err1 != nil || err2 != nil {
			return ParsedID{}, fmt.Errorf("invalid task id: %s", raw)
		}
		return ParsedID{MainID: mainID, SubID: subID, IsSub: true}, nil
	}

	return ParsedID{}, fmt.Errorf("invalid task id: %s", raw)
}
