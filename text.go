package identifier

import "errors"

// The values of this package that are named have a text form, which encoding/json and the other
// encoders of the standard library use: a number would say nothing of a version or a rule. A struct
// with no exported field would be written as {}, and read from anything, so a Profile, a Parser, a
// ConfusableScope and a Unicode have a MarshalText and an UnmarshalText of their own: a Unicode's
// is its version, and the rest answer an error, since each is made of options or of a table and has
// no text.
//
// UnmarshalText of every type reads no more than DefaultMaxLength bytes: a longer text is refused
// before it is read, as a parser refuses one.

// ErrText is what an UnmarshalText answers for a text that is no value of the type.
var ErrText = errors.New("identifier: the text is no value of the type")

// ErrNoText is what a MarshalText or an UnmarshalText answers for a type that has no text form.
var ErrNoText = errors.New("identifier: the type has no text form")

func unmarshalName(text []byte, count int, name func(i int) string) (int, error) {
	if len(text) > DefaultMaxLength {
		return 0, ErrText
	}
	for i := 0; i < count; i++ {
		if string(text) == name(i) {
			return i, nil
		}
	}
	return 0, ErrText
}

// MarshalText is the version's text, "16.0". A value that is no version is an error.
func (v Version) MarshalText() ([]byte, error) {
	if int(v) >= len(versionNames) {
		return nil, ErrText
	}
	return []byte(v.String()), nil
}

// UnmarshalText reads the text of a version as ParseVersion does.
func (v *Version) UnmarshalText(text []byte) error {
	i, err := unmarshalName(text, len(versionNames), func(i int) string { return versionNames[i] })
	if err != nil {
		return err
	}
	*v = Version(i)
	return nil
}

// MarshalText is the version of u, "16.0".
func (u Unicode) MarshalText() ([]byte, error) { return u.version.MarshalText() }

// UnmarshalText makes u the Unicode of the version in the text. The Unicode that Of, Latest and
// Runtime give is the caller's own copy, so that decoding into it changes no other.
func (u *Unicode) UnmarshalText(text []byte) error {
	var v Version
	if err := v.UnmarshalText(text); err != nil {
		return err
	}
	u.version = v
	return nil
}

// MarshalText is the form's name, "NFC".
func (n Normalization) MarshalText() ([]byte, error) {
	if n > NoNormalization {
		return nil, ErrText
	}
	return []byte(n.String()), nil
}

// UnmarshalText reads the name of a form.
func (n *Normalization) UnmarshalText(text []byte) error {
	i, err := unmarshalName(text, int(NoNormalization)+1, func(i int) string { return Normalization(i).String() })
	if err != nil {
		return err
	}
	*n = Normalization(i)
	return nil
}

// MarshalText is the base's name, "XID".
func (b Base) MarshalText() ([]byte, error) {
	if b > NoBase {
		return nil, ErrText
	}
	return []byte(b.String()), nil
}

// UnmarshalText reads the name of a base.
func (b *Base) UnmarshalText(text []byte) error {
	i, err := unmarshalName(text, int(NoBase)+1, func(i int) string { return Base(i).String() })
	if err != nil {
		return err
	}
	*b = Base(i)
	return nil
}

// MarshalText is the rule's name, "MEDIAL_AT_END".
func (r Rule) MarshalText() ([]byte, error) {
	if int(r) >= len(ruleNames) {
		return nil, ErrText
	}
	return []byte(r.String()), nil
}

// UnmarshalText reads the name of a rule.
func (r *Rule) UnmarshalText(text []byte) error {
	i, err := unmarshalName(text, len(ruleNames), func(i int) string { return ruleNames[i] })
	if err != nil {
		return err
	}
	*r = Rule(i)
	return nil
}

// MarshalText is the constraint's name, "MAX_LENGTH".
func (c Constraint) MarshalText() ([]byte, error) {
	if c > MaxLength {
		return nil, ErrText
	}
	return []byte(c.String()), nil
}

// UnmarshalText reads the name of a constraint.
func (c *Constraint) UnmarshalText(text []byte) error {
	i, err := unmarshalName(text, 2, func(i int) string { return Constraint(i).String() })
	if err != nil {
		return err
	}
	*c = Constraint(i)
	return nil
}

// MarshalText is the level's name, "SINGLE_SCRIPT".
func (l RestrictionLevel) MarshalText() ([]byte, error) {
	if int(l) >= len(levelNames) {
		return nil, ErrText
	}
	return []byte(l.String()), nil
}

// UnmarshalText reads the name of a level.
func (l *RestrictionLevel) UnmarshalText(text []byte) error {
	i, err := unmarshalName(text, len(levelNames), func(i int) string { return levelNames[i] })
	if err != nil {
		return err
	}
	*l = RestrictionLevel(i)
	return nil
}

// MarshalText is the joining type's name, "DUAL_JOINING".
func (t JoiningType) MarshalText() ([]byte, error) {
	if int(t) >= len(joiningNames) {
		return nil, ErrText
	}
	return []byte(t.String()), nil
}

// UnmarshalText reads the name of a joining type.
func (t *JoiningType) UnmarshalText(text []byte) error {
	i, err := unmarshalName(text, len(joiningNames), func(i int) string { return joiningNames[i] })
	if err != nil {
		return err
	}
	*t = JoiningType(i)
	return nil
}

// MarshalText is the class's long name, "Right_To_Left".
func (c BidiClass) MarshalText() ([]byte, error) {
	if int(c) >= len(bidiNames) {
		return nil, ErrText
	}
	return []byte(c.String()), nil
}

// UnmarshalText reads the long name of a class.
func (c *BidiClass) UnmarshalText(text []byte) error {
	i, err := unmarshalName(text, len(bidiNames), func(i int) string { return bidiNames[i] })
	if err != nil {
		return err
	}
	*c = BidiClass(i)
	return nil
}

// MarshalText answers ErrNoText: a profile is made of options and has no text of its own, and
// encoding/json would write it as {}.
func (Profile) MarshalText() ([]byte, error) { return nil, ErrNoText }

// UnmarshalText answers ErrNoText, as MarshalText does.
func (*Profile) UnmarshalText([]byte) error { return ErrNoText }
