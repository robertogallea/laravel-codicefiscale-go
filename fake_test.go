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
