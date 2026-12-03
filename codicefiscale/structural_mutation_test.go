package codicefiscale_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
)

func TestParseTrimsVerticalTab(t *testing.T) {
	// PHP's trim() strips the vertical tab (and NUL) but not the form feed.
	cf, err := codicefiscale.Parse("\x0BRSSMRA95E05F205Z\x0B")
	if err != nil || cf.String() != "RSSMRA95E05F205Z" {
		t.Errorf("Parse with vertical tabs = %q, %v", cf, err)
	}
}

func TestCheckCharacterErrorDetails(t *testing.T) {
	var ce *codicefiscale.CheckCharacterError

	_, err := codicefiscale.CheckCharacter("RSSMRA95E05F20")
	if !errors.As(err, &ce) || ce.Position != -1 || ce.Found != 14 {
		t.Errorf("wrong length: got %+v, want Position -1 and Found 14", ce)
	}

	_, err = codicefiscale.CheckCharacter("RSSMRA95E05F20!")
	if !errors.As(err, &ce) || ce.Position != 14 || ce.Found != 0 {
		t.Errorf("invalid character: got %+v, want Position 14 and Found 0", ce)
	}

	_, err = codicefiscale.CheckCharacter("rSSMRA95E05F205")
	if !errors.As(err, &ce) || ce.Position != 0 {
		t.Errorf("lower-case character: got %+v, want Position 0", ce)
	}
}

func TestOmocodiaPositionsSetOperations(t *testing.T) {
	if !codicefiscale.NoOmocodiaPositions.IsEmpty() {
		t.Error("the empty set must be empty")
	}
	if codicefiscale.AllOmocodiaPositions.IsEmpty() {
		t.Error("the full set must not be empty")
	}
	one, _ := codicefiscale.OmocodiaPositionsFromIndexes(6)
	if one.IsEmpty() {
		t.Error("a set holding position 6 must not be empty")
	}

	all := codicefiscale.AllOmocodiaPositions
	for _, pos := range []int{0, 5, 8, 11, 15, -1, 100} {
		if all.Contains(pos) {
			t.Errorf("Contains(%d) = true, position is not eligible", pos)
		}
	}
	for _, pos := range codicefiscale.OmocodiaPositionIndexes {
		if !all.Contains(pos) {
			t.Errorf("Contains(%d) = false on the full set", pos)
		}
	}

	p, _ := codicefiscale.OmocodiaPositionsFromIndexes(14, 6, 10)
	if got := p.Indexes(); !slices.Equal(got, []int{6, 10, 14}) {
		t.Errorf("Indexes() = %v, want [6 10 14]", got)
	}
	if p.Len() != 3 {
		t.Errorf("Len() = %d, want 3", p.Len())
	}
	if got := codicefiscale.NoOmocodiaPositions.Indexes(); len(got) != 0 {
		t.Errorf("empty Indexes() = %v", got)
	}
}

func TestOmocodiaVariantsStopsWhenTheLoopBreaks(t *testing.T) {
	cf, err := codicefiscale.Parse("RSSMRA95E05F205Z")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for v := range cf.OmocodiaVariants() {
		n++
		if n == 1 && v != cf.Canonical() {
			t.Errorf("first variant = %s, want the canonical form", v)
		}
		if n == 3 {
			break
		}
	}
	if n != 3 {
		t.Errorf("iterated %d times, want 3", n)
	}
}
