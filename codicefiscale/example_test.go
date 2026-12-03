package codicefiscale_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"time"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale/faker"
	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale/sources"
)

func ExampleParse() {
	// Lower case and surrounding whitespace are handled as PHP does.
	cf, err := codicefiscale.Parse(" rssmra95e05f20ru\n")
	if err != nil {
		panic(err)
	}
	fmt.Println(cf.Canonical(), cf.HasValidCheckCharacter())

	// Any subset of the 7 omocodia positions; all 128 via OmocodiaVariants.
	lastDigit, _ := codicefiscale.OmocodiaPositionsFromIndexes(14)
	fmt.Println(cf.Canonical().OmocodiaVariant(lastDigit))

	_, err = codicefiscale.Parse("not a code")
	fmt.Println(err)
	// Output:
	// RSSMRA95E05F205Z true
	// RSSMRA95E05F20RU
	// codicefiscale: a codice fiscale has 16 characters, found 10 bytes
}

func ExampleParser() {
	// The repository holds Milano's one era; a real one is loaded from the
	// dataset file.
	milano, _ := codicefiscale.ParseBirthPlaceCode("F205")
	era, _ := codicefiscale.NewDomesticBirthPlace(milano, "MILANO", "MI", "015146",
		codicefiscale.Date{Year: 1997, Month: time.July, Day: 26}, nil)
	repo := codicefiscale.NewInMemoryBirthPlaceRepository([]codicefiscale.BirthPlace{era})

	// The core never reads a clock, so the reference date is explicit.
	today := codicefiscale.Date{Year: 2026, Month: time.December, Day: 1}
	parser, err := codicefiscale.NewParser(repo, codicefiscale.WithReferenceDate(today))
	if err != nil {
		panic(err)
	}

	cf, _ := codicefiscale.Parse("RSSMRA95E05F205Z")
	parsed := parser.Parse(cf)
	birthDate, ok := parsed.BirthDate()
	fmt.Println(birthDate, ok)
	place, _ := parsed.BirthPlace()
	fmt.Println(place.Name(), parsed.Gender())
	// Output:
	// 1995-05-05 true
	// MILANO M
}

func ExampleValidator() {
	repo := codicefiscale.NewInMemoryBirthPlaceRepository(nil)
	today := codicefiscale.Date{Year: 2026, Month: time.December, Day: 1}
	validator, err := codicefiscale.NewValidator(repo, codicefiscale.WithReferenceDate(today))
	if err != nil {
		panic(err)
	}

	// Every failure, in order, with stable names such as unknown_birth_place.
	result := validator.Validate("RSSMRA95E05F205A")
	fmt.Println(result.IsValid(), result.Errors())
	// Output:
	// false [invalid_checksum unknown_birth_place]
}

func ExampleGenerator() {
	generator := codicefiscale.NewGenerator(nil)
	cf, err := generator.GenerateFromParts("Mario", "Rossi",
		codicefiscale.Date{Year: 1995, Month: time.May, Day: 5}, codicefiscale.Male, "F205")
	if err != nil {
		panic(err)
	}
	fmt.Println(cf)

	_, err = generator.GenerateFromParts("Mario", "Rossi",
		codicefiscale.Date{Year: 1995, Month: time.May, Day: 5}, codicefiscale.Male, "F20")
	fmt.Println(errors.Is(err, codicefiscale.ErrInvalidBirthPlaceCode))
	// Output:
	// RSSMRA95E05F205Z
	// true
}

func ExampleMatcher() {
	repo := codicefiscale.NewInMemoryBirthPlaceRepository(nil)
	today := codicefiscale.Date{Year: 2026, Month: time.December, Day: 1}
	matcher, err := codicefiscale.NewMatcher(repo, codicefiscale.WithReferenceDate(today))
	if err != nil {
		panic(err)
	}

	cf, _ := codicefiscale.Parse("RSSMRA95E05F205Z")
	person := codicefiscale.PartialPerson{}.
		WithFirstName("Luigi").
		WithGender(codicefiscale.Male)
	result := matcher.Match(cf, person)
	fmt.Println(result.Matches(), result.Mismatched(), result.Matched())
	// Output:
	// false [first_name] [gender]
}

func Example_sources() {
	anpr, _ := os.ReadFile("anpr.csv")
	suppressed, _ := os.ReadFile("istat_suppressed_page1.json")
	maeci, _ := os.ReadFile("maeci.xlsx")
	historical, _ := os.ReadFile("istat_historical.json")
	downloadedOn := codicefiscale.Date{Year: 2026, Month: time.December, Day: 1}

	dataset, err := sources.BuildDataset(sources.SourceFiles{
		ANPRComuni:               sources.Download[[]byte]{Content: anpr, DownloadedOn: downloadedOn},
		ISTATSuppressedComuni:    sources.Download[[][]byte]{Content: [][]byte{suppressed}, DownloadedOn: downloadedOn},
		MAECIStatiEsteri:         sources.Download[[]byte]{Content: maeci, DownloadedOn: downloadedOn},
		ISTATHistoricalCountries: sources.Download[[]byte]{Content: historical, DownloadedOn: downloadedOn},
	})
	if err != nil {
		panic(err)
	}
	if err := dataset.Save("places.json"); err != nil {
		panic(err)
	}

	// Later, in the app: load the file again.
	loaded, err := codicefiscale.LoadDataset("places.json")
	if err != nil {
		panic(err)
	}
	fmt.Println(loaded.Repository().Len())
}

func Example_encoding() {
	// A codice fiscale is a JSON string; decoding trims and upper-cases, and
	// rejects a malformed value.
	var cf codicefiscale.CodiceFiscale
	if err := json.Unmarshal([]byte(`"rssmra95e05f205z"`), &cf); err != nil {
		panic(err)
	}
	fmt.Println(cf)
	fmt.Println(json.Unmarshal([]byte(`"not a code"`), &cf) != nil)
	// Output:
	// RSSMRA95E05F205Z
	// true
}

func Example_faker() {
	// Ten fixed municipalities, so no dataset is needed. The same seed and
	// reference date give the same values on any day.
	reference := codicefiscale.Date{Year: 2026, Month: time.December, Day: 1}
	f := faker.New(rand.New(rand.NewPCG(7, 7)), faker.WithReferenceDate(reference))
	first := f.CodiceFiscale()

	again := faker.New(rand.New(rand.NewPCG(7, 7)), faker.WithReferenceDate(reference))
	fmt.Println(first == again.CodiceFiscale(), first.HasValidCheckCharacter())
	// Output:
	// true true
}
