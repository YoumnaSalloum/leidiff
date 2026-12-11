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

func Load(path, rejectsPath string, out io.Writer) (snapshot.Stats, error) {
	w := bufio.NewWriter(out)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false) // keep "&" in names, not "&"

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

// scanFile is shared by load and diff: it reads a file, writes every
// reject to the rejects file, and passes each row on to handle.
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

	rejects, err := os.Create(rejectsPath)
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

	// Flush and close even if the scan failed, so the rejects file keeps
	// everything found so far. Close is checked because a write can fail
	// at close (e.g. disk full).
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
