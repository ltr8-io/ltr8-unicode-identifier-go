package identifier

import "strconv"

// The lengths of a Format, in code points of the value, which is the text in the profile's form.
const (
	// DefaultMaxLength is the greatest length of a value that a format admits where none is set.
	DefaultMaxLength = 256
	// UpperMaxLength is the most that a format can be made to admit: eight times the default.
	UpperMaxLength = 2048
)

// Options are what a [Format] is made of: the profile, the lengths of the value in code points, and
// the two refusals. The value is the text as the profile's form makes it, and not the text as it is
// given; a character counts one however many bytes it has. The zero Options are the plain profile,
// every length from 0 to DefaultMaxLength and the library's errors, which is [Standard]. A length
// is an option where it is not nil, since 0 is a number that a caller sets; a caller writes one as
// new(int64(64)).
//
// A text of more than 8,192 code points, or with more than 30 marks in a row, is refused whatever
// these are, before the form is asked of it.
type Options struct {
	// Profile is the profile whose identifiers the format reads, and whose form it puts a text in.
	// The zero Profile is the plain one: XID, no addition and NFC.
	Profile Profile
	// MinLength is the least length of a value: 0 or more, and no more than the greatest. Where it
	// is nil it is 0, every length.
	MinLength *int64
	// MaxLength is the greatest length of a value, 1 to UpperMaxLength. Where it is nil it is
	// DefaultMaxLength.
	MaxLength *int64
	// ReadRefusal makes the error that a refused read returns. Where it is nil a read returns the
	// library's own, a [*SyntaxError], a [*ConstraintError] or a [*LimitError]. A nil pointer of
	// the caller's type in it is not nil: it is the caller's, and is called as Go calls a method of
	// a nil pointer, and a panic in it is the caller's.
	ReadRefusal ReadRefusal
	// WriteRefusal makes the error that a refused write returns. Where it is nil a write returns
	// the library's own, the same three. A nil pointer in it is the caller's, as of ReadRefusal.
	WriteRefusal WriteRefusal
}

// A Format reads a text to the identifier of its profile, and writes one, under the options it was
// made of. A read puts the text in the profile's form, judges the length of what that makes and
// then what it is, and answers it. It is immutable and keeps nothing of what it reads or writes, so
// any number of goroutines may share one, as they may share its refusals: the library's own are
// safe.
//
// [NewFormat] makes one, and [Standard] is that of no option. The zero Format is none that a caller
// made, and panics where it is used. Two Formats cannot be compared with ==, which does not
// compile, since formats made from different options may admit the same texts; two *Format are
// equal where they are the same format.
//
// A format has no text form, and no MarshalText: it is made of options.
type Format struct {
	// Formats made from different options may admit the same texts, and == would tell them apart.
	_ [0]func()

	made     bool
	profile  Profile
	min, max int64
	read     ReadRefusal
	write    WriteRefusal
}

// Standard is the format of no option: the plain profile, XID in NFC, a value of any length to 256
// code points, and the library's errors.
var Standard = mustFormat(Options{})

func mustFormat(o Options) *Format {
	f, err := NewFormat(o)
	if err != nil {
		panic(err)
	}
	return f
}

// NewFormat makes the format of the options. It answers an *OptionError where they make no format:
// a MinLength below 0, a MaxLength below 1 or above UpperMaxLength, or a MinLength above the
// greatest, set or by default, so that a MinLength of 257 takes a MaxLength too. The format holds
// none of the caller's pointers. Beside an error it is nil.
func NewFormat(o Options) (*Format, error) {
	f := &Format{made: true, profile: o.Profile, max: DefaultMaxLength, read: o.ReadRefusal, write: o.WriteRefusal}
	if o.MinLength != nil {
		f.min = *o.MinLength
	}
	if o.MaxLength != nil {
		f.max = *o.MaxLength
	}
	switch {
	case f.min < 0:
		return nil, &OptionError{"MinLength", "is below 0"}
	case f.max < 1:
		return nil, &OptionError{"MaxLength", "is below 1"}
	case f.max > UpperMaxLength:
		return nil, &OptionError{"MaxLength", "is above 2048"}
	case f.min > f.max:
		return nil, &OptionError{"MinLength", "is above MaxLength"}
	}
	return f, nil
}

// Profile is the profile the format reads by.
func (f *Format) Profile() Profile {
	f.check()
	return f.profile
}

// MinLength is the least length of a value that the format admits, in code points: 0 where none
// was given.
func (f *Format) MinLength() int64 {
	f.check()
	return f.min
}

// MaxLength is the greatest length of a value that the format admits, in code points: the one
// given, or DefaultMaxLength.
func (f *Format) MaxLength() int64 {
	f.check()
	return f.max
}

func (f *Format) check() {
	if !f.made {
		panic("identifier: the zero Format reads and writes nothing; NewFormat makes one")
	}
}

// A ReadRefusal makes the error that a refused read of a [Format] returns, and the read returns it
// as it is. A format is made with one, or with nil for the library's own. A method is called only
// where a read refuses: never by a TryParse or a Valid. Each is handed the very string the read was
// given, the same string, and the range read; a read of a []byte hands the array up to the range's
// end as a new string, made for the call alone, whose every byte is the array's. Then the format
// that refused, and why. Every index is a byte of text, counted from its start and not from from.
// An error answered must not be nil: a nil one panics.
//
// There is one method for each kind of refusal that a read reaches, since every format has a bound
// on a value's length and limits on what it reads, whatever its options.
type ReadRefusal interface {
	// Syntax is the error for text[from:to], which is no identifier of the format's profile: the
	// rule, and the index where the character refused starts. Where the form changed the range, it
	// is the start of the character written whose form holds the one refused, and of a run that
	// the form composes or reorders as one, the run's first; an empty value is refused at from.
	// Where the form changed the range, value is what it made, and valueIndex the byte of value
	// where the character refused starts, 0 for a range the form emptied; otherwise value is ""
	// and valueIndex -1, and so wherever the range holds a byte that is no UTF-8, which is refused
	// before any form. The read has made the value already, so it costs nothing to hand.
	Syntax(text string, from, to int, f *Format, rule Rule, index int, value string, valueIndex int) error
	// Length is the error for text[from:to], whose value, the text in the profile's form, has a
	// length that the constraint, MinLength or MaxLength, refuses. Nothing else of the value was
	// judged. The count is the value's length in code points, counted for the call alone; the
	// bound is the format's MinLength or MaxLength, the one the constraint names.
	Length(text string, from, to int, f *Format, constraint Constraint, count, bound int64) error
	// Limit is the error for text[from:to], which passes the limit, one that no option moves: the
	// limit's figure, and where the text passes it, as [LimitError] says them. The text was put in
	// no form and judged by no profile.
	Limit(text string, from, to int, f *Format, limit Limit, bound int64, index int) error
}

// A WriteRefusal makes the error that a refused write of a [Format] returns, and the write returns
// it as it is, with the destination unchanged. A format is made with one, or with nil for the
// library's own. A method is called only where a write refuses: never by a Writable. A write
// refuses where the format's read would refuse the text, for the same reason at the same index, so
// that one caller's words serve both. An identifier is text already, so Syntax and Limit are handed
// the caller's own string, the same string, whose every index is into it from its start, and
// nothing is spelt or copied to hand it over; Length is handed no text. An error answered must not
// be nil: a nil one panics.
type WriteRefusal interface {
	// Syntax is the error for text, which is no identifier of the format's profile: as
	// [ReadRefusal]'s Syntax, of the whole of text.
	Syntax(text string, f *Format, rule Rule, index int, value string, valueIndex int) error
	// Length is the error for a text whose value has a length the format declines: as
	// [ReadRefusal]'s Length, and handed no text.
	Length(f *Format, constraint Constraint, count, bound int64) error
	// Limit is the error for text, which passes a limit no option moves: as [ReadRefusal]'s Limit.
	Limit(text string, f *Format, limit Limit, bound int64, index int) error
}

// reading is what a format answers of a text, before it is made an error: the identifier, or why
// the text is refused. Every index is into the text judged.
type reading struct {
	// value is the identifier of a text read. Beside a refusal of a length it is the value whose
	// length is refused, and beside a syntax refusal the value the form made, where it changed the
	// text, and "" otherwise.
	value      string
	refused    bool
	length     bool  // A refusal of a length: constraint and bound.
	limit      Limit // A refusal of a limit, of bound at index, where it is not "".
	constraint Constraint
	bound      int64
	rule       Rule
	index      int
	valueIndex int // Of a syntax refusal: where the character refused is in value, or -1.
}

// judge reads a text whole, in the order of docs/parser.md of the hub: the limits, before the
// form; the form, once; the value's length against MinLength, then MaxLength; and the value, as
// Profile.Violation judges a text.
func (f *Format) judge(text string, wantIndex bool) reading {
	f.check()
	if r, refused := limits(text, wantIndex); refused {
		return r
	}
	return f.judgeValue(text, wantIndex)
}

// judgeBytes is judge of octets. The limits are judged of the octets where they are, and only a
// text that passes them, of no more than 32,768 bytes, is copied, once, to the string that is put
// in the form and answered.
func (f *Format) judgeBytes(text []byte, wantIndex bool) (reading, string) {
	f.check()
	if r, refused := limits(text, wantIndex); refused {
		return r, ""
	}
	s := string(text)
	return f.judgeValue(s, wantIndex), s
}

// judgeValue judges a text that passes the limits by its value.
func (f *Format) judgeValue(text string, wantIndex bool) reading {
	value := f.profile.norm.Apply(text)
	if f.min > 0 && shorterThan(value, f.min) {
		return reading{refused: true, length: true, constraint: MinLength, bound: f.min, value: value}
	}
	if longerThan(value, f.max) {
		return reading{refused: true, length: true, constraint: MaxLength, bound: f.max, value: value}
	}
	if value == "" {
		r := reading{refused: true, rule: RuleEmpty, valueIndex: -1}
		if text != "" {
			r.valueIndex = 0
		}
		return r
	}
	if v, bad := f.profile.judge(value); bad {
		if value == text {
			return reading{refused: true, rule: v.Rule, index: v.Index, valueIndex: -1}
		}
		r := reading{refused: true, rule: v.Rule, index: v.Index, value: value, valueIndex: v.Index}
		if wantIndex {
			// The index is into the text the caller wrote, and the form moved the character: the
			// text's own place of the value's character is found by the form of its prefixes.
			r.index = writtenIndex(text, f.profile.norm, value, v.Index)
		}
		return r
	}
	return reading{value: value}
}

// libraryError is the library's own error of a refusal, whose index is shifted by from, the start
// of the range read. It holds nothing of the text.
func (r reading) libraryError(from int) error {
	switch {
	case r.limit != "":
		return &LimitError{Limit: r.limit, Bound: r.bound, Index: from + r.index}
	case r.length:
		return &ConstraintError{Constraint: r.constraint, Count: codePoints(r.value), Bound: r.bound}
	}
	return &SyntaxError{Rule: r.rule, Index: from + r.index}
}

// refuseRead makes the error of a read refused. The library's own is made with nothing counted and
// nothing copied. A caller's of a []byte is handed the array up to the range's end as a string:
// given, the copy of the range that the form was asked of, where the range starts at 0 and passed
// the limits, and a copy made for the call otherwise.
func refuseRead[T text](f *Format, text T, from, to int, r reading, given string) error {
	if f.read == nil {
		return r.libraryError(from)
	}
	var whole string
	switch t := any(text).(type) {
	case string:
		whole = t
	case []byte:
		if from == 0 && len(given) == to {
			whole = given
		} else {
			whole = string(t[:to])
		}
	}
	switch {
	case r.limit != "":
		return answered(f.read.Limit(whole, from, to, f, r.limit, r.bound, from+r.index), "ReadRefusal", "Limit")
	case r.length:
		return answered(f.read.Length(whole, from, to, f, r.constraint, codePoints(r.value), r.bound),
			"ReadRefusal", "Length")
	}
	return answered(f.read.Syntax(whole, from, to, f, r.rule, from+r.index, r.value, r.valueIndex),
		"ReadRefusal", "Syntax")
}

// part answers text[from:to], and panics where the range is out of the text: from below 0, to
// below from, or to past len(text). A []byte slice expression checks to against the capacity and
// not the length, so the check is made here, for a string and a []byte alike, before any octet is
// read: a read never reaches octets past the length that the caller passed.
func part[T text](text T, from, to int) T {
	if from < 0 || to < from || to > len(text) {
		panic("identifier: the range [" + strconv.Itoa(from) + ":" + strconv.Itoa(to) +
			"] is out of a text of " + strconv.Itoa(len(text)) + " bytes")
	}
	return text[from:to]
}

func answered(err error, refusal, method string) error {
	if err == nil {
		panic("identifier: the " + refusal + "'s " + method + " answered a nil error")
	}
	return err
}

// read judges text[from:to], and answers the reading and the range as a string: a slice of a
// string, and the octets of a []byte copied once.
func read[T text](f *Format, text T, from, to int, wantIndex bool) (reading, string) {
	p := part(text, from, to)
	if s, ok := any(p).(string); ok {
		return f.judge(s, wantIndex), s
	}
	return f.judgeBytes(any(p).([]byte), wantIndex)
}

func parse[T text](f *Format, text T, from, to int) (string, error) {
	r, given := read(f, text, from, to, true)
	if r.refused {
		return "", refuseRead(f, text, from, to, r, given)
	}
	return r.value, nil
}

func tryParse[T text](f *Format, text T, from, to int) (string, bool) {
	r, _ := read(f, text, from, to, false)
	if r.refused {
		return "", false
	}
	return r.value, true
}

func parseString[T text](f *Format, text T, from, to int) (string, error) {
	r, given := read(f, text, from, to, true)
	if r.refused {
		return "", refuseRead(f, text, from, to, r, given)
	}
	return given, nil
}

func tryParseString[T text](f *Format, text T, from, to int) (string, bool) {
	r, given := read(f, text, from, to, false)
	if r.refused {
		return "", false
	}
	return given, true
}

func validText[T text](f *Format, text T, from, to int) bool {
	r, _ := read(f, text, from, to, false)
	return !r.refused
}

// Parse reads text to the identifier it is: the text in the profile's form, which is the text
// itself where it is in the form already. It answers, through the format's ReadRefusal, by default
// a *LimitError for a text of more than 8,192 code points or with more than 30 marks in a row, a
// *ConstraintError for a value whose length the format declines, and a *SyntaxError for a text
// that is no identifier, with the empty string. A byte that is part of no UTF-8 character is
// refused, as a lone surrogate is, at its first byte: NOT_START_CHARACTER at 0, and
// NOT_IDENTIFIER_CHARACTER after that.
//
// That a text reads does not say that it is an identifier as it stands: a profile in NFC reads
// U+0045 U+0301, which Profile.Violation refuses. A caller who compares or keeps a name uses the
// identifier and never the text.
func (f *Format) Parse(text string) (string, error) { return parse(f, text, 0, len(text)) }

// ParseRange reads text[from:to] as [Format.Parse] reads a text. An index of a refusal counts from
// the start of text, and not from from. A range out of the text panics, with a message that names
// the range and the text's length. An
// identifier that is the range itself is a slice of text, and keeps the larger text in memory;
// [strings.Clone] frees it.
func (f *Format) ParseRange(text string, from, to int) (string, error) {
	return parse(f, text, from, to)
}

// ParseBytes reads text[from:to] as [Format.Parse] reads a text. The limits are judged of the
// octets where they are; a range that passes them is copied once, to the string that is put in
// the form, which is the identifier where the form leaves it as it is. An index counts octets from
// the start of text. A range out of the array's length panics, as one out of a string does, though
// the array's capacity holds more.
func (f *Format) ParseBytes(text []byte, from, to int) (string, error) {
	return parse(f, text, from, to)
}

// TryParse reads text as [Format.Parse] does, and answers false where Parse refuses, with the empty
// string. It calls no refusal and makes no error.
func (f *Format) TryParse(text string) (string, bool) { return tryParse(f, text, 0, len(text)) }

// TryParseRange reads text[from:to] as [Format.ParseRange] does, and answers false where it
// refuses.
func (f *Format) TryParseRange(text string, from, to int) (string, bool) {
	return tryParse(f, text, from, to)
}

// TryParseBytes reads text[from:to] as [Format.ParseBytes] does, and answers false where it
// refuses.
func (f *Format) TryParseBytes(text []byte, from, to int) (string, bool) {
	return tryParse(f, text, from, to)
}

// ParseString reads text as [Format.Parse] does, judged by every option alike, the lengths of its
// value among them, and answers the text as it was given, the same string, and not in the
// profile's form. It is the read that [Format.Append] goes both ways with.
func (f *Format) ParseString(text string) (string, error) {
	return parseString(f, text, 0, len(text))
}

// ParseStringRange reads text[from:to] as [Format.ParseString] does, and answers that slice of the
// text.
func (f *Format) ParseStringRange(text string, from, to int) (string, error) {
	return parseString(f, text, from, to)
}

// ParseStringBytes reads text[from:to] as [Format.ParseString] does, and answers its octets as a
// new string.
func (f *Format) ParseStringBytes(text []byte, from, to int) (string, error) {
	return parseString(f, text, from, to)
}

// TryParseString reads text as [Format.ParseString] does, and answers false where it refuses.
func (f *Format) TryParseString(text string) (string, bool) {
	return tryParseString(f, text, 0, len(text))
}

// TryParseStringRange reads text[from:to] as [Format.ParseStringRange] does, and answers false
// where it refuses.
func (f *Format) TryParseStringRange(text string, from, to int) (string, bool) {
	return tryParseString(f, text, from, to)
}

// TryParseStringBytes reads text[from:to] as [Format.ParseStringBytes] does, and answers false
// where it refuses.
func (f *Format) TryParseStringBytes(text []byte, from, to int) (string, bool) {
	return tryParseString(f, text, from, to)
}

// Valid reports whether [Format.Parse] reads text. It calls no refusal and makes no error, and
// allocates nothing for a text that the form leaves as it is.
func (f *Format) Valid(text string) bool { return validText(f, text, 0, len(text)) }

// ValidRange reports whether [Format.ParseRange] reads text[from:to].
func (f *Format) ValidRange(text string, from, to int) bool { return validText(f, text, from, to) }

// ValidBytes reports whether [Format.ParseBytes] reads text[from:to]. A range that passes the
// limits is copied once, as ParseBytes copies it.
func (f *Format) ValidBytes(text []byte, from, to int) bool { return validText(f, text, from, to) }

// A Value makes a caller's own value of a text that a read admits, from the text, the range read
// and the identifier, the range in the profile's form.
type Value[V any] func(text string, from, to int, identifier string) V

func parseValue[T text, V any](f *Format, text T, from, to int, value Value[V], wantIndex bool) (V, reading,
	string) {
	if value == nil {
		panic("identifier: the value function is nil")
	}
	r, given := read(f, text, from, to, wantIndex)
	if r.refused {
		var zero V
		return zero, r, given
	}
	if s, ok := any(text).(string); ok {
		return value(s, from, to, r.value), r, given
	}
	return value(given, 0, len(given), r.value), r, given
}

func readValue[T text, V any](f *Format, text T, from, to int, value Value[V]) (V, error) {
	v, r, given := parseValue(f, text, from, to, value, true)
	if r.refused {
		return v, refuseRead(f, text, from, to, r, given)
	}
	return v, nil
}

func tryReadValue[T text, V any](f *Format, text T, from, to int, value Value[V]) (V, bool) {
	v, r, _ := parseValue(f, text, from, to, value, false)
	return v, !r.refused
}

// ParseValue reads text as [Format.Parse] does, and answers what value makes of it: value is called
// once, only once the whole text is judged, and never for a text refused, with the very text given,
// its range and the identifier. What it answers is the read's. Beside a refusal the value is V's
// zero. A nil value panics.
func ParseValue[V any](f *Format, text string, value Value[V]) (V, error) {
	return readValue(f, text, 0, len(text), value)
}

// ParseValueRange reads text[from:to] as [ParseValue] reads a text: value is handed the very text
// and the range.
func ParseValueRange[V any](f *Format, text string, from, to int, value Value[V]) (V, error) {
	return readValue(f, text, from, to, value)
}

// ParseValueBytes reads text[from:to] as [ParseValue] reads a text. The octets of the range are
// copied once, to a new string, and value is handed that string, 0 and its length. A refusal's
// index counts octets from the start of text.
func ParseValueBytes[V any](f *Format, text []byte, from, to int, value Value[V]) (V, error) {
	return readValue(f, text, from, to, value)
}

// TryParseValue reads text as [ParseValue] does, and answers false where it refuses, never calling
// value then.
func TryParseValue[V any](f *Format, text string, value Value[V]) (V, bool) {
	return tryReadValue(f, text, 0, len(text), value)
}

// TryParseValueRange reads text[from:to] as [ParseValueRange] does, and answers false where it
// refuses.
func TryParseValueRange[V any](f *Format, text string, from, to int, value Value[V]) (V, bool) {
	return tryReadValue(f, text, from, to, value)
}

// TryParseValueBytes reads text[from:to] as [ParseValueBytes] does, and answers false where it
// refuses.
func TryParseValueBytes[V any](f *Format, text []byte, from, to int, value Value[V]) (V, bool) {
	return tryReadValue(f, text, from, to, value)
}

// Append appends text as it is to dst, where [Format.ParseString] reads it, and answers the
// longer slice, so that a read of what is appended gives back the same text, and the same
// identifier. It refuses where that read does, for the same reason at the same index, through the
// WriteRefusal: its Syntax or its Limit, handed the caller's own string, or its Length, handed no
// text. A refused write answers dst unchanged, with nothing written past its length either, and the
// refusal's error.
//
// An identifier has no parts and a write chooses no spelling, so this is the format's one write: an
// identifier that a read answered is a text, and is written as one. The lengths count the value,
// which the text and its identifier make alike. The one identifier read that is not written is one
// whose form lengthened a run of marks past 30: "a" and 30 of U+0344 is read under NFC to an
// identifier of 59 marks in a row, which a read refuses, and so a write.
func (f *Format) Append(dst []byte, text string) ([]byte, error) {
	r := f.judge(text, true)
	if !r.refused {
		return append(dst, text...), nil
	}
	if f.write == nil {
		return dst, r.libraryError(0)
	}
	switch {
	case r.limit != "":
		return dst, answered(f.write.Limit(text, f, r.limit, r.bound, r.index), "WriteRefusal", "Limit")
	case r.length:
		return dst, answered(f.write.Length(f, r.constraint, codePoints(r.value), r.bound), "WriteRefusal", "Length")
	}
	return dst, answered(f.write.Syntax(text, f, r.rule, r.index, r.value, r.valueIndex), "WriteRefusal", "Syntax")
}

// Writable reports whether [Format.Append] writes text, which is where [Format.Valid]
// reads it. It calls no refusal and makes no error.
func (f *Format) Writable(text string) bool { return f.Valid(text) }
