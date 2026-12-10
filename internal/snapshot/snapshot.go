package snapshot

import (
	"errors"
	"fmt"
	"io"

	"github.com/YoumnaSalloum/leidiff/internal/domain"
	"github.com/YoumnaSalloum/leidiff/internal/lei"
)

// Source gives rows one at a time. gleifcsv.Reader is a Source.
type Source interface {
	Next() (domain.Row, error)
}

// Stats counts rows. Rows is always Loaded + Rejected.
type Stats struct {
	Rows            int                   `json:"rows"`
	Loaded          int                   `json:"loaded"`
	Rejected        int                   `json:"rejected"`
	RejectsByReason map[domain.Reason]int `json:"rejectsByReason"`
	FieldsDropped   map[domain.Reason]int `json:"fieldsDropped"`
}

var (
	ErrNoRecords     = errors.New("no records loaded")
	ErrTooManyReject = errors.New("more than 1% of rows rejected")
)

// Scan reads every row from src and passes it to handle,
// the reading and counting code is written once and used twice
func Scan(src Source, handle func(domain.Row) error) (Stats, error) {
	stats := Stats{
		RejectsByReason: map[domain.Reason]int{},
		FieldsDropped:   map[domain.Reason]int{},
	}
	// creates an empty map of 20 bytes
	seen := make(map[[lei.Length]byte]bool)

	for {
		row, err := src.Next()
		if errors.Is(err, io.EOF) {
			return stats, nil
		}
		if err != nil {
			return stats, fmt.Errorf("after row %d: %w", stats.Rows, err)
		}
		stats.Rows++

		if row.Entity != nil {
			var key [lei.Length]byte
			copy(key[:], row.Entity.LEI)
			//[duplicate row]replace row with reject if its 0 and false se seen it
			if seen[key] {
				row = domain.Row{Line: row.Line, Reject: &domain.Issue{
					Kind: domain.KindRowRejected, Line: row.Line, LEI: row.Entity.LEI,
					Reason: domain.ReasonDuplicateLEI, Detail: "first row with this LEI was kept",
				}}
			} else {
				seen[key] = true
			}
		}

		if row.Reject != nil {
			stats.Rejected++
			stats.RejectsByReason[row.Reject.Reason]++
		} else {
			stats.Loaded++
			for _, issue := range row.FieldIssues {
				stats.FieldsDropped[issue.Reason]++
			}
		}

		if err := handle(row); err != nil {
			return stats, err
		}
	}
}

// Check applies the brief's rule: fail if nothing was loaded or if more
// than 1% of rows were rejected. Exactly 1% passes.
func (s Stats) Check() error {
	if s.Loaded == 0 {
		return fmt.Errorf("%w (%d rows read)", ErrNoRecords, s.Rows)
	}
	if s.Rejected*100 > s.Rows { // same as Rejected/Rows > 1%
		return fmt.Errorf("%w: %d of %d", ErrTooManyReject, s.Rejected, s.Rows)
	}
	return nil
}