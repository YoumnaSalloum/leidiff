package diff

import (
	"errors"
	"fmt"
	"io"

	"github.com/YoumnaSalloum/leidiff/internal/domain"
)

// Iterator gives records sorted by LEI, then io.EOF.
type Iterator interface {
	Next() (domain.Record, error)
}

// Join walks two LEI-sorted snapshots side by side, like merging two sorted
// lists, and calls emit for every change. It only needs the current record
// of each side in memory, whatever the size of the files.
func Join(oldIt, newIt Iterator, emit func(Change) error) (map[string]int, error) {
	counts := map[string]int{}
	for _, t := range AllTypes {
		counts[t] = 0
	}

	oldSide := &side{it: oldIt, name: "old"}
	newSide := &side{it: newIt, name: "new"}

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

		var oldGroup, newGroup group
		switch {
		case n == nil || (o != nil && o.LEI < n.LEI): // only in OLD
			oldGroup, err = oldSide.take()
		case o == nil || n.LEI < o.LEI: // only in NEW
			newGroup, err = newSide.take()
		default: // in both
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

// group is everything one snapshot says about one LEI. Usually that is one
// entity; it can also be a reject note, or both (a duplicate row).
type group struct {
	lei    string
	entity *domain.Entity
	reject domain.Reason
}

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
		return nil // rejected on every date it appears: it is already in the rejects files
	}
}

// side reads one snapshot with one record of look-ahead.
type side struct {
	it      Iterator
	name    string
	next    *domain.Record
	eof     bool
	lastLEI string
}

// peek returns the next record without consuming it, or nil at the end.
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
	
	if r.LEI < s.lastLEI {
		return nil, fmt.Errorf("%s snapshot is not sorted: %s after %s", s.name, r.LEI, s.lastLEI)
	}
	s.lastLEI = r.LEI
	s.next = &r // store it in the "waiting" slot
	return s.next, nil
}

// take consumes every record with the next LEI.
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