// Package tie_test is a caller that binds a field's type to one read and one write of a format by
// their signatures, as a schema-backed serializer does, with no table of names. It uses the public
// surface and nothing else.
//
// An identifier is a string, and so is the text as it was given: a format has two reads of each
// shape for a string, the identifier's and the text's, which no signature tells apart. A caller
// that binds by the type alone binds the identifier, the value that is kept and compared, as the
// Java's format says of its two; so the one name this caller knows is Parse's.
package tie_test

import (
	"reflect"
	"slices"
	"testing"

	identifier "ltr8.io/unicode-identifier"
)

// facets are what a schema says of a field of an identifier, shaped as a serializer's are.
type facets struct {
	form      identifier.Normalization
	minLength *int64
	maxLength *int64
}

func formatOf(t *testing.T, f facets) *identifier.Format {
	t.Helper()
	profile, err := identifier.NewProfile(identifier.ProfileOptions{Normalization: f.form})
	if err != nil {
		t.Fatal(err)
	}
	format, err := identifier.NewFormat(identifier.Options{Profile: profile, MinLength: f.minLength, MaxLength: f.maxLength})
	if err != nil {
		t.Fatal(err)
	}
	return format
}

var (
	errorType  = reflect.TypeFor[error]()
	bytesType  = reflect.TypeFor[[]byte]()
	stringType = reflect.TypeFor[string]()
	intType    = reflect.TypeFor[int]()
)

// found are the methods of the format of each shape for the type: (string) (T, error),
// (string, int, int) (T, error) and ([]byte, T) ([]byte, error), by name.
func found(format *identifier.Format, typ reflect.Type) map[string][]string {
	value := reflect.ValueOf(format)
	shapes := map[string]reflect.Type{
		"read":  reflect.FuncOf([]reflect.Type{stringType}, []reflect.Type{typ, errorType}, false),
		"range": reflect.FuncOf([]reflect.Type{stringType, intType, intType}, []reflect.Type{typ, errorType}, false),
		"write": reflect.FuncOf([]reflect.Type{bytesType, typ}, []reflect.Type{bytesType, errorType}, false),
	}
	out := map[string][]string{}
	for i := range value.NumMethod() {
		for shape, want := range shapes {
			if value.Method(i).Type() == want {
				out[shape] = append(out[shape], value.Type().Method(i).Name)
			}
		}
	}
	return out
}

func call(f reflect.Value, args ...any) (any, error) {
	in := make([]reflect.Value, len(args))
	for i, a := range args {
		in[i] = reflect.ValueOf(a)
	}
	out := f.Call(in)
	err, _ := out[1].Interface().(error)
	return out[0].Interface(), err
}

// A field of a string binds by shape to one write and to two reads of each shape, the identifier's
// and the text's, and no other type binds; the identifier's is the one bound.
func TestAFieldBindsByShape(t *testing.T) {
	for _, f := range []facets{{}, {form: identifier.NFKCCasefold}, {maxLength: new(int64(16))}} {
		format := formatOf(t, f)
		shapes := found(format, stringType)
		if !slices.Equal(shapes["read"], []string{"Parse", "ParseString"}) ||
			!slices.Equal(shapes["range"], []string{"ParseRange", "ParseStringRange"}) ||
			!slices.Equal(shapes["write"], []string{"AppendString"}) {
			t.Fatalf("%+v: the shapes of a string are %v", f, shapes)
		}
		value := reflect.ValueOf(format)
		read, readRange := value.MethodByName("Parse"), value.MethodByName("ParseRange")
		write := value.MethodByName(shapes["write"][0])
		text := "Cafe\u0301"
		want := "Caf\u00e9"
		if f.form == identifier.NFKCCasefold {
			want = "caf\u00e9"
		}
		got, err := call(read, text)
		if err != nil || got != want {
			t.Fatalf("%+v: read %q, %v", f, got, err)
		}
		ranged, err := call(readRange, "xx"+text+"yy", 2, 2+len(text))
		if err != nil || ranged != got {
			t.Fatalf("%+v: read of a range %q, %v", f, ranged, err)
		}
		written, err := call(write, []byte(nil), text)
		if err != nil || string(written.([]byte)) != text {
			t.Fatalf("%+v: written %q, %v", f, written, err)
		}
		if _, err := call(read, "1a"); err == nil {
			t.Fatalf("%+v: the read takes what the format refuses", f)
		}
		for _, other := range []reflect.Type{reflect.TypeFor[[]byte](), reflect.TypeFor[identifier.Violation]()} {
			if shapes := found(format, other); len(shapes) != 0 {
				t.Errorf("%v binds to %v", other, shapes)
			}
		}
	}
}

// name is a caller's own type of an identifier.
type name struct{ folded string }

// A caller's own type binds through the value function, closed over when the binding is made, and
// the write by the text it holds.
func TestACallersTypeBindsThroughTheValueFunction(t *testing.T) {
	format := formatOf(t, facets{form: identifier.NFKCCasefold})
	read := func(text string) (name, error) {
		return identifier.ParseValue(format, text, func(_ string, _, _ int, id string) name { return name{id} })
	}
	write := func(dst []byte, n name) ([]byte, error) { return format.AppendString(dst, n.folded) }
	got, err := read("Total")
	if err != nil || got != (name{"total"}) {
		t.Fatalf("%+v, %v", got, err)
	}
	out, err := write(nil, got)
	if err != nil || string(out) != "total" {
		t.Fatalf("%q, %v", out, err)
	}
}
