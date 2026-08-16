package cli

import "testing"

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		created   string
		completed string
		want      string
	}{
		{"2026-08-16 10:00:00", "2026-08-16 10:05:00", "5m"},
		{"2026-08-16 10:00:00", "2026-08-16 11:01:00", "1h 1m"},
		{"2026-08-16 10:00:00", "2026-08-18 13:00:00", "2d 3h"},
		{"2026-08-16 11:00:00", "2026-08-16 10:00:00", "0m"},
		{"2026-08-16T10:00:00Z", "2026-08-16T10:10:00Z", "10m"},
		{"garbage", "2026-08-16 10:05:00", "unknown"},
		{"2026-08-16 10:00:00", "not a time", "unknown"},
	}
	for _, tt := range tests {
		if got := formatDuration(tt.created, tt.completed); got != tt.want {
			t.Errorf("formatDuration(%q, %q) = %q, want %q", tt.created, tt.completed, got, tt.want)
		}
	}
}

func TestParseTimestamp(t *testing.T) {
	tests := []struct {
		value   string
		wantErr bool
	}{
		{"2026-08-16 10:00:00", false},
		{"2026-08-16T10:00:00Z", false},
		{"", true},
		{"garbage", true},
	}
	for _, tt := range tests {
		_, err := parseTimestamp(tt.value)
		if tt.wantErr {
			if err == nil {
				t.Errorf("parseTimestamp(%q) expected error", tt.value)
			}
			continue
		}
		if err != nil {
			t.Errorf("parseTimestamp(%q) unexpected error: %v", tt.value, err)
		}
	}
}
