package golang_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
)

// print compiles a source by the compiler that ships, as `gen` does, and answers every export's printed Go in order; checked
// says -checked's traps are wanted. (Until step 4b it lowered the reducer's residual itself, reducerdel-2026-12-06.)
func print(t *testing.T, src string, checked bool) string {
	t.Helper()
	src = filepath.Join("..", "..", src)
	layers, err := emit.SearchPath(src, filepath.Join("..", "..", "targets"))
	if err != nil {
		t.Fatal(err)
	}
	dirs := []string{filepath.Dir(src), filepath.Join("..", "..", "lib")}
	emit.ResetImports()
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
	forms, err := core.ReadModule(string(text), src, core.ModulePath(src, nil))
	if err != nil {
		t.Fatal(err)
	}
	r, err := core.LoadResolved(forms, core.SearchPath(dirs), tg)
	if err != nil {
		t.Fatal(err)
	}
	us, err := eval.Compile(tg, r, "t", checked, nil)
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	for _, u := range us {
		out.WriteString(u.Code)
	}
	return out.String()
}

// plantOnce is s with its one occurrence of old replaced by new (plant_test.go's, for this external file).
func plantOnce(t testing.TB, s, old, new string) string {
	t.Helper()
	if n := strings.Count(s, old); n != 1 {
		t.Fatalf("the planted rewrite's fragment %q occurs %d times, not once: restate the fault", old, n)
	}
	return strings.Replace(s, old, new, 1)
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
		p := tg.Prims.At("go.fmul")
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
