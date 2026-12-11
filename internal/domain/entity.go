package domain

const RegistrationStatusDuplicate = "DUPLICATE"

// Entity is one company. Empty fields are left out of the JSON.
type Entity struct {
	LEI                   string                 `json:"lei"`
	Name                  string                 `json:"name,omitempty"`
	OtherNames            []OtherName            `json:"otherNames,omitempty"`
	Jurisdiction          string                 `json:"jurisdiction,omitempty"`
	Category              string                 `json:"category,omitempty"`
	EntityStatus          string                 `json:"entityStatus,omitempty"`
	RegistrationStatus    string                 `json:"registrationStatus,omitempty"`
	RegistrationAuthority *RegistrationAuthority `json:"registrationAuthority,omitempty"`
	Successors            []string               `json:"successors,omitempty"`
	// GLEIF gives a successor by name only when the successor has no LEI.
	SuccessorNames []string `json:"successorNames,omitempty"`
	LastUpdate     string   `json:"lastUpdate,omitempty"`
}

type OtherName struct {
	Name string `json:"name"`
	Type string `json:"type,omitempty"`
	Lang string `json:"lang,omitempty"`
}

type RegistrationAuthority struct {
	ID       string `json:"id,omitempty"`
	EntityID string `json:"entityId,omitempty"`
}

func (ra *RegistrationAuthority) IsZero() bool {
	return ra == nil || (ra.ID == "" && ra.EntityID == "")
}

// Equal treats nil and empty as the same, so diff doesn't report a change
// that isn't one.
func (ra *RegistrationAuthority) Equal(other *RegistrationAuthority) bool {
	if ra.IsZero() || other.IsZero() {
		return ra.IsZero() && other.IsZero()
	}
	return *ra == *other
}
