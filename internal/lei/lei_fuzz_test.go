package lei

import "testing"

// FuzzValidate feeds Validate random strings. It checks two things for
// any input: Validate never crashes, and anything it accepts really is
// 20 characters from 0-9 and A-Z.
func FuzzValidate(f *testing.F) {
	f.Add("0292002717G4T0CH6E65") // valid
	f.Add("39120001VMK3CA5KYR24") // bad check digits
	f.Add("")
	f.Fuzz(func(t *testing.T, s string) {
		if Validate(s) != nil {
			return
		}
		if len(s) != Length {
			t.Fatalf("accepted %q with length %d", s, len(s))
		}
		for _, c := range s {
			if !(c >= '0' && c <= '9' || c >= 'A' && c <= 'Z') {
				t.Fatalf("accepted %q with character %q", s, c)
			}
		}
	})
}
