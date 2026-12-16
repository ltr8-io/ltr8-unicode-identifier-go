package identifier_test

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"

	"golang.org/x/text/unicode/norm"

	identifier "ltr8.io/unicode-identifier"
)

// BenchmarkParse reads the texts that the README's table gives the time of. The answer of each is
// checked before the time is taken.
func BenchmarkParse(b *testing.B) {
	nfkc, _ := identifier.NewProfile(identifier.ProfileOptions{Normalization: identifier.NFKC})
	nfkcCasefold, _ := identifier.NewProfile(identifier.ProfileOptions{Normalization: identifier.NFKCCasefold})
	upper := identifier.ParserOptions{MaxLength: identifier.UpperMaxLength}
	plain, _ := identifier.NewParser(identifier.Profile{}, upper)
	compat, _ := identifier.NewParser(nfkc, upper)
	folding, _ := identifier.NewParser(nfkcCasefold, upper)
	for _, c := range []struct {
		name   string
		parser identifier.Parser
		text   string
		reads  bool
	}{
		{"16 code points of ASCII", plain, "abcdefghijklmnop", true},
		{"16 code points of ASCII, refused at the end", plain, "abcdefghijklmno!", false},
		{"256 code points of ASCII, the default limit", plain, strings.Repeat("a", 256), true},
		{"2048 accented letters, the upper bound", plain, strings.Repeat("\u00e9", 2048), true},
		{"2048 code points to be composed", plain, strings.Repeat("e\u0301", 1024), true},
		{"U+FDFA, NFKC, 256 code points, refused", compat, strings.Repeat("\ufdfa", 256), false},
		{"U+FDFA, NFKC, 2048 code points, refused", compat, strings.Repeat("\ufdfa", 2048), false},
		{"U+FDFA, NFKC_CASEFOLD, 2048 code points, refused", folding, strings.Repeat("\ufdfa", 2048), false},
		// U+16127 is assigned in Unicode 16.0, so a host before it refuses the text.
		{"a and 2047 times U+16127, NFKC_CASEFOLD, the dearest in time", folding, "a" + strings.Repeat("\U00016127", 2047), identifier.HostVersion() >= identifier.V16_0},
		// The value is over the greatest length, and the form is put on the whole text first.
		{"a and 8191 times U+16127, NFKC_CASEFOLD, the ceiling, refused", folding, "a" + strings.Repeat("\U00016127", 8191), false},
	} {
		if _, err := c.parser.Parse(c.text); (err == nil) != c.reads {
			b.Fatalf("%s: %v", c.name, err)
		}
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				sinkString, sinkError = c.parser.Parse(c.text)
			}
		})
	}
}

func BenchmarkProperties(b *testing.B) {
	u := identifier.Latest()
	for _, c := range []struct {
		name string
		f    func(r rune)
	}{
		{"IsXIDContinue", func(r rune) { sinkBool = identifier.IsXIDContinue(r) }},
		{"BidiClassOf", func(r rune) { sinkInt = int(identifier.BidiClassOf(r)) }},
		{"ScriptExtensions", func(r rune) { sinkInt = len(u.ScriptExtensions(r)) }},
		{"IsIdentifierAllowed", func(r rune) { sinkBool = u.IsIdentifierAllowed(r) }},
		{"JoiningTypeOf", func(r rune) { sinkInt = int(identifier.JoiningTypeOf(r)) }},
	} {
		b.Run(c.name, func(b *testing.B) {
			for i := range b.N {
				c.f(rune(0x4e00 + i&0xfff))
			}
		})
	}
}

// markClasses are n combining marks of different classes of at most 232, the highest first: one
// mark of each class that has one, from U+0315 of 232, U+0301 of 230 and U+0316 of 220 down.
func markClasses(n int) []rune {
	seen := map[uint8]rune{}
	for _, r := range []rune{0x315, 0x301, 0x316} {
		seen[norm.NFD.PropertiesString(string(r)).CCC()] = r
	}
	for r := rune(0x300); r < 0x30000; r++ {
		if c := norm.NFD.PropertiesString(string(r)).CCC(); c > 0 && c <= 232 {
			if _, ok := seen[c]; !ok {
				seen[c] = r
			}
		}
	}
	classes := slices.SortedFunc(maps.Keys(seen), func(a, b uint8) int { return int(b) - int(a) })
	marks := make([]rune, 0, n)
	for _, c := range classes[:n] {
		marks = append(marks, seen[c])
	}
	return marks
}

// descending is a letter and 8,191 marks in as many runs as there are marks given, each of one
// mark and of the class below the one before: the order that a form has most to reorder.
func descending(marks []rune) string {
	var b strings.Builder
	b.WriteByte('a')
	per := 8191 / len(marks)
	for i, m := range marks {
		n := per
		if i == len(marks)-1 {
			n = 8191 - per*(len(marks)-1)
		}
		b.WriteString(strings.Repeat(string(m), n))
	}
	return b.String()
}

// BenchmarkParseAtTheCeiling reads the dearest texts of the input ceiling, 8,192 code points, under
// every form: a letter and 8,191 marks in descending runs of 24 classes and of two, one that
// alternates two classes, and 8,192 letters of ASCII. The marks are what the form reorders, and the
// value of each is over the greatest length, so the read is refused after the form has been put on
// the text, which is the whole cost. The README states the times.
func BenchmarkParseAtTheCeiling(b *testing.B) {
	texts := []struct{ name, text string }{
		{"24 classes", descending(markClasses(24))},
		{"2 classes", descending(markClasses(2))},
		{"2 classes alternating", "a" + strings.Repeat("\u0315\u0316", 4095) + "\u0315"},
		{"ASCII", strings.Repeat("a", 8192)},
	}
	for _, form := range []identifier.Normalization{identifier.NFC, identifier.NFD, identifier.NFKC, identifier.NFKD,
		identifier.NFKCCasefold, identifier.ASCIICasefold, identifier.NoNormalization} {
		profile, err := identifier.NewProfile(identifier.ProfileOptions{Normalization: form})
		if err != nil {
			b.Fatal(err)
		}
		parser, err := identifier.NewParser(profile, identifier.ParserOptions{MaxLength: identifier.UpperMaxLength})
		if err != nil {
			b.Fatal(err)
		}
		for _, c := range texts {
			if n := len([]rune(c.text)); n != 8192 {
				b.Fatalf("%s: %d code points", c.name, n)
			}
			_, err := parser.Parse(c.text)
			var ce *identifier.ConstraintError
			if !errors.As(err, &ce) || ce.Constraint != identifier.MaxLength {
				b.Fatalf("%v, %s: %v, want a refusal by MAX_LENGTH", form, c.name, err)
			}
			b.Run(form.String()+"/"+c.name, func(b *testing.B) {
				b.ReportAllocs()
				for range b.N {
					sinkString, sinkError = parser.Parse(c.text)
				}
			})
		}
	}
}
