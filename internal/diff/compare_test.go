package diff

import (
	"reflect"
	"testing"

	"github.com/YoumnaSalloum/leidiff/internal/domain"
)

const testLEI = "0292002717G4T0CH6E65"

// entity returns one real company; change edits one field, so each test
// case differs in exactly one thing.
func entity(change func(e *domain.Entity)) *domain.Entity {
	e := &domain.Entity{
		LEI: testLEI, Name: "FBNQUEST MERCHANT BANK LIMITED",
		EntityStatus: "ACTIVE", RegistrationStatus: "ISSUED",
		RegistrationAuthority: &domain.RegistrationAuthority{ID: "RA000469", EntityID: "264978"},
	}
	if change != nil {
		change(e)
	}
	return e
}

func TestCompare(t *testing.T) {
	tests := []struct {
		name          string
		before, after func(*domain.Entity)
		want          []Change
	}{
		{
			name: "no change",
		},
		{
			name:  "a field we don't compare changed",
			after: func(e *domain.Entity) { e.LastUpdate = "2026-11-30" },
		},
		{
			name:  "renamed (real case from the sample)",
			after: func(e *domain.Entity) { e.Name = "QUEST MERCHANT BANK LIMITED" },
			want:  []Change{{Type: NameChanged, LEI: testLEI, Old: "FBNQUEST MERCHANT BANK LIMITED", New: "QUEST MERCHANT BANK LIMITED"}},
		},
		{
			name:  "company closed: entity status",
			after: func(e *domain.Entity) { e.EntityStatus = "INACTIVE" },
			want:  []Change{{Type: EntityStatusChanged, LEI: testLEI, Old: "ACTIVE", New: "INACTIVE"}},
		},
		{
			name:  "LEI not renewed: registration status",
			after: func(e *domain.Entity) { e.RegistrationStatus = "LAPSED" },
			want:  []Change{{Type: RegistrationStatusChanged, LEI: testLEI, Old: "ISSUED", New: "LAPSED"}},
		},
		{
			name:  "status lost: new value left out, not an empty string",
			after: func(e *domain.Entity) { e.EntityStatus = "" },
			want:  []Change{{Type: EntityStatusChanged, LEI: testLEI, Old: "ACTIVE", New: nil}},
		},
		{
			name:  "register changed the company's number",
			after: func(e *domain.Entity) { e.RegistrationAuthority.EntityID = "9429043312757" },
			want: []Change{{Type: RegistrationAuthorityChanged, LEI: testLEI,
				Old: &domain.RegistrationAuthority{ID: "RA000469", EntityID: "264978"},
				New: &domain.RegistrationAuthority{ID: "RA000469", EntityID: "9429043312757"}}},
		},
		{
			name:   "nil and empty authority are the same",
			before: func(e *domain.Entity) { e.RegistrationAuthority = nil },
			after:  func(e *domain.Entity) { e.RegistrationAuthority = &domain.RegistrationAuthority{} },
		},
		{
			name: "new successor by LEI and by name",
			after: func(e *domain.Entity) {
				e.Successors = []string{"549300HL61IEHZL72936"}
				e.SuccessorNames = []string{"Stolt-Nielsen BV"}
			},
			want: []Change{{Type: SuccessorAdded, LEI: testLEI,
				New: Successors{LEIs: []string{"549300HL61IEHZL72936"}, Names: []string{"Stolt-Nielsen BV"}}}},
		},
		{
			name:   "a successor we already had is not new",
			before: func(e *domain.Entity) { e.Successors = []string{"549300HL61IEHZL72936"} },
			after:  func(e *domain.Entity) { e.Successors = []string{"549300HL61IEHZL72936"} },
		},
		{
			name: "marked as duplicate of another LEI",
			after: func(e *domain.Entity) {
				e.RegistrationStatus = "DUPLICATE"
				e.Successors = []string{"2138003CABK6TVCA3L24"}
			},
			want: []Change{
				{Type: RegistrationStatusChanged, LEI: testLEI, Old: "ISSUED", New: "DUPLICATE"},
				{Type: SuccessorAdded, LEI: testLEI, New: Successors{LEIs: []string{"2138003CABK6TVCA3L24"}}},
				{Type: MarkedDuplicate, LEI: testLEI, New: Successors{LEIs: []string{"2138003CABK6TVCA3L24"}}},
			},
		},
		{
			name:   "already a duplicate is not newly marked",
			before: func(e *domain.Entity) { e.RegistrationStatus = "DUPLICATE" },
			after:  func(e *domain.Entity) { e.RegistrationStatus = "DUPLICATE" },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Compare(entity(tt.before), entity(tt.after))
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got  %+v\nwant %+v", got, tt.want)
			}
		})
	}
}

func TestBothStatusesChangingGiveTwoLines(t *testing.T) {
	got := Compare(entity(nil), entity(func(e *domain.Entity) {
		e.EntityStatus, e.RegistrationStatus = "INACTIVE", "RETIRED"
	}))
	if len(got) != 2 || got[0].Type != EntityStatusChanged || got[1].Type != RegistrationStatusChanged {
		t.Errorf("got %+v, want one entity status line and one registration status line", got)
	}
}
