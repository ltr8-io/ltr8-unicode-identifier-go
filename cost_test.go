package identifier_test

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
	identifier "ltr8.io/unicode-identifier"
)

// A costCase is a question asked of the text that should cost it the most, with the check of its
// answer: the answer is judged before the time is taken, since a call that gives up early is fast.
type costCase struct {
	name string
	text func(n int) string // A text of n characters.
	ask  func(text string) error
}

func repeat(s string, n int) string { return strings.Repeat(s, n) }

// parseUnderFolding asks a format of NFKC_CASEFOLD, of the upper bound, to read text, and says
// nothing of a refusal of its own.
func parseUnderFolding(text string) error {
	p, err := identifier.NewProfile(identifier.ProfileOptions{Normalization: identifier.NFKCCasefold})
	if err != nil {
		return err
	}
	parser, err := identifier.NewFormat(identifier.Options{Profile: p, MaxLength: new(int64(identifier.UpperMaxLength))})
	if err != nil {
		return err
	}
	_, err = parser.Parse(text)
	if err != nil && !strings.Contains(err.Error(), "identifier:") {
		return err
	}
	return nil
}

var costCases = []costCase{
	{"a run of marks, NFC violation", func(n int) string { return "\u00e1" + repeat("\u0301", n) }, func(text string) error {
		if v, ok := (identifier.Profile{}).Violation(text); ok {
			return fmt.Errorf("a violation: %v", v)
		}
		return nil
	}},
	{"a run of marks to reorder, NFC.Apply", func(n int) string { return "a" + repeat("\u0301\u0316", n/2) }, func(text string) error {
		if got := identifier.NFC.Apply(text); !strings.HasPrefix(got, "\u00e1") || len(got) != len(text)-1 {
			return fmt.Errorf("%d bytes", len(got))
		}
		return nil
	}},
	{"a run of marks to reorder, NFKCCasefold.Apply", func(n int) string { return "A" + repeat("\u0301\u0316", n/2) }, func(text string) error {
		if got := identifier.NFKCCasefold.Apply(text); !strings.HasPrefix(got, "\u00e1") {
			return fmt.Errorf("%d bytes", len(got))
		}
		return nil
	}},
	{"U+FDFA, NFKC.Apply", func(n int) string { return repeat("\ufdfa", n/18+1) }, func(text string) error {
		if got := identifier.NFKC.Apply(text); len(got) != 18*len(text)/3*2+0 && len(got) < 5*len(text) {
			return fmt.Errorf("%d bytes", len(got))
		}
		return nil
	}},
	{"U+FDFA, NFKCCasefold.Apply", func(n int) string { return repeat("\ufdfa", n/18+1) }, func(text string) error {
		if got := identifier.NFKCCasefold.Apply(text); len(got) < 5*len(text) {
			return fmt.Errorf("%d bytes", len(got))
		}
		return nil
	}},
	{"expanding characters, Skeleton", func(n int) string { return repeat("\u2474\ufdfa\u33d0\u2161", n/4+1) }, func(text string) error {
		if got := identifier.Latest().Skeleton(text); got == "" || got == text {
			return fmt.Errorf("a skeleton of %d bytes", len(got))
		}
		return nil
	}},
	{"a joiner after a run of marks (A2, B)", func(n int) string { return "\u0915\u094d" + repeat("\u0301", n) + "\u200d" }, func(text string) error {
		identifier.JoinerPermitted(text, len(text)-3)
		return nil
	}},
	{"joiners between joining letters (A1)", func(n int) string { return repeat("\u0628\u200c", n/2) + "\u0628" }, func(text string) error {
		// A joiner is a Continue character of no profile on a host of Unicode 15.0, so each is
		// asked of the context alone, as a profile would after a Continue character.
		for at := 2; at < len(text); at += 5 {
			if !identifier.JoinerPermitted(text, at) {
				return fmt.Errorf("the joiner at %d is out of context", at)
			}
		}
		return nil
	}},
	{"a long identifier, Violation", func(n int) string { return repeat("a\u00e9", n/2) }, func(text string) error {
		if v, ok := (identifier.Profile{}).Violation(text); ok {
			return fmt.Errorf("%v", v)
		}
		return nil
	}},
	{"different Han, RestrictionLevel", func(n int) string { return han(n) }, func(text string) error {
		if got := identifier.Latest().RestrictionLevel(text); got != identifier.SingleScript {
			return fmt.Errorf("%v", got)
		}
		return nil
	}},
	{"different Han, Scripts and RestrictedCharacter", func(n int) string { return han(n) }, func(text string) error {
		if got := identifier.Latest().Scripts(text); len(got) != 1 {
			return fmt.Errorf("%v", got)
		}
		identifier.Latest().RestrictedCharacter(text, identifier.Profile{})
		return nil
	}},
	{"names, FirstCollision", func(n int) string { return han(n) }, func(text string) error {
		names := make([]string, 0, len(text)/3)
		for i := 0; i < len(text)/3; i++ {
			names = append(names, "n"+strconv.Itoa(i))
		}
		if c, ok := identifier.Latest().FirstCollision(names); ok {
			return fmt.Errorf("%v", c)
		}
		return nil
	}},
	{"a run of U+16127 that composes backward, NFKCCasefold.Apply", func(n int) string { return "a" + repeat("\U00016127", n) }, func(text string) error {
		if got := identifier.NFKCCasefold.Apply(text); len(got) < len(text)/2 {
			return fmt.Errorf("%d bytes", len(got))
		}
		return nil
	}},
	{"a run of U+0F81, NFKCCasefold.Apply", func(n int) string { return "a" + repeat("\u0f81", n) }, func(text string) error {
		if got := identifier.NFKCCasefold.Apply(text); len(got) < len(text) {
			return fmt.Errorf("%d bytes", len(got))
		}
		return nil
	}},
	{"a run of U+0F81, NFKD.Apply", func(n int) string { return "a" + repeat("\u0f81", n) }, func(text string) error {
		if got := identifier.NFKD.Apply(text); len(got) <= len(text) {
			return fmt.Errorf("%d bytes", len(got))
		}
		return nil
	}},
	{"a run of Hangul vowels, NFC.Apply", func(n int) string { return "\u1100" + repeat("\u1161", n) }, func(text string) error {
		if got := identifier.NFC.Apply(text); len(got) != len(text)-3 {
			return fmt.Errorf("%d bytes", len(got))
		}
		return nil
	}},
	{"a run of U+0B3E, NFKC.Apply", func(n int) string { return "\u0b47" + repeat("\u0b3e", n) }, func(text string) error {
		if got := identifier.NFKC.Apply(text); len(got) == 0 {
			return fmt.Errorf("no text")
		}
		return nil
	}},
	{"Parse of a run of U+1FAF, NFKC_CASEFOLD", func(n int) string { return "a" + repeat("\u1faf", min(n, 8191)) }, parseUnderFolding},
	// A run of marks past 30 is refused, so the longest runs that a format puts in order are
	// U+1F82 and 30 of U+0344, and again.
	{"Parse of U+1F82 and 30 of U+0344, again and again, NFKC_CASEFOLD", func(n int) string {
		return repeat("\u1f82"+repeat("\u0344", 30), min(n, 8192)/31)
	}, parseUnderFolding},
	{"a long text no UTF-8", func(n int) string { return repeat("a\xff", n/2) }, func(text string) error {
		if (identifier.Standard).Valid(text) {
			return fmt.Errorf("valid")
		}
		identifier.NFC.Apply(text)
		return nil
	}},
}

// han is n different characters of the Han script, none a confusable of another.
func han(n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteRune(rune(0x4e00 + i%20000))
	}
	return b.String()
}

// measure is what one call allocates, the least of three: the bytes, which bound its peak, and the
// number of allocations. Both are the same on every run, which a time is not.
func measure(f func()) (bytes, mallocs uint64) {
	bytes = 1 << 62
	for range 3 {
		var before, after runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&before)
		f()
		runtime.ReadMemStats(&after)
		if got := after.TotalAlloc - before.TotalAlloc; got < bytes {
			bytes, mallocs = got, after.Mallocs-before.Mallocs
		}
	}
	return bytes, mallocs
}

// No question allocates more than in line with the text, whatever the text: each is asked of the
// text that should cost it the most, at two sizes, 16 times apart. The bytes that a call allocates,
// which bound its peak, are at most 100 times those of the text, and the allocations of the larger
// text are at most 20 times those of the smaller, with a few over. A time is no part of this: the
// benchmark measures it, and the README gives it.
func TestNoQuestionCostsMoreThanItsText(t *testing.T) {
	small, large := 1<<12, 1<<16
	if testing.Short() {
		small, large = 1<<10, 1<<14
	}
	for _, c := range costCases {
		var counts [2]uint64
		for i, n := range []int{small, large} {
			text := c.text(n)
			if err := c.ask(text); err != nil {
				t.Errorf("%s: %v", c.name, err)
				continue
			}
			bytes, mallocs := measure(func() { _ = c.ask(text) })
			counts[i] = mallocs
			if multiple := float64(bytes) / float64(len(text)); multiple > 100 {
				t.Errorf("%s: %d characters: %d bytes allocated for %d bytes of text: %.0f times", c.name, n, bytes, len(text), multiple)
			}
			t.Logf("%s: %d characters, %d bytes of text: %.1f times in bytes, %d allocations", c.name, n, len(text),
				float64(bytes)/float64(len(text)), mallocs)
		}
		if counts[1] > 20*counts[0]+100 {
			t.Errorf("%s: %d allocations for %d characters and %d for %d: more than in line with the text", c.name, counts[0], small, counts[1], large)
		}
	}
}

// The questions at the default length, at the upper bound and far past it, of the dearest text of
// each.
func BenchmarkDearest(b *testing.B) {
	for _, c := range costCases {
		for _, n := range []int{256, 2048, 65536, 1 << 20} {
			text := c.text(n)
			if err := c.ask(text); err != nil {
				b.Fatalf("%s: %v", c.name, err)
			}
			b.Run(fmt.Sprintf("%s/%d", c.name, n), func(b *testing.B) {
				b.SetBytes(int64(len(text)))
				b.ReportAllocs()
				for range b.N {
					_ = c.ask(text)
				}
			})
		}
	}
}

// norm cuts a run of characters that compose backward as it cuts a run of marks, and the dearest
// text is found by trying every such character after each kind of starter, under every form, at
// two lengths. No text costs more than 100 times its bytes in allocation, or more than 40
// allocations, whichever.
func TestNoRunThatNormCutsCostsMoreThanItsText(t *testing.T) {
	var candidates []rune
	var buf [utf8.UTFMax]byte
	for r := rune(0x300); r < 0x30000; r++ {
		n := utf8.EncodeRune(buf[:], r)
		if p := norm.NFC.Properties(buf[:n]); !p.BoundaryBefore() && p.CCC() == 0 {
			candidates = append(candidates, r)
		}
	}
	candidates = append(candidates, 0x0f81, 0x0b3e, 0x1161, 0x11a8, 0x16127)
	if len(candidates) < 20 {
		t.Fatalf("%d characters that compose backward", len(candidates))
	}
	forms := []identifier.Normalization{identifier.NFC, identifier.NFD, identifier.NFKC, identifier.NFKD, identifier.NFKCCasefold}
	const length = 1024
	var dearest float64
	var dearestName string
	for _, c := range candidates {
		for _, starter := range []string{"a", "େ", "ᄀ", "\U00016121"} {
			text := starter + strings.Repeat(string(c), length)
			for _, form := range forms {
				bytes, mallocs := measure(func() { _ = form.Apply(text) })
				multiple := float64(bytes) / float64(len(text))
				if multiple > dearest {
					dearest, dearestName = multiple, fmt.Sprintf("%v of %q and %d of %U", form, starter, length, c)
				}
				if multiple > 100 || mallocs > 40 {
					t.Errorf("%v of %q and %d of %U: %.0f times in bytes, %d allocations", form, starter, length, c, multiple, mallocs)
				}
			}
		}
	}
	t.Logf("%d characters tried; the dearest in memory is %s: %.1f times", len(candidates), dearestName, dearest)
}
