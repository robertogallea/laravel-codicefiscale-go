# laravel-codicefiscale-go

[Laravel for Go](https://laravel.com) (`go.laravel.com`) adapter for the [`codicefiscale`](codicefiscale/README.md) core: a package with env config, a validation rule, rules that match a codice fiscale against other input fields, model storage, a command that builds the birthplace dataset from the official sources, fake data for factories and an agent skill. Ported from the PHP package [`robertogallea/laravel-codicefiscale`](https://github.com/robertogallea/laravel-codicefiscale) 3.x.

It needs Go 1.27 and `go.laravel.com` v0.1.1 (a beta). The adapter never touches the app's database and imports no database driver; your app picks its own.

```shell
go get github.com/robertogallea/laravel-codicefiscale-go
```

Domain terms (BirthPlaceCode, Attributable era, Reference-date resolution and the rest) are defined in the [glossary](CONTEXT.md). The core API (`CodiceFiscale`, `Parser`, `Validator`, `Generator`, `Matcher`) is documented in the [core README](codicefiscale/README.md). Every example below is an `Example` function in [`example_test.go`](example_test.go), and `go test` compiles it and, where it has an output, checks it.

## Setup

Laravel for Go has no package auto-discovery, so add the package by hand, in `bootstrap/app.go`. Then build the birthplace dataset once with `codice-fiscale:update-places` (see below).

```go
// In bootstrap/app.go. The framework has no package auto-discovery.
_ = laravel.Options{
	Packages: []laravel.Package{laravelcf.New()},
}
```

The package loads the birthplace dataset file at boot. Without one the app still boots and logs a warning, and every code fails with `unknown_birth_place` until `codice-fiscale:update-places` has built the file.

Settings are read from the environment; an invalid value aborts startup, as the framework's own settings do:

| Variable | Default |
|---|---|
| `CODICEFISCALE_DATASET_PATH` | `storage/app/codicefiscale/places.json` |
| `CODICEFISCALE_MAX_AGE` | `120` |
| `CODICEFISCALE_LOCALE` | `en` (`en` or `it`) |
| `CODICEFISCALE_RETRY_DELAY_MS` | `2000` (PHP's pause between download attempts) |
| `CODICEFISCALE_RELOAD_INTERVAL` | `10` (seconds between checks for a replaced dataset file; `0` turns them off) |
| `CODICEFISCALE_SOURCE_MUNICIPALITIES`, `_SUPPRESSED_MUNICIPALITIES`, `_COUNTRIES`, `_HISTORICAL_COUNTRIES` | the PHP package's URLs |

Message overrides are not env variables: the framework has no config files, so they are set in code (see [Messages](#messages)). `laravelcf.From(ctx).Config()` returns the settings in use.

## Rules

`laravelcf.CodiceFiscale()` checks format, check character and semantics (birth date and Attributable birthplace code). Like the framework's own rules it skips a missing or blank field, so add `rule.Required` to reject one. Messages come in English and Italian and use `:attribute`. A framework rule returns one error, so when a code fails several checks the error holds one sentence per failure, in the core's order, a sentence equal to the one before it dropped, joined with a space. The reference date is today's date on the framework's clock.

### Matching against other input fields

To reject a code that belongs to someone else, add one `laravelcf.Matches` rule per sibling field after `laravelcf.CodiceFiscale()`; the second argument is the sibling's name in your input, read as the `json` tag names it:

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

Each field that does not match gives its own `mismatch` message, with `:attribute` (the codice fiscale field's label) and `:field` (the sibling's name, as in PHP). The rules are separate because a framework rule returns one message. A sibling that is absent, not a string, blank or unreadable is skipped, not a mismatch: a birth date is `YYYY-MM-DD` (a trailing time is ignored), a birthplace is a BirthPlaceCode, a gender is `M` or `F` in any case. An invalid codice fiscale reports its own failures through `CodiceFiscale()` and matching is skipped. The comparison is the core `Matcher` with the configured maximum age and the framework clock's date.

### A locale per rule

The framework has no request locale, so messages use `CODICEFISCALE_LOCALE` for the whole app. To write one rule's messages in another language, give the rule a `Locale`. It overrides the configured locale for that rule only, and `Matches` takes it too, one per rule. The locale is part of the input type's rules, so a form offered in both languages needs one input type per language.

```go
// One rule's messages in Italian, whatever CODICEFISCALE_LOCALE says.
var in struct {
	CodiceFiscale string `json:"codice_fiscale"`
	Nome          string `json:"nome"`
}
_ = validation.For(&in,
	rule.Field(&in.CodiceFiscale,
		rule.Required,
		laravelcf.CodiceFiscale().Locale(laravelcf.Italian),
		laravelcf.Matches(laravelcf.FirstName, "nome").Locale(laravelcf.Italian)))
```

### Messages

Each message has a key (`laravelcf.MessageInvalidFormat`, `MessageInvalidChecksum`, `MessageInvalidDate`, `MessageUnknownBirthPlace`, `MessageBirthPlaceNotAttributable` and `MessageMismatch`; `laravelcf.MessageKeys()` lists them). Override one with `WithMessage`, or several with `WithMessages`; an override wins over the built-in text in every locale, and a key you do not list keeps its built-in text.

```go
// Message overrides are set in code; the framework has no config files.
_ = laravel.Options{
	Packages: []laravel.Package{
		laravelcf.New(laravelcf.WithMessage(laravelcf.MessageInvalidChecksum,
			"The :attribute has a wrong check character.")),
	},
}
```

## Model fields

Laravel for Go models are structs, and the core types are used as they are: the package adds no column type. `codicefiscale.CodiceFiscale` stores PHP's normalized form, so a shared database reads identically from PHP, Rust and Go.

```go
// The core types are model fields as they are; the package adds no column
// type.
type Person struct {
	ID     int64
	Tax    codicefiscale.CodiceFiscale  // NOT NULL; a corrupt value fails to load
	Spouse *codicefiscale.CodiceFiscale // nullable column
	Legacy codicefiscale.Lenient        // never fails a row
}

tax, _ := codicefiscale.Parse(" rssmra95e05f205z ")
person := Person{Tax: tax, Legacy: codicefiscale.Lenient{}}
stored, _ := person.Tax.Value() // what the column holds
fmt.Println(stored, person.Legacy.Valid)
// Output:
// RSSMRA95E05F205Z false
```

- `codicefiscale.CodiceFiscale` is strict: a stored value that is not a structurally valid codice fiscale fails to load the row, and NULL is an error.
- `*codicefiscale.CodiceFiscale` is a nullable column that reads NULL as nil but still errors on garbage.
- `codicefiscale.Lenient` is the PHP cast's read side: NULL and any invalid stored value read as not valid (`Valid` is false), so a legacy row never makes a model unreadable.

## Updating the birthplace data

```text
$ go run . codice-fiscale:update-places
Downloading ANPR comuni archive...
...
Wrote N domestic and M foreign birthplaces to storage/app/codicefiscale/places.json.
```

The command downloads the four configured sources with the framework's HTTP client, builds the dataset with the core's `sources` package and writes it atomically (a temporary file in the same directory, then a rename). It takes no options: unlike PHP's `--municipalities-only` and `--countries-only`, the dataset is one file built from all four sources.

- Each download makes up to three attempts with a pause between them (`CODICEFISCALE_RETRY_DELAY_MS`), retrying a dropped connection, a 5xx or an ISTAT page cut short; a 4xx fails at once. This is PHP's policy.
- ISTAT's suppressed-comuni report is fetched in pages of 200 rows, as in PHP, and the fetch fails unless it collects exactly the `totalRows` the report declares.
- A failed download or parse writes nothing: the previous file stays byte for byte as it was, and the command exits with status 1.

**The package never schedules the command**, so it makes no network call you did not ask for. To refresh the data weekly, schedule it in your application:

```go
// The package never schedules the update command; to refresh the data
// weekly, schedule it by name in your application.
_ = laravel.Options{
	Packages: []laravel.Package{laravelcf.New()},
	Schedule: func(_ context.Context, s *schedule.Schedule) {
		s.Command("codice-fiscale:update-places").Weekly()
	},
}
```

### Reloading without a restart

A running server or worker picks up a new dataset on its own. The package registers a tick, `codice-fiscale:reload-places`, that every `CODICEFISCALE_RELOAD_INTERVAL` seconds compares a stamp of the dataset file with the stamp of the data being served. Only a different stamp reloads the file, and the new repository is swapped in atomically, so a lookup never waits. A file that is missing or cannot be loaded leaves the current data in place and logs one warning. A short-lived command loads the file once at start.

## Fake data

`laravelcf.FakeCodiceFiscale` takes the framework's `factory.Faker` and returns a random, structurally valid codice fiscale. It uses only `Faker`'s public methods (`Pick`, `FirstName`, `LastName`, `DateBetween`) on top of the core's `faker` subpackage, so a seeded `Faker` is reproducible: `laraveltest` seeds each test's faker from the test's name, and `db:seed` shares one per run. The birthplace is one of ten fixed municipalities, so no dataset is needed, and the code passes the validation rule. It returns a string; parse it for a model field.

```go
// In a factory or a seeder, draw from the run's faker: laraveltest seeds it
// from the test's name, and db:seed shares one per run.
ctx := context.Background()
fake := factory.FakerOf(ctx)

tax, err := codicefiscale.Parse(laravelcf.FakeCodiceFiscale(fake))
if err != nil {
	panic(err)
}
fmt.Println(tax.HasValidCheckCharacter())
```

Birth dates fall in the last 100 years as of the faker's clock, and the birthplace is only among those already valid then. The reference date must not be before 1889-08-12 (the earliest birthplace, Torino): `FakeCodiceFiscaleOn` panics for an earlier one. `FakeCodiceFiscaleOn(fake, date)` pins the reference date, so the same seed gives the same code on any day:

```go
// The same Faker seed gives the same codice fiscale.
reference := date.Date{Year: 2026, Month: 12, Day: 3}
first := laravelcf.FakeCodiceFiscaleOn(&factory.Faker{Seed: 7}, reference)
again := laravelcf.FakeCodiceFiscaleOn(&factory.Faker{Seed: 7}, reference)
fmt.Println(first == again, first)
// Output:
// true SCHMTT63M11D969I
```

## Agent skill

`codice-fiscale:install-skill` writes a usage skill for AI agents, which describes the Go API of the core and the adapter, into the app's `.agents/skills/` folder, where Laravel for Go apps already keep their skills (in the [agentskills.io](https://agentskills.io) format). It is the counterpart of PHP's Boost guideline and skill; there is no upgrade skill.

```text
$ go run . codice-fiscale:install-skill
Installed the skill at /app/.agents/skills/using-laravel-codicefiscale/SKILL.md.
```

- Nothing runs it for you: the package never writes into your app on its own.
- `--path <dir>` picks another skills folder, relative to the app's base path or absolute, for example `--path .claude/skills`.
- It refuses to overwrite an existing `SKILL.md`, so your edits stay yours; `--force` replaces it.
- The skill text is `laravelcf.Skill`, embedded in the package.

## Parity with PHP

Behaviour matches PHP `robertogallea/laravel-codicefiscale` **3.3.0**, commit `a66afc919befbb6b8e5a038d39ee76759959687c`, proven by the golden corpus in the repository. Differences from PHP are listed in the [repository README](README.md#differences-from-php).

## License

MIT.
