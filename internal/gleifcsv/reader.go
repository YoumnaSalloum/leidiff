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

// Reader reads one row at a time, so memory doesn't grow with the file.
type Reader struct {
	csv  *csv.Reader
	cols columns
}

func NewReader(r io.Reader) (*Reader, error) {
	cr := csv.NewReader(bufio.NewReaderSize(r, 1<<20))
	// We check the field count ourselves, so a bad row is rejected with a
	// reason instead of stopping the read.
	cr.FieldsPerRecord = -1
	cr.ReuseRecord = true

	header, err := cr.Read()
	if errors.Is(err, io.EOF) {
		return nil, errors.New("file is empty")
	}
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}

	cols, err := findColumns(header)
	if err != nil {
		return nil, err
	}
	return &Reader{csv: cr, cols: cols}, nil
}

// Next returns io.EOF after the last row. A bad row is not an error: it
// comes back as a reject, so one broken row doesn't stop the whole file.
func (r *Reader) Next() (domain.Row, error) {
	fields, err := r.csv.Read()

	var parseErr *csv.ParseError
	if errors.As(err, &parseErr) {
		return rejected(parseErr.StartLine, "", domain.ReasonCSVParse, parseErr.Error()), nil
	}
	if err != nil {
		return domain.Row{}, err
	}

	line, _ := r.csv.FieldPos(0)
	return r.parse(line, fields), nil
}

func (r *Reader) parse(line int, fields []string) domain.Row {
	if len(fields) != r.cols.width {
		detail := fmt.Sprintf("%d fields, header has %d", len(fields), r.cols.width)
		return rejected(line, get(fields, r.cols.lei, cleanName), domain.ReasonFieldCount, detail)
	}

	//a broken LEI goes to the rejects file as it is.
	id := cleanName(fields[r.cols.lei])
	if id == "" {
		return rejected(line, "", domain.ReasonLEIMissing, "")
	}
	if err := lei.Validate(id); err != nil {
		return rejected(line, id, leiReason(err), err.Error())
	}

	name := cleanName(fields[r.cols.legalName])
	if name == "" {
		return rejected(line, id, domain.ReasonMissingName, "")
	}

	e := &domain.Entity{
		LEI:                id,
		Name:               name,
		Jurisdiction:       cleanCode(fields[r.cols.jurisdiction]),
		Category:           cleanCode(fields[r.cols.category]),
		EntityStatus:       cleanCode(fields[r.cols.entityStatus]),
		RegistrationStatus: cleanCode(fields[r.cols.registrationStatus]),
		OtherNames:         append(readNames(fields, r.cols.otherNames), readNames(fields, r.cols.translitNames)...),
	}
	row := domain.Row{Line: line, Entity: e}

	raID, raEntityID := cleanCode(fields[r.cols.raID]), cleanCode(fields[r.cols.raEntityID])
	if raID != "" || raEntityID != "" {
		e.RegistrationAuthority = &domain.RegistrationAuthority{ID: raID, EntityID: raEntityID}
	}

	// A bad date drops only the date. Rejecting the row would make diff
	// report the company as removed, which would be false.
	if raw := cleanCode(fields[r.cols.lastUpdate]); raw != "" {
		if date, ok := toUTCDate(raw); ok {
			e.LastUpdate = date
		} else {
			row.FieldIssues = append(row.FieldIssues, domain.Issue{
				Kind: domain.KindFieldDropped, Line: line, LEI: id,
				Field: colLastUpdate, Reason: domain.ReasonInvalidDate, Detail: raw,
			})
		}
	}

	for _, s := range r.cols.successors {
		if succLEI := get(fields, s.lei, cleanCode); succLEI != "" {
			e.Successors = append(e.Successors, succLEI)
		} else if succName := get(fields, s.name, cleanName); succName != "" {
			e.SuccessorNames = append(e.SuccessorNames, succName)
		}
	}

	return row
}

func readNames(fields []string, groups []nameColumns) []domain.OtherName {
	var names []domain.OtherName
	for _, g := range groups {
		name := get(fields, g.name, cleanCode)
		if name == "" {
			continue
		}
		names = append(names, domain.OtherName{
			Name: name,
			Type: get(fields, g.typ, cleanCode),
			Lang: get(fields, g.lang, cleanCode),
		})
	}
	return names
}

// get is for columns that may be missing (position -1): indexing with -1
// would crash.
func get(fields []string, i int, clean func(string) string) string {
	if i < 0 || i >= len(fields) {
		return ""
	}
	return clean(fields[i])
}

func leiReason(err error) domain.Reason {
	switch {
	case errors.Is(err, lei.ErrLength):
		return domain.ReasonLEILength
	case errors.Is(err, lei.ErrChecksum):
		return domain.ReasonLEIChecksum
	default:
		return domain.ReasonLEICharset
	}
}

func rejected(line int, id string, reason domain.Reason, detail string) domain.Row {
	return domain.Row{Line: line, Reject: &domain.Issue{
		Kind: domain.KindRowRejected, Line: line, LEI: id, Reason: reason, Detail: detail,
	}}
}
