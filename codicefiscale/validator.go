package codicefiscale

// A ValidationError names one reason a codice fiscale is not valid. The
// values are stable and equal the golden corpus names (ADR-0015).
type ValidationError string

const (
	// InvalidFormat: not a structurally valid codice fiscale.
	InvalidFormat ValidationError = "invalid_format"
	// InvalidChecksum: the check character does not match.
	InvalidChecksum ValidationError = "invalid_checksum"
	// InvalidDate: no plausible birth date: not a calendar date, or beyond
	// the reference date or the maximum age.
	InvalidDate ValidationError = "invalid_date"
	// UnknownBirthPlace: the birthplace code has never existed.
	UnknownBirthPlace ValidationError = "unknown_birth_place"
	// BirthPlaceNotAttributable: every era of the birthplace code ended
	// before the birth date (ADR-0003).
	BirthPlaceNotAttributable ValidationError = "birth_place_not_attributable"
)

// ValidationResult lists every failure found, in the validator's order.
type ValidationResult struct {
	errors []ValidationError
}

// IsValid reports whether there is no failure.
func (r ValidationResult) IsValid() bool { return len(r.errors) == 0 }

// Errors returns every failure, in order. The slice is a copy.
func (r ValidationResult) Errors() []ValidationError {
	return append([]ValidationError(nil), r.errors...)
}

// A Validator validates codice fiscale strings against a birthplace
// repository.
type Validator struct {
	parser *Parser
}

// NewValidator builds a Validator with its own Parser over repo; the options
// are NewParser's, and so are its errors.
func NewValidator(repo BirthPlaceRepository, opts ...ParserOption) (*Validator, error) {
	p, err := NewParser(repo, opts...)
	if err != nil {
		return nil, err
	}
	return NewValidatorWithParser(p), nil
}

// NewValidatorWithParser builds a Validator sharing parser, and so its
// repository and resolver.
func NewValidatorWithParser(parser *Parser) *Validator {
	return &Validator{parser: parser}
}

// Parser is the parser in use.
func (v *Validator) Parser() *Parser { return v.parser }

// Validate reports every failure of value. A malformed string yields
// InvalidFormat alone; otherwise InvalidChecksum, InvalidDate, then
// UnknownBirthPlace or BirthPlaceNotAttributable (never with InvalidDate: no
// date, nothing to attribute).
func (v *Validator) Validate(value string) ValidationResult {
	cf, err := Parse(value)
	if err != nil {
		return ValidationResult{errors: []ValidationError{InvalidFormat}}
	}
	var errs []ValidationError
	if !cf.HasValidCheckCharacter() {
		errs = append(errs, InvalidChecksum)
	}
	parsed := v.parser.Parse(cf)
	date, hasDate := parsed.BirthDate()
	if !hasDate {
		errs = append(errs, InvalidDate)
	}
	repo := v.parser.Repository()
	code := parsed.BirthPlaceCode()
	if len(repo.Eras(code)) == 0 {
		errs = append(errs, UnknownBirthPlace)
	} else if hasDate && !IsAttributable(repo, code, date) {
		errs = append(errs, BirthPlaceNotAttributable)
	}
	return ValidationResult{errors: errs}
}
