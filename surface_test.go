package identifier_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The surface is what the hub's docs/surface.md lists for the Go, and the names of the types that
// it answers: what is public after 1.0.0 cannot be taken away. A name added here is added to the
// hub's docs/surface.md too.
var wantSurface = []string{
	"ASCII", "ASCIICasefold", "ASCIIOnly", "ArabicLetter", "ArabicNumber", "Base",
	"Base.MarshalText", "Base.String", "Base.UnmarshalText", "BidiClass", "BidiClass.MarshalText",
	"BidiClass.String", "BidiClass.UnmarshalText", "BidiClassOf", "BoundaryNeutral", "Collision",
	"Collision.First", "Collision.Second", "CommonSeparator", "ConfusableScope",
	"ConfusableScope.Add", "ConfusableScope.Len", "ConfusableScope.LookAlike",
	"ConfusableScope.MarshalText", "ConfusableScope.UnmarshalText", "Constraint",
	"Constraint.MarshalText", "Constraint.String", "Constraint.UnmarshalText", "ConstraintError",
	"ConstraintError.Constraint", "ConstraintError.Error", "ConstraintError.Format",
	"ConstraintError.Bound", "ConstraintError.Count", "DefaultMaxLength", "DualJoining", "ErrNoText", "ErrText",
	"ErrVersion", "EuropeanNumber", "EuropeanSeparator", "EuropeanTerminator", "FirstStrongIsolate", "Format",
	"Format.AppendString", "Format.MaxLength", "Format.MinLength", "Format.Parse", "Format.ParseBytes",
	"Format.ParseRange", "Format.ParseString", "Format.ParseStringBytes", "Format.ParseStringRange",
	"Format.Profile", "Format.TryParse", "Format.TryParseBytes", "Format.TryParseRange",
	"Format.TryParseString", "Format.TryParseStringBytes", "Format.TryParseStringRange", "Format.Valid",
	"Format.ValidBytes", "Format.ValidRange", "Format.WritableString",
	"HighlyRestrictive", "HostVersion", "ID", "IsDefaultIgnorable", "IsIDContinue", "IsIDStart",
	"IsPatternWhitespace", "IsVirama", "IsWhitespace", "IsXIDContinue", "IsXIDStart", "JoinCausing",
	"JoinerPermitted", "JoiningType", "JoiningType.MarshalText", "JoiningType.String",
	"JoiningType.UnmarshalText", "JoiningTypeOf", "Latest", "LeftJoining", "LeftToRight",
	"LeftToRightEmbedding", "LeftToRightIsolate", "LeftToRightOverride", "Limit", "LimitError", "LimitError.Bound", "LimitError.Error",
	"LimitError.Format", "LimitError.Index", "LimitError.Limit", "LimitInputLength", "LimitMarksInARow", "MaxLength", "MinLength",
	"MinimallyRestrictive", "ModeratelyRestrictive", "NFC", "NFD", "NFKC", "NFKCCasefold", "NFKD",
	"NewFormat", "NewProfile", "NoBase", "NoNormalization", "NonJoining", "NonspacingMark",
	"Normalization", "Normalization.Apply", "Normalization.IsNormalized",
	"Normalization.MarshalText", "Normalization.String", "Normalization.UnmarshalText", "Of",
	"OptionError", "OptionError.Detail", "OptionError.Error", "OptionError.Format",
	"OptionError.Option", "Options", "Options.MaxLength", "Options.MinLength", "Options.Profile",
	"Options.ReadRefusal", "Options.WriteRefusal", "ParseValue", "ParseValueBytes", "ParseValueRange", "OtherNeutral", "ParagraphSeparator", "ParserError", "SyntaxError", "SyntaxError.Error",
	"SyntaxError.Format", "SyntaxError.Index", "SyntaxError.Rule",
	"ParseVersion", "PopDirectionalFormat",
	"PopDirectionalIsolate", "Profile", "Profile.Adds", "Profile.IdentifierEnd",
	"Profile.IsContinue", "Profile.IsIdentifierCharacter", "Profile.IsMedial", "Profile.IsStart",
	"Profile.MarshalText", "Profile.Normalization", "Profile.Options", "Profile.UnmarshalText",
	"Profile.Violation", "ProfileError", "ProfileError.Error", "ProfileError.Format",
	"ProfileError.Violations", "ProfileOptions", "ProfileOptions.ContinueAdd",
	"ProfileOptions.ContinueBase", "ProfileOptions.Exclude", "ProfileOptions.Medial",
	"ProfileOptions.Normalization", "ProfileOptions.StartAdd", "ProfileOptions.StartBase",
	"RestrictionLevel", "RestrictionLevel.MarshalText", "RestrictionLevel.RestrictsCharacters",
	"RestrictionLevel.RestrictsScripts", "RestrictionLevel.String",
	"RestrictionLevel.UnmarshalText", "RightJoining", "RightToLeft", "RightToLeftEmbedding",
	"RightToLeftIsolate", "RightToLeftOverride", "ReadRefusal", "Rule", "Rule.MarshalText", "Rule.String",
	"Rule.UnmarshalText", "RuleEmpty", "RuleEmptyStartSet", "RuleInvisibleAddition",
	"RuleJoinerOutOfContext", "RuleMedialAfterMedial", "RuleMedialAlsoStartOrContinue",
	"RuleMedialAtEnd", "RuleNotIdentifierCharacter", "RuleNotNormalized", "RuleNotStartCharacter",
	"RuleRestrictedCharacter", "Runtime", "Script", "ScriptNamed", "ScriptOf", "SegmentSeparator",
	"SingleScript", "Standard", "Transparent", "TryParseValue", "TryParseValueBytes",
	"TryParseValueRange", "Unicode", "Unicode.Admits", "Unicode.AdmitsAlso",
	"Unicode.AdmitsIn", "Unicode.Confusable", "Unicode.FirstCollision",
	"Unicode.IsIdentifierAllowed", "Unicode.MarshalText", "Unicode.NewConfusableScope",
	"Unicode.RestrictedCharacter", "Unicode.RestrictionLevel", "Unicode.RestrictionLevelIn",
	"Unicode.ScriptExtensions", "Unicode.Scripts", "Unicode.Skeleton", "Unicode.UnmarshalText",
	"Unicode.Version", "Unrestricted", "UpperMaxLength", "V15_0", "V15_1", "V16_0", "V17_0",
	"V18_0", "Value", "Version", "Version.MarshalText", "Version.String", "Version.UnmarshalText",
	"Versions", "Violation", "Violation.CodePoint", "Violation.Format", "Violation.Index",
	"Violation.Rule", "Violation.String", "WhiteSpace", "WriteRefusal", "XID", "ZWJ", "ZWNJ",
}

func sources(t *testing.T) []*ast.File {
	t.Helper()
	fset := token.NewFileSet()
	matches, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, name := range matches {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	return files
}

// exported lists the exported names of the package, with the exported methods and fields of its
// types, and says which of them lack a doc comment.
func exported(t *testing.T) (names, undocumented []string) {
	t.Helper()
	add := func(name string, documented bool) {
		names = append(names, name)
		if !documented {
			undocumented = append(undocumented, name)
		}
	}
	for _, file := range sources(t) {
		if file.Name.Name != "identifier" {
			t.Errorf("the package is %s", file.Name.Name)
		}
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if !d.Name.IsExported() {
					continue
				}
				name := d.Name.Name
				if d.Recv != nil {
					typ := d.Recv.List[0].Type
					if star, ok := typ.(*ast.StarExpr); ok {
						typ = star.X
					}
					recv := typ.(*ast.Ident).Name
					if !ast.IsExported(recv) {
						continue
					}
					name = recv + "." + name
				}
				add(name, d.Doc != nil)
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if !s.Name.IsExported() {
							continue
						}
						add(s.Name.Name, d.Doc != nil || s.Doc != nil)
						if st, ok := s.Type.(*ast.StructType); ok {
							for _, field := range st.Fields.List {
								for _, fn := range field.Names {
									if fn.IsExported() {
										add(s.Name.Name+"."+fn.Name, field.Doc != nil || field.Comment != nil)
									}
								}
							}
						}
					case *ast.ValueSpec:
						for _, n := range s.Names {
							if n.IsExported() {
								add(n.Name, d.Doc != nil && !d.Lparen.IsValid() || s.Doc != nil || d.Doc != nil)
							}
						}
					}
				}
			}
		}
	}
	slices.Sort(names)
	return names, undocumented
}

func TestThePublicSurface(t *testing.T) {
	names, undocumented := exported(t)
	if os.Getenv("PRINT_SURFACE") != "" {
		t.Logf("%q", names)
	}
	want := slices.Sorted(slices.Values(wantSurface))
	if !slices.Equal(names, want) {
		t.Errorf("the exported names:\n got %q\nwant %q", names, want)
	}
	if len(undocumented) != 0 {
		t.Errorf("no doc comment: %v", undocumented)
	}
}

// A library's runtime dependencies are of the ltr8 family alone, but for golang.org/x/text, which
// the standard library has no normalization for: no source imports another module, go.mod requires
// ltr8-unicode-units v1.0.1 and that one and nothing else, and no source imports the second but
// for its normalization.
func TestTheDependenciesAreTheFamilyAndNormalization(t *testing.T) {
	fset := token.NewFileSet()
	matches, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	imports, counting := map[string]bool{}, map[string]bool{}
	for _, name := range matches {
		file, err := parser.ParseFile(fset, name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range file.Imports {
			path, _ := strconv.Unquote(spec.Path.Value)
			first, _, _ := strings.Cut(path, "/")
			if strings.Contains(first, ".") && path != "ltr8.io/unicode-identifier" &&
				path != "ltr8.io/unicode-units" && path != "golang.org/x/text/unicode/norm" {
				t.Errorf("%s imports %s", name, path)
			}
			if path == "golang.org/x/text/unicode/norm" {
				imports[name] = true
			}
			if path == "ltr8.io/unicode-units" {
				counting[name] = true
			}
			if (path == "unsafe" || path == "reflect") && !strings.HasSuffix(name, "_test.go") {
				t.Errorf("%s imports %s", name, path)
			}
		}
	}
	if len(imports) == 0 {
		t.Error("nothing imports the normalization")
	}
	if !counting["scan.go"] || len(counting) != 1 {
		t.Errorf("the library's files that import ltr8-unicode-units are %v, want scan.go alone", counting)
	}
	mod, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	var requires []string
	for _, line := range strings.Split(string(mod), "\n") {
		if strings.HasPrefix(line, "require ") || strings.HasPrefix(line, "\tgolang.org") || strings.HasPrefix(line, "\tgithub") {
			requires = append(requires, strings.Join(strings.Fields(line)[len(strings.Fields(line))-2:], " "))
		}
		if strings.HasPrefix(line, "replace") {
			t.Errorf("go.mod replaces: %s", line)
		}
	}
	// golang.org/x/text may be at any version; ltr8-unicode-units is pinned at v1.0.1.
	if len(requires) != 2 || !strings.HasPrefix(requires[0], "golang.org/x/text v") ||
		requires[1] != "ltr8.io/unicode-units v1.0.1" {
		t.Errorf("go.mod requires %q, want golang.org/x/text and ltr8.io/unicode-units v1.0.1:\n%s", requires, mod)
	}
	if !strings.Contains(string(mod), "\ngo 1.26.0\n") {
		t.Errorf("go.mod does not name the oldest Go that the library needs, 1.26.0:\n%s", mod)
	}
}
