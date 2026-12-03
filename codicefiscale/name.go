package codicefiscale

import (
	"strings"
	"unicode"
)

// A NameNormalizer turns a name as a person typed it (accents, apostrophes,
// mixed case, extra whitespace) into the plain upper-case A-Z form NameEncoder
// expects.
type NameNormalizer interface {
	Normalize(name string) string
}

// ItalianNameNormalizer is the default NameNormalizer, exactly as PHP's: trim,
// upper-case with Unicode full case mapping (so ß becomes SS), fold the Latin
// diacritics of PHP's LatinDiacritics table (À-Å, È-Ë, Ì-Ï, Ò-Ö, Ù-Ü, Ç, Ñ,
// Ý) to their plain letter, then drop everything that is not A-Z: spaces,
// apostrophes, hyphens, digits, other scripts and any other accent.
type ItalianNameNormalizer struct{}

// fullUpperASCII lists the characters whose full (multi-letter) upper-case
// mapping contains A-Z letters but whose simple mapping, the only one Go's
// unicode package offers, does not. PHP's mb_strtoupper applies the full one.
// Their other, non-ASCII output (combining marks, modifier letters) is dropped
// by the A-Z filter anyway.
var fullUpperASCII = map[rune]string{
	'ß': "SS", 'ŉ': "N", 'ǰ': "J", 'ẖ': "H", 'ẗ': "T", 'ẘ': "W", 'ẙ': "Y", 'ẚ': "A",
	'ﬀ': "FF", 'ﬁ': "FI", 'ﬂ': "FL", 'ﬃ': "FFI", 'ﬄ': "FFL", 'ﬅ': "ST", 'ﬆ': "ST",
}

func foldDiacritic(r rune) rune {
	switch r {
	case 'À', 'Á', 'Â', 'Ã', 'Ä', 'Å':
		return 'A'
	case 'È', 'É', 'Ê', 'Ë':
		return 'E'
	case 'Ì', 'Í', 'Î', 'Ï':
		return 'I'
	case 'Ò', 'Ó', 'Ô', 'Õ', 'Ö':
		return 'O'
	case 'Ù', 'Ú', 'Û', 'Ü':
		return 'U'
	case 'Ç':
		return 'C'
	case 'Ñ':
		return 'N'
	case 'Ý':
		return 'Y'
	}
	return r
}

// Normalize implements NameNormalizer. The result only holds A-Z.
func (ItalianNameNormalizer) Normalize(name string) string {
	var b strings.Builder
	emit := func(r rune) {
		if r = foldDiacritic(r); r >= 'A' && r <= 'Z' {
			b.WriteRune(r)
		}
	}
	// PHP's trim only removes ASCII whitespace and NUL, all of which the A-Z
	// filter drops anyway, so trimming needs no code.
	for _, r := range name {
		if s, ok := fullUpperASCII[r]; ok {
			for _, u := range s {
				emit(u)
			}
			continue
		}
		emit(unicode.ToUpper(r))
	}
	return b.String()
}

const vowels = "AEIOU"

// NameEncoder encodes an already-normalized (upper-case A-Z only) surname or
// first name into its three-letter code. Run a NameNormalizer first.
type NameEncoder struct{}

func consonantsOf(normalized string) []byte {
	var out []byte
	for i := range len(normalized) {
		if c := normalized[i]; c >= 'A' && c <= 'Z' && strings.IndexByte(vowels, c) < 0 {
			out = append(out, c)
		}
	}
	return out
}

// pad completes code to three letters with the vowels of normalized, then X.
func pad(code []byte, normalized string) string {
	for i := 0; i < len(normalized) && len(code) < 3; i++ {
		if strings.IndexByte(vowels, normalized[i]) >= 0 {
			code = append(code, normalized[i])
		}
	}
	for len(code) < 3 {
		code = append(code, 'X')
	}
	return string(code)
}

// SurnameCode is the first three consonants of the surname, padded with
// vowels and then X.
func (NameEncoder) SurnameCode(normalizedSurname string) string {
	c := consonantsOf(normalizedSurname)
	return pad(c[:min(len(c), 3)], normalizedSurname)
}

// NameCode is all the consonants of the first name when there are three or
// fewer, otherwise the first, third and fourth; padded with vowels and then X.
func (NameEncoder) NameCode(normalizedName string) string {
	c := consonantsOf(normalizedName)
	if len(c) > 3 {
		c = []byte{c[0], c[2], c[3]}
	}
	return pad(c, normalizedName)
}
