package domain

import (
	"encoding/json"
	"testing"
)

// The brief: "Leave out any field that has no value." These tests pin down
// that an Entity with empty fields produces JSON without those keys.
// Empty fields really disappear from the output: only lei and name appear.
func TestEmptyFieldsAreLeftOutOfJSON(t *testing.T) {
	e := Entity{LEI: "0292002717G4T0CH6E65", Name: "ACME LIMITED"}

	got, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"lei":"0292002717G4T0CH6E65","name":"ACME LIMITED"}`
	if string(got) != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

// With every field filled, the JSON has exactly the names and order the brief asks for.
func TestFullEntityJSONMatchesTheBrief(t *testing.T) {
	e := Entity{
		LEI:                   "0292002717G4T0CH6E65",
		Name:                  "ACME LIMITED",
		OtherNames:            []OtherName{{Name: "ACME", Type: "TRADING_OR_OPERATING_NAME", Lang: "en"}},
		Jurisdiction:          "NG",
		Category:              "GENERAL",
		EntityStatus:          "ACTIVE",
		RegistrationStatus:    "ISSUED",
		RegistrationAuthority: &RegistrationAuthority{ID: "RA000469", EntityID: "264978"},
		Successors:            []string{"2138003CABK6TVCA3L24"},
		LastUpdate:            "2026-11-30",
	}
	got, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"lei":"0292002717G4T0CH6E65","name":"ACME LIMITED",` +
		`"otherNames":[{"name":"ACME","type":"TRADING_OR_OPERATING_NAME","lang":"en"}],` +
		`"jurisdiction":"NG","category":"GENERAL","entityStatus":"ACTIVE","registrationStatus":"ISSUED",` +
		`"registrationAuthority":{"id":"RA000469","entityId":"264978"},` +
		`"successors":["2138003CABK6TVCA3L24"],"lastUpdate":"2026-11-30"}`
	if string(got) != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

// nil and empty authorities count as equal, so diff won't report a fake change.
func TestRegistrationAuthorityEqual(t *testing.T) {
	ra := func(id, entityID string) *RegistrationAuthority {
		return &RegistrationAuthority{ID: id, EntityID: entityID}
	}
	tests := []struct {
		name string
		a, b *RegistrationAuthority
		want bool
	}{
		{"same values", ra("RA000469", "264978"), ra("RA000469", "264978"), true},
		{"different entity ID", ra("RA000469", "264978"), ra("RA000469", "999"), false},
		{"different register", ra("RA000469", "264978"), ra("RA000585", "264978"), false},
		{"nil and nil", nil, nil, true},
		{"nil and empty mean the same: no authority", nil, &RegistrationAuthority{}, true},
		{"nil and a real value", nil, ra("RA000469", "264978"), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.a.Equal(tt.b); got != tt.want {
				t.Errorf("Equal = %v, want %v", got, tt.want)
			}
		})
	}
}
