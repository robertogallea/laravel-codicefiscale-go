package laravelcf_test

import (
	"encoding/json"
	"slices"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	laravelcf "github.com/robertogallea/laravel-codicefiscale-go"
)

// registration is a form as an app would bind it; the field names are the
// app's own, not the core's.
type registration struct {
	CodiceFiscale string `json:"codice_fiscale"`
	Nome          any    `json:"nome"`
	Cognome       any    `json:"cognome"`
	DataNascita   any    `json:"data_nascita"`
	LuogoNascita  any    `json:"luogo_nascita"`
	Sesso         any    `json:"sesso"`
}

// marioRossi is the data of RSSMRA95E05H501W: Mario Rossi, born 1995-05-05 in
// Roma, male.
func marioRossi() map[string]any {
	return map[string]any{
		"codice_fiscale": "RSSMRA95E05H501W",
		"nome":           "Mario",
		"cognome":        "Rossi",
		"data_nascita":   "1995-05-05",
		"luogo_nascita":  "H501",
		"sesso":          "M",
	}
}

func with(data map[string]any, key string, value any) map[string]any {
	data[key] = value
	return data
}

func without(data map[string]any, key string) map[string]any {
	delete(data, key)
	return data
}

// matchMessages validates a request carrying data, with the codice fiscale
// rule and one matching rule per sibling field, and returns the codice
// fiscale's messages.
func matchMessages(t testing.TB, app *laraveltest.Client, data map[string]any, locale laravelcf.Locale) []string {
	t.Helper()
	var req registration
	bind(t, data, &req)
	rules := validation.For(&req, rule.Field(&req.CodiceFiscale,
		laravelcf.CodiceFiscale().Locale(locale),
		laravelcf.Matches(laravelcf.FirstName, "nome").Locale(locale),
		laravelcf.Matches(laravelcf.LastName, "cognome").Locale(locale),
		laravelcf.Matches(laravelcf.BirthDate, "data_nascita").Locale(locale),
		laravelcf.Matches(laravelcf.BirthPlace, "luogo_nascita").Locale(locale),
		laravelcf.Matches(laravelcf.Gender, "sesso").Locale(locale),
	))
	failed, err := validation.Validator{Rules: rules}.Validate(app.Context(),
		validation.Input{Target: &req, Data: data})
	if err != nil {
		t.Fatal(err)
	}
	return failed.Messages("codice_fiscale")
}

// bind fills the target as the framework's request binding does, from the
// same data it then validates.
func bind(t testing.TB, data map[string]any, target any) {
	t.Helper()
	raw, err := json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, target); err != nil {
		t.Fatal(err)
	}
}

func TestAPersonWhoMatchesEveryFieldPasses(t *testing.T) {
	app := newApp(t, laravelcf.New())

	for _, locale := range []laravelcf.Locale{laravelcf.English, laravelcf.Italian} {
		if got := matchMessages(t, app, marioRossi(), locale); len(got) != 0 {
			t.Errorf("%s: got %q", locale, got)
		}
	}
}

func TestEachMismatchingFieldGivesItsOwnMessageNamingIt(t *testing.T) {
	app := newApp(t, laravelcf.New())
	cases := []struct {
		sibling string
		value   any
	}{
		{"nome", "Luigi"},
		{"cognome", "Bianchi"},
		{"data_nascita", "1995-05-06"},
		{"luogo_nascita", "F205"},
		{"sesso", "F"},
	}
	for _, c := range cases {
		data := with(marioRossi(), c.sibling, c.value)

		got := matchMessages(t, app, data, laravelcf.English)
		if want := "The codice fiscale does not match the provided " + c.sibling + "."; !slices.Equal(got, []string{want}) {
			t.Errorf("en %s: got %q, want %q", c.sibling, got, want)
		}
		got = matchMessages(t, app, data, laravelcf.Italian)
		if want := "Il campo codice fiscale non corrisponde al valore fornito per " + c.sibling + "."; !slices.Equal(got, []string{want}) {
			t.Errorf("it %s: got %q, want %q", c.sibling, got, want)
		}
	}
}

func TestSeveralMismatchesGiveOneMessageEachInTheRulesOrder(t *testing.T) {
	app := newApp(t, laravelcf.New())
	data := with(with(marioRossi(), "sesso", "F"), "nome", "Luigi")

	got := matchMessages(t, app, data, laravelcf.English)

	want := []string{
		"The codice fiscale does not match the provided nome.",
		"The codice fiscale does not match the provided sesso.",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestAMissingOrMalformedSiblingIsSkipped(t *testing.T) {
	app := newApp(t, laravelcf.New())
	skipped := []struct {
		name string
		data map[string]any
	}{
		{"missing first name", without(marioRossi(), "nome")},
		{"null first name", with(marioRossi(), "nome", nil)},
		{"blank last name", with(marioRossi(), "cognome", "  ")},
		{"first name that is not a string", with(marioRossi(), "nome", 42)},
		{"date that is not a date", with(marioRossi(), "data_nascita", "yesterday")},
		{"date that does not exist", with(marioRossi(), "data_nascita", "1995-02-30")},
		{"date in the wrong order", with(marioRossi(), "data_nascita", "05/05/1995")},
		{"date that is not a string", with(marioRossi(), "data_nascita", 19950505)},
		{"birthplace code of the wrong shape", with(marioRossi(), "luogo_nascita", "Roma")},
		{"gender that is neither M nor F", with(marioRossi(), "sesso", "X")},
		{"gender that is not a string", with(marioRossi(), "sesso", true)},
	}
	for _, c := range skipped {
		if got := matchMessages(t, app, c.data, laravelcf.English); len(got) != 0 {
			t.Errorf("%s: got %q", c.name, got)
		}
	}
}

func TestSiblingValuesAreReadAsRustReadsThem(t *testing.T) {
	app := newApp(t, laravelcf.New())
	matching := []struct {
		name string
		data map[string]any
	}{
		{"date with a time after T", with(marioRossi(), "data_nascita", "1995-05-05T10:30:00Z")},
		{"date with a time after a space", with(marioRossi(), "data_nascita", " 1995-05-05 10:30:00 ")},
		{"lowercase birthplace code", with(marioRossi(), "luogo_nascita", "h501")},
		{"lowercase gender", with(marioRossi(), "sesso", "m")},
		{"names in another case", with(with(marioRossi(), "nome", "mario"), "cognome", "ROSSI")},
	}
	for _, c := range matching {
		if got := matchMessages(t, app, c.data, laravelcf.English); len(got) != 0 {
			t.Errorf("%s: got %q", c.name, got)
		}
	}
}

func TestMatchingIsSkippedWhenTheCodiceFiscaleItselfIsInvalid(t *testing.T) {
	app := newApp(t, laravelcf.New())
	// Wrong check character: the codice fiscale rule reports it, the
	// matching rules say nothing even though every sibling mismatches.
	data := with(with(marioRossi(), "codice_fiscale", "RSSMRA95E05H501A"), "nome", "Luigi")

	got := matchMessages(t, app, data, laravelcf.English)

	if want := []string{failures[1].english}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestAMatchingRuleSkipsAValueThatIsNotAString(t *testing.T) {
	app := newApp(t, laravelcf.New())
	var req struct {
		CodiceFiscale any    `json:"codice_fiscale"`
		Nome          string `json:"nome"`
	}
	data := map[string]any{"codice_fiscale": 42, "nome": "Luigi"}
	bind(t, data, &req)
	rules := validation.For(&req, rule.Field(&req.CodiceFiscale, laravelcf.Matches(laravelcf.FirstName, "nome")))

	failed, err := validation.Validator{Rules: rules}.Validate(app.Context(), validation.Input{
		Target: &req, Data: data,
	})

	if err != nil || len(failed.Messages("codice_fiscale")) != 0 {
		t.Errorf("got %v, %v", failed, err)
	}
}

func TestAnOverrideOfMismatchAndALocaleOnTheRuleApply(t *testing.T) {
	app := newApp(t, laravelcf.New(laravelcf.WithMessage(laravelcf.MessageMismatch, "Check :attribute against :field.")))
	data := with(marioRossi(), "sesso", "F")

	got := matchMessages(t, app, data, laravelcf.Italian)

	if want := []string{"Check codice fiscale against sesso."}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTheReferenceDateOfMatchingIsTheFrameworksClockAndTheMaximumAge(t *testing.T) {
	// RSSMRA27E05H501I is Mario Rossi born 1927-05-05: plausible with the
	// default maximum age, not with 90, where the code has no birth date and
	// the codice fiscale rule reports it instead of the matching one.
	data := with(marioRossi(), "codice_fiscale", "RSSMRA27E05H501I")
	data["data_nascita"] = "1927-05-05"
	app := newApp(t, laravelcf.New())
	if got := matchMessages(t, app, data, laravelcf.English); len(got) != 0 {
		t.Errorf("default: got %q", got)
	}

	app = newApp(t, laravelcf.New(), laraveltest.Env(map[string]string{"CODICEFISCALE_MAX_AGE": "90"}))
	got := matchMessages(t, app, data, laravelcf.English)
	if want := []string{"The codice fiscale encodes a date that does not exist."}; !slices.Equal(got, want) {
		t.Errorf("max age 90: got %q, want %q", got, want)
	}
}
