//go:build darwin || linux

package identifier_test

import (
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

// A text that the length refuses by its size is refused before a byte of it is read: a text of
// more than four times the limit in bytes, which has more than the limit in code points however its
// bytes are made, and one of fewer bytes than the least. Every text here is of memory that faults,
// so a scan before the judgement is a failed test and no crash.
func TestNoTextThatTheLengthRefusesBySizeIsRead(t *testing.T) {
	for _, tc := range []struct {
		name       string
		n          int
		options    identifier.ParserOptions
		constraint identifier.Constraint
	}{
		{"past four times the default", 1025, identifier.ParserOptions{}, identifier.MaxLength},
		{"far past the default", 1 << 24, identifier.ParserOptions{}, identifier.MaxLength},
		{"past four times a maximum", 33, identifier.ParserOptions{MaxLength: 8}, identifier.MaxLength},
		{"past four times the upper bound", 8193, identifier.ParserOptions{MaxLength: 2048}, identifier.MaxLength},
		{"past the default, a least set", 1025, identifier.ParserOptions{MinLength: 8}, identifier.MaxLength},
		{"below a least", 7, identifier.ParserOptions{MinLength: 8, MaxLength: 64}, identifier.MinLength},
		{"below a least, of one", 1, identifier.ParserOptions{MinLength: 2}, identifier.MinLength},
	} {
		t.Run(tc.name, func(t *testing.T) {
			debug.SetPanicOnFault(true)
			t.Cleanup(func() { debug.SetPanicOnFault(false) })
			text := guardedText(t, "", tc.n)
			parser, err := identifier.NewParser(identifier.Profile{}, tc.options)
			must(t, err)
			parsers := map[string]identifier.Parser{"the parser of options": parser}
			if tc.options == (identifier.ParserOptions{}) {
				parsers["the zero parser"] = identifier.Parser{}
			}
			for name, p := range parsers {
				refuses(t, name, func() {
					_, err := p.Parse(text)
					if c, ok := err.(*identifier.ConstraintError); !ok || c.Constraint != tc.constraint {
						t.Errorf("%s: %v, want a refusal by %s", name, err, tc.constraint)
					}
					if p.Valid(text) {
						t.Errorf("%s: Valid", name)
					}
				})
			}
		})
	}
}

// A text between the limit and four times it in bytes is counted, and no further than the limit
// needs: its first characters are readable and the memory after them faults, so a count to the end
// is a failed test and no crash. The characters are of one to four bytes.
func TestALengthIsCountedNoFurtherThanTheLimitNeeds(t *testing.T) {
	for _, character := range []string{"a", "\u00e9", "\u4e00", "\U00020000"} {
		t.Run(fmt.Sprintf("%U", []rune(character)[0]), func(t *testing.T) {
			debug.SetPanicOnFault(true)
			t.Cleanup(func() { debug.SetPanicOnFault(false) })
			// 257 characters are the limit and one more, and the next page is not readable. The
			// text is of at most four times the limit in bytes, so its size settles nothing.
			prefix := strings.Repeat(character, 255) + "aa"
			text := guardedText(t, prefix, 4*256)
			parser, err := identifier.NewParser(identifier.Profile{}, identifier.ParserOptions{})
			must(t, err)
			refuses(t, "Parse", func() {
				_, err := parser.Parse(text)
				if c, ok := err.(*identifier.ConstraintError); !ok || c.Constraint != identifier.MaxLength {
					t.Errorf("Parse: %v, want a refusal by %s", err, identifier.MaxLength)
				}
				if parser.Valid(text) {
					t.Error("Valid")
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
