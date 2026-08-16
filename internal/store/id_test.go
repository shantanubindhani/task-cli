package store

import "testing"

func TestParseTaskID(t *testing.T) {
	tests := []struct {
		raw     string
		want    ParsedID
		wantErr bool
	}{
		{"1", ParsedID{MainID: 1}, false},
		{"42", ParsedID{MainID: 42}, false},
		{"1.2", ParsedID{MainID: 1, SubID: 2, IsSub: true}, false},
		{"42.7", ParsedID{MainID: 42, SubID: 7, IsSub: true}, false},
		{"", ParsedID{}, true},
		{"abc", ParsedID{}, true},
		{"1.2.3", ParsedID{}, true},
		{"1.x", ParsedID{}, true},
		{"x.1", ParsedID{}, true},
	}
	for _, tt := range tests {
		got, err := ParseTaskID(tt.raw)
		if tt.wantErr {
			if err == nil {
				t.Errorf("ParseTaskID(%q) expected error, got %+v", tt.raw, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseTaskID(%q) unexpected error: %v", tt.raw, err)
			continue
		}
		if got != tt.want {
			t.Errorf("ParseTaskID(%q) = %+v, want %+v", tt.raw, got, tt.want)
		}
	}
}

func TestParsedIDString(t *testing.T) {
	tests := []struct {
		id   ParsedID
		want string
	}{
		{ParsedID{MainID: 1}, "1"},
		{ParsedID{MainID: 42}, "42"},
		{ParsedID{MainID: 1, SubID: 2, IsSub: true}, "1.2"},
	}
	for _, tt := range tests {
		if got := tt.id.String(); got != tt.want {
			t.Errorf("ParsedID{MainID:%d,SubID:%d,IsSub:%v}.String() = %q, want %q",
				tt.id.MainID, tt.id.SubID, tt.id.IsSub, got, tt.want)
		}
	}
}
