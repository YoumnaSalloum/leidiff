// Package gleifcsv reads GLEIF Golden Copy CSV files.
package gleifcsv

import (
	"bufio"
	"encoding/csv"
	"errors"
	"fmt"
	"io"

	"github.com/YoumnaSalloum/leidiff/internal/domain"
	"github.com/YoumnaSalloum/leidiff/internal/lei"
)

// Reader reads a snapshot one row at a time, so memory use does not grow
// with the file size.
type Reader struct {
	csv  *csv.Reader
	cols columns
}

// NewReader reads the header row and finds the columns we need.
func NewReader(r io.Reader) (*Reader, error) {
	// bufio with a 1 MB buffer reads the file in large blocks.
	cr := csv.NewReader(bufio.NewReaderSize(r, 1<<20))
	cr.FieldsPerRecord = -1 // we check the field count ourselves, to reject the row with a reason
	cr.ReuseRecord = true

	header, err := cr.Read()
	if errors.Is(err, io.EOF) {
		return nil, errors.New("file is empty")
	}
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}

	cols, err := resolveColumns(header)
	if err != nil {
		return nil, err
	}
	return &Reader{csv: cr, cols: cols}, nil
}

// Next returns the next row, or io.EOF after the last one.
// A bad row is not an error: it comes back with Reject set.
func (r *Reader) Next() (domain.Row, error) {
	record, err := r.csv.Read() // the list of values of one row

	var parseErr *csv.ParseError
	if errors.As(err, &parseErr) {
		return rejected(parseErr.StartLine, "", domain.ReasonCSVParse, parseErr.Error()), nil
	}
	if err != nil {
		return domain.Row{}, err
	}

	line, _ := r.csv.FieldPos(0) // the line number, for the rejects file
	return r.parse(line, record), nil
}

func (r *Reader) parse(line int, record []string) domain.Row {
	if len(record) != r.cols.width {
		detail := fmt.Sprintf("%d fields, header has %d", len(record), r.cols.width)
		return rejected(line, get(record, r.cols.lei, cleanName), domain.ReasonFieldCount, detail)
	}

	// Trim only: a broken LEI is shown as it is.
	// In GLEIF's file the LEI is record[0], e.g. "529900D1POL0P3G9JM53".
	id := cleanName(record[r.cols.lei])
	if id == "" {
		return rejected(line, "", domain.ReasonLEIMissing, "")
	}
	if err := lei.Validate(id); err != nil {
		return rejected(line, id, leiReason(err), err.Error())
	}

	name := cleanName(record[r.cols.legalName]) // record[1] in GLEIF's file, e.g. "F.L.I. GmbH"
	if name == "" {
		return rejected(line, id, domain.ReasonMissingName, "")
	}

	e := &domain.Entity{
		LEI:                id,
		Name:               name,
		Jurisdiction:       cleanCode(record[r.cols.jurisdiction]), // record[190], e.g. "DE"
		Category:           cleanCode(record[r.cols.category]),
		EntityStatus:       cleanCode(record[r.cols.entityStatus]),
		RegistrationStatus: cleanCode(record[r.cols.registrationStatus]),
		OtherNames:         append(readNames(record, r.cols.otherNames), readNames(record, r.cols.translitNames)...),
	}
	row := domain.Row{Line: line, Entity: e}

	raID, raEntityID := cleanCode(record[r.cols.raID]), cleanCode(record[r.cols.raEntityID])
	if raID != "" || raEntityID != "" {
		e.RegistrationAuthority = &domain.RegistrationAuthority{ID: raID, EntityID: raEntityID}
	}

	// A bad date drops the date, not the company: otherwise diff would
	// wrongly report the company as removed.
	if raw := cleanCode(record[r.cols.lastUpdate]); raw != "" {
		if date, ok := toUTCDate(raw); ok {
			e.LastUpdate = date
		} else {
			row.FieldIssues = append(row.FieldIssues, domain.Issue{
				Kind: domain.KindFieldDropped, Line: line, LEI: id,
				Field: colLastUpdate, Reason: domain.ReasonInvalidDate, Detail: raw,
			})
		}
	}

	// GLEIF gives a successor by LEI, or by name only when it has no LEI.
	// If there is an LEI, take it; if not, take the name.
	for _, s := range r.cols.successors {
		if succLEI := get(record, s.lei, cleanCode); succLEI != "" {
			e.Successors = append(e.Successors, succLEI)
		} else if succName := get(record, s.name, cleanName); succName != "" {
			e.SuccessorNames = append(e.SuccessorNames, succName)
		}
	}

	return row
}

func readNames(record []string, groups []nameColumns) []domain.OtherName {
	var names []domain.OtherName
	for _, g := range groups {
		name := get(record, g.name, cleanCode)
		if name == "" {
			continue
		}
		names = append(names, domain.OtherName{
			Name: name,
			Type: get(record, g.typ, cleanCode),
			Lang: get(record, g.lang, cleanCode),
		})
	}
	return names
}

// get returns the cleaned value of column i, or "" if the file has no such column.
func get(record []string, i int, clean func(string) string) string {
	if i < 0 || i >= len(record) {
		return ""
	}
	return clean(record[i])
}

func leiReason(err error) domain.Reason {
	switch {
	case errors.Is(err, lei.ErrLength):
		return domain.ReasonLEILength
	case errors.Is(err, lei.ErrChecksum):
		return domain.ReasonLEIChecksum
	default: // ErrCharset or ErrCheckPos
		return domain.ReasonLEICharset
	}
}

func rejected(line int, id string, reason domain.Reason, detail string) domain.Row {
	return domain.Row{Line: line, Reject: &domain.Issue{
		Kind: domain.KindRowRejected, Line: line, LEI: id, Reason: reason, Detail: detail,
	}}
}
