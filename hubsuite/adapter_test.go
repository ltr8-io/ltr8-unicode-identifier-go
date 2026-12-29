package hubsuite_test

// The adapter of ltr8-unicode-identifier: the one file of the reader that names the library,
// stating it as the shared files ask it (adapter.md of the reader's notes lists what an adapter
// states).

import (
	"errors"
	"fmt"
	"reflect"
	"slices"

	identifier "ltr8.io/unicode-identifier"
)

// The commit of the hub the figures are of, which scripts/fetch-references.sh fetches.
const uidPin = "ec686f6255a1928665003d5ad969ce2b243de3cf"

func uidIsInt(v any) bool { _, ok := v.(int64); return ok }

// uidIsText is a text value as a case writes it: a string, or code points that hold a lone
// surrogate.
func uidIsText(v any) bool {
	switch v.(type) {
	case string, Lone:
		return true
	}
	return false
}

func uidOneOf(names ...string) Shape {
	return func(v any) bool { s, ok := v.(string); return ok && slices.Contains(names, s) }
}

var (
	uidBases = map[string]identifier.Base{"XID": identifier.XID, "ID": identifier.ID,
		"ASCII": identifier.ASCII, "NONE": identifier.NoBase}
	uidForms = map[string]identifier.Normalization{"NFC": identifier.NFC, "NFD": identifier.NFD,
		"NFKC": identifier.NFKC, "NFKD": identifier.NFKD, "NFKC_CASEFOLD": identifier.NFKCCasefold,
		"ASCII_CASEFOLD": identifier.ASCIICasefold, "NONE": identifier.NoNormalization}
)

var uidListing = Listing{
	Options: map[string]Shape{
		"start_base":    uidOneOf("XID", "ID", "ASCII", "NONE"),
		"continue_base": uidOneOf("XID", "ID", "ASCII", "NONE"),
		"start_add":     uidIsText, "continue_add": uidIsText, "medial": uidIsText, "exclude": uidIsText,
		"normalization": uidOneOf("NONE", "NFC", "NFD", "NFKC", "NFKD", "NFKC_CASEFOLD", "ASCII_CASEFOLD"),
		"min_length":    uidIsInt, "max_length": uidIsInt,
	},
	Reasons: map[string]bool{"EMPTY": true, "INPUT_LENGTH": true, "MARKS_IN_A_ROW": true,
		"NOT_START_CHARACTER": true, "JOINER_OUT_OF_CONTEXT": true, "MEDIAL_AFTER_MEDIAL": true,
		"NOT_IDENTIFIER_CHARACTER": true, "MEDIAL_AT_END": true},
	Constraints:  []string{"min_length", "max_length"},
	Value:        func(v any) bool { _, ok := v.(string); return ok },
	Defaults:     []string{"start_base", "continue_base", "normalization", "min_length", "max_length"},
	ValueLengths: []string{"min_length", "max_length"},
	Limits:       []string{"INPUT_LENGTH", "MARKS_IN_A_ROW"},
}

// uidText is a text value of a case's options as a Go string; one of a lone surrogate is none.
func uidText(options map[string]any, name string) (string, error) {
	switch v := options[name].(type) {
	case nil:
		return "", nil
	case string:
		return v, nil
	}
	return "", fmt.Errorf("the option %s holds a lone surrogate, which a Go string cannot", name)
}

// uidOptions is the options of a case: the profile, made by NewProfile, and the lengths. A profile
// NewProfile refuses is an error here, since the factory takes a profile made.
func uidOptions(options map[string]any, callers *Callers) (any, error) {
	var p identifier.ProfileOptions
	var ok bool
	if name, set := options["start_base"].(string); set {
		if p.StartBase, ok = uidBases[name]; !ok {
			return nil, fmt.Errorf("no base %q", name)
		}
	}
	if name, set := options["continue_base"].(string); set {
		if p.ContinueBase, ok = uidBases[name]; !ok {
			return nil, fmt.Errorf("no base %q", name)
		}
	}
	if name, set := options["normalization"].(string); set {
		if p.Normalization, ok = uidForms[name]; !ok {
			return nil, fmt.Errorf("no form %q", name)
		}
	}
	for _, set := range []struct {
		name string
		to   *string
	}{{"start_add", &p.StartAdd}, {"continue_add", &p.ContinueAdd}, {"medial", &p.Medial}, {"exclude", &p.Exclude}} {
		text, err := uidText(options, set.name)
		if err != nil {
			return nil, err
		}
		*set.to = text
	}
	profile, err := identifier.NewProfile(p)
	if err != nil {
		// The profile's own refusal, a step of the options (StepRefusals), returned as it is.
		return nil, err
	}
	o := identifier.Options{Profile: profile}
	if n, set := options["min_length"].(int64); set {
		o.MinLength = &n
	}
	if n, set := options["max_length"].(int64); set {
		o.MaxLength = &n
	}
	if callers != nil {
		if r, ok := callers.Read.(identifier.ReadRefusal); ok {
			o.ReadRefusal = r
		}
		if w, ok := callers.Write.(identifier.WriteRefusal); ok {
			o.WriteRefusal = w
		}
	}
	return o, nil
}

// ── the reads ───────────────────────────────────────────────────────────────────────────────

// uidAnswered marks a value function's answer, which a read through it answers.
type uidAnswered struct{}

func uidValueFunction(calls *Calls) []any {
	return []any{identifier.Value[any](func(text string, from, to int, id string) any {
		calls.Of = append(calls.Of, []any{text, from, to, id})
		return uidAnswered{}
	})}
}

// uidThroughCalls is the identifier a value function was handed, once.
func uidThroughCalls(v any, calls *Calls) (any, error) {
	if _, ok := v.(uidAnswered); !ok || len(calls.Of) != 1 {
		return nil, fmt.Errorf("the value function was called %d times", len(calls.Of))
	}
	id, ok := calls.Of[0][3].(string)
	if !ok {
		return nil, errors.New("the value function was handed no identifier")
	}
	return id, nil
}

func uidThroughString(v any, _ *Calls) (any, error) {
	if s, ok := v.(string); ok {
		return s, nil
	}
	return nil, fmt.Errorf("ParseString answered a %T", v)
}

func uidAsGiven(_ any, text string) any { return text }

var uidReads = []Read{
	{Name: "Parse", Kind: Raising},
	{Name: "TryParse", Kind: Quiet},
	{Name: "Valid", Kind: Whether},
	{Name: "ParseString", Kind: Raising, Answer: uidThroughString, Expected: uidAsGiven},
	{Name: "TryParseString", Kind: Quiet, Answer: uidThroughString, Expected: uidAsGiven},
	{Name: "ParseValue", Kind: Raising, Extra: uidValueFunction, Answer: uidThroughCalls,
		Func: [3]any{identifier.ParseValue[any], identifier.ParseValueRange[any], identifier.ParseValueBytes[any]}},
	{Name: "TryParseValue", Kind: Quiet, Extra: uidValueFunction, Answer: uidThroughCalls,
		Func: [3]any{identifier.TryParseValue[any], identifier.TryParseValueRange[any], identifier.TryParseValueBytes[any]}},
}

// ── the refusals ────────────────────────────────────────────────────────────────────────────

func uidHanded(method string, h map[string]any) PortRefusal {
	p := PortRefusal{Index: -1, Count: -1}
	at := func(k string) int { n, _ := h[k].(int); return n }
	switch method {
	case "Syntax":
		p.Kind, p.Name, p.Index = KindSyntax, fmt.Sprint(h["rule"]), at("index")
	case "Length":
		count, _ := h["count"].(int64)
		p.Kind, p.Name, p.Count, p.Bound = KindConstraint, fmt.Sprint(h["constraint"]), count, h["bound"]
	case "Limit":
		p.Kind, p.Name, p.Index, p.Bound = KindLimit, fmt.Sprint(h["limit"]), at("index"), h["bound"]
	default:
		p.Kind, p.Name = "no refusal of the library", method
	}
	return p
}

func uidRefusal(err error) (PortRefusal, bool) {
	switch e := err.(type) {
	case *identifier.SyntaxError:
		return PortRefusal{Kind: KindSyntax, Name: e.Rule.String(), Index: e.Index, Count: -1}, true
	case *identifier.ConstraintError:
		return PortRefusal{Kind: KindConstraint, Name: e.Constraint.String(), Index: -1, Count: e.Count, Bound: e.Bound}, true
	case *identifier.LimitError:
		return PortRefusal{Kind: KindLimit, Name: string(e.Limit), Index: e.Index, Count: -1, Bound: e.Bound}, true
	}
	return PortRefusal{}, false
}

type uidCallerRead struct{ c *Caller }

func (r uidCallerRead) Syntax(text string, from, to int, f *identifier.Format, rule identifier.Rule, index int, value string, valueIndex int) error {
	return r.c.Call("Syntax", text, from, to, f, rule, index, value, valueIndex)
}

func (r uidCallerRead) Length(text string, from, to int, f *identifier.Format, constraint identifier.Constraint, count, bound int64) error {
	return r.c.Call("Length", text, from, to, f, constraint, count, bound)
}

func (r uidCallerRead) Limit(text string, from, to int, f *identifier.Format, limit identifier.Limit, bound int64, index int) error {
	return r.c.Call("Limit", text, from, to, f, limit, bound, index)
}

type uidCallerWrite struct{ c *Caller }

func (r uidCallerWrite) Syntax(text string, f *identifier.Format, rule identifier.Rule, index int, value string, valueIndex int) error {
	return r.c.Call("Syntax", text, f, rule, index, value, valueIndex)
}

func (r uidCallerWrite) Length(f *identifier.Format, constraint identifier.Constraint, count, bound int64) error {
	return r.c.Call("Length", f, constraint, count, bound)
}

func (r uidCallerWrite) Limit(text string, f *identifier.Format, limit identifier.Limit, bound int64, index int) error {
	return r.c.Call("Limit", text, f, limit, bound, index)
}

// ── the format ──────────────────────────────────────────────────────────────────────────────

// The lengths a case's options hold where they do not set them.
var uidLengthDefaults = map[string]int64{"min_length": 0, "max_length": identifier.DefaultMaxLength}

// uidReadAgain is a text read again for its value: the lengths left out, and the greatest
// max_length, 2,048, put in (A write, A value written again).
func uidReadAgain(options map[string]any) map[string]any {
	out := without(options, []string{"min_length", "max_length"})
	out["max_length"] = int64(identifier.UpperMaxLength)
	return out
}

// uidFirstTwo is the first two code points of a case's input, which a refusal holds nothing of.
func uidFirstTwo(c *Case) []string { return []string{string(c.Input[:min(2, len(c.Input))])} }

var uidFormat = &FormatAdapter{
	Listing:      uidListing,
	Factory:      identifier.NewFormat,
	Options:      uidOptions,
	StandardName: "Standard",
	Standard:     identifier.Standard,
	Reads:        uidReads,
	// The one write is of a text, and an identifier is a text: the write of a value read again is
	// the same write of its text (A write, A value written again).
	Writes: []Write{{Name: "Append", Check: "Writable", Args: func(_, held any) ([]any, bool) {
		s, ok := held.(string)
		return []any{s}, ok
	}}},
	WriteText: &WriteText{"Append", "Writable"},
	Refusals:  [2]reflect.Type{reflect.TypeFor[identifier.ReadRefusal](), reflect.TypeFor[identifier.WriteRefusal]()},
	Callers:   func(r, w *Caller) (any, any) { return uidCallerRead{r}, uidCallerWrite{w} },
	Handed:    uidHanded,
	RefusalTypes: map[Kind]reflect.Type{
		KindSyntax:     reflect.TypeFor[*identifier.SyntaxError](),
		KindConstraint: reflect.TypeFor[*identifier.ConstraintError](),
		KindLimit:      reflect.TypeFor[*identifier.LimitError](),
	},
	OptionsRefusal: reflect.TypeFor[*identifier.OptionError](),
	StepRefusals:   []reflect.Type{reflect.TypeFor[*identifier.ProfileError]()},
	Value: func(fields any) (any, error) {
		if s, ok := fields.(string); ok {
			return s, nil
		}
		return nil, fmt.Errorf("the value %v is no Go string", fields)
	},
	Fields: func(v any) (any, error) {
		if s, ok := v.(string); ok {
			return s, nil
		}
		return nil, fmt.Errorf("a %T, and not an identifier", v)
	},
	ReadAgain:    uidReadAgain,
	Around:       [2]string{"\U0001F40D\xff", "\xfe\U0001F980"},
	AroundOctets: [2][]byte{[]byte("\xc2\xa7\xff"), []byte("\xfe\xe2\x80\xa0")},
	Continues:    [2]string{"a", "b"},
	OptionDefault: func(option string) (int64, bool) {
		n, ok := uidLengthDefaults[option]
		return n, ok
	},
	HiddenParts: uidFirstTwo,
	Unasked: map[string]string{
		"Profile":   "an accessor of an option, which the format the case's options make holds",
		"MinLength": "an accessor of an option, which the format the case's options make holds",
		"MaxLength": "an accessor of an option, which the format the case's options make holds",
	},
}

// ── the capabilities ────────────────────────────────────────────────────────────────────────

// uidJoiners marks a case of the hub's capability joiners: its input holds U+200C or U+200D, its
// continue_base is XID or ID, set or by default, and its normalization is not NFKC_CASEFOLD
// (The capabilities).
func uidJoiners(c *Case) bool {
	if !slices.Contains(c.Input, '\u200c') && !slices.Contains(c.Input, '\u200d') {
		return false
	}
	if base, set := c.Options["continue_base"].(string); set && base != "XID" && base != "ID" {
		return false
	}
	return c.Options["normalization"] != "NFKC_CASEFOLD"
}

// uidDeclared is what the port lacks: a lone surrogate always, and the joiners on a host of
// Unicode 15.0, where U+200C and U+200D are no XID_Continue.
func uidDeclared() map[string]string {
	out := map[string]string{
		capLone: "a Go string is of bytes, and holds no lone surrogate; the port reads octets, and " +
			"refuses each octet of no UTF-8 as a lone surrogate is refused",
	}
	if identifier.HostVersion() < identifier.V15_1 {
		out["joiners"] = "the host is of Unicode 15.0, where U+200C and U+200D are no XID_Continue, so " +
			"the format refuses them where the cases read them; TestCorePropertiesAgainstTheFile holds the " +
			"host's XID_Continue"
	}
	return out
}

const uidTables = "a table of the host's Unicode, which no case states; "

func portAdapter() *Adapter {
	return &Adapter{
		Hub: "ltr8-unicode-identifier", Pin: uidPin, Root: "..", Fetched: ".references/hubs/ltr8-unicode-identifier",
		Script: "../scripts/fetch-references.sh", Source: "..",
		Formats: map[string]*FormatAdapter{"identifier": uidFormat},
		Counts:  uidCountsOfTheHost(),
		SetAside: map[string]string{
			"NewProfile":          "the maker of a profile, which the adapter's Options calls of every case's options; TestAnIncoherentProfileIsRefused",
			"IsIDStart":           uidTables + "TestCorePropertiesAgainstTheFile",
			"IsIDContinue":        uidTables + "TestCorePropertiesAgainstTheFile",
			"IsXIDStart":          uidTables + "TestCorePropertiesAgainstTheFile",
			"IsXIDContinue":       uidTables + "TestCorePropertiesAgainstTheFile",
			"IsDefaultIgnorable":  uidTables + "TestCorePropertiesAgainstTheFile",
			"IsWhitespace":        uidTables + "TestWhiteSpaceAgainstTheFile",
			"IsPatternWhitespace": uidTables + "TestWhiteSpaceAgainstTheFile",
			"ScriptOf":            uidTables + "TestScriptAgainstTheFile",
			"JoiningTypeOf":       uidTables + "TestJoiningTypeAgainstTheFile",
			"BidiClassOf":         uidTables + "TestBidiClassAgainstTheFile",
			"IsVirama":            uidTables + "TestViramaAgainstTheFile",
			"JoinerPermitted":     "the contexts of a joiner of UTS #39, asked of a text alone; TestAJoinerStandsBetweenTransparentMarksOfBothSides",
			"ScriptNamed":         "a script by its name, which no case states; TestAScriptIsFoundByItsLongName",
			"HostVersion":         "the host's version of Unicode, by which the tables of the host are read; TestCorePropertiesAgainstTheFile",
			"Versions":            "the versions of UTS #39's data the library carries, which no case states; TestAVersionIsReadFromItsWholeText",
			"ParseVersion":        "the same; TestAVersionIsReadFromItsWholeText",
			"Of":                  "the same; TestAVersionIsReadFromItsWholeText",
			"Latest":              "the same; TestAVersionIsReadFromItsWholeText",
			"Runtime":             "the same; TestAVersionIsReadFromItsWholeText",
			"ErrVersion":          "the same; TestAVersionIsReadFromItsWholeText",
			"ErrText":             "the error of a text form, which no case states; TestATextThatNamesNoValueIsErrText",
			"ErrNoText":           "the same; TestTextForms",
		},
		Refusal:  uidRefusal,
		Declared: uidDeclared(),
		Own:      map[string]func(*Case) bool{"joiners": uidJoiners},
		Sections: map[string]Section{
			"The format":                     {Why: "the order of the judgements, asked through each case's answer"},
			"The value":                      {Why: "the identifier as a text, compared code point by code point through each read"},
			"A write":                        {Why: "the write of a text, asked of every case with input, and of each value read again"},
			"The version of Unicode":         {Why: "the versions a case holds alike; joiners is the run's declaration on a host of 15.0"},
			"Allowed differences":            {Why: "a greatest length of 0 as one not set, which this port does not read so: it refuses it as the cases state"},
			"The choices":                    {Why: "the choices within families, asked through their cases"},
			"How the answers are worked out": {Why: "the hub's tools, which ask no port"},
			"Disputed cases":                 {Why: "no case is disputed, and the reader reads none"},
			"The tools":                      {Why: "the hub's tools, of which the shared tests run the plants"},
		},
	}
}

// uidCountsOfTheHost is the figures at the pin on the host: on one of Unicode 15.0 the run skips
// the cases of joiners too, and asks the entry points fewer times.
func uidCountsOfTheHost() Counts {
	if identifier.HostVersion() >= identifier.V15_1 {
		return uidCounts
	}
	out := Counts{Run: 2313, Skipped: map[string]int{capLone: 55, "joiners": 111}, Asked: map[string]int{}}
	for name, times := range uidCounts.Asked {
		out.Asked[name] = times
	}
	for name, times := range uidAskedOf15_0 {
		out.Asked[name] = times
	}
	return out
}

// The figures at the pin on a host of Unicode 15.1 or later: the cases judged, those each
// declaration skips, and each entry point's questions over them.
var uidCounts = Counts{
	Run:     2423,
	Skipped: map[string]int{capLone: 55},
	Asked: map[string]int{
		"Append(into a full slice)":                          6402,
		"Append(into a full slice) again":                    141,
		"Append(into room)":                                  6402,
		"Append(into room) again":                            141,
		"by NewFormat":                                       152034,
		"by NewFormat with the reader's read refusal alone":  6189,
		"by NewFormat with the reader's refusals":            152034,
		"by NewFormat with the reader's write refusal alone": 145845,
		"by Standard":                                        40059,
		"NewFormat":                                          108,
		"NewFormat with the reader's read refusal alone":     108,
		"NewFormat with the reader's refusals":               108,
		"NewFormat with the reader's write refusal alone":    108,
		"Parse(a string)":                                    7564,
		"ParseBytes(among octets of no UTF-8)":               7564,
		"ParseBytes(among what it reads)":                    7564,
		"ParseBytes(cut at its end)":                         7564,
		"ParseBytes(whole)":                                  7564,
		"ParseBytes(with room past it)":                      7564,
		"ParseRange(among characters past U+FFFF)":           7564,
		"ParseRange(among no UTF-8)":                         7564,
		"ParseRange(among what it reads)":                    7564,
		"ParseString(a string)":                              7564,
		"ParseStringBytes(among octets of no UTF-8)":         7564,
		"ParseStringBytes(among what it reads)":              7564,
		"ParseStringBytes(cut at its end)":                   7564,
		"ParseStringBytes(whole)":                            7564,
		"ParseStringBytes(with room past it)":                7564,
		"ParseStringRange(among characters past U+FFFF)":     7564,
		"ParseStringRange(among no UTF-8)":                   7564,
		"ParseStringRange(among what it reads)":              7564,
		"ParseValue(a string)":                               7564,
		"ParseValueBytes(among octets of no UTF-8)":          7564,
		"ParseValueBytes(among what it reads)":               7564,
		"ParseValueBytes(cut at its end)":                    7564,
		"ParseValueBytes(whole)":                             7564,
		"ParseValueBytes(with room past it)":                 7564,
		"ParseValueRange(among characters past U+FFFF)":      7564,
		"ParseValueRange(among no UTF-8)":                    7564,
		"ParseValueRange(among what it reads)":               7564,
		"read again":                                         68,
		"read again, nothing read":                           24,
		"TryParse(a string)":                                 7564,
		"TryParseBytes(among octets of no UTF-8)":            7564,
		"TryParseBytes(among what it reads)":                 7564,
		"TryParseBytes(cut at its end)":                      7564,
		"TryParseBytes(whole)":                               7564,
		"TryParseBytes(with room past it)":                   7564,
		"TryParseRange(among characters past U+FFFF)":        7564,
		"TryParseRange(among no UTF-8)":                      7564,
		"TryParseRange(among what it reads)":                 7564,
		"TryParseString(a string)":                           7564,
		"TryParseStringBytes(among octets of no UTF-8)":      7564,
		"TryParseStringBytes(among what it reads)":           7564,
		"TryParseStringBytes(cut at its end)":                7564,
		"TryParseStringBytes(whole)":                         7564,
		"TryParseStringBytes(with room past it)":             7564,
		"TryParseStringRange(among characters past U+FFFF)":  7564,
		"TryParseStringRange(among no UTF-8)":                7564,
		"TryParseStringRange(among what it reads)":           7564,
		"TryParseValue(a string)":                            7564,
		"TryParseValueBytes(among octets of no UTF-8)":       7564,
		"TryParseValueBytes(among what it reads)":            7564,
		"TryParseValueBytes(cut at its end)":                 7564,
		"TryParseValueBytes(whole)":                          7564,
		"TryParseValueBytes(with room past it)":              7564,
		"TryParseValueRange(among characters past U+FFFF)":   7564,
		"TryParseValueRange(among no UTF-8)":                 7564,
		"TryParseValueRange(among what it reads)":            7564,
		"Valid(a string)":                                    7564,
		"ValidBytes(among octets of no UTF-8)":               7564,
		"ValidBytes(among what it reads)":                    7564,
		"ValidBytes(cut at its end)":                         7564,
		"ValidBytes(whole)":                                  7564,
		"ValidBytes(with room past it)":                      7564,
		"ValidRange(among characters past U+FFFF)":           7564,
		"ValidRange(among no UTF-8)":                         7564,
		"ValidRange(among what it reads)":                    7564,
		"Writable":                                           6402,
		"Writable again":                                     141,
	},
}

// The questions of each entry point on a host of Unicode 15.0 that are not those of a later one.
var uidAskedOf15_0 = map[string]int{
	"Append(into a full slice)": 5988,
	"Append(into room)":         5988,
	"by NewFormat":              144774,
	"by NewFormat with the reader's read refusal alone":  5859,
	"by NewFormat with the reader's refusals":            144774,
	"by NewFormat with the reader's write refusal alone": 138915,
	"by Standard":                                       34515,
	"Parse(a string)":                                   7150,
	"ParseBytes(among octets of no UTF-8)":              7150,
	"ParseBytes(among what it reads)":                   7150,
	"ParseBytes(cut at its end)":                        7150,
	"ParseBytes(whole)":                                 7150,
	"ParseBytes(with room past it)":                     7150,
	"ParseRange(among characters past U+FFFF)":          7150,
	"ParseRange(among no UTF-8)":                        7150,
	"ParseRange(among what it reads)":                   7150,
	"ParseString(a string)":                             7150,
	"ParseStringBytes(among octets of no UTF-8)":        7150,
	"ParseStringBytes(among what it reads)":             7150,
	"ParseStringBytes(cut at its end)":                  7150,
	"ParseStringBytes(whole)":                           7150,
	"ParseStringBytes(with room past it)":               7150,
	"ParseStringRange(among characters past U+FFFF)":    7150,
	"ParseStringRange(among no UTF-8)":                  7150,
	"ParseStringRange(among what it reads)":             7150,
	"ParseValue(a string)":                              7150,
	"ParseValueBytes(among octets of no UTF-8)":         7150,
	"ParseValueBytes(among what it reads)":              7150,
	"ParseValueBytes(cut at its end)":                   7150,
	"ParseValueBytes(whole)":                            7150,
	"ParseValueBytes(with room past it)":                7150,
	"ParseValueRange(among characters past U+FFFF)":     7150,
	"ParseValueRange(among no UTF-8)":                   7150,
	"ParseValueRange(among what it reads)":              7150,
	"TryParse(a string)":                                7150,
	"TryParseBytes(among octets of no UTF-8)":           7150,
	"TryParseBytes(among what it reads)":                7150,
	"TryParseBytes(cut at its end)":                     7150,
	"TryParseBytes(whole)":                              7150,
	"TryParseBytes(with room past it)":                  7150,
	"TryParseRange(among characters past U+FFFF)":       7150,
	"TryParseRange(among no UTF-8)":                     7150,
	"TryParseRange(among what it reads)":                7150,
	"TryParseString(a string)":                          7150,
	"TryParseStringBytes(among octets of no UTF-8)":     7150,
	"TryParseStringBytes(among what it reads)":          7150,
	"TryParseStringBytes(cut at its end)":               7150,
	"TryParseStringBytes(whole)":                        7150,
	"TryParseStringBytes(with room past it)":            7150,
	"TryParseStringRange(among characters past U+FFFF)": 7150,
	"TryParseStringRange(among no UTF-8)":               7150,
	"TryParseStringRange(among what it reads)":          7150,
	"TryParseValue(a string)":                           7150,
	"TryParseValueBytes(among octets of no UTF-8)":      7150,
	"TryParseValueBytes(among what it reads)":           7150,
	"TryParseValueBytes(cut at its end)":                7150,
	"TryParseValueBytes(whole)":                         7150,
	"TryParseValueBytes(with room past it)":             7150,
	"TryParseValueRange(among characters past U+FFFF)":  7150,
	"TryParseValueRange(among no UTF-8)":                7150,
	"TryParseValueRange(among what it reads)":           7150,
	"Valid(a string)":                                   7150,
	"ValidBytes(among octets of no UTF-8)":              7150,
	"ValidBytes(among what it reads)":                   7150,
	"ValidBytes(cut at its end)":                        7150,
	"ValidBytes(whole)":                                 7150,
	"ValidBytes(with room past it)":                     7150,
	"ValidRange(among characters past U+FFFF)":          7150,
	"ValidRange(among no UTF-8)":                        7150,
	"ValidRange(among what it reads)":                   7150,
	"Writable":                                          5988,
}
