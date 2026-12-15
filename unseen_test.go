package identifier_test

import (
	"encoding"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	identifier "github.com/ltr8-io/ltr8-unicode-identifier-go"
)

// A1 of UTS #39 (as 17.0 has it, which every version here answers by) lets Transparent characters
// stand on both sides of the joiner, which the hub's cases leave to each port.
func TestAJoinerStandsBetweenTransparentMarksOfBothSides(t *testing.T) {
	for _, tc := range []struct {
		text string
		at   int
		want bool
	}{
		{"\u0628\u200c\u0628", 2, true},
		{"\u0628\u200c\u064e\u0628", 2, true},             // A mark after the joiner.
		{"\u0628\u064e\u200c\u0628", 4, true},             // A mark before it.
		{"\u0628\u064e\u200c\u064e\u064e\u0628", 4, true}, // Marks on both sides.
		{"\u0628\u200c\u064e", 2, false},                  // Nothing joins after the marks.
		{"\u0628\u200c\u064ea", 2, false},                 // A letter that does not join after them.
		{"\u0628\u200c\u064e\u064e \u0628", 2, false},
		{"\u064e\u200c\u0628", 2, false}, // Nothing joins before the marks.
	} {
		if got := identifier.JoinerPermitted(tc.text, tc.at); got != tc.want {
			t.Errorf("JoinerPermitted(%q, %d) = %v, want %v", tc.text, tc.at, got, tc.want)
		}
	}
}

// What UTS #39 says of the characters that no host assigns: they have no property of the host's
// Unicode, and a version the host lacks changes none of its answers. The code points are those that
// 18.0 assigns and the host does not, which is none on a Go of Unicode 18.0.
func TestACodePointTheHostDoesNotAssignHasNoProperty(t *testing.T) {
	assigned := hostAssigned(t)
	newest := property(t, "18.0.0", "DerivedGeneralCategory.txt")
	latest := identifier.Runtime()
	count := 0
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if assigned[r] || newest[r] == "" || newest[r] == "Cn" || newest[r] == "Cs" {
			continue
		}
		count++
		s := string(r)
		wantFold := s
		if identifier.IsDefaultIgnorable(r) {
			wantFold = ""
		}
		switch {
		case identifier.IsIDStart(r) || identifier.IsIDContinue(r) || identifier.IsXIDStart(r) || identifier.IsXIDContinue(r):
			t.Errorf("U+%04X is an identifier character", r)
		case identifier.JoiningTypeOf(r) != identifier.NonJoining:
			t.Errorf("U+%04X has the joining type %v", r, identifier.JoiningTypeOf(r))
		case identifier.IsVirama(r):
			t.Errorf("U+%04X is a virama", r)
		case identifier.ScriptOf(r) != "Unknown":
			t.Errorf("U+%04X is of the script %s", r, identifier.ScriptOf(r))
		case latest.IsIdentifierAllowed(r):
			t.Errorf("U+%04X is allowed in an identifier", r)
		case identifier.NFKCCasefold.Apply(s) != wantFold:
			t.Errorf("U+%04X is folded to %q", r, identifier.NFKCCasefold.Apply(s))
		case !identifier.JoinerPermitted("\u0915\u094d\u200d"+s, 6):
			// A ZWJ after a virama is permitted unless a dependent vowel follows it, and what the
			// host does not assign is none.
			t.Errorf("U+%04X is a vowel sign", r)
		}
	}
	t.Logf("%d code points of 18.0 that Unicode %v does not assign", count, identifier.HostVersion())
}

// The refusals that a text of every other level makes are told apart by the levels themselves: a
// control character of the C1 block is no ASCII, and a combination of scripts is no way round
// ASCII_ONLY or a restricted character.
func TestAdmissionByLevelAndCombination(t *testing.T) {
	u := identifier.Latest()
	if got := u.RestrictionLevel("\u0080"); got == identifier.ASCIIOnly {
		t.Error("U+0080 is ASCII")
	}
	if got := u.RestrictionLevel("\u007f"); got != identifier.ASCIIOnly {
		t.Errorf("U+007F is %v", got)
	}
	latin, cyrillic := [][]identifier.Script{{"Latin"}}, [][]identifier.Script{{"Cyrillic", "Latin"}}
	for _, tc := range []struct {
		name  string
		level identifier.RestrictionLevel
		text  string
		also  [][]identifier.Script
		want  bool
	}{
		{"an empty combination covers no text", identifier.HighlyRestrictive, "\u0430a", [][]identifier.Script{{}}, false},
		{"an empty combination covers the empty text", identifier.SingleScript, "", [][]identifier.Script{{}}, true},
		{"a combination covers its scripts", identifier.HighlyRestrictive, "\u0430a", cyrillic, true},
		{"a combination covers no more", identifier.HighlyRestrictive, "\u0430a\u0561", cyrillic, false},
		{"ASCII_ONLY admits ASCII alone", identifier.ASCIIOnly, "caf\u00e9", latin, false},
		{"ASCII_ONLY admits ASCII", identifier.ASCIIOnly, "cafe", nil, true},
		{"a script that is none covers nothing", identifier.HighlyRestrictive, "\u0430a", [][]identifier.Script{{"Nonesuch"}}, false},
		{"the level admits the text without a combination", identifier.SingleScript, "caf\u00e9", nil, true},
	} {
		if got := u.AdmitsAlso(tc.level, tc.text, tc.also); got != tc.want {
			t.Errorf("%s: AdmitsAlso = %v", tc.name, got)
		}
	}
	// UNRESTRICTED admits a restricted character, and a tighter level does not.
	if !u.AdmitsIn(identifier.Unrestricted, "a\u2603", identifier.Profile{}) || u.AdmitsIn(identifier.MinimallyRestrictive, "a\u2603", identifier.Profile{}) {
		t.Error("the snowman is admitted at the wrong levels")
	}
	// A joiner is no restricted character: the standard's contexts judge it.
	for _, joiner := range []string{"\u200c", "\u200d"} {
		if v, ok := u.RestrictedCharacter("a"+joiner, identifier.Profile{}); ok {
			t.Errorf("%U is restricted: %v", []rune(joiner)[0], v)
		}
	}
}

// Han is of the writing system that 18.0 adds to the covering ones, Hntl, and Latin with it, so
// that a text of the two is of one script from 18.0 and of two before it.
func TestHanAndLatinAreOneScriptFrom18(t *testing.T) {
	for v, want := range map[identifier.Version]identifier.RestrictionLevel{
		identifier.V15_0: identifier.HighlyRestrictive, identifier.V15_1: identifier.HighlyRestrictive,
		identifier.V16_0: identifier.HighlyRestrictive, identifier.V17_0: identifier.HighlyRestrictive,
		identifier.V18_0: identifier.SingleScript,
	} {
		if got := identifier.Of(v).RestrictionLevel("a\u6f22"); got != want {
			t.Errorf("%v: a and Han are %v, want %v", v, got, want)
		}
	}
}

// A collision names the name added as the caller gave it, copied, so that a long text that the name
// was cut from is not held by the scope or the collision.
func TestACollisionHoldsNoMoreThanItsNames(t *testing.T) {
	scope := identifier.Latest().NewConfusableScope()
	scope.Add("pa")
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	collision := collisionOfCutName(scope)
	runtime.GC()
	runtime.ReadMemStats(&after)
	if collision.First != "pa" || collision.Second != "\u0440a" {
		t.Errorf("%+v", collision)
	}
	if held := int64(after.HeapAlloc) - int64(before.HeapAlloc); held > 1<<16 {
		t.Errorf("a collision holds %d bytes of the text a name was cut from", held)
	}
	runtime.KeepAlive(collision)
}

// The text a name is cut from is dropped when this returns.
//
//go:noinline
func collisionOfCutName(scope *identifier.ConfusableScope) identifier.Collision {
	big := strings.Repeat("x", 1<<22) + "\u0440a" + strings.Repeat("y", 1<<22)
	collision, _ := scope.Add(big[1<<22 : 1<<22+3])
	return collision
}

// A violation of a medial character that ends the text names the character, and an identifier does
// not end with it.
func TestAMedialAtTheEndIsNamed(t *testing.T) {
	p := profileOf(t, identifier.ProfileOptions{Medial: "-"})
	v, ok := p.Violation("ab-")
	if !ok || v.Rule != identifier.RuleMedialAtEnd || v.Index != 2 || v.CodePoint != '-' {
		t.Errorf("%+v, %v", v, ok)
	}
	if got := p.IdentifierEnd("ab-", 0); got != 2 {
		t.Errorf("IdentifierEnd = %d", got)
	}
	if v.String() != "MEDIAL_AT_END at byte 2" {
		t.Errorf("%q", v.String())
	}
}

// A byte that is no UTF-8 is none of a profile's characters, even one that adds U+FFFD, the
// character that decoding the byte gives.
func TestAByteOfNoUTF8IsNoCharacterOfAProfileThatAddsU_FFFD(t *testing.T) {
	p := profileOf(t, identifier.ProfileOptions{StartAdd: "\ufffd", ContinueAdd: "\ufffd"})
	parser, err := identifier.NewParser(p, identifier.ParserOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for text, want := range map[string]identifier.ParseError{
		"a\xff": {Rule: identifier.RuleNotIdentifierCharacter, Index: 1},
		"\xff":  {Rule: identifier.RuleNotStartCharacter, Index: 0},
	} {
		_, err := parser.Parse(text)
		var pe *identifier.ParseError
		if !errors.As(err, &pe) || *pe != want {
			t.Errorf("Parse(%q) = %v, want %+v", text, err, want)
		}
	}
	if value, err := parser.Parse("a\ufffd"); err != nil || value != "a\ufffd" {
		t.Errorf("U+FFFD itself: %q, %v", value, err)
	}
	for _, tc := range []struct {
		text string
		want int
	}{{"a\xff", 1}, {"a\ufffd", 4}, {"a\ufffd\xff", 4}} {
		if got := p.IdentifierEnd(tc.text, 0); got != tc.want {
			t.Errorf("IdentifierEnd(%q) = %d, want %d", tc.text, got, tc.want)
		}
	}
	if v, ok := p.Violation("a\xff"); !ok || v.Index != 1 || v.Rule != identifier.RuleNotIdentifierCharacter {
		t.Errorf("Violation: %+v, %v", v, ok)
	}
	// A profile that adds the character, and the invalid byte of the same text beside it.
	if got := p.IdentifierEnd("\ufffd", 0); got != 3 {
		t.Errorf("IdentifierEnd of U+FFFD = %d", got)
	}
	_ = utf8.RuneError
}

// The message of a refusal for a length says what it counts, whichever limit broke.
func TestTheMessageOfALengthSaysWhatItCounts(t *testing.T) {
	p, err := identifier.NewParser(identifier.Profile{}, identifier.ParserOptions{MinLength: 3, MaxLength: 5})
	if err != nil {
		t.Fatal(err)
	}
	for text, want := range map[string]string{
		"ab":     "identifier: the text is shorter than 3 bytes of UTF-8",
		"abcdef": "identifier: the text is longer than 5 bytes of UTF-8",
	} {
		if _, err := p.Parse(text); err == nil || err.Error() != want {
			t.Errorf("Parse(%q) = %v, want %q", text, err, want)
		}
	}
}

// Every value of every type that has a text form is written and read back as itself, the last of
// each too, and no value past the last is.
func TestEveryNamedValueIsReadBackAsItself(t *testing.T) {
	type named interface {
		encoding.TextMarshaler
	}
	check := func(name string, count int, value func(i int) (named, encoding.TextUnmarshaler, func() any)) {
		t.Helper()
		seen := map[string]bool{}
		for i := 0; i < 60; i++ {
			from, to, got := value(i)
			text, err := from.MarshalText()
			if i >= count {
				if err == nil {
					t.Errorf("%s: the value %d, which is none, is written as %q", name, i, text)
				}
				continue
			}
			if err != nil {
				t.Errorf("%s: %d: %v", name, i, err)
				continue
			}
			if seen[string(text)] {
				t.Errorf("%s: %q is the name of two values", name, text)
			}
			seen[string(text)] = true
			if err := to.UnmarshalText(text); err != nil || fmt.Sprint(got()) != fmt.Sprint(from) {
				t.Errorf("%s: %q is read as %v, %v", name, text, got(), err)
			}
		}
		if len(seen) != count {
			t.Errorf("%s: %d names, want %d", name, len(seen), count)
		}
	}
	check("Normalization", 7, func(i int) (named, encoding.TextUnmarshaler, func() any) {
		var out identifier.Normalization
		return identifier.Normalization(i), &out, func() any { return out }
	})
	check("Base", 4, func(i int) (named, encoding.TextUnmarshaler, func() any) {
		var out identifier.Base
		return identifier.Base(i), &out, func() any { return out }
	})
	check("Rule", 11, func(i int) (named, encoding.TextUnmarshaler, func() any) {
		var out identifier.Rule
		return identifier.Rule(i), &out, func() any { return out }
	})
	check("Constraint", 2, func(i int) (named, encoding.TextUnmarshaler, func() any) {
		var out identifier.Constraint
		return identifier.Constraint(i), &out, func() any { return out }
	})
	check("RestrictionLevel", 6, func(i int) (named, encoding.TextUnmarshaler, func() any) {
		var out identifier.RestrictionLevel
		return identifier.RestrictionLevel(i), &out, func() any { return out }
	})
	check("JoiningType", 6, func(i int) (named, encoding.TextUnmarshaler, func() any) {
		var out identifier.JoiningType
		return identifier.JoiningType(i), &out, func() any { return out }
	})
	check("BidiClass", 23, func(i int) (named, encoding.TextUnmarshaler, func() any) {
		var out identifier.BidiClass
		return identifier.BidiClass(i), &out, func() any { return out }
	})
	check("Version", 5, func(i int) (named, encoding.TextUnmarshaler, func() any) {
		var out identifier.Version
		return identifier.Version(i), &out, func() any { return out }
	})
	for _, v := range identifier.Versions() {
		var out identifier.Unicode
		text, err := identifier.Of(v).MarshalText()
		if err != nil || out.UnmarshalText(text) != nil || out.Version() != v {
			t.Errorf("Unicode %v: %q, %v, %v", v, text, err, out.Version())
		}
	}
}

// Where a form or a skeleton takes out what stood between two lone surrogates, a port in UTF-16
// reads the halves as a pair. A Go string holds them as six bytes that are no UTF-8, and leaves
// them. The hub's differences.md says so, and the comparison allows it of this text alone.
func TestHalvesOfAPairThatComeTogetherStayApart(t *testing.T) {
	const halves = "\xed\xa0\xb4\u200c\xed\xb5\x9e"
	const apart = "\xed\xa0\xb4\xed\xb5\x9e"
	if got := identifier.NFKCCasefold.Apply(halves); got != apart {
		t.Errorf("NFKC_Casefold of the halves = % x, want % x", got, apart)
	}
	for _, v := range identifier.Versions() {
		got := identifier.Of(v).Skeleton(halves)
		want := apart
		if v == identifier.V15_0 {
			want = halves
		}
		if got != want {
			t.Errorf("skeleton of the halves, %v: % x, want % x", v, got, want)
		}
	}
	for _, form := range []identifier.Normalization{identifier.NFC, identifier.NFD, identifier.NFKC, identifier.NFKD} {
		if got := form.Apply(halves); got != halves {
			t.Errorf("%v of the halves = % x, want them as they were", form, got)
		}
	}
}

// U+11A7 stands one before the trailing consonants of Hangul and is no trailing consonant. A
// syllable with no trailing consonant and U+11A7 after it keep both, in a run that norm cuts as
// well as in one it does not.
func TestAHangulSyllableKeepsU11A7AfterItInARunNormCuts(t *testing.T) {
	for _, run := range []string{"", strings.Repeat("\U00016127", 40), strings.Repeat("\u0301", 40)} {
		text := "\uac00\u11a7" + run
		for _, form := range []identifier.Normalization{identifier.NFC, identifier.NFKC, identifier.NFKCCasefold} {
			got := form.Apply(text)
			if !strings.HasPrefix(got, "\uac00\u11a7") {
				t.Errorf("%v of a syllable, U+11A7 and %d bytes of a run: % x", form, len(run), got[:min(len(got), 12)])
			}
		}
	}
}
