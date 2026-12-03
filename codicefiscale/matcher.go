package codicefiscale

// A PersonField is a field of a person that a codice fiscale encodes. Its
// value is the stable name the golden corpus uses.
type PersonField string

const (
	// PersonFieldLastName is the last name, compared with the surname code.
	PersonFieldLastName PersonField = "last_name"
	// PersonFieldFirstName is the first name, compared with the name code.
	PersonFieldFirstName PersonField = "first_name"
	// PersonFieldBirthDate is the date of birth, compared with the resolved
	// birth date.
	PersonFieldBirthDate PersonField = "birth_date"
	// PersonFieldBirthPlace is the birthplace code.
	PersonFieldBirthPlace PersonField = "birth_place"
	// PersonFieldGender is the gender.
	PersonFieldGender PersonField = "gender"
)

// PersonFields lists every field in the order a MatchResult reports them
// (PHP's order: last name first).
func PersonFields() []PersonField {
	return []PersonField{
		PersonFieldLastName, PersonFieldFirstName, PersonFieldBirthDate,
		PersonFieldBirthPlace, PersonFieldGender,
	}
}

// String returns the stable name: last_name, first_name, birth_date,
// birth_place or gender.
func (f PersonField) String() string { return string(f) }

// A MatchResult says which fields matched, mismatched or were skipped (unset
// in the PartialPerson), each in PersonFields order. A caller needing one
// message per mismatching field iterates Mismatched.
type MatchResult struct {
	matched, mismatched, skipped []PersonField
}

// Matches is true when no compared field differs: a fully verified match when
// Skipped is empty too, a partial match otherwise.
func (r MatchResult) Matches() bool { return len(r.mismatched) == 0 }

// Matched are the fields that were compared and agree. The slice is a copy.
func (r MatchResult) Matched() []PersonField { return append([]PersonField(nil), r.matched...) }

// Mismatched are the fields that were compared and differ. The slice is a
// copy.
func (r MatchResult) Mismatched() []PersonField { return append([]PersonField(nil), r.mismatched...) }

// Skipped are the fields that were not compared because the person lacks
// them. The slice is a copy.
func (r MatchResult) Skipped() []PersonField { return append([]PersonField(nil), r.skipped...) }

// A Matcher compares a codice fiscale with a PartialPerson. It decodes through
// a Parser, so it shares that parser's repository, reference date and
// resolver. It is safe for concurrent use if its parser is.
type Matcher struct {
	parser     *Parser
	normalizer NameNormalizer
}

// NewMatcher builds a Matcher with its own Parser over repo. The options are
// NewParser's, and so are its errors, plus WithNameNormalizer.
func NewMatcher(repo BirthPlaceRepository, opts ...Option) (*Matcher, error) {
	p, err := NewParser(repo, opts...)
	if err != nil {
		return nil, err
	}
	return NewMatcherWithParser(p, opts...), nil
}

// NewMatcherWithParser builds a Matcher sharing parser, and so its repository
// and resolver. Of the options only WithNameNormalizer applies.
func NewMatcherWithParser(parser *Parser, opts ...Option) *Matcher {
	return &Matcher{parser: parser, normalizer: newConfig(opts).normalizer}
}

// Parser is the parser in use.
func (m *Matcher) Parser() *Parser { return m.parser }

// Match compares cf with person field by field. Names are normalized and
// compared by code; the birth date with the resolved birth date (no date at
// all never matches); the birthplace with the code with omocodia removed. Use
// PartialPersonOf to match a whole Person.
func (m *Matcher) Match(cf CodiceFiscale, person PartialPerson) MatchResult {
	parsed := m.parser.Parse(cf)
	var enc NameEncoder
	var res MatchResult
	for _, field := range PersonFields() {
		var set, equal bool
		switch field {
		case PersonFieldLastName:
			var name string
			if name, set = person.LastName(); set {
				equal = enc.SurnameCode(m.normalizer.Normalize(name)) == parsed.SurnameCode()
			}
		case PersonFieldFirstName:
			var name string
			if name, set = person.FirstName(); set {
				equal = enc.NameCode(m.normalizer.Normalize(name)) == parsed.NameCode()
			}
		case PersonFieldBirthDate:
			var date Date
			if date, set = person.BirthDate(); set {
				got, ok := parsed.BirthDate()
				equal = ok && got == date
			}
		case PersonFieldBirthPlace:
			var code BirthPlaceCode
			if code, set = person.BirthPlaceCode(); set {
				equal = code == parsed.BirthPlaceCode()
			}
		case PersonFieldGender:
			var g Gender
			if g, set = person.Gender(); set {
				equal = g == parsed.Gender()
			}
		}
		switch {
		case !set:
			res.skipped = append(res.skipped, field)
		case equal:
			res.matched = append(res.matched, field)
		default:
			res.mismatched = append(res.mismatched, field)
		}
	}
	return res
}
