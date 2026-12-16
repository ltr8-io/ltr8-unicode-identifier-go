package identifier_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"

	identifier "ltr8.io/unicode-identifier"
)

const hubName = "ltr8-unicode-identifier"
const hubVariable = "LTR8_HUB_UNICODE_IDENTIFIER"

var identifierFormat = suiteFormat{
	options: []string{"start_base", "continue_base", "start_add", "continue_add", "medial", "exclude", "normalization",
		"min_length", "max_length"},
	reasons: []string{"EMPTY", "NOT_START_CHARACTER", "JOINER_OUT_OF_CONTEXT", "MEDIAL_AFTER_MEDIAL",
		"NOT_IDENTIFIER_CHARACTER", "MEDIAL_AT_END", "INPUT_LENGTH", "MARKS_IN_A_ROW"},
	constraints: []string{"min_length", "max_length"},
	defaults:    []string{"max_length"},
	indexed:     true,
}

var formats = map[string]suiteFormat{"identifier": identifierFormat}

// The cases of the suite at the commit that scripts/fetch-references.sh pins, by family, as the
// hub's README counts them. A moved pin changes them, and shows here what it brings.
var wantCases = map[string]int{
	"choice-ceiling": 38, "choice-lengths": 101, "choice-marks-in-a-row": 234, "choice-octets": 257, "choice-surrogates": 39, "first-fault": 27, "forms": 238, "joiners": 107,
	"long-runs": 98, "no-joiners": 11, "options": 108, "profiles": 160, "properties": 466, "sampled": 60, "shapes": 85,
	"values": 74,
}

const wantCasesTotal = 2103

var wantFormats = map[string]int{"identifier": wantCasesTotal}

// The capabilities of the suite, and the cases that each marks.
var wantMarked = map[string]int{"joiners": 110, "lone_surrogates": 55, "octets": 296}

// The port's declarations of what it lacks, which docs/differences.md of the hub states: a Go
// string holds bytes and no lone surrogate, and a Go of Unicode 15.0 has U+200C and U+200D in no
// XID_Continue.
func declared() []string {
	if identifier.HostVersion() < identifier.V15_1 {
		return []string{"lone_surrogates", "joiners"}
	}
	return []string{"lone_surrogates"}
}

const (
	// wantNegative is the cases that state a length below 0, which this port's int holds and
	// refuses: the contract's six, run and not skipped.
	wantNegative = 6
	// wantZeroMax is the cases that state a max_length of 0, which this port makes the default of.
	wantZeroMax = 3
	// wantOctets is the cases of octets, which this port asks, since a Go string is bytes.
	wantOctets = 296
)

// The cases skipped, on a Go that has joiners and on one that has not. A case that two declarations
// mark is counted once.
func wantSkipped() int {
	if identifier.HostVersion() < identifier.V15_1 {
		return wantSkippedOf15_0
	}
	return 55
}

// wantSkippedOf15_0 is 55 and 110, less the one case that a lone surrogate and a joiner both mark.
const wantSkippedOf15_0 = 55 + 110 - 1

type result struct {
	files, cases, run, passed, negative, zeroMax, octets, skipped int
	marked                                                        map[string]int // Cases a capability marks.
	perFamily, perFormat                                          map[string]int
	failures                                                      []string
	faults                                                        []string
}

// marks says which capabilities of the suite a case marks, by its content as the contract says.
func marks(c suiteCase) (names []string) {
	if c.ofOctets {
		names = append(names, "octets")
	}
	if c.loneSurrogate {
		names = append(names, "lone_surrogates")
	}
	if holdsJoiner(c) {
		names = append(names, "joiners")
	}
	return names
}

// holdsJoiner is the capability that this hub's README states: a case whose input holds U+200C or
// U+200D, whose continue_base is XID or ID, set or by default, and whose normalization is not
// NFKC_CASEFOLD.
func holdsJoiner(c suiteCase) bool {
	if !strings.ContainsAny(c.text, "\u200c\u200d") || !c.hasText || c.ofOctets {
		return false
	}
	base := "XID"
	if raw, ok := c.options["continue_base"]; ok {
		_ = json.Unmarshal(raw, &base)
	}
	var form string
	if raw, ok := c.options["normalization"]; ok {
		_ = json.Unmarshal(raw, &form)
	}
	return (base == "XID" || base == "ID") && form != "NFKC_CASEFOLD"
}

// judgeHub asks the library every case of the suite of the hub checked out at hub.
func judgeHub(hub string) (*result, error) {
	cases, err := readSuite(hub, formats)
	res := &result{cases: len(cases), perFamily: map[string]int{}, perFormat: map[string]int{}, marked: map[string]int{}}
	if err != nil {
		res.faults = strings.Split(err.Error(), "\n")
	}
	entries, dirErr := os.ReadDir(filepath.Join(hub, "conformance", "cases"))
	if dirErr != nil {
		return nil, dirErr
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".json") {
			res.files++
		}
	}
	for _, c := range cases {
		family, _, _ := strings.Cut(c.id, ".")
		res.perFamily[family]++
		res.perFormat[c.format]++
		skip := false
		for _, name := range marks(c) {
			res.marked[name]++
			skip = skip || slices.Contains(declared(), name)
		}
		if c.ofOctets {
			res.octets++
		}
		if skip {
			res.skipped++
			continue
		}
		res.run++
		negative, zeroMax, err := ask(c)
		if negative {
			res.negative++
		}
		if zeroMax {
			res.zeroMax++
		}
		if err != nil {
			res.failures = append(res.failures, fmt.Sprintf("%s: %v", c.id, err))
			continue
		}
		res.passed++
	}
	return res, nil
}

func TestHub(t *testing.T) {
	hub := hubDirectory(t, hubName, hubVariable)
	res, err := judgeHub(hub)
	if err != nil {
		t.Fatal(err)
	}
	for _, fault := range res.faults {
		t.Errorf("the suite is at fault: %s", fault)
	}
	for _, failure := range res.failures {
		t.Error(failure)
	}
	for _, problem := range countsFault(res) {
		t.Error(problem)
	}
	readme, err := os.ReadFile(filepath.Join(hub, "conformance", "cases", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	checkAgainstReadme(t, string(readme))
	t.Logf("Unicode %s: %d files, %d cases: %d ran, %d passed, %d skipped (%d of octets run, %d of a length below 0, %d of a "+
		"greatest length of 0)", identifier.HostVersion(), res.files, res.cases, res.run, res.passed, res.skipped, res.octets,
		res.negative, res.zeroMax)
}

// countsFault says where the suite is not the one these counts are of: a moved pin, or a suite of
// which a file is gone.
func countsFault(res *result) (problems []string) {
	if !maps.Equal(res.perFamily, wantCases) {
		problems = append(problems, fmt.Sprintf("the cases by family:\n got %v\nwant %v", res.perFamily, wantCases))
	}
	if !maps.Equal(res.perFormat, wantFormats) {
		problems = append(problems, fmt.Sprintf("the cases by format:\n got %v\nwant %v", res.perFormat, wantFormats))
	}
	if !maps.Equal(res.marked, wantMarked) {
		problems = append(problems, fmt.Sprintf("the cases a capability marks:\n got %v\nwant %v", res.marked, wantMarked))
	}
	// A declaration that marks no case fails the reader.
	for _, name := range declared() {
		if res.marked[name] == 0 {
			problems = append(problems, "the declaration of "+name+" marks no case")
		}
	}
	if res.files != len(wantCases) {
		problems = append(problems, fmt.Sprintf("%d files, want %d", res.files, len(wantCases)))
	}
	if res.cases != wantCasesTotal {
		problems = append(problems, fmt.Sprintf("%d cases, want %d", res.cases, wantCasesTotal))
	}
	if res.skipped != wantSkipped() {
		problems = append(problems, fmt.Sprintf("%d cases skipped, want %d", res.skipped, wantSkipped()))
	}
	if res.run != wantCasesTotal-wantSkipped() {
		problems = append(problems, fmt.Sprintf("%d cases ran, want %d", res.run, wantCasesTotal-wantSkipped()))
	}
	if res.run != res.passed+len(res.failures) {
		problems = append(problems, fmt.Sprintf("%d ran, %d passed and %d failed", res.run, res.passed, len(res.failures)))
	}
	if res.octets != wantOctets {
		problems = append(problems, fmt.Sprintf("%d cases of octets, want %d", res.octets, wantOctets))
	}
	if res.negative != wantNegative {
		problems = append(problems, fmt.Sprintf("%d cases of a length below 0 ran, want %d", res.negative, wantNegative))
	}
	if res.zeroMax != wantZeroMax {
		problems = append(problems, fmt.Sprintf("%d cases of a greatest length of 0 ran, want %d", res.zeroMax, wantZeroMax))
	}
	return problems
}

// The README of the hub counts what these constants count, so a moved pin that changes one and not
// the other is found.
func checkAgainstReadme(t *testing.T, readme string) {
	t.Helper()
	assertTheLimits(t, readme)
	families := map[string]int{}
	for _, m := range regexp.MustCompile("(?m)^\\| \\[`([^`]+)`\\]\\([^)]+\\) \\| ([0-9,]+) \\|").
		FindAllStringSubmatch(readme, -1) {
		families[m[1]], _ = strconv.Atoi(strings.ReplaceAll(m[2], ",", ""))
	}
	if !maps.Equal(families, wantCases) {
		t.Errorf("the README's families:\n got %v\nwant %v", families, wantCases)
	}
	if m := regexp.MustCompile(`(?m)^\| Total \| ([0-9,]+) \|`).FindStringSubmatch(readme); m == nil ||
		strings.ReplaceAll(m[1], ",", "") != strconv.Itoa(wantCasesTotal) {
		t.Errorf("the README's total is %v, want %d", m, wantCasesTotal)
	}
	// The capabilities are the table under their heading, and no other: the table of ceilings under
	// "The limits" has the same two columns.
	_, after, ok := strings.Cut(readme, "\n## The capabilities\n")
	if !ok {
		t.Fatal("the hub's README has no section \"The capabilities\"")
	}
	section, _, _ := strings.Cut(after, "\n## ")
	capabilities := map[string]int{}
	for _, m := range regexp.MustCompile("(?m)^\\| `([^`]+)` \\| ([0-9]+) \\|").FindAllStringSubmatch(section, -1) {
		capabilities[m[1]], _ = strconv.Atoi(m[2])
	}
	if !maps.Equal(capabilities, wantMarked) {
		t.Errorf("the README's capabilities:\n got %v\nwant %v", capabilities, wantMarked)
	}
}

// The suite is the commit that the script pins, unless a directory is named to try a change to the
// suite before it is pinned.
func TestTheSuiteIsAtItsPin(t *testing.T) {
	if os.Getenv(hubVariable) != "" {
		t.Log("another checkout of the hub is named, which the pin does not hold")
		return
	}
	script, err := os.ReadFile(filepath.Join("scripts", "fetch-references.sh"))
	if err != nil {
		t.Fatal(err)
	}
	pin := regexp.MustCompile(`(?m)^HUB_PIN="([0-9a-f]{40})"$`).FindSubmatch(script)
	if pin == nil {
		t.Fatal("the script pins no commit by its full SHA")
	}
	dir := hubDirectory(t, hubName, hubVariable)
	head, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatalf("the suite is no checkout of the hub: %v", err)
	}
	if got := strings.TrimSpace(string(head)); got != string(pin[1]) {
		t.Errorf("the suite is at %s, and the script pins %s", got, pin[1])
	}
}

// A suite that is not there is a failure and not a pass, and a failure and not a skip.
func TestAMissingSuiteFails(t *testing.T) {
	empty := t.TempDir()
	if err := os.MkdirAll(filepath.Join(empty, "conformance", "cases"), 0o755); err != nil {
		t.Fatal(err)
	}
	if res, err := judgeHub(empty); err == nil && len(res.faults) == 0 {
		t.Error("a suite with no README passed")
	}
	readme := "The cases are written to version 2 of the case format.\n"
	if err := os.WriteFile(filepath.Join(empty, "conformance", "cases", "README.md"), []byte(readme), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := judgeHub(empty)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.faults) == 0 || len(countsFault(res)) == 0 {
		t.Error("a suite of no case passed")
	}
	// A directory with no checkout is an error, which hubDirectory fails the test with, and does
	// not skip it for.
	t.Setenv(hubVariable, "")
	t.Chdir(t.TempDir())
	if dir, err := findHub(hubName, hubVariable); err == nil || dir != "" ||
		!strings.Contains(err.Error(), "fetch-references.sh fetches it") {
		t.Errorf("a suite that is not fetched is %q, %v", dir, err)
	}
	var seen recorder
	if got := hubDirectory(&seen, hubName, hubVariable); got != "" || seen.failed != 1 || seen.skipped != 0 {
		t.Errorf("hubDirectory gives %q, fails %d times and skips %d, want none, once and never",
			got, seen.failed, seen.skipped)
	}
	t.Setenv(hubVariable, empty)
	if dir, err := findHub(hubName, hubVariable); err != nil || dir != empty {
		t.Errorf("a named checkout is %q, %v", dir, err)
	}
}

// recorder is a failer that keeps what it is told, so that a test can see that hubDirectory fails
// and does not skip.
type recorder struct{ failed, skipped int }

func (*recorder) Helper()        {}
func (r *recorder) Fatal(...any) { r.failed++ }
func (r *recorder) Skip(...any)  { r.skipped++ }

// The cases that state a greatest length of 0, which the hub's README, Allowed differences, holds
// this port to another answer for.
var zeroMaxCases = []string{"options.lengths.1", "options.lengths.11", "options.lengths.15"}

// optionsOf makes the profile and the lengths of a case's options, as the library takes them.
func optionsOf(c suiteCase, keep func(name string) bool) (identifier.ProfileOptions, identifier.ParserOptions, bool, error) {
	var po identifier.ProfileOptions
	var lo identifier.ParserOptions
	zeroMax := false
	for _, name := range slices.Sorted(maps.Keys(c.options)) {
		if !keep(name) {
			continue
		}
		raw := c.options[name]
		switch name {
		case "start_base", "continue_base", "normalization":
			var text string
			if err := json.Unmarshal(raw, &text); err != nil {
				return po, lo, false, err
			}
			switch name {
			case "start_base":
				base, err := baseNamed(text)
				po.StartBase = base
				if err != nil {
					return po, lo, false, err
				}
			case "continue_base":
				base, err := baseNamed(text)
				po.ContinueBase = base
				if err != nil {
					return po, lo, false, err
				}
			default:
				form, err := formNamed(text)
				po.Normalization = form
				if err != nil {
					return po, lo, false, err
				}
			}
		case "start_add", "continue_add", "medial", "exclude":
			points, err := readText(raw)
			if err != nil {
				return po, lo, false, err
			}
			text := string(points)
			switch name {
			case "start_add":
				po.StartAdd = text
			case "continue_add":
				po.ContinueAdd = text
			case "medial":
				po.Medial = text
			default:
				po.Exclude = text
			}
		case "min_length", "max_length":
			n, err := strconv.Atoi(string(raw))
			if err != nil {
				return po, lo, false, err
			}
			if name == "min_length" {
				lo.MinLength = n
			} else {
				lo.MaxLength = n
				zeroMax = n == 0
			}
		}
	}
	return po, lo, zeroMax, nil
}

func baseNamed(name string) (identifier.Base, error) {
	for b := identifier.XID; b <= identifier.NoBase; b++ {
		if b.String() == name {
			return b, nil
		}
	}
	return 0, fmt.Errorf("no base %q", name)
}

func formNamed(name string) (identifier.Normalization, error) {
	for f := identifier.NFC; f <= identifier.NoNormalization; f++ {
		if f.String() == name {
			return f, nil
		}
	}
	return 0, fmt.Errorf("no form %q", name)
}

func allOptions(string) bool { return true }

func ruleNamed(name string) (identifier.Rule, bool) {
	for r := identifier.RuleEmpty; r <= identifier.RuleInvisibleAddition; r++ {
		if r.String() == name {
			return r, true
		}
	}
	return 0, false
}

// inputCeilingOfTheHub is the figure that the hub's README states for INPUT_LENGTH, 8,192, and
// marksInARowOfTheHub the one it states for MARKS_IN_A_ROW, 30; assertTheLimits holds both to the
// README.
const (
	inputCeilingOfTheHub = 8192
	marksInARowOfTheHub  = 30
)

// limitNamed is the limit of a reason that the hub lists as one, and "" for any other reason.
func limitNamed(reason string) identifier.Limit {
	switch l := identifier.Limit(reason); l {
	case identifier.LimitInputLength, identifier.LimitMarksInARow:
		return l
	}
	return ""
}

// boundOfTheHub is the figure that the hub states for a limit.
func boundOfTheHub(l identifier.Limit) int64 {
	if l == identifier.LimitMarksInARow {
		return marksInARowOfTheHub
	}
	return inputCeilingOfTheHub
}

func constraintNamed(name string) (identifier.Constraint, bool) {
	for _, c := range []identifier.Constraint{identifier.MinLength, identifier.MaxLength} {
		if strings.ToLower(c.String()) == name {
			return c, true
		}
	}
	return 0, false
}

// makeParser makes the parser of a case's options.
func makeParser(c suiteCase) (identifier.Parser, bool, bool, error) {
	po, lo, zeroMax, err := optionsOf(c, allOptions)
	if err != nil {
		return identifier.Parser{}, false, false, err
	}
	negative := lo.MinLength < 0 || lo.MaxLength < 0
	profile, err := identifier.NewProfile(po)
	if err != nil {
		return identifier.Parser{}, negative, zeroMax, err
	}
	parser, err := identifier.NewParser(profile, lo)
	return parser, negative, zeroMax, err
}

// ask asks the library one case, through every read it has, and answers whether the case states a
// length below 0 or a greatest length of 0.
func ask(c suiteCase) (negative, zeroMax bool, err error) {
	if c.refusesOption {
		parser, negative, zeroMax, err := makeParser(c)
		zeroMax = zeroMax && slices.Contains(zeroMaxCases, c.id)
		if zeroMax {
			// The hub's README holds a port that makes a parser of 0 to this instead.
			if err != nil {
				return negative, zeroMax, fmt.Errorf("a greatest length of 0 makes no parser: %v", err)
			}
			if _, e := parser.Parse(strings.Repeat("a", 256)); e != nil {
				return negative, zeroMax, fmt.Errorf("a text of 256 is refused: %v", e)
			}
			var ce *identifier.ConstraintError
			if _, e := parser.Parse(strings.Repeat("a", 257)); !errors.As(e, &ce) || ce.Constraint != identifier.MaxLength {
				return negative, zeroMax, fmt.Errorf("a text of 257 is refused with %v, want MAX_LENGTH", e)
			}
			return negative, zeroMax, nil
		}
		if err == nil {
			return negative, zeroMax, errors.New("the options make a parser, and the case refuses them")
		}
		return negative, zeroMax, nil
	}
	parser, negative, zeroMax, err := makeParser(c)
	if err != nil {
		return negative, zeroMax, fmt.Errorf("the options make no parser: %v", err)
	}
	parsers := []struct {
		by     string
		parser identifier.Parser
	}{{"the parser of the options", parser}}
	if len(c.options) == 0 {
		parsers = append(parsers, struct {
			by     string
			parser identifier.Parser
		}{"the zero parser", identifier.Parser{}})
	}
	for _, p := range parsers {
		if err := judge(c, p.parser); err != nil {
			return negative, zeroMax, fmt.Errorf("%s: %w", p.by, err)
		}
	}
	return negative, zeroMax, nil
}

// judge holds the reads of a parser to the case.
func judge(c suiteCase, p identifier.Parser) error {
	got, err := p.Parse(c.text)
	valid := p.Valid(c.text)
	switch {
	case c.accepted != nil:
		points, rerr := readText(c.accepted)
		if rerr != nil {
			return rerr
		}
		want := string(points)
		if err != nil || got != want || !valid {
			return fmt.Errorf("Parse(%q) = %q, %v, Valid %v, want %q", c.text, got, err, valid, want)
		}
		return nil
	case limitNamed(c.reason) != "":
		var le *identifier.LimitError
		if !errors.As(err, &le) || le.Limit != limitNamed(c.reason) || le.Bound != boundOfTheHub(le.Limit) ||
			le.Index != c.index || got != "" || valid {
			return fmt.Errorf("Parse(%q) = %q, %v, Valid %v, want the limit %s of %d at %d", c.text, got, err, valid,
				c.reason, boundOfTheHub(limitNamed(c.reason)), c.index)
		}
		var pe identifier.ParserError
		var se *identifier.SyntaxError
		var ce *identifier.ConstraintError
		if !errors.As(err, &pe) || errors.As(err, &se) || errors.As(err, &ce) {
			return fmt.Errorf("the limit of %q is %T, which is a ParserError and neither of the other two", c.text, err)
		}
		return nil
	case c.constraint != "":
		want, ok := constraintNamed(c.constraint)
		var ce *identifier.ConstraintError
		if !ok || !errors.As(err, &ce) || ce.Constraint != want || got != "" || valid {
			return fmt.Errorf("Parse(%q) = %q, %v, Valid %v, want the constraint %s", c.text, got, err, valid, c.constraint)
		}
		return nil
	}
	rule, ok := ruleNamed(c.reason)
	var pe *identifier.SyntaxError
	if !ok || !errors.As(err, &pe) || got != "" || valid || pe.Rule != rule || pe.Index != c.index {
		return fmt.Errorf("Parse(%q) = %q, %v, Valid %v, want %s at %d", c.text, got, err, valid, c.reason, c.index)
	}
	// The case states the text that the index points into where the form changed it. The refusal
	// holds none of it: it says so, and the form makes the text.
	if made := p.Profile().Normalization().Apply(c.text); pe.InForm != (c.refusedValue != nil) ||
		c.refusedValue != nil && made != *c.refusedValue {
		return fmt.Errorf("the refusal of %q is in the form %v, and the form makes %q, want %v", c.text, pe.InForm, made, c.refusedValue)
	}
	return nil
}

var _ = unicode.MaxRune
