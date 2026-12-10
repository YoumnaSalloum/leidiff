package snapshot

import (
	"errors"
	"io"
	"testing"

	"github.com/YoumnaSalloum/leidiff/internal/domain"
)

// fakeSource returns the given rows, then err (or io.EOF if err is nil).
type fakeSource struct {
	rows []domain.Row
	err  error
}

func (f *fakeSource) Next() (domain.Row, error) {
	if len(f.rows) == 0 {
		if f.err != nil {
			return domain.Row{}, f.err
		}
		return domain.Row{}, io.EOF
	}
	row := f.rows[0]
	f.rows = f.rows[1:]
	return row, nil
}

func good(line int, id string) domain.Row {
	return domain.Row{Line: line, Entity: &domain.Entity{LEI: id, Name: "X"}}
}

func bad(line int, reason domain.Reason) domain.Row {
	return domain.Row{Line: line, Reject: &domain.Issue{Kind: domain.KindRowRejected, Line: line, Reason: reason}}
}

func scanAll(t *testing.T, rows ...domain.Row) (Stats, []domain.Row) {
	t.Helper()
	var seen []domain.Row
	stats, err := Scan(&fakeSource{rows: rows}, func(r domain.Row) error {
		seen = append(seen, r)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return stats, seen
}

func TestDuplicateLEIKeepsTheFirstRow(t *testing.T) {
	const a, b = "0292002717G4T0CH6E65", "2138003CABK6TVCA3L24"
	stats, rows := scanAll(t, good(2, a), good(3, b), good(4, a))

	if stats.Loaded != 2 || stats.Rejected != 1 || stats.RejectsByReason[domain.ReasonDuplicateLEI] != 1 {
		t.Errorf("stats = %+v", stats)
	}
	third := rows[2]
	if third.Entity != nil || third.Reject == nil || third.Reject.Line != 4 || third.Reject.LEI != a {
		t.Errorf("row 4 should be a duplicate reject naming the LEI, got %+v", third)
	}
}

// Rows = Loaded + Rejected: no row disappears.
func TestEveryRowIsCounted(t *testing.T) {
	kept := good(4, "2138003CABK6TVCA3L24")
	kept.FieldIssues = []domain.Issue{{Kind: domain.KindFieldDropped, Reason: domain.ReasonInvalidDate}}

	stats, rows := scanAll(t, good(2, "0292002717G4T0CH6E65"), bad(3, domain.ReasonLEIChecksum), kept, bad(5, domain.ReasonCSVParse))

	if stats.Rows != 4 || stats.Rows != stats.Loaded+stats.Rejected {
		t.Errorf("rows %d, loaded %d, rejected %d", stats.Rows, stats.Loaded, stats.Rejected)
	}
	if stats.FieldsDropped[domain.ReasonInvalidDate] != 1 {
		t.Errorf("dropped field not counted: %+v", stats.FieldsDropped)
	}
	if len(rows) != 4 {
		t.Errorf("handle saw %d rows, want all 4 (rejects too)", len(rows))
	}
}

func TestReadErrorStopsTheScan(t *testing.T) {
	diskErr := errors.New("disk error")
	_, err := Scan(&fakeSource{rows: []domain.Row{good(2, "0292002717G4T0CH6E65")}, err: diskErr},
		func(domain.Row) error { return nil })
	if !errors.Is(err, diskErr) {
		t.Errorf("err = %v, want the read error", err)
	}
}

func TestCheck(t *testing.T) {
	tests := []struct {
		name           string
		rows, rejected int
		want           error
	}{
		{"nothing rejected", 100, 0, nil},
		{"exactly 1% passes", 100, 1, nil},
		{"just over 1% fails", 1000, 11, ErrTooManyReject},
		{"empty file", 0, 0, ErrNoRecords},
		{"every row rejected", 5, 5, ErrNoRecords},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := Stats{Rows: tt.rows, Rejected: tt.rejected, Loaded: tt.rows - tt.rejected}
			if err := s.Check(); !errors.Is(err, tt.want) {
				t.Errorf("Check() = %v, want %v", err, tt.want)
			}
		})
	}
}
