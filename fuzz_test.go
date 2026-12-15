package identifier_test

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	identifier "github.com/ltr8-io/ltr8-unicode-identifier-go"
)

// FuzzRead asks every read of any bytes and of any options, and holds the answers to each other: a
// parse and a Valid agree; a value read is in the profile's form and is read again as itself; a
// refusal's index is in the text or the value, before a character; a form is idempotent and its
// answer is in it; a skeleton is in NFD; and nothing panics. A crasher is kept in testdata/fuzz,
// which go test runs.
func FuzzRead(f *testing.F) {
	for _, text := range []string{
		"", "a", "_a", "a_", "caf\u00e9", "cafe\u0301", "e\u0301\u0301\u0316", "\ufdfa", "\u0628\u200c\u0628", "\u0915\u094d\u200d\u0937",
		"paypal", "p\u0430ypal", "a-b", "a--b", "a-", "\xff", "a\xc3", "a\xed\xa0\x80", "\u212b", "\ufb01", "\u1d15e", "a\u0301\u0316\u0301",
		"q" + strings.Repeat("\u0316", 31), "\U0001d15e\u200c", strings.Repeat("a", 257), "\u3164", "a b", "\u00b7",
	} {
		for _, o := range []byte{0, 1, 2, 3, 4, 5, 6} {
			f.Add(text, o, uint16(0), uint16(0), "-.", "", "")
		}
		f.Add(text, byte(1), uint16(2), uint16(8), "\u00b7", "$", "_")
	}
	f.Fuzz(func(t *testing.T, text string, shape byte, min, max uint16, medial, startAdd, exclude string) {
		o := identifier.ProfileOptions{
			StartBase: identifier.Base(shape % 4), ContinueBase: identifier.Base(shape / 4 % 4), Normalization: identifier.Normalization(shape / 16 % 7),
			Medial: medial, StartAdd: startAdd, Exclude: exclude,
		}
		profile, err := identifier.NewProfile(o)
		if err != nil {
			var pe *identifier.ProfileError
			var oe *identifier.OptionError
			if !errors.As(err, &pe) && !errors.As(err, &oe) {
				t.Fatalf("%+v: %v", o, err)
			}
			return
		}
		if again, err := identifier.NewProfile(profile.Options()); err != nil || again != profile {
			t.Fatalf("%+v: the options of the profile make %v, %v", o, again, err)
		}
		parser, err := identifier.NewParser(profile, identifier.ParserOptions{MinLength: int(min) % 300, MaxLength: int(max) % 2100})
		if err != nil {
			var oe *identifier.OptionError
			if !errors.As(err, &oe) {
				t.Fatalf("%v", err)
			}
			parser, _ = identifier.NewParser(profile, identifier.ParserOptions{})
		}
		value, err := parser.Parse(text)
		if parser.Valid(text) != (err == nil) {
			t.Fatalf("%q: Valid and Parse part", text)
		}
		form := profile.Normalization()
		if err == nil {
			if form.Apply(text) != value || form.Apply(value) != value || !form.IsNormalized(value) {
				t.Fatalf("%q: the value %q is not the form of the text, or is not in it", text, value)
			}
			// The value is read again by a parser of no least length and the greatest greatest: a
			// form may make a text shorter than it, and the parser may have been raised.
			plain, _ := identifier.NewParser(profile, identifier.ParserOptions{MaxLength: identifier.UpperMaxLength})
			if again, err := plain.Parse(value); err != nil || again != value {
				t.Fatalf("%q: the value %q is read again as %q, %v", text, value, again, err)
			}
			if end := profile.IdentifierEnd(value, 0); end != len(value) {
				t.Fatalf("%q: the identifier ends at %d of %d", value, end, len(value))
			}
		} else {
			var pe *identifier.ParseError
			var ce *identifier.ConstraintError
			switch {
			case errors.As(err, &pe):
				subject := text
				if pe.HasValue {
					subject = pe.Value
					if pe.Value != form.Apply(text) || pe.Value == text {
						t.Fatalf("%q: the value %q is not what the form made of it", text, pe.Value)
					}
				}
				if pe.Index < 0 || pe.Index > len(subject) || !utf8.ValidString(subject[:pe.Index]) {
					t.Fatalf("%q: an index of %d into %q", text, pe.Index, subject)
				}
				if pe.Rule < identifier.RuleEmpty || pe.Rule > identifier.RuleMedialAtEnd || pe.Rule == identifier.RuleNotNormalized {
					t.Fatalf("%q: a rule %v", text, pe.Rule)
				}
			case errors.As(err, &ce):
				if n := len(text); ce.Constraint == identifier.MaxLength && n <= ce.Limit || ce.Constraint == identifier.MinLength && n >= ce.Limit {
					t.Fatalf("%q: refused for its length by %v", text, ce)
				}
			default:
				t.Fatalf("%q: %v", text, err)
			}
			for _, verb := range []string{err.Error()} {
				if !utf8.ValidString(verb) {
					t.Fatal("a message that is no UTF-8")
				}
			}
		}
		// A violation of a text in its form agrees with the parser where the text is within the
		// lengths.
		if len(text) <= identifier.DefaultMaxLength && utf8.ValidString(text) && form.IsNormalized(text) {
			_, violated := profile.Violation(text)
			def, _ := identifier.NewParser(profile, identifier.ParserOptions{})
			if _, perr := def.Parse(text); violated != (perr != nil) {
				t.Fatalf("%q: Violation says %v, Parse says %v", text, violated, perr)
			}
		}
		// The forms.
		for f := identifier.NFC; f <= identifier.ASCIICasefold; f++ {
			once := f.Apply(text)
			if f == identifier.NFKCCasefold && !utf8.ValidString(text) {
				// A form removes a character, and bytes that were on its two sides may be a
				// character where they come together: the form of such a text is no form of its
				// own.
				continue
			}
			if !f.IsNormalized(once) || f.Apply(once) != once {
				t.Fatalf("%v of %q: %q is not in the form, or not stable", f, text, once)
			}
			if f.IsNormalized(text) != (once == text) {
				t.Fatalf("%v of %q: IsNormalized and Apply part", f, text)
			}
		}
		// Every version: a skeleton is stable and two texts of one skeleton are confusable unless
		// they are one.
		for _, v := range identifier.Versions() {
			u := identifier.Of(v)
			skeleton := u.Skeleton(text)
			// UTS #39 does not promise that a skeleton is its own: the data of some versions map a
			// character to one that maps again. The skeleton of a text is the same text's every
			// time, and a skeleton is in NFD.
			if u.Skeleton(text) != skeleton || utf8.ValidString(text) && !identifier.NFD.IsNormalized(skeleton) {
				t.Fatalf("%v: the skeleton of %q is not stable, or not in NFD", v, text)
			}
			if u.Confusable(text, skeleton) != u.Confusable(skeleton, text) {
				t.Fatalf("%v: Confusable is not symmetric", v)
			}
			if u.Confusable(text, text) {
				t.Fatalf("a text is confusable with itself")
			}
			u.RestrictionLevel(text)
			u.Scripts(text)
			u.RestrictedCharacter(text, profile)
			scope := u.NewConfusableScope()
			scope.Add(text)
			if got, ok := scope.LookAlike(text); ok {
				t.Fatalf("%q looks like %q", text, got)
			}
		}
		for i := 0; i < len(text); i++ {
			identifier.JoinerPermitted(text, i)
			if end := profile.IdentifierEnd(text, i); end < i || end > len(text) {
				t.Fatalf("%q: from %d the identifier ends at %d", text, i, end)
			}
		}
	})
}
