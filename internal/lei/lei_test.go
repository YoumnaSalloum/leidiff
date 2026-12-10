package lei

import (
	"errors"
	"testing"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want error
	}{
		// Real LEIs from the GLEIF sample.
		{"valid, digits and letters", "0292002717G4T0CH6E65", nil},
		{"valid, mostly letters", "2138003CABK6TVCA3L24", nil},
		{"valid, all digits", "31570010000000073621", nil},
		{"valid, mixed with letters at the end", "1595LAHHWJFD74WBKC36", nil},

		// Published by GLEIF but with bad check digits: an ANNULLED record
		// whose successor is the corrected LEI. We must reject it, not crash
		// and not silently accept it.
		{"real published LEI with bad checksum", "39120001VMK3CA5KYR24", ErrChecksum},

		{"one digit changed", "0292002717G4T0CH6E66", ErrChecksum},
		{"two adjacent chars swapped", "2902002717G4T0CH6E65", ErrChecksum},
		{"lowercase is not allowed", "0292002717g4t0ch6e65", ErrCharset},
		{"inner space", "0292002717G4 0CH6E65", ErrCharset},
		{"letter in check digits", "0292002717G4T0CH6EA5", ErrCheckPos},
		{"empty", "", ErrLength},
		{"19 chars", "0292002717G4T0CH6E6", ErrLength},
		{"21 chars", "0292002717G4T0CH6E650", ErrLength},
		// "É" is 2 bytes in UTF-8, so the byte length is 21, not 20.
		{"non-ASCII letter", "0292002717G4T0CH6É65", ErrLength},
		{"non-ASCII letter, 20 bytes", "029200271G4T0CH6É65", ErrCharset},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Validate(tt.in); !errors.Is(got, tt.want) {
				t.Errorf("Validate(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func BenchmarkValidate(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = Validate("0292002717G4T0CH6E65")
	}
}
