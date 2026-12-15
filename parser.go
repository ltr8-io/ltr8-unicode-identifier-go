package identifier

import "unicode/utf8"

// The lengths of a Parser, in bytes of the text's UTF-8.
const (
	// DefaultMaxLength is the greatest length of a text that a parser admits where none is set.
	DefaultMaxLength = 256
	// UpperMaxLength is the most that a parser can be made to admit: eight times the default.
	UpperMaxLength = 2048
)

// ParserOptions are the lengths of a Parser, in bytes of the text's UTF-8 as it is given, before it
// is put in the profile's form. A lone surrogate, which has no UTF-8, counts three, and a Go string
// holds its three bytes. The zero value is a parser of every length from 0 to DefaultMaxLength.
type ParserOptions struct {
	// MinLength is the least length of a text: 0 or more, and no more than the greatest. 0 is every
	// length.
	MinLength int
	// MaxLength is the greatest length of a text, 1 to UpperMaxLength. 0 is the default,
	// DefaultMaxLength: it is a field of a struct that is 0 until it is set, so it is no length
	// that is refused, as it is in the other ports.
	MaxLength int
}

// A Parser reads a text to the identifier of its profile. It puts the text in the profile's form,
// judges what that makes, and answers it. It is immutable and keeps nothing of what it read, so any
// number of goroutines may share one. Two parsers of the same profile and lengths are ==. The zero
// Parser is of the plain profile and the default lengths.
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

// MinLength is the least length of a text that the parser admits, in bytes.
func (p Parser) MinLength() int { return int(p.min) }

// MaxLength is the greatest length of a text that the parser admits, in bytes.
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
	length     bool // A refusal of a length: constraint and limit.
	constraint Constraint
	limit      int
	rule       Rule
	index      int
	hasValue   bool
}

// read judges a text in the order of docs/parser.md of the hub: its length against MinLength, then
// MaxLength; a byte that is part of no character, whatever the form would make of it; the form,
// once; and the value that makes as Profile.Violation judges a text.
func (p Parser) read(text string) reading {
	if len(text) < int(p.min) {
		return reading{refused: true, length: true, constraint: MinLength, limit: int(p.min)}
	}
	if max := p.MaxLength(); len(text) > max {
		return reading{refused: true, length: true, constraint: MaxLength, limit: max}
	}
	if i := firstInvalid(text); i >= 0 {
		rule := RuleNotIdentifierCharacter
		if i == 0 {
			rule = RuleNotStartCharacter
		}
		return reading{refused: true, rule: rule, index: i}
	}
	value := p.profile.norm.Apply(text)
	if value == "" {
		return reading{refused: true, rule: RuleEmpty, hasValue: value != text, value: value}
	}
	if v, bad := p.profile.judge(value); bad {
		r := reading{refused: true, rule: v.Rule, index: v.Index}
		if value != text {
			r.value, r.hasValue = value, true
		}
		return r
	}
	return reading{value: value}
}

// firstInvalid is the index of the first byte that is part of no UTF-8 character, or -1.
func firstInvalid(text string) int {
	if utf8.ValidString(text) {
		return -1
	}
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		if isInvalidByte(r, size) {
			return i
		}
		i += size
	}
	return -1
}

// Parse reads text to the identifier it is: the text in the profile's form, which is the text
// itself where it is in the form already. It answers a *ConstraintError for a length the parser
// declines, and a *ParseError for a text that is no identifier, with the zero string. A byte that
// is part of no UTF-8 character is refused, as a lone surrogate is, at its first byte:
// NOT_START_CHARACTER at 0, and NOT_IDENTIFIER_CHARACTER after that.
//
// That a text reads does not say that it is an identifier as it stands: a profile in NFC reads
// U+0045 U+0301, which Profile.Violation refuses. A caller who compares or keeps a name uses the
// value and never the text. A caller that holds bytes writes Parse(string(b)).
func (p Parser) Parse(text string) (string, error) {
	r := p.read(text)
	switch {
	case !r.refused:
		return r.value, nil
	case r.length:
		return "", &ConstraintError{Constraint: r.constraint, Limit: r.limit}
	}
	return "", &ParseError{Rule: r.rule, Index: r.index, Value: r.value, HasValue: r.hasValue}
}

// Valid reports whether Parse of text answers no error. It allocates nothing for a text that the
// form leaves as it is.
func (p Parser) Valid(text string) bool { return !p.read(text).refused }
