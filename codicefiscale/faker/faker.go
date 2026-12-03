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
func BirthDateRange(place codicefiscale.BirthPlace, reference codicefiscale.Date) (from, to codicefiscale.Date) {
	from = codicefiscale.Date{Year: reference.Year - maxFakeAgeYears, Month: reference.Month, Day: reference.Day}
	if !from.IsValid() { // 29 February
		from.Day = 28
	}
	if place.ValidFrom().After(from) {
		from = place.ValidFrom()
	}
	return from, reference
}

// A Person is the data a fake codice fiscale is built from.
type Person struct {
	FirstName      string
	LastName       string
	BirthDate      codicefiscale.Date
	BirthPlaceCode codicefiscale.BirthPlaceCode
	Gender         codicefiscale.Gender
}

// A Faker draws random people and codici fiscali from one random source. It is
// not safe for concurrent use, like *rand.Rand.
type Faker struct {
	rng       *rand.Rand
	reference *codicefiscale.Date
	places    []codicefiscale.BirthPlace
}

// An Option configures a Faker.
type Option func(*Faker)

// WithReferenceDate fixes the date birth dates are drawn relative to, so the
// same seed gives the same values on any day.
func WithReferenceDate(date codicefiscale.Date) Option {
	return func(f *Faker) { f.reference = &date }
}

// New returns a Faker drawing from rng. Seed it with
// rand.New(rand.NewPCG(seed1, seed2)) for reproducible output. Without
// WithReferenceDate, the reference date is today (UTC).
func New(rng *rand.Rand, opts ...Option) *Faker {
	f := &Faker{rng: rng, places: KnownBirthPlaces()}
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

func days(d codicefiscale.Date) int {
	return int(time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, time.UTC).Unix() / 86400)
}

// Person returns a random person born in one of the KnownBirthPlaces.
func (f *Faker) Person() Person {
	place := f.places[f.rng.IntN(len(f.places))]
	gender := codicefiscale.Male
	firstNames := maleFirstNames
	if f.rng.IntN(2) == 1 {
		gender = codicefiscale.Female
		firstNames = femaleFirstNames
	}
	from, to := BirthDateRange(place, f.referenceDate())
	t := time.Unix(int64(days(from)+f.rng.IntN(days(to)-days(from)+1))*86400, 0).UTC()
	y, m, d := t.Date()
	return Person{
		FirstName:      firstNames[f.rng.IntN(len(firstNames))],
		LastName:       lastNames[f.rng.IntN(len(lastNames))],
		BirthDate:      codicefiscale.Date{Year: y, Month: m, Day: d},
		BirthPlaceCode: place.Code(),
		Gender:         gender,
	}
}

// CodiceFiscale returns a random, structurally valid codice fiscale with a
// correct check character.
func (f *Faker) CodiceFiscale() codicefiscale.CodiceFiscale {
	return Encode(f.Person())
}

// Encode returns the codice fiscale of p, as the PHP generator computes it for
// the names the faker draws (ASCII, upper-case letters). It panics if p has
// no birth place code, a birth year outside 0-9999 or an invalid month.
func Encode(p Person) codicefiscale.CodiceFiscale {
	day := p.BirthDate.Day
	if p.Gender == codicefiscale.Female {
		day += 40
	}
	b := []byte(surnameCode(p.LastName) + nameCode(p.FirstName))
	b = append(b, byte('0'+p.BirthDate.Year/10%10), byte('0'+p.BirthDate.Year%10))
	b = append(b, "ABCDEHLMPRST"[p.BirthDate.Month-1])
	b = append(b, byte('0'+day/10), byte('0'+day%10))
	b = append(b, p.BirthPlaceCode.String()...)
	check, err := codicefiscale.CheckCharacter(string(b))
	if err != nil {
		panic("faker: " + err.Error())
	}
	c, err := codicefiscale.Parse(string(b) + string(check))
	if err != nil {
		panic("faker: " + err.Error())
	}
	return c
}
