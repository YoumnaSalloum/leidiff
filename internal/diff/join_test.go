package diff

import (
	"errors"
	"io"
	"reflect"
	"testing"

	"github.com/YoumnaSalloum/leidiff/internal/domain"
)

type listIterator struct{ records []domain.Record }

func (l *listIterator) Next() (domain.Record, error) {
	if len(l.records) == 0 {
		return domain.Record{}, io.EOF
	}
	r := l.records[0]
	l.records = l.records[1:]
	return r, nil
}

func ent(id, name string) domain.Record {
	return domain.Record{LEI: id, Entity: &domain.Entity{LEI: id, Name: name}}
}

func rej(id string) domain.Record {
	return domain.Record{LEI: id, Reject: domain.ReasonLEIChecksum}
}

func join(t *testing.T, oldRecords, newRecords []domain.Record) ([]string, map[string]int) {
	t.Helper()
	var lines []string
	counts, err := Join(&listIterator{oldRecords}, &listIterator{newRecords}, func(c Change) error {
		lines = append(lines, c.Type+":"+c.LEI)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return lines, counts
}

func TestJoin(t *testing.T) {
	oldRecords := []domain.Record{
		ent("A", "Alpha"),
		ent("B", "Beta"),          // gone in NEW
		ent("C", "Gamma"),         // unreadable in NEW
		rej("D"),                  // unreadable in OLD
		rej("E"),                  // unreadable on both dates
		ent("F", "Phi"), rej("F"), // a duplicate row: the entity counts
	}
	newRecords := []domain.Record{
		ent("A", "Alpha Ltd"),
		rej("C"),
		ent("D", "Delta"),
		rej("E"),
		ent("F", "Phi"),
		ent("G", "Gee"), // new LEI
	}
	got, counts := join(t, oldRecords, newRecords)

	want := []string{"name_changed:A", "removed:B", "rejected_in_new:C", "rejected_in_old:D", "added:G"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %v\nwant %v", got, want)
	}
	if counts[Added] != 1 || counts[Removed] != 1 || len(counts) != len(AllTypes) {
		t.Errorf("counts = %v", counts)
	}
}

func TestJoinWithOneSideEmpty(t *testing.T) {
	if got, _ := join(t, nil, []domain.Record{ent("A", "x")}); !reflect.DeepEqual(got, []string{"added:A"}) {
		t.Errorf("empty OLD: %v", got)
	}
	if got, _ := join(t, []domain.Record{ent("A", "x")}, nil); !reflect.DeepEqual(got, []string{"removed:A"}) {
		t.Errorf("empty NEW: %v", got)
	}
}

func TestJoinStopsOnUnsortedInput(t *testing.T) {
	unsorted := &listIterator{[]domain.Record{ent("B", "b"), ent("A", "a")}}
	_, err := Join(unsorted, &listIterator{}, func(Change) error { return nil })
	if err == nil {
		t.Error("unsorted input was accepted")
	}
}

func TestJoinStopsWhenWritingFails(t *testing.T) {
	writeErr := errors.New("disk full")
	_, err := Join(&listIterator{}, &listIterator{[]domain.Record{ent("A", "a")}}, func(Change) error { return writeErr })
	if !errors.Is(err, writeErr) {
		t.Errorf("err = %v, want %v", err, writeErr)
	}
}
