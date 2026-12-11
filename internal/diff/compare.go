package diff

import (
	"slices"

	"github.com/YoumnaSalloum/leidiff/internal/domain"
)

const (
	Added                        = "added"
	Removed                      = "removed"
	RejectedInOld                = "rejected_in_old"
	RejectedInNew                = "rejected_in_new"
	NameChanged                  = "name_changed"
	EntityStatusChanged          = "entity_status_changed"
	RegistrationStatusChanged    = "registration_status_changed"
	RegistrationAuthorityChanged = "registration_authority_changed"
	SuccessorAdded               = "successor_added"
	MarkedDuplicate              = "marked_duplicate"
)

// AllTypes is listed so the summary shows every type, even with a count of 0.
var AllTypes = []string{
	Added, Removed, RejectedInOld, RejectedInNew,
	NameChanged, EntityStatusChanged, RegistrationStatusChanged,
	RegistrationAuthorityChanged, SuccessorAdded, MarkedDuplicate,
}

type Change struct {
	Type   string         `json:"type"`
	LEI    string         `json:"lei"`
	Old    any            `json:"old,omitempty"`
	New    any            `json:"new,omitempty"`
	Reason domain.Reason  `json:"reason,omitempty"`
	Entity *domain.Entity `json:"entity,omitempty"`
}

type Successors struct {
	LEIs  []string `json:"successors,omitempty"`
	Names []string `json:"successorNames,omitempty"`
}

func Compare(before, after *domain.Entity) []Change {
	var changes []Change
	add := func(typ string, oldValue, newValue any) {
		changes = append(changes, Change{Type: typ, LEI: after.LEI, Old: oldValue, New: newValue})
	}

	if before.Name != after.Name {
		add(NameChanged, orNil(before.Name), orNil(after.Name))
	}

	// Entity status is about the company (ACTIVE / INACTIVE), registration
	// status about the LEI (ISSUED, LAPSED...). A company can be active
	// with a lapsed LEI, so the brief asks to keep them apart.
	if before.EntityStatus != after.EntityStatus {
		add(EntityStatusChanged, orNil(before.EntityStatus), orNil(after.EntityStatus))
	}
	if before.RegistrationStatus != after.RegistrationStatus {
		add(RegistrationStatusChanged, orNil(before.RegistrationStatus), orNil(after.RegistrationStatus))
	}

	if !before.RegistrationAuthority.Equal(after.RegistrationAuthority) {
		add(RegistrationAuthorityChanged, authorityOrNil(before.RegistrationAuthority), authorityOrNil(after.RegistrationAuthority))
	}

	// The brief asks for records *newly* pointing at a successor.
	gained := Successors{
		LEIs:  notIn(before.Successors, after.Successors),
		Names: notIn(before.SuccessorNames, after.SuccessorNames),
	}
	if len(gained.LEIs) > 0 || len(gained.Names) > 0 {
		add(SuccessorAdded, nil, gained)
	}

	if before.RegistrationStatus != domain.RegistrationStatusDuplicate &&
		after.RegistrationStatus == domain.RegistrationStatusDuplicate {
		// For a duplicate, GLEIF puts the LEI to use instead in the
		// successor field, so we show it.
		add(MarkedDuplicate, nil, Successors{LEIs: after.Successors, Names: after.SuccessorNames})
	}

	return changes
}

func notIn(old, list []string) []string {
	var out []string
	for _, x := range list {
		if !slices.Contains(old, x) {
			out = append(out, x)
		}
	}
	return out
}

// orNil leaves an empty value out of the JSON instead of writing "".
func orNil(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func authorityOrNil(ra *domain.RegistrationAuthority) any {
	if ra.IsZero() {
		return nil
	}
	return ra
}
