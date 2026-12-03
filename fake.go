package laravelcf

import (
	"go.laravel.com/date"
	"go.laravel.com/factory"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale/faker"
)

// FakeCodiceFiscale returns a random, structurally valid codice fiscale for a
// factory or a seeder, as seen from today's date on the faker's clock.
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
// same code on any day.
func FakeCodiceFiscaleOn(f *factory.Faker, reference date.Date) string {
	place := f.Pick(faker.KnownBirthPlaces()...)
	gender := f.Pick(codicefiscale.Male, codicefiscale.Female)
	from, to := faker.BirthDateRange(place, codicefiscale.Date(reference))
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
