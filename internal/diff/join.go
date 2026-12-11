package diff

import (
	"errors"
	"fmt"
	"io"

	"github.com/YoumnaSalloum/leidiff/internal/domain"
)

// Iterator is an interface so tests can use a plain list instead of
// sorted files on disk. extsort.Iterator is the real one.
type Iterator interface {
	Next() (domain.Record, error)
}

// Join walks two LEI-sorted lists side by side, like checking two sorted
// attendance lists together. Only the current record of each list is in
// memory, which is how diff works on files bigger than memory.
func Join(oldList, newList Iterator, emit func(Change) error) (map[string]int, error) {
	counts := map[string]int{}
	for _, t := range AllTypes {
		counts[t] = 0
	}

	oldSide := &side{it: oldList, name: "old"}
	newSide := &side{it: newList, name: "new"}

	for {
		o, err := oldSide.peek()
		if err != nil {
			return counts, err
		}
		n, err := newSide.peek()
		if err != nil {
			return counts, err
		}
		if o == nil && n == nil {
			return counts, nil
		}

		// Both lists are sorted, so if OLD's LEI is smaller, it can't
		// appear later in NEW: it is only in OLD. And the other way round.
		var oldGroup, newGroup group
		switch {
		case n == nil || (o != nil && o.LEI < n.LEI):
			oldGroup, err = oldSide.take()
		case o == nil || n.LEI < o.LEI:
			newGroup, err = newSide.take()
		default:
			oldGroup, err = oldSide.take()
			if err == nil {
				newGroup, err = newSide.take()
			}
		}
		if err != nil {
			return counts, err
		}

		for _, c := range compareGroups(oldGroup, newGroup) {
			counts[c.Type]++
			if err := emit(c); err != nil {
				return counts, err
			}
		}
	}
}

// group is everything one file says about one LEI. It can be an entity
// and a reject at once, when the file has a duplicate row.
type group struct {
	lei    string
	entity *domain.Entity
	reject domain.Reason
}

// A row that is broken on one date is "rejected", not "added" or
// "removed": the company exists, we just couldn't read it.
func compareGroups(o, n group) []Change {
	switch {
	case o.entity != nil && n.entity != nil:
		return Compare(o.entity, n.entity)
	case o.entity != nil && n.reject != "":
		return []Change{{Type: RejectedInNew, LEI: o.lei, Reason: n.reject, Entity: o.entity}}
	case o.entity != nil:
		return []Change{{Type: Removed, LEI: o.lei, Entity: o.entity}}
	case n.entity != nil && o.reject != "":
		return []Change{{Type: RejectedInOld, LEI: n.lei, Reason: o.reject, Entity: n.entity}}
	case n.entity != nil:
		return []Change{{Type: Added, LEI: n.lei, Entity: n.entity}}
	default:
		return nil // rejected on both dates: already in the rejects files
	}
}

// side reads one list with one record of look-ahead: Join must see the
// next LEI to decide, without using it up yet.
type side struct {
	it      Iterator
	name    string
	next    *domain.Record
	eof     bool
	lastLEI string
}

func (s *side) peek() (*domain.Record, error) {
	if s.next != nil || s.eof {
		return s.next, nil
	}
	r, err := s.it.Next()
	if errors.Is(err, io.EOF) {
		s.eof = true
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s snapshot: %w", s.name, err)
	}
	// Unsorted input would give false adds and removes, so stop instead.
	if r.LEI < s.lastLEI {
		return nil, fmt.Errorf("%s snapshot is not sorted: %s after %s", s.name, r.LEI, s.lastLEI)
	}
	s.lastLEI = r.LEI
	s.next = &r
	return s.next, nil
}

// take uses up every record with the next LEI.
func (s *side) take() (group, error) {
	first, err := s.peek()
	if err != nil || first == nil {
		return group{}, err
	}
	g := group{lei: first.LEI}
	for {
		r, err := s.peek()
		if err != nil {
			return g, err
		}
		if r == nil || r.LEI != g.lei {
			return g, nil
		}
		if r.Entity != nil && g.entity == nil {
			g.entity = r.Entity
		}
		if r.Reject != "" && g.reject == "" {
			g.reject = r.Reject
		}
		s.next = nil
	}
}
