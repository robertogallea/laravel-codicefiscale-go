package codicefiscale_test

import (
	"errors"
	"testing"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
)

func TestCheckCharacterErrors(t *testing.T) {
	for _, in := range []string{"", "RSSMRA95E05F20", "RSSMRA95E05F205Z", "rssmra95e05f205", "RSSMRA95E05F20!"} {
		_, err := codicefiscale.CheckCharacter(in)
		var ce *codicefiscale.CheckCharacterError
		if !errors.Is(err, codicefiscale.ErrInvalidCheckCharacterInput) || !errors.As(err, &ce) {
			t.Errorf("CheckCharacter(%q) error = %v, want a *CheckCharacterError", in, err)
		}
	}
}

func TestOmocodiaPositionsFromIndexes(t *testing.T) {
	p, ok := codicefiscale.OmocodiaPositionsFromIndexes(6, 14)
	if !ok || p.Bits() != 0b100_0001 || !p.Contains(14) || p.Contains(7) {
		t.Errorf("got %v %v", p, ok)
	}
	if _, ok := codicefiscale.OmocodiaPositionsFromIndexes(8); ok {
		t.Error("position 8 is not eligible")
	}
	if _, ok := codicefiscale.OmocodiaPositionsFromBits(0x80); ok {
		t.Error("bit 7 must be rejected")
	}
}
