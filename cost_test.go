package identifier_test

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	identifier "github.com/ltr8-io/ltr8-unicode-identifier-go"
)

// A costCase is a question asked of the text that should cost it the most, with the check of its
// answer: the answer is judged before the time is taken, since a call that gives up early is fast.
type costCase struct {
	name string
	text func(n int) string // A text of n characters.
	ask  func(text string) error
}

func repeat(s string, n int) string { return strings.Repeat(s, n) }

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
	{"a long text no UTF-8", func(n int) string { return repeat("a\xff", n/2) }, func(text string) error {
		if (identifier.Parser{}).Valid(text) {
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

// measure is the time and the bytes allocated of one call, the least of three.
func measure(f func()) (time.Duration, uint64) {
	least, bytes := time.Duration(1<<62), uint64(0)
	for range 3 {
		var before, after runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&before)
		start := time.Now()
		f()
		d := time.Since(start)
		runtime.ReadMemStats(&after)
		if d < least {
			least, bytes = d, after.TotalAlloc-before.TotalAlloc
		}
	}
	return least, bytes
}

// No question takes more than time in line with the text, and memory as a multiple of its bytes,
// whatever the text: each is asked of the text that should cost it the most, at two sizes, 16 times
// apart. The time grows no more than 40 times for a text 16 times larger (n log n gives about 20),
// and the bytes that a call allocates, which bound its peak, are at most 100 times those of the
// text.
func TestNoQuestionCostsMoreThanItsText(t *testing.T) {
	small, large := 1<<12, 1<<16
	if testing.Short() {
		small, large = 1<<10, 1<<14
	}
	for _, c := range costCases {
		var times [2]time.Duration
		for i, n := range []int{small, large} {
			text := c.text(n)
			if err := c.ask(text); err != nil {
				t.Errorf("%s: %v", c.name, err)
				continue
			}
			d, bytes := measure(func() { _ = c.ask(text) })
			times[i] = d
			if multiple := float64(bytes) / float64(len(text)); multiple > 100 {
				t.Errorf("%s: %d characters: %d bytes allocated for %d bytes of text: %.0f times", c.name, n, bytes, len(text), multiple)
			}
			t.Logf("%s: %d characters, %d bytes: %v, %.1f times in bytes", c.name, n, len(text), d, float64(bytes)/float64(len(text)))
		}
		if times[0] > 0 && times[1] > 40*times[0] && times[1] > 5*time.Millisecond {
			t.Errorf("%s: %v for %d characters and %v for %d: more than in line with the text", c.name, times[0], small, times[1], large)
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
