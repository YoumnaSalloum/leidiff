package diff

import "github.com/YoumnaSalloum/leidiff/internal/domain"

const (
	Added                        = "added"
	Removed                      = "removed"
	RejectedInOld                = "rejected_in_old" // LEI on both dates, row unusable in OLD
	RejectedInNew                = "rejected_in_new" // LEI on both dates, row unusable in NEW
	NameChanged                  = "name_changed"
	EntityStatusChanged          = "entity_status_changed"
	RegistrationStatusChanged    = "registration_status_changed"
	RegistrationAuthorityChanged = "registration_authority_changed"
	SuccessorAdded               = "successor_added"
	MarkedDuplicate              = "marked_duplicate"
)

// AllTypes lists every change type, so the summary always shows all of them.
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

// Successors is the value of successor changes.
type Successors struct {
	LEIs  []string `json:"successors,omitempty"`
	Names []string `json:"successorNames,omitempty"`
}

// Compare returns the changes between two versions of the same entity.
func Compare(before, after *domain.Entity) []Change {
	var changes []Change
	add := func(typ string, oldValue, newValue any) {
		changes = append(changes, Change{Type: typ, LEI: after.LEI, Old: oldValue, New: newValue})
	}

	if before.Name != after.Name {
		add(NameChanged, orNil(before.Name), orNil(after.Name))
	}

	// Entity status is about the company (ACTIVE or INACTIVE).
	// Registration status is about the LEI (ISSUED, LAPSED, RETIRED, ...).
	// A company can be active with a lapsed LEI, so they are reported apart.
	if before.EntityStatus != after.EntityStatus {
		add(EntityStatusChanged, orNil(before.EntityStatus), orNil(after.EntityStatus))
	}
	if before.RegistrationStatus != after.RegistrationStatus {
		add(RegistrationStatusChanged, orNil(before.RegistrationStatus), orNil(after.RegistrationStatus))
	}

	if !before.RegistrationAuthority.Equal(after.RegistrationAuthority) {
		add(RegistrationAuthorityChanged, authorityOrNil(before.RegistrationAuthority), authorityOrNil(after.RegistrationAuthority))
	}
	//only new Successors
	gained := Successors{
		LEIs:  notIn(before.Successors, after.Successors),
		Names: notIn(before.SuccessorNames, after.SuccessorNames),
	}
	if len(gained.LEIs) > 0 || len(gained.Names) > 0 {
		add(SuccessorAdded, nil, gained)
	}

	if before.RegistrationStatus != domain.RegistrationStatusDuplicate &&
		after.RegistrationStatus == domain.RegistrationStatusDuplicate {
		// it marks one DUPLICATE and puts the correct LEI in its successor field.
		add(MarkedDuplicate, nil, Successors{LEIs: after.Successors, Names: after.SuccessorNames})
	}

	return changes
}

// notIn returns the items of list that are not in old.
func notIn(old, list []string) []string {
	var out []string
	for _, item := range list {
		found := false
		for _, o := range old {
			if o == item {
				found = true
				break
			}
		}
		if !found {
			out = append(out, item)
		}
	}
	return out
}

// orNil makes an empty value disappear from the JSON instead of showing "".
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
