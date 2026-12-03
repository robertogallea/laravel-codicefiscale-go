package codicefiscale

import (
	"strings"
	"unicode"
)

// NormalizePlaceName normalizes a birthplace name for searching, as the PHP
// package does: it upper-cases, folds Latin diacritics to plain letters,
// drops every character that is not A-Z, an apostrophe or a space, then
// collapses runs of spaces and trims. Word and apostrophe boundaries are
// kept, so L'Aquila stays distinct from Laquila.
func NormalizePlaceName(name string) string {
	var out strings.Builder
	out.Grow(len(name))
	pendingSpace := false
	emit := func(c rune) {
		switch {
		case c == ' ':
			pendingSpace = out.Len() > 0
		case c >= 'A' && c <= 'Z', c == '\'':
			if pendingSpace {
				out.WriteByte(' ')
				pendingSpace = false
			}
			out.WriteRune(c)
		}
	}
	for _, r := range name {
		if full, ok := fullUppercase[r]; ok {
			for _, c := range full {
				emit(c)
			}
			continue
		}
		emit(fold(unicode.ToUpper(r)))
	}
	return out.String()
}

// fullUppercase holds the characters whose full (multi-letter) upper-case
// mapping, which PHP's mb_strtoupper applies, differs from Go's simple one,
// reduced to the letters A-Z that survive normalization.
var fullUppercase = map[rune]string{
	'ß': "SS", 'ﬀ': "FF", 'ﬁ': "FI", 'ﬂ': "FL",
	'ﬃ': "FFI", 'ﬄ': "FFL", 'ﬅ': "ST", 'ﬆ': "ST",
	'ŉ': "N", 'ǰ': "J", 'ẖ': "H", 'ẗ': "T",
	'ẘ': "W", 'ẙ': "Y", 'ẚ': "A",
}

// fold maps PHP's LatinDiacritics table (upper-case only, as it is applied
// after upper-casing) to plain letters.
func fold(c rune) rune {
	switch c {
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
	return c
}
