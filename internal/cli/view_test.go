package cli

import "testing"

func TestHasFlag(t *testing.T) {
	tests := []struct {
		name string
		args []string
		flag string
		want bool
	}{
		{"present", []string{"--all", "2"}, "--all", true},
		{"absent", []string{"--done", "2"}, "--all", false},
		{"empty args", []string{}, "--all", false},
		{"positional only", []string{"2"}, "--all", false},
		{"multiple flags", []string{"--all", "--done"}, "--done", true},
		{"flag in middle", []string{"1", "--all", "2"}, "--all", true},
	}
	for _, tt := range tests {
		if got := hasFlag(tt.args, tt.flag); got != tt.want {
			t.Errorf("hasFlag(%v, %q) = %v, want %v", tt.args, tt.flag, got, tt.want)
		}
	}
}
