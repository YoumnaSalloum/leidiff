package gleifcsv

import (
	"strings"
	"time"
)

// Every placeholder here appears in the sample data, e.g. EntityStatus
// "NULL" on DUPLICATE records. The data has "N/A" and "n/a", so we compare
// in upper case.
var placeholders = map[string]struct{}{
	"N/A": {}, "NA": {}, "NULL": {}, "-": {}, "UNKNOWN": {},
}

// cleanCode is for codes and IDs: it trims spaces (TrimSpace also removes
// the non-breaking spaces in the data) and turns placeholders into "".
func cleanCode(s string) string {
	s = strings.TrimSpace(s)
	if _, ok := placeholders[strings.ToUpper(s)]; ok {
		return ""
	}
	return strings.Clone(s)
}

// cleanName never treats a name as a placeholder: a company could really
// be called "NA", and an empty legal name rejects the whole row.
func cleanName(s string) string {
	return strings.Clone(strings.TrimSpace(s))
}

// toUTCDate converts to UTC first, because the data uses many time zones:
// "2026-11-30T23:30:00-05:00" is already 1 December in UTC.
func toUTCDate(s string) (string, bool) {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return "", false
	}
	return t.UTC().Format(time.DateOnly), true
}
