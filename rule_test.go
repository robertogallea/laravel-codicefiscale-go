package laravelcf_test

import (
	"slices"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	laravelcf "github.com/robertogallea/laravel-codicefiscale-go"
)

// One code per failure kind, each with exactly one failure, from the golden
// validation corpus.
var failures = []struct {
	code    string
	key     laravelcf.MessageKey
	english string
	italian string
}{
	{"RSSMRA95E05H50", laravelcf.MessageInvalidFormat,
		"The codice fiscale is not a validly formatted codice fiscale.",
		"Il campo codice fiscale non è un codice fiscale correttamente formattato."},
	{"RSSMRA95E05H501A", laravelcf.MessageInvalidChecksum,
		"The codice fiscale has an invalid check character.",
		"Il campo codice fiscale presenta un carattere di controllo non valido."},
	{"RSSMRA95D31H501K", laravelcf.MessageInvalidDate,
		"The codice fiscale encodes a date that does not exist.",
		"Il campo codice fiscale codifica una data inesistente."},
	{"RSSMRA95E05F205Z", laravelcf.MessageUnknownBirthPlace,
		"The codice fiscale references a birthplace that is not recognized.",
		"Il campo codice fiscale fa riferimento a un luogo di nascita non riconosciuto."},
	{"RSSMRA80E05H837P", laravelcf.MessageBirthPlaceNotAttributable,
		"The codice fiscale references a birthplace that had already ceased to exist on the encoded date.",
		"Il campo codice fiscale fa riferimento a un luogo di nascita già cessato alla data codificata."},
}

func TestAValidCodeFiscalePasses(t *testing.T) {
	app := newApp(t, laravelcf.New())

	if got := messagesFor(t, app, laravelcf.CodiceFiscale(), "RSSMRA95E05H501W"); len(got) != 0 {
		t.Fatalf("got %q, want no message", got)
	}
}

func TestEachFailureKindGivesItsOwnEnglishMessage(t *testing.T) {
	app := newApp(t, laravelcf.New())

	for _, f := range failures {
		got := messagesFor(t, app, laravelcf.CodiceFiscale(), f.code)
		if !slices.Equal(got, []string{f.english}) {
			t.Errorf("%s (%s): got %q, want %q", f.code, f.key, got, f.english)
		}
	}
}

func TestEachFailureKindGivesItsOwnItalianMessageWhenTheLocaleIsIt(t *testing.T) {
	app := newApp(t, laravelcf.New(), laraveltest.Env(map[string]string{"CODICEFISCALE_LOCALE": "it"}))

	for _, f := range failures {
		got := messagesFor(t, app, laravelcf.CodiceFiscale(), f.code)
		if !slices.Equal(got, []string{f.italian}) {
			t.Errorf("%s (%s): got %q, want %q", f.code, f.key, got, f.italian)
		}
	}
}

func TestAPerRuleLocaleOverridesTheEnvironmentsLocale(t *testing.T) {
	app := newApp(t, laravelcf.New())
	italian := failures[1]

	got := messagesFor(t, app, laravelcf.CodiceFiscale().Locale(laravelcf.Italian), italian.code)
	if !slices.Equal(got, []string{italian.italian}) {
		t.Errorf("got %q, want %q", got, italian.italian)
	}

	app = newApp(t, laravelcf.New(), laraveltest.Env(map[string]string{"CODICEFISCALE_LOCALE": "it"}))
	got = messagesFor(t, app, laravelcf.CodiceFiscale().Locale(laravelcf.English), italian.code)
	if !slices.Equal(got, []string{italian.english}) {
		t.Errorf("got %q, want %q", got, italian.english)
	}
}

func TestAnOverrideReplacesExactlyOneMessage(t *testing.T) {
	app := newApp(t, laravelcf.New(laravelcf.WithMessages(map[laravelcf.MessageKey]string{
		laravelcf.MessageInvalidChecksum: "Check :attribute again.",
	})))

	if got := messagesFor(t, app, laravelcf.CodiceFiscale(), "RSSMRA95E05H501A"); !slices.Equal(got, []string{"Check codice fiscale again."}) {
		t.Errorf("overridden: got %q", got)
	}
	date := failures[2]
	if got := messagesFor(t, app, laravelcf.CodiceFiscale(), date.code); !slices.Equal(got, []string{date.english}) {
		t.Errorf("not overridden: got %q, want %q", got, date.english)
	}
}

func TestAnOverrideWinsOverThePerRuleLocale(t *testing.T) {
	app := newApp(t, laravelcf.New(laravelcf.WithMessage(laravelcf.MessageInvalidChecksum, "Bad :attribute.")))

	got := messagesFor(t, app, laravelcf.CodiceFiscale().Locale(laravelcf.Italian), "RSSMRA95E05H501A")
	if !slices.Equal(got, []string{"Bad codice fiscale."}) {
		t.Errorf("got %q", got)
	}
}

// Rust's test of the same input: invalid_checksum, invalid_date and
// unknown_birth_place (corpus), in the core's order, in one message.
func TestSeveralFailuresAreOneMessageInTheValidatorsOrder(t *testing.T) {
	app := newApp(t, laravelcf.New())

	got := messagesFor(t, app, laravelcf.CodiceFiscale(), "RSSMRA95D31F205A")

	want := "The codice fiscale has an invalid check character. " +
		"The codice fiscale encodes a date that does not exist. " +
		"The codice fiscale references a birthplace that is not recognized."
	if !slices.Equal(got, []string{want}) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestAMessageEqualToThePreviousOneIsDropped(t *testing.T) {
	same := "Not valid: :attribute."
	app := newApp(t, laravelcf.New(laravelcf.WithMessages(map[laravelcf.MessageKey]string{
		laravelcf.MessageInvalidChecksum:   same,
		laravelcf.MessageInvalidDate:       same,
		laravelcf.MessageUnknownBirthPlace: "Unknown :attribute.",
	})))

	got := messagesFor(t, app, laravelcf.CodiceFiscale(), "RSSMRA95D31F205A")

	if want := "Not valid: codice fiscale. Unknown codice fiscale."; !slices.Equal(got, []string{want}) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestAValueThatIsNotAStringIsInvalidFormat(t *testing.T) {
	app := newApp(t, laravelcf.New())

	for _, value := range []any{42, true, []string{"RSSMRA95E05H501W"}} {
		got := messagesFor(t, app, laravelcf.CodiceFiscale(), value)
		if !slices.Equal(got, []string{failures[0].english}) {
			t.Errorf("%v: got %q", value, got)
		}
	}
}

func TestTheLabelIsTheAttribute(t *testing.T) {
	app := newApp(t, laravelcf.New())

	got := messagesFor(t, app, laravelcf.CodiceFiscale(), "RSSMRA95E05H501A")

	if len(got) != 1 || !strings.HasPrefix(got[0], "The codice fiscale ") {
		t.Errorf("got %q", got)
	}
}

func TestTheReferenceDateIsTheFrameworksClock(t *testing.T) {
	// 27 can only be 1927 (2027 is after the frozen clock): 99 years old,
	// plausible with a maximum age of 120 but not with 90.
	const code = "RSSMRA27E05H501I"
	app := newApp(t, laravelcf.New())
	if got := messagesFor(t, app, laravelcf.CodiceFiscale(), code); len(got) != 0 && !strings.Contains(got[0], "check character") {
		t.Fatalf("with the default maximum age: got %q", got)
	}

	app = newApp(t, laravelcf.New(), laraveltest.Env(map[string]string{"CODICEFISCALE_MAX_AGE": "90"}))
	got := messagesFor(t, app, laravelcf.CodiceFiscale(), code)
	if len(got) != 1 || !strings.Contains(got[0], "encodes a date that does not exist") {
		t.Errorf("with a maximum age of 90: got %q", got)
	}
}

// Rust compares the rendered messages, so two different templates that render
// to the same text collapse into one.
func TestMessagesThatRenderIdenticallyCollapse(t *testing.T) {
	app := newApp(t, laravelcf.New(laravelcf.WithMessages(map[laravelcf.MessageKey]string{
		laravelcf.MessageInvalidChecksum:   "Not valid: :attribute.",
		laravelcf.MessageInvalidDate:       "Not valid: codice fiscale.",
		laravelcf.MessageUnknownBirthPlace: "Unknown :attribute.",
	})))

	got := messagesFor(t, app, laravelcf.CodiceFiscale(), "RSSMRA95D31F205A")

	if want := "Not valid: codice fiscale. Unknown codice fiscale."; !slices.Equal(got, []string{want}) {
		t.Errorf("got %q, want %q", got, want)
	}
}
