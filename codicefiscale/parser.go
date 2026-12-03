package codicefiscale

import (
	"errors"
	"time"
)

// DefaultMaxAge is the maximum age, in whole years, of the default
// BirthDateResolver.
const DefaultMaxAge = 120

// monthLetters are the month letters, January to December.
const monthLetters = "ABCDEHLMPRST"

// ErrNoBirthDateResolver is returned by NewParser when it was given neither a
// reference date nor a resolver. The core never reads a clock, so the caller
// supplies today's date.
var ErrNoBirthDateResolver = errors.New("codicefiscale: a parser needs a reference date (WithReferenceDate) or a BirthDateResolver (WithBirthDateResolver)")

// BirthDateResolutionContext is what a BirthDateResolver is given.
type BirthDateResolutionContext struct {
	// Candidates are the candidate birth dates that are real calendar dates,
	// ascending: none, one (e.g. a leap day) or two.
	Candidates []Date
	// BirthPlaceCode is the code embedded in the codice fiscale, with any
	// omocodia removed.
	BirthPlaceCode BirthPlaceCode
	// Repository holds the birthplace history.
	Repository BirthPlaceRepository
}

// A BirthDateResolver interprets the two-digit birth year. ok is false when no
// candidate is plausible: a two-digit year does not always carry enough
// information (ADR-0002).
type BirthDateResolver interface {
	Resolve(ctx BirthDateResolutionContext) (date Date, ok bool)
}

// DefaultBirthDateResolver is reference-date resolution (ADR-0002). A
// candidate after the reference date, or older than the maximum age on it, is
// not plausible. Between two plausible candidates, a birthplace code
// attributable for only one of them selects it; otherwise the younger wins.
type DefaultBirthDateResolver struct {
	referenceDate Date
	maxAge        int
}

// NewDefaultBirthDateResolver returns a resolver as of referenceDate with the
// given maximum age in whole years; an age equal to it is still plausible.
func NewDefaultBirthDateResolver(referenceDate Date, maxAge int) DefaultBirthDateResolver {
	return DefaultBirthDateResolver{referenceDate: referenceDate, maxAge: maxAge}
}

// ReferenceDate is the date the birth year is resolved against.
func (r DefaultBirthDateResolver) ReferenceDate() Date { return r.referenceDate }

// MaxAge is the maximum age, in whole years.
func (r DefaultBirthDateResolver) MaxAge() int { return r.maxAge }

func (r DefaultBirthDateResolver) isPlausible(candidate Date) bool {
	return !candidate.After(r.referenceDate) && wholeYears(candidate, r.referenceDate) <= r.maxAge
}

// wholeYears counts completed years from born to on (born <= on). A 29
// February birthday falls on 1 March in a common year.
func wholeYears(born, on Date) int {
	years := on.Year - born.Year
	if on.Month < born.Month || on.Month == born.Month && on.Day < born.Day {
		years--
	}
	return years
}

// Resolve implements BirthDateResolver.
func (r DefaultBirthDateResolver) Resolve(ctx BirthDateResolutionContext) (Date, bool) {
	var plausible []Date
	for _, c := range ctx.Candidates {
		if r.isPlausible(c) {
			plausible = append(plausible, c)
		}
	}
	switch len(plausible) {
	case 0:
		return Date{}, false
	case 1:
		return plausible[0], true
	}
	eras := ctx.Repository.Eras(ctx.BirthPlaceCode)
	var only Date
	n := 0
	for _, c := range plausible {
		if _, ok := SelectAttributableEra(eras, c); ok {
			only = c
			n++
		}
	}
	if n == 1 {
		return only, true
	}
	youngest := plausible[0]
	for _, c := range plausible[1:] {
		if c.After(youngest) {
			youngest = c
		}
	}
	return youngest, true
}

// ParsedCodiceFiscale is the result of Parser.Parse.
type ParsedCodiceFiscale struct {
	surnameCode        string
	nameCode           string
	gender             Gender
	birthMonth         time.Month
	birthDay           int
	birthPlaceCode     BirthPlaceCode
	isOmocodia         bool
	possibleBirthYears [2]int
	birthDate          Date
	hasBirthDate       bool
	birthPlace         BirthPlace
}

// SurnameCode is the three surname letters.
func (p ParsedCodiceFiscale) SurnameCode() string { return p.surnameCode }

// NameCode is the three name letters.
func (p ParsedCodiceFiscale) NameCode() string { return p.nameCode }

// Gender is the gender encoded by the day field.
func (p ParsedCodiceFiscale) Gender() Gender { return p.gender }

// BirthMonth is the month of birth.
func (p ParsedCodiceFiscale) BirthMonth() time.Month { return p.birthMonth }

// BirthDay is the day of birth with the female offset removed. It is not
// necessarily a real day of the month.
func (p ParsedCodiceFiscale) BirthDay() int { return p.birthDay }

// BirthPlaceCode is the embedded birthplace code, with omocodia removed.
func (p ParsedCodiceFiscale) BirthPlaceCode() BirthPlaceCode { return p.birthPlaceCode }

// IsOmocodia reports whether the codice fiscale is an omocodia variant.
func (p ParsedCodiceFiscale) IsOmocodia() bool { return p.isOmocodia }

// PossibleBirthYears are the two years the two-digit year may stand for: 19xx
// and 20xx.
func (p ParsedCodiceFiscale) PossibleBirthYears() [2]int { return p.possibleBirthYears }

// BirthDate is the resolved birth date; ok is false when neither candidate is
// plausible.
func (p ParsedCodiceFiscale) BirthDate() (date Date, ok bool) { return p.birthDate, p.hasBirthDate }

// BirthYear is the year of BirthDate.
func (p ParsedCodiceFiscale) BirthYear() (year int, ok bool) {
	return p.birthDate.Year, p.hasBirthDate
}

// BirthPlace is the attributable era of the birthplace code for the resolved
// birth date (ADR-0003); ok is false when there is no birth date or the code
// has no attributable era.
func (p ParsedCodiceFiscale) BirthPlace() (place BirthPlace, ok bool) {
	return p.birthPlace, p.birthPlace != nil
}

type config struct {
	referenceDate *Date
	maxAge        int
	resolver      BirthDateResolver
	normalizer    NameNormalizer
}

func newConfig(opts []Option) config {
	cfg := config{maxAge: DefaultMaxAge, normalizer: ItalianNameNormalizer{}}
	for _, o := range opts {
		o(&cfg)
	}
	return cfg
}

// An Option configures NewParser, NewValidator, NewGenerator and NewMatcher,
// which share one option list so a caller can build all four from the same
// options. An option a constructor has no use for is ignored: WithReferenceDate,
// WithMaxAge and WithBirthDateResolver apply to parsing (and so to the Parser,
// Validator and Matcher), WithNameNormalizer to the Generator and Matcher.
type Option func(*config)

// ParserOption is the former name of Option.
type ParserOption = Option

// WithReferenceDate sets the date the default resolver resolves the birth
// year against. Pass today's date: the core never reads a clock.
func WithReferenceDate(date Date) Option {
	return func(c *config) { c.referenceDate = &date }
}

// WithMaxAge sets the default resolver's maximum age, in whole years
// (default DefaultMaxAge).
func WithMaxAge(years int) Option {
	return func(c *config) { c.maxAge = years }
}

// WithBirthDateResolver replaces the default resolver; WithReferenceDate and
// WithMaxAge are then ignored.
func WithBirthDateResolver(r BirthDateResolver) Option {
	return func(c *config) { c.resolver = r }
}

// WithNameNormalizer replaces the default ItalianNameNormalizer.
func WithNameNormalizer(n NameNormalizer) Option {
	return func(c *config) { c.normalizer = n }
}

// A Parser decodes codici fiscali into birth date, gender and birthplace. It
// is safe for concurrent use if its repository and resolver are.
type Parser struct {
	repo     BirthPlaceRepository
	resolver BirthDateResolver
}

// NewParser builds a Parser over repo. It needs a reference date
// (WithReferenceDate) or a resolver (WithBirthDateResolver), otherwise it
// returns ErrNoBirthDateResolver.
func NewParser(repo BirthPlaceRepository, opts ...Option) (*Parser, error) {
	cfg := newConfig(opts)
	resolver := cfg.resolver
	if resolver == nil {
		if cfg.referenceDate == nil {
			return nil, ErrNoBirthDateResolver
		}
		resolver = NewDefaultBirthDateResolver(*cfg.referenceDate, cfg.maxAge)
	}
	return &Parser{repo: repo, resolver: resolver}, nil
}

// Repository is the repository the parser shares with the services built from
// it.
func (p *Parser) Repository() BirthPlaceRepository { return p.repo }

func digits2(s string) int { return int(s[0]-'0')*10 + int(s[1]-'0') }

// Parse decodes cf. It never fails: a field that makes no sense (a calendar
// date that does not exist, an unknown birthplace) is absent from the result.
func (p *Parser) Parse(cf CodiceFiscale) ParsedCodiceFiscale {
	// De-omocodize first: eligible positions may hold letters.
	text := cf.Canonical().String()

	gender := Male
	birthDay := digits2(text[9:11])
	if birthDay > 40 {
		gender = Female
		birthDay -= 40
	}
	month := time.Month(1 + indexByte(monthLetters, text[8]))
	yearCode := digits2(text[6:8])
	code, err := ParseBirthPlaceCode(text[11:15])
	if err != nil {
		panic("codicefiscale: canonical form lost the birthplace code shape: " + err.Error())
	}

	years := [2]int{1900 + yearCode, 2000 + yearCode}
	var candidates []Date
	for _, y := range years {
		if c := (Date{Year: y, Month: month, Day: birthDay}); c.IsValid() {
			candidates = append(candidates, c)
		}
	}

	out := ParsedCodiceFiscale{
		surnameCode:        text[0:3],
		nameCode:           text[3:6],
		gender:             gender,
		birthMonth:         month,
		birthDay:           birthDay,
		birthPlaceCode:     code,
		isOmocodia:         cf.OmocodiaLevel() > 0,
		possibleBirthYears: years,
	}
	out.birthDate, out.hasBirthDate = p.resolver.Resolve(BirthDateResolutionContext{
		Candidates:     candidates,
		BirthPlaceCode: code,
		Repository:     p.repo,
	})
	if out.hasBirthDate {
		if era, ok := AttributableEra(p.repo, code, out.birthDate); ok {
			out.birthPlace = era
		}
	}
	return out
}

func indexByte(s string, b byte) int {
	for i := range len(s) {
		if s[i] == b {
			return i
		}
	}
	panic("codicefiscale: structure guarantees a month letter")
}
