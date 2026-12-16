# Changelog

What each version of `ltr8.io/unicode-identifier` changed. Its `MAJOR.MINOR` is the project's, the
same in every port; its patch is this port's own.

## Unreleased

- Changed: the `Index` of a `*SyntaxError` is into the text the caller passed, in bytes, and the
  refusal holds nothing of the value: `SyntaxError.InForm` is removed, and the message no longer
  says "of the text in the profile's form". Where the form changed the text, the index is the start
  of the character written whose form holds the character refused; a run that the form composes
  or reorders as one is answered by its start, and a character that the form deletes is passed over
  to the next. It is found by putting O(log n) prefixes of the text in the form, and not each of
  them. The same refusal as the Java's. A caller that wants the value makes it with
  `Profile.Normalization().Apply(text)` and `Profile.Violation` of it. The conformance suite is
  pinned to the hub's `main` at 863ef287a1c69df5f642c4c51a617da12b08a6af, whose cases state every
  index into the input. (`Refs ltr8-io/ltr8-unicode-identifier#58`)
- Added: a text with more than 30 marks in a row is refused as a second limit, a `*LimitError`
  whose `Limit` is `LimitMarksInARow` (`MARKS_IN_A_ROW`), whose `Bound` is 30 and whose `Index` is
  the byte where the run's first mark starts. A mark is a code point of `General_Category` `Mn`,
  `Mc` or `Me`, and U+FF9E and U+FF9F; a default ignorable that is no mark neither counts nor ends
  a run. The run is counted in the text as it is given, before the form, so it holds under every
  form, `NONE` and `ASCII_CASEFOLD` among them, and no option moves it. It bounds what the form's
  reordering costs. It is judged after the input ceiling and a byte that is no UTF-8, and before
  the form, the value's length and the profile. The conformance suite is pinned to the hub's
  `main` at da91fab6b9def6e69d3d4793e67a583c288eb934, which adds the
  `choice-marks-in-a-row` family. (`Refs ltr8-io/ltr8-unicode-identifier#34`)
- Changed: a parser's `MinLength` and `MaxLength` count the value, which is the text in the
  profile's form, and no longer the text as it is given: `e` and U+0301 are one code point under
  NFC. A text over 8,192 code points, counted as given and before the form, is refused first, as a
  limit that no option moves: a `*LimitError` whose `Limit` is `LimitInputLength` (`INPUT_LENGTH`),
  whose `Bound` is 8192 and whose `Index` is the byte where the 8,193rd code point starts. It is
  a `ParserError`, and a switch over one needs its `default`. Bytes that are no UTF-8 are refused
  for their place before the form, whatever the lengths are. The order is the ceiling, then a byte
  that is no UTF-8, then the form, then the lengths of the value, then the rules. The conformance
  suite is pinned to the hub's `main` of 2026-12-16, whose README lists this one limit.
  (`Refs ltr8-io/ltr8-unicode-identifier#30, #62`)
- Changed: the refusals of a read are a `ParserError`, an interface that `*SyntaxError` and
  `*ConstraintError` alone implement, the target of `errors.As` for either; a later version may add
  a kind, so a switch over it has a default. `*ParseError` is `*SyntaxError`, and
  `ConstraintError.Limit` is `Bound`, the figure the length was held to. The conformance suite is
  pinned to the hub's `main` of 2026-12-16. (`Refs ltr8-io/ltr8-unicode-identifier#62`)
- The first implementation, from the hub's issue
  [ltr8-io/ltr8-unicode-identifier#42](https://github.com/ltr8-io/ltr8-unicode-identifier/issues/42):
  the identifier properties of UAX #31, the normalization forms of UAX #15, the profiles,
  skeletons, restriction levels and collisions of UTS #39, and a parser that refuses with a rule
  and a byte index. A parser's `MinLength` and `MaxLength` count code points, 256 by default and
  2,048 at most: a character is one however many bytes it has, and so is each maximal subpart of
  bytes that are no UTF-8 (Unicode section 3.9). A `*ConstraintError` says `code points`. The module
  requires `ltr8.io/unicode-units` v1.0.0, of the ltr8 family, besides `golang.org/x/text`. A
  refusal holds no character of the text, written or escaped, and the byte `Index` is as the hub's
  cases state it
  ([#55](https://github.com/ltr8-io/ltr8-unicode-identifier/issues/55),
  [#58](https://github.com/ltr8-io/ltr8-unicode-identifier/issues/58)).
