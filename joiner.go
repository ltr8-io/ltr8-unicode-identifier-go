package identifier

import (
	"unicode"
	"unicode/utf8"
)

// JoinerPermitted reports whether the U+200C or U+200D at byte index of text stands where UTS #39,
// Section 3.1.1.1 permits it. The text is in NFC, which is the caller's to see to. Any other
// character at the index is not permitted, nor is a byte that is part of no character, and an index
// that is inside a character is the same as one at a byte that is no character. An index outside
// the text panics, as indexing a string does.
//
// The contexts are A1 for U+200C, `$LJ $T* ZWNJ $T* $RJ`, A2, `$L $M* $V $M1* ZWNJ $M1* $L`, and B
// for U+200D, `$L $M* $V $M1* ZWJ (?!$D)`, each of the characters of one script, Common and
// Inherited aside. UTS #39 took the second `$T*` out of A1 at 18.0, and this library answers by the
// older rule at every version.
func JoinerPermitted(text string, index int) bool {
	_ = text[index]
	r, size := utf8.DecodeRuneInString(text[index:])
	if isInvalidByte(r, size) {
		return false
	}
	switch r {
	case ZWNJ:
		return contextA1(text, index, size) || contextA2(text, index, size)
	case ZWJ:
		return contextB(text, index, size)
	}
	return false
}

func lastRune(text string, end int) (rune, int) { return utf8.DecodeLastRuneInString(text[:end]) }

func isLetter(r rune) bool { return unicode.IsLetter(r) }

func isNonspacingMark(r rune) bool { return unicode.Is(unicode.Mn, r) }

// contextA1: a Left- or Dual-Joining character, Transparent characters, the ZWNJ, Transparent
// characters, and a Right- or Dual-Joining character.
func contextA1(text string, index, size int) bool {
	start := index
	for start > 0 {
		r, n := lastRune(text, start)
		if isInvalidByte(r, n) || JoiningTypeOf(r) != Transparent {
			break
		}
		start -= n
	}
	if start == 0 {
		return false
	}
	before, n := lastRune(text, start)
	if isInvalidByte(before, n) {
		return false
	}
	if t := JoiningTypeOf(before); t != DualJoining && t != LeftJoining {
		return false
	}
	start -= n
	end := index + size
	for end < len(text) {
		r, n := utf8.DecodeRuneInString(text[end:])
		if isInvalidByte(r, n) || JoiningTypeOf(r) != Transparent {
			break
		}
		end += n
	}
	if end == len(text) {
		return false
	}
	after, n := utf8.DecodeRuneInString(text[end:])
	if isInvalidByte(after, n) {
		return false
	}
	if t := JoiningTypeOf(after); t != DualJoining && t != RightJoining {
		return false
	}
	return oneScript(text[start : end+n])
}

// conjunctStart finds where `$L $M* $V $M1*` ends at index, and so where the Letter that begins it
// stands. The run of nonspacing marks before the index is tried at every split, as a regular
// expression would backtrack, and where two splits are possible the sequence is the same.
func conjunctStart(text string, index int) (int, bool) {
	// run is where the nonspacing marks before the index begin, and marks where the last of them
	// that has a combining class begins.
	run := index
	for run > 0 {
		r, n := lastRune(text, run)
		if isInvalidByte(r, n) || !isNonspacingMark(r) {
			break
		}
		run -= n
	}
	marks := index
	for marks > run {
		r, n := lastRune(text, marks)
		if combiningClass(r) == 0 {
			break
		}
		marks -= n
	}
	// The Virama is among the marks that have a class, and every Mn before it is `$M*`.
	for at := marks; at < index; {
		r, n := utf8.DecodeRuneInString(text[at:])
		if IsVirama(r) {
			if before, n := lastRune(text, run); run > 0 && !isInvalidByte(before, n) && isLetter(before) {
				return run - n, true
			}
			break
		}
		at += n
	}
	// Or the Virama stands before the run, itself no nonspacing mark, and the run is all marks that
	// have a class.
	if marks == run && run > 0 {
		v, n := lastRune(text, run)
		if !isInvalidByte(v, n) && IsVirama(v) {
			at := run - n
			for at > 0 {
				r, n := lastRune(text, at)
				if isInvalidByte(r, n) || !isNonspacingMark(r) {
					break
				}
				at -= n
			}
			if at > 0 {
				if before, n := lastRune(text, at); !isInvalidByte(before, n) && isLetter(before) {
					return at - n, true
				}
			}
		}
	}
	return 0, false
}

// contextA2: a Letter, nonspacing marks, a Virama, marks that have a class, the ZWNJ, marks that
// have a class, and a Letter.
func contextA2(text string, index, size int) bool {
	start, ok := conjunctStart(text, index)
	if !ok {
		return false
	}
	end := index + size
	for end < len(text) {
		r, n := utf8.DecodeRuneInString(text[end:])
		if isInvalidByte(r, n) || !isNonspacingMark(r) || combiningClass(r) == 0 {
			break
		}
		end += n
	}
	if end == len(text) {
		return false
	}
	after, n := utf8.DecodeRuneInString(text[end:])
	if isInvalidByte(after, n) || !isLetter(after) {
		return false
	}
	return oneScript(text[start : end+n])
}

// contextB: the same before the ZWJ, and no character of Indic_Syllabic_Category=Vowel_Dependent
// after it.
func contextB(text string, index, size int) bool {
	start, ok := conjunctStart(text, index)
	if !ok {
		return false
	}
	if end := index + size; end < len(text) {
		after, n := utf8.DecodeRuneInString(text[end:])
		if !isInvalidByte(after, n) && isVowelDependent(after) {
			return false
		}
	}
	return oneScript(text[start : index+size])
}

// oneScript reports whether the characters of text are of one script, Common and Inherited aside.
func oneScript(text string) bool {
	var first uint8
	seen := false
	for _, r := range text {
		id := scriptIDOf(r)
		if id == scriptCommon || id == scriptInherited {
			continue
		}
		if seen && id != first {
			return false
		}
		first, seen = id, true
	}
	return true
}
