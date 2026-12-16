package identifier

import (
	"fmt"
	"strings"
)

// A Rule is why a text is no identifier of a profile, or why a profile is refused. Its zero value
// is RuleEmpty. A minor version may add a rule, so a switch over a Rule has a default.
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
// MinLength. A minor version may add a constraint, so a switch over a Constraint has a default.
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

// A SyntaxError is the refusal of a text that is no identifier of the parser's profile. It is what
// Parse answers, as the *SyntaxError itself and never wrapped, and errors.As finds it.
//
// A SyntaxError holds the rule and the index and no character of the text: what a log of it writes
// is never what a user typed, however it is printed, and encoding/json writes the same fields.
//
// Index counts bytes of the text, or of the text in the profile's form where InForm says so:
// normalizing can move a character, so where the form changed the text the index points into
// profile.Normalization().Apply(text), which a caller who wants the character makes for itself. A
// byte that is part of no UTF-8 character is refused before the form is applied, and its index is
// in the text.
type SyntaxError struct {
	// Rule is one of the six that a parser gives.
	Rule Rule
	// Index is where the character refused starts, in bytes. It is 0 for an empty value.
	Index int
	// InForm says that Index is into the text in the profile's form, which is not the text. It is
	// false where the text is in the form, and where it is refused before the form is applied.
	InForm bool
}

// Error is the rule, where, and nothing of the text.
func (e *SyntaxError) Error() string {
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
	if e.InForm {
		b.WriteString(" of the text in the profile's form")
	}
	return b.String()
}

// Format writes Error for every verb, so that no %+v or %#v prints more than the message.
func (e *SyntaxError) Format(f fmt.State, verb rune) { formatText(f, verb, e.Error()) }

// A ConstraintError is the refusal of a text for its length, which the parser declines whatever the
// text holds: `1` under a MinLength of 2 is refused for its length. It is what Parse answers, the
// *ConstraintError itself and never wrapped. The length is in code points.
type ConstraintError struct {
	// Constraint is the option that was broken.
	Constraint Constraint
	// Bound is the least or the greatest length, whichever Constraint names, in code points. It is
	// the option's figure and nothing of the text. A caller that builds the error sets Bound, since
	// Go's zero value is 0, and -1 means none.
	Bound int
}

// A ParserError is a refusal of a read: a [*SyntaxError] or a [*ConstraintError], and no other type
// implements it. A caller finds either with errors.As and a pointer to a ParserError. A later
// version may add a kind of refusal, so a type switch over a ParserError has a default.
type ParserError interface {
	error
	parserError()
}

func (*SyntaxError) parserError()     {}
func (*ConstraintError) parserError() {}

// Error says which length refused the text, the limit, and that it is in code points.
func (e *ConstraintError) Error() string {
	if e.Bound < 0 {
		return "identifier: the text's length is refused by " + e.Constraint.String()
	}
	if e.Constraint == MinLength {
		return "identifier: the text is shorter than " + itoa(e.Bound) + " code points"
	}
	return "identifier: the text is longer than " + itoa(e.Bound) + " code points"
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
