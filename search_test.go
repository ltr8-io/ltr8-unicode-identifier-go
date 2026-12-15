package identifier_test

import (
	"os"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"
	"unicode"
	"unicode/utf8"

	identifier "github.com/ltr8-io/ltr8-unicode-identifier-go"
)

// A question that the search asks of "a" and a run of one character.
type searched struct {
	name string
	ask  func(text string)
	text func(run string) string // The text of a run, "a" and the run where nil.
}

func textOf(q searched, run string) string {
	if q.text != nil {
		return q.text(run)
	}
	return "a" + run
}

func searchedQuestions() []searched {
	u := identifier.Runtime()
	parser := func(form identifier.Normalization) identifier.Parser {
		p, err := identifier.NewProfile(identifier.ProfileOptions{Normalization: form})
		if err != nil {
			panic(err)
		}
		q, err := identifier.NewParser(p, identifier.ParserOptions{MaxLength: identifier.UpperMaxLength})
		if err != nil {
			panic(err)
		}
		return q
	}
	nfkcCasefold := parser(identifier.NFKCCasefold)
	qs := []searched{
		{"Skeleton", func(t string) { u.Skeleton(t) }, nil},
		{"RestrictionLevel", func(t string) { u.RestrictionLevel(t) }, nil},
		{"Scripts", func(t string) { u.Scripts(t) }, nil},
		{"RestrictedCharacter", func(t string) { u.RestrictedCharacter(t, identifier.Profile{}) }, nil},
		{"Profile.Violation", func(t string) { _, _ = (identifier.Profile{}).Violation(t) }, nil},
		{"IdentifierEnd", func(t string) { (identifier.Profile{}).IdentifierEnd(t, 0) }, nil},
		{"JoinerPermitted", func(t string) { identifier.JoinerPermitted(t, len(t)-3) }, func(run string) string { return "\u0915\u094d" + run + "\u200d" }},
		{"Parse, NFKC_CASEFOLD", func(t string) { _, _ = nfkcCasefold.Parse(t) }, func(run string) string {
			r, size := utf8.DecodeRuneInString(run)
			return "a" + strings.Repeat(string(r), min(len(run)/size, 2047/size))
		}},
	}
	for _, form := range []identifier.Normalization{identifier.NFC, identifier.NFD, identifier.NFKC, identifier.NFKD, identifier.NFKCCasefold} {
		qs = append(qs, searched{form.String() + ".Apply", func(t string) { form.Apply(t) }, nil})
	}
	return qs
}

// What the README states of the dearest text of each question, in milliseconds a megabyte of
// text, by the Go that measured it. The search fails where it finds one dearer by a third, since a
// clock moves. A time is no part of any other test.
var statedDearest = map[string]map[string]float64{
	"go1.27": {
		"Skeleton": 138, "RestrictionLevel": 65.5, "Scripts": 63, "RestrictedCharacter": 5.7,
		"Profile.Violation": 69.5, "IdentifierEnd": 38, "JoinerPermitted": 18.3,
		"NFC.Apply": 58.7, "NFD.Apply": 51, "NFKC.Apply": 121, "NFKD.Apply": 111.3, "NFKC_CASEFOLD.Apply": 122.3,
	},
	"go1.26": {
		"Skeleton": 156, "RestrictionLevel": 56.7, "Scripts": 55.7, "RestrictedCharacter": 6,
		"Profile.Violation": 66.3, "IdentifierEnd": 38, "JoinerPermitted": 18.3,
		"NFC.Apply": 70.5, "NFD.Apply": 63.3, "NFKC.Apply": 133.3, "NFKD.Apply": 125.7, "NFKC_CASEFOLD.Apply": 150.3,
	},
}

// TestSearchTheDearestText is the search that the README's cost tables come from. It is run by
// hand, since it reads a clock and takes minutes:
//
//	LTR8_SEARCH=1 go test -run TestSearchTheDearestText -v -timeout 1h
//
// LTR8_QUESTION=Parse asks only the questions whose name holds it.
//
// Each question is asked of "a" and a run of every character, at 2,048 characters. The 200 dearest
// of each are asked again at 65,536, and the 24 dearest of those at a million characters, which
// gives the table.
func TestSearchTheDearestText(t *testing.T) {
	if os.Getenv("LTR8_SEARCH") == "" {
		t.Skip("run by hand with LTR8_SEARCH=1")
	}
	var chars []rune
	for r := rune(0x20); r < 0x30000; r++ {
		if r >= 0xd800 && r < 0xe000 {
			continue
		}
		if unicode.IsGraphic(r) || unicode.Is(unicode.Cf, r) {
			chars = append(chars, r)
		}
	}
	for r := rune(0xe0000); r < 0xe01f0; r++ {
		chars = append(chars, r)
	}
	chars = append(chars, 0x0f81, 0x16127, 0x0951, 0x0640)
	timed := func(ask func(string), text string) time.Duration {
		best := time.Hour
		for range 3 {
			start := time.Now()
			ask(text)
			if d := time.Since(start); d < best {
				best = d
			}
		}
		return best
	}
	timeToo := os.Getenv("LTR8_SEARCH") != "memory"
	for _, q := range searchedQuestions() {
		searchMemory(t, q, chars)
		if !timeToo {
			continue
		}
		if only := os.Getenv("LTR8_QUESTION"); only != "" && !strings.Contains(q.name, only) {
			continue
		}
		type tried struct {
			r rune
			d time.Duration
		}
		var all []tried
		for _, r := range chars {
			all = append(all, tried{r, timed(q.ask, textOf(q, strings.Repeat(string(r), 2048)))})
		}
		sort.Slice(all, func(i, j int) bool { return all[i].d > all[j].d })
		// A time at 2,048 characters is noisy, so the 200 dearest are timed again at 65,536.
		all = all[:200]
		for i := range all {
			all[i].d = timed(q.ask, textOf(q, strings.Repeat(string(all[i].r), 1<<16)))
		}
		sort.Slice(all, func(i, j int) bool { return all[i].d > all[j].d })
		var dearest float64
		var dearestRune rune
		for _, c := range all[:24] {
			text := textOf(q, strings.Repeat(string(c.r), 1<<20))
			if q.name == "Parse, NFKC_CASEFOLD" {
				continue
			}
			d := timed(q.ask, text)
			d = min(d, timed(q.ask, text))
			bytes, _ := measure(func() { q.ask(text) })
			perMB := float64(d.Milliseconds()) * (1 << 20) / float64(len(text))
			t.Logf("%-22s U+%04X  %6.1f ms/MB  %5.1f times in bytes", q.name, c.r, perMB, float64(bytes)/float64(len(text)))
			if perMB > dearest {
				dearest, dearestRune = perMB, c.r
			}
		}
		if q.name == "Parse, NFKC_CASEFOLD" {
			for _, c := range all[:24] {
				t.Logf("%-22s U+%04X  %v for a text of up to 2,048 bytes", q.name, c.r, c.d)
			}
			continue
		}
		t.Logf("DEAREST %s: U+%04X at %.1f ms/MB", q.name, dearestRune, dearest)
		if stated, ok := statedDearest[runtime.Version()[:6]][q.name]; !ok {
			t.Errorf("%s: the README states no dearest (found %.1f ms/MB)", q.name, dearest)
		} else if dearest > stated*1.3 {
			t.Errorf("%s: U+%04X costs %.1f ms/MB, past the %.1f the README states", q.name, dearestRune, dearest, stated)
		}
	}
}

// What the README states of the dearest text of each question in memory, as a multiple of the
// text's bytes, which the Go does not change by more than a little: a call allocates the same
// bytes on every run. The search fails where it finds one dearer by a twentieth.
var statedMemory = map[string]float64{
	"Skeleton": 83.5, "Profile.Violation": 34.1, "NFC.Apply": 34.1, "NFD.Apply": 36.9,
	"NFKC.Apply": 66.5, "NFKD.Apply": 66.5, "NFKC_CASEFOLD.Apply": 75.7, "Parse, NFKC_CASEFOLD": 75,
}

// searchMemory asks every character at 512 characters, once, for the bytes the call allocates,
// which is the same on every run, and asks the three dearest again at 262,144 characters.
func searchMemory(t *testing.T, q searched, chars []rune) {
	type tried struct {
		r    rune
		mult float64
	}
	var all []tried
	for _, r := range chars {
		text := textOf(q, strings.Repeat(string(r), 512))
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		q.ask(text)
		runtime.ReadMemStats(&after)
		all = append(all, tried{r, float64(after.TotalAlloc-before.TotalAlloc) / float64(len(text))})
	}
	sort.Slice(all, func(i, j int) bool { return all[i].mult > all[j].mult })
	var dearest float64
	var dearestRune rune
	for _, c := range all[:3] {
		text := textOf(q, strings.Repeat(string(c.r), 1<<18))
		bytes, _ := measure(func() { q.ask(text) })
		mult := float64(bytes) / float64(len(text))
		t.Logf("%-22s U+%04X  %5.1f times in bytes, in memory", q.name, c.r, mult)
		if mult > dearest {
			dearest, dearestRune = mult, c.r
		}
	}
	t.Logf("DEAREST IN MEMORY %s: U+%04X at %.1f times", q.name, dearestRune, dearest)
	stated, ok := statedMemory[q.name]
	if !ok {
		if dearest > 0.5 {
			t.Errorf("%s: the README states no dearest in memory (found %.1f times)", q.name, dearest)
		}
		return
	}
	if dearest > stated*1.05 {
		t.Errorf("%s: U+%04X allocates %.1f times its bytes, past the %.1f the README states", q.name, dearestRune, dearest, stated)
	}
}
