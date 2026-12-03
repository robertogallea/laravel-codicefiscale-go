package codicefiscale_test

import (
	"errors"
	"testing"
	"time"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
)

func d(y int, m time.Month, day int) codicefiscale.Date {
	return codicefiscale.Date{Year: y, Month: m, Day: day}
}

func emptyRepo() codicefiscale.BirthPlaceRepository {
	return codicefiscale.NewInMemoryBirthPlaceRepository(nil)
}

func TestNewParserNeedsAReferenceDateOrResolver(t *testing.T) {
	_, err := codicefiscale.NewParser(emptyRepo())
	if !errors.Is(err, codicefiscale.ErrNoBirthDateResolver) {
		t.Fatalf("err = %v, want ErrNoBirthDateResolver", err)
	}
}

type fixedResolver struct{ date codicefiscale.Date }

func (r fixedResolver) Resolve(codicefiscale.BirthDateResolutionContext) (codicefiscale.Date, bool) {
	return r.date, true
}

func TestParserUsesACustomResolver(t *testing.T) {
	p, err := codicefiscale.NewParser(emptyRepo(), codicefiscale.WithBirthDateResolver(fixedResolver{d(1970, 1, 1)}))
	if err != nil {
		t.Fatal(err)
	}
	cf, _ := codicefiscale.Parse("RSSMRA95E05H501W")
	got, ok := p.Parse(cf).BirthDate()
	if !ok || got != d(1970, 1, 1) {
		t.Fatalf("BirthDate = %v, %v", got, ok)
	}
}

func resolveWith(t *testing.T, ref codicefiscale.Date, maxAge int, code string) (codicefiscale.Date, bool) {
	t.Helper()
	p, err := codicefiscale.NewParser(emptyRepo(), codicefiscale.WithReferenceDate(ref), codicefiscale.WithMaxAge(maxAge))
	if err != nil {
		t.Fatal(err)
	}
	cf, err := codicefiscale.Parse(code)
	if err != nil {
		t.Fatal(err)
	}
	return p.Parse(cf).BirthDate()
}

func TestMaximumAgeIsInclusiveInWholeYears(t *testing.T) {
	// Born 1995-05-05; the 2095 candidate is always in the future.
	const code = "RSSMRA95E05H501A" // the check character is irrelevant to parsing
	if got, ok := resolveWith(t, d(2025, 5, 5), 30, code); !ok || got != d(1995, 5, 5) {
		t.Errorf("exactly 30: %v, %v", got, ok)
	}
	if got, ok := resolveWith(t, d(2025, 5, 4), 29, code); !ok || got != d(1995, 5, 5) {
		t.Errorf("29 years 364 days: %v, %v", got, ok)
	}
	if got, ok := resolveWith(t, d(2025, 5, 5), 29, code); ok {
		t.Errorf("30 years with a maximum of 29 must be implausible, got %v", got)
	}
	if got, ok := resolveWith(t, d(1990, 1, 1), 120, code); ok {
		t.Errorf("a birth after the reference date must be implausible, got %v", got)
	}
}

func TestLeapDayCandidates(t *testing.T) {
	// 29 February 1900 does not exist; only 2000 remains.
	got, ok := resolveWith(t, d(2026, 12, 1), 120, "RSSMRA00B29H501A")
	if !ok || got != d(2000, 2, 29) {
		t.Fatalf("got %v, %v", got, ok)
	}
}
