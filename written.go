package identifier

import "unicode/utf8"

// shrink is the most, in bytes, that a prefix's form shrinks once more of the text is read. The
// largest that any form shows is one code point, by a composition that waits on a mark reordered
// before another; four bytes leave room for a chain of them.
const shrink = 4

// writtenIndex is where, in text, the character written starts whose form holds the value's
// character at valueIndex: the last code point boundary of text whose prefix, put in the form,
// is a prefix of the value that stops at or before valueIndex. A form normalizes a text in
// segments that normalize apart, so such a boundary ends a segment; between two is a run that
// the form composes or reorders as one, which is answered by its start, and a character that the
// form deletes is passed over. The text is valid UTF-8, and valueIndex is a byte of the value.
//
// The boundaries are bisected by the length of their prefix's form, so that a text of n code
// points is put in its form O(log n) times and not n. Two properties of the forms make the
// bisection exact, and written_test.go holds both over every form:
//
//   - a boundary whose prefix's form is the value's ends a segment, so the form of every longer
//     prefix begins with it; and
//   - a prefix's form is never more than shrink bytes longer than the form of a longer prefix
//     that is the value's.
//
// The length is not monotone: L and U+0304 are two characters in NFC, and with U+0323 after them
// one, U+1E38. So a bisection that stops at a boundary whose prefix's form is too long has proved
// only the boundaries shrink bytes further on not to be the answer.
func writtenIndex(text string, form Normalization, value string, valueIndex int) int {
	return newWritten(text, form, value).last(valueIndex)
}

// newWritten makes the bisection of a text: its boundaries, and nothing yet put in the form.
func newWritten(text string, form Normalization, value string) *written {
	w := &written{text: text, form: form, value: value}
	w.at = make([]int, 1, utf8.RuneCountInString(text)+1)
	for i := 0; i < len(text); {
		_, size := utf8.DecodeRuneInString(text[i:])
		i += size
		w.at = append(w.at, i)
	}
	w.length = make([]int, len(w.at))
	w.agree = make([]int, len(w.at))
	for k := 1; k < len(w.length); k++ {
		w.length[k] = -1
	}
	return w
}

// written is the state of one bisection.
type written struct {
	text  string
	form  Normalization
	value string
	// at holds the code point boundaries of text, from 0 to len(text).
	at []int
	// length holds the length of each boundary's prefix's form, or -1 until it is put in the form.
	length []int
	// agree holds how much of each boundary's prefix's form is the value's, from its start.
	agree []int
	// normalized counts the prefixes put in the form.
	normalized int
}

// last bisects, in each round, the boundaries below `below` for the last whose prefix's form is
// short enough to be the answer, and judges it. Where its form is not the value's, the answer's
// form is a prefix of its own, which bounds the answer's length by how much of it agrees. Every
// round lowers below, and the first boundary, whose form is empty, is always one.
func (w *written) last(valueIndex int) int {
	below := len(w.at)
	most := valueIndex
	// known is a boundary that is the value's, with a form no longer than most: the answer is no
	// earlier.
	known := 0
	for {
		lo := known
		for hi := below; hi-lo > 1; {
			mid := int(uint(lo+hi) >> 1)
			if w.measured(mid) > most+shrink {
				hi = mid
			} else {
				lo = mid
				if w.length[mid] <= most && w.agree[mid] == w.length[mid] {
					known = mid
				}
			}
		}
		w.measured(lo)
		if w.agree[lo] == w.length[lo] {
			if w.length[lo] <= most {
				return w.at[lo]
			}
		} else {
			most = min(most, w.agree[lo])
			if w.length[known] > most {
				known = 0
			}
		}
		below = lo
	}
}

// measured is the length of boundary k's prefix's form, which it puts in the form the first time
// it is asked.
func (w *written) measured(k int) int {
	if w.length[k] < 0 {
		w.normalized++
		prefix := w.form.Apply(w.text[:w.at[k]])
		n := min(len(prefix), len(w.value))
		i := 0
		for i < n && prefix[i] == w.value[i] {
			i++
		}
		w.length[k] = len(prefix)
		w.agree[k] = i
	}
	return w.length[k]
}
