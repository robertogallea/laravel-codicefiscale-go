// Package faker makes random, structurally valid codici fiscali for tests and
// seeders, with the standard library only.
//
// Every value is built from a person drawn from KnownBirthPlaces: ten
// well-known municipalities whose current era is fixed in code, so no dataset
// is needed (PHP ADR-0007). It is not a copy of the downloadable birthplace
// data (ADR-0001), and the list stays that narrow on purpose. The check
// character is computed, and the code parses back, against a repository that
// holds the known birthplaces, to the person it was made from.
//
// The codici fiscali come from the core Generator, fed with a codicefiscale.Person
// from Faker.Person, so the names are encoded exactly as the Generator encodes
// any name.
//
// # Reproducibility
//
// A Faker draws only from the *rand.Rand it is given, so the same seed gives
// the same sequence, provided the reference date is the same. By default the
// reference date is today (UTC), so values are stable within a day; pin it
// with WithReferenceDate for values that never change.
//
// The core README has an example, which go test checks:
// https://github.com/robertogallea/laravel-codicefiscale-go/blob/main/codicefiscale/README.md#fake-data.
package faker
