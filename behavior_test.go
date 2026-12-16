package identifier_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	identifier "ltr8.io/unicode-identifier"
)

func profileOf(t testing.TB, o identifier.ProfileOptions) identifier.Profile {
	t.Helper()
	p, err := identifier.NewProfile(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// Adds says that the profile itself adds a character, to Start, to Continue or as a medial one, and
// no base character; the medial characters are among them.
func TestAddsHoldsTheMedialCharacters(t *testing.T) {
	p := profileOf(t, identifier.ProfileOptions{StartAdd: "$", ContinueAdd: "#", Medial: "-.", Exclude: "q"})
	for _, r := range "$#-." {
		if !p.Adds(r) {
			t.Errorf("Adds(%q) is false", r)
		}
	}
	for _, r := range "aq_9 \u200d" {
		if p.Adds(r) {
			t.Errorf("Adds(%q) is true", r)
		}
	}
	if p.Adds(-1) || p.Adds(0x110000) {
		t.Error("Adds of a rune out of range")
	}
	// An exclusion does not take a character out of what the profile adds, nor out of the medial
	// ones.
	e := profileOf(t, identifier.ProfileOptions{StartAdd: "$", Medial: "-", Exclude: "$-"})
	if !e.Adds('-') || !e.IsMedial('-') || e.IsStart('$') || e.Adds('x') {
		t.Error("an exclusion changed what is added or medial")
	}
	// The medial characters are no Start, and Continue only where the profile says so.
	if p.IsStart('-') || p.IsContinue('-') || !p.IsMedial('-') || !p.IsIdentifierCharacter('-') {
		t.Error("a medial character is a Start or Continue one")
	}
}

// Two profiles of the same sets are equal, whatever order and repeats the sets were declared with,
// and the zero profile is the plain one.
func TestProfilesOfTheSameSetsAreEqual(t *testing.T) {
	a := profileOf(t, identifier.ProfileOptions{StartAdd: "$_", Medial: ".-", Exclude: "xyz", ContinueAdd: "0"})
	b := profileOf(t, identifier.ProfileOptions{StartAdd: "_$$_", Medial: "-.-.", Exclude: "zyxxyz", ContinueAdd: "00"})
	if a != b {
		t.Error("the same sets in another order are not equal")
	}
	if a == profileOf(t, identifier.ProfileOptions{StartAdd: "$", Medial: ".-", Exclude: "xyz", ContinueAdd: "0"}) {
		t.Error("another set is equal")
	}
	if (identifier.Profile{}) != profileOf(t, identifier.ProfileOptions{}) {
		t.Error("the zero profile is not the plain one")
	}
	if (identifier.Profile{}).Normalization() != identifier.NFC {
		t.Error("the zero profile is not NFC")
	}
	// The options of a profile are the sets in code point order, and make the same profile.
	o := a.Options()
	if o.StartAdd != "$_" || o.Medial != "-." || o.Exclude != "xyz" {
		t.Errorf("options %+v", o)
	}
	if profileOf(t, o) != a {
		t.Error("the options of a profile make another one")
	}
	// Parsers of the same profile and lengths are equal, too.
	p1, _ := identifier.NewParser(a, identifier.ParserOptions{MaxLength: 256})
	p2, _ := identifier.NewParser(a, identifier.ParserOptions{})
	if p1 != p2 {
		t.Error("a greatest length of 256 is not the default")
	}
}

// A scope reports a look-alike of another name, and never the name itself.
func TestALookAlikeIsAnotherName(t *testing.T) {
	scope := identifier.Latest().NewConfusableScope()
	if c, ok := scope.Add("paypal"); ok {
		t.Fatalf("the first name collides: %v", c)
	}
	if got, ok := scope.LookAlike("paypal"); ok {
		t.Errorf("the name itself looks like %q", got)
	}
	if got, ok := scope.LookAlike("p\u0430ypal"); !ok || got != "paypal" {
		t.Errorf("LookAlike = %q, %v", got, ok)
	}
	if got, ok := scope.LookAlike("unrelated"); ok {
		t.Errorf("LookAlike = %q", got)
	}
	if c, ok := scope.Add("paypal"); ok {
		t.Errorf("the same name again collides: %v", c)
	}
	if c, ok := scope.Add("p\u0430ypal"); !ok || c.First != "paypal" || c.Second != "p\u0430ypal" {
		t.Errorf("Add = %v, %v", c, ok)
	}
	if scope.Len() != 1 {
		t.Errorf("Len = %d: a name that collides is kept", scope.Len())
	}
	// A look-alike that was refused is no name kept: the next one collides with the first.
	if c, ok := scope.Add("pay\u0440al"); !ok || c.First != "paypal" {
		t.Errorf("Add = %v, %v", c, ok)
	}
	var zero identifier.ConfusableScope
	if _, ok := zero.Add("a"); ok || zero.Len() != 1 {
		t.Error("the zero scope")
	}
	if got, ok := zero.LookAlike("\u0430"); !ok || got != "a" {
		t.Errorf("the zero scope's LookAlike = %q, %v", got, ok)
	}
	first, ok := identifier.Latest().FirstCollision([]string{"a", "b", "p\u0430y", "pay", "\u0430"})
	if !ok || first.First != "p\u0430y" || first.Second != "pay" {
		t.Errorf("FirstCollision = %v, %v", first, ok)
	}
	if _, ok := identifier.Latest().FirstCollision([]string{"a", "b", "a"}); ok {
		t.Error("a repeat is no collision")
	}
}

// A version is read from its whole text, never by a prefix.
func TestAVersionIsReadFromItsWholeText(t *testing.T) {
	for _, text := range []string{"16", "16.", "16.0.0", " 16.0", "16.0 ", "v16.0", "1", "", "15", "17.00", "16.0\n", "18"} {
		if v, err := identifier.ParseVersion(text); !errors.Is(err, identifier.ErrVersion) {
			t.Errorf("ParseVersion(%q) = %v, %v", text, v, err)
		}
	}
	for _, v := range identifier.Versions() {
		if got, err := identifier.ParseVersion(v.String()); err != nil || got != v {
			t.Errorf("ParseVersion(%q) = %v, %v", v, got, err)
		}
	}
	if len(identifier.Versions()) != 5 || identifier.Latest().Version() != identifier.V18_0 {
		t.Error("the versions")
	}
	if identifier.Runtime().Version() != identifier.HostVersion() {
		t.Error("the runtime is not the host's")
	}
	if got := identifier.Version(9).String(); got != "Version(9)" {
		t.Error(got)
	}
	defer func() {
		if recover() == nil {
			t.Error("Of(9) did not panic")
		}
	}()
	identifier.Of(9)
}

// The refusals of a profile are the ones docs/answers.md lists, in its order.
func TestAnIncoherentProfileIsRefused(t *testing.T) {
	for _, tc := range []struct {
		name string
		o    identifier.ProfileOptions
		want []identifier.Violation
	}{
		{"no start", identifier.ProfileOptions{StartBase: identifier.NoBase}, []identifier.Violation{{Rule: identifier.RuleEmptyStartSet, Index: -1, CodePoint: -1}}},
		{"all excluded", identifier.ProfileOptions{StartBase: identifier.ASCII, Exclude: "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"},
			[]identifier.Violation{{Rule: identifier.RuleEmptyStartSet, Index: -1, CodePoint: -1}}},
		{"medial is start", identifier.ProfileOptions{Medial: "a"}, []identifier.Violation{{Rule: identifier.RuleMedialAlsoStartOrContinue, Index: -1, CodePoint: 'a'}}},
		{"medial is continue", identifier.ProfileOptions{Medial: "5_"}, []identifier.Violation{
			{Rule: identifier.RuleMedialAlsoStartOrContinue, Index: -1, CodePoint: '5'}, {Rule: identifier.RuleMedialAlsoStartOrContinue, Index: -1, CodePoint: '_'}}},
		{"invisible", identifier.ProfileOptions{StartAdd: "\u200b", ContinueAdd: "\t", Medial: "\u00a0"}, []identifier.Violation{
			{Rule: identifier.RuleInvisibleAddition, Index: -1, CodePoint: 0x200b}, {Rule: identifier.RuleInvisibleAddition, Index: -1, CodePoint: '\t'},
			{Rule: identifier.RuleInvisibleAddition, Index: -1, CodePoint: 0xa0}}},
		{"all three", identifier.ProfileOptions{StartBase: identifier.NoBase, Medial: "a\u00ad"}, []identifier.Violation{
			{Rule: identifier.RuleEmptyStartSet, Index: -1, CodePoint: -1}, {Rule: identifier.RuleMedialAlsoStartOrContinue, Index: -1, CodePoint: 'a'},
			{Rule: identifier.RuleInvisibleAddition, Index: -1, CodePoint: 0xad}}},
	} {
		_, err := identifier.NewProfile(tc.o)
		var pe *identifier.ProfileError
		if !errors.As(err, &pe) {
			t.Errorf("%s: %v", tc.name, err)
			continue
		}
		if !slices.Equal(pe.Violations, tc.want) {
			t.Errorf("%s: %+v, want %+v", tc.name, pe.Violations, tc.want)
		}
	}
	// A space is the one white space a profile may add.
	profileOf(t, identifier.ProfileOptions{ContinueAdd: " "})
	// A medial character that the exclusion keeps out of Start and Continue is none of them.
	profileOf(t, identifier.ProfileOptions{Medial: "a", Exclude: "a"})
	// Options that are no options.
	for _, o := range []identifier.ProfileOptions{{StartBase: 9}, {ContinueBase: 9}, {Normalization: 9}, {StartAdd: "\xff"},
		{ContinueAdd: "a\xc3"}, {Medial: "\xed\xa0\x80"}, {Exclude: "\x80"}} {
		_, err := identifier.NewProfile(o)
		var oe *identifier.OptionError
		if !errors.As(err, &oe) {
			t.Errorf("%+v: %v", o, err)
		}
	}
}

// A parser's own options are refused as the hub says.
func TestParserOptions(t *testing.T) {
	for _, o := range []identifier.ParserOptions{{MinLength: -1}, {MaxLength: -1}, {MaxLength: 2049}, {MinLength: 257}, {MinLength: 9, MaxLength: 8}} {
		_, err := identifier.NewParser(identifier.Profile{}, o)
		var oe *identifier.OptionError
		if !errors.As(err, &oe) {
			t.Errorf("%+v: %v", o, err)
		}
	}
	p, err := identifier.NewParser(identifier.Profile{}, identifier.ParserOptions{MinLength: 2, MaxLength: 2048})
	must(t, err)
	if p.MinLength() != 2 || p.MaxLength() != 2048 || (identifier.Parser{}).MaxLength() != 256 || (identifier.Parser{}).MinLength() != 0 {
		t.Error("the lengths")
	}
	if p.Profile() != (identifier.Profile{}) {
		t.Error("the profile")
	}
	if _, err := p.Parse(strings.Repeat("a", 2048)); err != nil {
		t.Error(err)
	}
	if _, err := p.Parse(strings.Repeat("a", 2049)); err == nil {
		t.Error("2049")
	}
	if _, err := identifier.NewParser(identifier.Profile{}, identifier.ParserOptions{MinLength: 2048}); err != nil {
		// A least of 2048 needs a greatest of 2048, and the default is 256.
		var oe *identifier.OptionError
		if !errors.As(err, &oe) {
			t.Error(err)
		}
	}
}

// What a refusal says is the rule and the place, and never a character of the text: every message
// is compared whole, and no verb of fmt prints more.
func TestARefusalHoldsNoCharacterOfTheText(t *testing.T) {
	secret := "\u00e9\u5bc6\u7801"
	p, err := identifier.NewParser(profileOf(t, identifier.ProfileOptions{Medial: "-"}), identifier.ParserOptions{MaxLength: 64})
	must(t, err)
	var errs []error
	for _, text := range []string{"", "1" + secret, "a" + secret + "!", "a-", "a--b", "a\xff", "\xff", "e\u0301" + secret + "-", strings.Repeat("a", 65), "a\u200c" + secret} {
		_, err := p.Parse(text)
		if err == nil {
			t.Fatalf("%q reads", text)
		}
		errs = append(errs, err)
	}
	long, _ := identifier.NewParser(identifier.Profile{}, identifier.ParserOptions{MinLength: 5})
	_, e := long.Parse("ab")
	errs = append(errs, e)
	_, e = identifier.NewProfile(identifier.ProfileOptions{Medial: "\u00ad" + secret[:2]})
	errs = append(errs, e)
	_, e = identifier.NewProfile(identifier.ProfileOptions{StartAdd: "\xff"})
	errs = append(errs, e)
	for _, err := range errs {
		for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%d", "%10v", "%-30s"} {
			out := fmt.Sprintf(verb, err)
			for _, r := range secret + "\u0301\u00ad\xff" {
				if strings.ContainsRune(out, r) && r != 0xfffd {
					t.Errorf("%s of %T holds %q: %s", verb, err, r, out)
				}
			}
			if verb != "%q" && verb != "%x" && !strings.HasPrefix(out, "identifier: ") && !strings.Contains(verb, "10") && !strings.Contains(verb, "-30") {
				t.Errorf("%s: %q", verb, out)
			}
		}
		if !utf8.ValidString(err.Error()) {
			t.Error("the message is no UTF-8")
		}
	}
	// The messages, whole.
	want := map[string]string{
		"":                      "identifier: no character at byte 0",
		"1" + secret:            "identifier: the character cannot start an identifier at byte 0",
		"a" + secret + "!":      "identifier: the character is no identifier character at byte 9",
		"a-":                    "identifier: the medial character ends the text at byte 1",
		"a--b":                  "identifier: the medial character follows another at byte 2",
		"a\xff":                 "identifier: the character is no identifier character at byte 1",
		"\xff":                  "identifier: the character cannot start an identifier at byte 0",
		strings.Repeat("a", 65): "identifier: the text is longer than 64 code points",
	}
	for text, message := range want {
		_, err := p.Parse(text)
		if err == nil || err.Error() != message {
			t.Errorf("Parse(%.12q) = %v, want %q", text, err, message)
		}
	}
	// The text is held in no field and in no message, however the error is printed or encoded.
	_, err = p.Parse("e\u0301" + secret + "-")
	var pe *identifier.SyntaxError
	if !errors.As(err, &pe) || !pe.InForm || pe.Index != len("\u00e9"+secret) {
		t.Errorf("%+v", pe)
	}
	if encoded, err := json.Marshal(pe); err != nil || strings.Contains(string(encoded), secret) {
		t.Errorf("json.Marshal = %s, %v", encoded, err)
	}
	if got := err.Error(); got != "identifier: the medial character ends the text at byte 10 of the text in the profile's form" {
		t.Error(got)
	}
	v := identifier.Violation{Rule: identifier.RuleNotStartCharacter, Index: 0, CodePoint: '\u00e9'}
	if got := fmt.Sprintf("%+v %#v %v", v, v, v); got != strings.TrimSpace(strings.Repeat("NOT_START_CHARACTER at byte 0 ", 3)) {
		t.Error(got)
	}
	if got := (identifier.Violation{Rule: identifier.RuleEmpty, Index: -1, CodePoint: -1}).String(); got != "EMPTY" {
		t.Error(got)
	}
}

// Every named value has a text form that an encoder uses, and the structs with no exported field
// have one of their own.
func TestTextForms(t *testing.T) {
	type all struct {
		V identifier.Version
		N identifier.Normalization
		B identifier.Base
		R identifier.Rule
		C identifier.Constraint
		L identifier.RestrictionLevel
		J identifier.JoiningType
		D identifier.BidiClass
	}
	in := all{identifier.V16_0, identifier.NFKCCasefold, identifier.ASCII, identifier.RuleMedialAtEnd, identifier.MaxLength,
		identifier.HighlyRestrictive, identifier.DualJoining, identifier.BidiClassOf(0x5d0)}
	data, err := json.Marshal(in)
	must(t, err)
	if want := `{"V":"16.0","N":"NFKC_CASEFOLD","B":"ASCII","R":"MEDIAL_AT_END","C":"MAX_LENGTH","L":"HIGHLY_RESTRICTIVE","J":"DUAL_JOINING","D":"Right_To_Left"}`; string(data) != want {
		t.Errorf("%s", data)
	}
	var out all
	must(t, json.Unmarshal(data, &out))
	if out != in {
		t.Errorf("%+v", out)
	}
	for _, bad := range []string{`{"V":"16"}`, `{"V":16}`, `{"N":"nfc"}`, `{"B":"XID "}`, `{"R":"` + strings.Repeat("A", 300) + `"}`, `{"L":""}`} {
		if err := json.Unmarshal([]byte(bad), &out); err == nil {
			t.Errorf("%s reads", bad)
		}
	}
	if _, err := json.Marshal(identifier.Version(9)); err == nil {
		t.Error("a version that is none is written")
	}
	// A value with no exported field has a text form that is an error, so that nothing is written
	// as {}, by value or by pointer, and nothing is read.
	for name, v := range map[string]any{"profile": identifier.Profile{}, "parser": identifier.Parser{}, "scope": &identifier.ConfusableScope{}} {
		if data, err := json.Marshal(v); !errors.Is(err, identifier.ErrNoText) {
			t.Errorf("%s is written as %s, %v", name, data, err)
		}
	}
	for name, v := range map[string]any{"profile": &identifier.Profile{}, "parser": &identifier.Parser{}, "scope": &identifier.ConfusableScope{}} {
		if err := json.Unmarshal([]byte(`"x"`), v); !errors.Is(err, identifier.ErrNoText) {
			t.Errorf("%s is read: %v", name, err)
		}
	}
	var p identifier.Profile
	if err := json.Unmarshal([]byte(`"x"`), &p); !errors.Is(err, identifier.ErrNoText) {
		t.Error(err)
	}
	var u identifier.Unicode
	must(t, json.Unmarshal([]byte(`"17.0"`), &u))
	if u.Version() != identifier.V17_0 {
		t.Error(u.Version())
	}
	if data, err := json.Marshal(identifier.Of(identifier.V15_1)); err != nil || string(data) != `"15.1"` {
		t.Errorf("%s %v", data, err)
	}
	// A Unicode held by value is written as a version too, and not as {}.
	if data, err := json.Marshal(struct{ U identifier.Unicode }{*identifier.Of(identifier.V16_0)}); err != nil || string(data) != `{"U":"16.0"}` {
		t.Errorf("%s %v", data, err)
	}
}

// What Latest, Of and Runtime give is the caller's own: decoding into a field that holds one
// changes no other, and the race detector sees no write to what another goroutine reads.
func TestDecodingIntoAUnicodeChangesNoOther(t *testing.T) {
	field := struct{ U *identifier.Unicode }{identifier.Latest()}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 1000 {
			if identifier.Latest().Version() != identifier.V18_0 || identifier.Of(identifier.V17_0).Version() != identifier.V17_0 {
				t.Error("a Unicode was changed from outside")
				return
			}
		}
	}()
	for range 1000 {
		must(t, json.Unmarshal([]byte(`{"U":"15.0"}`), &field))
		must(t, json.Unmarshal([]byte(`{"U":"15.0"}`), &field))
		field.U = identifier.Latest()
	}
	<-done
	must(t, json.Unmarshal([]byte(`{"U":"15.0"}`), &field))
	if field.U.Version() != identifier.V15_0 || identifier.Latest().Version() != identifier.V18_0 || identifier.Runtime().Version() != identifier.HostVersion() {
		t.Errorf("the field is %v, Latest %v", field.U.Version(), identifier.Latest().Version())
	}
	own := identifier.Latest()
	scope := own.NewConfusableScope()
	must(t, json.Unmarshal([]byte(`"15.0"`), own))
	scope.Add("p")
	// U+00FE is confusable with p from 16.0 and not in 15.0: the scope keeps the version it was
	// made of.
	if _, collides := scope.Add("\u00fe"); !collides {
		t.Error("a scope followed the Unicode that it was made of")
	}
}

// The parser's answers where the value is the text, and where it is not.
func TestParse(t *testing.T) {
	p := identifier.Parser{}
	for text, want := range map[string]string{"abc": "abc", "e\u0301": "\u00e9", "\u00e9": "\u00e9", "_a": "", "a_": "a_", "a1": "a1"} {
		got, err := p.Parse(text)
		if want == "" {
			if err == nil {
				t.Errorf("%q reads", text)
			}
			continue
		}
		if err != nil || got != want {
			t.Errorf("Parse(%q) = %q, %v", text, got, err)
		}
		if !p.Valid(text) {
			t.Errorf("Valid(%q)", text)
		}
	}
	// An index in a refusal is of the value where there is one.
	_, err := p.Parse("e\u0301\u2603")
	var pe *identifier.SyntaxError
	if !errors.As(err, &pe) || pe.Rule != identifier.RuleNotIdentifierCharacter || pe.Index != 2 || !pe.InForm {
		t.Errorf("%+v", pe)
	}
	// A text that is no UTF-8 is refused before it is made into a form, at its first byte.
	for text, want := range map[string][2]int{"\xff": {int(identifier.RuleNotStartCharacter), 0}, "a\xc3": {int(identifier.RuleNotIdentifierCharacter), 1},
		"a\xed\xa0\x80b": {int(identifier.RuleNotIdentifierCharacter), 1}, "\xed\xa0\x80": {int(identifier.RuleNotStartCharacter), 0},
		"e\u0301\xff": {int(identifier.RuleNotIdentifierCharacter), 3},
		"a\ufffd\xff": {int(identifier.RuleNotIdentifierCharacter), 4}} {
		_, err := p.Parse(text)
		if !errors.As(err, &pe) || int(pe.Rule) != want[0] || pe.Index != want[1] || pe.InForm {
			t.Errorf("Parse(%q) = %+v", text, err)
		}
	}
}

// Answers for a rune out of range, and an index that is outside the text.
func TestOutOfRange(t *testing.T) {
	for _, r := range []rune{-1, 0x110000, 0x7fffffff, -0x80000000, 0xd800, 0xdfff} {
		if identifier.IsIDStart(r) || identifier.IsIDContinue(r) || identifier.IsXIDStart(r) || identifier.IsXIDContinue(r) ||
			identifier.IsDefaultIgnorable(r) || identifier.IsWhitespace(r) || identifier.IsPatternWhitespace(r) || identifier.IsVirama(r) ||
			identifier.JoiningTypeOf(r) != identifier.NonJoining || identifier.ScriptOf(r) != "Unknown" ||
			identifier.Latest().IsIdentifierAllowed(r) || len(identifier.Latest().ScriptExtensions(r)) != 1 {
			t.Errorf("U+%X", r)
		}
		_ = identifier.BidiClassOf(r)
	}
	for _, f := range []func(){
		func() { identifier.JoinerPermitted("a\u200cb", 9) },
		func() { identifier.JoinerPermitted("a", -1) },
		func() { identifier.JoinerPermitted("ab", 2) },
		func() { identifier.JoinerPermitted("", 0) },
		func() { identifier.Profile{}.IdentifierEnd("ab", 3) },
		func() { identifier.Profile{}.IdentifierEnd("ab", -1) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("no panic for an index outside the text")
				}
			}()
			f()
		}()
	}
	// An index inside a character is a byte that is no UTF-8: no identifier starts there and no
	// joiner stands there.
	if got := (identifier.Profile{}).IdentifierEnd("\u00e9a", 1); got != 1 {
		t.Errorf("IdentifierEnd inside a character = %d", got)
	}
	if identifier.JoinerPermitted("\u0628\u200c\u0628", 1) {
		t.Error("a joiner inside a character")
	}
	if got := (identifier.Profile{}).IdentifierEnd("ab", 2); got != 2 {
		t.Errorf("IdentifierEnd at the end = %d", got)
	}
}

// A profile's characters are asked of three questions, and each answers for what only it holds.
func TestAProfileAnswersForEachSetItHolds(t *testing.T) {
	p := profileOf(t, identifier.ProfileOptions{StartBase: identifier.ASCII, ContinueBase: identifier.XID,
		StartAdd: "$", ContinueAdd: "~", Medial: "-", Exclude: "z"})
	for _, tc := range []struct {
		r                                   rune
		start, continues, medial, any, adds bool
	}{
		{'a', true, true, false, true, false},
		{'5', false, true, false, true, false},
		{'$', true, false, false, true, true},
		{'~', false, true, false, true, true},
		{'-', false, false, true, true, true},
		{'z', false, false, false, false, false},
		{'+', false, false, false, false, false},
		{0x110000, false, false, false, false, false},
	} {
		if p.IsStart(tc.r) != tc.start || p.IsContinue(tc.r) != tc.continues || p.IsMedial(tc.r) != tc.medial ||
			p.IsIdentifierCharacter(tc.r) != tc.any || p.Adds(tc.r) != tc.adds {
			t.Errorf("U+%04X: start %v, continue %v, medial %v, any %v, adds %v", tc.r, p.IsStart(tc.r), p.IsContinue(tc.r),
				p.IsMedial(tc.r), p.IsIdentifierCharacter(tc.r), p.Adds(tc.r))
		}
	}
}

// A character the profile adds is no restricted character, and one that the file restricts is.
func TestARestrictedCharacterIsOneNeitherTheFileNorTheProfileAdmits(t *testing.T) {
	u := identifier.Latest()
	text := "ab\u2603c"
	if v, ok := u.RestrictedCharacter(text, identifier.Profile{}); !ok || v.Index != 2 || v.CodePoint != 0x2603 || v.Rule != identifier.RuleRestrictedCharacter {
		t.Errorf("without the profile: %v, %v", v, ok)
	}
	added := profileOf(t, identifier.ProfileOptions{ContinueAdd: "\u2603"})
	if _, ok := u.RestrictedCharacter(text, added); ok {
		t.Errorf("a character the profile adds is restricted")
	}
}

// UTS #39's levels, one text for each, and the scripts of a text that holds Common characters.
func TestRestrictionLevelsAndScriptsOfKnownTexts(t *testing.T) {
	u := identifier.Latest()
	for _, tc := range []struct {
		text string
		want identifier.RestrictionLevel
	}{
		{"", identifier.ASCIIOnly},
		{"abc_123", identifier.ASCIIOnly},
		{"caf\u00e9", identifier.SingleScript},
		{"\u6f22\u3042", identifier.SingleScript},        // Han and Hiragana: Jpan.
		{"\u6f22\u1112", identifier.SingleScript},        // Han and Hangul: Kore.
		{"\u6f22\u3105", identifier.SingleScript},        // Han and Bopomofo: Hanb.
		{"a\u3042", identifier.HighlyRestrictive},        // Latin and Hiragana.
		{"a\u0561", identifier.ModeratelyRestrictive},    // Latin and Armenian, which is Recommended.
		{"p\u0430ypal", identifier.MinimallyRestrictive}, // Latin and Cyrillic.
		{"\u3042\u1112", identifier.MinimallyRestrictive},
	} {
		if got := u.RestrictionLevel(tc.text); got != tc.want {
			t.Errorf("RestrictionLevel(%q) = %v, want %v", tc.text, got, tc.want)
		}
	}
	for _, tc := range []struct {
		text string
		want []identifier.Script
	}{
		{"a1", []identifier.Script{"Latin"}},
		{"1_", nil},
		{"a\u0430", []identifier.Script{"Cyrillic", "Latin"}},
	} {
		got := u.Scripts(tc.text)
		if fmt.Sprint(got) != fmt.Sprint(tc.want) {
			t.Errorf("Scripts(%q) = %v, want %v", tc.text, got, tc.want)
		}
	}
}

// A scope that is never made answers for the Unicode of the host, and a parser of the default
// length is the zero parser however its length was said.
func TestTheZeroValuesAnswerAsTheHostDoes(t *testing.T) {
	var scope identifier.ConfusableScope
	scope.Add("p")
	_, collides := scope.Add("\u00fe")
	u := identifier.Runtime()
	if want := u.Skeleton("p") == u.Skeleton("\u00fe"); collides != want {
		t.Errorf("a zero scope on a host of %v: collision %v, want %v", u.Version(), collides, want)
	}
	zero, err := identifier.NewParser(identifier.Profile{}, identifier.ParserOptions{MaxLength: identifier.DefaultMaxLength})
	if err != nil || zero != (identifier.Parser{}) || zero.MaxLength() != 256 {
		t.Errorf("a parser of the default length is not the zero parser: %v", err)
	}
}

// What a parser refuses for its length names the limit that it broke.
func TestAConstraintNamesItsLimit(t *testing.T) {
	p, err := identifier.NewParser(identifier.Profile{}, identifier.ParserOptions{MinLength: 3, MaxLength: 5})
	if err != nil {
		t.Fatal(err)
	}
	for text, want := range map[string]identifier.ConstraintError{
		"ab":     {Constraint: identifier.MinLength, Bound: 3},
		"abcdef": {Constraint: identifier.MaxLength, Bound: 5},
	} {
		_, err := p.Parse(text)
		var ce *identifier.ConstraintError
		if !errors.As(err, &ce) || *ce != want {
			t.Errorf("Parse(%q) = %v, want %v", text, err, want)
		}
	}
}

// A refusal of a read is a ParserError, a *SyntaxError or a *ConstraintError.
func TestARefusalIsAParserError(t *testing.T) {
	p, err := identifier.NewParser(identifier.Profile{}, identifier.ParserOptions{MaxLength: 5})
	if err != nil {
		t.Fatal(err)
	}
	for text, want := range map[string]string{"abcdef": "*identifier.ConstraintError", "": "*identifier.SyntaxError"} {
		_, err := p.Parse(text)
		var pe identifier.ParserError
		if !errors.As(err, &pe) || fmt.Sprintf("%T", pe) != want {
			t.Errorf("Parse(%q) = %T, want a ParserError that is a %s", text, pe, want)
		}
	}
}

// A medial character is taken into an identifier only where a Continue character follows it.
func TestIdentifierEndStopsBeforeAMedialThatNothingFollows(t *testing.T) {
	p := profileOf(t, identifier.ProfileOptions{Medial: "-"})
	for _, tc := range []struct {
		text string
		want int
	}{
		{"ab", 2}, {"ab-", 2}, {"ab--c", 2}, {"ab-c", 4}, {"ab-c-", 4}, {"ab-c-d", 6}, {"-ab", 0}, {"ab-!", 2},
	} {
		if got := p.IdentifierEnd(tc.text, 0); got != tc.want {
			t.Errorf("IdentifierEnd(%q) = %d, want %d", tc.text, got, tc.want)
		}
	}
}

// A length is in code points: at the limit, one under and one over, a character of one to four
// bytes counts one, and so does each maximal subpart of bytes that are no UTF-8, whose first byte
// is refused for its place and never for its length until the limit is past.
func TestALengthIsInCodePoints(t *testing.T) {
	const limit = 16
	p, err := identifier.NewParser(identifier.Profile{}, identifier.ParserOptions{MaxLength: limit})
	must(t, err)
	least, err := identifier.NewParser(identifier.Profile{}, identifier.ParserOptions{MinLength: limit, MaxLength: limit})
	must(t, err)
	const none = identifier.Constraint(255)
	constraintOf := func(text string, p identifier.Parser) identifier.Constraint {
		t.Helper()
		_, err := p.Parse(text)
		var ce *identifier.ConstraintError
		if !errors.As(err, &ce) {
			return none
		}
		return ce.Constraint
	}
	for _, character := range []string{"a", "\u00e9", "\u4e00", "\U00020000"} {
		for n, want := range map[int]identifier.Constraint{limit - 1: identifier.MinLength, limit: none, limit + 1: identifier.MaxLength} {
			text := strings.Repeat(character, n)
			if got := constraintOf(text, p); n == limit+1 != (got == identifier.MaxLength) {
				t.Errorf("%U x %d: max, got %v", []rune(character)[0], n, got)
			}
			if got := constraintOf(text, least); got != want {
				t.Errorf("%U x %d: min and max, got %v, want %v", []rune(character)[0], n, got, want)
			}
		}
	}
	for _, subpart := range []string{"\xe2\x82", "\xf0\x9f\x98", "\xf0\x9f", "\x80", "\xff"} {
		for n, want := range map[int]identifier.Constraint{limit - 1: identifier.MinLength, limit: none, limit + 1: identifier.MaxLength} {
			// Each subpart is one, and the one before `a` makes the fault at byte 1.
			text := "a" + strings.Repeat(subpart, n-1)
			got := constraintOf(text, least)
			if got != want {
				t.Errorf("%q x %d: got %v, want %v", subpart, n, got, want)
			}
			if got == none {
				var pe *identifier.SyntaxError
				if _, err := least.Parse(text); !errors.As(err, &pe) || pe.Rule != identifier.RuleNotIdentifierCharacter || pe.Index != 1 {
					t.Errorf("%q x %d: %v", subpart, n, err)
				}
			}
		}
	}
	// The length is of the text as given, before the form: `e` and U+0301 are two, and the one
	// that NFC makes of them is one.
	one, err := identifier.NewParser(identifier.Profile{}, identifier.ParserOptions{MaxLength: 1})
	must(t, err)
	if got := constraintOf("e\u0301", one); got != identifier.MaxLength {
		t.Errorf("e and U+0301 under 1: %v", got)
	}
	if _, err := one.Parse("\u00e9"); err != nil {
		t.Error(err)
	}
}

// No refusal holds a character or a byte of the text, written or escaped, by any verb: each path
// refuses at a character beyond ASCII, at bytes that are no UTF-8, or for a length.
func TestNoRefusalHoldsACharacterOfTheTextWrittenOrEscaped(t *testing.T) {
	secret := "\u00e9\u5bc6\U0001F9E8"
	parsers := map[string]identifier.ParserOptions{
		"default": {},
		"least":   {MinLength: 60, MaxLength: 80},
		"most":    {MaxLength: 4},
	}
	texts := []string{
		"1" + secret, "a" + secret, "a" + secret + "-", "e\u0301" + secret + "-", "\u00e9",
		strings.Repeat(secret, 30), "a\xe2\x82", "a\xf0\x9f\x98x", "\xc3(", "a\xff", "\xed\xa0\x80",
	}
	var errs []error
	for _, form := range []identifier.Normalization{identifier.NFC, identifier.NFKC, identifier.NoNormalization} {
		profile := profileOf(t, identifier.ProfileOptions{Normalization: form, Medial: "-"})
		for _, options := range parsers {
			p, err := identifier.NewParser(profile, options)
			must(t, err)
			for _, text := range texts {
				if _, err := p.Parse(text); err != nil {
					errs = append(errs, err)
				}
			}
		}
		for _, text := range texts {
			if v, ok := profile.Violation(text); ok {
				errs = append(errs, fmt.Errorf("%v", v), fmt.Errorf("%+v", v), fmt.Errorf("%s", fmt.Sprintf("%#v", v)))
			}
		}
	}
	if len(errs) < 60 {
		t.Fatalf("only %d refusals", len(errs))
	}
	forms := map[string][]string{}
	for _, r := range secret + "\u0301" {
		forms[string(r)] = []string{string(r), fmt.Sprintf("%U", r), fmt.Sprintf("\\u%04x", r), fmt.Sprintf("\\u%04X", r),
			fmt.Sprintf("\\U%08x", r), strconv.QuoteToASCII(string(r)), fmt.Sprintf("%x", string(r)), fmt.Sprintf("%X", string(r)),
			fmt.Sprintf("%04X", r), fmt.Sprintf("%04x", r)}
	}
	for _, b := range []string{"\\xe2", "\\x82", "\\xf0", "\\x9f", "\\x98", "\\xff", "\\xc3", "\\xed", "\\xa0", "0xff", "0xE2", "E2 82"} {
		forms[b] = []string{b}
	}
	for _, err := range errs {
		for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q"} {
			out := fmt.Sprintf(verb, err)
			if !utf8.ValidString(out) {
				t.Errorf("%s: no UTF-8", verb)
			}
			for what, spellings := range forms {
				for _, spelling := range spellings {
					if strings.Contains(out, spelling) {
						t.Errorf("%s of %T holds %q (%q): %s", verb, err, what, spelling, out)
					}
				}
			}
		}
	}
}
