package domain

// Reason says why a row, or one field of a row, was not used.
// These codes end up in the rejects file, so don't rename them.
type Reason string

// The whole row is rejected.
const (
	ReasonCSVParse     Reason = "csv_parse_error"
	ReasonFieldCount   Reason = "wrong_field_count"
	ReasonLEIMissing   Reason = "lei_missing"
	ReasonLEILength    Reason = "lei_invalid_length"
	ReasonLEICharset   Reason = "lei_invalid_characters"
	ReasonLEIChecksum  Reason = "lei_invalid_checksum"
	ReasonDuplicateLEI Reason = "duplicate_lei"
	ReasonMissingName  Reason = "legal_name_missing"
)

// The row is kept and only this field is dropped.
const ReasonInvalidDate Reason = "invalid_date"

// Kinds of lines in the rejects file.
const (
	KindRowRejected  = "row_rejected"
	KindFieldDropped = "field_dropped"
)

// Issue is one line of the rejects file. Line and LEI are there so the
// row can be found again in the CSV.
type Issue struct {
	Kind   string `json:"kind"`
	Line   int    `json:"line"`            // the line number in the CSV
	LEI    string `json:"lei,omitempty"`   // the identifier, even if it is broken
	Field  string `json:"field,omitempty"` // which column (for a dropped field)
	Reason Reason `json:"reason"`
	Detail string `json:"detail,omitempty"`
}

// Row is the result of reading one CSV row: either Entity or Reject is set.
// A kept row can still have dropped fields in FieldIssues.
type Row struct {
	Line        int
	Entity      *Entity
	Reject      *Issue
	FieldIssues []Issue
}

// Record is what diff sorts and compares: a loaded entity, or a note that
// the row with this LEI was rejected. The note lets diff say "rejected"
// instead of "removed". Short JSON keys keep the temporary files small.
type Record struct {
	LEI    string  `json:"l"`
	Entity *Entity `json:"e,omitempty"`
	Reject Reason  `json:"r,omitempty"`
}
