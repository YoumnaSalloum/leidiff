// Package app connects the packages to real files: it is the code behind
// the load and diff commands.
package app

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/YoumnaSalloum/leidiff/internal/domain"
	"github.com/YoumnaSalloum/leidiff/internal/gleifcsv"
	"github.com/YoumnaSalloum/leidiff/internal/snapshot"
)

// Load reads the snapshot at path and writes one JSON line per entity to
// out. Rejected rows and dropped fields go to the file at rejectsPath.
func Load(path, rejectsPath string, out io.Writer) (snapshot.Stats, error) {
	w := bufio.NewWriter(out) // collects output in memory and writes it in large blocks
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false) // write "&" in names as it is, not as \u0026

	stats, err := scanFile(path, rejectsPath, func(row domain.Row) error {
		if row.Entity == nil {
			return nil
		}
		return enc.Encode(row.Entity)
	})
	if err != nil {
		return stats, err
	}
	return stats, w.Flush()
}

// scanFile reads a snapshot, writes every reject and dropped field to the
// rejects file, and passes each row on to handle.
func scanFile(path, rejectsPath string, handle func(domain.Row) error) (snapshot.Stats, error) {
	in, err := os.Open(path)
	if err != nil {
		return snapshot.Stats{}, err
	}
	defer in.Close()

	reader, err := gleifcsv.NewReader(in)
	if err != nil {
		return snapshot.Stats{}, fmt.Errorf("%s: %w", path, err)
	}

	rejects, err := os.Create(rejectsPath) // creates the rejects file (or empties it if it exists)
	if err != nil {
		return snapshot.Stats{}, err
	}
	rw := bufio.NewWriter(rejects)
	renc := json.NewEncoder(rw)

	stats, err := snapshot.Scan(reader, func(row domain.Row) error {
		if row.Reject != nil {
			if err := renc.Encode(row.Reject); err != nil {
				return err
			}
		}
		for _, issue := range row.FieldIssues {
			if err := renc.Encode(issue); err != nil {
				return err
			}
		}
		return handle(row)
	})

	// The rejects file must be complete even when the scan failed.
	if flushErr := rw.Flush(); err == nil {
		err = flushErr
	}
	if closeErr := rejects.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return stats, fmt.Errorf("%s: %w", path, err)
	}
	return stats, nil
}
