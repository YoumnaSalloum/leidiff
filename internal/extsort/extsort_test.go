package extsort

import (
	"errors"
	"fmt"
	"io"
	"math/rand"
	"sort"
	"testing"

	"github.com/YoumnaSalloum/leidiff/internal/domain"
)

func sortAll(t *testing.T, chunkSize int, in []domain.Record) []domain.Record {
	t.Helper()
	s := New(t.TempDir(), chunkSize)
	for _, r := range in {
		if err := s.Add(r); err != nil {
			t.Fatal(err)
		}
	}
	it, err := s.Sort()
	if err != nil {
		t.Fatal(err)
	}
	defer it.Close()

	var out []domain.Record
	for {
		r, err := it.Next()
		if errors.Is(err, io.EOF) {
			return out
		}
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
}

func TestSortedWhateverTheChunkSize(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	var in []domain.Record
	for i := 0; i < 2000; i++ {
		in = append(in, domain.Record{LEI: fmt.Sprintf("LEI%05d", rng.Intn(1500))}) // some repeats
	}
	var want []string
	for _, r := range in {
		want = append(want, r.LEI)
	}
	sort.Strings(want)

	// 1: one record per file. 7: many files. 5000: all in memory.
	for _, size := range []int{1, 7, 5000} {
		t.Run(fmt.Sprint("chunk ", size), func(t *testing.T) {
			got := sortAll(t, size, in)
			if len(got) != len(want) {
				t.Fatalf("got %d records, want %d: some were lost or doubled", len(got), len(want))
			}
			for i := range want {
				if got[i].LEI != want[i] {
					t.Fatalf("position %d: got %s, want %s", i, got[i].LEI, want[i])
				}
			}
		})
	}
}

func TestEntityDataSurvivesTheDisk(t *testing.T) {
	in := []domain.Record{
		{LEI: "B", Entity: &domain.Entity{LEI: "B", Name: "Beta", Successors: []string{"A"}}},
		{LEI: "A", Reject: domain.ReasonLEIChecksum},
	}
	got := sortAll(t, 1, in) // chunk 1 forces both through files
	if got[0].LEI != "A" || got[0].Reject != domain.ReasonLEIChecksum {
		t.Errorf("first = %+v", got[0])
	}
	if got[1].Entity == nil || got[1].Entity.Name != "Beta" || got[1].Entity.Successors[0] != "A" {
		t.Errorf("second = %+v", got[1])
	}
}

func TestEmptyInput(t *testing.T) {
	if got := sortAll(t, 10, nil); len(got) != 0 {
		t.Errorf("got %v, want nothing", got)
	}
}
