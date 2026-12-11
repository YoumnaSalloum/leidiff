package domain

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

// Only the field is dropped; the company is kept.
const ReasonInvalidDate Reason = "invalid_date"

const (
	KindRowRejected  = "row_rejected"
	KindFieldDropped = "field_dropped"
)

// Issue is one line of the rejects file. Line and LEI are there so the
// row can be found again in the CSV.
type Issue struct {
	Kind   string `json:"kind"`
	Line   int    `json:"line"`
	LEI    string `json:"lei,omitempty"`
	Field  string `json:"field,omitempty"`
	Reason Reason `json:"reason"`
	Detail string `json:"detail,omitempty"`
}

// Row is what reading one CSV line gives: an Entity, or a Reject.
type Row struct {
	Line        int
	Entity      *Entity
	Reject      *Issue
	FieldIssues []Issue
}

// Record is the smaller form of a Row that diff sorts and compares.
type Record struct {
	LEI    string  `json:"l"`
	Entity *Entity `json:"e,omitempty"`
	Reject Reason  `json:"r,omitempty"`
}
