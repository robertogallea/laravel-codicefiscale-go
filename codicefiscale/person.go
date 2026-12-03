package codicefiscale

// A Person is everything needed to generate a codice fiscale, and to match one
// completely. Names are kept as typed: the NameNormalizer of the service using
// them cleans them up.
type Person struct {
	FirstName      string
	LastName       string
	BirthDate      Date
	BirthPlaceCode BirthPlaceCode
	Gender         Gender
}

// A PartialPerson is a person some of whose fields are known; an unset field
// is not compared by a Matcher. The zero value has no field set. It is
// immutable: each With method returns a modified copy.
type PartialPerson struct {
	firstName      *string
	lastName       *string
	birthDate      *Date
	birthPlaceCode *BirthPlaceCode
	gender         *Gender
}

// PartialPersonOf returns the PartialPerson with every field of p set.
func PartialPersonOf(p Person) PartialPerson {
	return PartialPerson{
		firstName:      &p.FirstName,
		lastName:       &p.LastName,
		birthDate:      &p.BirthDate,
		birthPlaceCode: &p.BirthPlaceCode,
		gender:         &p.Gender,
	}
}

// WithFirstName returns a copy with the first name set.
func (p PartialPerson) WithFirstName(name string) PartialPerson { p.firstName = &name; return p }

// WithLastName returns a copy with the last name set.
func (p PartialPerson) WithLastName(name string) PartialPerson { p.lastName = &name; return p }

// WithBirthDate returns a copy with the date of birth set.
func (p PartialPerson) WithBirthDate(date Date) PartialPerson { p.birthDate = &date; return p }

// WithBirthPlaceCode returns a copy with the birthplace code set.
func (p PartialPerson) WithBirthPlaceCode(code BirthPlaceCode) PartialPerson {
	p.birthPlaceCode = &code
	return p
}

// WithGender returns a copy with the gender set.
func (p PartialPerson) WithGender(gender Gender) PartialPerson { p.gender = &gender; return p }

// FirstName is the first name; ok is false when unset.
func (p PartialPerson) FirstName() (name string, ok bool) { return deref(p.firstName) }

// LastName is the last name; ok is false when unset.
func (p PartialPerson) LastName() (name string, ok bool) { return deref(p.lastName) }

// BirthDate is the date of birth; ok is false when unset.
func (p PartialPerson) BirthDate() (date Date, ok bool) { return deref(p.birthDate) }

// BirthPlaceCode is the birthplace code; ok is false when unset.
func (p PartialPerson) BirthPlaceCode() (code BirthPlaceCode, ok bool) {
	return deref(p.birthPlaceCode)
}

// Gender is the gender; ok is false when unset.
func (p PartialPerson) Gender() (gender Gender, ok bool) { return deref(p.gender) }

func deref[T any](p *T) (v T, ok bool) {
	if p == nil {
		return v, false
	}
	return *p, true
}
