package identifier_test

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"reflect"
	"runtime"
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
	// U+FDFA is one code point that NFKC makes 18 of: a count of the text would be 1.
	compat := profileOf(t, identifier.ProfileOptions{Normalization: identifier.NFKC})
	grown, g := recording(t, identifier.Options{Profile: compat, MaxLength: new(int64(2))})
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
		// A read of octets hands the array up to the range's end, and not past it.
		{"ParseBytes", func() error { _, err := plain.ParseBytes([]byte("\u00e9ab!cd"), 2, 5); return err }, p,
			`read Syntax "\u00e9ab!" 2 5 6 NOT_IDENTIFIER_CHARACTER 4 "" -1`},
		{"ParseBytes of a range from 0", func() error { _, err := plain.ParseBytes([]byte("ab!cd"), 0, 3); return err }, p,
			`read Syntax "ab!" 0 3 6 NOT_IDENTIFIER_CHARACTER 2 "" -1`},
		// The caller's octets, and not the value the form made of them.
		{"ParseStringBytes from 0, the form changed the text", func() error {
			_, err := folded.ParseStringBytes([]byte("AB!"), 0, 3)
			return err
		}, q, `read Syntax "AB!" 0 3 256 NOT_IDENTIFIER_CHARACTER 2 "ab!" 2`},
		{"ParseStringBytes, a length", func() error {
			_, err := plain.ParseStringBytes([]byte("abcdefg!"), 0, 7)
			return err
		}, p, `read Length "abcdefg" 0 7 6 MAX_LENGTH 7 6`},
		{"ParseValueBytes", func() error {
			_, err := identifier.ParseValueBytes(folded, []byte("xA\u00ad!y"), 1, 5,
				func(string, int, int, string) int { return 0 })
			return err
		}, q, `read Syntax "xA\u00ad!" 1 5 256 NOT_IDENTIFIER_CHARACTER 4 "a!" 1`},
		{"ParseValueBytes of a whole array", func() error {
			_, err := identifier.ParseValueBytes(folded, []byte("!"), 0, 1, func(string, int, int, string) int { return 0 })
			return err
		}, q, `read Syntax "!" 0 1 256 NOT_START_CHARACTER 0 "" -1`},
		{"Parse, a length the form grew", func() error { _, err := grown.Parse("\ufdfa"); return err }, g,
			`read Length "\ufdfa" 0 3 2 MAX_LENGTH 18 2`},
		{"ParseRange, a length the form grew", func() error { _, err := grown.ParseRange("a\ufdfab", 1, 4); return err }, g,
			`read Length "a\ufdfab" 1 4 2 MAX_LENGTH 18 2`},
		{"Append, a length the form grew", func() error { _, err := grown.Append(nil, "\ufdfa"); return err }, g,
			`write Length 2 MAX_LENGTH 18 2`},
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
		// A whole array refused for a limit is handed the text, refused before any copy for the
		// form.
		{"ParseBytes from 0, a run of marks", func() error {
			_, err := plain.ParseBytes([]byte(marks), 0, len(marks))
			return err
		}, p, `read Limit 63 0 63 6 MARKS_IN_A_ROW 30 1`},
		{"ParseBytes, the ceiling", func() error { _, err := plain.ParseBytes([]byte("x"+ceiling), 1, 8194); return err }, p,
			`read Limit 8194 1 8194 6 INPUT_LENGTH 8192 8193`},
		{"ParseValue", func() error {
			_, err := identifier.ParseValue(folded, "A\u00ad!", func(string, int, int, string) int { return 0 })
			return err
		}, q, `read Syntax "A\u00ad!" 0 4 256 NOT_IDENTIFIER_CHARACTER 3 "a!" 1`},
		{"Append", func() error { _, err := plain.Append(nil, "a-b"); return err }, p,
			`write Syntax "a-b" 6 NOT_IDENTIFIER_CHARACTER 1 "" -1`},
		{"Append, the form changed the text", func() error { _, err := folded.Append(nil, "A\u00ad!"); return err }, q,
			`write Syntax "A\u00ad!" 256 NOT_IDENTIFIER_CHARACTER 3 "a!" 1`},
		{"Append, a length", func() error { _, err := plain.Append(nil, "abcdefgh"); return err }, p,
			`write Length 6 MAX_LENGTH 8 6`},
		{"Append, a run of marks", func() error { _, err := plain.Append(nil, marks); return err }, p,
			`write Limit 63 6 MARKS_IN_A_ROW 30 1`},
		{"Append, the ceiling", func() error { _, err := plain.Append(nil, ceiling); return err }, p,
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
		f.Writable(text)
	}
	if _, err := f.Parse("ab"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Append(nil, "ab"); err != nil {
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
			"WriteRefusal": func() { _, _ = f.Append(nil, text) },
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

// typedNil is a refusal of a nil pointer: a refusal of the caller's, which the format calls as Go
// calls a method of a nil pointer. One whose methods do not read the receiver answers its error;
// one that reads it panics with Go's own runtime error, which is the caller's.
type typedNil struct{ err error }

func (r *typedNil) Syntax(string, int, int, *identifier.Format, identifier.Rule, int, string, int) error {
	if r == nil {
		return errOwn
	}
	return r.err
}

func (r *typedNil) Length(string, int, int, *identifier.Format, identifier.Constraint, int64, int64) error {
	return r.err
}

func (r *typedNil) Limit(string, int, int, *identifier.Format, identifier.Limit, int64, int) error {
	return r.err
}

type typedNilWrite struct{ err error }

func (r *typedNilWrite) Syntax(string, *identifier.Format, identifier.Rule, int, string, int) error {
	if r == nil {
		return errOwn
	}
	return r.err
}

func (r *typedNilWrite) Length(*identifier.Format, identifier.Constraint, int64, int64) error {
	return r.err
}

func (r *typedNilWrite) Limit(string, *identifier.Format, identifier.Limit, int64, int) error {
	return r.err
}

// A refusal that is a nil pointer in the interface is not nil: it is the caller's, and is called.
// Its Syntax, which does not read the receiver, answers the caller's error; its Length, which does,
// panics with Go's runtime error of a nil pointer, and no message of the library's.
func TestARefusalOfANilPointerIsTheCallersAndIsCalled(t *testing.T) {
	f, err := identifier.NewFormat(identifier.Options{MaxLength: new(int64(2)),
		ReadRefusal: (*typedNil)(nil), WriteRefusal: (*typedNilWrite)(nil)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Parse("a!"); err != errOwn {
		t.Errorf("Parse through a nil pointer's Syntax: %v, want the caller's error", err)
	}
	if _, err := f.Append(nil, "a!"); err != errOwn {
		t.Errorf("Append through a nil pointer's Syntax: %v, want the caller's error", err)
	}
	for by, call := range map[string]func(){
		"ReadRefusal":  func() { _, _ = f.Parse("abc") },
		"WriteRefusal": func() { _, _ = f.Append(nil, "abc") },
	} {
		func() {
			defer func() {
				r := recover()
				re, ok := r.(runtime.Error)
				if !ok || !strings.Contains(re.Error(), "nil pointer dereference") {
					t.Errorf("%s through a nil pointer's Length: %v, want Go's runtime error", by, r)
				}
			}()
			call()
		}()
	}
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
			w1, werr1 := f.Append(nil, text)
			w2, werr2 := again.Append(nil, text)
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
			out, err := f.Append(dst, text)
			_, readErr := f.ParseString(text)
			if !reflect.DeepEqual(err, readErr) {
				t.Fatalf("%+q: the write refuses with %v, the read with %v", text, err, readErr)
			}
			if err != nil {
				refused++
				if string(out) != "ab" || len(out) != 2 || string(dst[:64][2:]) != strings.Repeat("z", 62) {
					t.Fatalf("%+q: a refused write wrote %q", text, dst[:64])
				}
				if f.Writable(text) {
					t.Fatalf("%+q: refused, and writable", text)
				}
				continue
			}
			written++
			if !f.Writable(text) {
				t.Fatalf("%+q: written, and not writable", text)
			}
			back, err := f.ParseString(string(out[2:]))
			id, _ := f.Parse(text)
			again, _ := f.Parse(back)
			if err != nil || back != text || again != id {
				t.Fatalf("%+q: written %q, read back %q, %v", text, out[2:], back, err)
			}
			if w, err := f.Append(nil, id); err != nil || string(w) != id {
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
// write refuses for the run, as the read refuses it. Append of the text read is never
// refused.
func TestTheWriteRulesOneException(t *testing.T) {
	text := "a" + strings.Repeat("\u0344", 30)
	id, err := identifier.Standard.Parse(text)
	if err != nil || id == text {
		t.Fatalf("%+q, %v", id, err)
	}
	_, err = identifier.Standard.Append(nil, id)
	var le *identifier.LimitError
	// The run starts after U+00E4, which the form composed of the letter and the first mark.
	if !errors.As(err, &le) || le.Limit != identifier.LimitMarksInARow || le.Index != 2 || !strings.HasPrefix(id, "\u00e4") {
		t.Errorf("the write of the identifier %+q: %v", id, err)
	}
	if out, err := identifier.Standard.Append(nil, text); err != nil || string(out) != text {
		t.Errorf("Append: %+q, %v", out, err)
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
// it as it is; a read of octets answers a string of its own. A range out of the text panics
// (TestARangeOutOfTheTextPanics).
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
					if _, err := f.Append(nil, text); (err == nil) != f.Valid(text) {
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

// A range out of the text panics, with the library's message, before any octet is read: from below
// 0, to below from, or to past the text's length. A []byte's capacity is no part of it: octets past
// len(b) are none the caller passed, and a slice expression alone would read them.
func TestARangeOutOfTheTextPanics(t *testing.T) {
	spare := func() []byte {
		b := make([]byte, 2, 16)
		copy(b[:16], "abcdefXYZ")
		return b
	}
	f := identifier.Standard
	ranged := map[string]func(text string, b []byte, from, to int){
		"ParseRange":          func(s string, _ []byte, from, to int) { _, _ = f.ParseRange(s, from, to) },
		"TryParseRange":       func(s string, _ []byte, from, to int) { _, _ = f.TryParseRange(s, from, to) },
		"ParseStringRange":    func(s string, _ []byte, from, to int) { _, _ = f.ParseStringRange(s, from, to) },
		"TryParseStringRange": func(s string, _ []byte, from, to int) { _, _ = f.TryParseStringRange(s, from, to) },
		"ValidRange":          func(s string, _ []byte, from, to int) { _ = f.ValidRange(s, from, to) },
		"ParseValueRange": func(s string, _ []byte, from, to int) {
			_, _ = identifier.ParseValueRange(f, s, from, to, rangeOf)
		},
		"TryParseValueRange": func(s string, _ []byte, from, to int) {
			_, _ = identifier.TryParseValueRange(f, s, from, to, rangeOf)
		},
		"ParseBytes":          func(_ string, b []byte, from, to int) { _, _ = f.ParseBytes(b, from, to) },
		"TryParseBytes":       func(_ string, b []byte, from, to int) { _, _ = f.TryParseBytes(b, from, to) },
		"ParseStringBytes":    func(_ string, b []byte, from, to int) { _, _ = f.ParseStringBytes(b, from, to) },
		"TryParseStringBytes": func(_ string, b []byte, from, to int) { _, _ = f.TryParseStringBytes(b, from, to) },
		"ValidBytes":          func(_ string, b []byte, from, to int) { _ = f.ValidBytes(b, from, to) },
		"ParseValueBytes": func(_ string, b []byte, from, to int) {
			_, _ = identifier.ParseValueBytes(f, b, from, to, rangeOf)
		},
		"TryParseValueBytes": func(_ string, b []byte, from, to int) {
			_, _ = identifier.TryParseValueBytes(f, b, from, to, rangeOf)
		},
	}
	// A format whose refusal is the caller's reads through another path to the refusal.
	h := &handed{}
	own, err := identifier.NewFormat(identifier.Options{ReadRefusal: h})
	if err != nil {
		t.Fatal(err)
	}
	ranged["ParseBytes, a caller's refusal"] = func(_ string, b []byte, from, to int) { _, _ = own.ParseBytes(b, from, to) }
	ranged["ParseValueBytes, a caller's refusal"] = func(_ string, b []byte, from, to int) {
		_, _ = identifier.ParseValueBytes(own, b, from, to, rangeOf)
	}
	for name, call := range ranged {
		for _, r := range []struct{ from, to int }{{0, 9}, {0, 3}, {-1, 1}, {2, 1}, {3, 3}} {
			want := fmt.Sprintf("identifier: the range [%d:%d] is out of a text of 2 bytes", r.from, r.to)
			func() {
				defer func() {
					if got := recover(); fmt.Sprint(got) != want {
						t.Errorf("%s of [%d:%d]: %v, want %q", name, r.from, r.to, got, want)
					}
				}()
				call("ab", spare(), r.from, r.to)
			}()
		}
	}
	if len(h.calls) != 0 {
		t.Errorf("a range out of the text reached the refusal: %q", h.calls)
	}
}

// A Format is not comparable, so == of two does not compile, and two *Format of the same options
// are two formats: a pointer is equal to itself alone.
func TestTwoFormatsOfTheSameOptionsAreTwo(t *testing.T) {
	if reflect.TypeFor[identifier.Format]().Comparable() {
		t.Error("a Format is comparable")
	}
	o := identifier.Options{MaxLength: new(int64(9))}
	one, err1 := identifier.NewFormat(o)
	two, err2 := identifier.NewFormat(o)
	if err1 != nil || err2 != nil || one == two || one == identifier.Standard {
		t.Errorf("two formats of the same options: %p, %p, %v, %v", one, two, err1, err2)
	}
	if one.MaxLength() != two.MaxLength() || one.Profile() != two.Profile() || one.MinLength() != two.MinLength() {
		t.Error("two formats of the same options answer otherwise")
	}
}

// An index is compared exactly, in bytes of the text given: past a character beyond U+FFFF, of
// four bytes, and in a range placed after one, by every read, the write and a caller's refusal.
func TestAnIndexCountsBytesPastACharacterBeyondTheBasicPlane(t *testing.T) {
	math := "\U0001D400" // MATHEMATICAL BOLD CAPITAL A, an XID_Start of four bytes.
	h := &handed{}
	own, err := identifier.NewFormat(identifier.Options{ReadRefusal: h, WriteRefusal: writes{h}})
	must(t, err)
	const pad = "\U0001F600\u00e9"
	for _, tc := range []struct {
		text  string
		want  error
		calls []string // What a caller's refusal is handed, of ParseBytes of the range and of Append.
	}{
		{math + "a!", &identifier.SyntaxError{Rule: identifier.RuleNotIdentifierCharacter, Index: 5}, []string{
			`read Syntax "\U0001f600\u00e9\U0001d400a!" 6 12 256 NOT_IDENTIFIER_CHARACTER 11 "" -1`,
			`write Syntax "\U0001d400a!" 256 NOT_IDENTIFIER_CHARACTER 5 "" -1`}},
		{math + "\xff", &identifier.SyntaxError{Rule: identifier.RuleNotIdentifierCharacter, Index: 4}, []string{
			`read Syntax "\U0001f600\u00e9\U0001d400\xff" 6 11 256 NOT_IDENTIFIER_CHARACTER 10 "" -1`,
			`write Syntax "\U0001d400\xff" 256 NOT_IDENTIFIER_CHARACTER 4 "" -1`}},
		{math + math + "\xed\xa0\x80", &identifier.SyntaxError{Rule: identifier.RuleNotIdentifierCharacter, Index: 8},
			[]string{
				`read Syntax "\U0001f600\u00e9\U0001d400\U0001d400\xed\xa0\x80" 6 17 256 NOT_IDENTIFIER_CHARACTER 14 "" -1`,
				`write Syntax "\U0001d400\U0001d400\xed\xa0\x80" 256 NOT_IDENTIFIER_CHARACTER 8 "" -1`}},
		{math + strings.Repeat("\u0301", 31),
			&identifier.LimitError{Limit: identifier.LimitMarksInARow, Bound: 30, Index: 4}, []string{`read Limit 72 6 72 256 MARKS_IN_A_ROW 30 10`, `write Limit 66 256 MARKS_IN_A_ROW 30 4`}},
	} {
		whole := pad + tc.text + pad
		from, to := len(pad), len(pad)+len(tc.text)
		answers := map[string]error{}
		_, answers["Parse"] = identifier.Standard.Parse(tc.text)
		_, answers["ParseString"] = identifier.Standard.ParseString(tc.text)
		_, answers["Append"] = identifier.Standard.Append(nil, tc.text)
		for by, err := range answers {
			if !reflect.DeepEqual(err, tc.want) {
				t.Errorf("%s of %+q: %v, want %v", by, tc.text, err, tc.want)
			}
		}
		shifted := shifted(tc.want, from)
		ranged := map[string]error{}
		_, ranged["ParseRange"] = identifier.Standard.ParseRange(whole, from, to)
		_, ranged["ParseBytes"] = identifier.Standard.ParseBytes([]byte(whole), from, to)
		_, ranged["ParseStringBytes"] = identifier.Standard.ParseStringBytes([]byte(whole), from, to)
		for by, err := range ranged {
			if !reflect.DeepEqual(err, shifted) {
				t.Errorf("%s of %+q: %v, want %v", by, tc.text, err, shifted)
			}
		}
		h.calls = nil
		_, _ = own.ParseBytes([]byte(whole), from, to)
		_, _ = own.Append(nil, tc.text)
		if !reflect.DeepEqual(h.calls, tc.calls) {
			t.Errorf("%+q: a caller's refusal is handed %q, want %q", tc.text, h.calls, tc.calls)
		}
	}
}

// What a caller hands a write is not trusted: a string that is no UTF-8 is refused as its read
// refuses it, at its first byte that is part of no character, and the destination is left as it
// was given, to its capacity. A read of octets keeps nothing of the array: a change to it after the
// read changes no answer.
func TestWhatACallerHandsIsNeitherTrustedNorKept(t *testing.T) {
	for text, want := range map[string]*identifier.SyntaxError{
		"ab\xff":            {Rule: identifier.RuleNotIdentifierCharacter, Index: 2},
		"\xed\xa0\x80":      {Rule: identifier.RuleNotStartCharacter, Index: 0},
		"a\xc3":             {Rule: identifier.RuleNotIdentifierCharacter, Index: 1},
		"a\xf4\x90\x80\x80": {Rule: identifier.RuleNotIdentifierCharacter, Index: 1},
	} {
		dst := make([]byte, 1, 16)
		copy(dst[:16], "xyyyyyyyyyyyyyyy")
		out, err := identifier.Standard.Append(dst, text)
		if !reflect.DeepEqual(err, error(want)) || len(out) != 1 || string(dst[:16]) != "xyyyyyyyyyyyyyyy" {
			t.Errorf("%+q: %q, %v, want %v and nothing written", text, out, err, want)
		}
		if identifier.Standard.Writable(text) {
			t.Errorf("%+q is writable", text)
		}
	}
	octets := []byte("caf\u00e9")
	given, err1 := identifier.Standard.ParseStringBytes(octets, 0, len(octets))
	value, err2 := identifier.ParseValueBytes(identifier.Standard, octets, 0, len(octets),
		func(text string, _, _ int, id string) string { return text + "|" + id })
	quiet, ok := identifier.Standard.TryParseBytes(octets, 0, len(octets))
	copy(octets, "XXXX")
	if err1 != nil || err2 != nil || !ok || given != "caf\u00e9" || value != "caf\u00e9|caf\u00e9" || quiet != "caf\u00e9" {
		t.Errorf("a read of octets follows the array: %q, %q, %q", given, value, quiet)
	}
}

// A form lengthens a run of marks from one mark, which it makes three of, and from a letter after
// the run, whose form begins with a mark. The text read holds 30 marks in a row or fewer as
// written, and is read; its identifier is written, and read back as itself, where it holds 30 in a
// row, and refused for the run at its first mark where it holds more, by the read and the write
// alike. These are the hub's cases choice-marks-in-a-row.three-marks.1 and .3 and letter-after.1
// and .2, and the identifiers of them, identifiers-written.choice-marks-in-a-row.13 and .23 and
// choice-marks-in-a-row.identifier-read.choice-marks-in-a-row.4 and .23.
func TestARunThatAFormLengthensIsReadAndItsIdentifierJudgedAsWritten(t *testing.T) {
	nfd := profileOf(t, identifier.ProfileOptions{Normalization: identifier.NFD})
	nfkc := profileOf(t, identifier.ProfileOptions{Normalization: identifier.NFKC})
	for _, tc := range []struct {
		profile    identifier.Profile
		text       string
		identifier string
		refused    bool // Whether the identifier holds more than 30 marks in a row.
	}{
		{nfd, "\u0c95" + strings.Repeat("\u0ccb", 10), "\u0c95" + strings.Repeat("\u0cc6\u0cc2\u0cd5", 10), false},
		{nfd, "\u0c95" + strings.Repeat("\u0ccb", 11), "\u0c95" + strings.Repeat("\u0cc6\u0cc2\u0cd5", 11), true},
		{nfkc, "\u0e01" + strings.Repeat("\u0e48", 29) + "\u0e33", "\u0e01" + strings.Repeat("\u0e48", 29) + "\u0e4d\u0e32", false},
		{nfkc, "\u0e01" + strings.Repeat("\u0e48", 30) + "\u0e33", "\u0e01" + strings.Repeat("\u0e48", 30) + "\u0e4d\u0e32", true},
	} {
		f, err := identifier.NewFormat(identifier.Options{Profile: tc.profile})
		must(t, err)
		id, err := f.Parse(tc.text)
		if err != nil || id != tc.identifier {
			t.Errorf("%+q: %+q, %v, want %+q", tc.text, id, err, tc.identifier)
			continue
		}
		again, rerr := f.Parse(id)
		written, werr := f.Append(nil, id)
		if !tc.refused {
			if rerr != nil || again != id || werr != nil || string(written) != id {
				t.Errorf("the identifier %+q: read %+q, %v, written %+q, %v", id, again, rerr, written, werr)
			}
			continue
		}
		// U+0C95 and U+0E01 are three bytes each: the run's first mark is at byte 3.
		want := &identifier.LimitError{Limit: identifier.LimitMarksInARow, Bound: 30, Index: 3}
		if !reflect.DeepEqual(rerr, error(want)) || !reflect.DeepEqual(werr, error(want)) || written != nil ||
			f.Writable(id) {
			t.Errorf("the identifier %+q: read %v, written %+q, %v, want %v", id, rerr, written, werr, want)
		}
	}
}

// shifted is a refusal of the library's whose index is moved by shift, as the read of a range
// answers it.
func shifted(err error, shift int) error {
	switch e := err.(type) {
	case *identifier.SyntaxError:
		return &identifier.SyntaxError{Rule: e.Rule, Index: e.Index + shift}
	case *identifier.LimitError:
		return &identifier.LimitError{Limit: e.Limit, Bound: e.Bound, Index: e.Index + shift}
	}
	return err
}
