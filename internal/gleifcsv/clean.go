package gleifcsv

import (
	"strings"
	"time"
)

// placeholders mean "no value". Each one appears in the sample data, for
// example EntityStatus "NULL" on DUPLICATE records. The data has both
// "N/A" and "n/a", so we compare in upper case.
var placeholders = map[string]struct{}{
	"N/A": {}, "NA": {}, "NULL": {}, "-": {}, "UNKNOWN": {},
}

// cleanCode cleans a code or ID: it trims spaces (including non-breaking
// spaces, which the data has) and turns placeholders into "".
//
// strings.Clone copies the value. Without it, the value would share memory
// with the whole CSV line (about 1.5 KB), and every record we keep would
// keep its whole line in memory.
func cleanCode(s string) string {
	s = strings.TrimSpace(s)
	if _, ok := placeholders[strings.ToUpper(s)]; ok {
		return ""
	}
	return strings.Clone(s)
}

// cleanName only trims spaces. A name is never treated as a placeholder:
// a company could really be called "NA", and we must not lose it.
func cleanName(s string) string {
	return strings.Clone(strings.TrimSpace(s))
}

// toUTCDate turns a timestamp like "2026-11-30T23:30:00-05:00" into the
// UTC date "2026-12-01". The data uses many time zones, so we convert to
// UTC first. ok is false if s is not a valid timestamp.
func toUTCDate(s string) (string, bool) {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return "", false
	}
	return t.UTC().Format(time.DateOnly), true
}
