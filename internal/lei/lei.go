// Package lei validates Legal Entity Identifiers as defined by ISO 17442.
//
// An LEI is 20 characters from [0-9A-Z]. The last two characters are
// numeric check digits computed with ISO 7064 MOD 97-10, the same scheme as
// IBANs: map each letter to a number (A=10 ... Z=35), read the result as one
// big decimal number, and the remainder modulo 97 must be 1.
package lei

import "errors"

// Length is the fixed length of an LEI.
const Length = 20

// Validation errors. They are sentinel values so callers can map each one to
// a stable reject reason with errors.Is.
var (
	ErrLength   = errors.New("LEI must be exactly 20 characters")
	ErrCharset  = errors.New("LEI may only contain 0-9 and A-Z")
	ErrCheckPos = errors.New("LEI check digits (characters 19-20) must be numeric")
	ErrChecksum = errors.New("LEI check digits fail ISO 7064 MOD 97-10")
)

// Validate reports whether s is a well-formed LEI with valid check digits.
// It never allocates, so it is cheap to call on millions of rows.
//
// Example of a valid LEI: 2138003CABK6TVCA3L24.
func Validate(s string) error {
	if len(s) != Length {
		return ErrLength
	}

	remainder := 0
	for i := 0; i < Length; i++ {
		v, ok := charValue(s[i])
		if !ok {
			return ErrCharset
		}
		// The last 2 characters are the check digits: they must be digits.
		if i >= Length-2 && v > 9 {
			return ErrCheckPos
		}
		// Letters expand to two decimal digits, digits to one. Folding the
		// remainder as we go keeps the number small (no big.Int needed).
		if v < 10 {
			remainder = (remainder*10 + v) % 97
		} else {
			remainder = (remainder*100 + v) % 97
		}
	}

	if remainder != 1 {
		return ErrChecksum
	}
	return nil
}

func charValue(c byte) (int, bool) {
	switch {
	case c >= '0' && c <= '9': // digits 0-9 keep their value
		return int(c - '0'), true
	case c >= 'A' && c <= 'Z': // letters A-Z become 10-35
		return int(c-'A') + 10, true
	default:
		return 0, false
	}
}
