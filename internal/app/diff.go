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

// Measured on two 3.3 million row files: the whole diff peaked at 246 MB
// with chunks of 50,000, 368 MB with 200,000 and 861 MB with 800,000, at
// about the same speed. 200,000 leaves plenty of room under the 1 GB limit.
const DefaultChunkSize = 200_000

type Summary struct {
	Type    string         `json:"type"`
	Old     snapshot.Stats `json:"old"`
	New     snapshot.Stats `json:"new"`
	Changes map[string]int `json:"changes"`
}

type DiffOptions struct {
	OldPath, NewPath       string
	RejectsOld, RejectsNew string
	ChunkSize              int
}

// Diff sorts each file by LEI on disk first, because the files are bigger
// than memory and may not be sorted. Then it walks both side by side.
func Diff(opt DiffOptions, out io.Writer) (Summary, error) {
	summary := Summary{Type: "summary"}

	tmp, err := os.MkdirTemp("", "leidiff-")
	if err != nil {
		return summary, err
	}
	defer os.RemoveAll(tmp)

	oldList, oldStats, err := sortFile(opt.OldPath, opt.RejectsOld, filepath.Join(tmp, "old"), opt.ChunkSize)
	if err != nil {
		return summary, err
	}
	defer oldList.Close()

	newList, newStats, err := sortFile(opt.NewPath, opt.RejectsNew, filepath.Join(tmp, "new"), opt.ChunkSize)
	if err != nil {
		return summary, err
	}
	defer newList.Close()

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

	summary.Changes, err = diff.Join(oldList, newList, func(c diff.Change) error {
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

func sortFile(path, rejectsPath, dir string, chunkSize int) (*extsort.Iterator, snapshot.Stats, error) {
	if err := os.Mkdir(dir, 0o700); err != nil {
		return nil, snapshot.Stats{}, err
	}
	sorter := extsort.New(dir, chunkSize)

	stats, err := scanFile(path, rejectsPath, func(row domain.Row) error {
		if row.Entity != nil {
			return sorter.Add(domain.Record{LEI: row.Entity.LEI, Entity: row.Entity})
		}
		// A rejected row with an LEI still goes in, as a note, so diff
		// says "rejected" for it instead of "removed".
		if row.Reject.LEI != "" {
			return sorter.Add(domain.Record{LEI: row.Reject.LEI, Reject: row.Reject.Reason})
		}
		return nil
	})
	if err != nil {
		return nil, stats, err
	}

	list, err := sorter.Sort()
	return list, stats, err
}
