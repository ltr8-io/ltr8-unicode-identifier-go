# ltr8-unicode-identifier-go

`identifier` is a Go package that answers what an identifier is, and whether two look alike. It has
the identifier properties of [UAX #31](https://www.unicode.org/reports/tr31/), the normalization
forms of [UAX #15](https://www.unicode.org/reports/tr15/), and the profiles, skeletons,
restriction levels and collisions of [UTS #39](https://www.unicode.org/reports/tr39/). It reads and
writes an identifier with a format, and tells a caller why and where a text is refused.

It is the Go port of the ltr8-unicode-identifier project, one library in several languages, whose
hub is [ltr8-io/ltr8-unicode-identifier](https://github.com/ltr8-io/ltr8-unicode-identifier). The
documentation of the ltr8 libraries is published at https://ltr8.io, and this port's page is
https://ltr8.io/unicode-identifier/go.

```go
import identifier "ltr8.io/unicode-identifier"
```

```
go get ltr8.io/unicode-identifier@v1.2.0
```

## Use

```go
name, err := identifier.Standard.Parse("cafe\u0301") // "caf\u00e9", in NFC
_, err = identifier.Standard.Parse("user-name")       // NOT_IDENTIFIER_CHARACTER at byte 4

u := identifier.Latest()
u.Skeleton("paypal") == u.Skeleton("p\u0430ypal") // true: a Cyrillic a
u.RestrictionLevel("p\u0430ypal")                  // MINIMALLY_RESTRICTIVE
```

A `Profile` says what an identifier is: a Start set, a Continue set and medial characters allowed
between them, each made of a base (`XID`, `ID`, `ASCII` or `NoBase`), what the profile adds and
what it excludes, and the form that an identifier is in. The zero `Profile` is the plain one: XID,
no addition and NFC. `NewProfile` refuses a profile that admits nothing or is ambiguous with a
`*ProfileError` that lists every fault.

A **format** reads a text to an identifier and writes an identifier as text, under a profile and the
other options it was made of. It holds the value to a length, and a text to an input ceiling and to
a run of marks. It is immutable and safe for any number of goroutines. `identifier.Standard` is the
format of the zero `Profile` and no other option, and `identifier.NewFormat` makes one of others.

### The reads

Each read takes a whole `string`, a range of one, or a range of a `[]byte`:

| Read | Of a text | Of a range of a text | Of a range of octets | Answers |
|---|---|---|---|---|
| The identifier | `Parse(text)` | `ParseRange(text, from, to)` | `ParseBytes(octets, from, to)` | the identifier, the text in the profile's form, and an `error` |
| Quiet | `TryParse` | `TryParseRange` | `TryParseBytes` | the identifier and `false` where `Parse` refuses |
| The text as given | `ParseString` | `ParseStringRange` | `ParseStringBytes` | the text itself, judged as `Parse` judges it, and an `error` |
| Quiet | `TryParseString` | `TryParseStringRange` | `TryParseStringBytes` | the text and `false` where it refuses |
| The check | `Valid` | `ValidRange` | `ValidBytes` | whether `Parse` reads it |
| A value of the caller's | `ParseValue(f, text, value)` | `ParseValueRange` | `ParseValueBytes` | what `value` makes of the identifier, and an `error` |
| Quiet | `TryParseValue` | `TryParseValueRange` | `TryParseValueBytes` | the value and `false` where it refuses |

Every read of one format reads a text exactly where `Parse` does, and refuses it for the same reason
at the same index. **An index counts bytes from the start of the text given**, and not from `from`:
a range is read where it lies, so that an index is one into the caller's whole text. The
identifier is what a caller compares and keeps; the text as given is what it shows back.

```go
fold, _ := identifier.NewProfile(identifier.ProfileOptions{Normalization: identifier.NFKCCasefold})
format, _ := identifier.NewFormat(identifier.Options{Profile: fold})
id, _ := format.Parse("Total")
given, _ := format.ParseString("Total")
fmt.Println(id, given)
_, err = format.ParseRange("name=Tot!al;", 5, 11)
fmt.Println(err)
// Output:
// total Total
// identifier: the character is no identifier character at byte 8
```

A read of octets judges the input ceiling, the encoding and the run of marks where the octets are,
and copies a range that passes them once, at most 32,768 bytes, to put it in the form: so
`ValidBytes` and `TryParseBytes` of such a range allocate that copy, where the reads of a string
allocate nothing. The quiet reads and the checks make no error and call no refusal. A range out of
the text panics before any octet is read, with a message that names the range and the text's
length, `identifier: the range [0:9] is out of a text of 2 bytes`. Of a `[]byte` the bound is its
length and not its capacity: octets past `len` are none the caller passed. A read keeps nothing of
the array: what it answers is a string of its own.

The reads of a value are functions of the package, since a method of Go 1.26 cannot take a type
parameter. The `Value` function is handed the text, the range and the identifier, and is called only
once the text is read, never for a text refused: a caller makes its own type of the identifier, and
the library makes nothing else.

### What a refusal says

A read refuses with a `*SyntaxError`, which holds a `Rule` and a byte `Index`; a `*ConstraintError`
for the value's length, which holds the value's length in code points as `Count` and the figure it
held the value to as `Bound`; or a `*LimitError` for a text over a limit, which holds `Limit`,
`Bound` and a byte `Index`: for the input ceiling, `LimitInputLength` (the text `INPUT_LENGTH`),
8192 and the 8,193rd code point; for a run of marks, `LimitMarksInARow` (`MARKS_IN_A_ROW`), 30 and
the run's first mark. `Count` and `Bound` are `int64`. All three are a `ParserError`, an interface
that these types alone implement: `errors.As` finds any by it, and a type switch over one has a
`default`, since a later version may add a kind. A limit is no constraint: a caller moves a
constraint by an option, and no option moves a limit, so that the caller stores the text another way
or reads it with another reader. The order in which a text is judged is the ceiling, then a byte
that is no UTF-8, then the run of marks, then the form, then the value's length, then the rules,
which are, in the order they are judged:

| Rule | A character that |
|---|---|
| `EMPTY` | there is none of |
| `NOT_START_CHARACTER` | cannot start an identifier, at byte 0 |
| `JOINER_OUT_OF_CONTEXT` | is U+200C or U+200D where the contexts of UTS #39, Section 3.1.1.1, do not admit it |
| `MEDIAL_AFTER_MEDIAL` | is a medial character that follows another |
| `NOT_IDENTIFIER_CHARACTER` | no set of the profile holds |
| `MEDIAL_AT_END` | is a medial character that ends the text |

A minor version may add a rule; a caller that matches every rule keeps a default arm.

A byte that is no UTF-8 is refused as the hub's rules refuse a lone surrogate (its `docs/parser.md`,
A lone surrogate), as `NOT_IDENTIFIER_CHARACTER` (or `NOT_START_CHARACTER` at the start), at the
first of such bytes and before the form is applied. A `*SyntaxError` holds the rule and the index,
and no text. The index is in bytes of the text the caller passed, and is the start of one of its
characters. Where the form changed the text, it is the start of the character written whose form
holds the character refused: a run that the form composes or reorders as one is answered by its
start, and a character that the form deletes is passed over to the next. A caller that wants the
value gives the format a `ReadRefusal`, whose `Syntax` is handed it, or makes it with
`profile.Normalization().Apply(text)` and `profile.Violation` of the result. **A position that is
none is -1.** A `*SyntaxError` has no field, message or encoding (`%v`, `%+v`, `%#v` or
`json.Marshal`) that holds a character of the text, so a log of a refusal never writes what a user
typed. A `Violation`, which `Profile.Violation` and `RestrictedCharacter` answer, holds the code
point it found as a field and prints none. A refusal of the library's holds nothing of the text, the
value included.

The index of a text that the form changed is found by putting prefixes of the text in the form, and
not each prefix: a text of n code points is put in the form O(log n) times. A text of 8,192 code
points refused at its last character under NFKC_CASEFOLD, with a `MaxLength` of 2,048, puts 14
prefixes in the form (`TestALongTextIsRefusedWithLogarithmicallyManyPrefixesInTheForm`).

### The write

A format writes by appending to the caller's `[]byte`, as Go's own writers do, and answers the
longer slice. An identifier has no parts and a write chooses no spelling, so there is one write:

| Write | Of | Its check |
|---|---|---|
| `Append(dst, text)` | a text, as it is, where `ParseString` reads it | `Writable(text)` |

```go
dst, err := format.Append([]byte("name="), "Total")
fmt.Println(string(dst), err)
// Output:
// name=Total <nil>
```

**What a format writes, its read reads back as the same text and the same identifier, and what its
read would refuse, the write refuses**, with the same rule and index, or the same constraint and
bound, or the same limit. A refused write answers `dst` as it was, and writes nothing past its
length either. An identifier that a read answered is a text, and is written as one. **The one
exception is a run of marks that the form lengthened**: "a" and 30 of U+0344 is read under NFC to
an identifier of U+00E4 and 59 marks in a row, which a read of it refuses at byte 2 for
`MARKS_IN_A_ROW`, and so the write of it. There is no write to an `io.Writer`: a write to one may
fail half done, and a refused write writes nothing.

### A caller's own refusal

A format made with a `ReadRefusal` or a `WriteRefusal` returns the error that it answers, as it is,
where a read or a write refuses, and makes none of the library's. Each method is handed what was
read or written, then the format that refused, then why:

| Method | Reached by | Handed | A caller does with it |
|---|---|---|---|
| `ReadRefusal.Syntax(text, from, to, f, rule, index, value, valueIndex)` | every read of a text that is no identifier of the profile | the very string the read was given, the same string, and the range; the index into it; the value the form made, and the index in it, where the form changed the range, and `""` and -1 where it did not | says what was wrong and where, quoting the caller's own text or the value |
| `ReadRefusal.Length(text, from, to, f, constraint, count, bound)` | every read of a text whose value is outside the lengths | the same, the value's code points, counted for the call alone, and the bound in force | states the length found and the one allowed |
| `ReadRefusal.Limit(text, from, to, f, limit, bound, index)` | every read of a text past the input ceiling or a run of marks | the same, the limit's figure and where the text passes it | says that the text needs another reader |
| `WriteRefusal.Syntax(text, f, rule, index, value, valueIndex)` | `Append` of a text the read refuses | the caller's own string | as the read's |
| `WriteRefusal.Length(f, constraint, count, bound)` | `Append` of a text whose value is outside the lengths | no text: the count and the bound | states the length and the bound |
| `WriteRefusal.Limit(text, f, limit, bound, index)` | `Append` of a text past a limit | the caller's own string | as the read's |

A read of octets hands its refusal the array up to the range's end as a new string, made for the
call alone, whose every byte is the array's, so that an index into it is one into the array. Where
the range starts at 0 and passes the limits, that string is the copy the form was given, and no
second copy is made. A method is called only where a read or a write refuses: never by a `TryParse`,
a check, or a read or a write that succeeds. Each answers an error and never a value; a nil error
panics, and so does a nil `Value` function. The library's own errors are what a format of a nil
refusal returns. A nil pointer of the caller's type in `ReadRefusal` or `WriteRefusal` is no nil
refusal: it is the caller's, and is called as Go calls a method of a nil pointer, so a method that
reads its receiver panics with Go's runtime error, which is the caller's. A caller that answers some
kinds itself makes the library's for the rest, `&identifier.SyntaxError{Rule: rule, Index: index}`,
since their fields are exported.

```go
format, _ := identifier.NewFormat(identifier.Options{MaxLength: new(int64(8)),
	ReadRefusal: fieldRefusal{"user"}})
_, err := format.Parse("bob!")
fmt.Println(err)
_, err = format.Parse("abcdefghij")
fmt.Println(err)
// Output:
// user "bob!": NOT_IDENTIFIER_CHARACTER at byte 3
// user: 10 code points, and MAX_LENGTH is 8
```

### Binding one read and one write

A method value is a function: `f.Parse` is a `func(string) (string, error)`, `f.ParseRange` a
`func(string, int, int) (string, error)` and `f.Append` a `func([]byte, string) ([]byte,
error)`. The identifier is a `string` and so is the text as given, so a format has two reads of each
of those shapes, `Parse` and `ParseString`, and `Parse` is the one that answers the identifier. It
has one write. A caller that binds a field of a `string` finds them by signature and takes `Parse`
by name; a caller's own type binds through a `Value` function closed over when the binding is made,
and `Append` of the identifier. The test `tie/tie_test.go` binds so.

### From 1.1.0

| 1.1.0 | Now |
|---|---|
| `identifier.Parser{}`, the zero parser | `identifier.Standard` |
| `NewParser(profile, ParserOptions{MaxLength: n})` | `NewFormat(Options{Profile: profile, MaxLength: new(int64(n))})` |
| `ParserOptions.MinLength`, `MaxLength`, each an `int` | `Options.MinLength`, `MaxLength`, each an `*int64`, nil where unset |
| `ParserOptions{MaxLength: 0}`, the default | `Options{}`: a `MaxLength` of 0 is set, and refused |
| `Parser`, `parser.Parse`, `parser.Valid` | `*Format`, `f.Parse`, `f.Valid` |
| `parser.Profile()`, `parser.MinLength()`, `parser.MaxLength()`, the lengths `int` | `f.Profile()`, `f.MinLength()`, `f.MaxLength()`, the lengths `int64` |
| `Parser.MarshalText`, `Parser.UnmarshalText` | none |
| `a == b` of two parsers | does not compile: two formats are compared by their accessors |
| `ConstraintError.Bound`, an `int` | an `int64`, and `ConstraintError.Count` beside it |

### The forms

`Normalization` is NFC (the zero value), NFD, NFKC, NFKD, NFKC_CASEFOLD, ASCII_CASEFOLD or none.
`Apply` gives the form of any text; `IsNormalized` says whether a text is in it. The library asks
`golang.org/x/text/unicode/norm` and answers as it does, but for a run that `norm` cuts: `norm` puts
U+034F COMBINING GRAPHEME JOINER into the output after 30 marks, and after 30 characters of class 0
that compose backward (U+16127, a Hangul vowel, U+0B3E, and U+0F81 once it is taken apart), as a
safeguard that UAX #15 does not have, and the library then answers by UAX #15 with its own
algorithm. The own algorithm reads the pairs that compose from a table made from `norm` once, and
takes Hangul apart by the standard's arithmetic, so that it makes no call of `norm` for a character.
A U+034F that a text has is kept. NFKC_CASEFOLD is made from a generated table, since `cases.Fold`
folds the Cherokee letters to lower case where Unicode folds them to upper.

### Security

`Unicode` is the way in to UTS #39 for one version of Unicode: `Latest()`, `Runtime()` for the
host's, `Of(v)` for one of 15.0, 15.1, 16.0, 17.0 and 18.0. It gives `IsIdentifierAllowed`,
`Skeleton`, `Confusable`, `FirstCollision`, `RestrictedCharacter`, `Scripts`, `ScriptExtensions`
and `RestrictionLevel` with `Admits`, `AdmitsAlso` and `AdmitsIn`. A `ConfusableScope` holds names
and answers `LookAlike(name)`: the name kept of the same skeleton where it is another text, and
never the name itself. A scope is not safe for concurrent use, and keys its map by a hash seeded
for the process, so that no text of an attacker's choosing collides.

### Text forms

Each named value, as `Normalization`, `Rule`, `Version` and `RestrictionLevel`, has `String`,
`MarshalText` and `UnmarshalText`, and `encoding/json` writes it as its name. A `Profile` and a
`ConfusableScope` hold no exported field, so each has a `MarshalText` that returns `ErrNoText`,
which keeps `encoding/json` from writing `{}`. A `Format` has no text form: it is made of options.
So `encoding/json` writes a `*Format` as `{}`, and reads `{}` into a `*Format` field as a new zero
`Format`, which panics at its first use. A struct that holds a format is no type to decode
untrusted JSON into; a caller keeps the options it decodes, and makes the format with `NewFormat`.
`UnmarshalText` refuses a text of more than the default length, 256 bytes. A `Unicode` is written as
its version, by value or by pointer.

`Of`, `Latest` and `Runtime` each give a pointer to a copy of the `Unicode`, so that decoding into
a field that holds one changes nobody else's, and a scope keeps the version it was made of. Two
are equal as values (`*a == *b`) and not as pointers. **The zero values are not alike**: the zero
`Unicode` is the Unicode of 15.0, the oldest, and the zero `ConfusableScope` is of the host's
Unicode, `Runtime()`. A JSON null under `encoding/json/v2` (Go 1.27) sets a field to its zero
value, so a `Unicode` field that is null is 15.0 and not the host's.

## What the Go answers, and what it carries

What turns on Unicode follows the Go that builds the program, and no version is fixed. A Go of
1.26 has Unicode 15.0 and a Go of 1.27 has 17.0.

| Answer | From |
|---|---|
| `ID_Start`, `ID_Continue`, `Default_Ignorable_Code_Point`, `White_Space`, `Pattern_White_Space`, `General_Category` | the Go's `unicode` tables |
| `XID_Start`, `XID_Continue` | the Go's `ID`, less the characters UAX #31 takes out of it, a generated table |
| the forms NFC, NFD, NFKC, NFKD | `golang.org/x/text/unicode/norm`, one of the two dependencies; the library's own for a run that `norm` cuts |
| `Script` | a table of 18.0, narrowed by the characters the Go assigns, so that one it does not assign is Unknown |
| `Script_Extensions`, `Identifier_Status`, the confusables | generated tables, of each version from 15.0 to 18.0, kept narrow by the characters the Go assigns |
| `Joining_Type`, `Bidi_Class`, `Virama`, `NFKC_Casefold` | generated tables |

`HostVersion()` says which Unicode that is. A character a Go of 15.0 does not assign has no
property: it is not an identifier character, and a refusal of it does not claim it is invalid in
18.0. U+200C and U+200D are no `XID_Continue` on a Go of 15.0, so the joiner contexts of UTS #39,
Section 3.1.1.1, admit nothing there: the 111 cases of the suite that need them are skipped on 1.26
and run on 1.27.

## Lengths

A format holds the value to a length in code points. The value is what the profile's form makes of
the text, and a caller can raise the greatest length:

| Field of `Options` | Where it is not set | What it is |
|---|---|---|
| `Profile` | the zero `Profile`: XID and NFC | what an identifier is, and its form |
| `MinLength` | 0 | the least length of the value in code points, an `*int64`, 0 to `MaxLength` |
| `MaxLength` | 256 | the greatest, an `*int64`, 1 to 2,048 |
| `ReadRefusal` | the library's errors | what makes the error of a refused read |
| `WriteRefusal` | the library's errors | what makes the error of a refused write |

A length is a pointer, nil where it is not set. `NewFormat` refuses options that admit nothing with
an `*OptionError`: a length below 0, a `MaxLength` below 1 or past 2,048, and a `MinLength` past the
maximum, which is the default where `MaxLength` is not set. **The error is not to be ignored**: the
`*Format` beside it is nil. A format keeps none of the caller's pointers, and its accessors,
`Profile()`, `MinLength()` and `MaxLength()`, answer what holds in it, the defaults among it, so a
format made again from them reads and writes as it does. The zero `Format` is none that a caller
made, and panics where it is used. The other questions take a text of any size.

A character counts one however many bytes it has. `MinLength` and `MaxLength` count the value after
its form, and not the text: `e` and U+0301 are two code points, which NFC makes one, so a
`MaxLength` of 1 admits them and a `MinLength` of 2 does not. A text of 128 soft hyphens has no
value under `NFKC_CASEFOLD`, and a `MinLength` of 1 refuses it. A refusal for a length is a
`*ConstraintError`, which holds the option, the value's length in code points as `Count` and the
option's figure as `Bound`, and says `code points`: three of U+1D400, of four bytes each, under a
`MinLength` of 4 hold a `Count` of 3. Of a write it is the length of the value of the text it would
have written. The error counts the value whole once it is refused; `Valid`, `Writable` and the
quiet reads count no further than the judgement needs, and make no error.

A text has two limits, which no option sets or moves. The first is 8,192 code points, counted as the
text is given and before its form is applied. A text over it is a `*LimitError` and is refused
before anything else is asked of it: 8,191 soft hyphens and a letter are read under `NFKC_CASEFOLD`,
and 8,192 and a letter are not. It is no multiple of `MaxLength`, so every format refuses the same
text. The ceiling guards the cost of the form, which grows with the text. Each maximal subpart of
bytes that are no UTF-8 counts one code point (`E2 82`, `F0 9F 98`; section 3.9 of the Unicode
Standard), and the `Index` is in bytes. A text of no more bytes than the ceiling is not counted, one
of more than four times it is refused unread, and one between is counted no further than the ceiling
needs. Bytes that are no UTF-8 have no value, so they are refused for their place before the form,
whatever the lengths are.

The second is 30 marks in a row, counted in the text as it is given, and so under every form, `NONE`
and `ASCII_CASEFOLD` among them. A text with a 31st is refused at its first mark, after the ceiling
and a byte that is no UTF-8, and before the form. A mark is a code point whose `General_Category` is
`Mn`, `Mc` or `Me` in the Unicode of the Go that runs, and U+FF9E and U+FF9F, which NFKC makes
marks. A default ignorable that is no mark, such as U+00AD or U+200D, neither counts nor ends a run,
as NFKC_CASEFOLD takes it out; anything else ends one. The limit bounds what the form's reordering
costs: no run is put in order that is over 63 non-starters, so U+1F82 and 30 of U+0344 are read, and
16 of U+0344 alone, whose NFD holds 32 marks in a row.

## Cost

Measured on an Apple M3 Max with Go 1.27.5, by `go test -run '^$' -bench .`. A row checks the
answer of what it times before the clock.

| Call | Text | Time | Allocated |
|---|---|---:|---|
| `Standard.Parse` | 16 code points of ASCII | 175 ns | none |
| `Standard.Parse` | 256 code points of ASCII, the default limit | 2.0 us | none |
| `Parse` | 2,048 accented letters (4,096 bytes), the upper bound | 84 us | none |
| `Parse` | 2,048 code points (3,072 bytes) to be composed | 127 us | 5.7 KB, 3 times |
| `Parse`, NFKC | 256 times U+FDFA (768 bytes), whose value is too long | 91 us | 42 KB, 11 times |
| `Parse`, NFKC | 2,048 times U+FDFA (6,144 bytes), whose value is too long | 735 us | 394 KB, 13 times |
| `Parse`, NFKC_CASEFOLD | "a" and 1,023 times U+1FAF (3,070 bytes), read | 0.50 ms | 70 KB, 12 times |
| `Parse`, NFKC_CASEFOLD | "a" and 8,191 times U+1FAF (24,574 bytes), at the ceiling, whose value is too long | 3.2 ms | 493 KB, 12 times |
| `IsXIDContinue` | one code point | 25 ns | none |
| `ScriptExtensions` | one code point | 47 ns | none |

The dearest text of each of the other questions is found by `TestSearchTheDearestText`, which a
person runs (`LTR8_SEARCH=1`, about 25 minutes a Go) and which `go test` alone does not. It asks
each question of "a" and a run of every character that a Go assigns, at 2,048 characters. It asks
the 200 dearest of them again at 65,536 and the 24 dearest of those at a million. It asks every
character once for the bytes the call allocates, and the three dearest again at 262,144
characters. It fails where it finds a text dearer than the table says, by a third in time or a
twentieth in memory. The time is per megabyte of text, on an Apple M3 Max, and the memory is a
multiple of the text's bytes, which is the same on every run
(`TestNoQuestionCostsMoreThanItsText` holds it to 100):

| Question | Dearest in time | ms a MB, Go 1.27 | Go 1.26 | Dearest in memory | Times the bytes, 1.27 | 1.26 |
|---|---|---:|---:|---|---:|---:|
| `Skeleton` | a run of U+1F93 on 1.27, U+1F94 on 1.26 | 138 | 156 | a run of U+16127 | 83.5 | 65.2, U+0F75 |
| `RestrictionLevel` | a run of U+00B7 on 1.27, U+0965 on 1.26 | 65.5 | 56.7 | none | none | none |
| `Scripts` | the same | 63 | 55.7 | none | none | none |
| `RestrictedCharacter` | a run of U+5B13 on 1.27, U+AC07 on 1.26 | 5.7 | 6 | none | none | none |
| `Profile.Violation` | a run of U+16127 on 1.27, U+0F81 on 1.26 | 69.5 | 66.3 | a run of U+0F81 | 34.1 | 34.1 |
| `NFC.Apply` | a run of U+16127 on 1.27, U+0344 on 1.26 | 58.7 | 70.5 | a run of U+0F81 | 34.1 | 34.1 |
| `NFD.Apply` | a run of U+0F81 | 51 | 63.3 | U+16127 on 1.27, U+0F81 on 1.26 | 36.9 | 34.1 |
| `NFKC.Apply` | a run of U+FDFA, 18 characters out of each | 121 | 133.3 | the same | 66.5 | 66.5 |
| `NFKD.Apply` | the same | 111.3 | 125.7 | the same | 66.5 | 66.5 |
| `NFKCCasefold.Apply` | a run of U+1FAF on 1.27, U+1F8E on 1.26 | 122.3 | 150.3 | a run of U+16127 on 1.27, U+0F81 on 1.26 | 75.7 | 65.2 |
| `IdentifierEnd` | a run of U+0387 | 38 | 38 | none | none | none |
| `JoinerPermitted` | a run of U+20D4 | 18.3 | 18.3 | none | none | none |
| `FirstCollision` | names of 3 bytes, 4.2 million allocations for 1 MB | 117 | not measured | the same | 69 | not measured |

The most that any of them allocates is 83.5 times the bytes of its text, by `Skeleton` of a run
of U+16127. Those questions have no limit on a run of marks. `Parse` has two, and is bounded by
them: its input ceiling of 8,192 code points, which are up to 32,768 bytes, and 30 marks in a row.
The form is put on the whole of a text that passes both, whatever the greatest length is, and the
value's length is judged after.

The ceiling guards the cost of the form, and the run of marks guards what the form costs most, the
reordering of marks. A text of marks in runs of more than 30 would be the dearest of the ceiling,
and is refused at its first mark. These are the dearest that a format reads, each of 8,192 code
points, read by a format of the greatest length 2,048, so that the value is refused for its length
after the form has been put on all of it. The first is U+1F82 and 30 of U+0344, and again and again,
to 8,192 code points: each group is a starter and 30 marks, and makes 63 non-starters in a row to
put in order, the longest a format sorts. The others are U+FDFA, 18 characters out of each under
NFKC, and "a" and 8,191 of U+1FAF, which NFKC_CASEFOLD makes two code points of each and composes.
The best of 8 runs of `BenchmarkParseAtTheCeiling`, on the same machine, and the first text again on
Go 1.26:

| Form | U+1F82 and 30 of U+0344 | U+FDFA | "a" and U+1FAF | 8,192 letters of ASCII | Go 1.26, U+1F82 and U+0344 |
|---|---:|---:|---:|---:|---:|
| `NFC` | 1.4 ms | 0.24 ms | 0.25 ms | 6.5 us | 1.6 ms |
| `NFD` | 1.1 ms | 0.23 ms | 1.1 ms | 6.9 us | 1.5 ms |
| `NFKC` | 1.2 ms | 3.0 ms | 0.25 ms | 6.5 us | 1.6 ms |
| `NFKD` | 1.2 ms | 2.9 ms | 1.1 ms | 6.5 us | 1.5 ms |
| `NFKC_CASEFOLD` | 2.4 ms | 1.9 ms | 3.1 ms | 6.3 us | 2.9 ms |
| `ASCII_CASEFOLD` | 0.15 ms | 0.17 ms | 0.17 ms | 9.8 us | 0.15 ms |
| `NONE` | 0.14 ms | 0.15 ms | 0.16 ms | 2.9 us | 0.14 ms |

The dearest text found of `Parse` in time on Go 1.27 is a refusal for a character of a text that the
form changed: the jamo U+1112 U+1175 U+11A8 2,047 times and "!", with a `MaxLength` of 2,048, under
NFKC_CASEFOLD, about 7.1 ms. The form
composes each three into U+D789, and the index is found by putting 13 prefixes of the text in it,
each up to the whole (`BenchmarkParseOfALongTextRefusedAtItsLastCharacter`; 4.1 ms under NFC and
NFKC, and 2.9 ms for "a", 6,191 U+00AD and "!" under NFKC_CASEFOLD). A text that is refused for its
length, or that is no longer than the ceiling and is read, costs what the table says: the dearest
of those is "a" and 8,191 of U+1FAF under NFKC_CASEFOLD, about 3.1 ms (U+1FAF is one of a tied
family of Greek letters with iota subscript), and U+FDFA 8,192 times under NFKC, about 3.0 ms. On
Go 1.26 they take about 3.7 ms and 3.3 ms. The most that `Parse`
allocates is 1.52 MB, by U+FDFA under NFKC, 62 times its bytes in 13 allocations, and the most for
its bytes is U+1F82 and 30 of U+0344 under NFKC_CASEFOLD, 1.33 MB for 16,649 bytes, 80 times, in 288
allocations. `TestNoQuestionCostsMoreThanItsText` holds both to 100 times.

A refusal for a length holds the count of the value's code points, which `Parse` counts whole once
the value is refused, and `Valid` counts no further than the bound. Its cost is the difference
between the two, over a text of 8,192 code points refused for a `MaxLength` of 2,048, the best of
five runs of `BenchmarkTheCountOfARefusedText` on the same machine:

| Text of 8,192 code points | `Parse`, which counts | `Valid`, which does not | Allocated by `Parse` |
|---|---:|---:|---|
| ASCII | 8.0 us | 6.5 us | the 24 B of the error |
| U+00E9, two octets | 162 us | 151 us | the 24 B of the error |
| U+4E00, three octets | 255 us | 242 us | the 24 B of the error |
| U+1D400, four octets | 311 us | 298 us | the 24 B of the error |
| "a" and 8,191 of `E2 82`, octets that are no UTF-8 | 30 us | 28 us | 40 B in two allocations; no count, since the text is refused at byte 1 before its form |

So the count costs about 0.2 ns a code point of ASCII and 1 to 2 ns of the others, against the form
of the text, which costs the rest. Octets that are no UTF-8 have no value and are never counted.

The scan that finds a run costs about 1.5 us over 8,192 letters of ASCII, which the table's
fourth column holds, and up to a fifth more over 2,048 characters of Han.

A text of 8,192 code points whose marks run past 30 is refused at the run, whatever the form. A
letter and 8,191 marks in descending runs of 24 classes (U+0315 of class 232, U+0301 of 230, U+0316
of 220 and so on down) is refused in 37 us, one in descending runs of two in 28 us, and one that
alternates two in 28 us, under every form, by `BenchmarkParseOfARunOfMarksRefused`. Most of that is
counting the 8,192 code points for the ceiling. A letter and 8,191 of U+0F81, or on Go 1.27 of
U+16127, is of that kind, and is refused in 44 us (U+0F81) and 67 us (U+16127): each is a mark,
and each would be the dearest text without the limit.

The dearest run in memory is one that `norm` cuts. Those are the characters of class 0 that compose
backward, 101 on 17.0 and 80 on 15.0, and U+0F81. `TestNoRunThatNormCutsCostsMoreThanItsText` tries
each after four starters under every form, at 1,024 characters. The dearest of them is NFKC_CASEFOLD
of "a" and 1,024 of U+16126 or U+16127, 86 times its bytes in 24 allocations at that length, and on
15.0 NFC of U+0F73 at 66 times. The 83.5 above is per megabyte of text, where the fixed part of
a call counts for less, so the two figures are of different lengths and do not disagree.

The first read of such a run makes a table of 961 pairs from `norm`, once. It takes about 10 ms,
and allocates about 0.8 MB in 3,600 allocations.

A program carries what it uses alone. Sizes of the section sums of a stripped macOS binary, over
a program that does nothing; "every question" is a program that calls each of the library's
functions and methods once:

| Program asks | Adds |
|---|---:|
| `IsXIDContinue` | 30 KB |
| `JoiningTypeOf` | 29 KB |
| `ScriptOf` | 39 KB |
| `BidiClassOf` | 53 KB |
| `NFC.Apply` | 256 KB |
| `Parse` | 312 KB |
| `Skeleton` | 338 KB |
| every question | 533 KB |

## Choices that the documents left to this port

- A length of `Options` is an `*int64`, nil where it is not set, so that a `MaxLength` of 0 is a
  length a caller set, which `NewFormat` refuses, as the hub's cases `options.lengths.1`, `.11` and
  `.15` state.
- The zero `Format` panics in every method, so that no format is used that `NewFormat` did not make.
- A format has two reads of a `string`'s shape, `Parse` of the identifier and `ParseString` of the
  text as given, and one write, `Append`, of a text where `ParseString` reads it: an identifier is a
  text, and is written as one. The write takes the bare names `Append` and `Writable`, as a format
  of one write does, and not the `AppendString` of a text beside a write of the value.
- A read of octets judges the limits where the octets are and copies the range once to put it in
  the form, so its check allocates that copy.
- A `*SyntaxError` holds a rule and an index into the text passed, and nothing of the text, the
  value included.
- `Of`, `Latest` and `Runtime` give a pointer to a copy each time, so that no `Unicode` is shared.
- `LookAlike` omits the name itself, and answers the name kept of the skeleton.
- `Script_Extensions` of a character the Go does not assign is the file's set where the version's
  file lists one, and Unknown otherwise.
- A text that is no UTF-8 is refused like a lone surrogate. An index inside a character is read as
  a byte that is no UTF-8. The `CodePoint` of such a violation is U+FFFD.
- NFKC_CASEFOLD and the forms of a text that is no UTF-8 are not idempotent where removing a
  character joins the bytes either side of it into one. A skeleton is not idempotent in some
  versions, such as U+FE81 on 15.0.

## Origin

The library is written from the documents of its hub,
[ltr8-io/ltr8-unicode-identifier](https://github.com/ltr8-io/ltr8-unicode-identifier):
`docs/answers.md`, what each question answers; `docs/parser.md`, what a parser of identifiers reads
and refuses; `docs/surface.md`, each question's name; and `docs/differences.md`, where a port
answers otherwise on purpose. Its tables are generated from the hub's `ucd/` directory, and its
format is held to the hub's stated cases, `conformance/cases/`, at the commit that
`scripts/fetch-references.sh` pins, by the reader of version 3 of the case format in `hubsuite/`.
The standards are
[UAX #31](https://www.unicode.org/reports/tr31/),
[UAX #15](https://www.unicode.org/reports/tr15/) and
[UTS #39](https://www.unicode.org/reports/tr39/), and the Unicode Standard's chapter 3 for the
folds.

## Requirements

Go 1.26.0 or later. Two dependencies: `ltr8.io/unicode-units` v1.0.1, of the ltr8 family, which
counts the input ceiling and the value's lengths in code points and finds where a text is no UTF-8;
and `golang.org/x/text`, for normalization.

## Building

```bash
./scripts/fetch-references.sh   # the hub's data, suite and tools, and NormalizationTest.txt
go test ./...                   # hubsuite/ runs the hub's tool, on a Python of 3.13 or later
go run ./internal/gen           # write the tables again from the data
```

The tables are generated from the hub's `ucd/` directory by `internal/gen`, and CI writes them
again and compares. `CLAUDE.md` lists the steps of a change.

## Issues and contributions

Every port of the project answers the same questions, and the ports agree on `MAJOR.MINOR`, and the
patch is each port's own: every port at one `MAJOR.MINOR` gives the same answers, but for the
[differences the hub
lists](https://github.com/ltr8-io/ltr8-unicode-identifier/blob/main/docs/differences.md).

A problem with this library, or with the project, is reported at the hub's
[issues](https://github.com/ltr8-io/ltr8-unicode-identifier/issues), whichever port it concerns.
Pull requests are not accepted here: the ports must answer alike, so a change is made by the
project across every port at once, from an issue at the hub, which a pull request to one port
cannot do. The hub's
[CONTRIBUTING.md](https://github.com/ltr8-io/ltr8-unicode-identifier/blob/main/CONTRIBUTING.md)
gives the policy in full.

## Licence

Copyright (c) 2026, [Litterat Pty Ltd](https://litterat.io).

Apache License 2.0; see [LICENSE](LICENSE). The Unicode data files the tables are made from are
under the Unicode License V3; see [LICENSE-unicode.txt](LICENSE-unicode.txt) and
[NOTICE](NOTICE).
