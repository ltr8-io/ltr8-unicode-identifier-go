package identifier

import (
	"strings"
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

// applyForm is norm's answer, where it cut no run, and the library's own where it did. norm puts
// U+034F in where it cuts and nowhere else, and no form takes one out, so its answer stands where
// it holds as many of them as the text does.
func applyForm(f norm.Form, text string) string {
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
	var scratch [64]byte
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		if isInvalidByte(r, size) {
			items = append(items, item{r: invalidBase + rune(text[i])})
			i++
			continue
		}
		part := decompose.AppendString(scratch[:0], text[i:i+size])
		for j := 0; j < len(part); {
			c, n := utf8.DecodeRune(part[j:])
			items = append(items, item{r: c, ccc: combiningClass(c)})
			j += n
		}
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
// where it makes one.
func composePair(first, second rune) (rune, bool) {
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
