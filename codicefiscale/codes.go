package codicefiscale

import (
	"errors"
	"fmt"
	"strings"
)

// ErrInvalidBirthPlaceCode is matched, with errors.Is, by the *CodeError that
// ParseBirthPlaceCode returns.
var ErrInvalidBirthPlaceCode = errors.New("codicefiscale: not a birthplace code (a letter and three digits)")

// ErrInvalidCountryCode is matched, with errors.Is, by the *CodeError that
// ParseCountryCode returns, and by a foreign birthplace built without a
// country code (ADR-0005).
var ErrInvalidCountryCode = errors.New("codicefiscale: not a country code (three letters, ISO alpha-3)")

// CodeError says that a string is not a BirthPlaceCode or a CountryCode.
type CodeError struct {
	// Input is the normalized input.
	Input string
	kind  error
}

func (e *CodeError) Error() string { return fmt.Sprintf("%v: %q", e.kind, e.Input) }

// Is reports a match with ErrInvalidBirthPlaceCode or ErrInvalidCountryCode,
// whichever applies.
func (e *CodeError) Is(target error) bool { return target == e.kind }

func isUpperLetters(s string) bool {
	for i := range len(s) {
		if s[i] < 'A' || s[i] > 'Z' {
			return false
		}
	}
	return true
}

// A BirthPlaceCode is the 4-character cadastral code embedded in positions
// 12-15 of a codice fiscale (e.g. H501 for Roma). It is distinct from, and
// never equal to, an ISTAT code. It is comparable; the zero value is not a
// valid code.
type BirthPlaceCode struct {
	s string
}

// ParseBirthPlaceCode trims PHP-style surrounding whitespace, upper-cases
// ASCII letters, and requires a letter followed by three digits.
func ParseBirthPlaceCode(s string) (BirthPlaceCode, error) {
	n := asciiUpper(strings.Trim(s, phpTrimSet))
	ok := len(n) == 4 && n[0] >= 'A' && n[0] <= 'Z'
	for i := 1; ok && i < 4; i++ {
		ok = n[i] >= '0' && n[i] <= '9'
	}
	if !ok {
		return BirthPlaceCode{}, &CodeError{Input: n, kind: ErrInvalidBirthPlaceCode}
	}
	return BirthPlaceCode{s: n}, nil
}

// String returns the normalized (upper-case) code.
func (c BirthPlaceCode) String() string { return c.s }

// IsForeign reports whether the code denotes a country or territory
// (Z-prefixed).
func (c BirthPlaceCode) IsForeign() bool { return strings.HasPrefix(c.s, "Z") }

// IsZero reports whether c is the zero value.
func (c BirthPlaceCode) IsZero() bool { return c.s == "" }

// A CountryCode is an ISO alpha-3 code: a country's own current code, the
// former code of a ceased state (SUN, PCZ), or, for a territory with no code
// of its own, the code of the state it belongs to today (ADR-0005). A valid
// one is never empty. It is comparable; the zero value is not valid.
type CountryCode struct {
	s string
}

// ParseCountryCode trims PHP-style surrounding whitespace, upper-cases ASCII
// letters, and requires three letters.
func ParseCountryCode(s string) (CountryCode, error) {
	n := asciiUpper(strings.Trim(s, phpTrimSet))
	if len(n) != 3 || !isUpperLetters(n) {
		return CountryCode{}, &CodeError{Input: n, kind: ErrInvalidCountryCode}
	}
	return CountryCode{s: n}, nil
}

// String returns the normalized (upper-case) code.
func (c CountryCode) String() string { return c.s }

// IsZero reports whether c is the zero value.
func (c CountryCode) IsZero() bool { return c.s == "" }
