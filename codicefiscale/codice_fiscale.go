package codicefiscale

import (
	"errors"
	"fmt"
	"strings"
)

const codeLength = 16

// phpTrimSet holds the characters PHP's trim() strips by default. Notably it
// excludes form feed and the non-breaking space, and includes NUL and
// vertical tab.
const phpTrimSet = " \t\n\r\x00\x0B"

// ErrInvalidCodiceFiscale is matched, with errors.Is, by every *ParseError.
var ErrInvalidCodiceFiscale = errors.New("codicefiscale: not a structurally valid codice fiscale")

// ParseError says why a string is not a structurally valid codice fiscale.
type ParseError struct {
	// Found is the number of bytes of the trimmed input when its length is
	// wrong; otherwise zero.
	Found int
	// Position is the 0-indexed position, within the trimmed and upper-cased
	// input, of the first byte not allowed there; it is -1 when the length
	// is wrong.
	Position int
}

func (e *ParseError) Error() string {
	if e.Position < 0 {
		return fmt.Sprintf("codicefiscale: a codice fiscale has %d characters, found %d bytes", codeLength, e.Found)
	}
	return fmt.Sprintf("codicefiscale: invalid character at position %d of the codice fiscale", e.Position)
}

// Is reports a match with ErrInvalidCodiceFiscale.
func (e *ParseError) Is(target error) bool {
	return target == ErrInvalidCodiceFiscale
}

// A CodiceFiscale is a structurally valid codice fiscale in its normalized
// (upper-case) form. Parsing checks the shape only: it does not verify the
// check character and needs no birthplace data. A value may be an omocodia
// variant; see Canonical. It is comparable; the zero value is not valid.
type CodiceFiscale struct {
	s string
}

type slot uint8

const (
	slotLetter slot = iota
	slotDigitOrOmocodia
	slotMonth
)

// shape: 6 letters, 2 year digits, a month letter, 2 day digits, a letter,
// 3 digits, a check letter.
var shape = [codeLength]slot{
	slotLetter, slotLetter, slotLetter, slotLetter, slotLetter, slotLetter,
	slotDigitOrOmocodia, slotDigitOrOmocodia, slotMonth,
	slotDigitOrOmocodia, slotDigitOrOmocodia, slotLetter,
	slotDigitOrOmocodia, slotDigitOrOmocodia, slotDigitOrOmocodia, slotLetter,
}

func (s slot) accepts(b byte) bool {
	switch s {
	case slotLetter:
		return b >= 'A' && b <= 'Z'
	case slotDigitOrOmocodia:
		return b >= '0' && b <= '9' || strings.IndexByte(omocodiaLetters, b) >= 0
	default:
		return strings.IndexByte("ABCDEHLMPRST", b) >= 0
	}
}

// Parse trims PHP-style surrounding whitespace, upper-cases ASCII letters
// only, and checks the structure. The error is a *ParseError that matches
// ErrInvalidCodiceFiscale.
func Parse(s string) (CodiceFiscale, error) {
	n := asciiUpper(strings.Trim(s, phpTrimSet))
	if len(n) != codeLength {
		return CodiceFiscale{}, &ParseError{Found: len(n), Position: -1}
	}
	for i := range codeLength {
		if !shape[i].accepts(n[i]) {
			return CodiceFiscale{}, &ParseError{Position: i}
		}
	}
	return CodiceFiscale{s: n}, nil
}

func asciiUpper(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			b[i] = c - 'a' + 'A'
		}
	}
	return string(b)
}

// String returns the normalized 16-character value.
func (c CodiceFiscale) String() string { return c.s }

// CheckCharacter returns the check character stored in c (its last
// character).
func (c CodiceFiscale) CheckCharacter() byte { return c.s[codeLength-1] }

// HasValidCheckCharacter reports whether the stored check character matches
// the first 15 characters.
func (c CodiceFiscale) HasValidCheckCharacter() bool { return VerifyCheckCharacter(c.s) }

// fromPrefix appends the computed check character to 15 validated bytes.
func fromPrefix(first15 []byte) CodiceFiscale {
	check, err := CheckCharacter(string(first15))
	if err != nil {
		panic("codicefiscale: prefix lost the codice fiscale shape: " + err.Error())
	}
	return CodiceFiscale{s: string(first15) + string(check)}
}
