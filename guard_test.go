//go:build darwin || linux

package identifier_test

import (
	"errors"
	"fmt"
	"runtime/debug"
	"strings"
	"syscall"
	"testing"
	"unsafe"

	identifier "ltr8.io/unicode-identifier"
)

// guardedText answers a text of n bytes that begins with the prefix, which can be read, and goes on
// in memory that a read faults on: the prefix ends where a page does, and the next page is not
// readable. A string's length is in its header, so a judgement by the length alone reads nothing.
func guardedText(t *testing.T, prefix string, n int) string {
	t.Helper()
	page := syscall.Getpagesize()
	up := func(v int) int { return (v + page - 1) / page * page }
	edge := up(len(prefix))
	mem, err := syscall.Mmap(-1, 0, edge+up(n), syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		t.Fatalf("no memory to map: %v", err)
	}
	t.Cleanup(func() { _ = syscall.Munmap(mem) })
	begin := edge - len(prefix)
	copy(mem[begin:], prefix)
	if err := syscall.Mprotect(mem[edge:], syscall.PROT_NONE); err != nil {
		t.Fatalf("no guard: %v", err)
	}
	if n < len(prefix) {
		t.Fatal(n)
	}
	return unsafe.String(&mem[begin], n)
}

func refuses(t *testing.T, name string, f func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("%s: the text was read past where it should be: %v", name, r)
		}
	}()
	f()
}

// A text that the input ceiling refuses by its size is refused before a byte of it is read: one of
// more than four times the ceiling in bytes has more than the ceiling in code points however its
// bytes are made. Every text here is of memory that faults, so a scan before the judgement is a
// failed test and no crash. Valid reads nothing of it, and Parse reads the first 8,192 characters,
// as many as the index it answers needs, and no more. The limit is the same under every option and
// profile, and no length of the value is asked of a text that is over it.
func TestNoTextThatTheInputCeilingRefusesBySizeIsRead(t *testing.T) {
	for _, tc := range []struct {
		name    string
		n       int
		options identifier.Options
	}{
		{"past four times the ceiling", 4*inputCeilingOfTheHub + 1, identifier.Options{}},
		{"far past the ceiling", 1 << 26, identifier.Options{}},
		{"a greatest of the upper bound", 1 << 20, identifier.Options{MaxLength: new(int64(2048))}},
		{"a least set", 1 << 20, identifier.Options{MinLength: new(int64(8)), MaxLength: new(int64(64))}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			debug.SetPanicOnFault(true)
			t.Cleanup(func() { debug.SetPanicOnFault(false) })
			text := guardedText(t, strings.Repeat("a", inputCeilingOfTheHub), tc.n)
			parser, err := identifier.NewFormat(tc.options)
			must(t, err)
			parsers := map[string]*identifier.Format{"the format of options": parser}
			if tc.options == (identifier.Options{}) {
				parsers["Standard"] = identifier.Standard
			}
			for name, p := range parsers {
				refuses(t, name, func() {
					octets := unsafe.Slice(unsafe.StringData(text), len(text))
					for by, read := range map[string]func() (string, error){
						"Parse":        func() (string, error) { return p.Parse(text) },
						"ParseRange":   func() (string, error) { return p.ParseRange(text, 0, len(text)) },
						"ParseBytes":   func() (string, error) { return p.ParseBytes(octets, 0, len(octets)) },
						"ParseString":  func() (string, error) { return p.ParseString(text) },
						"AppendString": func() (string, error) { out, err := p.AppendString(nil, text); return string(out), err },
					} {
						_, err := read()
						if l, ok := err.(*identifier.LimitError); !ok || l.Limit != identifier.LimitInputLength ||
							l.Bound != inputCeilingOfTheHub || l.Index != inputCeilingOfTheHub {
							t.Errorf("%s %s: %v, want the limit INPUT_LENGTH at %d", name, by, err, inputCeilingOfTheHub)
						}
					}
					if p.Valid(text) || p.ValidBytes(octets, 0, len(octets)) || p.ValidRange(text, 0, len(text)) {
						t.Errorf("%s: Valid", name)
					}
				})
			}
		})
	}
}

// A text between the ceiling and four times it in bytes is counted, and no further than the ceiling
// needs: its first 8,192 characters are readable and the memory after them faults, so a count to
// the end is a failed test and no crash. The characters are of one to four bytes.
func TestTheInputCeilingIsCountedNoFurtherThanItNeeds(t *testing.T) {
	for _, character := range []string{"a", "\u00e9", "\u4e00", "\U00020000"} {
		t.Run(fmt.Sprintf("%U", []rune(character)[0]), func(t *testing.T) {
			debug.SetPanicOnFault(true)
			t.Cleanup(func() { debug.SetPanicOnFault(false) })
			// The ceiling's characters and one more, and the next page is not readable. The text is
			// of at most four times the ceiling in bytes, so its size settles nothing.
			prefix := strings.Repeat(character, inputCeilingOfTheHub-1) + "aa"
			index := len(prefix) - 1
			text := guardedText(t, prefix, max(4*inputCeilingOfTheHub, len(prefix)))
			parser, err := identifier.NewFormat(identifier.Options{})
			must(t, err)
			refuses(t, "Parse", func() {
				_, err := parser.Parse(text)
				if l, ok := err.(*identifier.LimitError); !ok || l.Index != index {
					t.Errorf("Parse: %v, want the limit INPUT_LENGTH at %d", err, index)
				}
			})
			refuses(t, "Valid", func() {
				if parser.Valid(text) {
					t.Error("Valid")
				}
			})
			octets := unsafe.Slice(unsafe.StringData(text), len(text))
			refuses(t, "ParseBytes", func() {
				_, err := parser.ParseBytes(octets, 0, len(octets))
				if l, ok := err.(*identifier.LimitError); !ok || l.Index != index {
					t.Errorf("ParseBytes: %v, want the limit INPUT_LENGTH at %d", err, index)
				}
			})
			refuses(t, "ValidBytes", func() {
				if parser.ValidBytes(octets, 0, len(octets)) {
					t.Error("ValidBytes")
				}
			})
		})
	}
}

// A question that is decided by the first characters of a text reads no more of it than it needs:
// the text is long, and the memory after its first 64 characters faults.
func TestAQuestionReadsOnlyWhatItNeeds(t *testing.T) {
	debug.SetPanicOnFault(true)
	t.Cleanup(func() { debug.SetPanicOnFault(false) })
	none, err := identifier.NewProfile(identifier.ProfileOptions{Normalization: identifier.NoNormalization})
	must(t, err)
	prefix := strings.Repeat("a", 63) + " "
	for _, size := range []int{65, 4096, 1 << 24} {
		text := guardedText(t, prefix, size)
		refuses(t, "IdentifierEnd", func() {
			if got := none.IdentifierEnd(text, 0); got != 63 {
				t.Errorf("IdentifierEnd = %d, want 63", got)
			}
		})
		bad := guardedText(t, "ab1\u00e9 ", size)
		refuses(t, "Violation, with no form", func() {
			if v, ok := none.Violation(bad); !ok || v.Rule != identifier.RuleNotIdentifierCharacter || v.Index != 5 {
				t.Errorf("Violation = %v, %v", v, ok)
			}
		})
		restricted := guardedText(t, "ab\u0430 ", size)
		refuses(t, "RestrictedCharacter", func() {
			// U+0430 is allowed; the space after it is the first that is not.
			if v, ok := identifier.Latest().RestrictedCharacter(restricted, identifier.Profile{}); !ok || v.Index != 4 {
				t.Errorf("RestrictedCharacter = %v, %v", v, ok)
			}
		})
		joiner := guardedText(t, "\u0628\u200c\u0628 ", size)
		refuses(t, "JoinerPermitted", func() {
			if !identifier.JoinerPermitted(joiner, 2) {
				t.Error("an A1 joiner is not permitted")
			}
		})
	}
}

// sameText is a read refusal that keeps where the text it is handed lies.
type sameText struct{ data *byte }

func (s *sameText) Syntax(text string, _, _ int, _ *identifier.Format, _ identifier.Rule, _ int, _ string, _ int) error {
	s.data = unsafe.StringData(text)
	return errSame
}

func (s *sameText) Length(text string, _, _ int, _ *identifier.Format, _ identifier.Constraint, _, _ int64) error {
	s.data = unsafe.StringData(text)
	return errSame
}

func (s *sameText) Limit(text string, _, _ int, _ *identifier.Format, _ identifier.Limit, _ int64, _ int) error {
	s.data = unsafe.StringData(text)
	return errSame
}

// sameWrite is a write refusal that keeps where the text it is handed lies.
type sameWrite struct{ data *byte }

func (s *sameWrite) Syntax(text string, _ *identifier.Format, _ identifier.Rule, _ int, _ string, _ int) error {
	s.data = unsafe.StringData(text)
	return errSame
}

func (s *sameWrite) Length(*identifier.Format, identifier.Constraint, int64, int64) error {
	return errSame
}

func (s *sameWrite) Limit(text string, _ *identifier.Format, _ identifier.Limit, _ int64, _ int) error {
	s.data = unsafe.StringData(text)
	return errSame
}

var errSame = errors.New("refused")

// A read's refusal is handed the very string the read was given, the same bytes in memory and no
// copy, by each read of a string, whole or a range, for each kind of refusal; a read of a []byte
// hands a string of its own. A write of a text hands the caller's own string.
func TestARefusalIsHandedTheVeryText(t *testing.T) {
	read, write := &sameText{}, &sameWrite{}
	f, err := identifier.NewFormat(identifier.Options{MaxLength: new(int64(6)), ReadRefusal: read, WriteRefusal: write})
	if err != nil {
		t.Fatal(err)
	}
	given := "xxx1abcyyy"
	long := strings.Repeat("a", 10)
	marks := "a" + strings.Repeat("\u0301", 31)
	for name, call := range map[string]func() (string, error){
		"Parse":       func() (string, error) { _, err := f.Parse(given); return given, err },
		"ParseRange":  func() (string, error) { _, err := f.ParseRange(given, 3, 7); return given, err },
		"ParseString": func() (string, error) { _, err := f.ParseStringRange(given, 3, 7); return given, err },
		"a length":    func() (string, error) { _, err := f.Parse(long); return long, err },
		"a limit":     func() (string, error) { _, err := f.Parse(marks); return marks, err },
		"ParseValue": func() (string, error) {
			_, err := identifier.ParseValueRange(f, given, 3, 7, func(string, int, int, string) int { return 0 })
			return given, err
		},
	} {
		read.data = nil
		text, err := call()
		if err != errSame || read.data != unsafe.StringData(text) {
			t.Errorf("%s: %v, handed another string", name, err)
		}
	}
	octets := []byte(given)
	read.data = nil
	if _, err := f.ParseBytes(octets, 3, 7); err != errSame || read.data == nil || read.data == &octets[0] {
		t.Error("ParseBytes hands the array's own memory, or nothing")
	}
	for _, text := range []string{"1abc", marks} {
		write.data = nil
		if _, err := f.AppendString(nil, text); err != errSame || write.data != unsafe.StringData(text) {
			t.Errorf("AppendString of %+q hands another string", text)
		}
	}
}
