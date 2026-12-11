package snapshot

import (
	"errors"
	"fmt"
	"io"

	"github.com/YoumnaSalloum/leidiff/internal/domain"
	"github.com/YoumnaSalloum/leidiff/internal/lei"
)

// Source is an interface so tests can feed rows without a CSV file.
// gleifcsv.Reader is the real one.
type Source interface {
	Next() (domain.Row, error)
}

// Rows is always Loaded + Rejected: that is how we know no row was lost.
type Stats struct {
	Rows            int                   `json:"rows"`
	Loaded          int                   `json:"loaded"`
	Rejected        int                   `json:"rejected"`
	RejectsByReason map[domain.Reason]int `json:"rejectsByReason"`
	FieldsDropped   map[domain.Reason]int `json:"fieldsDropped"`
}

var (
	ErrNoRecords      = errors.New("no records loaded")
	ErrTooManyRejects = errors.New("more than 1% of rows rejected")
)

// Scan passes every row to handle.
func Scan(src Source, handle func(domain.Row) error) (Stats, error) {
	stats := Stats{
		RejectsByReason: map[domain.Reason]int{},
		FieldsDropped:   map[domain.Reason]int{},
	}
	// A [20]byte key is much smaller than a string key: about 100-200 MB
	// for the 3.5 million LEIs of the full file.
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

// Check fails if nothing loaded or more than 1% was rejected.
func (s Stats) Check() error {
	if s.Loaded == 0 {
		return fmt.Errorf("%w (%d rows read)", ErrNoRecords, s.Rows)
	}
	// Integers instead of rejected/rows > 0.01, which can round wrongly.
	if s.Rejected*100 > s.Rows {
		return fmt.Errorf("%w: %d of %d", ErrTooManyRejects, s.Rejected, s.Rows)
	}
	return nil
}
