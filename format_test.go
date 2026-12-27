package identifier_test

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"reflect"
	"strings"
	"sync"
	"testing"

	identifier "ltr8.io/unicode-identifier"
)

// handed records what a caller's refusal is handed, and answers an error of its own.
type handed struct {
	calls []string
}

var errOwn = errors.New("the caller's own")

func (h *handed) Syntax(text string, from, to int, f *identifier.Format, r identifier.Rule, i int, value string,
	valueIndex int) error {
	h.calls = append(h.calls, fmt.Sprintf("read Syntax %+q %d %d %d %s %d %+q %d", text, from, to, f.MaxLength(), r, i,
		value, valueIndex))
	return errOwn
}

func (h *handed) Length(text string, from, to int, f *identifier.Format, c identifier.Constraint,
	count, bound int64) error {
	h.calls = append(h.calls, fmt.Sprintf("read Length %+q %d %d %d %s %d %d", text, from, to, f.MaxLength(), c, count,
		bound))
	return errOwn
}

func (h *handed) Limit(text string, from, to int, f *identifier.Format, l identifier.Limit, bound int64,
	index int) error {
	h.calls = append(h.calls, fmt.Sprintf("read Limit %d %d %d %d %s %d %d", len(text), from, to, f.MaxLength(), l, bound,
		index))
	return errOwn
}

// writes records what a caller's write refusal is handed.
type writes struct{ h *handed }

func (w writes) Syntax(text string, f *identifier.Format, r identifier.Rule, i int, value string, valueIndex int) error {
	w.h.calls = append(w.h.calls, fmt.Sprintf("write Syntax %+q %d %s %d %+q %d", text, f.MaxLength(), r, i, value,
		valueIndex))
	return errOwn
}

func (w writes) Length(f *identifier.Format, c identifier.Constraint, count, bound int64) error {
	w.h.calls = append(w.h.calls, fmt.Sprintf("write Length %d %s %d %d", f.MaxLength(), c, count, bound))
	return errOwn
}

func (w writes) Limit(text string, f *identifier.Format, l identifier.Limit, bound int64, index int) error {
	w.h.calls = append(w.h.calls, fmt.Sprintf("write Limit %d %d %s %d %d", len(text), f.MaxLength(), l, bound, index))
	return errOwn
}

func recording(t *testing.T, o identifier.Options) (*identifier.Format, *handed) {
	t.Helper()
	h := &handed{}
	o.ReadRefusal, o.WriteRefusal = h, writes{h}
	f, err := identifier.NewFormat(o)
	if err != nil {
		t.Fatal(err)
	}
	return f, h
}

// A caller's refusal is handed what the interfaces say, and its error is what the read or the write
// returns, unwrapped: a read's the text given and its range, an index from the text's start, the
// value the form made where it changed the text and the index in it, the length's count and bound,
// and the limit's figure and place; a write's the caller's own text, and no text for a length.
func TestACallersRefusalIsHandedWhatItSays(t *testing.T) {
	plain, p := recording(t, identifier.Options{MinLength: new(int64(2)), MaxLength: new(int64(6))})
	fold := profileOf(t, identifier.ProfileOptions{Normalization: identifier.NFKCCasefold})
	folded, q := recording(t, identifier.Options{Profile: fold})
	marks := "a" + strings.Repeat("\u0301", 31)
	ceiling := strings.Repeat("a", 8193)
	for _, tc := range []struct {
		name string
		call func() error
		h    *handed
		want string
	}{
		{"Parse", func() error { _, err := plain.Parse("ab!"); return err }, p,
			`read Syntax "ab!" 0 3 6 NOT_IDENTIFIER_CHARACTER 2 "" -1`},
		{"ParseRange", func() error { _, err := plain.ParseRange("\u00e9ab!cd", 2, 5); return err }, p,
			`read Syntax "\u00e9ab!cd" 2 5 6 NOT_IDENTIFIER_CHARACTER 4 "" -1`},
		{"ParseBytes", func() error { _, err := plain.ParseBytes([]byte("\u00e9ab!cd"), 2, 5); return err }, p,
			`read Syntax "\u00e9ab!cd" 2 5 6 NOT_IDENTIFIER_CHARACTER 4 "" -1`},
		{"ParseRange of a range that starts with no character", func() error {
			_, err := plain.ParseRange("ab\xffcd", 2, 5)
			return err
		}, p, `read Syntax "ab\xffcd" 2 5 6 NOT_START_CHARACTER 2 "" -1`},
		{"Parse, the form changed the text", func() error { _, err := folded.Parse("A\u00ad!"); return err }, q,
			`read Syntax "A\u00ad!" 0 4 256 NOT_IDENTIFIER_CHARACTER 3 "a!" 1`},
		{"ParseRange, the form emptied it", func() error { _, err := folded.ParseRange("x\u00ad\u00ady", 1, 5); return err }, q,
			`read Syntax "x\u00ad\u00ady" 1 5 256 EMPTY 1 "" 0`},
		{"Parse of the empty text", func() error { _, err := folded.Parse(""); return err }, q,
			`read Syntax "" 0 0 256 EMPTY 0 "" -1`},
		{"ParseString, a length", func() error { _, err := plain.ParseString("abcdefg"); return err }, p,
			`read Length "abcdefg" 0 7 6 MAX_LENGTH 7 6`},
		{"ParseStringRange, a length", func() error { _, err := plain.ParseStringRange("ab\u00e9cd", 2, 4); return err }, p,
			`read Length "ab\u00e9cd" 2 4 6 MIN_LENGTH 1 2`},
		{"Parse, a run of marks", func() error { _, err := plain.ParseRange("bb"+marks, 2, 2+len(marks)); return err }, p,
			`read Limit 65 2 65 6 MARKS_IN_A_ROW 30 3`},
		{"ParseBytes, the ceiling", func() error { _, err := plain.ParseBytes([]byte("x"+ceiling), 1, 8194); return err }, p,
			`read Limit 8194 1 8194 6 INPUT_LENGTH 8192 8193`},
		{"ParseValue", func() error {
			_, err := identifier.ParseValue(folded, "A\u00ad!", func(string, int, int, string) int { return 0 })
			return err
		}, q, `read Syntax "A\u00ad!" 0 4 256 NOT_IDENTIFIER_CHARACTER 3 "a!" 1`},
		{"AppendString", func() error { _, err := plain.AppendString(nil, "a-b"); return err }, p,
			`write Syntax "a-b" 6 NOT_IDENTIFIER_CHARACTER 1 "" -1`},
		{"AppendString, the form changed the text", func() error { _, err := folded.AppendString(nil, "A\u00ad!"); return err }, q,
			`write Syntax "A\u00ad!" 256 NOT_IDENTIFIER_CHARACTER 3 "a!" 1`},
		{"AppendString, a length", func() error { _, err := plain.AppendString(nil, "abcdefgh"); return err }, p,
			`write Length 6 MAX_LENGTH 8 6`},
		{"AppendString, a run of marks", func() error { _, err := plain.AppendString(nil, marks); return err }, p,
			`write Limit 63 6 MARKS_IN_A_ROW 30 1`},
		{"AppendString, the ceiling", func() error { _, err := plain.AppendString(nil, ceiling); return err }, p,
			`write Limit 8193 6 INPUT_LENGTH 8192 8192`},
	} {
		tc.h.calls = nil
		if err := tc.call(); err != errOwn || len(tc.h.calls) != 1 || tc.h.calls[0] != tc.want {
			t.Errorf("%s: %v, handed %q, want %q", tc.name, err, tc.h.calls, tc.want)
		}
	}
}

// The quiet reads and the checks call no refusal, and neither does a read or a write that
// succeeds.
func TestTheQuietReadsCallNoRefusal(t *testing.T) {
	f, h := recording(t, identifier.Options{MaxLength: new(int64(4))})
	value := func(string, int, int, string) int { return 1 }
	for _, text := range []string{"", "1a", "abcde", "a\xff", "a" + strings.Repeat("\u0301", 31), strings.Repeat("a", 8193)} {
		f.TryParse(text)
		f.TryParseRange(text, 0, len(text))
		f.TryParseBytes([]byte(text), 0, len(text))
		f.TryParseString(text)
		f.TryParseStringRange(text, 0, len(text))
		f.TryParseStringBytes([]byte(text), 0, len(text))
		identifier.TryParseValue(f, text, value)
		identifier.TryParseValueRange(f, text, 0, len(text), value)
		identifier.TryParseValueBytes(f, []byte(text), 0, len(text), value)
		f.Valid(text)
		f.ValidRange(text, 0, len(text))
		f.ValidBytes([]byte(text), 0, len(text))
		f.WritableString(text)
	}
	if _, err := f.Parse("ab"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.AppendString(nil, "ab"); err != nil {
		t.Fatal(err)
	}
	if len(h.calls) != 0 {
		t.Errorf("a refusal was called: %q", h.calls)
	}
}

// nilRefusal answers nil, which is the caller's fault.
type nilRefusal struct{}

func (nilRefusal) Syntax(string, int, int, *identifier.Format, identifier.Rule, int, string, int) error {
	return nil
}

func (nilRefusal) Length(string, int, int, *identifier.Format, identifier.Constraint, int64, int64) error {
	return nil
}

func (nilRefusal) Limit(string, int, int, *identifier.Format, identifier.Limit, int64, int) error {
	return nil
}

type nilWriteRefusal struct{}

func (nilWriteRefusal) Syntax(string, *identifier.Format, identifier.Rule, int, string, int) error {
	return nil
}

func (nilWriteRefusal) Length(*identifier.Format, identifier.Constraint, int64, int64) error {
	return nil
}

func (nilWriteRefusal) Limit(string, *identifier.Format, identifier.Limit, int64, int) error {
	return nil
}

// A refusal that answers a nil error panics, naming its method: a nil error would be a success.
func TestARefusalThatAnswersNilPanics(t *testing.T) {
	f, err := identifier.NewFormat(identifier.Options{ReadRefusal: nilRefusal{}, WriteRefusal: nilWriteRefusal{}})
	if err != nil {
		t.Fatal(err)
	}
	for text, want := range map[string]string{
		"1":                          "the ReadRefusal's Syntax answered a nil error",
		strings.Repeat("a", 257):     "the ReadRefusal's Length answered a nil error",
		strings.Repeat("a", 8193):    "the ReadRefusal's Limit answered a nil error",
		"a" + strings.Repeat("a", 5): "",
	} {
		for by, call := range map[string]func(){
			"ReadRefusal":  func() { _, _ = f.Parse(text) },
			"WriteRefusal": func() { _, _ = f.AppendString(nil, text) },
		} {
			want := strings.Replace(want, "ReadRefusal", by, 1)
			func() {
				defer func() {
					got := recover()
					if want != "" && fmt.Sprint(got) != "identifier: "+want || want == "" && got != nil {
						t.Errorf("%s of %.8q: %v, want %q", by, text, got, want)
					}
				}()
				call()
			}()
		}
	}
	defer func() {
		if r := recover(); fmt.Sprint(r) != "identifier: the value function is nil" {
			t.Errorf("a nil value function: %v", r)
		}
	}()
	_, _ = identifier.ParseValue[int](identifier.Standard, "a", nil)
}

// The accessors answer what holds in the format, the defaults among it, and a format made again
// from them reads and writes as the first does.
func TestTheAccessorsMakeTheFormatAgain(t *testing.T) {
	r := rand.New(rand.NewPCG(31, 39))
	medial := profileOf(t, identifier.ProfileOptions{Medial: "-", Normalization: identifier.NFKC})
	for _, o := range []identifier.Options{
		{}, {Profile: medial}, {MinLength: new(int64(3))}, {MaxLength: new(int64(5))},
		{Profile: medial, MinLength: new(int64(2)), MaxLength: new(int64(9))},
	} {
		f, err := identifier.NewFormat(o)
		if err != nil {
			t.Fatal(err)
		}
		min, max := f.MinLength(), f.MaxLength()
		again, err := identifier.NewFormat(identifier.Options{Profile: f.Profile(), MinLength: &min, MaxLength: &max})
		if err != nil {
			t.Fatal(err)
		}
		for range 2000 {
			text := someText(r, 12)
			v1, err1 := f.Parse(text)
			v2, err2 := again.Parse(text)
			w1, werr1 := f.AppendString(nil, text)
			w2, werr2 := again.AppendString(nil, text)
			if v1 != v2 || !reflect.DeepEqual(err1, err2) || string(w1) != string(w2) || !reflect.DeepEqual(werr1, werr2) {
				t.Fatalf("%q: %v and %v", text, err1, err2)
			}
		}
	}
	if f := identifier.Standard; f.Profile() != (identifier.Profile{}) || f.MinLength() != 0 || f.MaxLength() != 256 {
		t.Errorf("Standard: %v %d %d", f.Profile(), f.MinLength(), f.MaxLength())
	}
}

func someText(r *rand.Rand, n int) string {
	units := []string{"a", "B", "1", "_", "-", "!", " ", "\u00e9", "e", "\u0301", "\u0316", "\u00ad", "\ufdfa", "\u212b",
		"\u200c", "\u0628", "\xff", "\xc3", "\U0001D400", "\u1112\u1175"}
	var b strings.Builder
	for range r.IntN(n) {
		b.WriteString(units[r.IntN(len(units))])
	}
	return b.String()
}

// The write rule: what a format writes, its read of the text as given reads back as the same text,
// and its read of the identifier as the same identifier; and what its read would refuse, the write
// refuses for the same reason, at the same index, or for the same constraint, bound or limit. A
// refused write leaves the destination as it was, to its capacity. The identifier a read answers is
// written as itself, and read back as itself, but where its form lengthened a run of marks past 30
// (TestTheWriteRulesOneException).
func TestTheWriteRule(t *testing.T) {
	r := rand.New(rand.NewPCG(9485, 31))
	var formats []*identifier.Format
	for _, o := range []identifier.Options{
		{}, {MinLength: new(int64(2)), MaxLength: new(int64(6))},
		{Profile: profileOf(t, identifier.ProfileOptions{Normalization: identifier.NFKCCasefold, Medial: "-"})},
		{Profile: profileOf(t, identifier.ProfileOptions{Normalization: identifier.NFD}), MaxLength: new(int64(8))},
		{Profile: profileOf(t, identifier.ProfileOptions{Normalization: identifier.NoNormalization})},
	} {
		f, err := identifier.NewFormat(o)
		if err != nil {
			t.Fatal(err)
		}
		formats = append(formats, f)
	}
	written, refused := 0, 0
	for range 30000 {
		text := someText(r, 10)
		for _, f := range formats {
			dst := make([]byte, 2, 64)
			copy(dst, "ab")
			copy(dst[2:64], strings.Repeat("z", 62))
			out, err := f.AppendString(dst, text)
			_, readErr := f.ParseString(text)
			if !reflect.DeepEqual(err, readErr) {
				t.Fatalf("%+q: the write refuses with %v, the read with %v", text, err, readErr)
			}
			if err != nil {
				refused++
				if string(out) != "ab" || len(out) != 2 || string(dst[:64][2:]) != strings.Repeat("z", 62) {
					t.Fatalf("%+q: a refused write wrote %q", text, dst[:64])
				}
				if f.WritableString(text) {
					t.Fatalf("%+q: refused, and writable", text)
				}
				continue
			}
			written++
			if !f.WritableString(text) {
				t.Fatalf("%+q: written, and not writable", text)
			}
			back, err := f.ParseString(string(out[2:]))
			id, _ := f.Parse(text)
			again, _ := f.Parse(back)
			if err != nil || back != text || again != id {
				t.Fatalf("%+q: written %q, read back %q, %v", text, out[2:], back, err)
			}
			if w, err := f.AppendString(nil, id); err != nil || string(w) != id {
				var le *identifier.LimitError
				if !errors.As(err, &le) || le.Limit != identifier.LimitMarksInARow {
					t.Fatalf("%+q: the identifier %+q is written %+q, %v", text, id, w, err)
				}
			}
		}
	}
	if written < 5000 || refused < 5000 {
		t.Errorf("%d written and %d refused: the texts ask too little", written, refused)
	}
}

// The one exception to the write rule is an identifier whose form lengthened a run of marks past
// 30: "a" and 30 of U+0344 are read under NFC to an identifier of 59 marks in a row, which the
// write refuses for the run, as the read refuses it. AppendString of the text read is never
// refused.
func TestTheWriteRulesOneException(t *testing.T) {
	text := "a" + strings.Repeat("\u0344", 30)
	id, err := identifier.Standard.Parse(text)
	if err != nil || id == text {
		t.Fatalf("%+q, %v", id, err)
	}
	_, err = identifier.Standard.AppendString(nil, id)
	var le *identifier.LimitError
	// The run starts after U+00E4, which the form composed of the letter and the first mark.
	if !errors.As(err, &le) || le.Limit != identifier.LimitMarksInARow || le.Index != 2 || !strings.HasPrefix(id, "\u00e4") {
		t.Errorf("the write of the identifier %+q: %v", id, err)
	}
	if out, err := identifier.Standard.AppendString(nil, text); err != nil || string(out) != text {
		t.Errorf("AppendString: %+q, %v", out, err)
	}
}

// A value function is handed the very text, the range and the identifier, and called once, only
// for a text read. A read of octets hands a string of the range alone.
func TestAValueFunctionIsHandedTheTextAndTheRange(t *testing.T) {
	type got struct {
		text     string
		from, to int
		id       string
	}
	var calls []got
	value := func(text string, from, to int, id string) got {
		calls = append(calls, got{text, from, to, id})
		return got{text, from, to, id}
	}
	text := "x.cafe\u0301.y"
	if v, err := identifier.ParseValueRange(identifier.Standard, text, 2, 8, value); err != nil ||
		v != (got{text, 2, 8, "caf\u00e9"}) {
		t.Errorf("ParseValueRange: %+v, %v", v, err)
	}
	if v, err := identifier.ParseValueBytes(identifier.Standard, []byte(text), 2, 8, value); err != nil ||
		v != (got{"cafe\u0301", 0, 6, "caf\u00e9"}) {
		t.Errorf("ParseValueBytes: %+v, %v", v, err)
	}
	if v, err := identifier.ParseValue(identifier.Standard, "abc", value); err != nil || v != (got{"abc", 0, 3, "abc"}) {
		t.Errorf("ParseValue: %+v, %v", v, err)
	}
	if v, ok := identifier.TryParseValueRange(identifier.Standard, text, 1, 8, value); ok || v != (got{}) {
		t.Errorf("TryParseValueRange of a text refused: %+v, %v", v, ok)
	}
	if v, err := identifier.ParseValue(identifier.Standard, "1a", value); err == nil || v != (got{}) {
		t.Errorf("ParseValue of a text refused: %+v, %v", v, err)
	}
	if len(calls) != 3 {
		t.Errorf("the value function was called %d times, want 3", len(calls))
	}
}

// A read of a range reads nothing outside it, and answers a slice of the text where the form leaves
// it as it is; a read of octets answers a string of its own. A range out of the text panics, as
// slicing does.
func TestARangeIsReadWhereItStands(t *testing.T) {
	text := "1\u0301abc\u0301!"
	got, err := identifier.Standard.ParseRange(text, 3, 6)
	if err != nil || got != "abc" {
		t.Fatalf("%q, %v", got, err)
	}
	if id, err := identifier.Standard.ParseRange(text, 3, 8); err != nil || id != "ab\u0107" {
		t.Errorf("a range the form changes: %+q, %v", id, err)
	}
	octets := []byte(text)
	got, err = identifier.Standard.ParseBytes(octets, 3, 6)
	octets[3] = 'z'
	if err != nil || got != "abc" {
		t.Errorf("a read of octets keeps the array: %q, %v", got, err)
	}
	for name, call := range map[string]func(){
		"ParseRange past the end":  func() { _, _ = identifier.Standard.ParseRange("abc", 1, 4) },
		"ParseRange backward":      func() { _, _ = identifier.Standard.ParseRange("abc", 2, 1) },
		"ParseBytes past the end":  func() { _, _ = identifier.Standard.ParseBytes([]byte("abc"), 0, 4) },
		"ValidRange below 0":       func() { _ = identifier.Standard.ValidRange("abc", -1, 2) },
		"ParseValueRange past end": func() { _, _ = identifier.ParseValueRange(identifier.Standard, "abc", 0, 9, rangeOf) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s does not panic", name)
				}
			}()
			call()
		}()
	}
}

func rangeOf(_ string, from, to int, _ string) int { return to - from }

// A format is immutable: any number of goroutines read and write with one, and each answers as
// one goroutine alone does. Its options are copied, so a caller's change to them after NewFormat
// changes nothing.
func TestAFormatIsSharedByGoroutines(t *testing.T) {
	o := identifier.Options{Profile: profileOf(t, identifier.ProfileOptions{Normalization: identifier.NFKCCasefold}),
		MaxLength: new(int64(16))}
	f, err := identifier.NewFormat(o)
	if err != nil {
		t.Fatal(err)
	}
	*o.MaxLength = 1
	o.Profile = identifier.Profile{}
	texts := []string{"Total", "A\u00ad!", strings.Repeat("a", 17), "e\u0301", "\xff", ""}
	want := make([]string, len(texts))
	for i, text := range texts {
		v, err := f.Parse(text)
		want[i] = fmt.Sprint(v, err)
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 200 {
				for i, text := range texts {
					v, err := f.Parse(text)
					if fmt.Sprint(v, err) != want[i] {
						t.Errorf("%q: %v, %v", text, v, err)
						return
					}
					if _, err := f.AppendString(nil, text); (err == nil) != f.Valid(text) {
						t.Errorf("%q: the write and the check part", text)
						return
					}
				}
			}
		})
	}
	wg.Wait()
	if f.MaxLength() != 16 || f.Profile().Normalization() != identifier.NFKCCasefold {
		t.Errorf("the format followed the caller's options: %d, %v", f.MaxLength(), f.Profile().Normalization())
	}
}
