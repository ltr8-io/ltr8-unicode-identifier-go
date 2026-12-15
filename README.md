# ltr8-unicode-identifier-go

`identifier` is a Go package that answers what an identifier is, and whether two look alike. It has
the identifier properties of [UAX #31](https://www.unicode.org/reports/tr31/), the normalization
forms of [UAX #15](https://www.unicode.org/reports/tr15/), and the profiles, skeletons,
restriction levels and collisions of [UTS #39](https://www.unicode.org/reports/tr39/). It reads an
identifier with a parser, and tells a caller why and where a text is refused.

It is the Go port of the ltr8-unicode-identifier project, one library in several languages, whose
hub is [ltr8-io/ltr8-unicode-identifier](https://github.com/ltr8-io/ltr8-unicode-identifier). The
documentation of the ltr8 libraries is published at https://ltr8.io. Nothing is released.

```go
import identifier "github.com/ltr8-io/ltr8-unicode-identifier-go"
```

## Use

```go
parser, err := identifier.NewParser(identifier.Profile{}, identifier.ParserOptions{})
name, err := parser.Parse("cafe\u0301") // "caf\u00e9", in NFC
_, err = parser.Parse("user-name")      // *ParseError: NOT_IDENTIFIER_CHARACTER at byte 4

u := identifier.Latest()
u.Skeleton("paypal") == u.Skeleton("p\u0430ypal") // true: a Cyrillic a
u.RestrictionLevel("p\u0430ypal")                  // MINIMALLY_RESTRICTIVE
```

A `Profile` says what an identifier is: a Start set, a Continue set and medial characters allowed
between them, each made of a base (`XID`, `ID`, `ASCII` or `NoBase`), what the profile adds and
what it excludes, and the form that an identifier is in. The zero `Profile` is the plain one: XID,
no addition and NFC. `NewProfile` refuses a profile that admits nothing or is ambiguous with a
`*ProfileError` that lists every fault. A `Parser` holds a profile to a length.

### What a refusal says

`Parse` refuses with a `*ParseError`, which holds a `Rule` and a byte `Index`, or a
`*ConstraintError` for the length. The rules, in the order they are judged:

| Rule | A character that |
|---|---|
| `EMPTY` | there is none of |
| `NOT_START_CHARACTER` | cannot start an identifier, at byte 0 |
| `JOINER_OUT_OF_CONTEXT` | is U+200C or U+200D where the contexts of UTS #39, Section 3.1.1.1, do not admit it |
| `MEDIAL_AFTER_MEDIAL` | is a medial character that follows another |
| `NOT_IDENTIFIER_CHARACTER` | no set of the profile holds |
| `MEDIAL_AT_END` | is a medial character that ends the text |

A byte that is no UTF-8 is refused as a lone surrogate is in the other ports, as
`NOT_IDENTIFIER_CHARACTER` (or `NOT_START_CHARACTER` at the start), at the first of such bytes and
before the form is applied. A `*ParseError` holds the rule, the index and `InForm`, and no text.
Where the form changed the text, `InForm` is true and the index points into
`profile.Normalization().Apply(text)`, which a caller makes for itself where it wants the character.
**A position that is none is -1.** A `*ParseError` has no field, message or encoding (`%v`, `%+v`,
`%#v` or `json.Marshal`) that holds a character of the text, so a log of a refusal never writes what
a user typed. A `Violation`, which `Profile.Violation` and `RestrictedCharacter` answer, holds the
code point it found as a field and prints none. Whether a refusal may hold the text is the owner's
to decide, and the family rule holds until he does.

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
`MarshalText` and `UnmarshalText`, and `encoding/json` writes it as its name. A `Profile`, a
`Parser` and a `ConfusableScope` hold no exported field, so each has a `MarshalText` that returns
`ErrNoText`, which keeps `encoding/json` from writing `{}`. `UnmarshalText` refuses a text of more
than the default length, 256 bytes. A `Unicode` is written as its version, by value or by pointer.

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
| the forms NFC, NFD, NFKC, NFKD | `golang.org/x/text/unicode/norm`, the one dependency; the library's own for a run that `norm` cuts |
| `Script` | a table of 18.0, narrowed by the characters the Go assigns, so that one it does not assign is Unknown |
| `Script_Extensions`, `Identifier_Status`, the confusables | generated tables, of each version from 15.0 to 18.0, kept narrow by the characters the Go assigns |
| `Joining_Type`, `Bidi_Class`, `Virama`, `NFKC_Casefold` | generated tables |

`HostVersion()` says which Unicode that is. A character a Go of 15.0 does not assign has no
property: it is not an identifier character, and a refusal of it does not claim it is invalid in
18.0. U+200C and U+200D are no `XID_Continue` on a Go of 15.0, so the joiner contexts of UTS #39,
Section 3.1.1.1, admit nothing there: the 107 cases of the suite that need them are skipped on 1.26
and run on 1.27.

## Lengths

A parser holds a text to a length in bytes, judged before any byte is read. A caller can raise it:

| Limit | Default | Upper bound |
|---|---:|---:|
| `ParserOptions.MaxLength` (0 is the default) | 256 | 2,048 |
| `ParserOptions.MinLength` | 0 | `MaxLength` |

A length outside the bounds is an `*OptionError`. The other questions take a text of any size.

## Cost

Measured on an Apple M3 Max with Go 1.27.5, by `go test -run '^$' -bench .`. A row checks the
answer of what it times before the clock.

| Call | Text | Time | Allocated |
|---|---|---:|---|
| `Parse` | 16 bytes of ASCII | 148 ns | none |
| `Parse` | 256 bytes of ASCII, the default limit | 1.9 us | none |
| `Parse` | 2,048 bytes of accented letters, the upper bound | 34 us | none |
| `Parse` | 2,040 bytes to be composed | 69 us | 4 KB, 3 times |
| `Parse`, NFKC | 85 times U+FDFA, 255 bytes, refused for a character | 30 us | 12 KB |
| `Parse`, NFKC | 682 times U+FDFA, 2,046 bytes, refused for a character | 236 us | 135 KB, 13 times |
| `Parse`, NFKC_CASEFOLD | "a" and 511 times U+16127, 2,045 bytes | 262 us | 153 KB, 23 times |
| `IsXIDContinue` | one code point | 25 ns | none |
| `ScriptExtensions` | one code point | 47 ns | none |

The dearest texts of the other questions, from `BenchmarkDearest`, at 1,048,576 characters. Time
is in line with the text, and the memory a call allocates is a multiple of its bytes, which is at
most 100 whichever the text (`TestNoQuestionCostsMoreThanItsText`):

| Question | Text | Time per MB of text | Memory as a multiple of the text's bytes |
|---|---|---:|---:|
| `NFKCCasefold.Apply` | "a" and a run of U+16127, which composes backward | 112 ms | 76 |
| `NFKCCasefold.Apply` | "a" and a run of U+0F81 | 109 ms | 65 |
| `NFKC.Apply` | U+FDFA, 18 characters out of each | 115 ms | 69 |
| `FirstCollision` | names of 3 bytes, 4.2 million allocations for 1 MB | 117 ms | 69 |
| `NFKCCasefold.Apply` | a run of marks to reorder | 57 ms | 33 |
| `NFC.Apply` | a run of marks to reorder | 26 ms | 17 |
| `Skeleton` | characters of many expansions | 24 ms | 17 |
| `RestrictionLevel`, `Scripts` | many different Han characters | 12 ms | none |
| `JoinerPermitted` | a joiner after a run of marks | 20 ms | none |

The dearest text is a run that `norm` cuts: of the characters of class 0 that compose backward,
101 on 17.0 and 80 on 15.0, and U+0F81, `TestNoRunThatNormCutsCostsMoreThanItsText` tries each
after four starters under every form, at 1,024 characters, and the dearest of them in memory is
NFKC_CASEFOLD of "a" and a run of U+16126 or U+16127, 86 times its bytes in 24 allocations, or 66
times, of U+0F73, on 15.0. The first read of such a run makes a table of 961 pairs from `norm`, in
about 10 ms, once.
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

- `ParserOptions.MaxLength` of 0 is the default length, so that the zero options are a parser.
- A `*ParseError` holds a rule, an index and `InForm`, and no text, until the owner decides whether
  a refusal may hold the value.
- `Of`, `Latest` and `Runtime` give a pointer to a copy each time, so that no `Unicode` is shared.
- `LookAlike` omits the name itself, and answers the name kept of the skeleton.
- `Script_Extensions` of a character the Go does not assign is the file's set where the version's
  file lists one, and Unknown otherwise.
- A text that is no UTF-8 is refused like a lone surrogate. An index inside a character is read as
  a byte that is no UTF-8. The `CodePoint` of such a violation is U+FFFD.
- NFKC_CASEFOLD and the forms of a text that is no UTF-8 are not idempotent where removing a
  character joins the bytes either side of it into one. A skeleton is not idempotent in some
  versions, such as U+FE81 on 15.0.

## Requirements

Go 1.26.0 or later. One dependency: `golang.org/x/text`, for normalization.

## Building

```bash
./scripts/fetch-references.sh   # the hub's data and suite, and Unicode's NormalizationTest.txt
go test ./...
go run ./internal/gen           # write the tables again from the data
```

The tables are generated from the hub's `ucd/` directory by `internal/gen`, and CI writes them
again and compares. `CLAUDE.md` lists the steps of a change.

## Issues and contributions

Every port of the project answers the same questions, and the same version number means the same
answers in each, but for the
[differences the hub lists](https://github.com/ltr8-io/ltr8-unicode-identifier/blob/main/docs/differences.md).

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
