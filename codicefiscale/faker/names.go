package faker

import "strings"

var maleFirstNames = []string{
	"MARCO", "LUCA", "GIOVANNI", "ANDREA", "FRANCESCO", "ALESSANDRO", "MATTEO", "LORENZO",
	"DAVIDE", "SIMONE", "STEFANO", "PAOLO", "ROBERTO", "GIUSEPPE", "ANTONIO", "RICCARDO",
}

var femaleFirstNames = []string{
	"MARIA", "ANNA", "GIULIA", "FRANCESCA", "SARA", "LAURA", "CHIARA", "ELENA",
	"MARTINA", "VALENTINA", "ALESSIA", "ELISA", "PAOLA", "SILVIA", "GIORGIA", "ROBERTA",
}

var lastNames = []string{
	"ROSSI", "RUSSO", "FERRARI", "ESPOSITO", "BIANCHI", "ROMANO", "COLOMBO", "RICCI",
	"MARINO", "GRECO", "BRUNO", "GALLO", "CONTI", "DE LUCA", "MANCINI", "COSTA",
	"GIORDANO", "RIZZO", "LOMBARDI", "MORETTI",
}

const vowels = "AEIOU"

// split returns the consonants and the vowels of an upper-case name, in
// order, ignoring every other character.
func split(name string) (consonants, vowelLetters string) {
	var c, v strings.Builder
	for i := range len(name) {
		switch ch := name[i]; {
		case ch < 'A' || ch > 'Z':
		case strings.IndexByte(vowels, ch) >= 0:
			v.WriteByte(ch)
		default:
			c.WriteByte(ch)
		}
	}
	return c.String(), v.String()
}

func pad3(s string) string { return (s + "XXX")[:3] }

func surnameCode(name string) string {
	c, v := split(name)
	return pad3(c + v)
}

func nameCode(name string) string {
	c, v := split(name)
	if len(c) >= 4 {
		return string([]byte{c[0], c[2], c[3]})
	}
	return pad3(c + v)
}
