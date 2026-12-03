package laravelcf_test

import (
	"context"
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/factory"
	"go.laravel.com/schedule"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	laravelcf "github.com/robertogallea/laravel-codicefiscale-go"
	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
)

func Example_setup() {
	// In bootstrap/app.go. The framework has no package auto-discovery.
	_ = laravel.Options{
		Packages: []laravel.Package{laravelcf.New()},
	}
}

func Example_rules() {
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
}

func Example_locale() {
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
}

func Example_messages() {
	// Message overrides are set in code; the framework has no config files.
	_ = laravel.Options{
		Packages: []laravel.Package{
			laravelcf.New(laravelcf.WithMessage(laravelcf.MessageInvalidChecksum,
				"The :attribute has a wrong check character.")),
		},
	}
}

func Example_model() {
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
}

func Example_schedule() {
	// The package never schedules the update command; to refresh the data
	// weekly, schedule it by name in your application.
	_ = laravel.Options{
		Packages: []laravel.Package{laravelcf.New()},
		Schedule: func(_ context.Context, s *schedule.Schedule) {
			s.Command("codice-fiscale:update-places").Weekly()
		},
	}
}

func ExampleFakeCodiceFiscaleOn() {
	// The same Faker seed gives the same codice fiscale.
	reference := date.Date{Year: 2026, Month: 12, Day: 3}
	first := laravelcf.FakeCodiceFiscaleOn(&factory.Faker{Seed: 7}, reference)
	again := laravelcf.FakeCodiceFiscaleOn(&factory.Faker{Seed: 7}, reference)
	fmt.Println(first == again, first)
	// Output:
	// true SCHMTT63M11D969I
}

func Example_factory() {
	// In a factory or a seeder, draw from the run's faker: laraveltest seeds it
	// from the test's name, and db:seed shares one per run.
	ctx := context.Background()
	fake := factory.FakerOf(ctx)

	tax, err := codicefiscale.Parse(laravelcf.FakeCodiceFiscale(fake))
	if err != nil {
		panic(err)
	}
	fmt.Println(tax.HasValidCheckCharacter())
}
