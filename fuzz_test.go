package identifier_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	identifier "ltr8.io/unicode-identifier"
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
		"q" + strings.Repeat("\u0316", 31), "q" + strings.Repeat("\u0316", 15) + "\u00ad\u200c" + strings.Repeat("\u0316", 16),
		"q" + strings.Repeat("\u0316\u034f", 16), "\uff9e\uff9f" + strings.Repeat("\u0344", 29) + "\xff" + strings.Repeat("\u0344", 40), "\U0001d15e\u200c", strings.Repeat("a", 257), strings.Repeat("a", 8193), strings.Repeat("\u00ad", 8193), "\u3164", "a b", "\u00b7",
		"\uff9e\uff9f\u034e" + strings.Repeat("\u0344", 27),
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
		parser, err := identifier.NewFormat(identifier.Options{Profile: profile, MinLength: new(int64(int(min) % 300)), MaxLength: new(int64(int(max) % 2100))})
		if err != nil {
			var oe *identifier.OptionError
			if !errors.As(err, &oe) {
				t.Fatalf("%v", err)
			}
			parser, _ = identifier.NewFormat(identifier.Options{Profile: profile})
		}
		value, err := parser.Parse(text)
		// A text that is UTF-8 and within the ceiling is refused for a run of marks where the
		// oracle finds one, whatever its form and profile.
		if at, found := runOfMarksOracle(text); found && utf8.ValidString(text) && codePoints(text) <= inputCeilingOfTheHub {
			var le *identifier.LimitError
			if !errors.As(err, &le) || le.Limit != identifier.LimitMarksInARow || le.Index != at {
				t.Fatalf("%q: a run of marks at %d, and Parse says %v", text, at, err)
			}
		}
		if parser.Valid(text) != (err == nil) {
			t.Fatalf("%q: Valid and Parse part", text)
		}
		agree(t, parser, text, value, err)
		form := profile.Normalization()
		if err == nil {
			if form.Apply(text) != value || form.Apply(value) != value || !form.IsNormalized(value) {
				t.Fatalf("%q: the value %q is not the form of the text, or is not in it", text, value)
			}
			// The value is read again by a format of no least length and the greatest greatest: a
			// form may make a text shorter than it, and the format may have been raised.
			plain, _ := identifier.NewFormat(identifier.Options{Profile: profile, MaxLength: new(int64(identifier.UpperMaxLength))})
			if at, found := runOfMarksOracle(value); found {
				// A form may lengthen a run past 30 that the text, as written, did not have, and
				// the count is of the text as written (the hub's docs/answers.md, Marks in a
				// row): the value is refused as a text, at the run's first mark.
				var le *identifier.LimitError
				if _, err := plain.Parse(value); !errors.As(err, &le) || le.Limit != identifier.LimitMarksInARow || le.Index != at {
					t.Fatalf("%q: the value %q has a run of marks at %d, and is read again as %v", text, value, at, err)
				}
			} else if again, err := plain.Parse(value); err != nil || again != value {
				t.Fatalf("%q: the value %q is read again as %q, %v", text, value, again, err)
			}
			if end := profile.IdentifierEnd(value, 0); end != len(value) {
				t.Fatalf("%q: the identifier ends at %d of %d", value, end, len(value))
			}
		} else {
			var pe *identifier.SyntaxError
			var ce *identifier.ConstraintError
			var le *identifier.LimitError
			switch {
			case errors.As(err, &pe):
				if pe.Index < 0 || pe.Index > len(text) || !utf8.ValidString(text[:pe.Index]) {
					t.Fatalf("%q: an index of %d into the text", text, pe.Index)
				}
				if pe.Rule < identifier.RuleEmpty || pe.Rule > identifier.RuleMedialAtEnd || pe.Rule == identifier.RuleNotNormalized {
					t.Fatalf("%q: a rule %v", text, pe.Rule)
				}
			case errors.As(err, &ce):
				// The length is the value's, which the form makes of a text that is UTF-8.
				if !utf8.ValidString(text) {
					t.Fatalf("%q: refused for a length, and is no UTF-8", text)
				}
				if n := int64(codePoints(form.Apply(text))); ce.Constraint == identifier.MaxLength && n <= ce.Bound ||
					ce.Constraint == identifier.MinLength && n >= ce.Bound || ce.Count != n {
					t.Fatalf("%q: refused for its length by %+v, of a value of %d code points", text, *ce, n)
				}
			case errors.As(err, &le):
				if n := codePoints(text); le.Limit == identifier.LimitMarksInARow {
					// Within the ceiling and well formed, and the first run of marks is where the
					// oracle finds it.
					at, found := runOfMarksOracle(text)
					if n > inputCeilingOfTheHub || !utf8.ValidString(text) || le.Bound != marksInARowOfTheHub ||
						!found || at != le.Index {
						t.Fatalf("%q: refused by %v, of %d code points, and the oracle says %d, %v", text, le, n, at, found)
					}
					break
				}
				// The text is past the input ceiling, whatever its value is, and the index is
				// where the first code point past it starts.
				if n := codePoints(text); n <= inputCeilingOfTheHub || le.Limit != identifier.LimitInputLength ||
					le.Bound != inputCeilingOfTheHub {
					t.Fatalf("%q: refused by %v, and has %d code points", text, le, n)
				}
				if le.Index < 0 || le.Index > len(text) || codePoints(text[:le.Index]) != inputCeilingOfTheHub {
					t.Fatalf("%q: the limit's index %d is not that of code point %d", text, le.Index, inputCeilingOfTheHub)
				}
			default:
				t.Fatalf("%q: %v", text, err)
			}
			if ce == nil && le == nil && utf8.ValidString(text) {
				// A text that no length refuses has a value of a length that the format admits.
				if n := int64(codePoints(form.Apply(text))); n < parser.MinLength() || n > parser.MaxLength() {
					t.Fatalf("%q: of %d code points in its value, and refused for no length", text, n)
				}
			}
			for _, verb := range []string{err.Error()} {
				if !utf8.ValidString(verb) {
					t.Fatal("a message that is no UTF-8")
				}
			}
		}
		// A violation of a text in its form agrees with the format where the text is within the
		// lengths, and has no run of marks that the format refuses and Violation does not.
		_, longRun := runOfMarksOracle(text)
		if codePoints(text) <= identifier.DefaultMaxLength && utf8.ValidString(text) && !longRun && form.IsNormalized(text) {
			_, violated := profile.Violation(text)
			def, _ := identifier.NewFormat(identifier.Options{Profile: profile})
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

// codePoints counts the code points of text as the Unicode Standard's section 3.9 does: a character
// is one, and so is each maximal subpart of bytes that are no UTF-8. It is Table 3-7 written out,
// and nothing of the library's, so that it is an answer to hold the library to.
func codePoints(text string) int {
	n := 0
	for i := 0; i < len(text); {
		b := text[i]
		i++
		n++
		var second [2]byte // The range of the second byte, and 0x80 to 0xBF for the rest.
		var more int
		switch {
		case b < 0x80:
			continue
		case b >= 0xC2 && b <= 0xDF:
			second, more = [2]byte{0x80, 0xBF}, 1
		case b == 0xE0:
			second, more = [2]byte{0xA0, 0xBF}, 2
		case b == 0xED:
			second, more = [2]byte{0x80, 0x9F}, 2
		case b >= 0xE1 && b <= 0xEF:
			second, more = [2]byte{0x80, 0xBF}, 2
		case b == 0xF0:
			second, more = [2]byte{0x90, 0xBF}, 3
		case b >= 0xF1 && b <= 0xF3:
			second, more = [2]byte{0x80, 0xBF}, 3
		case b == 0xF4:
			second, more = [2]byte{0x80, 0x8F}, 3
		default:
			continue // A byte that begins no sequence is a subpart of its own.
		}
		for k := 0; k < more && i < len(text); k++ {
			lo, hi := byte(0x80), byte(0xBF)
			if k == 0 {
				lo, hi = second[0], second[1]
			}
			if text[i] < lo || text[i] > hi {
				break
			}
			i++
		}
	}
	return n
}

// runOfMarksOracle finds the first run of more than 30 marks in a text in another way than the
// library does: it lists the marks and what ends a run, with the default ignorables that are no
// mark left out, and looks for 31 marks side by side. It answers the byte where the run starts.
func runOfMarksOracle(text string) (int, bool) {
	type item struct {
		at   int
		mark bool
	}
	var items []item
	for at, r := range text {
		mark := r == 0xFF9E || r == 0xFF9F || unicode.In(r, unicode.Mn, unicode.Mc, unicode.Me)
		if !mark && identifier.IsDefaultIgnorable(r) {
			continue
		}
		items = append(items, item{at, mark})
	}
	for i := 0; i+31 <= len(items); i++ {
		all := true
		for _, it := range items[i : i+31] {
			all = all && it.mark
		}
		if all {
			return items[i].at, true
		}
	}
	return 0, false
}

// The count is Table 3-7's: each of these is the number of code points the Standard gives.
func TestCodePointsOfTheFuzzOracle(t *testing.T) {
	for text, want := range map[string]int{
		"": 0, "a": 1, "\u00e9": 1, "\u4e00": 1, "\U00020000": 1, "\xe2\x82": 1, "\xf0\x9f\x98": 1, "\xe2\x82a": 2,
		"\x80": 1, "\x80\x80": 2, "\xed\xa0\x80": 3, "\xf0\x80\x80\x80": 4, "\xc0\xaf": 2, "\xf4\x90\x80\x80": 4, "\xff": 1,
	} {
		if got := codePoints(text); got != want {
			t.Errorf("%q: %d, want %d", text, got, want)
		}
	}
}

// agree holds every read and the write of a format to Parse's answer of a text: the reads of a
// range of a larger text and of its octets, with every index moved by where the range starts, the
// quiet reads, the checks, the value function, the read of the text as given and its write.
func agree(t *testing.T, f *identifier.Format, text, value string, err error) {
	t.Helper()
	const pad = "\u0301x"
	whole := pad + text + pad
	from, to := len(pad), len(pad)+len(text)
	want := func(by string, got string, gotErr error, shift int, answer string) {
		t.Helper()
		if (gotErr == nil) != (err == nil) || gotErr == nil && got != answer ||
			gotErr != nil && (got != "" || !reflect.DeepEqual(gotErr, shifted(err, shift))) {
			t.Fatalf("%q: %s answers %q, %v, and Parse %q, %v", text, by, got, gotErr, value, err)
		}
	}
	got, e := f.ParseRange(whole, from, to)
	want("ParseRange", got, e, from, value)
	got, e = f.ParseBytes([]byte(whole), from, to)
	want("ParseBytes", got, e, from, value)
	got, e = f.ParseString(text)
	want("ParseString", got, e, 0, text)
	got, e = f.ParseStringBytes([]byte(whole), from, to)
	want("ParseStringBytes", got, e, from, text)
	got, e = identifier.ParseValueRange(f, whole, from, to, func(_ string, _, _ int, id string) string { return id })
	want("ParseValueRange", got, e, from, value)
	written, e := f.AppendString([]byte("x"), text)
	if e != nil && string(written) != "x" {
		t.Fatalf("%q: a refused write wrote %q", text, written)
	}
	if e == nil {
		written = written[1:]
	} else {
		written = nil
	}
	want("AppendString", string(written), e, 0, text)
	for by, ok := range map[string]bool{
		"ValidRange": f.ValidRange(whole, from, to), "ValidBytes": f.ValidBytes([]byte(whole), from, to),
		"WritableString": f.WritableString(text),
	} {
		if ok != (err == nil) {
			t.Fatalf("%q: %s answers %v, and Parse %v", text, by, ok, err)
		}
	}
	if got, ok := f.TryParseBytes([]byte(whole), from, to); ok != (err == nil) || got != value {
		t.Fatalf("%q: TryParseBytes answers %q, %v, and Parse %q, %v", text, got, ok, value, err)
	}
}
