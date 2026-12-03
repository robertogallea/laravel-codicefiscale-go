package codicefiscale

// Gender is the gender a codice fiscale encodes: the day of birth is offset
// by 40 for a female.
type Gender uint8

const (
	// Male is encoded as the plain day of birth.
	Male Gender = iota + 1
	// Female is encoded as the day of birth plus 40.
	Female
)

// String returns "M" or "F"; the zero Gender yields "".
func (g Gender) String() string {
	switch g {
	case Male:
		return "M"
	case Female:
		return "F"
	}
	return ""
}
