package identifier_test

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"unicode"

	identifier "github.com/ltr8-io/ltr8-unicode-identifier-go"
)

// This file reads the Unicode data files of the hub's ucd/ a second time, in its own words and not
// the generator's, and holds every question of the library to them over every code point.

// A row is one line of a data file: a range, and its fields.
type row struct {
	lo, hi int
	fields []string
}

// readRows reads the rows of a data file of ucd/<version>/. The ranges are of code points; a line
// may also be of a sequence of them, which is not a range and which this reader leaves to the
// caller as lo = hi = -1 and its fields.
func readRows(t testing.TB, version, name string) []row {
	t.Helper()
	dir := hubDirectory(t, hubName, hubVariable)
	file, err := os.Open(filepath.Join(dir, "ucd", version, name))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var rows []row
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1<<20), 1<<20)
	for scanner.Scan() {
		line := strings.TrimPrefix(scanner.Text(), "\xef\xbb\xbf")
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = line[:i]
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.Split(line, ";")
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
		}
		r := row{fields: parts[1:]}
		first, last, isRange := strings.Cut(parts[0], "..")
		if !isRange {
			last = first
		}
		lo, err1 := strconv.ParseUint(first, 16, 32)
		hi, err2 := strconv.ParseUint(last, 16, 32)
		if err1 != nil || err2 != nil {
			r.lo, r.hi = -1, -1
			r.fields = parts
		} else {
			r.lo, r.hi = int(lo), int(hi)
		}
		rows = append(rows, r)
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	return rows
}

// property is a map of every code point to the value of its rows' first field, or "" for none.
func property(t testing.TB, version, name string) []string {
	t.Helper()
	values := make([]string, unicode.MaxRune+1)
	for _, r := range readRows(t, version, name) {
		for c := r.lo; c <= r.hi && c >= 0; c++ {
			values[c] = r.fields[0]
		}
	}
	return values
}

// holds is the set of code points that a data file of Prop; lines lists.
func holds(t testing.TB, version, name, prop string) []bool {
	t.Helper()
	set := make([]bool, unicode.MaxRune+1)
	for _, r := range readRows(t, version, name) {
		if len(r.fields) > 0 && r.fields[0] == prop {
			for c := r.lo; c <= r.hi && c >= 0; c++ {
				set[c] = true
			}
		}
	}
	return set
}

// hostAssigned says which code points the Go running the tests assigns: those that the host's
// DerivedGeneralCategory.txt does not list as Cn. The file of the host's version is in the hub, but
// for 15.1 and 16.0, which no Go holds.
func hostAssigned(t testing.TB) []bool {
	t.Helper()
	cat := property(t, identifier.HostVersion().String()+".0", "DerivedGeneralCategory.txt")
	out := make([]bool, len(cat))
	for i, c := range cat {
		out[i] = c != "" && c != "Cn"
	}
	return out
}

// theDerivedVersion is the directory of ucd/ that holds the host's derived properties: its own
// where the hub has them, and the newest otherwise, which is read over the code points the host
// assigns.
func theDerivedVersion() string {
	if identifier.HostVersion() == identifier.V15_0 {
		return "15.0.0"
	}
	return "18.0.0"
}

func mismatches(t *testing.T, name string, want func(r rune) bool, got func(r rune) bool, assigned []bool) {
	t.Helper()
	bad := 0
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if !assigned[r] || want(r) == got(r) {
			continue
		}
		if bad++; bad <= 10 {
			t.Errorf("%s(U+%04X) = %v, the file says %v", name, r, got(r), want(r))
		}
	}
	if bad > 10 {
		t.Errorf("%s: %d code points differ in all", name, bad)
	}
}

// The properties of UAX #31 and the default ignorables, over every code point the host assigns,
// against the file of DerivedCoreProperties.txt.
func TestCorePropertiesAgainstTheFile(t *testing.T) {
	assigned := hostAssigned(t)
	version := theDerivedVersion()
	for _, c := range []struct {
		name string
		prop string
		got  func(rune) bool
	}{
		{"IsIDStart", "ID_Start", identifier.IsIDStart},
		{"IsIDContinue", "ID_Continue", identifier.IsIDContinue},
		{"IsXIDStart", "XID_Start", identifier.IsXIDStart},
		{"IsXIDContinue", "XID_Continue", identifier.IsXIDContinue},
		{"IsDefaultIgnorable", "Default_Ignorable_Code_Point", identifier.IsDefaultIgnorable},
	} {
		set := holds(t, version, "DerivedCoreProperties.txt", c.prop)
		mismatches(t, c.name, func(r rune) bool { return set[r] }, c.got, assigned)
	}
}

func TestWhiteSpaceAgainstTheFile(t *testing.T) {
	all := make([]bool, unicode.MaxRune+1)
	for i := range all {
		all[i] = true
	}
	for _, c := range []struct {
		name, prop string
		got        func(rune) bool
	}{
		{"IsWhitespace", "White_Space", identifier.IsWhitespace},
		{"IsPatternWhitespace", "Pattern_White_Space", identifier.IsPatternWhitespace},
	} {
		set := holds(t, "18.0.0", "PropList.txt", c.prop)
		mismatches(t, c.name, func(r rune) bool { return set[r] }, c.got, all)
	}
}

// A fraction of the properties of the library asks the newest data, narrowed to what the host
// assigns: these tests hold that the table and the narrowing are right, with the host's assignment
// read from its own DerivedGeneralCategory.txt.
func TestScriptAgainstTheFile(t *testing.T) {
	assigned := hostAssigned(t)
	scripts := map[rune]string{}
	for _, r := range readRows(t, "18.0.0", "Scripts.txt") {
		for c := r.lo; c <= r.hi && c >= 0; c++ {
			scripts[rune(c)] = r.fields[0]
		}
	}
	bad := 0
	for r := rune(0); r <= unicode.MaxRune; r++ {
		want := "Unknown"
		if assigned[r] {
			want = scripts[r]
			if want == "" {
				want = "Unknown"
			}
		}
		if got := string(identifier.ScriptOf(r)); got != want {
			if bad++; bad <= 10 {
				t.Errorf("ScriptOf(U+%04X) = %s, want %s", r, got, want)
			}
		}
	}
	if bad > 10 {
		t.Errorf("%d differ in all", bad)
	}
}

func TestIdentifierStatusAgainstTheFiles(t *testing.T) {
	for _, v := range identifier.Versions() {
		set := make([]bool, unicode.MaxRune+1)
		for _, r := range readRows(t, v.String()+".0", "IdentifierStatus.txt") {
			if r.lo >= 0 {
				for c := r.lo; c <= r.hi; c++ {
					set[c] = true
				}
			}
		}
		u := identifier.Of(v)
		all := make([]bool, len(set))
		for i := range all {
			all[i] = true
		}
		mismatches(t, "IsIdentifierAllowed of "+v.String(), func(r rune) bool { return set[r] }, u.IsIdentifierAllowed, all)
	}
}

func TestVersionDirectoriesExist(t *testing.T) {
	for _, v := range identifier.Versions() {
		if _, err := os.Stat(filepath.Join(hubDirectory(t, hubName, hubVariable), "ucd", v.String()+".0")); err != nil {
			t.Error(err)
		}
	}
}
