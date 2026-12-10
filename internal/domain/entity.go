// Package domain has the core types of leidiff. It does not read or write
// files, and it does not import any other package of the project.
package domain

// RegistrationStatusDuplicate marks a record that duplicates another LEI.
const RegistrationStatusDuplicate = "DUPLICATE"

// Entity is one LEI record with the fields the brief asks for.
// An empty field means "no value" and is left out of the JSON.
type Entity struct {
	LEI                   string                 `json:"lei"`
	Name                  string                 `json:"name,omitempty"`
	OtherNames            []OtherName            `json:"otherNames,omitempty"`
	Jurisdiction          string                 `json:"jurisdiction,omitempty"`
	Category              string                 `json:"category,omitempty"`
	EntityStatus          string                 `json:"entityStatus,omitempty"`
	RegistrationStatus    string                 `json:"registrationStatus,omitempty"`
	RegistrationAuthority *RegistrationAuthority `json:"registrationAuthority,omitempty"`
	// Successors are given by LEI. When the successor has no LEI, GLEIF
	// gives only its name, which goes in SuccessorNames.
	Successors     []string `json:"successors,omitempty"`
	SuccessorNames []string `json:"successorNames,omitempty"`
	// LastUpdate is the date of Registration.LastUpdateDate, in UTC.
	LastUpdate string `json:"lastUpdate,omitempty"`
}

// OtherName is a previous, trading, other-language or transliterated name.
type OtherName struct {
	Name string `json:"name"`
	Type string `json:"type,omitempty"`
	Lang string `json:"lang,omitempty"`
}

// RegistrationAuthority is the business register the company is in, and
// the company's number in that register.
type RegistrationAuthority struct {
	ID       string `json:"id,omitempty"`
	EntityID string `json:"entityId,omitempty"`
}

// IsZero reports whether there is no authority at all.
func (ra *RegistrationAuthority) IsZero() bool {
	return ra == nil || (ra.ID == "" && ra.EntityID == "")
}

// Equal compares two authorities. nil and empty count as the same.
func (ra *RegistrationAuthority) Equal(other *RegistrationAuthority) bool {
	if ra.IsZero() || other.IsZero() {
		return ra.IsZero() && other.IsZero()
	}
	return *ra == *other
}
