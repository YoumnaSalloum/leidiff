package lei

import "errors"

const Length = 20

var (
	ErrLength   = errors.New("LEI must be exactly 20 characters")
	ErrCharset  = errors.New("LEI may only contain 0-9 and A-Z, and end in two digits")
	ErrChecksum = errors.New("LEI check digits fail ISO 7064 MOD 97-10")
)

// Validate checks the length, the characters and the check digits.
//
// The check digits work like an IBAN's: letters become numbers (A=10 ...
// Z=35), the whole thing is read as one number, and it must leave
// remainder 1 when divided by 97.
func Validate(s string) error {
	if len(s) != Length {
		return ErrLength
	}

	rem := 0
	for i := 0; i < Length; i++ {
		v, ok := value(s[i])
		if !ok || (i >= Length-2 && v > 9) {
			return ErrCharset
		}
		// The number can have 40 digits, too big for an int, so we keep
		// only the remainder as we go (like long division). This also
		// means no memory is allocated, which matters for millions of rows.
		if v < 10 {
			rem = (rem*10 + v) % 97
		} else {
			rem = (rem*100 + v) % 97
		}
	}

	if rem != 1 {
		return ErrChecksum
	}
	return nil
}

func value(c byte) (int, bool) {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0'), true
	case c >= 'A' && c <= 'Z':
		return int(c-'A') + 10, true
	default:
		return 0, false
	}
}
