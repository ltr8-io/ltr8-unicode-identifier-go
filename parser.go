package identifier

import (
	"unicode"
	"unicode/utf8"

	units "ltr8.io/unicode-units"
)

// The lengths of a Parser, in code points of the value, which is the text in the profile's form.
const (
	// DefaultMaxLength is the greatest length of a value that a parser admits where none is set.
	DefaultMaxLength = 256
	// UpperMaxLength is the most that a parser can be made to admit: eight times the default.
	UpperMaxLength = 2048
)

// ParserOptions are the lengths of a Parser, in code points of the value: the text as the profile's
// form makes it, and not the text as it is given. A character counts one however many bytes it has.
// The zero value is a parser of every length from 0 to DefaultMaxLength.
//
// A text of more than 8,192 code points, or with more than 30 marks in a row, is refused whatever
// these are, before the form is asked of it.
type ParserOptions struct {
	// MinLength is the least length of a value: 0 or more, and no more than the greatest. 0 is
	// every length.
	MinLength int
	// MaxLength is the greatest length of a value, 1 to UpperMaxLength. 0 is the default,
	// DefaultMaxLength: it is a field of a struct that is 0 until it is set, so it is no length
	// that is refused, as it is in the other ports.
	MaxLength int
}

// A Parser reads a text to the identifier of its profile. It puts the text in the profile's form,
// judges the length of what that makes and then what it is, and answers it. It is immutable and
// keeps nothing of what it read, so any number of goroutines may share one. Two parsers of the same
// profile and lengths are ==. The zero Parser is of the plain profile and the default lengths.
//
// A parser has no text form: MarshalText and UnmarshalText answer an error, so that encoding/json
// does not write one as {} and lose it.
type Parser struct {
	profile Profile
	min     int32
	max     int32 // 0 stands for DefaultMaxLength.
}

// NewParser makes the parser of a profile. It answers an *OptionError where the options make no
// parser: MinLength below 0, MaxLength below 0 or above UpperMaxLength, or a MinLength above the
// greatest, set or by default, so that a MinLength of 257 takes a MaxLength too. The Parser beside
// an error is the zero one, which is the plain profile and not the one given.
func NewParser(profile Profile, o ParserOptions) (Parser, error) {
	switch {
	case o.MinLength < 0:
		return Parser{}, &OptionError{"MinLength", "is below 0"}
	case o.MaxLength < 0:
		return Parser{}, &OptionError{"MaxLength", "is below 1"}
	case o.MaxLength > UpperMaxLength:
		return Parser{}, &OptionError{"MaxLength", "is above 2048"}
	}
	max := o.MaxLength
	if max == 0 {
		max = DefaultMaxLength
	}
	if o.MinLength > max {
		return Parser{}, &OptionError{"MinLength", "is above MaxLength"}
	}
	p := Parser{profile: profile, min: int32(o.MinLength), max: int32(max)}
	if max == DefaultMaxLength {
		p.max = 0
	}
	return p, nil
}

// Profile is the profile the parser reads by.
func (p Parser) Profile() Profile { return p.profile }

// MinLength is the least length of a value that the parser admits, in code points.
func (p Parser) MinLength() int { return int(p.min) }

// MaxLength is the greatest length of a value that the parser admits, in code points.
func (p Parser) MaxLength() int {
	if p.max == 0 {
		return DefaultMaxLength
	}
	return int(p.max)
}

// MarshalText answers ErrNoText: a parser is made of options, and has no text.
func (Parser) MarshalText() ([]byte, error) { return nil, ErrNoText }

// UnmarshalText answers ErrNoText, as MarshalText does.
func (*Parser) UnmarshalText([]byte) error { return ErrNoText }

// reading is what a parser answers of a text, before it is made an error: no refusal, or why.
type reading struct {
	value      string
	refused    bool
	length     bool  // A refusal of a length: constraint.
	limit      Limit // A refusal of a limit, at index, when it is not "".
	constraint Constraint
	bound      int
	rule       Rule
	index      int
}

// read judges a text in the order of docs/parser.md of the hub: its length in code points against
// the input ceiling; a byte that is part of no character, whatever the form would make of it; more
// than 30 marks in a row, in the text as it is given and under every form; the form, once; the
// value's length against MinLength, then MaxLength; and the value, as Profile.Violation judges a
// text. ltr8-unicode-units counts the lengths, and reads no byte that the size settles: a text of
// at most the ceiling in bytes is not counted, and one of more than four times it is over it
// unread.
func (p Parser) read(text string, wantIndex bool) reading {
	if units.LongerThanCodePoints(text, inputCeiling) {
		r := reading{refused: true, limit: LimitInputLength, index: -1}
		if wantIndex {
			r.index = ceilingIndex(text)
		}
		return r
	}
	if i := firstInvalid(text, wantIndex); i >= 0 {
		rule := RuleNotIdentifierCharacter
		if i == 0 {
			rule = RuleNotStartCharacter
		}
		return reading{refused: true, rule: rule, index: i}
	}
	if first := marksInARow(text, wantIndex); first >= 0 {
		return reading{refused: true, limit: LimitMarksInARow, index: first}
	}
	value := p.profile.norm.Apply(text)
	if p.min > 0 && units.ShorterThanCodePoints(value, int64(p.min)) {
		return reading{refused: true, length: true, constraint: MinLength, bound: int(p.min)}
	}
	if max := p.MaxLength(); units.LongerThanCodePoints(value, int64(max)) {
		return reading{refused: true, length: true, constraint: MaxLength, bound: max}
	}
	if value == "" {
		return reading{refused: true, rule: RuleEmpty}
	}
	if v, bad := p.profile.judge(value); bad {
		index := v.Index
		if wantIndex && value != text {
			// The index is into the text the caller wrote, and the form moved the character: the
			// text's own place of the value's character is found by the form of its prefixes.
			index = writtenIndex(text, p.profile.norm, value, index)
		}
		return reading{refused: true, rule: v.Rule, index: index}
	}
	return reading{value: value}
}

// ceilingIndex is the byte where the code point that passes the input ceiling starts: the
// inputCeiling'th, counted from 0. The text holds more than that many, so the answer is in it.
func ceilingIndex(text string) int {
	i, err := units.ByteIndexInString(text, inputCeiling)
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
func marksInARow(text string, wantIndex bool) int {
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
			r, size = utf8.DecodeRuneInString(text[i:])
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
func firstInvalid(text string, wantIndex bool) int {
	if !wantIndex {
		if utf8.ValidString(text) {
			return -1
		}
		return 0
	}
	err := units.CheckString(text)
	if err == nil {
		return -1
	}
	refusal, ok := err.(*units.SyntaxError)
	if !ok {
		panic("identifier: ltr8-unicode-units refused a text with an error of no known kind")
	}
	return refusal.Index
}

// Parse reads text to the identifier it is: the text in the profile's form, which is the text
// itself where it is in the form already. It answers a *LimitError for a text of more than 8,192
// code points or with more than 30 marks in a row, a *ConstraintError for a value whose length the
// parser declines, and a *SyntaxError for a text that is no identifier, with the zero string. A
// byte that is part of no UTF-8 character is refused, as a lone surrogate is, at its first byte:
// NOT_START_CHARACTER at 0, and NOT_IDENTIFIER_CHARACTER after that.
//
// That a text reads does not say that it is an identifier as it stands: a profile in NFC reads
// U+0045 U+0301, which Profile.Violation refuses. A caller who compares or keeps a name uses the
// value and never the text. A caller that holds bytes writes Parse(string(b)).
func (p Parser) Parse(text string) (string, error) {
	r := p.read(text, true)
	switch {
	case !r.refused:
		return r.value, nil
	case r.limit == LimitInputLength:
		return "", &LimitError{Limit: LimitInputLength, Bound: inputCeiling, Index: r.index}
	case r.limit == LimitMarksInARow:
		return "", &LimitError{Limit: LimitMarksInARow, Bound: maxMarksInARow, Index: r.index}
	case r.length:
		return "", &ConstraintError{Constraint: r.constraint, Bound: r.bound}
	}
	return "", &SyntaxError{Rule: r.rule, Index: r.index}
}

// Valid reports whether Parse of text answers no error. It allocates nothing for a text that the
// form leaves as it is.
func (p Parser) Valid(text string) bool { return !p.read(text, false).refused }
