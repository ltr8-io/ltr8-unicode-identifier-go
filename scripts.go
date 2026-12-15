package identifier

import (
	"math/bits"
	"sort"
	"unicode"
)

// A Script is a script by its long name in PropertyValueAliases.txt, "Old_Italic". A character
// whose script is unknown has "Unknown". The zero Script, "", is no script.
type Script string

// ScriptOf is the Script of r by Scripts.txt of Unicode 18.0, for a code point that the Go's
// Unicode assigns, and "Unknown" for any other, as the Go itself answers.
func ScriptOf(r rune) Script { return Script(scriptNames[scriptIDOf(r)]) }

func scriptIDOf(r rune) uint8 {
	if !valid(r) {
		return scriptUnknown
	}
	v, ok := searchValues(scriptSpans[:], r)
	if !ok || !assigned(r) {
		return scriptUnknown
	}
	return v
}

// ScriptNamed finds a script by its long name, compared as ASCII without regard to case:
// "old_italic" finds Old_Italic. The writing systems of UTS #39 that no character has as a script,
// such as Jpan, are no script here, nor is a short name.
func ScriptNamed(name string) (Script, bool) {
	if id, ok := scriptIDNamed(name); ok && id < scriptCount && !isAugmented(id) {
		return Script(scriptNames[id]), true
	}
	return "", false
}

func isAugmented(id uint8) bool {
	return id == scriptHanb || id == scriptHntl || id == scriptJpan || id == scriptKore
}

// scriptIDNamed is the number of the script that a name is, ignoring ASCII case.
func scriptIDNamed(name string) (uint8, bool) {
	for i, n := range scriptNames {
		if len(n) == len(name) && equalFoldASCII(n, name) {
			return uint8(i), true
		}
	}
	return 0, false
}

func equalFoldASCII(a, b string) bool {
	for i := 0; i < len(a); i++ {
		x, y := a[i], b[i]
		if 'A' <= x && x <= 'Z' {
			x += 'a' - 'A'
		}
		if 'A' <= y && y <= 'Z' {
			y += 'a' - 'A'
		}
		if x != y {
			return false
		}
	}
	return true
}

// A scriptSet is a set of scripts by their numbers, with no allocation. all stands for the set of
// every script, which a character of Common or Inherited has.
type scriptSet struct {
	bits [(scriptCount + 63) / 64]uint64
	all  bool
}

func (s *scriptSet) add(id uint8) { s.bits[id/64] |= 1 << (id % 64) }

func (s *scriptSet) has(id uint8) bool { return s.all || s.bits[id/64]>>(id%64)&1 == 1 }

// intersect keeps in s what is in o too.
func (s *scriptSet) intersect(o *scriptSet) {
	switch {
	case o.all:
	case s.all:
		*s = *o
	default:
		for i := range s.bits {
			s.bits[i] &= o.bits[i]
		}
	}
}

func (s *scriptSet) isEmpty() bool {
	if s.all {
		return false
	}
	for _, w := range s.bits {
		if w != 0 {
			return false
		}
	}
	return true
}

// meets reports whether s and o have a script in common.
func (s *scriptSet) meets(o *scriptSet) bool {
	if s.all {
		return !o.isEmpty()
	}
	if o.all {
		return !s.isEmpty()
	}
	for i := range s.bits {
		if s.bits[i]&o.bits[i] != 0 {
			return true
		}
	}
	return false
}

// list is the members of s, by the order of their names. It is not asked of the set of every
// script.
func (s *scriptSet) list() []Script {
	var out []Script
	for i, w := range s.bits {
		for w != 0 {
			b := bits.TrailingZeros64(w)
			w &= w - 1
			out = append(out, Script(scriptNames[i*64+b]))
		}
	}
	return out
}

// hostHas reports whether some character of the Go's Unicode is of the script.
func hostHas(id uint8) bool {
	if id == scriptUnknown {
		return true
	}
	_, ok := unicode.Scripts[scriptNames[id]]
	return ok
}

// extensions is the Script_Extensions of r under u, without the augmentation of UTS #39. A set that
// ScriptExtensions.txt of the version lists stands, whether the Go assigns the character or not,
// but for a script that no character of the Go's Unicode has, which it leaves out; and a character
// with no set, or whose set that leaves empty, has its Script alone, which is Unknown where the Go
// assigns none.
func (u *Unicode) extensions(r rune) scriptSet {
	var set scriptSet
	if valid(r) {
		table := scxSpans[u.version]
		i := sort.Search(len(table), func(i int) bool { return table[i].hi >= r })
		if i < len(table) && table[i].lo <= r {
			for _, id := range scxSets[table[i].v] {
				if hostHas(id) {
					set.add(id)
				}
			}
		}
	}
	if set.isEmpty() {
		set.add(scriptIDOf(r))
	}
	return set
}

// isAll reports whether the set holds Common or Inherited, which stand for every script.
func (s *scriptSet) holdsCommonOrInherited() bool {
	return s.has2(scriptCommon) || s.has2(scriptInherited)
}

func (s *scriptSet) has2(id uint8) bool { return s.bits[id/64]>>(id%64)&1 == 1 }

// augmented is the augmented script set of UTS #39, Section 5.1: Script_Extensions with the writing
// systems of several scripts added, and every script where it holds Common or Inherited.
func (u *Unicode) augmented(r rune) scriptSet {
	set := u.extensions(r)
	if set.holdsCommonOrInherited() {
		return scriptSet{all: true}
	}
	if set.has2(scriptHan) {
		set.add(scriptHanb)
		set.add(scriptJpan)
		set.add(scriptKore)
		if u.version >= V18_0 {
			set.add(scriptHntl)
		}
	}
	if set.has2(scriptHiragana) || set.has2(scriptKatakana) {
		set.add(scriptJpan)
	}
	if set.has2(scriptHangul) {
		set.add(scriptKore)
	}
	if set.has2(scriptBopomofo) {
		set.add(scriptHanb)
	}
	if set.has2(scriptLatin) && u.version >= V18_0 {
		set.add(scriptHntl)
	}
	return set
}

// ScriptExtensions is the Script_Extensions of r under u: the set that its version's
// ScriptExtensions.txt lists, or the character's Script alone, Common, Inherited and Unknown among
// them. The list is sorted by name. A script that no character of the Go's Unicode has is left out
// of a set, and a set that this leaves empty is answered as if the file did not list the character.
func (u *Unicode) ScriptExtensions(r rune) []Script {
	set := u.extensions(r)
	return set.list()
}
