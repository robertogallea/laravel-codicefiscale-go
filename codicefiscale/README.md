# codicefiscale

Framework-agnostic Italian *codice fiscale* parsing, generation, validation and omocodia handling for Go, ported from the PHP package [`robertogallea/laravel-codicefiscale`](https://github.com/robertogallea/laravel-codicefiscale) 3.x. It has no dependency outside the standard library, never reads a clock and never does network I/O, and it builds for `wasip1/wasm` and `js/wasm`.

Using Laravel for Go? The adapter [`laravel-codicefiscale-go`](https://github.com/robertogallea/laravel-codicefiscale-go) wires this core into an app: a validation rule, matching rules, model storage, the birthplace update command and fake data for factories.

```shell
go get github.com/robertogallea/laravel-codicefiscale-go/codicefiscale
```

Domain terms (BirthPlaceCode, Attributable era, Canonical form and the rest) are defined in the [glossary](https://github.com/robertogallea/laravel-codicefiscale-go/blob/main/CONTEXT.md). Every example below is an `Example` function in [`example_test.go`](example_test.go), and `go test` checks its output.

## Structural codice fiscale

```go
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
```

Parsing is structural only and needs no birthplace data. Malformed input returns an error, never a panic: a `*ParseError` that matches `ErrInvalidCodiceFiscale` with `errors.Is`. `HasValidCheckCharacter` verifies the check character, and `CheckCharacter` computes one for the first 15 characters, with no reference data.

## Parsing and validating

`Parser`, `Validator`, `Generator` and `Matcher` are built with `New…(repo, opts...)` and share a `BirthPlaceRepository`. The core never reads a clock, so the reference date is explicit: pass `WithReferenceDate` (or your own `BirthDateResolver`), or `NewParser` fails with `ErrNoBirthDateResolver`. The default resolver allows a maximum age of `DefaultMaxAge` (120), changed with `WithMaxAge`.

```go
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
```

Reference-date resolution reads the two-digit birth year as the most plausible complete birth date as of the reference date. When neither candidate is a plausible birth date there is no birth date (`ok` is false), and a BirthPlaceCode attributable for only one candidate decides the tie. `BirthPlace` is an interface with two implementations, `DomesticBirthPlace` (province, ISTAT code) and `ForeignBirthPlace` (an ISO alpha-3 country code), so a type switch tells them apart. The repository is synchronous and in memory, with no `context.Context`, because lookups never do I/O; implement `BirthPlaceRepository` to supply your own.

```go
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
```

`Validate` reports every failure, as a `ValidationError` whose string is one of `invalid_format`, `invalid_checksum`, `invalid_date`, `unknown_birth_place` and `birth_place_not_attributable`. It judges the birthplace by an Attributable birthplace code, never by on-date validity alone.

## Generating and matching

`Generator` needs no birthplace data. Names are cleaned by a `NameNormalizer` (accents, apostrophes, spaces; `ItalianNameNormalizer` by default), and a name with no letters encodes as `XXX`, as in PHP. Impossible input returns a `*GenerationError` naming the field, with the cause one `Unwrap` away.

```go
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
```

`Matcher` decodes through a `Parser`, so it shares that parser's repository and reference date. A `PartialPerson` field that was never set is skipped, not compared; the result lists the matched, mismatched and skipped `PersonField`s (`last_name`, `first_name`, `birth_date`, `birth_place`, `gender`).

```go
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
```

## Omocodia

A person has 128 possible codici fiscali, one per subset of the 7 omocodia-sensitive positions. `Canonical` returns the one with none substituted, by a mechanical transform that needs no repository; `IsEquivalentTo` compares two codes by Canonical form; `OmocodiaVariant` makes one variant for a set of positions and `OmocodiaVariants` iterates all 128 as an `iter.Seq`.

## Building a birthplace dataset

Birthplace data is never bundled. You download the ANPR, ISTAT and MAECI files, and the `sources` subpackage parses and merges them with the standard library only (MAECI's XLSX included): bytes in, records out, no network. ANPR wins a code over ISTAT's suppressed comuni; ISTAT's historical countries win over MAECI (`Z501` stays Antille olandesi); the fixed list of retired birthplace codes is always added. Rows with an unparseable code are skipped, and an unknown XLSX cell type fails loudly.

```go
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
```

The dataset file is one versioned JSON document, byte-compatible with the Rust port's format v1: a file built by either port loads in the other. `Save` writes to a temporary file and renames it, so a reader never sees half a file, and loading an unknown format version fails with `*UnsupportedDatasetFormatError`.

## Encoding and storage

`CodiceFiscale`, `BirthPlaceCode`, `CountryCode` and `Date` implement `encoding.TextMarshaler` and `TextUnmarshaler`, so they are plain strings in JSON. Unmarshaling trims and upper-cases like PHP and rejects a malformed value; like `Parse` it checks structure, not the check character.

```go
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
```

`CodiceFiscale` also implements `sql.Scanner` and `driver.Valuer`, so it works as a column in any `database/sql` code, storing PHP's normalized form. It is strict: NULL and the zero value are errors, and a corrupt stored value fails to load. A pointer to it is a nullable column, and `Lenient` reads NULL and any invalid stored value as not valid (`Valid` is false) without failing the row.

## Fake data

The `faker` subpackage makes random, structurally valid codici fiscali for tests and seeders, with the standard library only and no dataset. Every value comes from the real `Generator`, from a person born in one of ten fixed municipalities (`faker.KnownBirthPlaces()`: Roma H501, Milano F205, Napoli F839, Torino L219, Palermo G273, Genova D969, Bologna A944, Firenze D612, Bari A662, Venezia L736). Birth dates fall in the last 100 years, never before 1900 (a two-digit year does not resolve earlier) and never before the place's current era; only places already valid on the reference date are drawn. The reference date must not be before 1889-08-12, when the earliest of them (Torino) starts: the `Faker` panics for an earlier one. A `Faker` draws only from the `*rand.Rand` it is given, so the same seed gives the same values; by default the reference date is today (UTC), so pin it with `WithReferenceDate` for values that never change.

```go
// Ten fixed municipalities, so no dataset is needed. The same seed and
// reference date give the same values on any day.
reference := codicefiscale.Date{Year: 2026, Month: time.December, Day: 1}
f := faker.New(rand.New(rand.NewPCG(7, 7)), faker.WithReferenceDate(reference))
first := f.CodiceFiscale()

again := faker.New(rand.New(rand.NewPCG(7, 7)), faker.WithReferenceDate(reference))
fmt.Println(first == again.CodiceFiscale(), first.HasValidCheckCharacter())
// Output:
// true true
```

## Parity with PHP

Behaviour matches PHP `robertogallea/laravel-codicefiscale` **3.3.0**, commit `a66afc919befbb6b8e5a038d39ee76759959687c`, proven by the golden corpus under `testdata/golden/`, exported from the PHP package and asserted byte for byte by the tests. Differences from PHP are listed in the [repository README](https://github.com/robertogallea/laravel-codicefiscale-go#differences-from-php).

## Go versions

Go 1.23, for range-over-func iterators and `math/rand/v2`. CI builds the core at that floor and for `wasip1/wasm` and `js/wasm`, and checks that it has no requirements. The core is released independently of the Laravel for Go beta.

## License

MIT.
