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
	upper := new(int64(identifier.UpperMaxLength))
	plain, _ := identifier.NewFormat(identifier.Options{MaxLength: upper})
	compat, _ := identifier.NewFormat(identifier.Options{Profile: nfkc, MaxLength: upper})
	folding, _ := identifier.NewFormat(identifier.Options{Profile: nfkcCasefold, MaxLength: upper})
	for _, c := range []struct {
		name   string
		parser *identifier.Format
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
		// Each U+1FAF is two code points in the form, so 1023 of them and a letter are read.
		{"a and 1023 times U+1FAF, NFKC_CASEFOLD, the dearest in time", folding, "a" + strings.Repeat("\u1faf", 1023), true},
		// The value is over the greatest length, and the form is put on the whole text first.
		{"a and 8191 times U+1FAF, NFKC_CASEFOLD, the ceiling, refused", folding, "a" + strings.Repeat("\u1faf", 8191), false},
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

// BenchmarkTheCountOfARefusedText is the cost of the count that a refusal for a length holds: a
// text of 8,192 code points, the input ceiling, refused for the greatest length of 2,048, by Parse,
// which counts the value whole, and by Valid, which counts no further than the bound. Octets that
// are no UTF-8 have no value, and are refused for their place before any length is counted.
func BenchmarkTheCountOfARefusedText(b *testing.B) {
	f, _ := identifier.NewFormat(identifier.Options{MaxLength: new(int64(identifier.UpperMaxLength))})
	for _, c := range []struct {
		name, text string
		count      bool // Whether Parse refuses it for its length.
	}{
		{"ASCII", strings.Repeat("a", 8192), true},
		{"two octets", strings.Repeat("\u00e9", 8192), true},
		{"three octets", strings.Repeat("\u4e00", 8192), true},
		{"four octets", strings.Repeat("\U0001D400", 8192), true},
		{"ill-formed octets", "a" + strings.Repeat("\xe2\x82", 8191), false},
	} {
		var ce *identifier.ConstraintError
		if _, err := f.Parse(c.text); errors.As(err, &ce) != c.count || c.count && ce.Count != 8192 || f.Valid(c.text) {
			b.Fatalf("%s: %v", c.name, err)
		}
		b.Run(c.name+", Parse", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				sinkString, sinkError = f.Parse(c.text)
			}
		})
		b.Run(c.name+", Valid", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				sinkBool = f.Valid(c.text)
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
// mark and of the class below the one before: the order that a form has most to reorder. A format
// refuses it for its run of marks.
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

// longestRuns is U+1F82 and 30 of U+0344, and so on again, to 8,192 code points: the groups are
// 31 code points, 264 of them and the first 8 of another. U+1F82 is a starter, so no run passes 30,
// and a form makes of each group 63 non-starters in a row to put in order.
func longestRuns() string {
	group := "\u1f82" + strings.Repeat("\u0344", 30)
	return strings.Repeat(group, 8192/31) + "\u1f82" + strings.Repeat("\u0344", 8192%31-1)
}

var forms = []identifier.Normalization{identifier.NFC, identifier.NFD, identifier.NFKC, identifier.NFKD,
	identifier.NFKCCasefold, identifier.ASCIICasefold, identifier.NoNormalization}

// atTheCeiling makes the format of a form, whose greatest length is the upper bound.
func atTheCeiling(b *testing.B, form identifier.Normalization) *identifier.Format {
	b.Helper()
	profile, err := identifier.NewProfile(identifier.ProfileOptions{Normalization: form})
	if err != nil {
		b.Fatal(err)
	}
	parser, err := identifier.NewFormat(identifier.Options{Profile: profile, MaxLength: new(int64(identifier.UpperMaxLength))})
	if err != nil {
		b.Fatal(err)
	}
	return parser
}

// BenchmarkParseAtTheCeiling reads texts of the input ceiling, 8,192 code points, that no limit
// refuses and that cost the most, under every form: U+1F82 and 30 of U+0344, again and again, whose
// runs of marks are the longest that a format puts in order; U+FDFA, 18 times as long in NFKC; a
// letter and 8,191 of U+1FAF, the dearest under NFKC_CASEFOLD; and 8,192 letters of ASCII. The
// value of each is over the greatest length, so the read is refused after the form has been put on
// the text, which is the whole cost. The README states the times.
func BenchmarkParseAtTheCeiling(b *testing.B) {
	texts := []struct{ name, text string }{
		{"U+1F82 and 30 of U+0344", longestRuns()},
		{"U+FDFA", strings.Repeat("\ufdfa", 8192)},
		{"a and U+1FAF", "a" + strings.Repeat("\u1faf", 8191)},
		{"ASCII", strings.Repeat("a", 8192)},
	}
	for _, form := range forms {
		parser := atTheCeiling(b, form)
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

// BenchmarkParseOfALongTextRefusedAtItsLastCharacter reads the dearest text that a format refuses
// for its characters and not its length: a value of the greatest length, 2,048 code points, refused
// at the last of them, where the form changed the text, so that the index into the text is found by
// putting O(log n) prefixes in the form. The texts are 2,047 of the jamo U+1112 U+1175 U+11A8,
// which the forms that compose put in U+D789, and "!"; and "a", 6,191 U+00AD and "!", of which
// NFKC_CASEFOLD deletes the U+00AD. The README states the times.
func BenchmarkParseOfALongTextRefusedAtItsLastCharacter(b *testing.B) {
	texts := []struct{ name, text string }{
		{"jamo and !", strings.Repeat("\u1112\u1175\u11a8", 2047) + "!"},
		{"a, U+00AD and !", strings.Repeat("a", 2000) + strings.Repeat("\u00ad", 6191) + "!"},
	}
	for _, form := range forms {
		parser := atTheCeiling(b, form)
		for _, c := range texts {
			composes := form == identifier.NFC || form == identifier.NFKC || form == identifier.NFKCCasefold
			if c.name == "jamo and !" && !composes || c.name != "jamo and !" && form != identifier.NFKCCasefold {
				// Only the forms that compose keep the value within 2,048, and only NFKC_CASEFOLD
				// deletes U+00AD.
				continue
			}
			_, err := parser.Parse(c.text)
			var se *identifier.SyntaxError
			if !errors.As(err, &se) || se.Rule != identifier.RuleNotIdentifierCharacter {
				b.Fatalf("%v, %s: %v, want a refusal by NOT_IDENTIFIER_CHARACTER", form, c.name, err)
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

// BenchmarkParseOfARunOfMarksRefused reads the texts that the ceiling's dearest used to be, a
// letter and 8,191 marks in descending runs of 24 classes and of two, and one that alternates two
// classes, each of which is refused now for its run of marks, whatever the form, at the first
// mark. It is the cost of finding the run, and of nothing else.
func BenchmarkParseOfARunOfMarksRefused(b *testing.B) {
	texts := []struct{ name, text string }{
		{"24 classes", descending(markClasses(24))},
		{"2 classes", descending(markClasses(2))},
		{"2 classes alternating", "a" + strings.Repeat("\u0315\u0316", 4095) + "\u0315"},
	}
	for _, form := range forms {
		parser := atTheCeiling(b, form)
		for _, c := range texts {
			if n := len([]rune(c.text)); n != 8192 {
				b.Fatalf("%s: %d code points", c.name, n)
			}
			_, err := parser.Parse(c.text)
			var le *identifier.LimitError
			if !errors.As(err, &le) || le.Limit != identifier.LimitMarksInARow || le.Index != 1 {
				b.Fatalf("%v, %s: %v, want a refusal by MARKS_IN_A_ROW at 1", form, c.name, err)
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
