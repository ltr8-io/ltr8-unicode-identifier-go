package identifier

import (
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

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
