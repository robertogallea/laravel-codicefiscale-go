package laravelcf

import (
	"context"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/validation"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
)

// Rule validates a codice fiscale: format, check character, birth date and
// birthplace, against the dataset the package loaded. Build it with
// [CodiceFiscale].
//
// Like the framework's own rules it skips a missing or blank field, so add
// rule.Required to reject one. A value that is not a string fails with
// invalid_format.
//
// The framework gives a rule one error. When a code has several failures, that
// error holds every message, in the validator's order, a message equal to the
// one before it dropped, separated by a space.
type Rule struct {
	locale Locale
}

// CodiceFiscale returns the validation rule.
func CodiceFiscale() Rule { return Rule{} }

// Locale writes this rule's messages in locale, whatever CODICEFISCALE_LOCALE
// says. A message override still wins over the built-in message.
func (r Rule) Locale(locale Locale) Rule {
	r.locale = locale
	return r
}

// Validate implements [validation.Rule].
func (r Rule) Validate(ctx context.Context, field validation.Field) error {
	p := From(ctx)

	var keys []MessageKey
	if value, ok := field.Value.(string); !ok {
		keys = []MessageKey{MessageInvalidFormat}
	} else {
		// The reference date is the framework's clock; the conversion is
		// plain because the two Date types have identical fields (ADR-0016).
		validator, err := codicefiscale.NewValidator(p.repo.Load(),
			codicefiscale.WithReferenceDate(codicefiscale.Date(date.Today(ctx))),
			codicefiscale.WithMaxAge(p.cfg.MaxAge))
		if err != nil {
			return err
		}
		for _, failure := range validator.Validate(value).Errors() {
			keys = append(keys, messageKeyOf(failure))
		}
	}
	if len(keys) == 0 {
		return nil
	}

	var messages []string
	for _, key := range keys {
		message := render(field, p.messageTemplate(key, r.locale), nil)
		if len(messages) == 0 || messages[len(messages)-1] != message {
			messages = append(messages, message)
		}
	}
	return field.Fail(strings.Join(messages, " "))
}

// messageTemplate returns the template for key: the override if there is one,
// else the built-in text in locale, or in the configured locale when locale
// is empty.
func (p *Package) messageTemplate(key MessageKey, locale Locale) string {
	if message, ok := p.cfg.Messages[key]; ok {
		return message
	}
	if locale == "" {
		locale = p.cfg.Locale
	}
	return key.Template(locale)
}

// render fills in :attribute (and its :Attribute and :ATTRIBUTE forms) and
// the extra placeholders, as the framework does after a rule returns. Rules
// render their own messages so that they compare the text a user sees, as the
// Rust adapter does; the framework then finds nothing left to replace.
func render(field validation.Field, template string, extra map[string]string) string {
	label := field.Label()
	pairs := make([]string, 0, 2*(3+len(extra)))
	pairs = append(pairs, ":ATTRIBUTE", strings.ToUpper(label), ":Attribute", upperFirst(label), ":attribute", label)
	for name, value := range extra {
		pairs = append(pairs, ":"+name, value)
	}
	return strings.NewReplacer(pairs...).Replace(template)
}

func upperFirst(text string) string {
	for i := range text {
		if i > 0 {
			return strings.ToUpper(text[:i]) + text[i:]
		}
	}
	return strings.ToUpper(text)
}
