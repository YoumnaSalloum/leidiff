package domain


type Reason string

// Row-level reasons: the whole row is rejected.
const (
	ReasonCSVParse     Reason = "csv_parse_error"
	ReasonFieldCount   Reason = "wrong_field_count"
	ReasonInvalidUTF8  Reason = "invalid_utf8"
	ReasonLEIMissing   Reason = "lei_missing"
	ReasonLEILength    Reason = "lei_invalid_length"
	ReasonLEICharset   Reason = "lei_invalid_characters"
	ReasonLEIChecksum  Reason = "lei_invalid_checksum"
	ReasonDuplicateLEI Reason = "duplicate_lei"
	ReasonMissingName  Reason = "legal_name_missing"
)

// Field-level reasons: the row is kept, one field is dropped.
const (
	ReasonInvalidDate      Reason = "invalid_date"
	ReasonInvalidSuccessor Reason = "invalid_successor_lei"
)

// Issue kinds, written in the rejects file so both kinds can share it.
const (
	KindRowRejected  = "row_rejected"
	KindFieldDropped = "field_dropped"
)


type Issue struct {
	Kind   string `json:"kind"`
	Line   int    `json:"line"`//the line number in the CSV
	LEI    string `json:"lei,omitempty"`//the identifier, even if it's broken
	Field  string `json:"field,omitempty"`//which column (for a dropped field)
	Reason Reason `json:"reason"`
	Detail string `json:"detail,omitempty"`
}

// Row is the outcome of reading one source row: either an Entity (possibly
// with some fields dropped, listed in FieldIssues) or a Reject.
type Row struct {
	Line        int
	Entity      *Entity
	Reject      *Issue
	FieldIssues []Issue
}

// RawLEI returns the LEI text of the row, valid or not, for tracing.
func (r Row) RawLEI() string {
	if r.Entity != nil {
		return r.Entity.LEI
	}
	if r.Reject != nil {
		return r.Reject.LEI
	}
	return ""
}