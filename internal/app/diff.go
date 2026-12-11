package app

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/YoumnaSalloum/leidiff/internal/diff"
	"github.com/YoumnaSalloum/leidiff/internal/domain"
	"github.com/YoumnaSalloum/leidiff/internal/extsort"
	"github.com/YoumnaSalloum/leidiff/internal/snapshot"
)

// DefaultChunkSize is how many records are sorted in memory at once.
const DefaultChunkSize = 200_000

// Summary is the last line of the diff output.
type Summary struct {
	Type    string         `json:"type"` // always "summary"
	Old     snapshot.Stats `json:"old"`
	New     snapshot.Stats `json:"new"`
	Changes map[string]int `json:"changes"`
}

// DiffOptions are the inputs of Diff.
type DiffOptions struct {
	OldPath, NewPath       string
	RejectsOld, RejectsNew string
	ChunkSize              int
}

// Diff compares two snapshots and writes one JSON line per change, then a
// summary line, to out.
//
// The files are too big for memory and may not be sorted, so each one is
// first sorted by LEI on disk. Then the two sorted streams are compared
// side by side.
func Diff(opt DiffOptions, out io.Writer) (Summary, error) {
	summary := Summary{Type: "summary"}

	tmp, err := os.MkdirTemp("", "leidiff-")
	if err != nil {
		return summary, err
	}
	defer os.RemoveAll(tmp)

	oldRecords, oldStats, err := sortSnapshot(opt.OldPath, opt.RejectsOld, filepath.Join(tmp, "old"), opt.ChunkSize)
	if err != nil {
		return summary, err
	}
	defer oldRecords.Close()

	newRecords, newStats, err := sortSnapshot(opt.NewPath, opt.RejectsNew, filepath.Join(tmp, "new"), opt.ChunkSize)
	if err != nil {
		return summary, err
	}
	defer newRecords.Close()

	summary.Old, summary.New = oldStats, newStats

	// A broken file would show up as thousands of false "removed" lines,
	// so we refuse to compare it at all.
	if err := oldStats.Check(); err != nil {
		return summary, fmt.Errorf("OLD file: %w", err)
	}
	if err := newStats.Check(); err != nil {
		return summary, fmt.Errorf("NEW file: %w", err)
	}

	w := bufio.NewWriter(out)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)

	summary.Changes, err = diff.Join(oldRecords, newRecords, func(c diff.Change) error {
		return enc.Encode(c)
	})
	if err != nil {
		return summary, err
	}
	if err := enc.Encode(summary); err != nil {
		return summary, err
	}
	return summary, w.Flush()
}

// sortSnapshot reads one snapshot into records sorted by LEI.
func sortSnapshot(path, rejectsPath, dir string, chunkSize int) (*extsort.Iterator, snapshot.Stats, error) {
	if err := os.Mkdir(dir, 0o700); err != nil {
		return nil, snapshot.Stats{}, err
	}
	sorter := extsort.New(dir, chunkSize)

	stats, err := scanFile(path, rejectsPath, func(row domain.Row) error {
		if row.Entity != nil {
			return sorter.Add(domain.Record{LEI: row.Entity.LEI, Entity: row.Entity})
		}
		// Keep a note for rejected rows that have an LEI, so diff can say
		// "rejected" for them instead of "removed".
		if row.Reject.LEI != "" {
			return sorter.Add(domain.Record{LEI: row.Reject.LEI, Reject: row.Reject.Reason})
		}
		return nil
	})
	if err != nil {
		return nil, stats, err
	}

	records, err := sorter.Sort()
	return records, stats, err
}
