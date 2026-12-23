package emit_test

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
)

// A VARIADIC CALL IS ITS DECLARATION APPLIED TO THE WORD ITS ARGUMENTS SPELL
// (spec/variadic.md §3). f : X × T* → B, and Go's spec builds the slice from
// the arguments, so `(fmt.Println a b c)` is Println of the list a b c, and
// `(spread xs)` is Println of a list one has, Go's `xs...`.
func TestAVariadicCallIsTheWordItsArgumentsSpell(t *testing.T) {
	const head = "use go\nuse go/fmt as fmt\nuse go/strings as strings\nexport "
	for _, c := range []struct {
		body, want string // want: in the emitted Go, or the refusal
		ok         bool
	}{
		// none, one, and more than the old wall of three; Go's own call
		{`fn f(n ∈ 0..100, s ∈ go.bytestring, bs ∈ Array(0..255)) (Int) {
    fmt.Println()
    0
}`, "fmt.Println()", true},
		{`fn f(n ∈ 0..100, s ∈ go.bytestring, bs ∈ Array(0..255)) (Int) {
    fmt.Println(n)
    0
}`, "fmt.Println(v0)", true},
		{`fn f(n ∈ 0..100, s ∈ go.bytestring, bs ∈ Array(0..255)) (Int) {
    fmt.Println(n, s, n, s, n)
    0
}`, "fmt.Println(v0, v1, v0, v1, v0)", true},
		// fixed parameters before the list
		{`fn f(n ∈ 0..100, s ∈ go.bytestring, bs ∈ Array(0..255)) (Int) {
    fmt.Printf("%d %s\n", n, s)
    0
}`, `fmt.Printf("%d %s\n", v0, v1)`, true},
		{`fn f(n ∈ 0..100, s ∈ go.bytestring, bs ∈ Array(0..255)) (Int) {
    fmt.Printf("x\n")
    0
}`, `fmt.Printf("x\n")`, true},
		// a table is ONE value of ...any, as Go's fmt.Println(bs) prints it, at the Go type the
		// program says (ADR 0190 item 4), a parameter's as any other
		{`fn f(n ∈ 0..100, s ∈ go.bytestring, bs ∈ Array(0..255)) (Int) {
    fmt.Println(go.bytes(bs))
    0
}`, "fmt.Println((v", true},
		{`fn f(n ∈ 0..100, s ∈ go.bytestring, bs ∈ Array(0..255)) (Int) {
    fmt.Println(bs)
    0
}`, "go.Value is required here", false},
		// spread hands the table as the list: Go's slices are not covariant,
		// so a table of bytes is no list of boxes, as Go itself refuses
		// a table of integers spread: the variadic's list, each integer entering the empty interface as one value (ADR 0046,
		// 0190); refused by the old route, which held Go's `ws...` to Go's []any
		{`fn f(n ∈ 0..100, s ∈ go.bytestring, bs ∈ Array(0..255)) (Int) {
    ws = array { 1, 2, 3 }
    fmt.Println(ws...)
    len(ws)
}`, "fmt.Println(", true},
		// a list of one type, handed with spread
		{`fn f(n ∈ 0..100, s ∈ go.bytestring, bs ∈ Array(0..255)) (Int) {
    strings.NewReplacer("a", s)
    0
}`, "", true},
		// misuse, each refused by the loader
		{`fn f(n ∈ 0..100, s ∈ go.bytestring, bs ∈ Array(0..255)) (Int) {
    fmt.Println(bs..., n)
    0
}`, "stands alone", false},
		{`fn f(n ∈ 0..100, s ∈ go.bytestring, bs ∈ Array(0..255)) (Int) {
    fmt.Printf()
    0
}`, "Printf takes 2 argument(s), given 0", false},
		{`fn f(n ∈ 0..100, s ∈ go.bytestring, bs ∈ Array(0..255)) (Int) {
    go.text(s...)
    0
}`, "stands only as that call's argument", false},
		{`fn f(n ∈ 0..100, s ∈ go.bytestring, bs ∈ Array(0..255)) (Int) {
    ignore(go.text(s...))
    0
}`, "stands only as that call's argument", false},
	} {
		out, err := entryGoLoad(t, head+c.body)
		switch {
		case c.ok && err != nil:
			t.Errorf("%s: refused: %v", c.body, err)
		case c.ok && !strings.Contains(out, c.want):
			t.Errorf("%s: want %q in:\n%s", c.body, c.want, out)
		case !c.ok && err == nil:
			t.Errorf("%s: accepted, and should be refused (%s)", c.body, c.want)
		case !c.ok && !strings.Contains(err.Error(), c.want):
			t.Errorf("%s: want %q, got %v", c.body, c.want, err)
		}
	}
}

// The word `spread` is the language's.
func TestSpreadIsNotADefinition(t *testing.T) {
	_, err := entryGoLoad(t, `use go
fn spread(x) { x }
export fn f() (Int) { 0 }`)
	if err == nil || !strings.Contains(err.Error(), "which is the language's") {
		t.Errorf("a definition named spread: got %v", err)
	}
}

// A VARIADIC STATEMENT'S VALUE IS THE UNIT: the host's results are forgotten,
// and "its value is argument 0" would make it the list. A function whose value
// is a print was refused while its list was its value (the table, fixed once as
// a list of boxes and once as the function's result). Its value being the unit, a
// function declared `()` ending in one is accepted, and one declared `(Int)` is
// refused, the unit no integer (findings 19, 10).
func TestAVariadicStatementsValueIsTheUnit(t *testing.T) {
	src := func(result string) string {
		return "use go\nuse go/fmt\nexport fn f(n ∈ 0..9) " + result + " {\n    fmt.Println(n)\n    fmt.Println(n + 1)\n}\n"
	}
	if _, err := entryGoLoad(t, src("()")); err != nil {
		t.Errorf("a function ending in a print: %v", err)
	}
	if _, err := entryGoLoad(t, src("(Int)")); err == nil || !strings.Contains(err.Error(), "its body answers nothing, ()") {
		t.Errorf("a function declared (Int) ending in a print, whose value is the unit: want it refused, got %v", err)
	}
}

// entryGoLoad is entryGo returning a load error instead of failing on it.
func entryGoLoad(t *testing.T, src string) (string, error) {
	t.Helper()
	return entryGo(t, src) // the compiler that ships returns the load's refusal as its own
}

var _ = emit.DeclaredName

// A SPREAD STANDS ONLY AS A VARIADIC CALL'S LIST (spec/variadic.md §3, ADR 0046): the old compiler's loader refused `xs...`
// anywhere else, and the evaluator, which never ran that loader, read it as xs, so `go.text(s...)` compiled as `go.text(s)`
// (reducerdel-2026-12-06 §4b). THE PLANTED FAULT reads it as its table again, and the call compiles.
func TestASpreadStandsOnlyAsAVariadicsList(t *testing.T) {
	const src = "use go\nexport fn f(s ∈ go.bytestring) (Int) {\n    ignore(go.text(s...))\n    0\n}\n"
	if _, err := entryGo(t, src); err == nil || !strings.Contains(err.Error(), "stands only as that call's argument") {
		t.Errorf("a spread at a call that takes no list: want it refused, got %v", err)
	}
	eval.PlantSpreadAnywhere = true
	defer func() { eval.PlantSpreadAnywhere = false }()
	if _, err := entryGo(t, src); err != nil {
		t.Errorf("with a spread read as its table anywhere, the call should compile, so the test can see the rule: %v", err)
	}
}
