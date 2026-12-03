package laravelcf

import (
	"go.laravel.com/date"
	"go.laravel.com/factory"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale/faker"
)

// FakeCodiceFiscale returns a random, structurally valid codice fiscale for a
// factory or a seeder, as seen from today's date on the faker's clock. It
// panics, like [FakeCodiceFiscaleOn], when that date is before 1889-08-12.
//
// It draws only from the public methods of f (Pick, FirstName, LastName and
// DateBetween), so a seeded Faker, such as the one laraveltest seeds from the
// test's name, gives the same code every time. The birthplace is one of the ten
// municipalities of [faker.KnownBirthPlaces], so no dataset is needed. The code
// is built by the core Generator, so its check character is right and it is in
// Canonical form (no omocodia substitution); it passes [Rule].
//
// A Faker with no Clock reads the real time, so a seed gives the same code only
// within a day; use [FakeCodiceFiscaleOn] to pin the reference date.
//
// To store it in a model field of type [codicefiscale.CodiceFiscale], parse it
// with [codicefiscale.Parse].
func FakeCodiceFiscale(f *factory.Faker) string {
	return FakeCodiceFiscaleOn(f, date.Of(f.Now()))
}

// FakeCodiceFiscaleOn is like [FakeCodiceFiscale] with the reference date
// given: birth dates fall in the 100 years up to reference (and never before
// the birthplace's current era), so the same seed and the same date give the
// same code on any day. The birthplace is drawn only among those of
// [faker.KnownBirthPlaces] already valid on reference, in their original order,
// so for a reference from 1999-04-17 on a seed gives the same code as before
// that filter.
//
// FakeCodiceFiscaleOn panics when reference is before 1889-08-12, the date the
// earliest known birthplace (Torino) is valid from.
func FakeCodiceFiscaleOn(f *factory.Faker, reference date.Date) string {
	ref := codicefiscale.Date(reference)
	var places []codicefiscale.BirthPlace
	var earliest codicefiscale.Date
	for i, p := range faker.KnownBirthPlaces() {
		if i == 0 || p.ValidFrom().Before(earliest) {
			earliest = p.ValidFrom()
		}
		if !p.ValidFrom().After(ref) {
			places = append(places, p)
		}
	}
	if len(places) == 0 {
		panic("laravelcf: reference date " + ref.String() + " is before " + earliest.String() + ", the earliest date a known birthplace is valid from")
	}
	place := f.Pick(places...)
	gender := f.Pick(codicefiscale.Male, codicefiscale.Female)
	from, to := faker.BirthDateRange(place, ref)
	// The core released before BirthDateRange stopped at 1900, the first date a
	// two-digit year resolves to; do it here so either core gives the same range.
	if first := (codicefiscale.Date{Year: 1900, Month: 1, Day: 1}); !ref.Before(first) && first.After(from) {
		from = first
	}
	birthDate := f.DateBetween(date.Date(from), date.Date(to))

	person := codicefiscale.Person{
		FirstName:      f.FirstName(),
		LastName:       f.LastName(),
		BirthDate:      codicefiscale.Date(birthDate),
		BirthPlaceCode: place.Code(),
		Gender:         gender,
	}
	code, err := codicefiscale.NewGenerator(nil).Generate(person)
	if err != nil {
		panic("laravelcf: a fake person is always encodable: " + err.Error())
	}
	return code.String()
}
