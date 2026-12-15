package identifier

import (
	"fmt"
	"strings"
)

// A Rule is why a text is no identifier of a profile, or why a profile is refused. Its zero value
// is RuleEmpty.
type Rule uint8

// The rules.
const (
	// RuleEmpty: the text is empty.
	RuleEmpty Rule = iota
	// RuleNotNormalized: the text is not in the profile's form.
	RuleNotNormalized
	// RuleNotStartCharacter: the first character does not start an identifier.
	RuleNotStartCharacter
	// RuleJoinerOutOfContext: a U+200C or U+200D that is a Continue character stands in no context
	// that UTS #39, Section 3.1.1.1, permits.
	RuleJoinerOutOfContext
	// RuleMedialAfterMedial: a medial character follows another.
	RuleMedialAfterMedial
	// RuleNotIdentifierCharacter: a character is neither a Continue nor a medial one.
	RuleNotIdentifierCharacter
	// RuleMedialAtEnd: the last character is medial.
	RuleMedialAtEnd
	// RuleRestrictedCharacter: a character is no Identifier_Status=Allowed one, and the profile
	// does not add it.
	RuleRestrictedCharacter
	// RuleEmptyStartSet: of a profile, no character is Start.
	RuleEmptyStartSet
	// RuleMedialAlsoStartOrContinue: of a profile, a medial character is also Start or Continue.
	RuleMedialAlsoStartOrContinue
	// RuleInvisibleAddition: of a profile, an addition cannot be seen: it is default ignorable, a
	// control or a white space other than U+0020.
	RuleInvisibleAddition
)

var ruleNames = [...]string{"EMPTY", "NOT_NORMALIZED", "NOT_START_CHARACTER", "JOINER_OUT_OF_CONTEXT",
	"MEDIAL_AFTER_MEDIAL", "NOT_IDENTIFIER_CHARACTER", "MEDIAL_AT_END", "RESTRICTED_CHARACTER", "EMPTY_START_SET",
	"MEDIAL_ALSO_START_OR_CONTINUE", "INVISIBLE_ADDITION"}

// String is the rule's name, "NOT_START_CHARACTER".
func (r Rule) String() string {
	if int(r) < len(ruleNames) {
		return ruleNames[r]
	}
	return "Rule(" + itoa(int(r)) + ")"
}

// A Violation is what is wrong with a text as an identifier, or with a profile. Index is in bytes
// of the text, and CodePoint the character there; each is -1 where the rule names none. A byte that
// is part of no UTF-8 character has the CodePoint U+FFFD.
//
// Its text holds the rule and the index and no character, as every %v of it does, so that it is
// safe to log.
type Violation struct {
	// Rule is what is wrong.
	Rule Rule
	// Index is where it is, in bytes of the text, or -1.
	Index int
	// CodePoint is the character at the index, or -1; U+FFFD for a byte that is part of no UTF-8
	// character.
	CodePoint rune
}

// String is the rule and, where there is one, the index: "NOT_START_CHARACTER at byte 0".
func (v Violation) String() string {
	if v.Index < 0 {
		return v.Rule.String()
	}
	return v.Rule.String() + " at byte " + itoa(v.Index)
}

// Format writes String for every verb, so that no %+v or %#v prints the code point.
func (v Violation) Format(f fmt.State, verb rune) { formatText(f, verb, v.String()) }

// formatText writes a message for any verb of fmt: %q quotes it, and any other writes it.
func formatText(f fmt.State, verb rune, text string) {
	if verb == 'q' {
		fmt.Fprintf(f, "%q", text)
		return
	}
	_, _ = f.Write([]byte(text))
}

// A Constraint is the option of a parser that refused a text for its length. Its zero value is
// MinLength.
type Constraint uint8

// The constraints.
const (
	// MinLength is a text shorter than the least length.
	MinLength Constraint = iota
	// MaxLength is a text longer than the greatest.
	MaxLength
)

// String is the name of the constraint: "MIN_LENGTH" or "MAX_LENGTH".
func (c Constraint) String() string {
	switch c {
	case MinLength:
		return "MIN_LENGTH"
	case MaxLength:
		return "MAX_LENGTH"
	}
	return "Constraint(" + itoa(int(c)) + ")"
}

// A ParseError is the refusal of a text that is no identifier of the parser's profile. It is what
// Parse answers, as the *ParseError itself and never wrapped, and errors.As finds it.
//
// Index counts bytes of the text, or of Value where HasValue says there is one: normalizing can
// move a character, so a refusal of a text that the form changed carries what the form made of it,
// and the index is into that. The character refused is at the index of Value where there is a
// value, and of the text otherwise. A byte that is part of no UTF-8 character is refused before
// there is a value, and its index is in the text.
//
// Value is the text in the profile's form, up to 11 times the bytes of the text. The message holds
// no character of the text, and neither does any %v, %+v or %#v of the error: only Value does, as a
// field.
type ParseError struct {
	// Rule is one of the six that a parser gives.
	Rule Rule
	// Index is where the character refused starts, in bytes. It is 0 for an empty value.
	Index int
	// Value is what the profile's form made of the text, where HasValue.
	Value string
	// HasValue says that Value is what the form made of the text, and the index is into it. It is
	// false where the text is in the form, and where it is refused before the form is applied.
	HasValue bool
}

// Error is the rule, where, and nothing of the text.
func (e *ParseError) Error() string {
	var b strings.Builder
	b.WriteString("identifier: ")
	switch e.Rule {
	case RuleEmpty:
		b.WriteString("no character")
	case RuleNotStartCharacter:
		b.WriteString("the character cannot start an identifier")
	case RuleJoinerOutOfContext:
		b.WriteString("the joiner stands in no context that permits it")
	case RuleMedialAfterMedial:
		b.WriteString("the medial character follows another")
	case RuleNotIdentifierCharacter:
		b.WriteString("the character is no identifier character")
	case RuleMedialAtEnd:
		b.WriteString("the medial character ends the text")
	default:
		b.WriteString(e.Rule.String())
	}
	b.WriteString(" at byte " + itoa(e.Index))
	if e.HasValue {
		b.WriteString(" of the text in the profile's form")
	}
	return b.String()
}

// Format writes Error for every verb, so that no %+v or %#v prints Value.
func (e *ParseError) Format(f fmt.State, verb rune) { formatText(f, verb, e.Error()) }

// A ConstraintError is the refusal of a text for its length, which the parser declines whatever the
// text holds: `1` under a MinLength of 2 is refused for its length. It is what Parse answers, the
// *ConstraintError itself and never wrapped. The length is in bytes of UTF-8, as the text is
// stored.
type ConstraintError struct {
	// Constraint is the option that was broken.
	Constraint Constraint
	// Limit is the least or the greatest length, whichever Constraint names.
	Limit int
}

// Error says which length refused the text, and that it is in bytes of UTF-8.
func (e *ConstraintError) Error() string {
	if e.Constraint == MinLength {
		return "identifier: the text is shorter than " + itoa(e.Limit) + " bytes of UTF-8"
	}
	return "identifier: the text is longer than " + itoa(e.Limit) + " bytes of UTF-8"
}

// Format writes Error for every verb.
func (e *ConstraintError) Format(f fmt.State, verb rune) { formatText(f, verb, e.Error()) }

// An OptionError is the refusal of options that make no profile or no parser, other than for a
// profile that is incoherent: a base, a form or a length that is none, a set of characters that is
// no UTF-8, or a pair of lengths that admit nothing. It is the caller's error.
type OptionError struct {
	// Option is the name of the field that is at fault, "MaxLength".
	Option string
	// Detail says what is wrong with it.
	Detail string
}

// Error names the option and what is wrong with it.
func (e *OptionError) Error() string { return "identifier: " + e.Option + " " + e.Detail }

// Format writes Error for every verb.
func (e *OptionError) Format(f fmt.State, verb rune) { formatText(f, verb, e.Error()) }

// A ProfileError is the refusal of a profile that admits nothing or is ambiguous: what is wrong
// with it, in the order that docs/answers.md of the hub gives. It is what NewProfile answers, the
// *ProfileError itself and never wrapped.
type ProfileError struct {
	// Violations is every fault of the profile, none with an index.
	Violations []Violation
}

// Error names each rule broken, once for each place.
func (e *ProfileError) Error() string {
	names := make([]string, len(e.Violations))
	for i, v := range e.Violations {
		names[i] = v.Rule.String()
	}
	return "identifier: the profile is incoherent: " + strings.Join(names, ", ")
}

// Format writes Error for every verb, so that no %+v prints a character of an option.
func (e *ProfileError) Format(f fmt.State, verb rune) { formatText(f, verb, e.Error()) }
