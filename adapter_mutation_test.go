package laravelcf_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"

	laravelcf "github.com/robertogallea/laravel-codicefiscale-go"
)

func TestANegativeMaximumAgeStopsTheStartup(t *testing.T) {
	_, err := laravel.New(laravel.Options{
		Config:   laraveltest.Config(),
		Env:      config.NewEnv(map[string]string{"CODICEFISCALE_MAX_AGE": "-1"}),
		Packages: []laravel.Package{laravelcf.New()},
	})

	if err == nil || !strings.Contains(err.Error(), "CODICEFISCALE_MAX_AGE") {
		t.Errorf("got %v, want an error naming the variable", err)
	}
}

func TestTheLocaleSettingIgnoresCaseAndSurroundingSpace(t *testing.T) {
	app := newApp(t, laravelcf.New(), laraveltest.Env(map[string]string{"CODICEFISCALE_LOCALE": " IT "}))

	got := messagesFor(t, app, laravelcf.CodiceFiscale(), failures[1].code)

	if !slices.Equal(got, []string{failures[1].italian}) {
		t.Errorf("got %q, want %q", got, failures[1].italian)
	}
}

// Only consecutive identical messages are dropped: the first and third
// failures here render alike but are kept apart by the second.
func TestAMessageEqualToAnEarlierNonAdjacentOneIsKept(t *testing.T) {
	app := newApp(t, laravelcf.New(laravelcf.WithMessages(map[laravelcf.MessageKey]string{
		laravelcf.MessageInvalidChecksum:   "Bad :attribute.",
		laravelcf.MessageInvalidDate:       "Other :attribute.",
		laravelcf.MessageUnknownBirthPlace: "Bad :attribute.",
	})))

	got := messagesFor(t, app, laravelcf.CodiceFiscale(), "RSSMRA95D31F205A")

	if want := "Bad codice fiscale. Other codice fiscale. Bad codice fiscale."; !slices.Equal(got, []string{want}) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTheReferenceDateFollowsTheFrameworksClock(t *testing.T) {
	// With a maximum age of 90, year 27 is 1927 (99 years old, implausible)
	// until the clock passes 2027, when it is 2027 and plausible.
	const code = "RSSMRA27E05H501I"
	app := newApp(t, laravelcf.New(), laraveltest.Env(map[string]string{"CODICEFISCALE_MAX_AGE": "90"})).
		TravelTo(time.Date(2030, 1, 15, 12, 0, 0, 0, time.UTC))

	got := messagesFor(t, app, laravelcf.CodiceFiscale(), code)

	if len(got) != 0 && strings.Contains(got[0], "encodes a date that does not exist") {
		t.Errorf("got %q, want no date failure on a 2030 clock", got)
	}
}

func TestAMessageFillsTheAttributeInEveryCaseForm(t *testing.T) {
	app := newApp(t, laravelcf.New(laravelcf.WithMessage(laravelcf.MessageInvalidChecksum,
		":attribute|:Attribute|:ATTRIBUTE")))

	got := messagesFor(t, app, laravelcf.CodiceFiscale(), failures[1].code)

	if want := "codice fiscale|Codice fiscale|CODICE FISCALE"; !slices.Equal(got, []string{want}) {
		t.Errorf("got %q, want %q", got, want)
	}
}
