// Package identifier answers what an identifier is, and whether two look alike: the identifier
// characters of UAX #31, the normalization forms of UAX #15, and the profiles, skeletons,
// restriction levels and collisions of UTS #39. It reads and writes an identifier with a format.
//
// # A profile and a format
//
// A [Profile] says what an identifier is: Start, Continue characters and medial ones between them,
// each set made of a base ([XID], [ID], [ASCII] or [NoBase]), what the profile adds and what it
// excludes, and the form that an identifier is in. [NewProfile] refuses a profile that admits
// nothing or is ambiguous with a [*ProfileError]. The zero Profile is the plain one: XID, no
// addition and NFC. A [Format], from [NewFormat] or [Standard], holds a profile to a length of the
// value, which is the text in the profile's form, 256 code points by default and 2,048 at most,
// and a text to an input ceiling of 8,192 code points and to 30 marks in a row, which no option
// moves. [Format.Parse] answers the identifier a text is, in the profile's form, or refuses it
// with a [*SyntaxError], which holds a rule and an index, a [*ConstraintError] for the value's
// length, or a [*LimitError] for a text over the ceiling or with a longer run of marks; a caller
// that gives the format a [ReadRefusal] makes the error itself. [Format.ParseString] answers the
// text as it was given, and [Format.AppendString] writes it.
//
// A refusal holds no character of the text it refuses, in a message, a field or a printed or
// encoded form. The index of a refusal is into the text the caller passed, where the form changed
// it too: it is the start of the character written whose form holds the one refused.
//
// # Texts and indexes
//
// A text is a string, which holds any bytes, and an index counts bytes. A byte that is part of no
// UTF-8 character is refused as the hub's rules refuse a lone surrogate, at the first of them,
// before the form is applied. A position that is none is -1. An index outside the text panics, as a
// slice does; one inside a character is read as a byte that is no UTF-8.
//
// # Unicode versions
//
// What turns on Unicode follows the Go that builds the program: [IsIDStart], [IsXIDContinue] and
// the other properties, and the forms, which are [golang.org/x/text/unicode/norm]'s but for a run
// of marks past 30, which are UAX #15's. [HostVersion] says which version that is. A [Unicode],
// from [Of], [Latest] or [Runtime], is the way in to the tables of UTS #39 of one version, 15.0 to
// 18.0, whatever the Go carries.
//
// # Costs
//
// A format reads at most 8,192 code points, which are at most 32,768 bytes. The other questions
// take a text of any size and cost time in line with it, and memory that is a multiple of its
// bytes: the README gives both for the dearest texts.
package identifier
