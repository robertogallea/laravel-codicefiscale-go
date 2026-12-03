package codicefiscale

import (
	"iter"
	"math/bits"
	"slices"
	"strings"
)

// OmocodiaPositionIndexes lists the seven omocodia-eligible positions
// (0-indexed within the 16-character code): the year digits, the day digits
// and the last three digits of the birthplace code. The birthplace code's
// prefix letter is never replaced.
var OmocodiaPositionIndexes = [7]int{6, 7, 9, 10, 12, 13, 14}

const omocodiaLetters = "LMNPQRSTUV"

func letterToDigit(b byte) (byte, bool) {
	i := strings.IndexByte(omocodiaLetters, b)
	if i < 0 {
		return 0, false
	}
	return '0' + byte(i), true
}

// OmocodiaPositions is a subset of the seven OmocodiaPositionIndexes. Bit i
// (least significant first) stands for OmocodiaPositionIndexes[i], so bit 0
// is position 6 and bit 6 is position 14. The zero value is the empty set.
type OmocodiaPositions uint8

const (
	// NoOmocodiaPositions substitutes nothing: the canonical form.
	NoOmocodiaPositions OmocodiaPositions = 0
	// AllOmocodiaPositions substitutes all seven positions.
	AllOmocodiaPositions OmocodiaPositions = 0b111_1111
)

// OmocodiaPositionsFromBits builds a set from a bit mask; ok is false if
// bits above the seventh are set.
func OmocodiaPositionsFromBits(b uint8) (p OmocodiaPositions, ok bool) {
	if b > uint8(AllOmocodiaPositions) {
		return 0, false
	}
	return OmocodiaPositions(b), true
}

// OmocodiaPositionsFromIndexes builds a set from code positions (0-indexed,
// each one of OmocodiaPositionIndexes); ok is false if any is not eligible.
func OmocodiaPositionsFromIndexes(positions ...int) (p OmocodiaPositions, ok bool) {
	for _, pos := range positions {
		bit := slices.Index(OmocodiaPositionIndexes[:], pos)
		if bit < 0 {
			return 0, false
		}
		p |= 1 << bit
	}
	return p, true
}

// Bits returns the bit mask; see the type documentation for the layout.
func (p OmocodiaPositions) Bits() uint8 { return uint8(p) }

// Contains reports whether the code position (0-indexed) is in the set.
func (p OmocodiaPositions) Contains(position int) bool {
	bit := slices.Index(OmocodiaPositionIndexes[:], position)
	return bit >= 0 && p&(1<<bit) != 0
}

// Len returns how many positions are in the set.
func (p OmocodiaPositions) Len() int { return bits.OnesCount8(uint8(p)) }

// IsEmpty reports whether the set is empty.
func (p OmocodiaPositions) IsEmpty() bool { return p == 0 }

// Indexes returns the code positions in the set, in ascending order.
func (p OmocodiaPositions) Indexes() []int {
	var out []int
	for bit, pos := range OmocodiaPositionIndexes {
		if p&(1<<bit) != 0 {
			out = append(out, pos)
		}
	}
	return out
}

// OmocodiaPositions returns the positions of c currently holding an
// omocodia letter.
func (c CodiceFiscale) OmocodiaPositions() OmocodiaPositions {
	var p OmocodiaPositions
	for bit, pos := range OmocodiaPositionIndexes {
		if _, ok := letterToDigit(c.s[pos]); ok {
			p |= 1 << bit
		}
	}
	return p
}

// OmocodiaLevel returns how many of the seven eligible positions are
// letter-substituted, from 0 (canonical) to 7. It is a count, not an
// ordinal: distinct combinations can share a count, so it never identifies
// one variant.
func (c CodiceFiscale) OmocodiaLevel() int { return c.OmocodiaPositions().Len() }

// Canonical returns the canonical form: no omocodia substitution, check
// character recomputed. Every one of a person's 128 codes shares it.
func (c CodiceFiscale) Canonical() CodiceFiscale { return c.OmocodiaVariant(NoOmocodiaPositions) }

// OmocodiaVariant returns the code of this person with exactly the given
// positions letter-substituted and a freshly computed check character. It
// works from any variant.
func (c CodiceFiscale) OmocodiaVariant(positions OmocodiaPositions) CodiceFiscale {
	b := []byte(c.s[:codeLength-1])
	for bit, pos := range OmocodiaPositionIndexes {
		digit := b[pos]
		if d, ok := letterToDigit(digit); ok {
			digit = d
		}
		if positions&(1<<bit) != 0 {
			digit = omocodiaLetters[digit-'0']
		}
		b[pos] = digit
	}
	return fromPrefix(b)
}

// OmocodiaVariants yields all 128 codes of this person, canonical first, in
// the order the PHP package yields them: counting up with the first eligible
// position (6) as the most significant bit and the last (14) as the least.
func (c CodiceFiscale) OmocodiaVariants() iter.Seq[CodiceFiscale] {
	return func(yield func(CodiceFiscale) bool) {
		for index := range 128 {
			p := OmocodiaPositions(bits.Reverse8(uint8(index)) >> 1)
			if !yield(c.OmocodiaVariant(p)) {
				return
			}
		}
	}
}

// IsEquivalentTo reports whether both codes share a canonical form, i.e.
// describe the same person-derived data regardless of omocodia or check
// character.
func (c CodiceFiscale) IsEquivalentTo(other CodiceFiscale) bool {
	return c.Canonical() == other.Canonical()
}
