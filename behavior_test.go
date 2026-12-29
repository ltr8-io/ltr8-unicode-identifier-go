package identifier_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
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
	// Formats of the same profile and lengths are two formats, which answer alike and hold the
	// same profile.
	p1, _ := identifier.NewFormat(identifier.Options{Profile: a, MaxLength: new(int64(256))})
	p2, _ := identifier.NewFormat(identifier.Options{Profile: a})
	if p1 == p2 || p1.Profile() != p2.Profile() || p1.MaxLength() != p2.MaxLength() {
		t.Error("two formats of the same options are one, or differ")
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

// A format's own options are refused as the hub says, with an *OptionError and no format, and the
// accessors answer what is in force. A MaxLength of 0 is one set, which admits no identifier.
func TestFormatOptions(t *testing.T) {
	for _, o := range []identifier.Options{{MinLength: new(int64(-1))}, {MaxLength: new(int64(-1))},
		{MaxLength: new(int64(0))}, {MaxLength: new(int64(2049))}, {MinLength: new(int64(257))},
		{MinLength: new(int64(9)), MaxLength: new(int64(8))}} {
		f, err := identifier.NewFormat(o)
		var oe *identifier.OptionError
		if !errors.As(err, &oe) || f != nil {
			t.Errorf("%+v: %v, %v", o, f, err)
		}
	}
	p, err := identifier.NewFormat(identifier.Options{MinLength: new(int64(2)), MaxLength: new(int64(2048))})
	must(t, err)
	if p.MinLength() != 2 || p.MaxLength() != 2048 || identifier.Standard.MaxLength() != 256 || identifier.Standard.MinLength() != 0 {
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
	// A least of 2048 needs a greatest of 2048, and the default is 256.
	var oe *identifier.OptionError
	if _, err := identifier.NewFormat(identifier.Options{MinLength: new(int64(2048))}); !errors.As(err, &oe) ||
		err.Error() != "identifier: MinLength is above MaxLength" {
		t.Error(err)
	}
	for _, o := range []identifier.Options{{MaxLength: new(int64(0))}, {MaxLength: new(int64(-1))}} {
		if _, err := identifier.NewFormat(o); err == nil || err.Error() != "identifier: MaxLength is below 1" {
			t.Errorf("%v", err)
		}
	}
	if _, err := identifier.NewFormat(identifier.Options{MinLength: new(int64(-1))}); err == nil ||
		err.Error() != "identifier: MinLength is below 0" {
		t.Errorf("%v", err)
	}
	if _, err := identifier.NewFormat(identifier.Options{MaxLength: new(int64(2049))}); err == nil ||
		err.Error() != "identifier: MaxLength is above 2048" {
		t.Errorf("%v", err)
	}
	// The format keeps the figure, and not the caller's pointer to it.
	n := int64(8)
	q, err := identifier.NewFormat(identifier.Options{MaxLength: &n})
	must(t, err)
	n = 9
	if q.MaxLength() != 8 {
		t.Errorf("the format's MaxLength followed the caller's variable to %d", q.MaxLength())
	}
}

// What a refusal says is the rule and the place, and never a character of the text: every message
// is compared whole, and no verb of fmt prints more.
func TestARefusalHoldsNoCharacterOfTheText(t *testing.T) {
	secret := "\u00e9\u5bc6\u7801"
	p, err := identifier.NewFormat(identifier.Options{Profile: profileOf(t, identifier.ProfileOptions{Medial: "-"}), MaxLength: new(int64(64))})
	must(t, err)
	var errs []error
	for _, text := range []string{"", "1" + secret, "a" + secret + "!", "a-", "a--b", "a\xff", "\xff", "e\u0301" + secret + "-", strings.Repeat("a", 65), "a\u200c" + secret} {
		_, err := p.Parse(text)
		if err == nil {
			t.Fatalf("%q reads", text)
		}
		errs = append(errs, err)
	}
	long, _ := identifier.NewFormat(identifier.Options{MinLength: new(int64(5))})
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
		strings.Repeat("a", 65): "identifier: the value is longer than 64 code points",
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
	if !errors.As(err, &pe) || pe.Index != len("e\u0301"+secret) {
		t.Errorf("%+v", pe)
	}
	if encoded, err := json.Marshal(pe); err != nil || strings.Contains(string(encoded), secret) {
		t.Errorf("json.Marshal = %s, %v", encoded, err)
	}
	if got := err.Error(); got != "identifier: the medial character ends the text at byte 11" {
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
	// as {}, by value or by pointer, and nothing is read. A Format has none: it is made of options,
	// and a caller does not write one.
	for name, v := range map[string]any{"profile": identifier.Profile{}, "scope": &identifier.ConfusableScope{}} {
		if data, err := json.Marshal(v); !errors.Is(err, identifier.ErrNoText) {
			t.Errorf("%s is written as %s, %v", name, data, err)
		}
	}
	for name, v := range map[string]any{"profile": &identifier.Profile{}, "scope": &identifier.ConfusableScope{}} {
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

// The format's answers where the value is the text, and where it is not.
func TestParse(t *testing.T) {
	p := identifier.Standard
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
	// An index in a refusal is of the text, where the form changed it too.
	_, err := p.Parse("e\u0301\u2603")
	var pe *identifier.SyntaxError
	if !errors.As(err, &pe) || pe.Rule != identifier.RuleNotIdentifierCharacter || pe.Index != 3 {
		t.Errorf("%+v", pe)
	}
	// A text that is no UTF-8 is refused before it is made into a form, at its first byte.
	for text, want := range map[string][2]int{"\xff": {int(identifier.RuleNotStartCharacter), 0}, "a\xc3": {int(identifier.RuleNotIdentifierCharacter), 1},
		"a\xed\xa0\x80b": {int(identifier.RuleNotIdentifierCharacter), 1}, "\xed\xa0\x80": {int(identifier.RuleNotStartCharacter), 0},
		"e\u0301\xff": {int(identifier.RuleNotIdentifierCharacter), 3},
		"a\ufffd\xff": {int(identifier.RuleNotIdentifierCharacter), 4}} {
		_, err := p.Parse(text)
		if !errors.As(err, &pe) || int(pe.Rule) != want[0] || pe.Index != want[1] {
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

// A scope that is never made answers for the Unicode of the host, and a format of the default
// length answers as Standard however its length was said. The zero Format is none that a caller
// made, and panics where it is used, naming the constructor.
func TestTheZeroValuesAnswerAsTheHostDoes(t *testing.T) {
	var scope identifier.ConfusableScope
	scope.Add("p")
	_, collides := scope.Add("\u00fe")
	u := identifier.Runtime()
	if want := u.Skeleton("p") == u.Skeleton("\u00fe"); collides != want {
		t.Errorf("a zero scope on a host of %v: collision %v, want %v", u.Version(), collides, want)
	}
	stated, err := identifier.NewFormat(identifier.Options{MaxLength: new(int64(identifier.DefaultMaxLength))})
	if err != nil || stated.MaxLength() != 256 || identifier.Standard.MaxLength() != 256 {
		t.Errorf("a format of the default length: %v", err)
	}
	long := strings.Repeat("a", 257)
	for _, text := range []string{strings.Repeat("a", 256), long, "a!"} {
		_, e1 := stated.Parse(text)
		_, e2 := identifier.Standard.Parse(text)
		if !reflect.DeepEqual(e1, e2) {
			t.Errorf("%q: %v, and Standard %v", text, e1, e2)
		}
	}
	for name, use := range map[string]func(f *identifier.Format){
		"Parse":      func(f *identifier.Format) { _, _ = f.Parse("a") },
		"ParseBytes": func(f *identifier.Format) { _, _ = f.ParseBytes([]byte("a"), 0, 1) },
		"Valid":      func(f *identifier.Format) { _ = f.Valid("a") },
		"Append":     func(f *identifier.Format) { _, _ = f.Append(nil, "a") },
		"Writable":   func(f *identifier.Format) { _ = f.Writable("a") },
		"MaxLength":  func(f *identifier.Format) { _ = f.MaxLength() },
		"Profile":    func(f *identifier.Format) { _ = f.Profile() },
		"ParseValue": func(f *identifier.Format) {
			_, _ = identifier.ParseValue(f, "a", func(string, int, int, string) int { return 0 })
		},
	} {
		func() {
			defer func() {
				if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), "NewFormat makes one") {
					t.Errorf("%s of the zero Format: %v", name, r)
				}
			}()
			use(new(identifier.Format))
		}()
	}
}

// What a format refuses for its length names the bound that it broke, and the length it found.
func TestAConstraintNamesItsBound(t *testing.T) {
	p, err := identifier.NewFormat(identifier.Options{MinLength: new(int64(3)), MaxLength: new(int64(5))})
	if err != nil {
		t.Fatal(err)
	}
	for text, want := range map[string]identifier.ConstraintError{
		"ab":     {Constraint: identifier.MinLength, Count: 2, Bound: 3},
		"abcdef": {Constraint: identifier.MaxLength, Count: 6, Bound: 5},
	} {
		_, err := p.Parse(text)
		var ce *identifier.ConstraintError
		if !errors.As(err, &ce) || *ce != want {
			t.Errorf("Parse(%q) = %v, want %v", text, err, want)
		}
	}
}

// A refusal of a read is a ParserError, a *SyntaxError, a *ConstraintError or a *LimitError.
func TestARefusalIsAParserError(t *testing.T) {
	p, err := identifier.NewFormat(identifier.Options{MaxLength: new(int64(5))})
	if err != nil {
		t.Fatal(err)
	}
	for text, want := range map[string]string{"abcdef": "*identifier.ConstraintError", "": "*identifier.SyntaxError",
		strings.Repeat("a", 8193): "*identifier.LimitError"} {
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
// bytes counts one. Bytes that are no UTF-8 have no value and so no length of one: each is refused
// for its place, whatever the length options are, and never for a length.
func TestALengthIsInCodePoints(t *testing.T) {
	const limit = 16
	least, err := identifier.NewFormat(identifier.Options{MinLength: new(int64(limit)), MaxLength: new(int64(limit))})
	must(t, err)
	const none = identifier.Constraint(255)
	constraintOf := func(text string, p *identifier.Format) identifier.Constraint {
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
			if got := constraintOf(strings.Repeat(character, n), least); got != want {
				t.Errorf("%U x %d: got %v, want %v", []rune(character)[0], n, got, want)
			}
		}
	}
	for _, subpart := range []string{"\xe2\x82", "\xf0\x9f\x98", "\xf0\x9f", "\x80", "\xff"} {
		for _, n := range []int{limit - 1, limit, limit + 1} {
			// Each subpart is one code point, and the one after `a` makes the fault at byte 1.
			text := "a" + strings.Repeat(subpart, n-1)
			var pe *identifier.SyntaxError
			if _, err := least.Parse(text); !errors.As(err, &pe) || pe.Rule != identifier.RuleNotIdentifierCharacter || pe.Index != 1 {
				t.Errorf("%q x %d: %v", subpart, n, err)
			}
		}
	}
}

// The length is of the value, after the form: `e` and U+0301 are two code points and the one that
// NFC makes of them is one, so a greatest length of 1 admits them and a least of 2 does not. A text
// of soft hyphens has no value under NFKC_Casefold, and a least of 1 refuses it.
func TestALengthIsOfTheValue(t *testing.T) {
	nfc := profileOf(t, identifier.ProfileOptions{Normalization: identifier.NFC})
	one, err := identifier.NewFormat(identifier.Options{Profile: nfc, MaxLength: new(int64(1))})
	must(t, err)
	if got, err := one.Parse("e\u0301"); err != nil || got != "\u00e9" {
		t.Errorf("e and U+0301 under a greatest of 1: %q, %v", got, err)
	}
	two, err := identifier.NewFormat(identifier.Options{Profile: nfc, MinLength: new(int64(2))})
	must(t, err)
	var ce *identifier.ConstraintError
	if _, err := two.Parse("e\u0301"); !errors.As(err, &ce) || *ce != (identifier.ConstraintError{Constraint: identifier.MinLength, Count: 1, Bound: 2}) {
		t.Errorf("e and U+0301 under a least of 2: %v", err)
	}
	fold := profileOf(t, identifier.ProfileOptions{Normalization: identifier.NFKCCasefold})
	soft := strings.Repeat("\u00ad", 128)
	atLeastOne, err := identifier.NewFormat(identifier.Options{Profile: fold, MinLength: new(int64(1))})
	must(t, err)
	if _, err := atLeastOne.Parse(soft); !errors.As(err, &ce) || ce.Constraint != identifier.MinLength {
		t.Errorf("128 soft hyphens under a least of 1: %v", err)
	}
	anyLength, err := identifier.NewFormat(identifier.Options{Profile: fold})
	must(t, err)
	var pe *identifier.SyntaxError
	if _, err := anyLength.Parse(soft); !errors.As(err, &pe) || pe.Rule != identifier.RuleEmpty {
		t.Errorf("128 soft hyphens under no least: %v", err)
	}
	// A text of many code points whose value is within the greatest is read.
	const text = 1000
	wide, err := identifier.NewFormat(identifier.Options{Profile: fold, MaxLength: new(int64(2))})
	must(t, err)
	if got, err := wide.Parse("a" + strings.Repeat("\u00ad", text) + "b"); err != nil || got != "ab" {
		t.Errorf("a, %d soft hyphens and b: %q, %v", text, got, err)
	}
}

// The text is judged for the input ceiling first, 8,192 code points as it is given, whatever its
// value would be, and a refusal holds the figure and the index, and nothing of the text. The index
// counts bytes, and each maximal subpart of bytes that are no UTF-8 counts one code point.
func TestTheInputCeilingIsOfTheTextAsItIsGiven(t *testing.T) {
	const ceiling = 8192
	fold := profileOf(t, identifier.ProfileOptions{Normalization: identifier.NFKCCasefold})
	p, err := identifier.NewFormat(identifier.Options{Profile: fold})
	must(t, err)
	// 8,191 soft hyphens and a letter have a value of one, and 8,192 and a letter are over.
	if got, err := p.Parse(strings.Repeat("\u00ad", ceiling-1) + "A"); err != nil || got != "a" {
		t.Errorf("8,191 soft hyphens and a letter: %q, %v", got, err)
	}
	var le *identifier.LimitError
	text := strings.Repeat("\u00ad", ceiling) + "A"
	_, err = p.Parse(text)
	if !errors.As(err, &le) || *le != (identifier.LimitError{Limit: identifier.LimitInputLength, Bound: ceiling, Index: 2 * ceiling}) {
		t.Errorf("8,192 soft hyphens and a letter: %#v, %v", le, err)
	}
	// The ceiling is judged before a byte that is no UTF-8, which is judged before the length.
	for _, tc := range []struct {
		text  string
		index int
	}{
		{strings.Repeat("\xff", ceiling+1), ceiling},
		{strings.Repeat("\xe2\x82", ceiling+1), 2 * ceiling},
		{strings.Repeat("\xf0\x9f\x98", ceiling) + "\xf0\x9f", 3 * ceiling},
		{"\xff" + strings.Repeat("\U00020000", ceiling), 1 + 4*(ceiling-1)},
	} {
		_, err := p.Parse(tc.text)
		if !errors.As(err, &le) || le.Index != tc.index || le.Bound != ceiling {
			t.Errorf("%.8q of %d bytes: %v, want the limit at %d", tc.text, len(tc.text), err, tc.index)
		}
		if p.Valid(tc.text) {
			t.Errorf("%.8q: Valid", tc.text)
		}
	}
	// At the ceiling the byte that is no UTF-8 is refused for its place.
	var pe *identifier.SyntaxError
	if _, err := p.Parse(strings.Repeat("\xff", ceiling)); !errors.As(err, &pe) || pe.Rule != identifier.RuleNotStartCharacter || pe.Index != 0 {
		t.Errorf("8,192 bytes that are no UTF-8: %v", err)
	}
	// The ceiling is no multiple of the greatest length: every greatest length refuses the same
	// texts.
	for _, max := range []int{1, 256, 2048} {
		q, err := identifier.NewFormat(identifier.Options{Profile: fold, MaxLength: new(int64(max))})
		must(t, err)
		if _, err := q.Parse(strings.Repeat("a", ceiling+1)); !errors.As(err, &le) || le.Index != ceiling {
			t.Errorf("a greatest of %d, 8,193 letters: %v", max, err)
		}
		if _, err := q.Parse(strings.Repeat("a", ceiling)); !errors.As(err, new(*identifier.ConstraintError)) {
			t.Errorf("a greatest of %d, 8,192 letters: %v", max, err)
		}
	}
}

// A limit holds the limit, its figure and the index, and nothing of the text; it is a ParserError
// and no other kind, and its message says what it counts, with the figure or without it.
func TestALimitErrorHoldsNothingOfTheText(t *testing.T) {
	p, err := identifier.NewFormat(identifier.Options{})
	must(t, err)
	secret := "\u00e9\u5bc6\U0001F9E8"
	_, err = p.Parse(strings.Repeat(secret, 3000))
	var le *identifier.LimitError
	var pe identifier.ParserError
	if !errors.As(err, &le) || !errors.As(err, &pe) || pe != error(le) {
		t.Fatalf("%v", err)
	}
	if err.Error() != "identifier: the text is longer than 8192 code points, at byte "+fmt.Sprint(le.Index) {
		t.Errorf("the message is %q", err)
	}
	for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%d"} {
		if out := fmt.Sprintf(verb, le); strings.ContainsAny(out, "\u00e9\u5bc6") || strings.Contains(out, "\U0001F9E8") {
			t.Errorf("%s writes %q", verb, out)
		}
	}
	for _, tc := range []struct {
		err  identifier.LimitError
		want string
	}{
		{identifier.LimitError{Limit: identifier.LimitInputLength, Bound: 8192, Index: 5}, "identifier: the text is longer than 8192 code points, at byte 5"},
		{identifier.LimitError{Limit: identifier.LimitInputLength, Bound: -1, Index: 5}, "identifier: the text is longer than the input ceiling, at byte 5"},
		{identifier.LimitError{Limit: identifier.LimitInputLength, Bound: -1, Index: -1}, "identifier: the text is longer than the input ceiling"},
		{identifier.LimitError{Limit: "FUTURE", Bound: 1, Index: -1}, "identifier: past the limit FUTURE"},
	} {
		if got := tc.err.Error(); got != tc.want {
			t.Errorf("the message is %q, want %q", got, tc.want)
		}
	}
}

// No refusal holds a character or a byte of the text, written or escaped, by any verb: each path
// refuses at a character beyond ASCII, at bytes that are no UTF-8, or for a length.
func TestNoRefusalHoldsACharacterOfTheTextWrittenOrEscaped(t *testing.T) {
	secret := "\u00e9\u5bc6\U0001F9E8"
	parsers := map[string]identifier.Options{
		"default": {},
		"least":   {MinLength: new(int64(60)), MaxLength: new(int64(80))},
		"most":    {MaxLength: new(int64(4))},
	}
	texts := []string{
		"1" + secret, "a" + secret, "a" + secret + "-", "e\u0301" + secret + "-", "\u00e9",
		strings.Repeat(secret, 30), "a\xe2\x82", "a\xf0\x9f\x98x", "\xc3(", "a\xff", "\xed\xa0\x80",
	}
	var errs []error
	for _, form := range []identifier.Normalization{identifier.NFC, identifier.NFKC, identifier.NoNormalization} {
		profile := profileOf(t, identifier.ProfileOptions{Normalization: form, Medial: "-"})
		for _, options := range parsers {
			options.Profile = profile
			p, err := identifier.NewFormat(options)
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

// A text with more than 30 marks in a row is refused as a limit at the run's first mark, under
// every form and profile, counted in the text as it is given: the 31st mark refuses and the 30th
// does not, a default ignorable that is no mark neither counts nor ends a run, and U+FF9E and
// U+FF9F count.
func TestMarksInARowAreALimit(t *testing.T) {
	mark := func(n int) string { return strings.Repeat("\u0301", n) }
	for _, tc := range []struct {
		name  string
		text  string
		index int // The byte of the run's first mark, or -1 where the text reads.
	}{
		{"30 marks", "q" + mark(30), -1},
		{"31 marks", "q" + mark(31), 1},
		{"31 marks at the start", mark(31), 0},
		{"31 marks after a two-byte letter", "\u00e9" + mark(31), 2},
		{"two runs of 30 and a letter", "q" + mark(30) + "r" + mark(30), -1},
		{"a second run of 31", "q" + mark(30) + "r" + mark(31), 1 + 60 + 1},
		{"a soft hyphen between runs of 15 and 16", "q" + mark(15) + "\u00ad" + mark(16), 1},
		{"a joiner and a tag between", "q" + mark(15) + "\u200d\U000E0041" + mark(16), 1},
		{"U+034F, a default ignorable that is a mark, counts", "q" + strings.Repeat("\u0316\u034f", 16), 1},
		{"U+FE0F, a variation selector that is a mark, counts", "q" + mark(30) + "\ufe0f", 1},
		{"U+FF9E and U+FF9F count", "\u30ab" + strings.Repeat("\uff9e\uff9f", 15) + "\uff9e", 3},
		{"30 of them do not", "\u30ab" + strings.Repeat("\uff9e\uff9f", 15), -1},
		{"a letter ends the run", "q" + mark(30) + "r" + mark(30), -1},
		{"a space ends the run", "q" + mark(30) + " " + mark(30), -1},
		{"U+FFFD ends the run", "q" + mark(30) + "\ufffd" + mark(30), -1},
		{"U+309B is no mark", "\u3099" + strings.Repeat("\u309b", 40), -1},
		{"an enclosing mark counts", "q" + strings.Repeat("\u20dd", 31), 1},
		{"a spacing mark counts", "q" + strings.Repeat("\u0903", 31), 1},
	} {
		for _, form := range []identifier.Normalization{identifier.NFC, identifier.NFD, identifier.NFKC, identifier.NFKD,
			identifier.NFKCCasefold, identifier.ASCIICasefold, identifier.NoNormalization} {
			profile := profileOf(t, identifier.ProfileOptions{Normalization: form, StartBase: identifier.NoBase,
				ContinueBase: identifier.NoBase, StartAdd: "q\u00e9\u30ab\u0301\u0903\u3099\u309b\ufffd \u20dd", Medial: "r"})
			p, err := identifier.NewFormat(identifier.Options{Profile: profile, MaxLength: new(int64(identifier.UpperMaxLength))})
			must(t, err)
			_, err = p.Parse(tc.text)
			var le *identifier.LimitError
			isLimit := errors.As(err, &le) && le.Limit == identifier.LimitMarksInARow
			if tc.index < 0 {
				if isLimit {
					t.Errorf("%s under %v: %v", tc.name, form, err)
				}
				continue
			}
			if !isLimit || le.Bound != 30 || le.Index != tc.index || p.Valid(tc.text) {
				t.Errorf("%s under %v: %v, want the limit MARKS_IN_A_ROW of 30 at %d", tc.name, form, err, tc.index)
			}
		}
	}
}

// The run is judged after the ceiling and a byte that is no UTF-8, wherever the run stands, and
// before the form, the value's length and the profile.
func TestMarksInARowAreJudgedInTheirPlaceInTheOrder(t *testing.T) {
	run := "q" + strings.Repeat("\u0301", 31)
	p, err := identifier.NewFormat(identifier.Options{Profile: profileOf(t, identifier.ProfileOptions{Normalization: identifier.NFKCCasefold}), MinLength: new(int64(100)), MaxLength: new(int64(100))})
	must(t, err)
	var le *identifier.LimitError
	var pe *identifier.SyntaxError
	// The ceiling first: a text of 8,193 code points that holds the run is refused for its length.
	if _, err := p.Parse(run + strings.Repeat("a", 8193-32)); !errors.As(err, &le) || le.Limit != identifier.LimitInputLength {
		t.Errorf("a run in a text over the ceiling: %v", err)
	}
	// A byte that is no UTF-8 before, in and after the run is refused for its place.
	for _, tc := range []struct {
		text  string
		index int
	}{
		{"\xff" + run, 0},
		{"q" + strings.Repeat("\u0301", 10) + "\xff" + strings.Repeat("\u0301", 30), 21},
		{run + "\xff", 1 + 62},
		{run + "a\xe2\x82", 1 + 62 + 1},
	} {
		if _, err := p.Parse(tc.text); !errors.As(err, &pe) || pe.Index != tc.index {
			t.Errorf("%.8q: %v, want a syntax error at %d", tc.text, err, tc.index)
		}
	}
	// The run before the form, the value's length and the profile.
	if _, err := p.Parse(run); !errors.As(err, &le) || le.Limit != identifier.LimitMarksInARow {
		t.Errorf("a run under a length of 100: %v", err)
	}
	if _, err := p.Parse("1" + strings.Repeat("\u0301", 31)); !errors.As(err, &le) || le.Limit != identifier.LimitMarksInARow {
		t.Errorf("a run after a digit: %v", err)
	}
	// A run that NFC would compose is refused all the same, and a text of runs of 30 is not.
	nfc := profileOf(t, identifier.ProfileOptions{})
	q, err := identifier.NewFormat(identifier.Options{Profile: nfc})
	must(t, err)
	if _, err := q.Parse("e" + strings.Repeat("\u0301", 31)); !errors.As(err, &le) || le.Index != 1 {
		t.Errorf("e and 31 acute accents: %v", err)
	}
	// 16 of U+0344, whose NFD holds 32 marks in a row, is read.
	if _, err := q.Parse("q" + strings.Repeat("\u0344", 16)); err != nil {
		t.Errorf("q and 16 of U+0344: %v", err)
	}
	// The index counts bytes, and the ceiling's 8,192 code points hold a run at their end.
	text := strings.Repeat("\u00e9", 8192-31) + strings.Repeat("\u0301", 31)
	if _, err := q.Parse(text); !errors.As(err, &le) || le.Limit != identifier.LimitMarksInARow || le.Index != 2*(8192-31) {
		t.Errorf("a run at the end of 8,192 code points: %v", err)
	}
}

// The message of a limit of marks says the figure and where, and none of the text.
func TestAMarksInARowErrorHoldsNothingOfTheText(t *testing.T) {
	p, err := identifier.NewFormat(identifier.Options{})
	must(t, err)
	_, err = p.Parse("\u00e9" + strings.Repeat("\u0301", 31))
	var le *identifier.LimitError
	if !errors.As(err, &le) || *le != (identifier.LimitError{Limit: identifier.LimitMarksInARow, Bound: 30, Index: 2}) {
		t.Fatalf("%#v, %v", le, err)
	}
	if err.Error() != "identifier: the text has more than 30 marks in a row, at byte 2" {
		t.Errorf("the message is %q", err)
	}
	for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%d"} {
		if out := fmt.Sprintf(verb, le); strings.ContainsAny(out, "\u00e9\u0301") {
			t.Errorf("%s writes %q", verb, out)
		}
	}
	for _, tc := range []struct {
		err  identifier.LimitError
		want string
	}{
		{identifier.LimitError{Limit: identifier.LimitMarksInARow, Bound: 30, Index: 5}, "identifier: the text has more than 30 marks in a row, at byte 5"},
		{identifier.LimitError{Limit: identifier.LimitMarksInARow, Bound: -1, Index: 5}, "identifier: the text has more marks in a row than the limit, at byte 5"},
		{identifier.LimitError{Limit: identifier.LimitMarksInARow, Bound: -1, Index: -1}, "identifier: the text has more marks in a row than the limit"},
	} {
		if got := tc.err.Error(); got != tc.want {
			t.Errorf("the message is %q, want %q", got, tc.want)
		}
	}
	// Valid asks for no index and allocates nothing for the run.
	text := "q" + strings.Repeat("\u0301", 31)
	if n := testing.AllocsPerRun(20, func() { _ = p.Valid(text) }); n != 0 {
		t.Errorf("Valid of a run allocates %v", n)
	}
}

// Two runs of marks split by ASCII letters are two runs, whatever the split: the letters are passed
// by eight, by sixteen, and one at a time, and each ends a run.
func TestARunIsEndedByAsciiOfEveryLength(t *testing.T) {
	mark := func(n int) string { return strings.Repeat("\u0301", n) }
	p, err := identifier.NewFormat(identifier.Options{Profile: profileOf(t, identifier.ProfileOptions{Normalization: identifier.NoNormalization}), MaxLength: new(int64(identifier.UpperMaxLength))})
	must(t, err)
	for _, runs := range [][2]int{{15, 16}, {16, 16}, {20, 20}, {30, 30}} {
		for _, letters := range []int{1, 7, 8, 9, 15, 16, 17, 24} {
			text := "x" + mark(runs[0]) + strings.Repeat("a", letters) + mark(runs[1])
			if _, err := p.Parse(text); err != nil {
				t.Errorf("runs of %d and %d split by %d letters: %v", runs[0], runs[1], letters, err)
			}
		}
	}
	// Two runs with no letter between them are one, and refused.
	var le *identifier.LimitError
	if _, err := p.Parse("x" + mark(15) + mark(16)); !errors.As(err, &le) || le.Index != 1 {
		t.Errorf("one run of 31: %v", err)
	}
}

// A refusal for a run is judged before the form: Valid of such a text allocates nothing under each
// form that changes the text, though the form would allocate a value.
func TestARunIsJudgedBeforeEveryForm(t *testing.T) {
	for _, tc := range []struct {
		form identifier.Normalization
		text string
	}{
		{identifier.NFC, "e" + strings.Repeat("\u0301", 31)},
		{identifier.NFD, "\u00e9" + strings.Repeat("\u0301", 31)},
		{identifier.NFKC, "\ufdfa" + strings.Repeat("\u0301", 31)},
		{identifier.NFKD, "\ufdfa" + strings.Repeat("\u0301", 31)},
		{identifier.NFKCCasefold, "Q" + strings.Repeat("\u0301", 31)},
		{identifier.ASCIICasefold, "Q" + strings.Repeat("\u0301", 31)},
	} {
		if identifier.NoNormalization != tc.form && tc.form.Apply(tc.text) == tc.text {
			t.Fatalf("%v does not change %q", tc.form, tc.text)
		}
		p, err := identifier.NewFormat(identifier.Options{Profile: profileOf(t, identifier.ProfileOptions{Normalization: tc.form})})
		must(t, err)
		if n := testing.AllocsPerRun(20, func() { _ = p.Valid(tc.text) }); n != 0 {
			t.Errorf("%v: Valid of a run allocates %v", tc.form, n)
		}
	}
}

// The count of marks is of the text as written, so a text of 30 is read, and its value, which NFKC
// lengthens to 57 marks in a row, is refused when it is read again.
func TestAValueWhoseFormLengthenedARunIsRefusedWhenReadAgain(t *testing.T) {
	profile := profileOf(t, identifier.ProfileOptions{Normalization: identifier.NFKC, StartAdd: "\u3099"})
	p, err := identifier.NewFormat(identifier.Options{Profile: profile, MaxLength: new(int64(identifier.UpperMaxLength))})
	must(t, err)
	text := "\uff9e\uff9f\u034e" + strings.Repeat("\u0344", 27)
	value, err := p.Parse(text)
	if err != nil || value != profile.Normalization().Apply(text) {
		t.Fatalf("the text of 30 marks: %q, %v", value, err)
	}
	var le *identifier.LimitError
	if _, err := p.Parse(value); !errors.As(err, &le) || le.Limit != identifier.LimitMarksInARow || le.Index != 0 {
		t.Errorf("the value of %d code points read again: %v", len([]rune(value)), err)
	}
}

// The library's own refusal of a length holds the value's length in code points beside the bound,
// whatever its UTF-8 or the place of the range: a character beyond U+FFFF is one code point, of
// four bytes. A read of the text, of a range of a larger one and of octets, and the write, count
// alike, and the count is of the value the form made. The check and the quiet read make no error.
func TestALengthRefusalCountsCodePoints(t *testing.T) {
	math := "\U0001D400" // MATHEMATICAL BOLD CAPITAL A, an XID_Start of four bytes.
	short, err := identifier.NewFormat(identifier.Options{MinLength: new(int64(4)), MaxLength: new(int64(6))})
	if err != nil {
		t.Fatal(err)
	}
	fold, err := identifier.NewProfile(identifier.ProfileOptions{Normalization: identifier.NFKCCasefold})
	if err != nil {
		t.Fatal(err)
	}
	folding, err := identifier.NewFormat(identifier.Options{Profile: fold, MaxLength: new(int64(2))})
	if err != nil {
		t.Fatal(err)
	}
	compat, err := identifier.NewFormat(identifier.Options{
		Profile: profileOf(t, identifier.ProfileOptions{Normalization: identifier.NFKC}), MaxLength: new(int64(17))})
	if err != nil {
		t.Fatal(err)
	}
	const pad = "\u00e9 "
	for _, tc := range []struct {
		f    *identifier.Format
		text string
		want identifier.ConstraintError
	}{
		{short, strings.Repeat(math, 3), identifier.ConstraintError{Constraint: identifier.MinLength, Count: 3, Bound: 4}},
		{short, strings.Repeat(math, 7), identifier.ConstraintError{Constraint: identifier.MaxLength, Count: 7, Bound: 6}},
		{short, "a" + strings.Repeat(math, 9) + "\U0001F600", identifier.ConstraintError{Constraint: identifier.MaxLength,
			Count: 11, Bound: 6}},
		// U+1D400 folds to "a" under NFKC_CASEFOLD, U+00AD to nothing: the count is the value's.
		{folding, math + "\u00ad" + math + "\U0001D401",
			identifier.ConstraintError{Constraint: identifier.MaxLength, Count: 3, Bound: 2}},
		{identifier.Standard, strings.Repeat(math, 257), identifier.ConstraintError{Constraint: identifier.MaxLength,
			Count: 257, Bound: 256}},
		// U+FDFA is one code point of three bytes, and NFKC makes 18 of it: the hub's case
		// choice-lengths.the-value-grown.4.
		{compat, "\ufdfa", identifier.ConstraintError{Constraint: identifier.MaxLength, Count: 18, Bound: 17}},
	} {
		whole := pad + tc.text + pad
		octets := []byte(whole)
		from, to := len(pad), len(pad)+len(tc.text)
		for by, read := range map[string]func() error{
			"Parse":       func() error { _, err := tc.f.Parse(tc.text); return err },
			"ParseRange":  func() error { _, err := tc.f.ParseRange(whole, from, to); return err },
			"ParseBytes":  func() error { _, err := tc.f.ParseBytes(octets, from, to); return err },
			"ParseString": func() error { _, err := tc.f.ParseStringRange(whole, from, to); return err },
			"ParseValue": func() error {
				_, err := identifier.ParseValueBytes(tc.f, octets, from, to, func(string, int, int, string) int { return 0 })
				return err
			},
			"Append": func() error {
				dst, err := tc.f.Append([]byte("x"), tc.text)
				if string(dst) != "x" {
					t.Errorf("Append of a text refused wrote %q", dst)
				}
				return err
			},
		} {
			var ce *identifier.ConstraintError
			if err := read(); !errors.As(err, &ce) || *ce != tc.want {
				t.Errorf("%s of %d bytes: %v, want %+v", by, len(tc.text), err, tc.want)
			}
		}
		if tc.f.Valid(tc.text) || tc.f.ValidBytes(octets, from, to) {
			t.Errorf("a text of %d bytes is valid", len(tc.text))
		}
		if _, ok := tc.f.TryParseRange(whole, from, to); ok {
			t.Errorf("TryParseRange of %d bytes reads", len(tc.text))
		}
	}
}

// A script is found by its long name, in any case of ASCII, and by nothing else: no short name,
// and no writing system of UTS #39 that no character has as its script.
func TestAScriptIsFoundByItsLongName(t *testing.T) {
	for name, want := range map[string]identifier.Script{"Latin": "Latin", "latin": "Latin",
		"OLD_ITALIC": "Old_Italic", "old_italic": "Old_Italic", "Han": "Han"} {
		if got, ok := identifier.ScriptNamed(name); !ok || got != want {
			t.Errorf("ScriptNamed(%q) = %q, %v, want %q", name, got, ok, want)
		}
	}
	for _, name := range []string{"Latn", "Jpan", "Kore", "Hanb", "", "Latin ", "Lat\u0131n"} {
		if got, ok := identifier.ScriptNamed(name); ok {
			t.Errorf("ScriptNamed(%q) = %q, want none", name, got)
		}
	}
}

// A text that names no value of a type is refused by its UnmarshalText as ErrText, and so is one
// longer than DefaultMaxLength.
func TestATextThatNamesNoValueIsErrText(t *testing.T) {
	var v identifier.Version
	var b identifier.Base
	for _, text := range []string{"16", "x", strings.Repeat("1", 300)} {
		if err := v.UnmarshalText([]byte(text)); err != identifier.ErrText {
			t.Errorf("a Version of %.10q: %v", text, err)
		}
	}
	if err := b.UnmarshalText([]byte("xid")); err != identifier.ErrText {
		t.Errorf("a Base of \"xid\": %v", err)
	}
	if err := v.UnmarshalText([]byte("16.0")); err != nil || v != identifier.V16_0 {
		t.Errorf("a Version of \"16.0\": %v, %v", v, err)
	}
}
