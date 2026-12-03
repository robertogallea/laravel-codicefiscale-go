package codicefiscale

import (
	"errors"
	"fmt"
)

// ErrInvalidBirthDate is matched, with errors.Is, by a *GenerationError for a
// birth date that is not a real calendar date.
var ErrInvalidBirthDate = errors.New("codicefiscale: not a calendar date")

// ErrBirthYearOutOfRange is matched, with errors.Is, by a *GenerationError for
// a birth year before year 0, which has no two-digit encoding.
var ErrBirthYearOutOfRange = errors.New("codicefiscale: the birth year cannot be encoded")

// ErrInvalidGender is matched, with errors.Is, by a *GenerationError for a
// gender that is neither Male nor Female.
var ErrInvalidGender = errors.New("codicefiscale: gender is neither Male nor Female")

// A GenerationError says why no codice fiscale could be generated: the person
// is impossible. Err is one of ErrInvalidBirthPlaceCode (a *CodeError, which
// errors.As finds too), ErrInvalidBirthDate, ErrBirthYearOutOfRange or
// ErrInvalidGender, and errors.Is matches it through Unwrap.
//
// PHP's generator fails only for an invalid birthplace code (its
// InvalidBirthPlaceCodeException); a name with no letters encodes as XXX
// rather than failing, and so does it here.
type GenerationError struct {
	// Field is the person's field at fault.
	Field PersonField
	// Err is the cause.
	Err error
}

func (e *GenerationError) Error() string {
	return fmt.Sprintf("codicefiscale: cannot generate a codice fiscale: %s: %v", e.Field, e.Err)
}

// Unwrap returns the cause.
func (e *GenerationError) Unwrap() error { return e.Err }

// A Generator generates codici fiscali. Like PHP's, it consults no birthplace
// data: the birthplace code is encoded as given, so a code the repository does
// not know is still encoded. It is safe for concurrent use.
type Generator struct {
	repo       BirthPlaceRepository
	normalizer NameNormalizer
}

// NewGenerator builds a Generator. repo is only the repository the generator
// shares with the other services built from it (see Repository); generating
// never reads it, so it may be nil. The options that apply are
// WithNameNormalizer; the others are ignored.
func NewGenerator(repo BirthPlaceRepository, opts ...Option) *Generator {
	cfg := newConfig(opts)
	return &Generator{repo: repo, normalizer: cfg.normalizer}
}

// Repository is the repository the generator was built with; it may be nil.
func (g *Generator) Repository() BirthPlaceRepository { return g.repo }

// Generate returns the codice fiscale of p, in canonical form. It returns a
// *GenerationError for an impossible person, never a wrong code.
func (g *Generator) Generate(p Person) (CodiceFiscale, error) {
	switch {
	case p.BirthPlaceCode.IsZero():
		return CodiceFiscale{}, &GenerationError{Field: PersonFieldBirthPlace, Err: &CodeError{kind: ErrInvalidBirthPlaceCode}}
	case !p.BirthDate.IsValid():
		return CodiceFiscale{}, &GenerationError{Field: PersonFieldBirthDate, Err: ErrInvalidBirthDate}
	case p.BirthDate.Year < 0:
		return CodiceFiscale{}, &GenerationError{Field: PersonFieldBirthDate, Err: ErrBirthYearOutOfRange}
	case p.Gender != Male && p.Gender != Female:
		return CodiceFiscale{}, &GenerationError{Field: PersonFieldGender, Err: ErrInvalidGender}
	}
	day := p.BirthDate.Day
	if p.Gender == Female {
		day += 40
	}
	year := p.BirthDate.Year % 100
	var enc NameEncoder
	b := make([]byte, 0, 16)
	b = append(b, enc.SurnameCode(g.normalizer.Normalize(p.LastName))...)
	b = append(b, enc.NameCode(g.normalizer.Normalize(p.FirstName))...)
	b = append(b, byte('0'+year/10), byte('0'+year%10), monthLetters[p.BirthDate.Month-1],
		byte('0'+day/10), byte('0'+day%10))
	b = append(b, p.BirthPlaceCode.String()...)
	check, err := CheckCharacter(string(b))
	if err != nil {
		// Only a NameNormalizer that returns something other than A-Z gets here.
		return CodiceFiscale{}, &GenerationError{Field: PersonFieldLastName, Err: err}
	}
	cf, err := Parse(string(b) + string(check))
	if err != nil {
		return CodiceFiscale{}, &GenerationError{Field: PersonFieldLastName, Err: err}
	}
	return cf, nil
}

// GenerateFromParts is Generate from loose parts: birthPlace is a string,
// trimmed and upper-cased as PHP does, and must be a letter and three digits,
// otherwise the error is a *GenerationError wrapping a *CodeError.
func (g *Generator) GenerateFromParts(firstName, lastName string, birthDate Date, gender Gender, birthPlace string) (CodiceFiscale, error) {
	code, err := ParseBirthPlaceCode(birthPlace)
	if err != nil {
		return CodiceFiscale{}, &GenerationError{Field: PersonFieldBirthPlace, Err: err}
	}
	return g.Generate(Person{
		FirstName: firstName, LastName: lastName, BirthDate: birthDate,
		BirthPlaceCode: code, Gender: gender,
	})
}
