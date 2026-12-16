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
import identifier "ltr8.io/unicode-identifier"
```

## Use

```go
parser, err := identifier.NewParser(identifier.Profile{}, identifier.ParserOptions{})
name, err := parser.Parse("cafe\u0301") // "caf\u00e9", in NFC
_, err = parser.Parse("user-name")      // *SyntaxError: NOT_IDENTIFIER_CHARACTER at byte 4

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

`Parse` refuses with a `*SyntaxError`, which holds a `Rule` and a byte `Index`, or a
`*ConstraintError` for the length, which holds the figure it held the text to as `Bound`. Both are a
`ParserError`, an interface that these two types alone implement: `errors.As` finds either by it,
and a type switch over one has a `default`, since a later version may add a kind. The rules, in the
order they are judged:

| Rule | A character that |
|---|---|
| `EMPTY` | there is none of |
| `NOT_START_CHARACTER` | cannot start an identifier, at byte 0 |
| `JOINER_OUT_OF_CONTEXT` | is U+200C or U+200D where the contexts of UTS #39, Section 3.1.1.1, do not admit it |
| `MEDIAL_AFTER_MEDIAL` | is a medial character that follows another |
| `NOT_IDENTIFIER_CHARACTER` | no set of the profile holds |
| `MEDIAL_AT_END` | is a medial character that ends the text |

A minor version may add a rule; a caller that matches every rule keeps a default arm.

A byte that is no UTF-8 is refused as a lone surrogate is in the other ports, as
`NOT_IDENTIFIER_CHARACTER` (or `NOT_START_CHARACTER` at the start), at the first of such bytes and
before the form is applied. A `*SyntaxError` holds the rule, the index and `InForm`, and no text.
Where the form changed the text, `InForm` is true and the index points into
`profile.Normalization().Apply(text)`, which a caller makes for itself where it wants the character.
**A position that is none is -1.** A `*SyntaxError` has no field, message or encoding (`%v`, `%+v`,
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
| the forms NFC, NFD, NFKC, NFKD | `golang.org/x/text/unicode/norm`, one of the two dependencies; the library's own for a run that `norm` cuts |
| `Script` | a table of 18.0, narrowed by the characters the Go assigns, so that one it does not assign is Unknown |
| `Script_Extensions`, `Identifier_Status`, the confusables | generated tables, of each version from 15.0 to 18.0, kept narrow by the characters the Go assigns |
| `Joining_Type`, `Bidi_Class`, `Virama`, `NFKC_Casefold` | generated tables |

`HostVersion()` says which Unicode that is. A character a Go of 15.0 does not assign has no
property: it is not an identifier character, and a refusal of it does not claim it is invalid in
18.0. U+200C and U+200D are no `XID_Continue` on a Go of 15.0, so the joiner contexts of UTS #39,
Section 3.1.1.1, admit nothing there: the 107 cases of the suite that need them are skipped on 1.26
and run on 1.27.

## Lengths

A parser holds a text to a length in code points, judged before the text is parsed. A caller can
raise it:

| Limit | Default | Upper bound |
|---|---:|---:|
| `ParserOptions.MaxLength` (0 is the default) | 256 | 2,048 |
| `ParserOptions.MinLength` | 0 | `MaxLength` |

A length outside the bounds is an `*OptionError`. The other questions take a text of any size.

A character counts one however many bytes it has, and each maximal subpart of bytes that is no UTF-8
(`E2 82`, `F0 9F 98`) counts one (section 3.9 of the Unicode Standard). The length is of the text as
it is given, before the form is applied: `e` and U+0301 are two. A text of no more bytes than the
limit is not counted, one of more than four times it is refused unread, and one between is counted
no further than the limit needs. A refusal for a length is a `*ConstraintError`, which holds the
option and its limit, and says `code points`. The upper bound in bytes is up to 8,192.

## Cost

Measured on an Apple M3 Max with Go 1.27.5, by `go test -run '^$' -bench .`. A row checks the
answer of what it times before the clock.

| Call | Text | Time | Allocated |
|---|---|---:|---|
| `Parse` | 16 code points of ASCII | 147 ns | none |
| `Parse` | 256 code points of ASCII, the default limit | 1.9 us | none |
| `Parse` | 2,048 accented letters (4,096 bytes), the upper bound | 75 us | none |
| `Parse` | 2,048 code points (3,072 bytes) to be composed | 109 us | 5.7 KB, 3 times |
| `Parse`, NFKC | 256 times U+FDFA (768 bytes), refused for a character | 88 us | 42 KB, 11 times |
| `Parse`, NFKC | 2,048 times U+FDFA (6,144 bytes), refused for a character | 702 us | 394 KB, 13 times |
| `Parse`, NFKC_CASEFOLD | "a" and 2,047 times U+16127 (8,189 bytes), the dearest in time | 1.05 ms | 625 KB, 23 times |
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
of U+16127. `Parse` is bounded by its length, 2,048 code points, which are up to 8,192 bytes. The
dearest text for it in time is "a" and 2,047 of U+16127 under NFKC_CASEFOLD, which takes about
1.05 ms on Go 1.27 and allocates about 625 KB, 76.3 times its bytes and the most that `Parse`
allocates. On 1.26 the same text takes about 0.1 ms, and the dearest is "a" and a run of U+0F81,
about 1.0 ms and 382 KB.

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

- `ParserOptions.MaxLength` of 0 is the default length, so that the zero options are a parser.
- A `*SyntaxError` holds a rule, an index and `InForm`, and no text, until the owner decides whether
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

Go 1.26.0 or later. Two dependencies: `ltr8.io/unicode-units` v1.0.0, of the ltr8 family, which
counts a parser's lengths in code points and finds where a text is no UTF-8; and
`golang.org/x/text`, for normalization.

## Building

```bash
./scripts/fetch-references.sh   # the hub's data and suite, and Unicode's NormalizationTest.txt
go test ./...
go run ./internal/gen           # write the tables again from the data
```

The tables are generated from the hub's `ucd/` directory by `internal/gen`, and CI writes them
again and compares. `CLAUDE.md` lists the steps of a change.

## Issues and contributions

Every port of the project answers the same questions, and the ports agree on `MAJOR.MINOR`, and the
patch is each port's own: every port at one `MAJOR.MINOR` gives the same answers, but for the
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
