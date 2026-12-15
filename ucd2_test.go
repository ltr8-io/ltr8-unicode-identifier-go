package identifier_test

import (
	"slices"
	"strings"
	"testing"
	"unicode"

	identifier "github.com/ltr8-io/ltr8-unicode-identifier-go"
	"golang.org/x/text/unicode/norm"
)

func allCodePoints() []bool {
	all := make([]bool, unicode.MaxRune+1)
	for i := range all {
		all[i] = true
	}
	return all
}

// The joining type, over every code point: ArabicShaping.txt lists it, and a character that it does
// not list is Transparent where it is a Mn, Me or Cf and NonJoining otherwise.
func TestJoiningTypeAgainstTheFile(t *testing.T) {
	assigned := hostAssigned(t)
	// The category is the host's: Joining_Type is the property's value for the host's version.
	category := property(t, identifier.HostVersion().String()+".0", "DerivedGeneralCategory.txt")
	listed := map[rune]string{}
	for _, r := range readRows(t, "18.0.0", "ArabicShaping.txt") {
		if r.lo >= 0 && len(r.fields) >= 2 {
			listed[rune(r.lo)] = r.fields[1]
		}
	}
	names := map[string]string{"U": "NON_JOINING", "C": "JOIN_CAUSING", "D": "DUAL_JOINING", "L": "LEFT_JOINING",
		"R": "RIGHT_JOINING", "T": "TRANSPARENT"}
	bad := 0
	for r := rune(0); r <= unicode.MaxRune; r++ {
		want := "NON_JOINING"
		if assigned[r] {
			if v, ok := listed[r]; ok {
				want = names[v]
			} else if c := category[r]; c == "Mn" || c == "Me" || c == "Cf" {
				want = "TRANSPARENT"
			}
		}
		if got := identifier.JoiningTypeOf(r).String(); got != want {
			if bad++; bad <= 10 {
				t.Errorf("JoiningTypeOf(U+%04X) = %s, want %s", r, got, want)
			}
		}
	}
	if bad > 0 {
		t.Errorf("%d differ", bad)
	}
}

// The class of a character is the file's of the newest version, but for the nine whose class an
// older version had, and the code points the host does not assign, whose class is of the @missing
// line that covers them.
func TestBidiClassAgainstTheFile(t *testing.T) {
	assigned := hostAssigned(t)
	rows := readRows(t, "18.0.0", "DerivedBidiClass.txt")
	class := make([]string, unicode.MaxRune+1)
	for i := range class {
		class[i] = "Left_To_Right"
	}
	// The @missing lines are comments to readRows, and are read here, in order: the later covers
	// the earlier.
	data := hubFile(t, "ucd/18.0.0/DerivedBidiClass.txt")
	for _, line := range strings.Split(data, "\n") {
		rest, ok := strings.CutPrefix(line, "# @missing: ")
		if !ok {
			continue
		}
		span, name, _ := strings.Cut(rest, "; ")
		lo, hi := parseSpan(t, span)
		for c := lo; c <= hi; c++ {
			class[c] = name
		}
	}
	assigned18 := make([]bool, len(class))
	category := property(t, "18.0.0", "DerivedGeneralCategory.txt")
	for i, c := range category {
		assigned18[i] = c != "" && c != "Cn"
	}
	listed := make([]string, len(class))
	for _, r := range rows {
		for c := r.lo; c <= r.hi && c >= 0; c++ {
			listed[c] = r.fields[0]
		}
	}
	older := map[rune]struct {
		before identifier.Version
		class  string
	}{
		0x1171E: {identifier.V16_0, "Nonspacing_Mark"}, 0x1D6C1: {identifier.V16_0, "Left_To_Right"},
		0x1D6FB: {identifier.V16_0, "Left_To_Right"}, 0x1D735: {identifier.V16_0, "Left_To_Right"},
		0x1D76F: {identifier.V16_0, "Left_To_Right"}, 0x1D7A9: {identifier.V16_0, "Left_To_Right"},
		0x1B3A: {identifier.V18_0, "Nonspacing_Mark"}, 0x1B3C: {identifier.V18_0, "Nonspacing_Mark"},
		0x1B42: {identifier.V18_0, "Nonspacing_Mark"},
	}
	long := map[string]string{"L": "Left_To_Right", "R": "Right_To_Left", "AL": "Arabic_Letter", "EN": "European_Number",
		"ES": "European_Separator", "ET": "European_Terminator", "AN": "Arabic_Number", "CS": "Common_Separator",
		"NSM": "Nonspacing_Mark", "BN": "Boundary_Neutral", "B": "Paragraph_Separator", "S": "Segment_Separator",
		"WS": "White_Space", "ON": "Other_Neutral", "LRE": "Left_To_Right_Embedding", "LRO": "Left_To_Right_Override",
		"RLE": "Right_To_Left_Embedding", "RLO": "Right_To_Left_Override", "PDF": "Pop_Directional_Format",
		"LRI": "Left_To_Right_Isolate", "RLI": "Right_To_Left_Isolate", "FSI": "First_Strong_Isolate", "PDI": "Pop_Directional_Isolate"}
	bad := 0
	for r := rune(0); r <= unicode.MaxRune; r++ {
		// A code point that 18.0 does not assign is listed by the file, with its default, where
		// that is not L. One that the host does not assign and 18.0 does has the default of the
		// @missing lines.
		want := class[r]
		if listed[r] != "" && (assigned[r] || !assigned18[r]) {
			want = listed[r]
		}
		if v, ok := long[want]; ok {
			want = v
		}
		if assigned[r] {
			if o, ok := older[r]; ok && identifier.HostVersion() < o.before {
				want = o.class
			}
		}
		if got := identifier.BidiClassOf(r).String(); got != want {
			if bad++; bad <= 10 {
				t.Errorf("BidiClassOf(U+%04X) = %s, want %s", r, got, want)
			}
		}
	}
	if bad > 0 {
		t.Errorf("%d differ", bad)
	}
}

// The viramas are the code points of combining class 9 in the file, of those the host assigns.
func TestViramaAgainstTheFile(t *testing.T) {
	assigned := hostAssigned(t)
	class := map[rune]bool{}
	for _, r := range readRows(t, "18.0.0", "DerivedCombiningClass.txt") {
		if r.fields[0] == "9" {
			for c := r.lo; c <= r.hi; c++ {
				class[rune(c)] = true
			}
		}
	}
	mismatches(t, "IsVirama", func(r rune) bool { return class[r] }, identifier.IsVirama, assigned)
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if !assigned[r] && identifier.IsVirama(r) {
			t.Fatalf("IsVirama(U+%04X), which the host assigns no character", r)
		}
	}
}

// NFKC_CASEFOLD of every code point the host assigns, against DerivedNormalizationProps.txt's
// mapping.
func TestNFKCCasefoldAgainstTheFile(t *testing.T) {
	assigned := hostAssigned(t)
	mapping := map[rune]string{}
	for _, r := range readRows(t, "18.0.0", "DerivedNormalizationProps.txt") {
		if r.lo >= 0 && len(r.fields) >= 2 && r.fields[0] == "NFKC_CF" {
			for c := r.lo; c <= r.hi; c++ {
				mapping[rune(c)] = hexText(t, r.fields[1])
			}
		}
	}
	if len(mapping) < 5000 {
		t.Fatalf("%d mappings read", len(mapping))
	}
	bad := 0
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if !assigned[r] || r >= 0xD800 && r <= 0xDFFF {
			continue
		}
		var b strings.Builder
		for _, c := range norm.NFD.String(string(r)) {
			if m, ok := mapping[c]; ok {
				b.WriteString(m)
			} else {
				b.WriteRune(c)
			}
		}
		want := norm.NFC.String(b.String())
		if got := identifier.NFKCCasefold.Apply(string(r)); got != want {
			if bad++; bad <= 10 {
				t.Errorf("NFKCCasefold.Apply(U+%04X) = %+q, want %+q", r, got, want)
			}
		}
	}
	if bad > 0 {
		t.Errorf("%d differ", bad)
	}
}

// The letters of the Cherokee, which x/text's case folding folds to lower case where Unicode folds
// to upper, are each answered as Unicode does: the lower case letters to the upper.
func TestCherokeeIsFoldedToUpperCase(t *testing.T) {
	count := 0
	for r := rune(0x13A0); r <= 0x13F5; r++ {
		if got := identifier.NFKCCasefold.Apply(string(r)); got != string(r) {
			t.Errorf("U+%04X is %+q", r, got)
		}
		count++
	}
	for r := rune(0xAB70); r <= 0xABBF; r++ {
		if got, want := identifier.NFKCCasefold.Apply(string(r)), string(r-0xAB70+0x13A0); got != want {
			t.Errorf("U+%04X is %+q, want %+q", r, got, want)
		}
		count++
	}
	for r := rune(0x13F8); r <= 0x13FD; r++ {
		if got, want := identifier.NFKCCasefold.Apply(string(r)), string(r-8); got != want {
			t.Errorf("U+%04X is %+q, want %+q", r, got, want)
		}
		count++
	}
	if count != 86+80+6 {
		t.Fatalf("%d letters", count)
	}
}

// Script_Extensions of every version: the file's set where it lists the character, and the
// character's script where it does not, which is Unknown where the host assigns none.
func TestScriptExtensionsAgainstTheFiles(t *testing.T) {
	long := map[string]string{}
	for _, r := range readRows(t, "18.0.0", "PropertyValueAliases.txt") {
		if r.lo < 0 && len(r.fields) >= 3 && r.fields[0] == "sc" {
			long[r.fields[1]] = r.fields[2]
		}
	}
	for _, v := range identifier.Versions() {
		sets := map[rune][]string{}
		for _, r := range readRows(t, v.String()+".0", "ScriptExtensions.txt") {
			if r.lo < 0 {
				continue
			}
			var names []string
			for _, short := range strings.Fields(r.fields[0]) {
				name, ok := long[short]
				if !ok {
					t.Fatalf("no script %q", short)
				}
				if _, has := unicode.Scripts[name]; has {
					names = append(names, name)
				}
			}
			for c := r.lo; c <= r.hi; c++ {
				sets[rune(c)] = names
			}
		}
		u := identifier.Of(v)
		bad := 0
		for r := rune(0); r <= unicode.MaxRune; r++ {
			var want []string
			switch {
			// A set that the version's file lists is the version's, whether the host assigns the
			// character or not.
			case len(sets[r]) > 0:
				want = sets[r]
			default:
				want = []string{string(identifier.ScriptOf(r))}
			}
			slices.Sort(want)
			var got []string
			for _, s := range u.ScriptExtensions(r) {
				got = append(got, string(s))
			}
			if !slices.Equal(got, want) {
				if bad++; bad <= 10 {
					t.Errorf("%s: ScriptExtensions(U+%04X) = %v, want %v", v, r, got, want)
				}
			}
		}
		if bad > 0 {
			t.Errorf("%s: %d differ", v, bad)
		}
	}
}

// The skeleton of a single code point, of every version, by confusables.txt as that version carries
// it.
func TestSkeletonAgainstTheFiles(t *testing.T) {
	for _, v := range identifier.Versions() {
		mapping := map[rune]string{}
		for _, r := range readRows(t, v.String()+".0", "confusables.txt") {
			if r.lo >= 0 && len(r.fields) >= 2 {
				mapping[rune(r.lo)] = hexText(t, r.fields[0])
			}
		}
		if len(mapping) < 6000 {
			t.Fatalf("%s: %d mappings read", v, len(mapping))
		}
		u := identifier.Of(v)
		bad := 0
		for r := rune(0); r <= unicode.MaxRune; r++ {
			if r >= 0xD800 && r <= 0xDFFF {
				continue
			}
			var b strings.Builder
			for _, c := range norm.NFD.String(string(r)) {
				if v >= identifier.V15_1 && identifier.IsDefaultIgnorable(c) {
					continue
				}
				if m, ok := mapping[c]; ok {
					b.WriteString(m)
				} else {
					b.WriteRune(c)
				}
			}
			want := norm.NFD.String(b.String())
			if got := u.Skeleton(string(r)); got != want {
				if bad++; bad <= 10 {
					t.Errorf("%s: Skeleton(U+%04X) = %+q, want %+q", v, r, got, want)
				}
			}
		}
		if bad > 0 {
			t.Errorf("%s: %d differ", v, bad)
		}
	}
}
