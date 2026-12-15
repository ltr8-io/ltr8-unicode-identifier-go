package identifier

import (
	"errors"
	"unicode"
)

// A Version is a version of Unicode that this library carries the tables of: the answers of a
// Unicode that are of a version, and no other, are the tables of 15.0 to 18.0. Its zero value is
// 15.0, the oldest. A value outside the constants is no version, and a function that is given one
// panics.
type Version uint8

// The versions carried.
const (
	V15_0 Version = iota
	V15_1
	V16_0
	V17_0
	V18_0
)

var versionNames = [...]string{"15.0", "15.1", "16.0", "17.0", "18.0"}

// String is the version's text, "16.0". A value that is no version prints as Version(n).
func (v Version) String() string {
	if int(v) < len(versionNames) {
		return versionNames[v]
	}
	return "Version(" + itoa(int(v)) + ")"
}

// Versions are the versions carried, the oldest first.
func Versions() []Version { return []Version{V15_0, V15_1, V16_0, V17_0, V18_0} }

// ErrVersion is what ParseVersion answers for a text that is not the text of a version carried.
var ErrVersion = errors.New("identifier: not a version of Unicode that is carried: 15.0, 15.1, 16.0, 17.0 or 18.0")

// ParseVersion reads the text of a version, "16.0": the whole text and exactly that, so "16",
// "16.0.0" and " 16.0" are refused with ErrVersion.
func ParseVersion(text string) (Version, error) {
	for i, name := range versionNames {
		if text == name {
			return Version(i), nil
		}
	}
	return 0, ErrVersion
}

// Unicode is the way in to what the tables of one version of Unicode answer: Identifier_Status,
// Script_Extensions, the confusables, and the rules of a skeleton and a restriction level. A
// Unicode is a small value. Of, Latest and Runtime each give a pointer to a copy of their own, so
// that no value is shared between callers and one that is decoded into changes nobody else's: two
// of the same version are equal as values (*a == *b) and not as pointers. The zero Unicode is the
// Unicode of 15.0, the oldest. Its methods may be called from any number of goroutines.
//
// A nil *Unicode panics where it is used, as the standard library's types do.
type Unicode struct {
	version Version
}

const carried = int(V18_0) + 1

// Of is the Unicode of a version, whatever version the Go that runs the program carries. It panics
// for a value that is no version.
func Of(version Version) *Unicode {
	if int(version) >= carried {
		panic("identifier: " + version.String() + " is no version of Unicode that is carried")
	}
	return &Unicode{version}
}

// Latest is the Unicode of the newest version carried, 18.0.
func Latest() *Unicode { return &Unicode{V18_0} }

// Runtime is the Unicode of the version that the Go running the program carries (unicode.Version):
// the newest version carried that is not newer, or the oldest carried where there is none. It
// prints nothing where the host's version is not carried, and the Unicode says which version it is
// of.
func Runtime() *Unicode { return Of(HostVersion()) }

// HostVersion is the version Runtime stands for: unicode.Version, as far as the library carries
// it.
func HostVersion() Version {
	major, minor := hostMajorMinor()
	found := V15_0
	for i, name := range versionNames {
		if !newerThan(name, major, minor) {
			found = Version(i)
		}
	}
	return found
}

// hostMajorMinor reads unicode.Version, "15.0.0".
func hostMajorMinor() (major, minor int) {
	text := unicode.Version
	n := 0
	field := 0
	for i := 0; i <= len(text); i++ {
		if i == len(text) || text[i] == '.' {
			switch field {
			case 0:
				major = n
			case 1:
				minor = n
			}
			field++
			n = 0
			continue
		}
		if text[i] >= '0' && text[i] <= '9' {
			n = n*10 + int(text[i]-'0')
		}
	}
	return major, minor
}

// newerThan reports whether the version named "16.0" is newer than major.minor.
func newerThan(name string, major, minor int) bool {
	m := int(name[0]-'0')*10 + int(name[1]-'0')
	n := int(name[3] - '0')
	return m > major || m == major && n > minor
}

// Version is the version of Unicode that u's tables are of.
func (u *Unicode) Version() Version { return u.version }

// itoa is strconv.Itoa for a small number, so that a program that asks for a version links no
// more of strconv.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

// hostBefore reports whether the Go's Unicode is older than major.minor.
func hostBefore(major, minor int) bool {
	m, n := hostMajorMinor()
	return m < major || m == major && n < minor
}
