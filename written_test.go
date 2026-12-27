package identifier

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
	"unicode/utf8"
)

// Where the form changed a text, a refusal's index is into the text the caller wrote: the start of
// the character whose form holds the one refused, in each form. The index counts bytes. This file
// states each case's indexes in code points, which are the same character in every port, and
// turns them into bytes.

// byteOf is the byte where the n'th code point of text starts.
func byteOf(text string, n int) int {
	i := 0
	for ; n > 0; n-- {
		_, size := utf8.DecodeRuneInString(text[i:])
		i += size
	}
	return i
}

// refusedText is a text refused in a form, and what the refusal is of the whole text, in code
// points: the index into the text, and the index into the value.
type refusedText struct {
	form       Normalization
	text       string
	rule       Rule
	index      int
	value      string
	valueIndex int
}

var refusedTexts = []refusedText{
	// A decomposed sequence composes, and a run that composes is refused at its start.
	{NFC, "e\u0301!", RuleNotIdentifierCharacter, 2, "\u00E9!", 1},
	{NFC, "a=\u0338", RuleNotIdentifierCharacter, 1, "a\u2260", 1},
	{NFC, "\U00020000e\u0301!", RuleNotIdentifierCharacter, 3, "\U00020000\u00E9!", 2},
	// The form of the prefix to U+0304 is longer than the form of the run, U+1E38.
	{NFC, "L\u0304\u0323!", RuleNotIdentifierCharacter, 3, "\u1E38!", 1},
	{NFD, "\u00E9!", RuleNotIdentifierCharacter, 1, "e\u0301!", 2},
	{NFD, "a\u2260", RuleNotIdentifierCharacter, 1, "a=\u0338", 1},
	{NFD, "\U00020000\u00E9!", RuleNotIdentifierCharacter, 2, "\U00020000e\u0301!", 3},
	// U+FDFA is 18 code points in a compatibility form, the fourth of them a space.
	{NFKC, "a\uFDFA!", RuleNotIdentifierCharacter, 1, "a" + NFKC.Apply("\uFDFA") + "!", 4},
	{NFKC, "\uFB01!", RuleNotIdentifierCharacter, 1, "fi!", 2},
	{NFKC, "\U0001D400!", RuleNotIdentifierCharacter, 1, "A!", 1},
	{NFKD, "a\uFDFA!", RuleNotIdentifierCharacter, 1, "a" + NFKD.Apply("\uFDFA") + "!", 4},
	{NFKD, "\u00E9!", RuleNotIdentifierCharacter, 1, "e\u0301!", 2},
	{NFKD, "\U0001D400!", RuleNotIdentifierCharacter, 1, "A!", 1},
	// A default ignorable that the form deletes is passed over, to the character after it.
	{NFKCCasefold, "a\u00AD!", RuleNotIdentifierCharacter, 2, "a!", 1},
	{NFKCCasefold, "a\u00AD\u00AD!", RuleNotIdentifierCharacter, 3, "a!", 1},
	{NFKCCasefold, "\u0130!", RuleNotIdentifierCharacter, 1, "i\u0307!", 2},
	{NFKCCasefold, "\u00DF!", RuleNotIdentifierCharacter, 1, "ss!", 2},
	{NFKCCasefold, "\U0001D400!", RuleNotIdentifierCharacter, 1, "a!", 1},
	{NFKCCasefold, "\uFDFA", RuleNotIdentifierCharacter, 0, NFKCCasefold.Apply("\uFDFA"), 3},
	{NFKCCasefold, "1\u00AD", RuleNotStartCharacter, 0, "1", 0},
	{ASCIICasefold, "AB!", RuleNotIdentifierCharacter, 2, "ab!", 2},
	{ASCIICasefold, "A\U0001D400!", RuleNotIdentifierCharacter, 2, "a\U0001D400!", 2},
	// A text that the form empties has no character refused, and is refused at its start.
	{NFKCCasefold, "\u00AD\u00AD", RuleEmpty, 0, "", 0},
}

func parserOf(t testing.TB, o ProfileOptions, max int64) *Format {
	t.Helper()
	profile, err := NewProfile(o)
	if err != nil {
		t.Fatal(err)
	}
	var greatest *int64 // 0 is the default.
	if max > 0 {
		greatest = new(max)
	}
	parser, err := NewFormat(Options{Profile: profile, MaxLength: greatest})
	if err != nil {
		t.Fatal(err)
	}
	return parser
}

// violationOf is the profile's violation of a text, which the caller knows there is.
func violationOf(p Profile, text string) Violation {
	v, bad := p.Violation(text)
	if !bad {
		panic("no violation of " + text)
	}
	return v
}

func syntaxOf(t testing.TB, parser *Format, text string) *SyntaxError {
	t.Helper()
	_, err := parser.Parse(text)
	var se *SyntaxError
	if !errors.As(err, &se) {
		t.Fatalf("Parse(%+q) = %v, want a *SyntaxError", text, err)
	}
	return se
}

func TestARefusalInTheFormIsAtTheCharacterWrittenThatItCameFrom(t *testing.T) {
	forms := map[Normalization]bool{}
	for _, r := range refusedTexts {
		parser := parserOf(t, ProfileOptions{Normalization: r.form}, 0)
		value := r.form.Apply(r.text)
		if value != r.value {
			t.Fatalf("%v of %+q is %+q, want %+q", r.form, r.text, value, r.value)
		}
		se := syntaxOf(t, parser, r.text)
		if se.Rule != r.rule || se.Index != byteOf(r.text, r.index) {
			t.Errorf("%v of %+q: %v at byte %d, want %v at byte %d", r.form, r.text, se.Rule, se.Index, r.rule, byteOf(r.text, r.index))
		}
		if parser.Valid(r.text) {
			t.Errorf("%v of %+q is valid", r.form, r.text)
		}
		// The refusal without a format: the profile's own violation of the value, which is what
		// the index is found from.
		if r.rule != RuleEmpty {
			v := violationOf(parser.Profile(), value)
			if v.Rule != r.rule || v.Index != byteOf(value, r.valueIndex) {
				t.Errorf("%v of %+q: the value is refused as %v, want %v at byte %d", r.form, r.text, v, r.rule, byteOf(value, r.valueIndex))
			}
			if got := comesBack(r.form, r.text, se.Index, v.Index); len(got) != 0 {
				t.Errorf("%v of %+q: %v", r.form, r.text, got)
			}
		}
		forms[r.form] = true
	}
	if len(forms) != 6 {
		t.Errorf("%d forms are held, want every form but NONE: %v", len(forms), forms)
	}
}

// The longest value a format reads, refused at its last character, which a scan of every prefix
// puts in the form 2,048 times. Every form changes the text: each composes A and U+030A,
// decomposes U+00C5 or folds A; the forms that decompose are given U+00C5 alone, which each makes
// two.
func TestTheLongestValueIsRefusedAtItsLastCharacter(t *testing.T) {
	for _, form := range []Normalization{NFC, NFD, NFKC, NFKD, NFKCCasefold, ASCIICasefold} {
		parser := parserOf(t, ProfileOptions{Normalization: form}, UpperMaxLength)
		text := strings.Repeat("A\u030A\u00C5", 682) + "a!"
		if form == NFD || form == NFKD {
			text = strings.Repeat("\u00C5", 1023) + "a!"
		}
		se := syntaxOf(t, parser, text)
		if se.Rule != RuleNotIdentifierCharacter || se.Index != len(text)-1 {
			t.Errorf("%v: %v at byte %d of %d", form, se.Rule, se.Index, len(text))
		}
		value := form.Apply(text)
		if value == text {
			t.Errorf("%v does not change the text", form)
		}
		if v := violationOf(parser.Profile(), value); v.Index != len(value)-1 {
			t.Errorf("%v: the value is refused at byte %d of %d", form, v.Index, len(value))
		}
	}
}

// A run that the form reorders or composes as one is answered by its start, the longest a format
// puts in a form, of 30 marks, included. U+0338 is reordered before every U+0301 and composes =
// into U+2260; and a profile that excludes U+0301 refuses the first of them once U+0323, of a lower
// class, is reordered before them all.
func TestALongRunTheFormMakesAsOneIsAnsweredByItsStart(t *testing.T) {
	composed := "a=" + strings.Repeat("\u0301", 29) + "\u0338"
	if got := syntaxOf(t, parserOf(t, ProfileOptions{}, UpperMaxLength), composed); got.Rule != RuleNotIdentifierCharacter || got.Index != 1 {
		t.Errorf("%v at byte %d, want NOT_IDENTIFIER_CHARACTER at 1", got.Rule, got.Index)
	}
	reordered := "q" + strings.Repeat("\u0301", 15) + strings.Repeat("\u0323", 15)
	noAcute := parserOf(t, ProfileOptions{Exclude: "\u0301"}, UpperMaxLength)
	if got := syntaxOf(t, noAcute, reordered); got.Rule != RuleNotIdentifierCharacter || got.Index != 1 {
		t.Errorf("%v at byte %d, want NOT_IDENTIFIER_CHARACTER at 1", got.Rule, got.Index)
	}
	value := NFC.Apply(reordered)
	if want := "q" + strings.Repeat("\u0323", 15) + strings.Repeat("\u0301", 15); value != want {
		t.Errorf("the value is %+q", value)
	}
	if v := violationOf(noAcute.Profile(), value); v.Index != 1+15*2 {
		t.Errorf("the value is refused at byte %d, want %d", v.Index, 1+15*2)
	}
}

// The form of a longer prefix can be shorter, so the length of a prefix's form is no key to bisect
// on alone: in NFC, U+0323 and U+0328 are reordered before U+0304, O composes with each in turn,
// and the form of three characters is shorter than the form of two.
func TestTheFormOfALongerPrefixCanBeShorter(t *testing.T) {
	two, three, four := NFC.Apply("O\u0304"), NFC.Apply("O\u0304\u0323"), NFC.Apply("O\u0304\u0323\u0328")
	if two != "\u014C" || four != "\u01EC\u0323" || len(four) >= len(three) {
		t.Errorf("%+q %+q %+q", two, three, four)
	}
}

// comesBack is what is wrong with index as the index into text of the character written that form
// makes the value's at valueIndex: it starts a character, the form of the text before it is the
// value's up to no further than valueIndex, and the form of the text to the end of the run it
// starts, which is the character unless the form composes or reorders it with what follows, is the
// value's past valueIndex.
func comesBack(form Normalization, text string, index, valueIndex int) []string {
	value := form.Apply(text)
	if index < 0 || index >= len(text) || !utf8.RuneStart(text[index]) {
		return []string{fmt.Sprintf("%d starts no character", index)}
	}
	var wrong []string
	before := form.Apply(text[:index])
	if !strings.HasPrefix(value, before) || len(before) > valueIndex {
		wrong = append(wrong, fmt.Sprintf("the form of the text before %d is %+q, not the value's to %d", index, before, valueIndex))
	}
	end := index
	var through string
	for {
		_, size := utf8.DecodeRuneInString(text[end:])
		end += size
		through = form.Apply(text[:end])
		if strings.HasPrefix(value, through) {
			break
		}
	}
	if len(through) <= valueIndex {
		wrong = append(wrong, fmt.Sprintf("the character at %d makes no more of the value than to %d, not past %d", index, len(through), valueIndex))
	}
	return wrong
}

var allForms = []Normalization{NFC, NFD, NFKC, NFKD, NFKCCasefold, ASCIICasefold, NoNormalization}

// The characters that the forms move, compose, expand, fold or delete, and that the profiles
// refuse: combining marks of several classes, Hangul jamo, compatibility characters, default
// ignorables, characters that fold, supplementary characters, and letters that the marks compose
// with.
var pool = []rune{
	0x0300, 0x0301, 0x0302, 0x0304, 0x0306, 0x0307, 0x0308, 0x030A, 0x0313, 0x0323, 0x0327, 0x0328, 0x0338,
	0x0342, 0x0345, 0x05B0, 0x0F71, 0x0F72, 0x0F80, 0x0B3E, 0x0B47, 0x0CC6, 0x0CD5, 0x1100, 0x1161, 0x11A8,
	0xAC00, 0x1112, 0x1175, 0xFDFA, 0x3316, 0xFB01, 0x2460, 0xFF21, 0x00BD, 0x2126, 0x212B, 0x1E9B, 0x00AD,
	0x200B, 0x200C, 0x200D, 0x034F, 0xFE0F, 0x2060, 0x03A3, 0x03C3, 0x03C2, 0x00DF, 0x0130, 0x1E9E, 0x212A,
	0x01C4, 0x1D400, 0x20000, 0x11099, 0x110BA, 0x1F600, 0x10400, 0x1D15E, 'A', 'Z', 'a', 'e', 'L', 'l', 'R',
	'r', 'q', 'o', 'u', 0x03B1, 0x03C9, 0x03B9, 0x00C5, 0x00E9, 'O',
}

// Characters that each profile refuses wherever they stand.
var refusedAnywhere = []rune{'!', ' ', '-', '$', '=', 0x2260, 0x00A0}

// Of pool, characters that an identifier in NFC may hold after its first, so that a refusal comes
// late.
var admitted = []rune{
	0x0300, 0x0301, 0x0302, 0x0304, 0x0306, 0x0307, 0x0308, 0x030A, 0x0313, 0x0323, 0x0327, 0x0328, 0x0338,
	0x0342, 0x0345, 0x05B0, 0x0F71, 0x0F72, 0x0F80, 0x0B3E, 0x0B47, 0x0CC6, 0x0CD5, 0x1100, 0x1161, 0x11A8,
	0xAC00, 0x1112, 0x1175, 0x03A3, 0x03C3, 0x03C2, 0x00DF, 0x0130, 0x1E9E, 0x212A, 0x01C4, 0x1D400, 0x20000,
	0x11099, 0x110BA, 0x10400, 'A', 'Z', 'a', 'e', 'L', 'l', 'R', 'r', 'q', 'o', 'u', 0x03B1, 0x03C9, 0x03B9,
	0x00C5, 0x00E9, 'O',
}

// randomText is a text of up to 300 code points: half of them from pool, with digits and refused
// characters among a few, and half a letter and characters from admitted, with one refused
// character in its last quarter.
func randomText(r *rand.Rand) string {
	length := 1 + r.IntN(map[bool]int{true: 20, false: 300}[r.IntN(2) == 0])
	var text strings.Builder
	if r.IntN(2) == 0 {
		for i := 0; i < length; i++ {
			switch dice := r.IntN(40); dice {
			case 0:
				text.WriteRune(refusedAnywhere[r.IntN(len(refusedAnywhere))])
			case 1:
				text.WriteRune('0' + rune(r.IntN(10)))
			default:
				text.WriteRune(pool[r.IntN(len(pool))])
			}
		}
		return text.String()
	}
	refused := length - 1 - r.IntN(length/4+1)
	text.WriteByte('a')
	for i := 1; i < length; i++ {
		if i == refused {
			text.WriteRune(refusedAnywhere[r.IntN(len(refusedAnywhere))])
		} else {
			text.WriteRune(admitted[r.IntN(len(admitted))])
		}
	}
	return text.String()
}

func newRandom() *rand.Rand { return rand.New(rand.NewPCG(0x1DE471F1E5, 0x5EED)) }

func boundaries(text string) []int {
	at := []int{0}
	for i := 0; i < len(text); {
		_, size := utf8.DecodeRuneInString(text[i:])
		i += size
		at = append(at, i)
	}
	return at
}

// What the bisection of writtenIndex assumes of the forms, over random texts in every form.
func TestTheFormsOfPrefixesAreWhatTheBisectionAssumes(t *testing.T) {
	r := newRandom()
	prefixes, mostShrunk := 0, 0
	for round := 0; round < 400; round++ {
		text := randomText(r)
		if round == 0 {
			// The one text that shrinks: a prefix's form is a byte longer than a later one's.
			text = "O\u0304\u0323\u0328!"
		}
		for _, form := range allForms {
			value := form.Apply(text)
			at := boundaries(text)
			prefix := make([]string, len(at))
			for k := range at {
				prefix[k] = form.Apply(text[:at[k]])
			}
			lastValue := ""
			for k := range prefix {
				if !strings.HasPrefix(prefix[k], lastValue) {
					t.Fatalf("%v of %+q: the form of the first %d code points does not begin with %+q", form, text, k, lastValue)
				}
				if strings.HasPrefix(value, prefix[k]) {
					lastValue = prefix[k]
				}
			}
			shortestLater := int(^uint(0) >> 1)
			for k := len(prefix) - 1; k >= 0; k-- {
				if shortestLater != int(^uint(0)>>1) {
					mostShrunk = max(mostShrunk, len(prefix[k])-shortestLater)
				}
				if strings.HasPrefix(value, prefix[k]) {
					shortestLater = min(shortestLater, len(prefix[k]))
				}
			}
			prefixes += len(prefix)
		}
	}
	t.Logf("%d prefixes, the most that one shrinks is %d bytes", prefixes, mostShrunk)
	if mostShrunk < 1 {
		t.Errorf("no prefix's form shrinks, and the text that shrinks is in the round")
	}
	if mostShrunk > shrink {
		t.Errorf("a prefix's form shrinks by %d bytes, and shrink is %d", mostShrunk, shrink)
	}
	if prefixes < 150_000 {
		t.Errorf("%d prefixes, want 150,000", prefixes)
	}
}

// scanOfEveryPrefix is the index that the bisection of writtenIndex must answer: the last boundary
// whose prefix's form is the value's and no longer than valueIndex, scanned prefix by prefix up to
// the first whose form is the value's and longer.
func scanOfEveryPrefix(form Normalization, text, value string, valueIndex int) int {
	start := 0
	for i := 0; i < len(text); {
		_, size := utf8.DecodeRuneInString(text[i:])
		i += size
		prefix := form.Apply(text[:i])
		if strings.HasPrefix(value, prefix) {
			if len(prefix) > valueIndex {
				return start
			}
			start = i
		}
	}
	return start
}

// Random texts, in every form and three profiles, are refused where the scan of every prefix
// refuses them, at a character that the value comes back to.
func TestARandomTextIsRefusedWhereTheScanOfEveryPrefixRefusesIt(t *testing.T) {
	profiles := []ProfileOptions{{}, {Exclude: "\u0301\u0338"}, {StartBase: ASCII, ContinueBase: ASCII}}
	r := newRandom()
	refused, changed, read, late := 0, 0, 0, 0
	for round := 0; round < 1000; round++ {
		text := randomText(r)
		for _, form := range allForms {
			for _, options := range profiles {
				options.Normalization = form
				parser := parserOf(t, options, UpperMaxLength)
				value := form.Apply(text)
				_, err := parser.Parse(text)
				if err == nil {
					read++
					continue
				}
				var se *SyntaxError
				if !errors.As(err, &se) {
					t.Fatalf("%v of %+q is refused as %v", form, text, err)
				}
				refused++
				if se.Rule == RuleEmpty {
					if se.Index != 0 {
						t.Fatalf("%v of %+q: EMPTY at %d", form, text, se.Index)
					}
					continue
				}
				if value != text {
					changed++
				}
				if se.Index >= 50 {
					late++
				}
				valueIndex := se.Index
				if value != text {
					v := violationOf(parser.Profile(), value)
					if v.Rule != se.Rule {
						t.Fatalf("%v of %+q: the value is refused as %v, the text as %v", form, text, v.Rule, se.Rule)
					}
					valueIndex = v.Index
				}
				if want := scanOfEveryPrefix(form, text, value, valueIndex); se.Index != want {
					t.Fatalf("%v of %+q: the index is %d, and the scan of every prefix says %d", form, text, se.Index, want)
				}
				if wrong := comesBack(form, text, se.Index, valueIndex); len(wrong) != 0 {
					t.Fatalf("%v of %+q: %v", form, text, wrong)
				}
			}
		}
	}
	t.Logf("%d read, %d refused, %d of them changed by the form, %d at byte 50 or later", read, refused, changed, late)
	if read <= 500 || refused <= 15_000 || changed <= 10_000 || late <= 1_000 {
		t.Errorf("%d read, %d refused, %d changed by the form, %d at byte 50 or later", read, refused, changed, late)
	}
}

// A text of 8,192 code points refused under NFKC_CASEFOLD, with a value of 2,048 at most, puts
// O(log n) prefixes in the form, and not one for each code point.
func TestALongTextIsRefusedWithLogarithmicallyManyPrefixesInTheForm(t *testing.T) {
	text := strings.Repeat("a", 2000) + strings.Repeat("\u00AD", 6191) + "!"
	if n := utf8.RuneCountInString(text); n != inputCeiling {
		t.Fatalf("%d code points", n)
	}
	parser := parserOf(t, ProfileOptions{Normalization: NFKCCasefold}, UpperMaxLength)
	se := syntaxOf(t, parser, text)
	if se.Index != len(text)-1 {
		t.Errorf("refused at byte %d of %d", se.Index, len(text))
	}
	value := NFKCCasefold.Apply(text)
	w := newWritten(text, NFKCCasefold, value)
	if got := w.last(violationOf(parser.Profile(), value).Index); got != se.Index {
		t.Errorf("the bisection answers %d, the parser %d", got, se.Index)
	}
	t.Logf("%d prefixes put in the form for %d code points", w.normalized, inputCeiling)
	if w.normalized > 4*14 {
		t.Errorf("%d prefixes put in the form for 8,192 code points", w.normalized)
	}
}

// A refusal of a text that the form changed holds nothing of it, in a field, a message, or any
// printed or encoded form.
func TestARefusalOfAChangedTextHoldsNothingOfIt(t *testing.T) {
	const secret = "\u00C5\u2126\U0001D419jkwq"
	parser := parserOf(t, ProfileOptions{Normalization: NFKCCasefold}, 0)
	se := syntaxOf(t, parser, "a"+secret+"!")
	var shown []string
	for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%d"} {
		shown = append(shown, fmt.Sprintf(verb, se), fmt.Sprintf(verb, *se))
	}
	encoded, err := json.Marshal(se)
	if err != nil {
		t.Fatal(err)
	}
	shown = append(shown, se.Error(), string(encoded))
	value := NFKCCasefold.Apply("a" + secret + "!")
	for _, s := range shown {
		for _, r := range secret + value[1:len(value)-1] {
			if strings.ContainsRune(s, r) {
				t.Errorf("%q holds %q", s, r)
			}
		}
	}
	if string(encoded) != fmt.Sprintf(`{"Rule":%q,"Index":%d}`, se.Rule.String(), se.Index) {
		t.Errorf("json.Marshal = %s", encoded)
	}
}
