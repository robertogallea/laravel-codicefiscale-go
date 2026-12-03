---
name: using-laravel-codicefiscale
description: "Use when generating, parsing, validating or matching an Italian codice fiscale in a Go or Laravel for Go app, or when touching the birthplace data (BirthPlaceCode, BirthPlace) or the laravelcf integrations: laravelcf.CodiceFiscale, laravelcf.Matches, codicefiscale.CodiceFiscale model fields, laravelcf.FakeCodiceFiscale, codice-fiscale:update-places. Covers the Go modules codicefiscale (core) and laravel-codicefiscale-go (adapter, package laravelcf)."
---

# Using codicefiscale and laravelcf

Two Go modules. `github.com/robertogallea/laravel-codicefiscale-go/codicefiscale` (package `codicefiscale`) is the framework-agnostic core, with no third-party dependency. `github.com/robertogallea/laravel-codicefiscale-go` (package `laravelcf`) is the Laravel for Go adapter on top of it. The godoc of each exported identifier is the full contract (`go doc -all github.com/robertogallea/laravel-codicefiscale-go/codicefiscale`); this skill is a map to it. Read the item's docs before calling an API you have not confirmed.

## Reach for these, do not hand-roll them

- **`codicefiscale.CodiceFiscale`**: the only value type for a codice fiscale. `codicefiscale.Parse` trims, upper-cases and checks structure only, never the check character or the birthplace; it returns an error (`errors.Is(err, codicefiscale.ErrInvalidCodiceFiscale)`), never panics. Use `HasValidCheckCharacter()` for the check character.
- **`codicefiscale.Generator`**: `NewGenerator(repo, opts...)` then `Generate(Person)` or `GenerateFromParts`. A `Person` takes a `BirthPlaceCode`, not a place name. It needs no birthplace data, so `NewGenerator(nil)` works. Impossible input is a `*GenerationError`.
- **`codicefiscale.Parser`**: `NewParser(repo, opts...)` then `Parse(cf)` decodes a codice fiscale. `SurnameCode()` and `NameCode()` are 3-character encoded fragments, never the person's real name. `BirthDate()` and `BirthYear()` return `ok == false` when there is no birth date: the two-digit year is ambiguous, so Reference-date resolution picks the most plausible candidate as of the reference date, and finds none when neither is a Plausible birth date.
- **`codicefiscale.Validator`**: `Validate(string)` returns every failure in order as a `ValidationResult` of `ValidationError`s (`invalid_format`, `invalid_checksum`, `invalid_date`, `unknown_birth_place`, `birth_place_not_attributable`). It judges the birthplace by an Attributable birthplace code, never by on-date validity alone.
- **`codicefiscale.Matcher`**: `Match(cf, PartialPerson)` compares a codice fiscale with a person. A field that was never set is skipped, not mismatched. Nothing else compares a codice fiscale with a person.
- **Omocodia**: `Canonical()` returns the Canonical form, `OmocodiaVariant(positions)` one substitution and `OmocodiaVariants()` an `iter.Seq` of all 128. `IsEquivalentTo` compares two codes by Canonical form.
- **Birthplace domain**: `BirthPlaceRepository` (`Eras`, `Find`, `Search`) over `BirthPlace` records, an interface with two implementations, `DomesticBirthPlace` (a Domestic birthplace: province, ISTAT code) and `ForeignBirthPlace` (a Foreign birthplace: a country code, never null). Each has a `[ValidFrom, ValidTo)` era. `ParsedCodiceFiscale.BirthPlace()` is the Attributable era, absent for an unknown code or a code whose every era ended before the birth. A Retired birthplace code still resolves. Check that a code exists at all with `len(repo.Eras(code)) != 0`. Birthplace data is never bundled: build it with `codice-fiscale:update-places`, or with the `sources` package.

The core never reads a clock: every service takes an explicit reference date, `codicefiscale.WithReferenceDate(date)`, or `NewParser` fails with `ErrNoBirthDateResolver`. The default maximum age is `codicefiscale.DefaultMaxAge` (120). Dates are `codicefiscale.Date`, whose fields equal `go.laravel.com/date.Date`, so converting is a plain type conversion.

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

## In a Laravel for Go app

The framework has no package auto-discovery: add `laravelcf.New()` to `Packages` once, then:

- **`laravelcf.CodiceFiscale()`** in `rule.Field(...)` checks format, check character and semantics, with built-in English and Italian messages (`CODICEFISCALE_LOCALE`). It skips a missing field, so add `rule.Required`.
- **`laravelcf.Matches(field, sibling)`** cross-checks a sibling input field: add one per field (`laravelcf.FirstName`, `LastName`, `BirthDate`, `BirthPlace`, `Gender`). An absent or blank sibling is skipped.
- **A locale per rule**: `laravelcf.CodiceFiscale().Locale(laravelcf.Italian)` and `Matches(...).Locale(laravelcf.Italian)` write that rule's messages in the given `Locale`, overriding `CODICEFISCALE_LOCALE` for it (the framework has no request locale). A message override from `laravelcf.WithMessage` still wins over the built-in message.
- **Model fields**: `codicefiscale.CodiceFiscale`, `*codicefiscale.CodiceFiscale` and `codicefiscale.Lenient` are used as they are in a model struct; the package adds no column type. The strict one fails to load a row holding an invalid value; `Lenient` reads NULL and invalid values as not valid (`Valid` is false).
- **`laravelcf.FakeCodiceFiscale(fake)`** gives a factory a random valid codice fiscale from `factory.Faker`'s own methods, so a seeded `Faker` keeps it reproducible. It is built from ten fixed municipalities and needs no dataset; it is not for a specific person. The reference date must not be before 1889-08-12, or it panics. It returns a string: parse it for a model field.
- **`codice-fiscale:update-places`** downloads the ANPR, ISTAT and MAECI sources and writes the birthplace dataset file. Run it once before any semantic validation or birthplace lookup can succeed; until then every code fails with `unknown_birth_place`. It never touches the app's database, and the package never schedules it: schedule it in the app if you want it.

```go
type Registration struct {
	CodiceFiscale string `json:"codice_fiscale"`
	Nome          string `json:"nome"`
	Cognome       string `json:"cognome"`
	DataNascita   string `json:"data_nascita"`
	LuogoNascita  string `json:"luogo_nascita"`
	Sesso         string `json:"sesso"`
}

var in Registration
_ = validation.For(&in,
	rule.Field(&in.CodiceFiscale,
		rule.Required,
		laravelcf.CodiceFiscale(),
		laravelcf.Matches(laravelcf.FirstName, "nome"),
		laravelcf.Matches(laravelcf.LastName, "cognome"),
		laravelcf.Matches(laravelcf.BirthDate, "data_nascita"),
		laravelcf.Matches(laravelcf.BirthPlace, "luogo_nascita"),
		laravelcf.Matches(laravelcf.Gender, "sesso")))
```

## Before writing code

1. Read the item's godoc. The names above are a map, not the contract.
2. Resolve birthplaces through the shared repository the package loaded (`laravelcf.From(ctx).Repository()`), not by building a repository per request.
3. Pass a `BirthPlaceCode` where a place is needed. `Search` turns a typed name into candidate `BirthPlace` records, and never feeds back into generation.
