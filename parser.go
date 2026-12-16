package identifier

import (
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
// A text of more than 8,192 code points is refused whatever these are, before the form is asked of
// it.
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
	length     bool // A refusal of a length: constraint.
	limit      bool // A refusal of a limit: the input ceiling, at index.
	constraint Constraint
	bound      int
	rule       Rule
	index      int
	inForm     bool
}

// read judges a text in the order of docs/parser.md of the hub: its length in code points against
// the input ceiling; a byte that is part of no character, whatever the form would make of it; the
// form, once; the value's length against MinLength, then MaxLength; and the value, as
// Profile.Violation judges a text. ltr8-unicode-units counts the lengths, and reads no byte that
// the size settles: a text of at most the ceiling in bytes is not counted, and one of more than
// four times it is over it unread.
func (p Parser) read(text string, wantIndex bool) reading {
	if units.LongerThanCodePoints(text, inputCeiling) {
		r := reading{refused: true, limit: true, index: -1}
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
	value := p.profile.norm.Apply(text)
	if p.min > 0 && units.ShorterThanCodePoints(value, int64(p.min)) {
		return reading{refused: true, length: true, constraint: MinLength, bound: int(p.min)}
	}
	if max := p.MaxLength(); units.LongerThanCodePoints(value, int64(max)) {
		return reading{refused: true, length: true, constraint: MaxLength, bound: max}
	}
	if value == "" {
		return reading{refused: true, rule: RuleEmpty, inForm: value != text}
	}
	if v, bad := p.profile.judge(value); bad {
		return reading{refused: true, rule: v.Rule, index: v.Index, inForm: value != text}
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
// itself where it is in the form already. It answers a *LimitError for a text of more than
// 8,192 code points, a *ConstraintError for a value whose length the parser declines, and a
// *SyntaxError for a text that is no identifier, with the zero string. A byte that is part of no
// UTF-8 character is refused, as a lone surrogate is, at its first byte: NOT_START_CHARACTER at 0,
// and NOT_IDENTIFIER_CHARACTER after that.
//
// That a text reads does not say that it is an identifier as it stands: a profile in NFC reads
// U+0045 U+0301, which Profile.Violation refuses. A caller who compares or keeps a name uses the
// value and never the text. A caller that holds bytes writes Parse(string(b)).
func (p Parser) Parse(text string) (string, error) {
	r := p.read(text, true)
	switch {
	case !r.refused:
		return r.value, nil
	case r.limit:
		return "", &LimitError{Limit: LimitInputLength, Bound: inputCeiling, Index: r.index}
	case r.length:
		return "", &ConstraintError{Constraint: r.constraint, Bound: r.bound}
	}
	return "", &SyntaxError{Rule: r.rule, Index: r.index, InForm: r.inForm}
}

// Valid reports whether Parse of text answers no error. It allocates nothing for a text that the
// form leaves as it is.
func (p Parser) Valid(text string) bool { return !p.read(text, false).refused }
