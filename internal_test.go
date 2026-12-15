package identifier

import (
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// ownForm is the library's own answer past 30 marks, and it is held here to Unicode's own cases and
// to norm's wherever norm cuts nothing, for texts of every kind, so that it is right where norm
// cannot say.
func TestOwnFormAgainstNormalizationTest(t *testing.T) {
	name := "17.0.0"
	if HostVersion() == V15_0 {
		name = "15.0.0"
	}
	data, err := os.ReadFile(filepath.Join(".references", "unicode", name, "NormalizationTest.txt"))
	if err != nil {
		t.Fatalf("%v: scripts/fetch-references.sh fetches it", err)
	}
	checked := 0
	for _, line := range strings.Split(string(data), "\n") {
		if line == "" || line[0] == '#' || line[0] == '@' {
			continue
		}
		fields := strings.Split(line, ";")
		var text [5]string
		for i := range text {
			var b strings.Builder
			for _, h := range strings.Fields(fields[i]) {
				var n rune
				for _, c := range h {
					n = n<<4 + rune(strings.IndexRune("0123456789ABCDEF", c))
				}
				b.WriteRune(n)
			}
			text[i] = b.String()
		}
		columns := map[norm.Form][5]int{
			norm.NFC: {1, 1, 1, 3, 3}, norm.NFD: {2, 2, 2, 4, 4}, norm.NFKC: {3, 3, 3, 3, 3}, norm.NFKD: {4, 4, 4, 4, 4},
		}
		for form, to := range columns {
			for i := range text {
				if got := ownForm(form, text[i]); got != text[to[i]] {
					t.Fatalf("ownForm(%v, %+q) = %+q, want %+q", form, text[i], got, text[to[i]])
				}
			}
		}
		checked++
	}
	if checked < 19000 {
		t.Fatalf("%d lines", checked)
	}
}

// A text of random characters of every class is the same in ownForm as in norm, where norm cuts
// none: the texts are short enough that it cannot.
func TestOwnFormAgainstNormOnRandomTexts(t *testing.T) {
	pool := []rune{'a', 'e', 'A', 'z', 0xe9, 0x1e09, 0x1ea1, 0x0301, 0x0300, 0x0316, 0x0323, 0x0327, 0x0345, 0x05b0, 0x0653,
		0x093c, 0x094d, 0x0e38, 0x1100, 0x1161, 0x11a8, 0xac00, 0xac01, 0xfb1d, 0x2126, 0x212b, 0xfdfa, 0x00bd, 0x01c4, 0x1d15e,
		0x2f800, 0x034f, 0x0344, 0x0f73, 0x0f75, 0x0f81, 0x1e9b, 0x0307}
	rng := rand.New(rand.NewSource(1))
	for n := 0; n < 20000; n++ {
		var b strings.Builder
		for i, length := 0, rng.Intn(14); i < length; i++ {
			b.WriteRune(pool[rng.Intn(len(pool))])
		}
		text := b.String()
		for _, form := range []norm.Form{norm.NFC, norm.NFD, norm.NFKC, norm.NFKD} {
			if want, got := form.String(text), ownForm(form, text); got != want {
				t.Fatalf("ownForm(%v, %+q) = %+q, norm gives %+q", form, text, got, want)
			}
		}
	}
}

// oldPair is norm's own answer for a pair, which the table is read from and is held to.
func oldPair(first, second rune) (rune, bool) {
	var in [2 * utf8.UTFMax]byte
	n := utf8.EncodeRune(in[:], second)
	if norm.NFC.Properties(in[:n]).BoundaryBefore() {
		return 0, false
	}
	m := utf8.EncodeRune(in[:], first)
	n = utf8.EncodeRune(in[m:], second)
	var buf [2 * utf8.UTFMax]byte
	out := norm.NFC.Append(buf[:0], in[:m+n]...)
	c, size := utf8.DecodeRune(out)
	if size == len(out) && !isInvalidByte(c, size) {
		return c, true
	}
	return 0, false
}

func TestTheCompositionsAreWhatNormMakes(t *testing.T) {
	tab := compositions()
	if len(tab) < 900 {
		t.Fatalf("%d compositions", len(tab))
	}
	firsts := map[rune]bool{}
	seconds := map[rune]bool{}
	for _, c := range tab {
		firsts[rune(c.key>>32)] = true
		seconds[rune(c.key&0xffffffff)] = true
	}
	for r := rune(0x41); r < 0x30000; r += 61 {
		firsts[r] = true
	}
	var in [4]byte
	for r := rune(0x300); r < 0x30000; r++ {
		n := utf8.EncodeRune(in[:], r)
		if !norm.NFC.Properties(in[:n]).BoundaryBefore() && norm.NFD.IsNormal(in[:n]) {
			seconds[r] = true
		}
	}
	bad := 0
	for f := range firsts {
		if !norm.NFD.IsNormal(append([]byte(nil), string(f)...)) {
			continue
		}
		for s := range seconds {
			x, ok1 := oldPair(f, s)
			y, ok2 := composePair(f, s)
			if x != y || ok1 != ok2 {
				bad++
				if bad < 5 {
					t.Logf("%U %U: %U %v / %U %v", f, s, x, ok1, y, ok2)
				}
			}
		}
	}
	if bad > 0 {
		t.Errorf("%d pairs differ", bad)
	}
}

// A byte that is no UTF-8 ends what a character composes with, as norm has it, so that the
// character before it and the mark after it stay apart.
func TestOwnFormComposesNothingAcrossABadByte(t *testing.T) {
	for _, text := range []string{"e\xff\u0301", "\xffe\u0301", "e\u0301\xff\u0301", "\u1100\xff\u1161", "e\xc3\u0301", "e\u0301\xed\xa0\x80\u0301"} {
		for _, f := range []norm.Form{norm.NFC, norm.NFD, norm.NFKC, norm.NFKD} {
			if got, want := ownForm(f, text), f.String(text); got != want {
				t.Errorf("ownForm(%v, %q) = %q, norm makes %q", f, text, got, want)
			}
		}
	}
	if got := ownForm(norm.NFC, "e\xff\u0301"); got != "e\xff\u0301" {
		t.Errorf("%q", got)
	}
}

// A byte that is part of no character is a character of its own to every form: the text on either
// side of it is put in the form for itself. norm takes a lead octet of F0 to F7 that begins no
// character for the first of four, and leaves the mark after it as it was.
func TestAnOctetOfNoCharacterIsACharacterOfItsOwn(t *testing.T) {
	forms := map[Normalization]norm.Form{NFC: norm.NFC, NFD: norm.NFD, NFKC: norm.NFKC, NFKD: norm.NFKD}
	// Characters that a form changes: a singleton, a pair that composes, a compatibility form, a
	// Hangul pair, a mark out of order and a mark that casefolds.
	changed := []string{"\u0340", "\u0344", "\u00c5", "\u1e9b\u0323", "a\u0301", "\u1100\u1161", "a\u0323\u0301", "\ufb01", "\u2126"}
	checked := 0
	for lead := 0x80; lead <= 0xff; lead++ {
		for _, c := range changed {
			for _, before := range []string{"", "d", "d\u0301", "\u1100"} {
				for _, between := range []string{"", "\x90", "\x90\x80", "\x80\x80\x80"} {
					text := before + string([]byte{byte(lead)}) + between + c
					for n, f := range forms {
						// Each run of well-formed text on its own, and each stray octet as it is.
						var want strings.Builder
						run := 0
						for i := 0; i < len(text); {
							r, size := utf8.DecodeRuneInString(text[i:])
							if r == utf8.RuneError && size == 1 {
								want.WriteString(f.String(text[run:i]))
								want.WriteByte(text[i])
								run = i + 1
							}
							i += size
						}
						want.WriteString(f.String(text[run:]))
						got := n.Apply(text)
						if got != want.String() {
							t.Fatalf("%v of %q is %q, want %q", n, text, got, want.String())
						}
						if utf8.ValidString(text) {
							continue
						}
						if n.IsNormalized(text) != (got == text) {
							t.Fatalf("%v.IsNormalized(%q) is not whether Apply leaves it", n, text)
						}
						checked++
					}
				}
			}
		}
	}
	if checked < 10000 {
		t.Errorf("%d texts", checked)
	}
	// The case that was found: NFC of a mark that follows an octet that begins no character.
	if NFC.IsNormalized("d\xf0\u0340") || NFC.Apply("d\xf0\u0340") != "d\xf0\u0300" {
		t.Errorf("%q", NFC.Apply("d\xf0\u0340"))
	}
	if got := NFKCCasefold.Apply("d\xf0\u0340"); got != "d\xf0\u0300" {
		t.Errorf("%q", got)
	}
	// A well-formed character that follows is judged as it is.
	if !NFC.IsNormalized("d\xf0\u0300") || !NFD.IsNormalized("\xf0\u0300") {
		t.Error("a normalized text after an octet of no character is refused")
	}
}
