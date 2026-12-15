package identifier_test

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	identifier "github.com/ltr8-io/ltr8-unicode-identifier-go"
)

// A normalizationLine is a line of NormalizationTest.txt: five columns of code points, as texts.
type normalizationLine [5]string

func hexText(t testing.TB, field string) string {
	t.Helper()
	var b strings.Builder
	for _, h := range strings.Fields(field) {
		n, err := strconv.ParseUint(h, 16, 32)
		if err != nil {
			t.Fatal(err)
		}
		b.WriteRune(rune(n))
	}
	return b.String()
}

// readNormalizationTest reads the file of Unicode's own cases for the host's version.
func readNormalizationTest(t testing.TB) []normalizationLine {
	t.Helper()
	name := "17.0.0"
	if identifier.HostVersion() == identifier.V15_0 {
		name = "15.0.0"
	}
	file, err := os.Open(filepath.Join(hubDirectory(t, hubName, hubVariable), "..", "..", "unicode", name, "NormalizationTest.txt"))
	if err != nil {
		t.Fatalf("%v: scripts/fetch-references.sh fetches it", err)
	}
	defer file.Close()
	var lines []normalizationLine
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" || line[0] == '#' || line[0] == '@' {
			continue
		}
		fields := strings.Split(line, ";")
		if len(fields) < 5 {
			t.Fatalf("a line of %d fields", len(fields))
		}
		var l normalizationLine
		for i := range l {
			l[i] = hexText(t, fields[i])
		}
		lines = append(lines, l)
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	return lines
}

// Unicode's invariants of NormalizationTest.txt, for each of the four forms: the columns that a
// form maps to each other, and that it leaves as they are.
func TestTheFormsAgainstNormalizationTest(t *testing.T) {
	lines := readNormalizationTest(t)
	if len(lines) < 19000 {
		t.Fatalf("%d lines, which is too few for the file", len(lines))
	}
	// The columns each form sends to: c2 = NFC(c1) = NFC(c2) = NFC(c3), c4 = NFC(c4) = NFC(c5), and
	// so on.
	want := map[identifier.Normalization][5]int{
		identifier.NFC:  {1, 1, 1, 3, 3},
		identifier.NFD:  {2, 2, 2, 4, 4},
		identifier.NFKC: {3, 3, 3, 3, 3},
		identifier.NFKD: {4, 4, 4, 4, 4},
	}
	bad := 0
	for n, l := range lines {
		for form, columns := range want {
			for i, column := range columns {
				text, expected := l[i], l[column]
				if got := form.Apply(text); got != expected {
					if bad++; bad <= 10 {
						t.Errorf("line %d: %s.Apply(column %d) = %+q, want %+q", n, form, i+1, got, expected)
					}
				}
				if !form.IsNormalized(expected) {
					if bad++; bad <= 10 {
						t.Errorf("line %d: %s.IsNormalized(%+q) is false", n, form, expected)
					}
				}
				if form.IsNormalized(text) != (text == expected) {
					if bad++; bad <= 10 {
						t.Errorf("line %d: %s.IsNormalized(column %d) is wrong", n, form, i+1)
					}
				}
			}
		}
	}
	if bad > 10 {
		t.Errorf("%d differ in all", bad)
	}
}

// reference makes a text of one starter and a mark list, by construction: marks of class 220 and of
// class 230, in an order that is not the canonical one.
func markRun(count int) (text string, ordered string) {
	var in, out strings.Builder
	// Alternate U+0301 (230) and U+0316 (220), so that the canonical order puts the 220s first.
	lower, upper := 0, 0
	for i := 0; i < count; i++ {
		if i%2 == 0 {
			in.WriteString("\u0301")
			upper++
		} else {
			in.WriteString("\u0316")
			lower++
		}
	}
	out.WriteString(strings.Repeat("\u0316", lower))
	out.WriteString(strings.Repeat("\u0301", upper))
	return in.String(), out.String()
}

// A run of marks of any length is in the form UAX #15 says, past the 30 that norm cuts a run after.
func TestALongRunOfMarksIsUAX15(t *testing.T) {
	for _, count := range []int{1, 2, 29, 30, 31, 32, 33, 60, 61, 62, 100, 1000} {
		in, ordered := markRun(count)
		upper := strings.Count(ordered, "\u0301")
		checks := []struct {
			form identifier.Normalization
			text string
			want string
		}{
			{identifier.NFD, "a" + in, "a" + ordered},
			{identifier.NFKD, "a" + in, "a" + ordered},
			{identifier.NFC, "a" + in, "\u00e1" + strings.Replace(ordered, "\u0301", "", 1)},
			{identifier.NFKC, "a" + in, "\u00e1" + strings.Replace(ordered, "\u0301", "", 1)},
			{identifier.NFC, "\u00e1" + in, "\u00e1" + strings.Replace(ordered, "\u0301", "", 1) + "\u0301"},
			// A starter after the run is not touched, and the run before it is judged alone.
			{identifier.NFD, "a" + in + "b" + in, "a" + ordered + "b" + ordered},
			// A composed letter in the run is taken apart, whatever its place.
			{identifier.NFD, "a" + in + "\u00e9", "a" + ordered + "e\u0301"},
		}
		if upper == 0 {
			continue
		}
		for _, c := range checks {
			if c.form == identifier.NFC && strings.HasPrefix(c.text, "\u00e1") {
				c.want = "\u00e1" + ordered
			}
			if got := c.form.Apply(c.text); got != c.want {
				t.Errorf("%d marks, %s.Apply: got %d bytes, want %d", count, c.form, len(got), len(c.want))
			}
			if got := c.form.Apply(c.want); got != c.want {
				t.Errorf("%d marks, %s.Apply is not idempotent", count, c.form)
			}
			if !c.form.IsNormalized(c.want) {
				t.Errorf("%d marks, %s.IsNormalized(its own answer) is false", count, c.form)
			}
		}
	}
}

// A U+034F that the text holds is kept, and one that norm adds is not in the answer.
func TestACombiningGraphemeJoinerIsKept(t *testing.T) {
	in, ordered := markRun(40)
	for _, text := range []string{"a\u034f" + in, "a" + in + "\u034f", "a\u034f\u034f"} {
		got := identifier.NFD.Apply(text)
		if strings.Count(got, "\u034f") != strings.Count(text, "\u034f") {
			t.Errorf("NFD of %d bytes has %d U+034F, the text %d", len(text), strings.Count(got, "\u034f"), strings.Count(text, "\u034f"))
		}
	}
	if got := identifier.NFD.Apply("a" + in); got != "a"+ordered {
		t.Error("a run of 40 marks is not in order")
	}
}

// A form that is only the folding of A to Z asks of each letter.
func TestAsciiCasefoldIsAskedOfEveryLetter(t *testing.T) {
	for c := rune(0); c < 0x80; c++ {
		text := "x" + string(c)
		upper := 'A' <= c && c <= 'Z'
		if got := identifier.ASCIICasefold.IsNormalized(text); got == upper {
			t.Errorf("IsNormalized(%q) = %v", text, got)
		}
		want := text
		if upper {
			want = "x" + string(c+'a'-'A')
		}
		if got := identifier.ASCIICasefold.Apply(text); got != want {
			t.Errorf("Apply(%q) = %q, want %q", text, got, want)
		}
	}
	if identifier.ASCIICasefold.Apply("\u00c9\u212a") != "\u00c9\u212a" {
		t.Error("ASCII_CASEFOLD folded a letter that is not of A to Z")
	}
}
