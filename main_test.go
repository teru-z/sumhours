package main

import "testing"

func TestParseHoursLine(t *testing.T) {
	tests := []struct {
		name   string
		line   string
		want   float64
		wantOK bool
	}{
		{name: "integer hours", line: "1h", want: 1, wantOK: true},
		{name: "decimal hours", line: "2.5h", want: 2.5, wantOK: true},
		{name: "decimal two digits each", line: "12.34h", want: 12.34, wantOK: true},
		{name: "suffix at end", line: "foo 3h", want: 3, wantOK: true},
		{name: "trailing spaces", line: "4h   ", want: 4, wantOK: true},
		{name: "no number", line: "h", want: 0, wantOK: false},
		{name: "missing h", line: "1", want: 0, wantOK: false},
		{name: "extra after h", line: "1h extra", want: 0, wantOK: false},
		{name: "nonnumeric", line: "abc", want: 0, wantOK: false},
		{name: "empty", line: "", want: 0, wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotOK := parseHoursLine(tt.line)
			if gotOK != tt.wantOK {
				t.Fatalf("parseHoursLine(%q) ok = %v, want %v", tt.line, gotOK, tt.wantOK)
			}
			if got != tt.want {
				t.Fatalf("parseHoursLine(%q) value = %v, want %v", tt.line, got, tt.want)
			}
		})
	}
}
