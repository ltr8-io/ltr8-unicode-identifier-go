package identifier_test

import (
	"errors"
	"fmt"

	identifier "github.com/ltr8-io/ltr8-unicode-identifier-go"
)

// A parser reads a text to the identifier it is, in the profile's form, and refuses one that is
// none with a rule and the byte where it stands.
func ExampleParser_Parse() {
	profile, err := identifier.NewProfile(identifier.ProfileOptions{Medial: "-"})
	if err != nil {
		panic(err)
	}
	parser, err := identifier.NewParser(profile, identifier.ParserOptions{MaxLength: 64})
	if err != nil {
		panic(err)
	}
	for _, text := range []string{"user-name", "cafe\u0301", "user-", "1abc"} {
		value, err := parser.Parse(text)
		var refused *identifier.ParseError
		if errors.As(err, &refused) {
			fmt.Println(refused.Rule, refused.Index, err)
			continue
		}
		fmt.Printf("%q\n", value)
	}
	_, err = parser.Parse(string(make([]byte, 65)))
	var long *identifier.ConstraintError
	fmt.Println(errors.As(err, &long), long.Constraint, long.Limit)
	// Output:
	// "user-name"
	// "café"
	// MEDIAL_AT_END 4 identifier: the medial character ends the text at byte 4
	// NOT_START_CHARACTER 0 identifier: the character cannot start an identifier at byte 0
	// true MAX_LENGTH 64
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
