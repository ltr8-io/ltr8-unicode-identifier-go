package identifier_test

import (
	"strings"
	"testing"

	identifier "github.com/ltr8-io/ltr8-unicode-identifier-go"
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
		{"16 bytes of ASCII", plain, "abcdefghijklmnop", true},
		{"16 bytes of ASCII, refused at the end", plain, "abcdefghijklmno!", false},
		{"256 bytes of ASCII, the default limit", plain, strings.Repeat("a", 256), true},
		{"2048 bytes of accented letters, the upper bound", plain, strings.Repeat("\u00e9", 1024), true},
		{"2040 bytes to be composed", plain, strings.Repeat("e\u0301", 680), true},
		{"U+FDFA, NFKC, 255 bytes, refused", compat, strings.Repeat("\ufdfa", 85), false},
		{"U+FDFA, NFKC, 2046 bytes, refused", compat, strings.Repeat("\ufdfa", 682), false},
		{"U+FDFA, NFKC_CASEFOLD, 2046 bytes, refused", folding, strings.Repeat("\ufdfa", 682), false},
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
