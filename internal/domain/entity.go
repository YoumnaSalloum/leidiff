package domain

const (
	RegistrationStatusDuplicate = "DUPLICATE"
)

type Entity struct {
	LEI                   string                 `json:"lei"`
	Name                  string                 `json:"name,omitempty"`
	OtherNames            []OtherName            `json:"otherNames,omitempty"`
	Jurisdiction          string                 `json:"jurisdiction,omitempty"`
	City                  string                 `json:"city,omitempty"`
	Category              string                 `json:"category,omitempty"`
	EntityStatus          string                 `json:"entityStatus,omitempty"`
	RegistrationStatus    string                 `json:"registrationStatus,omitempty"`
	RegistrationAuthority *RegistrationAuthority `json:"registrationAuthority,omitempty"`
	Successors            []string               `json:"successors,omitempty"`
	SuccessorNames        []string               `json:"successorNames,omitempty"`
	LastUpdate            string                 `json:"lastUpdate,omitempty"`
}

// OtherName is an alternative, previous, trading or transliterated name.
type OtherName struct {
	Name string `json:"name"`
	Type string `json:"type,omitempty"`
	Lang string `json:"lang,omitempty"`
}

type RegistrationAuthority struct {
	ID       string `json:"id,omitempty"`
	EntityID string `json:"entityId,omitempty"`
}

// IsZero reports whether the authority carries no information at all.
func (ra *RegistrationAuthority) IsZero() bool {
	return ra == nil || (ra.ID == "" && ra.EntityID == "")
}

// Equal compares two authorities, treating nil and empty as the same.
func (ra *RegistrationAuthority) Equal(other *RegistrationAuthority) bool {
	if ra.IsZero() || other.IsZero() {
		return ra.IsZero() && other.IsZero()
	}
	return *ra == *other
}
