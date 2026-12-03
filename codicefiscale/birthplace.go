package codicefiscale

// A BirthPlace is a single time-bounded record describing a BirthPlaceCode
// during one era: the [ValidFrom, ValidTo) window in which that name (and
// province) held. ValidTo is exclusive; an open-ended era has none.
//
// The implementations are DomesticBirthPlace and ForeignBirthPlace, held by
// value; a type switch tells them apart. The interface is sealed: no other
// package can implement it.
type BirthPlace interface {
	// Code is the record's BirthPlaceCode.
	Code() BirthPlaceCode
	// Name is the record's name.
	Name() string
	// ValidFrom is the first day of the era.
	ValidFrom() Date
	// ValidTo is the first day after the era; ok is false when the era is
	// open-ended.
	ValidTo() (to Date, ok bool)
	// WasValidOn reports whether date falls in [ValidFrom, ValidTo).
	WasValidOn(date Date) bool

	birthPlace()
}

// era is the part shared by both implementations.
type era struct {
	code      BirthPlaceCode
	name      string
	validFrom Date
	validTo   Date
	open      bool
}

func newEra(code BirthPlaceCode, name string, validFrom Date, validTo *Date) (era, error) {
	if code.IsZero() {
		return era{}, &CodeError{kind: ErrInvalidBirthPlaceCode}
	}
	e := era{code: code, name: name, validFrom: validFrom, open: validTo == nil}
	if validTo != nil {
		e.validTo = *validTo
	}
	return e, nil
}

func (e era) Code() BirthPlaceCode { return e.code }
func (e era) Name() string         { return e.name }
func (e era) ValidFrom() Date      { return e.validFrom }
func (e era) ValidTo() (Date, bool) {
	return e.validTo, !e.open
}
func (e era) WasValidOn(date Date) bool {
	return !date.Before(e.validFrom) && (e.open || date.Before(e.validTo))
}

// DomesticBirthPlace is a BirthPlace for an Italian comune.
type DomesticBirthPlace struct {
	era
	province string
	istat    string
	hasISTAT bool
}

// NewDomesticBirthPlace builds a domestic record with an ISTAT code. validTo
// is nil for an open-ended era. Use NewDomesticBirthPlaceWithoutISTAT for a
// retired code no source carries.
func NewDomesticBirthPlace(code BirthPlaceCode, name, province, istatCode string, validFrom Date, validTo *Date) (DomesticBirthPlace, error) {
	p, err := NewDomesticBirthPlaceWithoutISTAT(code, name, province, validFrom, validTo)
	if err != nil {
		return DomesticBirthPlace{}, err
	}
	p.istat, p.hasISTAT = istatCode, true
	return p, nil
}

// NewDomesticBirthPlaceWithoutISTAT builds a domestic record that has no ISTAT
// code, as a fixed-list entry has none.
func NewDomesticBirthPlaceWithoutISTAT(code BirthPlaceCode, name, province string, validFrom Date, validTo *Date) (DomesticBirthPlace, error) {
	e, err := newEra(code, name, validFrom, validTo)
	if err != nil {
		return DomesticBirthPlace{}, err
	}
	return DomesticBirthPlace{era: e, province: province}, nil
}

// Province is the province's abbreviation in this era.
func (p DomesticBirthPlace) Province() string { return p.province }

// ISTATCode is the ISTAT code; ok is false for a retired code no source
// carries.
func (p DomesticBirthPlace) ISTATCode() (code string, ok bool) { return p.istat, p.hasISTAT }

func (DomesticBirthPlace) birthPlace() {}

// ForeignBirthPlace is a BirthPlace for a country or territory. It always has
// a country code (ADR-0005) and no province.
type ForeignBirthPlace struct {
	era
	country CountryCode
}

// NewForeignBirthPlace builds a foreign record. It fails with an error
// matching ErrInvalidCountryCode when country is the zero value, since a
// foreign birthplace always has a country code.
func NewForeignBirthPlace(code BirthPlaceCode, name string, country CountryCode, validFrom Date, validTo *Date) (ForeignBirthPlace, error) {
	if country.IsZero() {
		return ForeignBirthPlace{}, &CodeError{kind: ErrInvalidCountryCode}
	}
	e, err := newEra(code, name, validFrom, validTo)
	if err != nil {
		return ForeignBirthPlace{}, err
	}
	return ForeignBirthPlace{era: e, country: country}, nil
}

// Country is the most relevant ISO alpha-3 code (ADR-0005); never empty.
func (p ForeignBirthPlace) Country() CountryCode { return p.country }

func (ForeignBirthPlace) birthPlace() {}
