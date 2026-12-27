package identifier

import (
	"fmt"
	"strconv"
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

// A Constraint is the option of a format that refused a text for its length. Its zero value is
// MinLength. A minor version may add a constraint, so a switch over a Constraint has a default.
type Constraint uint8

// The constraints.
const (
	// MinLength is a value shorter than the least length.
	MinLength Constraint = iota
	// MaxLength is a value longer than the greatest.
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

// A SyntaxError is the refusal of a text that is no identifier of the format's profile. It is what
// a read or a write of a format with no refusal of the caller's answers, as the *SyntaxError
// itself and never wrapped, and errors.As finds it.
//
// A SyntaxError holds the rule and the index and no character of the text: what a log of it writes
// is never what a user typed, however it is printed, and encoding/json writes the same fields.
//
// Index counts bytes of the text the caller passed, and is the start of a character of it. Where
// the form changed the text, it is the start of the character written whose form holds the
// character refused: the last place at which the form of the text before it is no more than the
// value up to the refusal, so that a run the form composes or reorders as one is answered by its
// start, and a character the form deletes is passed over to the next. A caller that wants the
// value gives the format a [ReadRefusal], or makes it with profile.Normalization().Apply(text)
// and Profile.Violation of it.
type SyntaxError struct {
	// Rule is one of the six that a format gives.
	Rule Rule
	// Index is where the character refused starts in the text, in bytes. It is 0 for an empty
	// value.
	Index int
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
	return b.String()
}

// Format writes Error for every verb, so that no %+v or %#v prints more than the message.
func (e *SyntaxError) Format(f fmt.State, verb rune) { formatText(f, verb, e.Error()) }

// A ConstraintError is the refusal of a value for its length, which the format declines whatever
// the value holds: `1` under a MinLength of 2 is refused for its length. It is what a format
// answers, the *ConstraintError itself and never wrapped. The length is in code points of the
// value, which is what the profile's form makes of the text.
type ConstraintError struct {
	// Constraint is the option that was broken.
	Constraint Constraint
	// Count is the length of the value in code points, the figure that Bound refused: of a read,
	// the value the text read makes, and of a write, the value of the text it would have written,
	// which is the same. The error counts the value whole, once it is refused; a check and a quiet
	// read count no further than the judgement needs, and make no error. Of a constraint that is
	// no length it is -1. A caller that builds the error sets Count, since Go's zero value is 0.
	Count int64
	// Bound is the least or the greatest length, whichever Constraint names, in code points. It is
	// the option's figure and nothing of the text. A caller that builds the error sets Bound, since
	// Go's zero value is 0, and -1 means none.
	Bound int64
}

// A Limit is a bound that no option moves, which a text is past: a caller must store the value
// another way, or read it with another reader. Its text is the suite's. A later version may add
// one, so a switch over a Limit has a default.
type Limit string

// The limits.
const (
	// LimitInputLength: a text of more than 8,192 code points, counted as it is given and before
	// it is put in the profile's form, which no option moves. The index is the 8,193rd code point.
	LimitInputLength Limit = "INPUT_LENGTH"
	// LimitMarksInARow: a text with more than 30 marks in a row, counted as it is given and before
	// it is put in the profile's form, which no option moves, and which holds under every form.
	// The index is the run's first mark.
	LimitMarksInARow Limit = "MARKS_IN_A_ROW"
)

// inputCeiling is the most code points of a text that a format reads, counted before the text is
// put in the profile's form. No option sets or moves it.
const inputCeiling = 8192

// maxMarksInARow is the most marks in a row that a format reads, counted in the text as it is given
// and before it is put in the profile's form. No option sets or moves it.
const maxMarksInARow = 30

// A LimitError is the refusal of a text that is past a [Limit]. It holds nothing of the text, and
// its message quotes none of it, so it is safe to log: the limit, its figure and an index. It is
// what a format answers, the *LimitError itself and never wrapped.
type LimitError struct {
	// Limit is the limit that the text is past.
	Limit Limit
	// Bound is the limit's figure: 8,192 code points for [LimitInputLength], and 30 marks for
	// [LimitMarksInARow]. A caller that builds the error sets it, since Go's zero value is 0, and
	// -1 means none.
	Bound int64
	// Index is where the text passes the limit, counted in bytes from the start of the text, as
	// [SyntaxError]'s is: the byte where the 8,193rd code point starts, for [LimitInputLength], and
	// the byte where the run's first mark starts, for [LimitMarksInARow]. For the input ceiling,
	// each maximal subpart of bytes that are no UTF-8 counts one code point. It is -1 where there
	// is none.
	Index int
}

// Error says which limit the text is past, its figure and where, and quotes none of the text.
func (e *LimitError) Error() string {
	var b strings.Builder
	b.WriteString("identifier: ")
	switch {
	case e.Limit == LimitInputLength && e.Bound < 0:
		b.WriteString("the text is longer than the input ceiling")
	case e.Limit == LimitInputLength:
		b.WriteString("the text is longer than " + strconv.FormatInt(e.Bound, 10) + " code points")
	case e.Limit == LimitMarksInARow && e.Bound < 0:
		b.WriteString("the text has more marks in a row than the limit")
	case e.Limit == LimitMarksInARow:
		b.WriteString("the text has more than " + strconv.FormatInt(e.Bound, 10) + " marks in a row")
	default:
		b.WriteString("past the limit " + string(e.Limit))
	}
	if e.Index >= 0 {
		b.WriteString(", at byte " + itoa(e.Index))
	}
	return b.String()
}

// Format writes Error for every verb.
func (e *LimitError) Format(f fmt.State, verb rune) { formatText(f, verb, e.Error()) }

// A ParserError is a refusal of a read or a write of a [Format] with no refusal of the caller's: a
// [*SyntaxError], a [*ConstraintError] or a [*LimitError], and no other type implements it. A
// caller finds any with errors.As and a pointer to a ParserError. A later version may add a kind of
// refusal, so a type switch over a ParserError has a default.
type ParserError interface {
	error
	parserError()
}

func (*SyntaxError) parserError()     {}
func (*ConstraintError) parserError() {}
func (*LimitError) parserError()      {}

// Error says which length refused the value, the figure, and that it is in code points.
func (e *ConstraintError) Error() string {
	if e.Bound < 0 {
		return "identifier: the value's length is refused by " + e.Constraint.String()
	}
	if e.Constraint == MinLength {
		return "identifier: the value is shorter than " + strconv.FormatInt(e.Bound, 10) + " code points"
	}
	return "identifier: the value is longer than " + strconv.FormatInt(e.Bound, 10) + " code points"
}

// Format writes Error for every verb.
func (e *ConstraintError) Format(f fmt.State, verb rune) { formatText(f, verb, e.Error()) }

// An OptionError is the refusal of options that make no profile or no format, other than for a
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
