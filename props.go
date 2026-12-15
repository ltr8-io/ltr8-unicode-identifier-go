package identifier

import (
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// The joiners of UTS #39, Section 3.1.1.1.
const (
	// ZWNJ is U+200C ZERO WIDTH NON-JOINER.
	ZWNJ rune = 0x200C
	// ZWJ is U+200D ZERO WIDTH JOINER.
	ZWJ rune = 0x200D
)

// valid reports whether r is a code point, 0 to U+10FFFF. A value that is not has none of the
// properties here, as `unicode`'s functions answer of it.
func valid(r rune) bool { return 0 <= r && r <= unicode.MaxRune }

// assigned reports whether the Go running the program assigns r: whether its General_Category is
// anything but Cn there. A surrogate is Cs, and assigned.
func assigned(r rune) bool { return !unicode.Is(unicode.Cn, r) }

// isInvalidByte reports whether decoding gave a byte that is part of no UTF-8 character.
func isInvalidByte(r rune, size int) bool { return r == utf8.RuneError && size == 1 }

// IsIDStart reports whether r is ID_Start: UAX #31's letters, letter numbers and Other_ID_Start,
// less Pattern_Syntax and Pattern_White_Space. It is the Go's answer, from `unicode`'s tables, so it
// is of the Unicode that the Go carries.
func IsIDStart(r rune) bool {
	if r < 0x80 {
		return 'a' <= r|0x20 && r|0x20 <= 'z'
	}
	return (unicode.IsLetter(r) || unicode.Is(unicode.Nl, r) || unicode.Is(unicode.Other_ID_Start, r)) &&
		!unicode.Is(unicode.Pattern_Syntax, r) && !unicode.Is(unicode.Pattern_White_Space, r)
}

// IsIDContinue reports whether r is ID_Continue: ID_Start, marks that are nonspacing or spacing,
// decimal numbers, connector punctuation and Other_ID_Continue, less Pattern_Syntax and
// Pattern_White_Space. It is the Go's answer, from `unicode`'s tables. On a Go of Unicode 15.0
// U+200C, U+200D, U+30FB and U+FF65 are not ID_Continue, since Other_ID_Continue gained them at 15.1.
func IsIDContinue(r rune) bool {
	if r < 0x80 {
		return r >= 0 && (r == '_' || '0' <= r && r <= '9' || 'a' <= r|0x20 && r|0x20 <= 'z')
	}
	if IsIDStart(r) {
		return true
	}
	return unicode.In(r, unicode.Mn, unicode.Mc, unicode.Nd, unicode.Pc, unicode.Other_ID_Continue) &&
		!unicode.Is(unicode.Pattern_Syntax, r) && !unicode.Is(unicode.Pattern_White_Space, r)
}

// IsXIDStart reports whether r is XID_Start: ID_Start where the character's NFKC form is an
// ID_Start character and then ID_Continue characters only (UAX #31, Section 5.1). U+005F is none.
func IsXIDStart(r rune) bool {
	if r < 0x80 {
		return IsIDStart(r)
	}
	return IsIDStart(r) && closedUnderNFKC(r, true)
}

// IsXIDContinue reports whether r is XID_Continue: ID_Continue where the character's NFKC form is
// ID_Continue characters only (UAX #31, Section 5.1). On a Go of Unicode 15.0 U+200C, U+200D, U+30FB
// and U+FF65 are not.
func IsXIDContinue(r rune) bool {
	if r < 0x80 {
		return IsIDContinue(r)
	}
	return IsIDContinue(r) && closedUnderNFKC(r, false)
}

// closedUnderNFKC reports whether the NFKC form of r is made of ID_Continue characters, the first an
// ID_Start one where first says so. A character that has no compatibility decomposition is its own
// form.
//
// The form is asked of the characters' own bytes, in an array on the stack.
func closedUnderNFKC(r rune, first bool) bool {
	var in [utf8.UTFMax]byte
	n := utf8.EncodeRune(in[:], r)
	if norm.NFKC.Properties(in[:n]).Decomposition() == nil {
		return true
	}
	var buf [64]byte
	out := norm.NFKC.Append(buf[:0], in[:n]...)
	for i := 0; i < len(out); {
		c, size := utf8.DecodeRune(out[i:])
		if i == 0 && first {
			if !IsIDStart(c) {
				return false
			}
		} else if !IsIDContinue(c) {
			return false
		}
		i += size
	}
	return true
}

// IsDefaultIgnorable reports whether r is Default_Ignorable_Code_Point, which holds code points that
// no version assigns yet, by design. It is the Go's answer, from `unicode`'s tables.
func IsDefaultIgnorable(r rune) bool {
	if r >= 0xFFF9 && r <= 0xFFFB || r >= 0x13430 && r <= 0x13440 {
		return false
	}
	return (unicode.Is(unicode.Other_Default_Ignorable_Code_Point, r) || unicode.Is(unicode.Cf, r) ||
		unicode.Is(unicode.Variation_Selector, r)) &&
		!unicode.Is(unicode.White_Space, r) && !unicode.Is(unicode.Prepended_Concatenation_Mark, r)
}

// IsWhitespace reports whether r is White_Space: U+0085 and the no-break spaces are, and U+001C to
// U+001F are not.
func IsWhitespace(r rune) bool { return unicode.Is(unicode.White_Space, r) }

// IsPatternWhitespace reports whether r is Pattern_White_Space, which Unicode's stability policy
// fixes at 11 code points.
func IsPatternWhitespace(r rune) bool { return unicode.Is(unicode.Pattern_White_Space, r) }

// A JoiningType is a value of Joining_Type. Its zero value is NonJoining, which most code points
// have.
type JoiningType uint8

// The joining types.
const (
	NonJoining JoiningType = iota
	JoinCausing
	DualJoining
	LeftJoining
	RightJoining
	Transparent
)

var joiningNames = [...]string{"NON_JOINING", "JOIN_CAUSING", "DUAL_JOINING", "LEFT_JOINING", "RIGHT_JOINING", "TRANSPARENT"}

// String is the name of the type, "DUAL_JOINING".
func (t JoiningType) String() string {
	if int(t) < len(joiningNames) {
		return joiningNames[t]
	}
	return "JoiningType(" + itoa(int(t)) + ")"
}

// JoiningTypeOf is the Joining_Type of r, by ArabicShaping.txt of Unicode 18.0 for the code points
// that the Go's Unicode assigns. A code point the file does not list is Transparent where its
// General_Category is Mn, Me or Cf, and NonJoining otherwise.
func JoiningTypeOf(r rune) JoiningType {
	if !valid(r) {
		return NonJoining
	}
	if v, ok := searchValues(joiningSpans[:], r); ok {
		if !assigned(r) {
			return NonJoining
		}
		return JoiningType(v)
	}
	if unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf) {
		return Transparent
	}
	return NonJoining
}

// combiningClass is the Canonical_Combining_Class of r, from the normalization tables of the Go's
// Unicode.
func combiningClass(r rune) uint8 {
	if r < 0x300 {
		return 0
	}
	var in [utf8.UTFMax]byte
	n := utf8.EncodeRune(in[:], r)
	return norm.NFD.Properties(in[:n]).CCC()
}

// IsVirama reports whether r has Canonical_Combining_Class 9. It is of the Unicode that the Go
// carries, as its normalization is.
func IsVirama(r rune) bool {
	if !valid(r) || r >= 0xD800 && r <= 0xDFFF {
		return false
	}
	return combiningClass(r) == 9
}

// isVowelDependent reports whether r is Indic_Syllabic_Category=Vowel_Dependent, for the code
// points that the Go's Unicode assigns.
func isVowelDependent(r rune) bool {
	return valid(r) && searchSpans(vowelDependentSpans[:], r) && assigned(r)
}

// A BidiClass is a value of Bidi_Class. Its zero value is LeftToRight, the class of most code
// points.
type BidiClass uint8

// String is the long name of the class, "Right_To_Left".
func (c BidiClass) String() string {
	if int(c) < len(bidiNames) {
		return bidiNames[c]
	}
	return "BidiClass(" + itoa(int(c)) + ")"
}

// BidiClassOf is the Bidi_Class of r, by DerivedBidiClass.txt of Unicode 18.0 for the code points
// that the Go's Unicode assigns. One that the Go does not assign, and 18.0 does, has the class of the
// last @missing line that covers it. Nine characters have the class that their version had, where
// the Go's Unicode is older than the version that changed it: U+1171E, U+1D6C1, U+1D6FB, U+1D735,
// U+1D76F and U+1D7A9 before 16.0, and U+1B3A, U+1B3C and U+1B42 before 18.0.
func BidiClassOf(r rune) BidiClass {
	if !valid(r) {
		return LeftToRight
	}
	v, ok := searchValues16(bidiSpans[:], r)
	if !ok {
		return LeftToRight
	}
	class := BidiClass(v & 31)
	if v>>10&1 == 1 && !assigned(r) {
		return BidiClass(v >> 5 & 31)
	}
	switch r {
	case 0x1171E:
		if hostBefore(16, 0) {
			return bidiClassNamed("Nonspacing_Mark")
		}
	case 0x1D6C1, 0x1D6FB, 0x1D735, 0x1D76F, 0x1D7A9:
		if hostBefore(16, 0) {
			return LeftToRight
		}
	case 0x1B3A, 0x1B3C, 0x1B42:
		if hostBefore(18, 0) {
			return bidiClassNamed("Nonspacing_Mark")
		}
	}
	return class
}

func bidiClassNamed(name string) BidiClass {
	for i, n := range bidiNames {
		if n == name {
			return BidiClass(i)
		}
	}
	panic("identifier: no bidirectional class " + name)
}
