package identifier

import (
	"strings"
	"unicode/utf8"
)

// IsIdentifierAllowed reports whether r has Identifier_Status=Allowed in u's version: whether
// IdentifierStatus.txt of it lists the code point. It is the version's, whatever the Go's Unicode
// assigns.
func (u *Unicode) IsIdentifierAllowed(r rune) bool {
	if !valid(r) {
		return false
	}
	v, ok := searchValues(allowedSpans[:], r)
	return ok && v>>u.version&1 == 1
}

// confusable is what confusables.txt of u's version maps r to.
func (u *Unicode) confusable(r rune) (string, bool) {
	lo, hi := 0, len(confusableEntries)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if confusableEntries[mid].cp < r {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	for ; lo < len(confusableEntries) && confusableEntries[lo].cp == r; lo++ {
		if e := confusableEntries[lo]; e.mask>>u.version&1 == 1 {
			return confusableTargets[e.off : int(e.off)+int(e.n)], true
		}
	}
	return "", false
}

// Skeleton is the skeleton of UTS #39, Section 4, that the standard calls internalSkeleton: the
// text in NFD; from 15.1 the default ignorable code points removed; each character replaced by what
// confusables.txt of u's version maps it to; and the whole in NFD again. Case is not folded, and
// the text is taken in the order it is stored. A byte that is part of no UTF-8 character stays
// where it is.
func (u *Unicode) Skeleton(text string) string {
	decomposed := NFD.Apply(text)
	out := make([]byte, 0, len(decomposed)+len(decomposed)/4)
	for i := 0; i < len(decomposed); {
		r, size := utf8.DecodeRuneInString(decomposed[i:])
		if isInvalidByte(r, size) {
			out = append(out, decomposed[i])
			i++
			continue
		}
		i += size
		if u.version >= V15_1 && IsDefaultIgnorable(r) {
			continue
		}
		if target, ok := u.confusable(r); ok {
			out = append(out, target...)
		} else {
			out = utf8.AppendRune(out, r)
		}
	}
	return NFD.Apply(string(out))
}

// Confusable reports whether first and second have one skeleton and are not the same text.
func (u *Unicode) Confusable(first, second string) bool {
	return first != second && u.Skeleton(first) == u.Skeleton(second)
}

// A Collision is two names of one skeleton, the first added to a ConfusableScope and the second
// after it.
type Collision struct {
	// First is the name that was added first, and is kept.
	First string
	// Second is the name added after it.
	Second string
}

// A ConfusableScope is a set of names that reports a look-alike. It keeps the first name added of
// each skeleton, and as many names as there are skeletons. Names kept are copies, so that a name
// that is a part of a larger text keeps none of it.
//
// A ConfusableScope is not safe for use from several goroutines at once. Its zero value is an empty
// scope of the Unicode of the Go running the program, Runtime. Its table is Go's own map, whose
// hash is seeded by the runtime, and a name made to collide in it cannot be.
type ConfusableScope struct {
	unicode *Unicode
	kept    map[string]string
}

// NewConfusableScope makes an empty scope of u.
func (u *Unicode) NewConfusableScope() *ConfusableScope {
	own := *u
	return &ConfusableScope{unicode: &own, kept: map[string]string{}}
}

func (s *ConfusableScope) skeleton(name string) string {
	if s.unicode == nil {
		s.unicode = Runtime()
	}
	return s.unicode.Skeleton(name)
}

// Add adds a name. Where a name of its skeleton is kept already and is another text, it answers the
// collision, the name kept and the name added, and the name added is not kept. A repeat of the name
// kept answers nothing.
func (s *ConfusableScope) Add(name string) (Collision, bool) {
	skeleton := s.skeleton(name)
	if kept, ok := s.kept[skeleton]; ok {
		if kept == name {
			return Collision{}, false
		}
		return Collision{First: kept, Second: strings.Clone(name)}, true
	}
	if s.kept == nil {
		s.kept = map[string]string{}
	}
	s.kept[skeleton] = strings.Clone(name)
	return Collision{}, false
}

// LookAlike answers the name kept of the skeleton of name, where it is another text, and adds
// nothing.
func (s *ConfusableScope) LookAlike(name string) (string, bool) {
	if kept, ok := s.kept[s.skeleton(name)]; ok && kept != name {
		return kept, true
	}
	return "", false
}

// Len is the number of names kept.
func (s *ConfusableScope) Len() int { return len(s.kept) }

// MarshalText answers an error: a scope has no text form, and encoding/json would write it as {}.
func (*ConfusableScope) MarshalText() ([]byte, error) {
	return nil, ErrNoText
}

// UnmarshalText answers ErrNoText, as MarshalText does.
func (*ConfusableScope) UnmarshalText([]byte) error {
	return ErrNoText
}

// FirstCollision is the first two names of a list that collide: what Add first answers of the names
// added, in order, to an empty scope.
func (u *Unicode) FirstCollision(names []string) (Collision, bool) {
	scope := u.NewConfusableScope()
	for _, name := range names {
		if c, ok := scope.Add(name); ok {
			return c, true
		}
	}
	return Collision{}, false
}

// RestrictedCharacter is the first character of text that is not Identifier_Status=Allowed in u's
// version and that the profile does not add, as a violation, RuleRestrictedCharacter, with its
// index and code point. U+200C and U+200D are passed over, since a violation of the profile judges
// them. A byte that is part of no UTF-8 character is one, with the code point U+FFFD.
func (u *Unicode) RestrictedCharacter(text string, profile Profile) (Violation, bool) {
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		switch {
		case isInvalidByte(r, size):
			return Violation{RuleRestrictedCharacter, i, utf8.RuneError}, true
		case r == ZWNJ || r == ZWJ || u.IsIdentifierAllowed(r) || profile.Adds(r):
		default:
			return Violation{RuleRestrictedCharacter, i, r}, true
		}
		i += size
	}
	return Violation{}, false
}

// Scripts are the scripts of text: the union of the Script_Extensions of its characters, without
// those characters whose set holds Common or Inherited, sorted by name. A byte that is part of no
// UTF-8 character is of the script Unknown.
func (u *Unicode) Scripts(text string) []Script {
	var union scriptSet
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		i += size
		set := u.extensions(r)
		if isInvalidByte(r, size) {
			set = scriptSet{}
			set.add(scriptUnknown)
		}
		if set.holdsCommonOrInherited() {
			continue
		}
		for j := range union.bits {
			union.bits[j] |= set.bits[j]
		}
	}
	return union.list()
}

// A RestrictionLevel is how few scripts and characters a text may have, the tightest first. Its
// zero value is ASCIIOnly.
type RestrictionLevel uint8

// The levels, the tightest first.
const (
	ASCIIOnly RestrictionLevel = iota
	SingleScript
	HighlyRestrictive
	ModeratelyRestrictive
	MinimallyRestrictive
	Unrestricted
)

var levelNames = [...]string{"ASCII_ONLY", "SINGLE_SCRIPT", "HIGHLY_RESTRICTIVE", "MODERATELY_RESTRICTIVE",
	"MINIMALLY_RESTRICTIVE", "UNRESTRICTED"}

// String is the name of the level, "SINGLE_SCRIPT".
func (l RestrictionLevel) String() string {
	if int(l) < len(levelNames) {
		return levelNames[l]
	}
	return "RestrictionLevel(" + itoa(int(l)) + ")"
}

// RestrictsScripts reports whether the level restricts the scripts of a text: every level but the
// last two.
func (l RestrictionLevel) RestrictsScripts() bool { return l < MinimallyRestrictive }

// RestrictsCharacters reports whether the level restricts the characters of a text: every level but
// the last.
func (l RestrictionLevel) RestrictsCharacters() bool { return l < Unrestricted }

// RestrictionLevel is the level of text by its scripts, UTS #39, Section 5.2, which is never
// Unrestricted: that is for a text with a character that a profile does not allow, which
// RestrictionLevelIn asks. An empty text is ASCIIOnly.
func (u *Unicode) RestrictionLevel(text string) RestrictionLevel {
	ascii := true
	resolved := scriptSet{all: true}
	apart := scriptSet{all: true} // The characters whose set has no Latin.
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		i += size
		if r >= 0x80 {
			ascii = false
		}
		var set scriptSet
		if isInvalidByte(r, size) {
			set.add(scriptUnknown)
		} else {
			set = u.augmented(r)
		}
		if set.all {
			continue
		}
		resolved.intersect(&set)
		if !set.has(scriptLatin) {
			apart.intersect(&set)
		}
	}
	switch {
	case ascii:
		return ASCIIOnly
	case !resolved.isEmpty():
		return SingleScript
	}
	var covering scriptSet
	covering.add(scriptJpan)
	covering.add(scriptHanb)
	covering.add(scriptKore)
	if apart.meets(&covering) {
		return HighlyRestrictive
	}
	var others scriptSet
	for _, id := range recommendedScripts[u.version] {
		if id != scriptLatin && id != scriptCyrillic && id != scriptGreek {
			others.add(id)
		}
	}
	if apart.meets(&others) {
		return ModeratelyRestrictive
	}
	return MinimallyRestrictive
}

// RestrictionLevelIn is the level of text under a profile: Unrestricted where the text has a
// restricted character under the profile, and the level by its scripts otherwise.
func (u *Unicode) RestrictionLevelIn(text string, profile Profile) RestrictionLevel {
	if _, ok := u.RestrictedCharacter(text, profile); ok {
		return Unrestricted
	}
	return u.RestrictionLevel(text)
}

// Admits reports whether level admits text: whether its level is that one or a tighter one. The
// last two levels admit every text.
func (u *Unicode) Admits(level RestrictionLevel, text string) bool {
	return level >= MinimallyRestrictive || u.RestrictionLevel(text) <= level
}

// AdmitsAlso is Admits where combinations of scripts are also admitted: as Admits, or where one of
// them covers the text, which is where it shares a script with the Script_Extensions of every
// character whose set is not every script. An empty combination covers only a text of no character.
// ASCIIOnly admits ASCII alone, whatever is listed. A script that is not one is no script of any
// text.
func (u *Unicode) AdmitsAlso(level RestrictionLevel, text string, also [][]Script) bool {
	if u.Admits(level, text) {
		return true
	}
	if level == ASCIIOnly {
		return false
	}
	for _, combination := range also {
		if u.covers(combination, text) {
			return true
		}
	}
	return false
}

// covers reports whether the combination of scripts covers text.
func (u *Unicode) covers(combination []Script, text string) bool {
	if len(combination) == 0 {
		return text == ""
	}
	var scripts scriptSet
	for _, s := range combination {
		if id, ok := scriptIDNamed(string(s)); ok {
			scripts.add(id)
		}
	}
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		i += size
		var set scriptSet
		if isInvalidByte(r, size) {
			set.add(scriptUnknown)
		} else {
			set = u.extensions(r)
		}
		if set.holdsCommonOrInherited() {
			continue
		}
		if !set.meets(&scripts) {
			return false
		}
	}
	return true
}

// AdmitsIn is Admits under a profile: as Admits, and, but for Unrestricted, where the text has no
// restricted character under the profile. It is not asked whether the text is an identifier of the
// profile.
func (u *Unicode) AdmitsIn(level RestrictionLevel, text string, profile Profile) bool {
	if !u.Admits(level, text) {
		return false
	}
	if level == Unrestricted {
		return true
	}
	_, restricted := u.RestrictedCharacter(text, profile)
	return !restricted
}
