package codicefiscale

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

// Text and JSON encoding of the value types. Each string-like value is
// encoded as its normalized string, and decoding goes through the same
// Parse function as user input, so a value read from JSON gets the same
// trimming, upper-casing and structural check (the shape of the Rust port's
// serde support). encoding/json uses the text methods, so a field of one of
// these types is a JSON string.
//
// Marshaling a zero value is an error: the zero value is not valid, and the
// encoder never writes a document the decoder would refuse. Use a pointer
// field, or Lenient, where "absent" is a legitimate state.

// ErrZeroValue is returned when marshaling the zero value of a type whose
// zero value is not valid.
var ErrZeroValue = errors.New("codicefiscale: cannot encode the zero value")

// MarshalText returns the normalized 16-character value.
func (c CodiceFiscale) MarshalText() ([]byte, error) {
	if c.s == "" {
		return nil, ErrZeroValue
	}
	return []byte(c.s), nil
}

// UnmarshalText parses text with Parse; invalid input leaves c unchanged.
func (c *CodiceFiscale) UnmarshalText(text []byte) error {
	v, err := Parse(string(text))
	if err != nil {
		return err
	}
	*c = v
	return nil
}

// MarshalText returns the normalized code.
func (c BirthPlaceCode) MarshalText() ([]byte, error) {
	if c.s == "" {
		return nil, ErrZeroValue
	}
	return []byte(c.s), nil
}

// UnmarshalText parses text with ParseBirthPlaceCode; invalid input leaves c
// unchanged.
func (c *BirthPlaceCode) UnmarshalText(text []byte) error {
	v, err := ParseBirthPlaceCode(string(text))
	if err != nil {
		return err
	}
	*c = v
	return nil
}

// MarshalText returns the normalized code.
func (c CountryCode) MarshalText() ([]byte, error) {
	if c.s == "" {
		return nil, ErrZeroValue
	}
	return []byte(c.s), nil
}

// UnmarshalText parses text with ParseCountryCode; invalid input leaves c
// unchanged.
func (c *CountryCode) UnmarshalText(text []byte) error {
	v, err := ParseCountryCode(string(text))
	if err != nil {
		return err
	}
	*c = v
	return nil
}

// MarshalText writes d as YYYY-MM-DD, the form of go.laravel.com/date.Date. A
// date that is not a real calendar date is an error.
func (d Date) MarshalText() ([]byte, error) {
	if !d.IsValid() || d.Year < 0 || d.Year > 9999 {
		return nil, fmt.Errorf("codicefiscale: cannot encode the invalid date %+v", d)
	}
	return []byte(d.String()), nil
}

// UnmarshalText parses text with ParseDate; invalid input leaves d unchanged.
func (d *Date) UnmarshalText(text []byte) error {
	v, err := ParseDate(string(text))
	if err != nil {
		return err
	}
	*d = v
	return nil
}

// MarshalText returns "M" or "F"; the zero Gender is an error.
func (g Gender) MarshalText() ([]byte, error) {
	if g != Male && g != Female {
		return nil, ErrZeroValue
	}
	return []byte(g.String()), nil
}

// UnmarshalText accepts exactly "M" or "F".
func (g *Gender) UnmarshalText(text []byte) error {
	switch string(text) {
	case "M":
		*g = Male
	case "F":
		*g = Female
	default:
		return fmt.Errorf("codicefiscale: %q is not a gender (M or F)", text)
	}
	return nil
}

// birthPlaceType tags a record in JSON, as the Rust port's serde support
// does.
type birthPlaceType struct {
	Type string `json:"type"`
}

type domesticJSON struct {
	birthPlaceType
	domesticDTO
}

type foreignJSON struct {
	birthPlaceType
	foreignDTO
}

func tagged(typ string, body []byte) []byte {
	// body starts with `{"code":`; put the type tag first.
	return append([]byte(`{"type":"`+typ+`",`), body[1:]...)
}

// MarshalJSON writes the record as {"type":"domestic", ...} with the field
// names and order of the dataset file, as the Rust port's serde support
// does; no HTML escaping.
func (p DomesticBirthPlace) MarshalJSON() ([]byte, error) {
	if p.code.IsZero() {
		return nil, ErrZeroValue
	}
	var b bytes.Buffer
	writeDomestic(&b, p)
	return tagged("domestic", b.Bytes()), nil
}

// MarshalJSON writes the record as {"type":"foreign", ...} with the field
// names and order of the dataset file ("country_code" for the country).
func (p ForeignBirthPlace) MarshalJSON() ([]byte, error) {
	if p.code.IsZero() || p.country.IsZero() {
		return nil, ErrZeroValue
	}
	var b bytes.Buffer
	writeForeign(&b, p)
	return tagged("foreign", b.Bytes()), nil
}

func decodeTagged(data []byte, want string, into any, tag *birthPlaceType) error {
	if err := json.Unmarshal(data, into); err != nil {
		return err
	}
	if tag.Type != want {
		return fmt.Errorf("codicefiscale: birthplace record has type %q, want %q", tag.Type, want)
	}
	return nil
}

// UnmarshalJSON reads a {"type":"domestic", ...} record and validates it;
// invalid input leaves p unchanged.
func (p *DomesticBirthPlace) UnmarshalJSON(data []byte) error {
	var r domesticJSON
	if err := decodeTagged(data, "domestic", &r, &r.birthPlaceType); err != nil {
		return err
	}
	v, err := r.domesticDTO.place()
	if err != nil {
		return err
	}
	*p = v.(DomesticBirthPlace)
	return nil
}

// UnmarshalJSON reads a {"type":"foreign", ...} record and validates it;
// invalid input leaves p unchanged.
func (p *ForeignBirthPlace) UnmarshalJSON(data []byte) error {
	var r foreignJSON
	if err := decodeTagged(data, "foreign", &r, &r.birthPlaceType); err != nil {
		return err
	}
	v, err := r.foreignDTO.place()
	if err != nil {
		return err
	}
	*p = v.(ForeignBirthPlace)
	return nil
}

// UnmarshalBirthPlace reads a record of either kind, chosen by its "type"
// field, and validates it.
func UnmarshalBirthPlace(data []byte) (BirthPlace, error) {
	var tag birthPlaceType
	if err := json.Unmarshal(data, &tag); err != nil {
		return nil, err
	}
	switch tag.Type {
	case "domestic":
		var p DomesticBirthPlace
		if err := p.UnmarshalJSON(data); err != nil {
			return nil, err
		}
		return p, nil
	case "foreign":
		var p ForeignBirthPlace
		if err := p.UnmarshalJSON(data); err != nil {
			return nil, err
		}
		return p, nil
	}
	return nil, fmt.Errorf("codicefiscale: birthplace record has type %q, want \"domestic\" or \"foreign\"", tag.Type)
}
