package stdlib

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// EVERY EXPORTED NAME IS DECLARED OR SAID NOT TO BE (golib-encoding-2026-12-22). The survey generates nothing of a generic function, so the check against it
// (TestHandDeclarationsAgreeWithTheHost) does not read slices, maps, cmp and iter; Go's own manifest, api/go1*.txt, lists every name. For each package here each name of the
// manifest is a declaration of its file or a name of `not`, with what stops it, and never both; and where `run` is given, each name declared is called by that program,
// whose answers cmd/build compares with Go's.
type wholePackage struct {
	pkg, file, run string
	not            map[string]string
}

const (
	takesASeq      = "takes an iter.Seq, a function the host is given that calls a function the host gives it"
	readsLent      = "its less(i, j) reads the slice the host is permuting"
	writesAMap     = "writes the map it is given, and a map is lent to no host call"
	isJsontexts    = "jsontext.Value by another name (its alias), declared there"
	keepsAFunction = "a function of the program's that the host keeps past the call, or what holds one"
)

var wholePackages = []wholePackage{
	{"slices", "slices.oro", "slices.oro", map[string]string{
		"Collect": takesASeq, "AppendSeq": takesASeq, "Sorted": takesASeq, "SortedFunc": takesASeq, "SortedStableFunc": takesASeq,
		"Grow": "the room past a slice's end, which a table has not", "Clip": "the room past a slice's end, which a table has not",
	}},
	{"maps", "maps.oro", "slices.oro", map[string]string{
		"Collect": takesASeq, "Insert": takesASeq, "Copy": writesAMap, "DeleteFunc": writesAMap,
	}},
	{"cmp", "cmp.oro", "slices.oro", nil},
	{"sort", "sort.oro", "", map[string]string{
		"Slice": readsLent, "SliceStable": readsLent, "SliceIsSorted": readsLent,
	}},
	{"encoding/json", "encoding/json.oro", "", map[string]string{
		"Options":                "jsontext's, declared there",
		"RawMessage.MarshalJSON": isJsontexts, "RawMessage.UnmarshalJSON": isJsontexts,
	}},
	{"encoding/json/jsontext", "encoding/json/jsontext.oro", "", map[string]string{
		"Internal": "for the library's use only", "Value.UnmarshalJSON": "copies bytes over the Value's own and never fails: ValueOf is the value it leaves",
	}},
	{"encoding/json/v2", "encoding/json/v2.oro", "", map[string]string{
		"Options":   "jsontext's, declared there",
		"Marshaler": "the same type as encoding/json's, declared there", "Unmarshaler": "the same type as encoding/json's, declared there",
	}},
	{"iter", "", "", map[string]string{
		"Seq": "never a value of a program (golibseq-2026-11-29)", "Seq2": "never a value of a program (golibseq-2026-11-29)", "Pull": takesASeq, "Pull2": takesASeq,
	}},
}

// manifestNames is every exported name of pkg by Go's manifest: a function, a type, a constant, a variable as itself, and a method as Type.Method.
func manifestNames(t *testing.T, pkg string) map[string]bool {
	t.Helper()
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(strings.TrimSpace(string(out)), "api", "go1*.txt"))
	if len(files) == 0 {
		t.Fatal("no manifest")
	}
	name := regexp.MustCompile(`^pkg ` + regexp.QuoteMeta(pkg) + `(?: \([^)]*\))?, (?:(?:func|type|const|var) (\w+)|method \(\*?(\w+)(?:\[[^\]]*\])?\) (\w+))`)
	found := map[string]bool{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(string(b), "\n") {
			if m := name.FindStringSubmatch(line); m != nil {
				if m[1] != "" {
					found[m[1]] = true
				} else {
					found[m[2]+"."+m[3]] = true
				}
			}
		}
	}
	return found
}

var (
	pubDecl  = regexp.MustCompile("^( +)pub (?:fn|set) `?([^` ({⊆]+)`?")
	pubConst = regexp.MustCompile("^( +)pub `?(\\w+)`? ∈")
)

// declaredNames is every public name of a target file, one of a companion as Type.Name.
func declaredNames(src string) map[string]bool {
	found, in := map[string]bool{}, ""
	for _, line := range strings.Split(src, "\n") {
		if m := moduleInIt.FindStringSubmatch(line); m != nil {
			in = m[1] + "."
			found[m[1]] = true
			continue
		}
		if line == "    }" {
			in = ""
		}
		for _, r := range []*regexp.Regexp{pubDecl, pubConst} {
			if m := r.FindStringSubmatch(line); m != nil {
				if len(m[1]) == 4 {
					found[m[2]] = true
				} else {
					found[in+m[2]] = true
				}
			}
		}
	}
	return found
}

// disagree is what is wrong between a package's names, its declarations, what is said not to be declared and the program.
func (w wholePackage) disagree(names, declared map[string]bool, program string) (out []string) {
	for n := range names {
		_, not := w.not[n]
		switch {
		case !declared[n] && !not:
			out = append(out, w.pkg+"."+n+" is neither declared nor said why not")
		case declared[n] && not:
			out = append(out, w.pkg+"."+n+" is declared, and said not to be")
		case declared[n] && w.run != "" && !regexp.MustCompile(`\b`+w.pkg+`\.`+n+`\(`).MatchString(program) && n != "Ordered":
			out = append(out, w.pkg+"."+n+" is declared, and "+w.run+" does not call it")
		}
	}
	for n := range w.not {
		if !names[n] {
			out = append(out, w.pkg+"."+n+" is said not to be declared, and Go has no such name")
		}
	}
	sort.Strings(out)
	return out
}

func TestEveryNameIsDeclaredOrSaidNotToBe(t *testing.T) {
	for _, w := range wholePackages {
		names, declared, program := manifestNames(t, w.pkg), map[string]bool{}, ""
		if len(names) == 0 {
			t.Errorf("%s: the manifest has no name of it", w.pkg)
		}
		if w.file != "" {
			b, err := os.ReadFile(filepath.Join(root, "targets", "go", filepath.FromSlash(w.file)))
			if err != nil {
				t.Fatal(err)
			}
			declared = declaredNames(string(b))
		}
		if w.run != "" {
			b, err := os.ReadFile(filepath.Join(root, "cmd", "build", "testdata", "golib-encoding", w.run))
			if err != nil {
				t.Fatal(err)
			}
			program = string(b)
		}
		for _, s := range w.disagree(names, declared, program) {
			t.Error(s)
		}
		// planted: a name of Go's this file does not know, and one said not to be declared that is
		names["PlantedName"] = true
		if len(w.disagree(names, declared, program)) == 0 {
			t.Errorf("planted: a name of %s nobody declares was accepted", w.pkg)
		}
	}
}

// variadicAtString gives the spreads' check the line of a variadic function of one type parameter, ~[]byte or ~string, at Go's string, where the hand file declares it: manifestFuncs
// reads no line of a function with a type parameter.
func variadicAtString(pkg, name string) {
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return
	}
	line := regexp.MustCompile(`(?m)^pkg ` + regexp.QuoteMeta(pkg) + `, func ` + name + `\[\$0 [^\]]*\[\]uint8 \| ~string }\]\((.*?)\) \((.*?)\)`)
	files, _ := filepath.Glob(filepath.Join(strings.TrimSpace(string(out)), "api", "go1*.txt"))
	for _, f := range files {
		b, _ := os.ReadFile(f)
		m := line.FindStringSubmatch(string(b))
		if m == nil {
			continue
		}
		g, base := goFunc{pkg: pathBase(pkg)}, pathBase(pkg)
		for _, a := range splitGoList(strings.ReplaceAll(m[1], "$0", "string")) {
			if v, ok := strings.CutPrefix(a, "..."); ok {
				g.variadic = goToHandIn(base, v)
			} else {
				g.fixed = append(g.fixed, goToHandIn(base, a))
			}
		}
		for _, r := range splitGoList(m[2]) {
			g.results = append(g.results, goToHandIn(base, r))
		}
		manifestFuncs()["go/"+pkg+"."+name] = g
	}
}

// The rows of handDeclared this file adds: its packages that had none.
func init() {
	const (
		field    = "a field read, the struct's projection; the survey generates its literal, not its projections"
		variable = "a package VARIABLE; the survey generates functions, methods and constants"
		overAny  = "a function over Go's `any`, which the survey does not generate"
		variadic = "a variadic function, which the survey does not generate"
		atAType  = "a function of a type the program names, which the survey does not generate: Go compiles the template at int, and cmd/build calls it at time.Time"
		generic  = "a function of a type parameter, declared at Go's string, which the survey does not generate"
	)
	variadicAtString("encoding/json/jsontext", "AppendFormat")
	// each writes the bytes its receiver holds, so the template copies them first, and calls the method on its own name of the pointer, p: everything else of the line is compared
	for _, n := range []string{"Format", "Compact", "Indent", "Canonicalize"} {
		if g, ok := manifestFuncs()["go/encoding/json/jsontext/Value."+n]; ok {
			g.pkg, g.method = "p", false
			manifestFuncs()["go/encoding/json/jsontext/Value."+n] = g
		}
	}
	handDeclared = append(handDeclared,
		handEntry{"go", "targets/go", "encoding/json/jsontext.oro", []string{"go/encoding/json/jsontext", "go/encoding/json/jsontext/Decoder", "go/encoding/json/jsontext/Encoder", "go/encoding/json/jsontext/Kind", "go/encoding/json/jsontext/Pointer", "go/encoding/json/jsontext/SyntacticError", "go/encoding/json/jsontext/Token", "go/encoding/json/jsontext/Value"}, nil, true, map[string]string{
			"go/encoding/json/jsontext.KindInvalid":                "a constant of the named type Kind, held as its integer, which the survey does not generate",
			"go/encoding/json/jsontext.KindNull":                   "a constant of the named type Kind, held as its integer, which the survey does not generate",
			"go/encoding/json/jsontext.KindFalse":                  "a constant of the named type Kind, held as its integer, which the survey does not generate",
			"go/encoding/json/jsontext.KindTrue":                   "a constant of the named type Kind, held as its integer, which the survey does not generate",
			"go/encoding/json/jsontext.KindString":                 "a constant of the named type Kind, held as its integer, which the survey does not generate",
			"go/encoding/json/jsontext.KindNumber":                 "a constant of the named type Kind, held as its integer, which the survey does not generate",
			"go/encoding/json/jsontext.KindBeginObject":            "a constant of the named type Kind, held as its integer, which the survey does not generate",
			"go/encoding/json/jsontext.KindEndObject":              "a constant of the named type Kind, held as its integer, which the survey does not generate",
			"go/encoding/json/jsontext.KindBeginArray":             "a constant of the named type Kind, held as its integer, which the survey does not generate",
			"go/encoding/json/jsontext.KindEndArray":               "a constant of the named type Kind, held as its integer, which the survey does not generate",
			"go/encoding/json/jsontext.Null":                       variable,
			"go/encoding/json/jsontext.False":                      variable,
			"go/encoding/json/jsontext.True":                       variable,
			"go/encoding/json/jsontext.BeginObject":                variable,
			"go/encoding/json/jsontext.EndObject":                  variable,
			"go/encoding/json/jsontext.BeginArray":                 variable,
			"go/encoding/json/jsontext.EndArray":                   variable,
			"go/encoding/json/jsontext.ErrDuplicateName":           variable,
			"go/encoding/json/jsontext.ErrNonStringName":           variable,
			"go/encoding/json/jsontext.AppendQuote":                generic,
			"go/encoding/json/jsontext.AppendUnquote":              generic,
			"go/encoding/json/jsontext.AppendFormat":               generic,
			"go/encoding/json/jsontext.NewDecoder":                 variadic,
			"go/encoding/json/jsontext.NewEncoder":                 variadic,
			"go/encoding/json/jsontext/Decoder.Reset":              variadic,
			"go/encoding/json/jsontext/Encoder.Reset":              variadic,
			"go/encoding/json/jsontext/Value.IsValid":              variadic,
			"go/encoding/json/jsontext.ValueOf":                    "a conversion of a named type, which the survey does not generate",
			"go/encoding/json/jsontext.PointerOf":                  "a conversion of a named type, which the survey does not generate",
			"go/encoding/json/jsontext/Pointer.String":             "a conversion of a named type, which the survey does not generate",
			"go/encoding/json/jsontext/SyntacticError.ByteOffset":  field,
			"go/encoding/json/jsontext/SyntacticError.JSONPointer": field,
			"go/encoding/json/jsontext/Pointer.Tokens":             "an iter.Seq applied to its yield (golibseq-2026-11-29), which the survey does not generate",
		}, nil, nil},
		handEntry{"go", "targets/go", "encoding/json/v2.oro", []string{"go/encoding/json/v2", "go/encoding/json/v2/SemanticError"}, nil, true, map[string]string{
			"go/encoding/json/v2.ErrUnknownName":            variable,
			"go/encoding/json/v2.Marshal":                   overAny,
			"go/encoding/json/v2.MarshalWrite":              overAny,
			"go/encoding/json/v2.MarshalEncode":             overAny,
			"go/encoding/json/v2.Unmarshal":                 overAny,
			"go/encoding/json/v2.UnmarshalRead":             overAny,
			"go/encoding/json/v2.UnmarshalDecode":           overAny,
			"go/encoding/json/v2.JoinOptions":               variadic,
			"go/encoding/json/v2.MarshalToFunc":             generic,
			"go/encoding/json/v2.MarshalFunc":               atAType,
			"go/encoding/json/v2.MarshalToFuncAt":           atAType,
			"go/encoding/json/v2.UnmarshalFunc":             atAType,
			"go/encoding/json/v2.UnmarshalFromFuncAt":       atAType,
			"go/encoding/json/v2.GetOption":                 atAType,
			"go/encoding/json/v2.UnmarshalFromFunc":         generic,
			"go/encoding/json/v2.JoinMarshalers":            variadic,
			"go/encoding/json/v2.JoinUnmarshalers":          variadic,
			"go/encoding/json/v2/SemanticError.ByteOffset":  field,
			"go/encoding/json/v2/SemanticError.GoType":      field,
			"go/encoding/json/v2/SemanticError.JSONPointer": field,
			"go/encoding/json/v2/SemanticError.JSONKind":    field,
			"go/encoding/json/v2/SemanticError.JSONValue":   field,
		}, []string{"go/encoding/json/v2/MarshalerTo", "go/encoding/json/v2/UnmarshalerFrom"}, nil},
	)
}
