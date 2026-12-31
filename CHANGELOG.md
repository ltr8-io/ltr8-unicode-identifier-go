# Changelog

What each version of `ltr8.io/unicode-identifier` changed. Its `MAJOR.MINOR` is the project's, the
same in every port; its patch is this port's own.

## 1.2.0 - YYYY-MM-DD

The parser becomes a format, which reads and writes an identifier under one set of options, for
ltr8-io/ltr8-io-standards#99. The suite's pin moves to ltr8-io/ltr8-unicode-identifier at
`ec686f6`, which is written to version 3 of the case format, and the shared reader of version 3
asks it. Against 1.1.0 it removes released names; each break is listed here.

What a caller of 1.1.0 loses:

- `Parser`, with its `Parse`, `Valid`, `Profile`, `MinLength`, `MaxLength`, `MarshalText` and
  `UnmarshalText`; `NewParser`; and `ParserOptions`.
- The zero `Parser`, which read as the default parser. The zero `Format` panics in every method,
  and `Standard` is the format of no option.
- `==` of two parsers. A `Format` is used as a `*Format`, and two of them do not compare: they are
  compared by their accessors.

What it gains:

- `Format`, used as a `*Format`: one immutable value that reads an identifier and writes one, made
  by `NewFormat` from `Options`: `Profile`, `MinLength` and `MaxLength`, each an `*int64` and nil
  where unset, and `ReadRefusal` and `WriteRefusal`. `Standard` is the format of the zero `Profile`
  and no other option. `Profile()`, `MinLength()` and `MaxLength()` answer what holds in a format,
  the defaults among it.
- Its reads, each of a `string`, a range of one and a range of a `[]byte`: `Parse`, `ParseRange`
  and `ParseBytes`, of the identifier; `TryParse` and its two, which answer `false` and make no
  error where the read refuses; `ParseString` and its two, which answer the text as given, judged
  as `Parse` judges it, and `TryParseString` and its two; and `Valid`, `ValidRange` and
  `ValidBytes`. An index of a range counts from the start of the text given. A read of octets
  judges the limits where the octets are. A range out of the text panics before any octet is read,
  and of a `[]byte` past its length, whatever its capacity.
- `ParseValue`, `ParseValueRange` and `ParseValueBytes`, and a `TryParseValue` of each, with the
  function type `Value`: a value of the caller's, made of the text, the range and the identifier,
  called only once the text is read.
- Its write, `Append`, which appends a text to a `[]byte` where `ParseString` reads it, with
  `Writable`; the format has one write, so it takes the bare names. What a format writes its read
  reads back as the same text and identifier, and what its read would refuse the write refuses
  alike; an identifier whose form lengthened a run of
  marks past 30 is the one exception. A refused write answers the destination as it was.
- `ReadRefusal` and `WriteRefusal`, interfaces whose methods make the error a refused read or write
  returns, each handed the format: a read's `Syntax`, `Length` and `Limit` the very string the read
  was given and its range, of octets the array to the range's end as a string, `Syntax` the value
  the form made and the index in it, and `Length` the count in code points and the bound; a
  write's `Syntax` and `Limit` the caller's own string, and `Length` no text. A nil one is the
  library's errors; a nil pointer of the caller's type is the caller's, and is called. A refusal
  that answers a nil error panics.

What it must change:

- Each removed call becomes a call on a format, and the README's table, From 1.1.0, gives the one
  for each. `ParserOptions{MaxLength: 256}` becomes `Options{MaxLength: new(int64(256))}`. The
  format beside an error of `NewFormat` is nil, where the `Parser` beside one was the zero one.
- A `MaxLength` of 0 is a length set, and `NewFormat` refuses it, as it does any below 1: 1.1.0
  read it as the default, 256. A nil `MaxLength` is the default. The hub's cases
  `options.lengths.1`, `.11` and `.15` state the refusal, which the Allowed differences of the
  hub's cases let the Go of 1.1.0 read as the default; `options.lengths.12`, of a `MinLength` of
  -1 beside it, both refuse for the `MinLength`.
- `Parser.MarshalText` answered an error, so that `encoding/json` wrote no parser. A `Format` has
  no text form: `encoding/json` writes a `*Format` as `{}`, and reads `{}` into a `*Format` field as
  a new zero `Format`, which panics at its first use. A struct that holds a format is no type to
  decode untrusted JSON into: a caller decodes the options, and makes the format with `NewFormat`.
- `ConstraintError.Bound` is an `int64`, and was an `int`. `MinLength()` and `MaxLength()` answer an
  `int64`, and answered an `int`.
- `ConstraintError` holds `Count`, an `int64` before `Bound`: the value's length in code points,
  which the bound refused, of a read and of a write alike, and -1 of a constraint that is no length.
  So `*ce == identifier.ConstraintError{Constraint: c, Bound: b}` no longer holds of a refusal; a
  caller compares `Constraint` and `Bound`, or sets `Count`. The error is 24 bytes, and was 16. The
  limits, `*LimitError`, are unchanged.

No answer of a read changed but those of a `MaxLength` of 0: every text is read or refused as 1.1.0
read or refused it, for the same reason at the same index.

## 1.1.0 - 2026-12-17

The first release. It answers the identifier properties of UAX #31, the normalization forms of
UAX #15, and the profiles, skeletons, restriction levels and collisions of UTS #39, and reads an
identifier with a parser that refuses a text with a rule and an index. The module requires
`ltr8.io/unicode-units` v1.0.1, of the ltr8 family, which counts a length, and
`golang.org/x/text`, for the forms.

The parser:

- **Lengths.** A parser's `MinLength` and `MaxLength` count the value, which is the text in the
  profile's form: `e` and U+0301 are one code point under NFC. They are in code points, 256 by
  default and 2,048 at most. A character is one however many bytes it has, and so is each maximal
  subpart of bytes that are no UTF-8 (Unicode section 3.9). A `*ConstraintError` says `code
  points`, and its `Bound` is the figure the length was held to.
- **Limits that no option moves.** A text over 8,192 code points, counted as given and before the
  form, is a `*LimitError` whose `Limit` is `LimitInputLength` (`INPUT_LENGTH`), whose `Bound` is
  8192 and whose `Index` is the byte where the 8,193rd code point starts. A text with more than 30
  marks in a row is one whose `Limit` is `LimitMarksInARow` (`MARKS_IN_A_ROW`), whose `Bound` is
  30 and whose `Index` is the byte where the run's first mark starts. A mark is a code point of
  `General_Category` `Mn`, `Mc` or `Me`, and U+FF9E and U+FF9F; a default ignorable that is no
  mark neither counts nor ends a run. The run is counted in the text as it is given, before the
  form, so it holds under every form, `NONE` and `ASCII_CASEFOLD` among them. It bounds what the
  form's reordering costs.
- **Order.** The ceiling, then a byte that is no UTF-8, then the marks in a row, then the form,
  then the lengths of the value, then the rules. Bytes that are no UTF-8 are refused for their
  place, whatever the lengths are.
- **The refusals** are a `ParserError`, an interface that `*SyntaxError`, `*ConstraintError` and
  `*LimitError` alone implement, the target of `errors.As`. A later version may add a kind, so a
  switch over it has a `default`.
- **A refusal holds nothing of the text**, written or escaped. A `*SyntaxError` is a `Rule` and a
  byte `Index` into the text as it was passed, whether or not the form changed it: where the form
  changed the text, the start of the character written whose form holds the character refused, a
  run that the form composes or reorders as one being answered by its start. A caller that wants
  the value asks `profile.Normalization().Apply(text)` and `Profile.Violation` of it
  ([#58](https://github.com/ltr8-io/ltr8-unicode-identifier/issues/58)).

The conformance suite is read at the hub's commit `863ef28`
([#30](https://github.com/ltr8-io/ltr8-unicode-identifier/issues/30),
[#34](https://github.com/ltr8-io/ltr8-unicode-identifier/issues/34),
[#42](https://github.com/ltr8-io/ltr8-unicode-identifier/issues/42),
[#55](https://github.com/ltr8-io/ltr8-unicode-identifier/issues/55),
[#62](https://github.com/ltr8-io/ltr8-unicode-identifier/issues/62)).
