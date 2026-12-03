package codicefiscale_test

import (
	"errors"
	"testing"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
)

func TestItalianNameNormalizerMatchesPHPOnTrickyInput(t *testing.T) {
	// Expectations computed with PHP's ItalianNameNormalizer: mb_strtoupper
	// uses full case mapping, so ß is SS and the ﬃ ligature is FFI.
	for in, want := range map[string]string{
		"  Nicolò  ":  "NICOLO",
		"D'Angelo":    "DANGELO",
		"Anna-Maria":  "ANNAMARIA",
		"Strauß":      "STRAUSS",
		"ﬃ":           "FFI",
		"Çiçek Ñandú": "CICEKNANDU",
		"Мария 123":   "",
		"Škoda":       "KODA", // Š is not in the diacritics table, so it is dropped
		"ÿ":           "",
		"Ångström":    "ANGSTROM",
		" Rossi ":     "ROSSI",
	} {
		if got := (codicefiscale.ItalianNameNormalizer{}).Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestGenerateRejectsImpossiblePeopleWithTypedErrors(t *testing.T) {
	g := codicefiscale.NewGenerator(nil)
	code := mustCode(t, "H501")
	good := codicefiscale.Person{
		FirstName: "Mario", LastName: "Rossi", BirthDate: codicefiscale.Date{Year: 1980, Month: 1, Day: 1},
		BirthPlaceCode: code, Gender: codicefiscale.Male,
	}
	if cf, err := g.Generate(good); err != nil || cf.String() != "RSSMRA80A01H501U" {
		t.Fatalf("Generate = %v, %v", cf, err)
	}

	for name, tc := range map[string]struct {
		mutate func(*codicefiscale.Person)
		is     error
		field  codicefiscale.PersonField
	}{
		"no birthplace code": {func(p *codicefiscale.Person) { p.BirthPlaceCode = codicefiscale.BirthPlaceCode{} }, codicefiscale.ErrInvalidBirthPlaceCode, codicefiscale.PersonFieldBirthPlace},
		"not a date":         {func(p *codicefiscale.Person) { p.BirthDate.Day = 31; p.BirthDate.Month = 4 }, codicefiscale.ErrInvalidBirthDate, codicefiscale.PersonFieldBirthDate},
		"year before 0":      {func(p *codicefiscale.Person) { p.BirthDate.Year = -1 }, codicefiscale.ErrBirthYearOutOfRange, codicefiscale.PersonFieldBirthDate},
		"no gender":          {func(p *codicefiscale.Person) { p.Gender = 0 }, codicefiscale.ErrInvalidGender, codicefiscale.PersonFieldGender},
	} {
		p := good
		tc.mutate(&p)
		cf, err := g.Generate(p)
		var ge *codicefiscale.GenerationError
		if !errors.Is(err, tc.is) || !errors.As(err, &ge) || ge.Field != tc.field {
			t.Errorf("%s: error %v, want a *GenerationError on %s matching %v", name, err, tc.field, tc.is)
		}
		if cf.String() != "" {
			t.Errorf("%s: returned the code %s with an error", name, cf)
		}
	}
}

func TestGenerateUsesACustomNameNormalizer(t *testing.T) {
	g := codicefiscale.NewGenerator(nil, codicefiscale.WithNameNormalizer(fixedNormalizer("BCD")))
	cf, err := g.Generate(codicefiscale.Person{
		FirstName: "x", LastName: "y", BirthDate: codicefiscale.Date{Year: 1980, Month: 1, Day: 1},
		BirthPlaceCode: mustCode(t, "H501"), Gender: codicefiscale.Male,
	})
	if err != nil || cf.String()[:6] != "BCDBCD" {
		t.Fatalf("got %v, %v", cf, err)
	}
}

type fixedNormalizer string

func (n fixedNormalizer) Normalize(string) string { return string(n) }

func TestGeneratedCodesParseBackAndMatchTheirPerson(t *testing.T) {
	repo := codicefiscale.NewInMemoryBirthPlaceRepository(nil)
	g := codicefiscale.NewGenerator(repo)
	born := codicefiscale.Date{Year: 1962, Month: 2, Day: 28}
	ref := codicefiscale.Date{Year: 2026, Month: 12, Day: 3}
	m, err := codicefiscale.NewMatcher(repo, codicefiscale.WithReferenceDate(ref))
	if err != nil {
		t.Fatal(err)
	}
	for _, gender := range []codicefiscale.Gender{codicefiscale.Male, codicefiscale.Female} {
		p := codicefiscale.Person{
			FirstName: "Zoë", LastName: "Dell'Acqua", BirthDate: born,
			BirthPlaceCode: mustCode(t, "Z135"), Gender: gender,
		}
		cf, err := g.Generate(p)
		if err != nil {
			t.Fatal(err)
		}
		res := m.Match(cf, codicefiscale.PartialPersonOf(p))
		if !res.Matches() || len(res.Skipped()) != 0 {
			t.Errorf("%s: %+v", cf, res)
		}
	}
}

func TestMatcherSharesTheParserAndRequiresAReferenceDate(t *testing.T) {
	repo := codicefiscale.NewInMemoryBirthPlaceRepository(nil)
	if _, err := codicefiscale.NewMatcher(repo); !errors.Is(err, codicefiscale.ErrNoBirthDateResolver) {
		t.Fatalf("err = %v", err)
	}
	parser, _ := codicefiscale.NewParser(repo, codicefiscale.WithReferenceDate(codicefiscale.Date{Year: 2026, Month: 12, Day: 3}))
	if codicefiscale.NewMatcherWithParser(parser).Parser() != parser {
		t.Fatal("the matcher does not share the parser")
	}
	if codicefiscale.NewGenerator(repo).Repository() != codicefiscale.BirthPlaceRepository(repo) {
		t.Fatal("the generator does not share the repository")
	}
}
