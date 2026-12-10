package gleifcsv

import "testing"

// The brief asks us to decide what counts as "no value". These tests are
// that decision.
func TestCleanCode(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"normal value kept", "ACTIVE", "ACTIVE"},
		{"spaces trimmed", "  RA000469 ", "RA000469"},
		{"non-breaking space trimmed (found in the data)", "40549\u00a0", "40549"},
		{"empty", "", ""},
		{"only spaces", "   ", ""},
		{"N/A is no value", "N/A", ""},
		{"lowercase n/a is no value too", "n/a", ""},
		{"NA is no value", "NA", ""},
		{"NULL is no value (EntityStatus on DUPLICATE records)", "NULL", ""},
		{"dash is no value", "-", ""},
		{"unknown is no value", "unknown", ""},
		{"placeholder with spaces around it", " N/A ", ""},
		{"a value that only contains NA is kept", "NAB123", "NAB123"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cleanCode(tt.in); got != tt.want {
				t.Errorf("cleanCode(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestCleanNameNeverTreatsANameAsAPlaceholder(t *testing.T) {
	tests := map[string]string{
		"  ACME LIMITED\u00a0": "ACME LIMITED", // whitespace is still trimmed
		"NA":                   "NA",           // could be a real company name
		"-":                    "-",
	}
	for in, want := range tests {
		if got := cleanName(in); got != want {
			t.Errorf("cleanName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestToUTCDate(t *testing.T) {
	tests := []struct {
		in, want string
		ok       bool
	}{
		{"2026-04-28T13:17:00Z", "2026-04-28", true},
		{"2026-04-28T13:17:00.1Z", "2026-04-28", true},        // fraction of a second
		{"2026-11-30T23:30:00-05:00", "2026-12-01", true},     // evening in New York is the next day in UTC
		{"2026-12-01T01:00:00.123+02:00", "2026-11-30", true}, // early morning east of UTC is the day before
		{"30/11/2026", "", false},                             // not ISO 8601
		{"", "", false},
	}
	for _, tt := range tests {
		got, ok := toUTCDate(tt.in)
		if got != tt.want || ok != tt.ok {
			t.Errorf("toUTCDate(%q) = %q, %v; want %q, %v", tt.in, got, ok, tt.want, tt.ok)
		}
	}
}
