package faker

import (
	"math/rand/v2"
	"time"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
)

// maxFakeAgeYears is how far back a fake birth date reaches: within the
// default resolver's 120-year window, so a generated code always parses back
// to its own date.
const maxFakeAgeYears = 100

// KnownBirthPlaces returns the ten municipalities fake codici fiscali are born
// in: Roma, Milano, Napoli, Torino, Palermo, Genova, Bologna, Firenze, Bari
// and Venezia, each as its current domestic era. The slice is a fresh copy.
func KnownBirthPlaces() []codicefiscale.BirthPlace {
	place := func(code, name, province, istat string, year int, month time.Month, day int) codicefiscale.BirthPlace {
		c, err := codicefiscale.ParseBirthPlaceCode(code)
		if err != nil {
			panic(err) // a fixed, valid code
		}
		p, err := codicefiscale.NewDomesticBirthPlace(c, name, province, istat,
			codicefiscale.Date{Year: year, Month: month, Day: day}, nil)
		if err != nil {
			panic(err)
		}
		return p
	}
	return []codicefiscale.BirthPlace{
		place("H501", "ROMA", "RM", "058091", 1992, time.April, 4),
		place("F205", "MILANO", "MI", "015146", 1997, time.July, 26),
		place("F839", "NAPOLI", "NA", "063049", 1929, time.April, 13),
		place("L219", "TORINO", "TO", "001272", 1889, time.August, 12),
		place("G273", "PALERMO", "PA", "082053", 1929, time.June, 18),
		place("D969", "GENOVA", "GE", "010025", 1926, time.February, 6),
		place("A944", "BOLOGNA", "BO", "037006", 1937, time.December, 6),
		place("D612", "FIRENZE", "FI", "048017", 1939, time.November, 15),
		place("A662", "BARI", "BA", "072006", 1937, time.April, 2),
		place("L736", "VENEZIA", "VE", "027042", 1999, time.April, 17),
	}
}

// BirthDateRange returns the inclusive range a fake birth date at place is
// drawn from, as seen from reference: the last 100 years, and never before the
// place's current era began.
//
// The range never starts before 1900-01-01, the first date a two-digit year
// resolves to, unless reference itself is before 1900: then every date drawn is
// a pre-1900 one, which a parser cannot read back, and the range is the dates
// from the place's start to reference.
//
// The range is empty (from is after to) when reference is before the place's
// ValidFrom. [Faker] never asks for such a range: it draws only among the known
// places valid on the reference date. A caller of BirthDateRange must do the
// same, or check that from is not after to.
func BirthDateRange(place codicefiscale.BirthPlace, reference codicefiscale.Date) (from, to codicefiscale.Date) {
	from = codicefiscale.Date{Year: reference.Year - maxFakeAgeYears, Month: reference.Month, Day: reference.Day}
	if !from.IsValid() { // 29 February
		from.Day = 28
	}
	if place.ValidFrom().After(from) {
		from = place.ValidFrom()
	}
	// A two-digit year never resolves before 1900, so a birth date before it
	// would not parse back. Only a reference before 1900 has no later date to
	// draw, and there the range keeps its earlier dates.
	if first := (codicefiscale.Date{Year: 1900, Month: time.January, Day: 1}); !reference.Before(first) && first.After(from) {
		from = first
	}
	return from, reference
}

// A Faker draws random people and codici fiscali from one random source. It is
// not safe for concurrent use, like *rand.Rand.
type Faker struct {
	rng       *rand.Rand
	reference *codicefiscale.Date
	places    []codicefiscale.BirthPlace
	generator *codicefiscale.Generator
}

// An Option configures a Faker.
type Option func(*Faker)

// WithReferenceDate fixes the date birth dates are drawn relative to, so the
// same seed gives the same values on any day.
//
// Only the known places already valid on the reference date are drawn, so the
// date must not be before the earliest of them, 1889-08-12 (Torino): the
// Faker's Person and CodiceFiscale panic for an earlier one.
func WithReferenceDate(date codicefiscale.Date) Option {
	return func(f *Faker) { f.reference = &date }
}

// New returns a Faker drawing from rng. Seed it with
// rand.New(rand.NewPCG(seed1, seed2)) for reproducible output. Without
// WithReferenceDate, the reference date is today (UTC).
func New(rng *rand.Rand, opts ...Option) *Faker {
	f := &Faker{rng: rng, places: KnownBirthPlaces(), generator: codicefiscale.NewGenerator(nil)}
	for _, o := range opts {
		o(f)
	}
	return f
}

// NewSeeded returns a Faker over a PCG source seeded with seed.
func NewSeeded(seed uint64, opts ...Option) *Faker {
	return New(rand.New(rand.NewPCG(seed, seed^0x9E3779B97F4A7C15)), opts...)
}

func (f *Faker) referenceDate() codicefiscale.Date {
	if f.reference != nil {
		return *f.reference
	}
	y, m, d := time.Now().UTC().Date()
	return codicefiscale.Date{Year: y, Month: m, Day: d}
}

// placesValidOn keeps, in order, the places whose ValidFrom is not after
// reference. It panics when there is none.
func placesValidOn(places []codicefiscale.BirthPlace, reference codicefiscale.Date) []codicefiscale.BirthPlace {
	var valid []codicefiscale.BirthPlace
	earliest := places[0].ValidFrom()
	for _, p := range places {
		if p.ValidFrom().Before(earliest) {
			earliest = p.ValidFrom()
		}
		if !p.ValidFrom().After(reference) {
			valid = append(valid, p)
		}
	}
	if len(valid) == 0 {
		panic("faker: reference date " + reference.String() + " is before " + earliest.String() + ", the earliest date a known birthplace is valid from")
	}
	return valid
}

func days(d codicefiscale.Date) int {
	return int(time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, time.UTC).Unix() / 86400)
}

// Person returns a random person born in one of the KnownBirthPlaces that is
// already valid on the reference date, so the birth date is never after the
// reference and the place existed then. The places keep the order of
// KnownBirthPlaces, so for a reference from 1999-04-17 on, every place is
// drawable and a seed gives the same people as before the filter.
//
// Person panics when the reference date is before 1889-08-12, the date the
// earliest known place (Torino) is valid from.
func (f *Faker) Person() codicefiscale.Person {
	reference := f.referenceDate()
	places := placesValidOn(f.places, reference)
	place := places[f.rng.IntN(len(places))]
	gender := codicefiscale.Male
	firstNames := maleFirstNames
	if f.rng.IntN(2) == 1 {
		gender = codicefiscale.Female
		firstNames = femaleFirstNames
	}
	from, to := BirthDateRange(place, reference)
	t := time.Unix(int64(days(from)+f.rng.IntN(days(to)-days(from)+1))*86400, 0).UTC()
	y, m, d := t.Date()
	return codicefiscale.Person{
		FirstName:      firstNames[f.rng.IntN(len(firstNames))],
		LastName:       lastNames[f.rng.IntN(len(lastNames))],
		BirthDate:      codicefiscale.Date{Year: y, Month: m, Day: d},
		BirthPlaceCode: place.Code(),
		Gender:         gender,
	}
}

// CodiceFiscale returns a random, structurally valid codice fiscale with a
// correct check character, generated by the core Generator from Person. Like
// Person, it panics when the reference date is before 1889-08-12.
func (f *Faker) CodiceFiscale() codicefiscale.CodiceFiscale {
	cf, err := f.generator.Generate(f.Person())
	if err != nil {
		panic("faker: a fake person is always encodable: " + err.Error())
	}
	return cf
}
