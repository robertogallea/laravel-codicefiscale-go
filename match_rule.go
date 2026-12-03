package laravelcf

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/validation"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
)

// The fields a [MatchRule] can compare a codice fiscale with.
const (
	FirstName  = codicefiscale.PersonFieldFirstName
	LastName   = codicefiscale.PersonFieldLastName
	BirthDate  = codicefiscale.PersonFieldBirthDate
	BirthPlace = codicefiscale.PersonFieldBirthPlace
	Gender     = codicefiscale.PersonFieldGender
)

// MatchRule compares a codice fiscale with one sibling input field, with the
// core's Matcher. Build it with [Matches] and give it, after [Rule], to the
// codice fiscale field, one per sibling field:
//
//	rule.Field(&in.CodiceFiscale,
//		rule.Required,
//		laravelcf.CodiceFiscale(),
//		laravelcf.Matches(laravelcf.FirstName, "nome"),
//		laravelcf.Matches(laravelcf.Gender, "sesso"))
//
// The framework gives a rule one message, so each field that does not match
// gives its own: the mismatch message, with :attribute the label of the
// codice fiscale field and :field the sibling's name, as in the argument.
//
// The sibling is read from the same struct as the codice fiscale field. As in
// PHP and the Rust adapter, a sibling that is absent, not a string, blank or
// not readable as what it stands for is skipped, never a mismatch:
//
//   - names compare as given;
//   - a birth date is YYYY-MM-DD, optionally followed by T or a space and a
//     time, which is ignored;
//   - a birthplace is a birthplace code (a letter and three digits, any case);
//   - a gender is M or F, any case.
//
// The reference date for the birth year is the framework clock's date, and
// the maximum age is the configured one. When the codice fiscale itself is
// not valid, or is not a string, the rule gives nothing and leaves the
// reporting to [Rule].
type MatchRule struct {
	field   codicefiscale.PersonField
	sibling string
	locale  Locale
}

// Matches returns the rule comparing the codice fiscale with field, taken
// from the sibling input field named sibling. A field that is not one of
// [FirstName], [LastName], [BirthDate], [BirthPlace] and [Gender] is never
// compared.
func Matches(field codicefiscale.PersonField, sibling string) MatchRule {
	return MatchRule{field: field, sibling: sibling}
}

// Locale writes this rule's message in locale, whatever CODICEFISCALE_LOCALE
// says. Each matching rule takes its own locale. A message override still
// wins over the built-in message.
func (r MatchRule) Locale(locale Locale) MatchRule {
	r.locale = locale
	return r
}

// Validate implements [validation.Rule].
func (r MatchRule) Validate(ctx context.Context, field validation.Field) error {
	value, ok := field.Value.(string)
	if !ok {
		return nil
	}
	person, ok := r.person(field.Other(r.sibling))
	if !ok {
		return nil
	}

	p := From(ctx)
	opts := []codicefiscale.Option{
		codicefiscale.WithReferenceDate(codicefiscale.Date(date.Today(ctx))),
		codicefiscale.WithMaxAge(p.cfg.MaxAge),
	}
	validator, err := codicefiscale.NewValidator(p.repo.Load(), opts...)
	if err != nil {
		return err
	}
	if len(validator.Validate(value).Errors()) != 0 {
		return nil
	}
	cf, err := codicefiscale.Parse(value)
	if err != nil {
		return nil
	}

	matcher := codicefiscale.NewMatcherWithParser(validator.Parser())
	for _, mismatched := range matcher.Match(cf, person).Mismatched() {
		if mismatched == r.field {
			template := p.messageTemplate(MessageMismatch, r.locale)
			return field.Fail(render(field, template, map[string]string{"field": r.sibling}))
		}
	}
	return nil
}

// person reads the sibling as a person with only this rule's field set; false
// when the sibling cannot be compared.
func (r MatchRule) person(sibling validation.Field) (codicefiscale.PartialPerson, bool) {
	raw, ok := sibling.Value.(string)
	if !ok || strings.TrimSpace(raw) == "" {
		return codicefiscale.PartialPerson{}, false
	}
	var person codicefiscale.PartialPerson
	switch r.field {
	case FirstName:
		return person.WithFirstName(raw), true
	case LastName:
		return person.WithLastName(raw), true
	case BirthDate:
		d, ok := parseSiblingDate(raw)
		return person.WithBirthDate(d), ok
	case BirthPlace:
		code, err := codicefiscale.ParseBirthPlaceCode(raw)
		return person.WithBirthPlaceCode(code), err == nil
	case Gender:
		switch strings.ToUpper(strings.TrimSpace(raw)) {
		case "M":
			return person.WithGender(codicefiscale.Male), true
		case "F":
			return person.WithGender(codicefiscale.Female), true
		}
	}
	return codicefiscale.PartialPerson{}, false
}

// parseSiblingDate reads YYYY-MM-DD, optionally followed by T or a space and
// a time of day, which is ignored.
func parseSiblingDate(raw string) (codicefiscale.Date, bool) {
	raw = strings.TrimSpace(raw)
	if i := strings.IndexAny(raw, "T "); i >= 0 {
		raw = raw[:i]
	}
	t, err := time.Parse(time.DateOnly, raw)
	if err != nil {
		return codicefiscale.Date{}, false
	}
	return codicefiscale.Date{Year: t.Year(), Month: t.Month(), Day: t.Day()}, true
}
