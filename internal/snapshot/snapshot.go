// Package snapshot reads all rows of one snapshot, rejects duplicate LEIs
// and counts what happened to every row.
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

// Scan reads every row from src and passes it to handle, after turning
// repeated LEIs into rejects. The first row with an LEI is kept.
//
// handle decides what to do with each row: load writes it as JSON, diff
// sorts it. So the reading and counting code is written once and used twice.
func Scan(src Source, handle func(domain.Row) error) (Stats, error) {
	stats := Stats{
		RejectsByReason: map[domain.Reason]int{},
		FieldsDropped:   map[domain.Reason]int{},
	}
	// A fixed-size array key is much smaller than a string key: about
	// 100-200 MB for the 3.5 million LEIs of the full file.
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
			if seen[key] { // duplicate row: replace it with a reject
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
	if s.Rejected*100 > s.Rows { // same as Rejected/Rows > 1%, without float rounding
		return fmt.Errorf("%w: %d of %d", ErrTooManyReject, s.Rejected, s.Rows)
	}
	return nil
}
