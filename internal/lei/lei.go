package lei

import "errors"


const Length = 20

// Validation errors.
var (
	ErrLength   = errors.New("LEI must be exactly 20 characters")
	ErrCharset  = errors.New("LEI may only contain 0-9 and A-Z")
	ErrCheckPos = errors.New("LEI check digits (characters 19-20) must be numeric")
	ErrChecksum = errors.New("LEI check digits fail ISO 7064 MOD 97-10")
)

// Validate reports whether s is a well-formed LEI with valid check digits.
// It never allocates, so it is cheap to call on millions of rows.
func Validate(s string) error {
	if len(s) != Length {
		return ErrLength
	}

	remainder := 0
	//eg.LEI: 2138003CABK6TVCA3L24
	for i := 0; i < Length; i++ {
		v, ok := charValue(s[i])
		if !ok {
			return ErrCharset
		}
		//for last 2 digits.
		if i >= Length-2 && v > 9 {
			return ErrCheckPos
		}
		
		if v < 10 {
			//Digits [0-9].
			remainder = (remainder*10 + v) % 97
		} else {
			//Letters [A-Z>>10-35].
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
	case c >= '0' && c <= '9':
		return int(c - '0'), true
	case c >= 'A' && c <= 'Z':
		return int(c-'A') + 10, true
	default:
		return 0, false
	}
}