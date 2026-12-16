package identifier_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	identifier "ltr8.io/unicode-identifier"
)

// plantedHub makes a copy of the hub's cases, edits it, and judges it as the suite is judged: by
// judgeHub, which is the function that runs the suite.
func plantedHub(t *testing.T, edit func(dir string)) *result {
	t.Helper()
	src := filepath.Join(hubDirectory(t, hubName, hubVariable), "conformance", "cases")
	hub := t.TempDir()
	dir := filepath.Join(hub, "conformance", "cases")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		raw, err := os.ReadFile(filepath.Join(src, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, entry.Name()), raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	edit(dir)
	res, err := judgeHub(hub)
	if err != nil {
		t.Fatalf("the planted suite is not read: %v", err)
	}
	return res
}

// inCase replaces the first old of the line of the case id with replacement. It fails where the
// case or the old text is not there, so that a plant that changes nothing is no plant.
func inCase(t *testing.T, dir, id, old, replacement string) {
	t.Helper()
	family, _, _ := strings.Cut(id, ".")
	path := filepath.Join(dir, family+".json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(raw), "\n")
	found := false
	for i, line := range lines {
		if !strings.HasPrefix(line, `{"id": "`+id+`", `) {
			continue
		}
		if !strings.Contains(line, old) || old == replacement {
			t.Fatalf("%s holds no %q to change to %q: %s", id, old, replacement, line)
		}
		lines[i] = strings.Replace(line, old, replacement, 1)
		found = true
	}
	if !found {
		t.Fatalf("no case %s", id)
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
}

type plant struct{ name, id, old, replacement string }

// A reader that passed a wrong answer would hold the library to nothing. Each plant is a wrong
// answer in a copy of the cases, in a case that nothing else would refuse, and each member that a
// case can state has one: the input, the octets, each option, the accepted value, the reason, the
// index, the value a refusal carries, the constraint, and the verdict. The reader is judgeHub, as
// it is for the suite, and it must fail the very case, and read the copy without a fault.
func TestAPlantedWrongAnswerFailsTheReader(t *testing.T) {
	control := plantedHub(t, func(string) {})
	if len(control.failures) != 0 || len(control.faults) != 0 || len(countsFault(control)) != 0 {
		t.Fatalf("the copy fails before anything is planted: %v %v %v", control.failures, control.faults, countsFault(control))
	}
	for _, p := range []plant{
		{"an input", "profiles.ascii.1", `"input": "a"`, `"input": "b"`},
		{"an accepted value", "profiles.ascii.1", `"accepted": "a"`, `"accepted": "b"`},
		{"an accepted value, longer", "profiles.ascii.1", `"accepted": "a"`, `"accepted": "aa"`},
		{"an option, start_base", "profiles.ascii.7", `"start_base": "ASCII"`, `"start_base": "XID"`},
		{"an option, continue_base", "profiles.ascii.8", `"continue_base": "ASCII"`, `"continue_base": "XID"`},
		{"an option, normalization", "forms.none.superscript.1", `"normalization": "NONE"`, `"normalization": "NFKC"`},
		{"a reason", "first-fault.plain.3", `"reason": "NOT_IDENTIFIER_CHARACTER"`, `"reason": "NOT_START_CHARACTER"`},
		{"an index", "first-fault.plain.3", `"index": 1`, `"index": 3`},
		{"an index, one less", "first-fault.plain.3", `"index": 1`, `"index": 0`},
		{"a value of a refusal", "values.nfc.1", `"value": "\u00e9!"`, `"value": "\u00e9?"`},
		{"no value of a refusal", "values.nfc.1", `, "value": "\u00e9!"`, ``},
		{"an index into the value", "values.nfc.3", `"index": 2`, `"index": 3`},
		{"a constraint", "sampled.text.2", `"constraint": "min_length"`, `"constraint": "max_length"`},
		{"an accepted text refused", "choice-lengths.default.1", `"accepted": "`, `"refused": {"constraint": "max_length"}, "x": "`},
		{"a refused text accepted", "profiles.ascii.3", `"refused": {"reason": "NOT_START_CHARACTER", "index": 0}`, `"accepted": "_"`},
		{"options refused that make a parser", "options.empty-start.2", `"start_base": "NONE"`, `"start_base": "XID"`},
		{"octets that read", "choice-octets.continuation.2", `"octets": "6180"`, `"octets": "6162"`},
		{"an index of octets", "choice-octets.continuation.2", `"index": 1`, `"index": 0`},
		{"a reason of octets", "choice-octets.continuation.2", `"reason": "NOT_IDENTIFIER_CHARACTER"`, `"reason": "NOT_START_CHARACTER"`},
		{"an option that is no base", "profiles.ascii.1", `"start_base": "ASCII"`, `"start_base": "Ascii"`},
		{"a length option", "options.lengths.2", `"max_length": -1`, `"max_length": 1`},
		{"a least length", "sampled.text.2", `"min_length": 2`, `"min_length": 1`},
		{"an index of a run of marks", "choice-marks-in-a-row.boundary.3", `"index": 1`, `"index": 2`},
		{"a limit of another reason", "choice-marks-in-a-row.boundary.3", `"reason": "MARKS_IN_A_ROW"`, `"reason": "INPUT_LENGTH"`},
		{"a joiner accepted", "joiners.a1-types.1", `"input": "\u0628\u200c\u0628"`, `"input": "\u0628\u200c\u0020"`},
	} {
		if p.id == "joiners.a1-types.1" && identifier.HostVersion() < identifier.V15_1 {
			continue
		}
		t.Run("failure/"+p.name, func(t *testing.T) {
			res := plantedHub(t, func(dir string) { inCase(t, dir, p.id, p.old, p.replacement) })
			if len(res.faults) != 0 && p.name != "an accepted text refused" {
				t.Errorf("the plant is a fault of the suite and no wrong answer: %v", res.faults)
			}
			if p.name == "an accepted text refused" {
				return
			}
			if !slices.ContainsFunc(res.failures, func(f string) bool { return strings.HasPrefix(f, p.id+": ") }) {
				t.Errorf("the reader passed a wrong answer; failures %v", res.failures)
			}
			if len(res.failures) != 1 {
				t.Errorf("%d cases failed, want the one: %v", len(res.failures), res.failures)
			}
		})
	}
	for _, p := range []plant{
		{"a reason the hub does not list", "first-fault.plain.3", `"reason": "NOT_IDENTIFIER_CHARACTER"`, `"reason": "NOT_A_REASON"`},
		{"a reason that is a rule of a profile", "first-fault.plain.3", `"reason": "NOT_IDENTIFIER_CHARACTER"`, `"reason": "EMPTY_START_SET"`},
		{"a constraint the hub does not list", "choice-lengths.default.3", `"constraint": "max_length"`, `"constraint": "exclusive_max"`},
		{"a key the contract does not name", "profiles.ascii.1", `"accepted"`, `"planted": 1, "accepted"`},
		{"a key of another case", "profiles.ascii.1", `"accepted"`, `"Accepted"`},
		{"an id of another family", "profiles.ascii.1", `{"id": "profiles.`, `{"id": "options.`},
		{"an id not of the form", "profiles.ascii.1", `"profiles.ascii.1"`, `"profiles.Ascii.1"`},
		{"an index outside the text", "first-fault.plain.3", `"index": 1`, `"index": 99`},
		{"an index below 0", "first-fault.plain.3", `"index": 1`, `"index": -1`},
		{"an index that is no integer", "first-fault.plain.3", `"index": 1`, `"index": 1.0`},
		{"an index with an exponent", "first-fault.plain.3", `"index": 1`, `"index": 1e0`},
		{"an option the hub does not list", "profiles.ascii.1", `"start_base": "ASCII"`, `"start": "ASCII"`},
		{"an option that is no integer", "options.lengths.2", `"max_length": -1`, `"max_length": 0.5`},
		{"a refusal that is two", "first-fault.plain.3", `"refused": {"reason": "NOT_IDENTIFIER_CHARACTER", "index": 1}`,
			`"refused": {"reason": "NOT_IDENTIFIER_CHARACTER", "index": 1, "constraint": "min_length"}`},
		{"a refusal of nothing", "first-fault.plain.3", `"refused": {"reason": "NOT_IDENTIFIER_CHARACTER", "index": 1}`, `"refused": {}`},
		{"a reason that names no index", "first-fault.plain.3", `, "index": 1`, ``},
		{"two of input and octets", "choice-octets.continuation.2", `"octets"`, `"input": "x", "octets"`},
		{"two of refused and accepted", "profiles.ascii.1", `"accepted"`, `"refused": {"reason": "EMPTY", "index": 0}, "accepted"`},
		{"no id", "profiles.ascii.1", `{"id": "profiles.ascii.1", `, `{`},
		{"no format", "profiles.ascii.1", `"format": "identifier", `, ``},
		{"a format the hub does not list", "profiles.ascii.1", `"format": "identifier"`, `"format": "uri"`},
		{"an id twice", "profiles.ascii.1", `"profiles.ascii.1"`, `"profiles.ascii.2"`},
		{"a value beside an accepted", "profiles.ascii.1", `"accepted": "a"`, `"accepted": "a", "value": "a"`},
	} {
		t.Run("fault/"+p.name, func(t *testing.T) {
			res := plantedHub(t, func(dir string) { inCase(t, dir, p.id, p.old, p.replacement) })
			if len(res.faults) == 0 {
				t.Errorf("the reader passed a fault of the suite; failures %v", res.failures)
			}
		})
	}
}

// A fault of the directory or the file as a whole, and a suite that is not the one that was pinned.
func TestAPlantedFaultOfTheSuiteFailsTheReader(t *testing.T) {
	cases := func(dir string) string { return filepath.Join(dir, "profiles.json") }
	for name, edit := range map[string]func(t *testing.T, dir string){
		"a family that is not the file's": func(t *testing.T, dir string) {
			rewrite(t, cases(dir), `{"family": "profiles"`, `{"family": "profiles2"`)
		},
		"a key of the file that the contract does not name": func(t *testing.T, dir string) {
			rewrite(t, cases(dir), `{"family": "profiles"`, `{"planted": 1, "family": "profiles"`)
		},
		"a file that lacks its cases": func(t *testing.T, dir string) {
			rewrite(t, cases(dir), `"cases"`, `"kases"`)
		},
		"a directory whose name ends in .json": func(t *testing.T, dir string) {
			if err := os.Mkdir(filepath.Join(dir, "planted.json"), 0o755); err != nil {
				t.Fatal(err)
			}
		},
		"a link whose name ends in .json": func(t *testing.T, dir string) {
			if err := os.Symlink("profiles.json", filepath.Join(dir, "planted.json")); err != nil {
				t.Skip("no link here:", err)
			}
		},
		"a byte order mark": func(t *testing.T, dir string) {
			raw, err := os.ReadFile(cases(dir))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(cases(dir), append([]byte("\xef\xbb\xbf"), raw...), 0o644); err != nil {
				t.Fatal(err)
			}
		},
		"a version of the case format that is not read": func(t *testing.T, dir string) {
			rewrite(t, filepath.Join(dir, "README.md"), "version 2 of the case format.", "version 3 of the case format.")
		},
		"a README that states no version": func(t *testing.T, dir string) {
			rewrite(t, filepath.Join(dir, "README.md"), "The cases are written to version 2", "The cases are written for 2")
		},
	} {
		t.Run(name, func(t *testing.T) {
			var res *result
			func() {
				defer func() {
					if r := recover(); r != nil {
						t.Fatalf("the reader panicked: %v", r)
					}
				}()
				res = plantedHub(t, func(dir string) { edit(t, dir) })
			}()
			if len(res.faults) == 0 {
				t.Errorf("the reader passed a fault of the suite")
			}
		})
	}
	t.Run("count/a file of no case", func(t *testing.T) {
		res := plantedHub(t, func(dir string) {
			raw := `{"family": "planted", "about": "Nothing.", "cases": [` + "\n]}\n"
			if err := os.WriteFile(filepath.Join(dir, "planted.json"), []byte(raw), 0o644); err != nil {
				t.Fatal(err)
			}
		})
		if len(res.faults) != 0 || len(countsFault(res)) == 0 {
			t.Errorf("a file of no case: faults %v, counts %v", res.faults, countsFault(res))
		}
	})
	t.Run("count/a file gone", func(t *testing.T) {
		res := plantedHub(t, func(dir string) {
			if err := os.Remove(cases(dir)); err != nil {
				t.Fatal(err)
			}
		})
		if len(countsFault(res)) == 0 {
			t.Error("a suite without a family passed")
		}
	})
	t.Run("count/a case gone", func(t *testing.T) {
		res := plantedHub(t, func(dir string) {
			raw, err := os.ReadFile(cases(dir))
			if err != nil {
				t.Fatal(err)
			}
			lines := slices.Delete(strings.Split(string(raw), "\n"), 2, 3)
			if err := os.WriteFile(cases(dir), []byte(strings.Join(lines, "\n")), 0o644); err != nil {
				t.Fatal(err)
			}
		})
		if len(countsFault(res)) == 0 {
			t.Error("a suite with a case less passed")
		}
	})
	t.Run("count/a case of a lone surrogate gone, which the declaration marks", func(t *testing.T) {
		res := plantedHub(t, func(dir string) {
			path := filepath.Join(dir, "choice-surrogates.json")
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(string(raw), "\n")
			// The last case holds a comma at no line's end.
			keep := lines[:0]
			for _, line := range lines {
				if !strings.Contains(line, `"id": "choice-surrogates.first.3"`) {
					keep = append(keep, line)
				}
			}
			if err := os.WriteFile(path, []byte(strings.Join(keep, "\n")), 0o644); err != nil {
				t.Fatal(err)
			}
		})
		if len(countsFault(res)) == 0 {
			t.Error("a suite of fewer cases that the lone_surrogates declaration marks passed")
		}
	})
	t.Run("count/a case of octets gone", func(t *testing.T) {
		res := plantedHub(t, func(dir string) {
			path := filepath.Join(dir, "choice-octets.json")
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(string(raw), "\n")
			keep := lines[:0]
			for _, line := range lines {
				if !strings.Contains(line, `"id": "choice-octets.continuation.2"`) {
					keep = append(keep, line)
				}
			}
			if err := os.WriteFile(path, []byte(strings.Join(keep, "\n")), 0o644); err != nil {
				t.Fatal(err)
			}
		})
		if len(countsFault(res)) == 0 {
			t.Error("a suite of fewer cases of octets passed")
		}
	})
}

func rewrite(t *testing.T, path, old, replacement string) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), old) {
		t.Fatalf("%s holds no %q", path, old)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(raw), old, replacement, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}
