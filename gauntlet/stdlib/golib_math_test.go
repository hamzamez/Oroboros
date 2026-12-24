package stdlib

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

const mathAConstant = "a constant of a named integer type, which the survey does not generate, held as its integer"

const mathGeneric = "generic over Go's integer types, which the survey does not generate; declared at int"

const mathOfASet = "generic, declared of a set (spec/typevalues.md): the survey generates nothing generic; run by cmd/build's TestHashesAreGos"

func init() {
	handDeclared = append(handDeclared,
		handEntry{"go", "targets/go", "math/rand.oro", []string{"go/math/rand", "go/math/rand/Rand", "go/math/rand/Zipf"}, nil, true,
			map[string]string{"go/math/rand.Shuffle": filesACallback, "go/math/rand/Rand.Shuffle": filesACallback},
			[]string{"go/math/rand/Source", "go/math/rand/Source64"}, nil})
}

// bigExempt is what the survey lacks of math/big: the constants of its two named types, a fresh Float, and its Int and Rat called with no number to write.
func bigExempt() map[string]string {
	out := map[string]string{
		"go/math/big/Float.new":    "the zero Float, new(big.Float): the survey writes a literal only for a struct with exported fields",
		"go/math/big/Float.intOf":  "x.Int(nil), the integer the host makes: one of the program's is a value of the language, which no call writes",
		"go/math/big/Int.divideOf": "z.Divide(x, y, r, mode) with z and r fresh: r stands between the arguments, where the rule of a fresh receiver (ADR 0219) reads an out parameter first or last",
		"go/math/big/Float.ratOf":  "x.Rat(nil), the rational the host makes, as intOf",
	}
	const answersIt = "the method on a new number, answered with its error: the survey's writes its receiver, and the rule of a fresh receiver (ADR 0219) reads no receiver beside another result"
	for _, n := range strings.Fields("Int.unmarshalTextOf Int.unmarshalJSONOf Int.gobDecodeOf Int.scanOf Rat.unmarshalTextOf Rat.gobDecodeOf Rat.scanOf") {
		out["go/math/big/"+n] = answersIt
	}
	for _, n := range strings.Fields("bitsOf setBitsOf") {
		out["go/math/big/Int."+n] = "a number's digits, copied: Go's Bits and SetBits share the number's memory, which no value of the language gives away; cmd/build's TestTheDigitsOfAnInteger"
	}
	for _, n := range strings.Fields("ToNearestEven ToNearestAway ToZero AwayFromZero ToNegativeInf ToPositiveInf Trunc Floor Round Ceil Below Exact Above") {
		out["go/math/big."+n] = mathAConstant
	}
	return out
}

var cmplxDecl = regexp.MustCompile(`(?m)^    pub fn (\w+)\(([^)]*)\) \((.*?)\) pure \{ host expr "(.*)" import "math/cmplx" \}$`)

// EVERY FUNCTION OF math/cmplx IS DECLARED AT GO'S OWN TYPES, read off its source: the survey declares no complex number, so its table has no row for the package. THE FAULTS: a
// parameter of another type, a result of another, a template that calls another function, and a function left out.
func TestCmplxDeclaresGosFunctions(t *testing.T) {
	want := map[string]string{}
	files, err := filepath.Glob(filepath.Join(runtime.GOROOT(), "src", "math", "cmplx", "*.go"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no source of math/cmplx: %v", err)
	}
	oro := map[string]string{"complex128": "go.complex128", "float64": "go.float64", "bool": "Bool"}
	list := func(l *ast.FieldList) (names, sets []string) {
		if l == nil {
			return
		}
		for _, f := range l.List {
			set := oro[types.ExprString(f.Type)]
			for _, n := range f.Names {
				names = append(names, n.Name)
				sets = append(sets, set)
			}
			if len(f.Names) == 0 {
				sets = append(sets, set)
			}
		}
		return
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range parsed.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.IsExported() {
				args, in := list(fn.Type.Params)
				_, out := list(fn.Type.Results)
				for i := range args {
					args[i] = "${" + args[i] + "}"
				}
				want[fn.Name.Name] = strings.Join(in, ", ") + " -> " + strings.Join(out, ", ") + " by cmplx." + fn.Name.Name + "(" + strings.Join(args, ", ") + ")"
			}
		}
	}
	b, err := os.ReadFile(filepath.Join(root, "targets", "go", "math", "cmplx.oro"))
	if err != nil {
		t.Fatal(err)
	}
	named := regexp.MustCompile(`(?:^|, )\S+ ∈ `)
	wrong := func(src string) (out []string) {
		got := map[string]string{}
		for _, m := range cmplxDecl.FindAllStringSubmatch(src, -1) {
			sets := func(s string) string { return strings.TrimPrefix(named.ReplaceAllString(", "+s, ", "), ", ") }
			got[m[1]] = sets(m[2]) + " -> " + sets(m[3]) + " by " + m[4]
		}
		for n, w := range want {
			if got[n] != w {
				out = append(out, n+" is declared "+got[n]+", and Go's is "+w)
			}
		}
		for n := range got {
			if want[n] == "" {
				out = append(out, n+" is no function of Go's")
			}
		}
		return out
	}
	src := string(b)
	for _, w := range wrong(src) {
		t.Error(w)
	}
	for _, f := range [][2]string{{"fn Abs(x ∈ go.complex128)", "fn Abs(x ∈ go.float64)"}, {"(x ∈ go.complex128) (Bool)", "(x ∈ go.complex128) (go.float64)"}, {"cmplx.Sinh(", "cmplx.Sin("}, {"pub fn Cot(", "fn Cot("}} {
		if planted := strings.Replace(src, f[0], f[1], 1); planted == src || len(wrong(planted)) == 0 {
			t.Errorf("planted: %q for %q is accepted", f[1], f[0])
		}
	}
}
