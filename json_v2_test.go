//go:build go1.27

package identifier_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"strings"
	"testing"

	identifier "github.com/ltr8-io/ltr8-unicode-identifier-go"
)

// encoding/json/v2, from Go 1.27, answers otherwise than v1 in three places for the library's
// values: null sets a field to its zero value, text that is no UTF-8 is refused before it reaches
// UnmarshalText, and a refusal of UnmarshalText is inside a *json.SemanticError.
func TestJSONV2(t *testing.T) {
	// null sets the field to the zero value, which v1 leaves as it was. The zero Normalization is
	// NFC, the zero Version is 15.0 and the zero Unicode is the Unicode of 15.0.
	v := struct {
		N identifier.Normalization
		V identifier.Version
		U identifier.Unicode
	}{identifier.NFKD, identifier.V18_0, *identifier.Latest()}
	if err := json.Unmarshal([]byte(`{"N":null,"V":null,"U":null}`), &v); err != nil ||
		v.N != identifier.NFC || v.V != identifier.V15_0 || v.U.Version() != identifier.V15_0 {
		t.Errorf("null: %+v, %v", v, err)
	}

	// Text that is no UTF-8, and a lone surrogate, are refused by the package for JSON, and never
	// reach UnmarshalText: the field is as it was.
	for _, in := range []string{`{"N":"NF\ud800"}`, "{\"N\":\"NF\xff\"}"} {
		w := struct{ N identifier.Normalization }{identifier.NFKD}
		err := json.Unmarshal([]byte(in), &w)
		if _, ok := errors.AsType[*jsontext.SyntacticError](err); !ok {
			t.Errorf("%q: %T %v", in, err, err)
		}
		if errors.Is(err, identifier.ErrText) {
			t.Errorf("%q: the text reached UnmarshalText", in)
		}
		if w.N != identifier.NFKD {
			t.Errorf("%q: the field became %v", in, w.N)
		}
	}

	// A refusal of UnmarshalText is inside a *json.SemanticError, so it is found with errors.Is
	// and is not the error itself.
	w := struct{ N identifier.Normalization }{identifier.NFKD}
	err := json.Unmarshal([]byte(`{"N":"NOPE"}`), &w)
	if err == identifier.ErrText {
		t.Error("the refusal is the error itself")
	}
	if _, ok := errors.AsType[*json.SemanticError](err); !ok || !errors.Is(err, identifier.ErrText) {
		t.Errorf("%T %v", err, err)
	}
	long := struct{ V identifier.Version }{}
	if err := json.Unmarshal([]byte(`{"V":"`+strings.Repeat("1", 300)+`"}`), &long); !errors.Is(err, identifier.ErrText) {
		t.Errorf("a version of 300 bytes: %v", err)
	}

	// What is written is the name, and a value that is none is an error.
	out, err := json.Marshal(struct{ N identifier.Normalization }{identifier.NFKCCasefold})
	if err != nil || string(out) != `{"N":"NFKC_CASEFOLD"}` {
		t.Errorf("%s, %v", out, err)
	}
	if _, err := json.Marshal(struct{ N identifier.Normalization }{99}); err == nil {
		t.Error("a form that is none is written")
	}
	// A value with no exported field is an error both ways, never {}.
	if _, err := json.Marshal(struct{ P identifier.Profile }{}); !errors.Is(err, identifier.ErrNoText) {
		t.Errorf("a Profile is written: %v", err)
	}
	var p struct{ P identifier.Profile }
	if err := json.Unmarshal([]byte(`{"P":"x"}`), &p); !errors.Is(err, identifier.ErrNoText) {
		t.Errorf("a Profile is read: %v", err)
	}
}
