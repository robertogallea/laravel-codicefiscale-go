package laravelcf

import "github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"

// A MessageKey names a validation message. The keys are the PHP package's,
// with BirthPlaceNotAttributable for its pre-3.3 birth_place_not_valid_on_date
// (ADR-0015).
type MessageKey string

const (
	// MessageInvalidFormat: not a structurally valid codice fiscale.
	MessageInvalidFormat MessageKey = "invalid_format"
	// MessageInvalidChecksum: the check character does not match.
	MessageInvalidChecksum MessageKey = "invalid_checksum"
	// MessageInvalidDate: no plausible birth date.
	MessageInvalidDate MessageKey = "invalid_date"
	// MessageUnknownBirthPlace: the birthplace code has never existed.
	MessageUnknownBirthPlace MessageKey = "unknown_birth_place"
	// MessageBirthPlaceNotAttributable: every era of the birthplace code ended
	// before the birth date.
	MessageBirthPlaceNotAttributable MessageKey = "birth_place_not_attributable"
	// MessageMismatch: the code does not match a sibling field.
	MessageMismatch MessageKey = "mismatch"
)

// MessageKeys lists every key, in the order PHP lists them.
func MessageKeys() []MessageKey {
	return []MessageKey{
		MessageInvalidFormat,
		MessageInvalidChecksum,
		MessageInvalidDate,
		MessageUnknownBirthPlace,
		MessageBirthPlaceNotAttributable,
		MessageMismatch,
	}
}

var english = map[MessageKey]string{
	MessageInvalidFormat:             "The :attribute is not a validly formatted codice fiscale.",
	MessageInvalidChecksum:           "The :attribute has an invalid check character.",
	MessageInvalidDate:               "The :attribute encodes a date that does not exist.",
	MessageUnknownBirthPlace:         "The :attribute references a birthplace that is not recognized.",
	MessageBirthPlaceNotAttributable: "The :attribute references a birthplace that had already ceased to exist on the encoded date.",
	MessageMismatch:                  "The :attribute does not match the provided :field.",
}

var italian = map[MessageKey]string{
	MessageInvalidFormat:             "Il campo :attribute non è un codice fiscale correttamente formattato.",
	MessageInvalidChecksum:           "Il campo :attribute presenta un carattere di controllo non valido.",
	MessageInvalidDate:               "Il campo :attribute codifica una data inesistente.",
	MessageUnknownBirthPlace:         "Il campo :attribute fa riferimento a un luogo di nascita non riconosciuto.",
	MessageBirthPlaceNotAttributable: "Il campo :attribute fa riferimento a un luogo di nascita già cessato alla data codificata.",
	MessageMismatch:                  "Il campo :attribute non corrisponde al valore fornito per :field.",
}

// Template returns the built-in message template of key in locale; an
// unknown locale reads as English.
func (k MessageKey) Template(locale Locale) string {
	if locale == Italian {
		return italian[k]
	}
	return english[k]
}

func messageKeyOf(err codicefiscale.ValidationError) MessageKey {
	switch err {
	case codicefiscale.InvalidChecksum:
		return MessageInvalidChecksum
	case codicefiscale.InvalidDate:
		return MessageInvalidDate
	case codicefiscale.UnknownBirthPlace:
		return MessageUnknownBirthPlace
	case codicefiscale.BirthPlaceNotAttributable:
		return MessageBirthPlaceNotAttributable
	}
	// InvalidFormat, and any failure this adapter does not know yet.
	return MessageInvalidFormat
}
