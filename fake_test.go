package laravelcf_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/factory"

	laravelcf "github.com/robertogallea/laravel-codicefiscale-go"
	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale/faker"
)

var fakeReference = date.Date{Year: 2026, Month: 12, Day: 3}

func TestTheSameFakerSeedGivesTheSameCodiceFiscale(t *testing.T) {
	a := &factory.Faker{Seed: 7}
	b := &factory.Faker{Seed: 7}
	for range 20 {
		first := laravelcf.FakeCodiceFiscaleOn(a, fakeReference)
		second := laravelcf.FakeCodiceFiscaleOn(b, fakeReference)
		if first != second {
			t.Fatalf("seed 7 gave %s then %s", first, second)
		}
	}
	if laravelcf.FakeCodiceFiscaleOn(&factory.Faker{Seed: 8}, fakeReference) == laravelcf.FakeCodiceFiscaleOn(&factory.Faker{Seed: 7}, fakeReference) {
		t.Errorf("different seeds gave the same codice fiscale")
	}
}

func TestEveryFakeCodiceFiscalePassesValidation(t *testing.T) {
	validator, err := codicefiscale.NewValidator(
		codicefiscale.NewInMemoryBirthPlaceRepository(knownBirthPlaces()),
		codicefiscale.WithReferenceDate(codicefiscale.Date(fakeReference)))
	if err != nil {
		t.Fatal(err)
	}
	for seed := uint64(1); seed <= 40; seed++ {
		f := &factory.Faker{Seed: seed}
		for range 25 {
			code := laravelcf.FakeCodiceFiscaleOn(f, fakeReference)
			if result := validator.Validate(code); !result.IsValid() {
				t.Fatalf("%s (seed %d) failed: %v", code, seed, result.Errors())
			}
		}
	}
}

func TestFakeCodiceFiscaleReadsTheFakersClockForItsReferenceDate(t *testing.T) {
	f := &factory.Faker{Seed: 3, Clock: func() time.Time { return time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC) }}
	g := &factory.Faker{Seed: 3}
	if laravelcf.FakeCodiceFiscale(f) != laravelcf.FakeCodiceFiscaleOn(g, fakeReference) {
		t.Errorf("the faker's clock is not the reference date")
	}
}

func knownBirthPlaces() []codicefiscale.BirthPlace { return faker.KnownBirthPlaces() }

func TestFakeCodiceFiscaleOnPinsTheReferenceDate(t *testing.T) {
	// The same seed seen from two different reference dates draws birth dates
	// from two different ranges, so the codes differ somewhere, whatever the
	// clock says today.
	early := date.Date{Year: 2005, Month: 6, Day: 15}
	late := date.Date{Year: 2026, Month: 12, Day: 3}
	differs := false
	for seed := uint64(1); seed <= 40; seed++ {
		a := laravelcf.FakeCodiceFiscaleOn(&factory.Faker{Seed: seed}, early)
		b := laravelcf.FakeCodiceFiscaleOn(&factory.Faker{Seed: seed}, late)
		if a != b {
			differs = true
		}
		if a != laravelcf.FakeCodiceFiscaleOn(&factory.Faker{Seed: seed}, early) {
			t.Fatalf("seed %d is not reproducible for a fixed reference date", seed)
		}
	}
	if !differs {
		t.Errorf("the reference date has no effect on the fake codici fiscali")
	}
}

func TestFakeCodiceFiscaleOnBeforeSomePlacesStartedDrawsOnlyPlacesValidThen(t *testing.T) {
	repo := codicefiscale.NewInMemoryBirthPlaceRepository(faker.KnownBirthPlaces())
	for _, ref := range []date.Date{{Year: 1950, Month: 1, Day: 1}, {Year: 1889, Month: 8, Day: 12}, {Year: 1999, Month: 4, Day: 16}} {
		validator, err := codicefiscale.NewValidator(repo, codicefiscale.WithReferenceDate(codicefiscale.Date(ref)))
		if err != nil {
			t.Fatal(err)
		}
		f := &factory.Faker{Seed: 5}
		for range 500 {
			code := laravelcf.FakeCodiceFiscaleOn(f, ref)
			if ref.Year < 1900 {
				continue // no pre-1900 birth date parses back: see faker.BirthDateRange
			}
			if res := validator.Validate(code); !res.IsValid() {
				t.Fatalf("ref %s: %s fails validation: %v", ref, code, res.Errors())
			}
			parsed, err := codicefiscale.Parse(code)
			if err != nil {
				t.Fatal(err)
			}
			pc := validator.Parser().Parse(parsed)
			birth, ok := pc.BirthDate()
			if !ok || codicefiscale.Date(birth).After(codicefiscale.Date(ref)) {
				t.Fatalf("ref %s: %s birth date %v after the reference", ref, code, birth)
			}
			place, found := repo.Find(pc.BirthPlaceCode(), codicefiscale.Date(ref))
			if !found || place.ValidFrom().After(codicefiscale.Date(ref)) {
				t.Fatalf("ref %s: %s place not valid on the reference date", ref, code)
			}
		}
	}
}

func TestFakeCodiceFiscaleOnBeforeEveryPlacePanicsWithAClearMessage(t *testing.T) {
	defer func() {
		want := "laravelcf: reference date 1889-08-11 is before 1889-08-12, the earliest date a known birthplace is valid from"
		if got := recover(); got != want {
			t.Fatalf("panic = %v, want %q", got, want)
		}
	}()
	laravelcf.FakeCodiceFiscaleOn(&factory.Faker{Seed: 1}, date.Date{Year: 1889, Month: 8, Day: 11})
}

func TestFakeCodiceFiscaleOnSeededOutputIsUnchangedFromReferencesWhereEveryPlaceIsValid(t *testing.T) {
	cases := []struct {
		ref  date.Date
		seed uint64
		want string
	}{
		{date.Date{Year: 2026, Month: 12, Day: 3}, 1, "VRGCRY95D10D969G LNNSNN16S02F205E PTLCRY96A07D969A"},
		{date.Date{Year: 2026, Month: 12, Day: 3}, 7, "SCHMTT63M11D969I NDRNTL73B26A662C SCHSLN76T48A944E"},
		{date.Date{Year: 2026, Month: 12, Day: 3}, 42, "SKLFAE99L20G273U SWFLSE09H07L736I TRPLRN98L22A944K"},
		{date.Date{Year: 1999, Month: 4, Day: 17}, 1, "VRGCRY76B16D969K LNNSNN98P13F205V PTLCRY76P02D969M"},
		{date.Date{Year: 1999, Month: 4, Day: 17}, 7, "SCHMTT52T14D969K NDRNTL62B03A662P SCHSLN64R68A944W"},
		{date.Date{Year: 1999, Month: 4, Day: 17}, 42, "SKLFAE79P06G273B SWFLSE99D17L736T TRPLRN79P25A944O"},
	}
	for _, c := range cases {
		f := &factory.Faker{Seed: c.seed}
		got := laravelcf.FakeCodiceFiscaleOn(f, c.ref) + " " + laravelcf.FakeCodiceFiscaleOn(f, c.ref) + " " + laravelcf.FakeCodiceFiscaleOn(f, c.ref)
		if got != c.want {
			t.Errorf("ref %s seed %d: got %s, want %s", c.ref, c.seed, got, c.want)
		}
	}
}
