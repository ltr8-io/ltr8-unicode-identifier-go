package identifier

import "sort"

// The shapes of the generated tables. Each is searched by a binary search of its first member, so a
// table is sorted by it and has no two entries that overlap.

// A span is a run of code points, both ends in it.
type span struct{ lo, hi rune }

// A valueSpan is a run of code points that have one value of at most a byte.
type valueSpan struct {
	lo, hi rune
	v      uint8
}

// A valueSpan16 is a run of code points that have one value of at most 16 bits.
type valueSpan16 struct {
	lo, hi rune
	v      uint16
}

// A confusableEntry maps one source to its target in each version whose bit is in mask.
type confusableEntry struct {
	cp   rune
	off  uint16
	n    uint8
	mask uint8
}

// A foldEntry maps one code point to its target.
type foldEntry struct {
	cp  rune
	off uint16
	n   uint8
}

// searchSpans finds the span of table that holds r.
func searchSpans(table []span, r rune) bool {
	i := sort.Search(len(table), func(i int) bool { return table[i].hi >= r })
	return i < len(table) && table[i].lo <= r
}

// searchValues finds the value of the run that holds r.
func searchValues(table []valueSpan, r rune) (uint8, bool) {
	i := sort.Search(len(table), func(i int) bool { return table[i].hi >= r })
	if i < len(table) && table[i].lo <= r {
		return table[i].v, true
	}
	return 0, false
}

// searchValues16 finds the value of the run that holds r.
func searchValues16(table []valueSpan16, r rune) (uint16, bool) {
	i := sort.Search(len(table), func(i int) bool { return table[i].hi >= r })
	if i < len(table) && table[i].lo <= r {
		return table[i].v, true
	}
	return 0, false
}
