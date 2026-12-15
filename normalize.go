package identifier

import (
	"sort"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// A Normalization is one of the forms a text can be put in, UAX #15's four and the three that an
// identifier profile may ask. Its zero value is NFC, the form of the plain profile.
type Normalization uint8

// The forms.
const (
	// NFC is UAX #15's canonical composition.
	NFC Normalization = iota
	// NFD is canonical decomposition.
	NFD
	// NFKC is compatibility composition.
	NFKC
	// NFKD is compatibility decomposition.
	NFKD
	// NFKCCasefold is toNFKC_Casefold(NFD(text)), as D147 of the Unicode Standard compares
	// identifiers: the text in NFD, each character mapped by NFKC_CF, then the whole in NFC.
	NFKCCasefold
	// ASCIICasefold lowers A to Z and changes nothing else.
	ASCIICasefold
	// NoNormalization is the text as it is.
	NoNormalization
)

var normalizationNames = [...]string{"NFC", "NFD", "NFKC", "NFKD", "NFKC_CASEFOLD", "ASCII_CASEFOLD", "NONE"}

// String is the name of the form, "NFKC_CASEFOLD". The text of a form is the one that profiles are
// written with.
func (n Normalization) String() string {
	if int(n) < len(normalizationNames) {
		return normalizationNames[n]
	}
	return "Normalization(" + itoa(int(n)) + ")"
}

// cgj is U+034F COMBINING GRAPHEME JOINER, which `norm` puts after the thirtieth of a run of marks.
const cgj = "\u034f"

// Apply puts text in the form. A text that is in it is answered as it is, without a copy. A byte
// that is part of no UTF-8 character is left where it is by every form, and stands between the
// characters beside it. A run of marks of any length is put in order and composed as UAX #15 says,
// where golang.org/x/text/unicode/norm cuts a run of more than 30 with U+034F. It panics for a
// value that is no form.
func (n Normalization) Apply(text string) string {
	switch n {
	case NFC, NFD, NFKC, NFKD:
		return applyForm(normForm(n), text)
	case NFKCCasefold:
		return nfkcCasefold(text)
	case ASCIICasefold:
		return asciiCasefold(text)
	case NoNormalization:
		return text
	}
	panic("identifier: " + n.String() + " is no form of normalization")
}

// IsNormalized reports whether text is in the form: whether the form of it is the same text. The
// empty text is in every form.
func (n Normalization) IsNormalized(text string) bool {
	switch n {
	case NFC, NFD, NFKC, NFKD:
		// norm's own IsNormalString says no of a run of more than 30 marks that is in the form, and
		// allocates. The form of the text is the text itself, unmade, where the text is in it.
		return applyForm(normForm(n), text) == text
	case NFKCCasefold:
		return nfkcCasefold(text) == text
	case ASCIICasefold:
		return !strings.ContainsFunc(text, func(r rune) bool { return 'A' <= r && r <= 'Z' })
	case NoNormalization:
		return true
	}
	panic("identifier: " + n.String() + " is no form of normalization")
}

func normForm(n Normalization) norm.Form {
	switch n {
	case NFC:
		return norm.NFC
	case NFD:
		return norm.NFD
	case NFKC:
		return norm.NFKC
	}
	return norm.NFKD
}

func asciiCasefold(text string) string {
	i := strings.IndexFunc(text, func(r rune) bool { return 'A' <= r && r <= 'Z' })
	if i < 0 {
		return text
	}
	b := []byte(text)
	for ; i < len(b); i++ {
		if 'A' <= b[i] && b[i] <= 'Z' {
			b[i] += 'a' - 'A'
		}
	}
	return string(b)
}

// applyForm puts text in the form. A byte that is part of no character is a character of its own,
// a starter that composes with nothing and that no mark moves past, so the text is put in the form
// in the runs of well-formed text between such bytes. norm does not do this: it takes a lead octet
// of F0 to F7 that begins no character for the first of four octets, and passes the mark after it.
func applyForm(f norm.Form, text string) string {
	if utf8.ValidString(text) {
		return applyRun(f, text)
	}
	// out is made when a run changes, and holds the text up to start.
	var out []byte
	changed := false
	start := 0
	run := func(end int) {
		got := applyRun(f, text[start:end])
		if !changed && got == text[start:end] {
			return
		}
		if !changed {
			changed = true
			out = append(out, text[:start]...)
		}
		out = append(out, got...)
	}
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		if !isInvalidByte(r, size) {
			i += size
			continue
		}
		run(i)
		if changed {
			out = append(out, text[i])
		}
		i++
		start = i
	}
	run(len(text))
	if !changed {
		return text
	}
	return string(out)
}

// applyRun is norm's answer, where it cut no run, and the library's own where it did. norm puts
// U+034F in where it cuts and nowhere else, and no form takes one out, so its answer stands where
// it holds as many of them as the text does. The text is well formed.
func applyRun(f norm.Form, text string) string {
	out := f.String(text)
	if len(out) == len(text) && out == text || strings.Count(out, cgj) == strings.Count(text, cgj) {
		return out
	}
	return ownForm(f, text)
}

// An item is a character of a text in the process of a form: the code point, or a byte that is part
// of no character as 0x110000 and its value, and its combining class.
type item struct {
	r   rune
	ccc uint8
}

const invalidBase = 0x110000

func (i item) isInvalid() bool { return i.r >= invalidBase }

// ownForm is UAX #15 for any run of marks: each character taken apart alone, which no character is
// long enough for norm to cut; each run of characters of a class other than 0 put in order by its
// class, stably; and, for the composing forms, the characters put together again.
func ownForm(f norm.Form, text string) string {
	decompose := norm.NFD
	if f == norm.NFKC || f == norm.NFKD {
		decompose = norm.NFKD
	}
	items := make([]item, 0, len(text))
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		if isInvalidByte(r, size) {
			items = append(items, item{r: invalidBase + rune(text[i])})
			i++
			continue
		}
		items = appendDecomposed(items, decompose, r, text[i:i+size])
		i += size
	}
	sortRuns(items)
	if f == norm.NFC || f == norm.NFKC {
		items = composeItems(items)
	}
	out := make([]byte, 0, len(text))
	for _, it := range items {
		if it.isInvalid() {
			out = append(out, byte(it.r-invalidBase))
		} else {
			out = utf8.AppendRune(out, it.r)
		}
	}
	return string(out)
}

// appendDecomposed adds the full decomposition of r by the form, which is held by the tables of
// norm and is read from them with no call that makes a buffer, as Hangul is taken apart by UAX
// #15's algorithm.
func appendDecomposed(items []item, f norm.Form, r rune, char string) []item {
	const (
		sBase, lBase, vBase, tBase = 0xAC00, 0x1100, 0x1161, 0x11A7
		vCount, tCount, sCount     = 21, 28, 19 * 21 * 28
	)
	if sBase <= r && r < sBase+sCount {
		s := r - sBase
		items = append(items, item{r: lBase + s/(vCount*tCount)}, item{r: vBase + s%(vCount*tCount)/tCount})
		if t := s % tCount; t != 0 {
			items = append(items, item{r: tBase + t})
		}
		return items
	}
	part := f.PropertiesString(char).Decomposition()
	if part == nil {
		return append(items, item{r: r, ccc: combiningClass(r)})
	}
	for j := 0; j < len(part); {
		c, n := utf8.DecodeRune(part[j:])
		items = append(items, item{r: c, ccc: combiningClass(c)})
		j += n
	}
	return items
}

// sortRuns puts each run of items of a class other than 0 in the order of their classes, keeping
// the order of those of one class. The time is in line with the length of the run: a count of each
// class and one pass.
func sortRuns(items []item) {
	for start := 0; start < len(items); {
		if items[start].ccc == 0 {
			start++
			continue
		}
		end := start
		for end < len(items) && items[end].ccc != 0 {
			end++
		}
		sortRun(items[start:end])
		start = end
	}
}

// sortRun sorts one run, by insertion where it is short and by counting its classes where it is
// not.
func sortRun(run []item) {
	if len(run) < 2 {
		return
	}
	if len(run) <= 12 {
		for i := 1; i < len(run); i++ {
			for j := i; j > 0 && run[j-1].ccc > run[j].ccc; j-- {
				run[j-1], run[j] = run[j], run[j-1]
			}
		}
		return
	}
	countingSort(run)
}

// countingSort is a stable sort of a run by the byte of its class. The array of counts is 1 KB, and
// no more than the frame of the call.
//
//go:noinline
func countingSort(run []item) {
	var count [256]int32
	for _, it := range run {
		count[it.ccc]++
	}
	sorted := true
	for i := 1; i < len(run); i++ {
		if run[i-1].ccc > run[i].ccc {
			sorted = false
			break
		}
	}
	if sorted {
		return
	}
	var sum int32
	for i := range count {
		count[i], sum = sum, sum+count[i]
	}
	out := make([]item, len(run))
	for _, it := range run {
		out[count[it.ccc]] = it
		count[it.ccc]++
	}
	copy(run, out)
}

// composeItems puts items together by the standard's algorithm: a character is tried with the last
// one of class 0 where nothing stands between them, or where the nearest that does has a lower
// class. The two are composed where norm.NFC makes one character of them, which holds the
// exclusions and Hangul.
func composeItems(items []item) []item {
	out := items[:0]
	starter := -1
	last := uint8(0)
	for _, it := range items {
		if starter >= 0 && !it.isInvalid() {
			between := len(out)-1 > starter
			if !between || last < it.ccc {
				if c, ok := composePair(out[starter].r, it.r); ok {
					out[starter].r = c
					continue
				}
			}
		}
		out = append(out, it)
		switch {
		case it.isInvalid():
			starter, last = -1, 0
		case it.ccc == 0:
			starter, last = len(out)-1, 0
		default:
			last = it.ccc
		}
	}
	return out
}

// composePair is the one character that norm.NFC makes of a starter and the character after it,
// where it makes one. It asks a table that is read from norm once, since one call of norm for each
// pair of a run costs an allocation of the size of its buffer.
func composePair(first, second rune) (rune, bool) {
	if c, ok := composeHangul(first, second); ok {
		return c, true
	}
	table := compositions()
	key := uint64(first)<<32 | uint64(second)
	lo, hi := 0, len(table)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if table[mid].key < key {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < len(table) && table[lo].key == key {
		return table[lo].composite, true
	}
	return 0, false
}

// composeHangul is the algorithm of UAX #15, Section 3.12, for a leading consonant and a vowel and
// for a syllable of two and a trailing consonant.
func composeHangul(first, second rune) (rune, bool) {
	const (
		sBase, lBase, vBase, tBase = 0xAC00, 0x1100, 0x1161, 0x11A7
		lCount, vCount, tCount     = 19, 21, 28
		sCount                     = lCount * vCount * tCount
	)
	switch {
	case lBase <= first && first < lBase+lCount && vBase <= second && second < vBase+vCount:
		return sBase + ((first-lBase)*vCount+(second-vBase))*tCount, true
	case sBase <= first && first < sBase+sCount && (first-sBase)%tCount == 0 && tBase < second && second < tBase+tCount:
		return first + (second - tBase), true
	}
	return 0, false
}

// A composition is the character that two make together, under the key of the two.
type composition struct {
	key       uint64
	composite rune
}

var (
	compositionsOnce  sync.Once
	compositionsTable []composition
)

// compositions is every pair of characters that norm.NFC makes one of, but for Hangul, sorted by
// key. It is read from norm for each character that decomposes: the last character of the full
// decomposition is the second of the pair, and what the rest composes to is the first. A pair is
// kept where norm composes it to the character it came from, so that the table is what norm does
// for the version of Unicode that norm carries, which the Go that builds the program chooses.
func compositions() []composition {
	compositionsOnce.Do(func() {
		var table []composition
		var in [utf8.UTFMax]byte
		for c := rune(0xC0); c <= unicode.MaxRune; c++ {
			if 0xD800 <= c && c <= 0xDFFF || 0xAC00 <= c && c <= 0xD7A3 {
				continue
			}
			n := utf8.EncodeRune(in[:], c)
			d := norm.NFD.Properties(in[:n]).Decomposition()
			if _, size := utf8.DecodeRune(d); len(d) == 0 || size == len(d) {
				continue
			}
			second, size := utf8.DecodeLastRune(d)
			prefix := norm.NFC.Bytes(d[:len(d)-size])
			first, firstSize := utf8.DecodeRune(prefix)
			if firstSize != len(prefix) || isInvalidByte(first, firstSize) {
				continue
			}
			var pair [2 * utf8.UTFMax]byte
			m := utf8.EncodeRune(pair[:], first)
			m += utf8.EncodeRune(pair[m:], second)
			if got := norm.NFC.Bytes(pair[:m]); len(got) != n || string(got) != string(in[:n]) {
				continue
			}
			table = append(table, composition{uint64(first)<<32 | uint64(second), c})
		}
		sort.Slice(table, func(i, j int) bool { return table[i].key < table[j].key })
		compositionsTable = table
	})
	return compositionsTable
}

// nfkcCasefold is toNFKC_Casefold(NFD(text)).
func nfkcCasefold(text string) string {
	if isLowerASCII(text) {
		return text
	}
	decomposed := applyForm(norm.NFD, text)
	out := make([]byte, 0, len(decomposed)+len(decomposed)/4)
	for i := 0; i < len(decomposed); {
		r, size := utf8.DecodeRuneInString(decomposed[i:])
		if isInvalidByte(r, size) {
			out = append(out, decomposed[i])
			i++
			continue
		}
		if target, ok := foldTarget(r); ok {
			out = append(out, target...)
		} else {
			out = utf8.AppendRune(out, r)
		}
		i += size
	}
	return applyForm(norm.NFC, string(out))
}

func isLowerASCII(text string) bool {
	for i := 0; i < len(text); i++ {
		if b := text[i]; b >= 0x80 || 'A' <= b && b <= 'Z' {
			return false
		}
	}
	return true
}

// foldTarget is what NFKC_CF maps r to, where it is not r itself. A code point that the Go's
// Unicode does not assign is itself, but for one that is default ignorable, which the mapping
// removes.
func foldTarget(r rune) (string, bool) {
	lo, hi := 0, len(foldEntries)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if foldEntries[mid].cp < r {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo == len(foldEntries) || foldEntries[lo].cp != r {
		return "", false
	}
	e := foldEntries[lo]
	if e.n != 0 && unicode.Is(unicode.Cn, r) {
		return "", false
	}
	return foldTargets[e.off : int(e.off)+int(e.n)], true
}
