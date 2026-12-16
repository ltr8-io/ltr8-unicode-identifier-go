package identifier_test

import (
	"runtime"
	"strings"
	"testing"

	identifier "ltr8.io/unicode-identifier"
)

var (
	sinkString string
	sinkBool   bool
	sinkInt    int
	sinkError  error
	sinkRule   identifier.Violation
)

// allocs counts the allocations of one call, over many.
func allocs(f func()) float64 { return testing.AllocsPerRun(100, f) }

// bytesOf is the bytes that one call allocates, on average over n calls, the least of five rounds,
// since the runtime's own goroutines add to the count now and again. It is no test to run beside
// another.
func bytesOf(n int, call func()) float64 {
	call()
	least := -1.0
	for range 5 {
		var before, after runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&before)
		for range n {
			call()
		}
		runtime.ReadMemStats(&after)
		if got := float64(after.TotalAlloc-before.TotalAlloc) / float64(n); least < 0 || got < least {
			least = got
		}
	}
	return least
}

// A read of a text that is in its form allocates nothing, and neither does a judgement of it, a
// refusal's Valid, or the end of an identifier.
func TestAReadOfATextInItsFormAllocatesNothing(t *testing.T) {
	profile := profileOf(t, identifier.ProfileOptions{Medial: "-"})
	parser, err := identifier.NewParser(profile, identifier.ParserOptions{})
	must(t, err)
	composed := strings.Repeat("caf\u00e9-", 30) + "x"
	full := strings.Repeat("a", 256)
	refused, tooLong, noUTF8 := composed+"!", full+"a", composed+"\xff"
	for _, tc := range []struct {
		name string
		f    func()
	}{
		{"Parse", func() { sinkString, sinkError = parser.Parse(composed) }},
		{"Parse of a long text", func() { sinkString, sinkError = parser.Parse(full) }},
		{"Valid", func() { sinkBool = parser.Valid(composed) }},
		{"Valid of a refused text", func() { sinkBool = parser.Valid(refused) }},
		{"Valid of a text too long", func() { sinkBool = parser.Valid(tooLong) }},
		{"Valid of a text no UTF-8", func() { sinkBool = parser.Valid(noUTF8) }},
		{"Violation", func() { sinkRule, sinkBool = profile.Violation(composed) }},
		{"Violation of a refusal", func() { sinkRule, sinkBool = profile.Violation(refused) }},
		{"IdentifierEnd", func() { sinkInt = profile.IdentifierEnd(composed, 0) }},
		{"IsNormalized", func() { sinkBool = identifier.NFC.IsNormalized(composed) }},
		{"Apply of a text in the form", func() { sinkString = identifier.NFC.Apply(composed) }},
		{"Apply NFD of ASCII", func() { sinkString = identifier.NFD.Apply(full) }},
		{"JoinerPermitted", func() { sinkBool = identifier.JoinerPermitted("\u0628\u200c\u0628", 1) }},
		{"the properties", func() {
			sinkBool = identifier.IsXIDStart('a') && identifier.IsXIDContinue('\u00e9') && identifier.IsDefaultIgnorable('\u200c') &&
				identifier.IsVirama('\u094d')
		}},
		{"the scripts of a text", func() { sinkInt = len(identifier.Latest().Scripts("abc")) }},
		{"RestrictionLevel", func() { sinkInt = int(identifier.Latest().RestrictionLevel(composed)) }},
		{"RestrictedCharacter", func() { sinkRule, sinkBool = identifier.Latest().RestrictedCharacter(composed, profile) }},
	} {
		want := 0.0
		if tc.name == "the scripts of a text" {
			want = 1 // The list it answers.
		}
		if got := allocs(tc.f); got != want {
			t.Errorf("%s: %.1f allocations, want %.0f", tc.name, got, want)
		}
	}
}

// A refusal of a text in its form is one allocation: the error. One of a text that the form changed
// puts prefixes of the text in the form to find the character written, O(log n) of them and not n,
// and drops them; and only Parse does, since Valid wants no index, and a refusal that names no
// character, for a length or an empty value, wants none.
func TestARefusalOfATextInItsFormIsOneAllocation(t *testing.T) {
	parser := identifier.Parser{}
	tooLong := strings.Repeat("a", 300)
	if got := allocs(func() { _, sinkError = parser.Parse("1abc") }); got != 1 {
		t.Errorf("a refusal of a text in its form: %.1f", got)
	}
	if got := allocs(func() { _, sinkError = parser.Parse(tooLong) }); got != 1 {
		t.Errorf("a refusal for the length: %.1f", got)
	}
	text := strings.Repeat("e\u0301", 50) + "!"
	wide, err := identifier.NewParser(identifier.Profile{}, identifier.ParserOptions{MaxLength: identifier.UpperMaxLength})
	if err != nil {
		t.Fatal(err)
	}
	small := allocs(func() { _, sinkError = wide.Parse(text) })
	// Sixteen times the text puts O(log n) more prefixes in the form, and not n: a handful more
	// allocations, where a scan of every prefix makes 1,500 more.
	larger := strings.Repeat("e\u0301", 800) + "!"
	big := allocs(func() { _, sinkError = wide.Parse(larger) })
	t.Logf("%.0f allocations for 51 code points, %.0f for 801 code points", small, big)
	if small > 32 || big > small+30 {
		t.Errorf("a refusal of a text that the form changed: %.1f, and %.1f for sixteen times the text", small, big)
	}
	_, err = parser.Parse(text)
	if pe := err.(*identifier.SyntaxError); pe.Index != 50*3 {
		t.Errorf("%+v", pe)
	}
	// Valid finds no index, so it puts no prefix in the form.
	for name, f := range map[string]func(){
		"Valid of the text":        func() { sinkBool = wide.Valid(text) },
		"Valid of the larger text": func() { sinkBool = wide.Valid(larger) },
	} {
		if got := allocs(f); got > 6 {
			t.Errorf("%s: %.1f allocations", name, got)
		}
	}
	// A refusal that names no character wants no index: an empty value, and a length.
	folding, err := identifier.NewProfile(identifier.ProfileOptions{Normalization: identifier.NFKCCasefold})
	if err != nil {
		t.Fatal(err)
	}
	folded, err := identifier.NewParser(folding, identifier.ParserOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for name, input := range map[string]string{
		"an empty value":   "\u00ad\u00ad",
		"a length refusal": strings.Repeat("A", 300),
	} {
		if got := allocs(func() { _, sinkError = folded.Parse(input) }); got > 6 {
			t.Errorf("%s: %.1f allocations", name, got)
		}
		if got := allocs(func() { sinkBool = folded.Valid(input) }); got > 6 {
			t.Errorf("Valid of %s: %.1f allocations", name, got)
		}
	}
}

// A text that is kept holds no more than its size: a value, a skeleton and a scope's names are
// copies of exactly the bytes they hold, and the bytes allocated to make one are within a small
// multiple of it.
func TestATextThatIsKeptHoldsNoMoreThanItsSize(t *testing.T) {
	u := identifier.Latest()
	text := strings.Repeat("e\u0301\u00e9\u0430", 20000)
	for _, tc := range []struct {
		name  string
		f     func() string
		bound float64 // Of the bytes allocated, as a multiple of the answer's.
	}{
		{"NFC", func() string { return identifier.NFC.Apply(text) }, 4},
		{"NFD", func() string { return identifier.NFD.Apply(text) }, 4},
		{"NFKC", func() string { return identifier.NFKC.Apply(text) }, 4},
		{"NFKCCasefold", func() string { return identifier.NFKCCasefold.Apply(text) }, 12},
		{"Skeleton", func() string { return u.Skeleton(text) }, 8},
	} {
		var out string
		bytes := bytesOf(20, func() { out = tc.f() })
		if got := bytes / float64(len(out)); got > tc.bound {
			t.Errorf("%s: %.0f bytes allocated for %d: %.1f times", tc.name, bytes, len(out), got)
		}
	}
	// The names of a scope are copies of exactly their bytes: a name cut from a larger text keeps
	// none of it.
	big := strings.Repeat("x", 1<<20) + "name" + strings.Repeat("y", 1<<20)
	scope := u.NewConfusableScope()
	name := big[1<<20 : 1<<20+4]
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	scope.Add(name)
	runtime.GC()
	runtime.ReadMemStats(&after)
	if grown := int64(after.TotalAlloc - before.TotalAlloc); grown > 4096 {
		t.Errorf("a scope allocated %d bytes for a name of 4", grown)
	}
	// What the scope keeps after the text is dropped is the name, and not the text it was cut from.
	scope = u.NewConfusableScope()
	runtime.GC()
	runtime.ReadMemStats(&before)
	addCutName(scope)
	runtime.GC()
	runtime.ReadMemStats(&after)
	if held := int64(after.HeapAlloc) - int64(before.HeapAlloc); held > 1<<16 {
		t.Errorf("a scope that holds a name of 4 bytes holds %d bytes of the text it was cut from", held)
	}
	runtime.KeepAlive(scope)
	// The scope keeps the name and the skeleton, and the map's own bookkeeping: what it holds after
	// a collection is within a small multiple of the bytes of the two, over many names.
	scope = u.NewConfusableScope()
	const names = 20000
	var kept int
	runtime.GC()
	runtime.ReadMemStats(&before)
	for i := 0; i < names; i++ {
		name := strings.Repeat("n", 20) + string(rune('A'+i%26)) + strings.Repeat("m", i%97) + string(rune(0x4e00+i))
		scope.Add(name)
		kept += len(name) + len(u.Skeleton(name))
	}
	runtime.GC()
	runtime.ReadMemStats(&after)
	held := int64(after.HeapAlloc) - int64(before.HeapAlloc)
	if ratio := float64(held) / float64(kept); ratio > 3 {
		t.Errorf("the scope holds %d bytes for %d of names and skeletons: %.1f times", held, kept, ratio)
	}
	if scope.Len() != names {
		t.Errorf("Len = %d", scope.Len())
	}
}

// The text a name is cut from is dropped when this returns.
//
//go:noinline
func addCutName(scope *identifier.ConfusableScope) {
	big := strings.Repeat("x", 1<<22) + "name" + strings.Repeat("y", 1<<22)
	scope.Add(big[1<<22 : 1<<22+4])
}
