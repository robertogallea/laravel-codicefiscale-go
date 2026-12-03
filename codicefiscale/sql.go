package codicefiscale

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
)

// ErrNullCodiceFiscale is returned when a NULL is scanned into a
// CodiceFiscale, which cannot represent it. Scan into *CodiceFiscale or
// Lenient to read a nullable column.
var ErrNullCodiceFiscale = errors.New("codicefiscale: cannot scan NULL into a CodiceFiscale")

// storedString returns the text of a column value, if it is text.
func storedString(src any) (string, bool) {
	switch v := src.(type) {
	case string:
		return v, true
	case []byte:
		return string(v), true
	}
	return "", false
}

// Scan implements sql.Scanner. It accepts a text or byte-slice column and
// parses it with Parse. NULL, a non-text value and an invalid string are
// errors (ADR-0012); see Lenient for a column that must never fail a row.
func (c *CodiceFiscale) Scan(src any) error {
	if src == nil {
		return ErrNullCodiceFiscale
	}
	s, ok := storedString(src)
	if !ok {
		return fmt.Errorf("codicefiscale: cannot scan %T into a CodiceFiscale", src)
	}
	v, err := Parse(s)
	if err != nil {
		return err
	}
	*c = v
	return nil
}

// Value implements driver.Valuer. It stores the normalized form, the one PHP's
// cast stores. The zero value is an error: invalid data is never written.
func (c CodiceFiscale) Value() (driver.Value, error) {
	if c.s == "" {
		return nil, ErrZeroValue
	}
	return c.s, nil
}

// Lenient is a nullable codice fiscale column that never makes a row
// unreadable, like PHP's cast (tryFrom) and like sql.NullString it is a
// separate type: Valid plus the value (ADR-0012).
//
// NULL, a non-text value and a stored string that is not a structurally valid
// codice fiscale all scan as not valid, with no error. Writing a not-valid
// Lenient stores NULL, whatever CodiceFiscale holds.
type Lenient struct {
	CodiceFiscale CodiceFiscale
	// Valid is true when CodiceFiscale holds a valid value.
	Valid bool
}

// Scan implements sql.Scanner. It never fails.
func (l *Lenient) Scan(src any) error {
	*l = Lenient{}
	if s, ok := storedString(src); ok {
		if v, err := Parse(s); err == nil {
			*l = Lenient{CodiceFiscale: v, Valid: true}
		}
	}
	return nil
}

// Value implements driver.Valuer: NULL when not valid, otherwise the
// normalized form.
func (l Lenient) Value() (driver.Value, error) {
	if !l.Valid {
		return nil, nil
	}
	return l.CodiceFiscale.Value()
}

// MarshalJSON writes null when not valid, otherwise the normalized string.
func (l Lenient) MarshalJSON() ([]byte, error) {
	if !l.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(l.CodiceFiscale)
}

// UnmarshalJSON reads null as not valid and a string through Parse; an
// invalid string is an error, as for CodiceFiscale.
func (l *Lenient) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*l = Lenient{}
		return nil
	}
	var c CodiceFiscale
	if err := json.Unmarshal(data, &c); err != nil {
		return err
	}
	*l = Lenient{CodiceFiscale: c, Valid: true}
	return nil
}
