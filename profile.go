package identifier

import (
	"sort"
	"unicode"
	"unicode/utf8"
)

// A Base is the set of characters that a profile starts from for Start or for Continue. Its zero
// value is XID, the base of the plain profile.
type Base uint8

// The bases.
const (
	// XID is XID_Start for Start and XID_Continue for Continue.
	XID Base = iota
	// ID is ID_Start and ID_Continue.
	ID
	// ASCII is the members of XID below U+0080: the letters, and for Continue the digits and U+005F
	// too.
	ASCII
	// NoBase is the empty set.
	NoBase
)

var baseNames = [...]string{"XID", "ID", "ASCII", "NONE"}

// String is the name of the base: "XID", "ID", "ASCII" or "NONE".
func (b Base) String() string {
	if int(b) < len(baseNames) {
		return baseNames[b]
	}
	return "Base(" + itoa(int(b)) + ")"
}

// ProfileOptions declares a profile. Each set of characters is a text whose order and repetitions
// mean nothing, and which must be UTF-8. The zero value declares the plain profile: XID for Start
// and Continue, four empty sets and NFC.
type ProfileOptions struct {
	// StartBase and ContinueBase are the sets to start from.
	StartBase, ContinueBase Base
	// StartAdd and ContinueAdd are the characters added to Start and to Continue.
	StartAdd, ContinueAdd string
	// Medial are the medial characters, which may stand between two Continue characters.
	Medial string
	// Exclude are the characters taken out of Start and Continue, though not out of the medial
	// ones.
	Exclude string
	// Normalization is the form that an identifier is in.
	Normalization Normalization
}

// A Profile is a definition of an identifier by UAX #31's D1: Start, then Continue characters, then
// any number of a medial character and Continue characters. Its sets are kept as one canonical text
// each, so that two profiles of the same sets are ==, and no more than the text of each is held.
//
//	identifier := Start Continue* (Medial Continue+)*
//	Start      := (the Start base plus its additions) minus the exclusions
//	Continue   := (the Continue base plus its additions) minus the exclusions
//
// The zero Profile is the plain one and is coherent. A Profile that NewProfile gives is coherent
// too, and a caller has no other way to make one. A Profile is immutable and may be used by any
// number of goroutines.
type Profile struct {
	startBase, continueBase Base
	norm                    Normalization
	// Each set is 4 bytes a code point, big-endian, ascending, none twice.
	startAdd, continueAdd, medial, exclude string
}

// NewProfile makes the profile that o declares. It answers a *ProfileError where the profile admits
// nothing or is ambiguous, with every fault, and an *OptionError where a base or a form is none or
// a set is no UTF-8. The Profile beside an error is the zero one, which is the plain profile and
// not the one declared.
func NewProfile(o ProfileOptions) (Profile, error) {
	if o.StartBase > NoBase {
		return Profile{}, &OptionError{"StartBase", "is no base"}
	}
	if o.ContinueBase > NoBase {
		return Profile{}, &OptionError{"ContinueBase", "is no base"}
	}
	if o.Normalization > NoNormalization {
		return Profile{}, &OptionError{"Normalization", "is no form"}
	}
	var p Profile
	p.startBase, p.continueBase, p.norm = o.StartBase, o.ContinueBase, o.Normalization
	for _, f := range []struct {
		name string
		from string
		to   *string
	}{
		{"StartAdd", o.StartAdd, &p.startAdd}, {"ContinueAdd", o.ContinueAdd, &p.continueAdd},
		{"Medial", o.Medial, &p.medial}, {"Exclude", o.Exclude, &p.exclude},
	} {
		set, ok := canonicalSet(f.from)
		if !ok {
			return Profile{}, &OptionError{f.name, "is not UTF-8"}
		}
		*f.to = set
	}
	if violations := p.incoherence(); len(violations) > 0 {
		return Profile{}, &ProfileError{Violations: violations}
	}
	return p, nil
}

// Options is what declares p: every set as the characters in the order of their code points, and
// every default stated.
func (p Profile) Options() ProfileOptions {
	return ProfileOptions{
		StartBase: p.startBase, ContinueBase: p.continueBase,
		StartAdd: setText(p.startAdd), ContinueAdd: setText(p.continueAdd),
		Medial: setText(p.medial), Exclude: setText(p.exclude), Normalization: p.norm,
	}
}

// Normalization is the form that an identifier of the profile is in.
func (p Profile) Normalization() Normalization { return p.norm }

// canonicalSet is the characters of text as a set: 4 bytes each, ascending, none twice. It fails
// for a text that is no UTF-8.
func canonicalSet(text string) (string, bool) {
	if text == "" {
		return "", true
	}
	if !utf8.ValidString(text) {
		return "", false
	}
	runes := make([]rune, 0, len(text))
	for _, r := range text {
		runes = append(runes, r)
	}
	sort.Slice(runes, func(i, j int) bool { return runes[i] < runes[j] })
	out := make([]byte, 0, 4*len(runes))
	for i, r := range runes {
		if i > 0 && r == runes[i-1] {
			continue
		}
		out = append(out, byte(r>>24), byte(r>>16), byte(r>>8), byte(r))
	}
	return string(out), true
}

func setLen(set string) int { return len(set) / 4 }

func setAt(set string, i int) rune {
	return rune(set[4*i])<<24 | rune(set[4*i+1])<<16 | rune(set[4*i+2])<<8 | rune(set[4*i+3])
}

// inSet reports whether r is in the set, by a binary search of its text.
func inSet(set string, r rune) bool {
	if set == "" {
		return false
	}
	lo, hi := 0, setLen(set)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if setAt(set, mid) < r {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo < setLen(set) && setAt(set, lo) == r
}

func setText(set string) string {
	out := make([]rune, setLen(set))
	for i := range out {
		out[i] = setAt(set, i)
	}
	return string(out)
}

func baseStart(b Base, r rune) bool {
	switch b {
	case XID:
		return IsXIDStart(r)
	case ID:
		return IsIDStart(r)
	case ASCII:
		return r < 0x80 && IsIDStart(r)
	}
	return false
}

func baseContinue(b Base, r rune) bool {
	switch b {
	case XID:
		return IsXIDContinue(r)
	case ID:
		return IsIDContinue(r)
	case ASCII:
		return r < 0x80 && IsIDContinue(r)
	}
	return false
}

// IsStart reports whether r is a Start character: in the Start base or its additions, and not
// excluded.
func (p Profile) IsStart(r rune) bool {
	return valid(r) && !inSet(p.exclude, r) && (baseStart(p.startBase, r) || inSet(p.startAdd, r))
}

// IsContinue reports whether r is a Continue character: in the Continue base or its additions, and
// not excluded.
func (p Profile) IsContinue(r rune) bool {
	return valid(r) && !inSet(p.exclude, r) && (baseContinue(p.continueBase, r) || inSet(p.continueAdd, r))
}

// IsMedial reports whether r is one of the medial characters. An exclusion does not take one out.
func (p Profile) IsMedial(r rune) bool { return valid(r) && inSet(p.medial, r) }

// IsIdentifierCharacter reports whether r is a Start, Continue or medial character.
func (p Profile) IsIdentifierCharacter(r rune) bool {
	return p.IsStart(r) || p.IsContinue(r) || p.IsMedial(r)
}

// Adds reports whether the profile itself adds r, to Start, to Continue or to the medial
// characters, whether it is excluded or not.
func (p Profile) Adds(r rune) bool {
	return valid(r) && (inSet(p.startAdd, r) || inSet(p.continueAdd, r) || inSet(p.medial, r))
}

// incoherence is every fault of the profile, in the order of docs/answers.md of the hub: an empty
// Start set, each medial character that is Start or Continue, and each addition that cannot be
// seen.
func (p Profile) incoherence() []Violation {
	var out []Violation
	if !p.hasStart() {
		out = append(out, Violation{RuleEmptyStartSet, -1, -1})
	}
	for i := 0; i < setLen(p.medial); i++ {
		if r := setAt(p.medial, i); p.IsStart(r) || p.IsContinue(r) {
			out = append(out, Violation{RuleMedialAlsoStartOrContinue, -1, r})
		}
	}
	for _, set := range []string{p.startAdd, p.continueAdd, p.medial} {
		for i := 0; i < setLen(set); i++ {
			r := setAt(set, i)
			if IsDefaultIgnorable(r) || unicode.Is(unicode.Cc, r) || IsWhitespace(r) && r != ' ' {
				out = append(out, Violation{RuleInvisibleAddition, -1, r})
			}
		}
	}
	return out
}

// hasStart reports whether any character is Start. A base is searched in the order of its code
// points and no further than the first one that is not excluded.
func (p Profile) hasStart() bool {
	for i := 0; i < setLen(p.startAdd); i++ {
		if !inSet(p.exclude, setAt(p.startAdd, i)) {
			return true
		}
	}
	switch p.startBase {
	case NoBase:
		return false
	case ASCII:
		for r := rune('A'); r <= 'z'; r++ {
			if IsIDStart(r) && !inSet(p.exclude, r) {
				return true
			}
		}
		return false
	}
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if baseStart(p.startBase, r) && !inSet(p.exclude, r) {
			return true
		}
	}
	return false
}

// Violation says what is wrong with text as an identifier of the profile, and whether anything is.
// The text is judged whole first, and then from the left, and the first thing wrong is the answer.
// A joiner's context is asked of the text as it is, whatever the profile's form. A byte that is
// part of no UTF-8 character is in no set, and is a violation with the CodePoint U+FFFD.
func (p Profile) Violation(text string) (Violation, bool) {
	if text == "" {
		return Violation{RuleEmpty, -1, -1}, true
	}
	if !p.norm.IsNormalized(text) {
		return Violation{RuleNotNormalized, -1, -1}, true
	}
	return p.judge(text)
}

// judge is Violation of a text that is not empty and is in the form.
func (p Profile) judge(text string) (Violation, bool) {
	medial := false
	last := 0
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		bad := isInvalidByte(r, size)
		if bad {
			r = utf8.RuneError
		}
		switch {
		case i == 0:
			if bad || !p.IsStart(r) {
				return Violation{RuleNotStartCharacter, 0, r}, true
			}
		case !bad && p.IsContinue(r):
			if (r == ZWNJ || r == ZWJ) && !JoinerPermitted(text, i) {
				return Violation{RuleJoinerOutOfContext, i, r}, true
			}
		case !bad && p.IsMedial(r):
			if medial {
				return Violation{RuleMedialAfterMedial, i, r}, true
			}
			medial = true
			last = i
			i += size
			continue
		default:
			return Violation{RuleNotIdentifierCharacter, i, r}, true
		}
		medial = false
		last = i
		i += size
	}
	if medial {
		r, _ := utf8.DecodeRuneInString(text[last:])
		return Violation{RuleMedialAtEnd, last, r}, true
	}
	return Violation{}, false
}

// IdentifierEnd is where the identifier that starts at byte index from ends: the end of the longest
// run from there with the shape above, or from itself where no Start character stands there. A
// medial character is part of the run only where a Continue character follows it. Neither the form
// nor a joiner's context is asked. The end of the text is an index, and an index outside it panics,
// as slicing does. An index inside a character is as one at a byte that is part of no character: no
// identifier starts there.
func (p Profile) IdentifierEnd(text string, from int) int {
	_ = text[from:]
	r, size := utf8.DecodeRuneInString(text[from:])
	if size == 0 || isInvalidByte(r, size) || !p.IsStart(r) {
		return from
	}
	end := from + size
	for at := end; at < len(text); {
		r, size := utf8.DecodeRuneInString(text[at:])
		if isInvalidByte(r, size) {
			break
		}
		if p.IsContinue(r) {
			at += size
			end = at
			continue
		}
		if !p.IsMedial(r) || at+size >= len(text) {
			break
		}
		next, n := utf8.DecodeRuneInString(text[at+size:])
		if isInvalidByte(next, n) || !p.IsContinue(next) {
			break
		}
		at += size
	}
	return end
}
