package identifier

import (
	"unicode"
	"unicode/utf8"

	units "ltr8.io/unicode-units"
)

// A text is what the scans of the limits read: a string, or the octets of a read of a []byte,
// which are judged where they are, and copied to a string only once they pass the limits, which
// bound the copy to 32,768 bytes.
type text interface{ string | []byte }

// stringOf is the text as a string: a string itself, and the octets copied.
func stringOf[T text](t T) string {
	if s, ok := any(t).(string); ok {
		return s
	}
	return string(any(t).([]byte))
}

func decodeRune[T text](t T, i int) (rune, int) {
	if s, ok := any(t).(string); ok {
		return utf8.DecodeRuneInString(s[i:])
	}
	return utf8.DecodeRune(any(t).([]byte)[i:])
}

func longerThan[T text](t T, max int64) bool {
	if s, ok := any(t).(string); ok {
		return units.LongerThanCodePoints(s, max)
	}
	return units.LongerThanCodePointsBytes(any(t).([]byte), max)
}

func shorterThan(s string, min int64) bool { return units.ShorterThanCodePoints(s, min) }

// codePoints counts a value as its length is judged. Only a refusal handed to a caller's refusal
// counts it whole.
func codePoints(s string) int64 { return int64(units.CodePointsInString(s)) }

// limits judges a text by what comes before its form, in the order of docs/parser.md of the hub:
// its length in code points against the input ceiling; a byte that is part of no character,
// whatever the form would make of it; more than 30 marks in a row, in the text as it is given and
// under every form. It answers the refusal, or false where the text passes all three.
// ltr8-unicode-units counts the length, and reads no byte that the size settles: a text of at most
// the ceiling in bytes is not counted, and one of more than four times it is over it unread.
func limits[T text](t T, wantIndex bool) (reading, bool) {
	if longerThan(t, inputCeiling) {
		r := reading{refused: true, limit: LimitInputLength, bound: inputCeiling, index: -1}
		if wantIndex {
			r.index = ceilingIndex(t)
		}
		return r, true
	}
	if i := firstInvalid(t, wantIndex); i >= 0 {
		rule := RuleNotIdentifierCharacter
		if i == 0 {
			rule = RuleNotStartCharacter
		}
		return reading{refused: true, rule: rule, index: i, valueIndex: -1}, true
	}
	if first := marksInARow(t, wantIndex); first >= 0 {
		return reading{refused: true, limit: LimitMarksInARow, bound: maxMarksInARow, index: first}, true
	}
	return reading{}, false
}

// ceilingIndex is the byte where the code point that passes the input ceiling starts: the
// inputCeiling'th, counted from 0. The text holds more than that many, so the answer is in it.
func ceilingIndex[T text](t T) int {
	var i int
	var err error
	if s, ok := any(t).(string); ok {
		i, err = units.ByteIndexInString(s, inputCeiling)
	} else {
		i, err = units.ByteIndex(any(t).([]byte), inputCeiling)
	}
	if err != nil {
		panic("identifier: ltr8-unicode-units did not find a code point in a text that it counted past it")
	}
	return i
}

// marksInARow is the byte where the first run of more than 30 marks in a row starts in text, or -1
// where there is none, or 0 where there is one and wantIndex is false. The text is UTF-8, of at
// most 8,192 code points. It is counted as it is given, before any form, so it holds under every
// one.
//
// A mark is a code point of General_Category Mn, Mc or Me, and U+FF9E and U+FF9F, which NFKC makes
// the marks U+3099 and U+309A. A Default_Ignorable_Code_Point that is no mark neither counts nor
// ends a run, since NFKC_CASEFOLD takes it out. Anything else ends a run. The categories are the
// Go's, so they are of the Unicode that it carries. One pass, and no allocation.
func marksInARow[T text](text T, wantIndex bool) int {
	// A mark is not ASCII, and the first of them is of two bytes: a text of fewer bytes than 31 of
	// them holds no run to refuse.
	if len(text) < 2*(maxMarksInARow+1) {
		return -1
	}
	run, start := 0, 0
	for i := 0; i < len(text); {
		// Most of a text is ASCII, which ends a run: eight bytes of it are passed at a time.
		if i+8 <= len(text) && text[i]|text[i+1]|text[i+2]|text[i+3]|text[i+4]|text[i+5]|text[i+6]|text[i+7] < 0x80 {
			run = 0
			i += 8
			continue
		}
		r, size := rune(text[i]), 1
		if r >= 0x80 {
			r, size = decodeRune(text, i)
		}
		switch {
		case r < 0x80:
			run = 0
		case r < 0x300:
			// The first mark is U+0300. U+00AD, a soft hyphen, is the one default ignorable here.
			if r != 0xAD {
				run = 0
			}
		case isMarkOfARun(r):
			if run == 0 {
				start = i
			}
			run++
			if run > maxMarksInARow {
				if !wantIndex {
					return 0
				}
				return start
			}
		case run > 0 && !IsDefaultIgnorable(r):
			// A default ignorable that is no mark changes nothing, and none does at a count of 0.
			run = 0
		}
		i += size
	}
	return -1
}

// isMarkOfARun reports whether r counts one toward a run of marks.
func isMarkOfARun(r rune) bool {
	return r == 0xFF9E || r == 0xFF9F || unicode.IsMark(r)
}

// firstInvalid is the index of the first byte that is part of no UTF-8 character, or -1. The host
// judges whether there is one, and ltr8-unicode-units finds the place, which only a caller that
// wants the index asks for: a verdict makes no error. Its refusal holds the reason, the index and
// the length of the subpart and nothing of the text, and none of it is kept.
func firstInvalid[T text](t T, wantIndex bool) int {
	s, isString := any(t).(string)
	if !wantIndex {
		if isString && utf8.ValidString(s) || !isString && utf8.Valid(any(t).([]byte)) {
			return -1
		}
		return 0
	}
	var err error
	if isString {
		err = units.CheckString(s)
	} else {
		err = units.Check(any(t).([]byte))
	}
	if err == nil {
		return -1
	}
	refusal, ok := err.(*units.SyntaxError)
	if !ok {
		panic("identifier: ltr8-unicode-units refused a text with an error of no known kind")
	}
	return refusal.Index
}
