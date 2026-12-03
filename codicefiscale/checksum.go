package codicefiscale

import (
	"errors"
	"fmt"
)

// oddValues maps 0-9 then A-Z to the value used at odd (1-based) positions.
var oddValues = [36]uint8{
	1, 0, 5, 7, 9, 13, 15, 17, 19, 21,
	1, 0, 5, 7, 9, 13, 15, 17, 19, 21, 2, 4, 18, 20, 11, 3, 6, 8, 12, 14, 16, 10, 22, 25, 24, 23,
}

// ErrInvalidCheckCharacterInput is matched, with errors.Is, by every
// *CheckCharacterError.
var ErrInvalidCheckCharacterInput = errors.New("codicefiscale: invalid check character input")

// CheckCharacterError says why a check character could not be computed.
type CheckCharacterError struct {
	// Found is the number of bytes in the prefix when it is not 15; it is
	// zero for an invalid character.
	Found int
	// Position is the 0-indexed position of the offending byte; it is -1
	// when the prefix has the wrong length.
	Position int
}

func (e *CheckCharacterError) Error() string {
	if e.Position < 0 {
		return fmt.Sprintf("codicefiscale: expected 15 characters, found %d bytes", e.Found)
	}
	return fmt.Sprintf("codicefiscale: character at position %d is not A-Z or 0-9", e.Position)
}

// Is reports a match with ErrInvalidCheckCharacterInput.
func (e *CheckCharacterError) Is(target error) bool {
	return target == ErrInvalidCheckCharacterInput
}

func charValue(b byte, position int) (int, bool) {
	var index int
	switch {
	case b >= '0' && b <= '9':
		index = int(b - '0')
	case b >= 'A' && b <= 'Z':
		index = 10 + int(b-'A')
	default:
		return 0, false
	}
	if position%2 == 0 {
		if index < 10 {
			return index, true
		}
		return index - 10, true
	}
	return int(oddValues[index]), true
}

// CheckCharacter computes the check character of the first 15 characters of
// a codice fiscale. The prefix must be upper-case ASCII letters and digits;
// it need not be structurally valid otherwise. The error is a
// *CheckCharacterError.
func CheckCharacter(first15 string) (byte, error) {
	if len(first15) != 15 {
		return 0, &CheckCharacterError{Found: len(first15), Position: -1}
	}
	sum := 0
	for i := range 15 {
		v, ok := charValue(first15[i], i+1)
		if !ok {
			return 0, &CheckCharacterError{Position: i}
		}
		sum += v
	}
	return 'A' + byte(sum%26), nil
}

// VerifyCheckCharacter reports whether the 16th character of code is the
// check character of its first 15. Anything that is not a 16-byte upper-case
// alphanumeric string is reported as false.
func VerifyCheckCharacter(code string) bool {
	if len(code) != 16 {
		return false
	}
	c, err := CheckCharacter(code[:15])
	return err == nil && code[15] == c
}
