package golang

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/ir"
)

// print runs gen's front half on a source and prints every export through the
// IR (FromResidual), as `gen -printer ir` does. It skips the legality step, so
// it is for sources that pass it; checked says -checked's rewrite is wanted.
func print(t *testing.T, src string, checked bool) string {
	t.Helper()
	src = filepath.Join("..", "..", src)
	layers, err := emit.SearchPath(src, filepath.Join("..", "..", "targets"))
	if err != nil {
		t.Fatal(err)
	}
	dirs := []string{filepath.Dir(src), filepath.Join("..", "..", "lib")}
	tg, err := emit.LoadTargetLayers("go", layers, dirs)
	if err != nil {
		t.Fatal(err)
	}
	if mutateTarget != nil {
		mutateTarget(tg)
	}
	text, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	forms, err := core.ReadEntry(string(text), src)
	if err != nil {
		t.Fatal(err)
	}
	prog, _, err := core.LoadWithDefs(forms, core.SearchPath(dirs), tg)
	if err != nil {
		t.Fatal(err)
	}
	env, err := tg.Env(prog)
	if err != nil {
		t.Fatal(err)
	}
	reqs := emit.InstallRequires(env, prog)
	exports := append([]string(nil), prog.Exports...)
	sort.Strings(exports)
	var out strings.Builder
	for _, q := range exports {
		name := "t-" + q[strings.LastIndex(q, ".")+1:]
		nf, err := core.Normalize(prog.Defs[q], env, core.DefaultFuel)
		if err != nil {
			t.Fatal(err)
		}
		if nf, err = emit.DischargeRequires(reqs, tg, name, prog.Sigs[q], nf,
			func(x *core.Term) (*core.Term, error) { return ir.DischargeRanges(tg, prog.Sigs[q], x) }); err != nil {
			t.Fatal(err)
		}
		// THE DECIDED PATH, as the drivers take it: under -checked the decision
		// writes `trap` where an operation is not proven.
		f, err := ir.Lower(tg, name, prog.Sigs[q], nf, ir.Options{Decided: true})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ir.SelectNumbers(tg, f); err != nil { // as Entry does
			t.Fatal(err)
		}
		ir.Decide(tg, f, checked)
		// a trapped operation's checked form is a term (templates-research §3),
		// inlined by the interpretation, as Entry applies it
		if n, err := ir.RealizeOps(tg, f); err != nil {
			t.Fatal(err)
		} else if n > 0 {
			ir.Decide(tg, f, checked)
		}
		code, err := FromFunc(tg, f)
		if err != nil {
			t.Fatal(err)
		}
		out.WriteString(code)
	}
	return out.String()
}

// mutateTarget, when set, changes the loaded target: a planted fault's hook.
var mutateTarget func(*emit.Target)

// TWO ROUNDINGS ARE TWO OPERATIONS ON GO (numbers.md §6.2): Go's specification
// lets `x*y + z` become one fused operation, "possibly across statements",
// unless an explicit conversion rounds the product, so dot's product prints
// inside float64(…), and the sum after it rounds again. Planted fault: Go's
// fmul declared without the conversion, which this test sees.
func TestGoNeverFusesTwoRoundings(t *testing.T) {
	rounded := regexp.MustCompile(`float64\(\S+ \* \S+\)`) // its operands written where they are read, or bound
	if dot := print(t, "examples/native/dot.oro", false); !rounded.MatchString(dot) {
		t.Fatalf("dot's product is not rounded by a conversion, so Go may fuse it:\n%s", dot)
	}
	mutateTarget = func(tg *emit.Target) {
		p := tg.Prims["go.fmul"]
		p.Form = plantOnce(t, p.Form, "float64(", "(")
		tg.SetPrim("go.fmul", p)
	}
	defer func() { mutateTarget = nil }()
	if dot := print(t, "examples/native/dot.oro", false); rounded.MatchString(dot) {
		t.Errorf("the planted fault (fmul with no conversion) went unseen:\n%s", dot)
	}
}

func has(t *testing.T, code, want, why string) {
	t.Helper()
	if !strings.Contains(code, want) {
		t.Errorf("missing %q (%s) in\n%s", want, why, code)
	}
}

// TestTheMeasuredRules: each decision of spec §9.4 the gauntlet's programs
// exercise is visible in what is printed.
func TestTheMeasuredRules(t *testing.T) {
	dot := print(t, "examples/native/dot.oro", false)
	has(t, dot, "[:", "bounds-check re-slicing, from the `where` len p = len q (L13)")
	has(t, dot, "for ; ; ", "PostVars: the index moves to the post clause")
	has(t, dot, "return v", "soleExit: the accumulator is returned, with no result temporary")
	if n := strings.Count(dot, "float64\n"); n != 0 {
		t.Errorf("soleExit: %d float64 result temporaries declared, want none:\n%s", n, dot)
	}

	tok := print(t, "examples/json/tokenize.oro", false)
	has(t, tok, " || ", "connectives print as operators (L10)")
	has(t, tok, "[]byte", "the stack's element is a byte (Theorem D′)")

	tally := print(t, "examples/native/wordcount-go.oro", true)
	has(t, tally, `panic("int overflow")`, "a trap-mode add prints the target's checked form")
}

// TestNoRestrictWithoutItsPremise: the spec §9.4 witness prints no re-slice.
func TestNoRestrictWithoutItsPremise(t *testing.T) {
	code := print(t, "ir/testdata/count-zeros.oro", false)
	if strings.Contains(code, "[:") {
		t.Fatalf("a re-slice without len a ≤ len b assumed:\n%s", code)
	}
}

// TestPrintingIsAFunction: two prints of one program are one text.
func TestPrintingIsAFunction(t *testing.T) {
	a := print(t, "examples/json/tree.oro", false)
	b := print(t, "examples/json/tree.oro", false)
	if a != b {
		t.Fatal("two prints of one program differ")
	}
}
