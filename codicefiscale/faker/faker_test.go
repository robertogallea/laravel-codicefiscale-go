package faker_test

import (
	"slices"
	"testing"

	cf "github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale/faker"
)

var reference = cf.Date{Year: 2026, Month: 12, Day: 3}

func TestKnownBirthPlacesAreTheTenFixedMunicipalities(t *testing.T) {
	var got []string
	for _, p := range faker.KnownBirthPlaces() {
		d := p.(cf.DomesticBirthPlace)
		istat, _ := d.ISTATCode()
		if _, open := d.ValidTo(); open {
			t.Errorf("%s is not open-ended", d.Name())
		}
		got = append(got, d.Code().String()+" "+d.Name()+" "+d.Province()+" "+istat+" "+d.ValidFrom().String())
	}
	want := []string{
		"H501 ROMA RM 058091 1992-04-04", "F205 MILANO MI 015146 1997-07-26",
		"F839 NAPOLI NA 063049 1929-04-13", "L219 TORINO TO 001272 1889-08-12",
		"G273 PALERMO PA 082053 1929-06-18", "D969 GENOVA GE 010025 1926-02-06",
		"A944 BOLOGNA BO 037006 1937-12-06", "D612 FIRENZE FI 048017 1939-11-15",
		"A662 BARI BA 072006 1937-04-02", "L736 VENEZIA VE 027042 1999-04-17",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}

func TestEveryFakeIsValidAndParsesBackToItsPerson(t *testing.T) {
	repo := cf.NewInMemoryBirthPlaceRepository(faker.KnownBirthPlaces())
	validator, err := cf.NewValidator(repo, cf.WithReferenceDate(reference))
	if err != nil {
		t.Fatal(err)
	}
	parser := validator.Parser()
	f := faker.NewSeeded(1, faker.WithReferenceDate(reference))
	for range 2000 {
		p := f.Person()
		c, err := cf.NewGenerator(nil).Generate(p)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := cf.Parse(c.String()); err != nil {
			t.Fatalf("%v: not structurally valid: %v", p, err)
		}
		if !c.HasValidCheckCharacter() {
			t.Fatalf("%v: wrong check character in %s", p, c)
		}
		if res := validator.Validate(c.String()); !res.IsValid() {
			t.Fatalf("%v: %s fails validation: %v", p, c, res.Errors())
		}
		parsed := parser.Parse(c)
		if d, ok := parsed.BirthDate(); !ok || d != p.BirthDate {
			t.Fatalf("%v: %s parsed back to %v, %v", p, c, d, ok)
		}
		if parsed.Gender() != p.Gender || parsed.BirthPlaceCode() != p.BirthPlaceCode {
			t.Fatalf("%v: %s parsed back to the wrong gender or place", p, c)
		}
	}
}

func TestSameSeedGivesTheSameSequence(t *testing.T) {
	seq := func(seed uint64) []string {
		f := faker.NewSeeded(seed, faker.WithReferenceDate(reference))
		var out []string
		for range 50 {
			out = append(out, f.CodiceFiscale().String())
		}
		return out
	}
	if !slices.Equal(seq(7), seq(7)) {
		t.Fatal("the same seed gave different sequences")
	}
	if slices.Equal(seq(7), seq(8)) {
		t.Fatal("different seeds gave the same sequence")
	}
}

func TestBirthDatesStayInRange(t *testing.T) {
	places := faker.KnownBirthPlaces()
	venezia := places[9]
	from, to := faker.BirthDateRange(venezia, reference)
	if from != (cf.Date{Year: 1999, Month: 4, Day: 17}) || to != reference {
		t.Fatalf("Venezia: %v..%v", from, to)
	}
	roma, torino := places[0], places[3]
	if from, _ := faker.BirthDateRange(torino, reference); from != (cf.Date{Year: 1926, Month: 12, Day: 3}) {
		t.Fatalf("Torino: %v", from)
	}
	if from, _ := faker.BirthDateRange(roma, cf.Date{Year: 2024, Month: 2, Day: 29}); from != (cf.Date{Year: 1992, Month: 4, Day: 4}) {
		t.Fatalf("leap day: %v", from)
	}
	if from, _ := faker.BirthDateRange(torino, cf.Date{Year: 2000, Month: 2, Day: 29}); from != (cf.Date{Year: 1900, Month: 2, Day: 28}) {
		t.Fatalf("leap day clamp: %v", from)
	}
}

func TestCodiceFiscaleIsTheGeneratedCodeOfItsPerson(t *testing.T) {
	g := cf.NewGenerator(nil)
	a := faker.NewSeeded(3, faker.WithReferenceDate(reference))
	b := faker.NewSeeded(3, faker.WithReferenceDate(reference))
	for range 100 {
		want, err := g.Generate(a.Person())
		if err != nil {
			t.Fatal(err)
		}
		if got := b.CodiceFiscale(); got != want {
			t.Fatalf("got %s, want %s", got, want)
		}
	}
}

func TestFakePeopleDrawNamesByGenderAndPlaceFromTheKnownOnes(t *testing.T) {
	f := faker.NewSeeded(5, faker.WithReferenceDate(reference))
	firstByGender := map[cf.Gender]map[string]bool{cf.Male: {}, cf.Female: {}}
	last := map[string]bool{}
	validFrom := map[cf.BirthPlaceCode]cf.Date{}
	for _, p := range faker.KnownBirthPlaces() {
		validFrom[p.Code()] = p.ValidFrom()
	}
	seenPlaces := map[cf.BirthPlaceCode]bool{}
	for range 3000 {
		p := f.Person()
		firstByGender[p.Gender][p.FirstName] = true
		last[p.LastName] = true
		seenPlaces[p.BirthPlaceCode] = true
		from, ok := validFrom[p.BirthPlaceCode]
		if !ok || p.BirthDate.Before(from) {
			t.Fatalf("%v: born before its place existed, or in an unknown place", p)
		}
	}
	if len(seenPlaces) != 10 {
		t.Errorf("only %d of the 10 places were drawn", len(seenPlaces))
	}
	for name := range firstByGender[cf.Male] {
		if firstByGender[cf.Female][name] || last[name] {
			t.Errorf("%s is drawn as more than one kind of name", name)
		}
	}
	for name := range firstByGender[cf.Female] {
		if last[name] {
			t.Errorf("%s is both a first name and a last name", name)
		}
	}
	if len(firstByGender[cf.Male]) == 0 || len(firstByGender[cf.Female]) == 0 {
		t.Error("one gender was never drawn")
	}
}

func TestFakeBirthDateIncludesTheReferenceDateEnd(t *testing.T) {
	// Venezia's code exists from 1999-04-17: with that day as the reference,
	// the only date its people can be born on is that day.
	ref := cf.Date{Year: 1999, Month: 4, Day: 17}
	f := faker.NewSeeded(9, faker.WithReferenceDate(ref))
	venezia := 0
	for range 2000 {
		p := f.Person()
		if p.BirthPlaceCode.String() == "L736" {
			venezia++
			if p.BirthDate != ref {
				t.Fatalf("Venezia person born %v", p.BirthDate)
			}
		}
	}
	if venezia == 0 {
		t.Fatal("no Venezia person drawn")
	}
}

func TestReferenceBeforeSomePlacesStartedDrawsOnlyPlacesValidThen(t *testing.T) {
	repo := cf.NewInMemoryBirthPlaceRepository(faker.KnownBirthPlaces())
	for _, ref := range []cf.Date{{Year: 1950, Month: 1, Day: 1}, {Year: 1889, Month: 8, Day: 12}, {Year: 1999, Month: 4, Day: 16}} {
		validator, err := cf.NewValidator(repo, cf.WithReferenceDate(ref))
		if err != nil {
			t.Fatal(err)
		}
		f := faker.NewSeeded(5, faker.WithReferenceDate(ref))
		for range 500 {
			p := f.Person()
			if p.BirthDate.After(ref) {
				t.Fatalf("ref %s: birth date %s after the reference", ref, p.BirthDate)
			}
			place, ok := repo.Find(p.BirthPlaceCode, ref)
			if !ok || place.ValidFrom().After(ref) {
				t.Fatalf("ref %s: place %s not valid on the reference date", ref, p.BirthPlaceCode)
			}
			c := f.CodiceFiscale()
			if ref.Year < 1900 {
				continue // no pre-1900 birth date parses back: see BirthDateRange
			}
			if res := validator.Validate(c.String()); !res.IsValid() {
				t.Fatalf("ref %s: %s fails validation: %v", ref, c, res.Errors())
			}
		}
	}
}

func TestReferenceBeforeEveryPlacePanicsWithAClearMessage(t *testing.T) {
	defer func() {
		want := "faker: reference date 1889-08-11 is before 1889-08-12, the earliest date a known birthplace is valid from"
		if got := recover(); got != want {
			t.Fatalf("panic = %v, want %q", got, want)
		}
	}()
	faker.NewSeeded(1, faker.WithReferenceDate(cf.Date{Year: 1889, Month: 8, Day: 11})).Person()
}

func TestSeededOutputIsUnchangedFromReferencesWhereEveryPlaceIsValid(t *testing.T) {
	cases := []struct {
		ref  cf.Date
		seed uint64
		want string
	}{
		{cf.Date{Year: 2026, Month: 12, Day: 3}, 1, "LMBNTN95D10D969M BRNMTT16S02F205Y DLCRRT96A07D969H"},
		{cf.Date{Year: 2026, Month: 12, Day: 3}, 7, "GRDLNZ63M11D969B CNTNDR73B26A662C CSTSLV76T48A944S"},
		{cf.Date{Year: 2026, Month: 12, Day: 3}, 42, "GRDMTT99L20G273Q RZZMTT09H07L736J RZZSFN98L22A944S"},
		{cf.Date{Year: 1999, Month: 4, Day: 17}, 1, "LMBNTN76B16D969Q BRNMTT98P13F205P DLCRRT76P02D969T"},
		{cf.Date{Year: 1999, Month: 4, Day: 17}, 7, "GRDLNZ52T14D969D CNTNDR62B03A662P CSTSLV64R68A944K"},
		{cf.Date{Year: 1999, Month: 4, Day: 17}, 42, "GRDMTT79P06G273X RZZMTT99D17L736U RZZSFN79P25A944W"},
	}
	for _, c := range cases {
		f := faker.NewSeeded(c.seed, faker.WithReferenceDate(c.ref))
		got := f.CodiceFiscale().String() + " " + f.CodiceFiscale().String() + " " + f.CodiceFiscale().String()
		if got != c.want {
			t.Errorf("ref %s seed %d: got %s, want %s", c.ref, c.seed, got, c.want)
		}
	}
}
