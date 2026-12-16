# Changelog

What each version of `ltr8.io/unicode-identifier` changed. Its `MAJOR.MINOR` is the project's, the
same in every port; its patch is this port's own.

## Unreleased

- Changed: the refusals of a read are a `ParserError`, an interface that `*SyntaxError` and
  `*ConstraintError` alone implement, the target of `errors.As` for either; a later version may add
  a kind, so a switch over it has a default. `*ParseError` is `*SyntaxError`, and
  `ConstraintError.Limit` is `Bound`, the figure the length was held to. The conformance suite is
  pinned to the hub's `main` of 2026-12-16, which lists no limit of this library. (`Refs
  ltr8-io/ltr8-unicode-identifier#62`)
- The first implementation, from the hub's issue
  [ltr8-io/ltr8-unicode-identifier#42](https://github.com/ltr8-io/ltr8-unicode-identifier/issues/42):
  the identifier properties of UAX #31, the normalization forms of UAX #15, the profiles,
  skeletons, restriction levels and collisions of UTS #39, and a parser that refuses with a rule
  and a byte index. A parser's `MinLength` and `MaxLength` count code points, 256 by default and
  2,048 at most: a character is one however many bytes it has, and so is each maximal subpart of
  bytes that are no UTF-8 (Unicode section 3.9). A `*ConstraintError` says `code points`. The module
  requires `ltr8.io/unicode-units` v1.0.0, of the ltr8 family, besides `golang.org/x/text`. A
  refusal holds no character of the text, written or escaped, and the byte `Index` and `InForm` stay
  as the hub's cases state them
  ([#55](https://github.com/ltr8-io/ltr8-unicode-identifier/issues/55),
  [#58](https://github.com/ltr8-io/ltr8-unicode-identifier/issues/58)).
