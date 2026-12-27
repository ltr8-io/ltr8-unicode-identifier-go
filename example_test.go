package identifier_test

import (
	"errors"
	"fmt"

	identifier "ltr8.io/unicode-identifier"
)

// A format reads a text to the identifier it is, in the profile's form, and refuses one that is
// none with a rule and the byte where it stands.
func ExampleFormat_Parse() {
	profile, err := identifier.NewProfile(identifier.ProfileOptions{Medial: "-"})
	if err != nil {
		panic(err)
	}
	format, err := identifier.NewFormat(identifier.Options{Profile: profile, MaxLength: new(int64(64))})
	if err != nil {
		panic(err)
	}
	for _, text := range []string{"user-name", "cafe\u0301", "user-", "1abc"} {
		value, err := format.Parse(text)
		var refused *identifier.SyntaxError
		if errors.As(err, &refused) {
			fmt.Println(refused.Rule, refused.Index, err)
			continue
		}
		fmt.Printf("%q\n", value)
	}
	_, err = format.Parse(string(make([]byte, 65)))
	var long *identifier.ConstraintError
	fmt.Println(errors.As(err, &long), long.Constraint, long.Bound)
	// Output:
	// "user-name"
	// "café"
	// MEDIAL_AT_END 4 identifier: the medial character ends the text at byte 4
	// NOT_START_CHARACTER 0 identifier: the character cannot start an identifier at byte 0
	// true MAX_LENGTH 64
}

// The identifier is what the form makes of the text, and is what a caller compares and keeps;
// ParseString answers the text as it was given, judged alike, and AppendString writes it. A range
// of a larger text is read where it stands, and its index counts from the larger text's start.
func ExampleFormat_ParseString() {
	fold, _ := identifier.NewProfile(identifier.ProfileOptions{Normalization: identifier.NFKCCasefold})
	format, _ := identifier.NewFormat(identifier.Options{Profile: fold})
	id, _ := format.Parse("Total")
	given, _ := format.ParseString("Total")
	fmt.Println(id, given)
	dst, err := format.AppendString([]byte("name="), "Total")
	fmt.Println(string(dst), err)
	_, err = format.ParseRange("name=Tot!al;", 5, 11)
	fmt.Println(err)
	// Output:
	// total Total
	// name=Total <nil>
	// identifier: the character is no identifier character at byte 8
}

// fieldRefusal is a caller's own refusal of a read, which names the field and quotes the text: the
// library's own errors hold nothing of it.
type fieldRefusal struct{ field string }

func (r fieldRefusal) Syntax(text string, from, to int, _ *identifier.Format, rule identifier.Rule, index int,
	_ string, _ int) error {
	return fmt.Errorf("%s %q: %v at byte %d", r.field, text[from:to], rule, index-from)
}

func (r fieldRefusal) Length(_ string, _, _ int, f *identifier.Format, c identifier.Constraint,
	count, bound int64) error {
	return fmt.Errorf("%s: %d code points, and %v is %d", r.field, count, c, bound)
}

func (r fieldRefusal) Limit(_ string, _, _ int, _ *identifier.Format, l identifier.Limit, bound int64,
	index int) error {
	return fmt.Errorf("%s: past %v, %d, at byte %d", r.field, l, bound, index)
}

// A caller's own refusal makes the error a read returns, and is handed the text, the range and why;
// a value function makes a caller's own value of the identifier, with nothing else made.
func ExampleReadRefusal() {
	format, _ := identifier.NewFormat(identifier.Options{MaxLength: new(int64(8)),
		ReadRefusal: fieldRefusal{"user"}})
	_, err := format.Parse("bob!")
	fmt.Println(err)
	_, err = format.Parse("abcdefghij")
	fmt.Println(err)
	type name struct{ id string }
	n, err := identifier.ParseValue(format, "caf\u00e9", func(_ string, _, _ int, id string) name { return name{id} })
	fmt.Println(n.id, err)
	// Output:
	// user "bob!": NOT_IDENTIFIER_CHARACTER at byte 3
	// user: 10 code points, and MAX_LENGTH is 8
	// café <nil>
}

// A profile answers on its own, with the place and the code point, and where an identifier ends.
func ExampleProfile_Violation() {
	profile, _ := identifier.NewProfile(identifier.ProfileOptions{Medial: "-"})
	violation, ok := profile.Violation("1abc")
	fmt.Println(ok, violation, violation.CodePoint == '1')
	fmt.Println(profile.IdentifierEnd("name-x y", 0))
	// Output:
	// true NOT_START_CHARACTER at byte 0 true
	// 6
}

// The forms, and the properties that the identifier rules are made of.
func ExampleNormalization_Apply() {
	fmt.Printf("%q\n", identifier.NFKCCasefold.Apply("\ufb01Le"))
	fmt.Println(identifier.IsXIDStart('\u03b1'), identifier.IsXIDStart('_'), identifier.IsXIDContinue('_'))
	fmt.Println(identifier.BidiClassOf('\u05d0'), identifier.JoiningTypeOf('\u0628'))
	// Output:
	// "file"
	// true false true
	// Right_To_Left DUAL_JOINING
}

// The security mechanisms are asked of a version of Unicode.
func ExampleUnicode_Skeleton() {
	unicode := identifier.Latest()
	fmt.Println(unicode.Confusable("paypal", "p\u0430ypal"), unicode.Skeleton("p\u0430ypal") == unicode.Skeleton("paypal"))
	fmt.Println(unicode.RestrictionLevel("p\u0430ypal"), unicode.RestrictionLevel("\u043f\u0440\u0438\u043c\u0435\u0440"))
	fmt.Println(unicode.Admits(identifier.HighlyRestrictive, "\u043f\u0440\u0438\u043c\u0435\u0440"))
	fmt.Println(unicode.Scripts("a\u03b1"))
	// Output:
	// true true
	// MINIMALLY_RESTRICTIVE SINGLE_SCRIPT
	// true
	// [Greek Latin]
}

// A set of names reports a look-alike of a name kept, and never the name itself.
func ExampleConfusableScope() {
	names := identifier.Latest().NewConfusableScope()
	_, added := names.Add("paypal")
	look, found := names.LookAlike("p\u0430ypal")
	collision, collides := names.Add("p\u0430ypal")
	fmt.Println(added, look, found, collides, collision.First, names.Len())
	// Output:
	// false paypal true true paypal 1
}
