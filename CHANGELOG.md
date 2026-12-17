# Changelog

What each version of `ltr8.io/unicode-identifier` changed. Its `MAJOR.MINOR` is the project's, the
same in every port; its patch is this port's own.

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
