package gleifcsv

import (
	"strings"
	"time"
)

var placeholders = map[string]struct{}{
	"N/A": {}, "NA": {}, "NULL": {}, "-": {}, "UNKNOWN": {},"NONE":{},
}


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
// UTC date "2026-12-01".
func toUTCDate(s string) (string, bool) {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return "", false
	}
	return t.UTC().Format(time.DateOnly), true
}