// Package extsort sorts records by LEI when there are too many to sort in
// memory: it sorts them in chunks, writes each sorted chunk to a temporary
// file, then reads all the files back together in order.
package extsort

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"

	"github.com/YoumnaSalloum/leidiff/internal/domain"
)

// Sorter keeps at most chunkSize records in memory.
type Sorter struct {
	dir       string
	chunkSize int
	buf       []domain.Record
	files     []string
}

// New returns a Sorter that writes its temporary files into dir.
func New(dir string, chunkSize int) *Sorter {
	return &Sorter{dir: dir, chunkSize: chunkSize}
}

// Add adds one record. When the buffer is full it is written to disk.
func (s *Sorter) Add(r domain.Record) error {
	s.buf = append(s.buf, r)
	if len(s.buf) >= s.chunkSize {
		return s.flush()
	}
	return nil
}

// Sort returns all added records in LEI order.
func (s *Sorter) Sort() (*Iterator, error) {
	if len(s.files) == 0 {
		// Everything fitted in memory: no files needed.
		sortByLEI(s.buf)
		return &Iterator{mem: s.buf}, nil
	}
	if err := s.flush(); err != nil {
		return nil, err
	}
	return openFiles(s.files)
}

// flush sorts the buffer and writes it to a new file.
func (s *Sorter) flush() error {
	if len(s.buf) == 0 {
		return nil
	}
	sortByLEI(s.buf)

	path := filepath.Join(s.dir, fmt.Sprintf("chunk-%d.jsonl", len(s.files)))
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	enc := json.NewEncoder(w)
	for _, r := range s.buf {
		if err := enc.Encode(r); err != nil {
			f.Close()
			return err
		}
	}
	if err := w.Flush(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}

	s.files = append(s.files, path)
	s.buf = s.buf[:0]
	return nil
}

func sortByLEI(records []domain.Record) {
	sort.Slice(records, func(i, j int) bool { return records[i].LEI < records[j].LEI })
}

// Iterator returns records in LEI order, from memory or from the files.
type Iterator struct {
	mem    []domain.Record
	chunks []*chunk
}

// chunk is one sorted file and the next record waiting in it.
type chunk struct {
	file *os.File
	dec  *json.Decoder
	next domain.Record
	done bool
}

func openFiles(paths []string) (*Iterator, error) {
	it := &Iterator{}
	for _, path := range paths {
		f, err := os.Open(path)
		if err != nil {
			it.Close()
			return nil, err
		}
		c := &chunk{file: f, dec: json.NewDecoder(bufio.NewReader(f))}
		it.chunks = append(it.chunks, c)
		if err := c.read(); err != nil {
			it.Close()
			return nil, err
		}
	}
	return it, nil
}

// read loads the next record of the chunk, or marks it done.
func (c *chunk) read() error {
	var r domain.Record
	err := c.dec.Decode(&r)
	if errors.Is(err, io.EOF) {
		c.done = true
		return nil
	}
	if err != nil {
		return fmt.Errorf("read %s: %w", c.file.Name(), err)
	}
	c.next = r
	return nil
}

// Next returns the next record, or io.EOF when there are no more.
func (it *Iterator) Next() (domain.Record, error) {
	if it.chunks == nil {
		if len(it.mem) == 0 {
			return domain.Record{}, io.EOF
		}
		r := it.mem[0]
		it.mem = it.mem[1:]
		return r, nil
	}

	// Each chunk is sorted, so the smallest record overall is the smallest
	// of the chunks' next records. There are only a few dozen chunks even
	// for the full file, so a simple loop is fast enough.
	var smallest *chunk
	for _, c := range it.chunks {
		if !c.done && (smallest == nil || c.next.LEI < smallest.next.LEI) {
			smallest = c
		}
	}
	if smallest == nil {
		return domain.Record{}, io.EOF
	}

	r := smallest.next
	if err := smallest.read(); err != nil {
		return domain.Record{}, err
	}
	return r, nil
}

// Close closes the files. Deleting them is the caller's job.
func (it *Iterator) Close() error {
	var errs []error
	for _, c := range it.chunks {
		errs = append(errs, c.file.Close())
	}
	return errors.Join(errs...)
}
