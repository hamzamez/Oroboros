package gen

import (
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
)

// GO STATES ITS REALIZATIONS (ADR 0088; plan item 5, realize-research): every name of the language is read by
// targets/go/realize.oro's statement and none by the search over Go's spellings. Each statement's first declaration is the one
// the search finds (PlantSpellingFault reads by the search again), so the file says what was true; `mod`, which Go does not
// state, is the language's definition over `%` (ADR 0182), and a double's `==` is Go's polymorphic one, over Any.
func TestGoStatesItsRealizations(t *testing.T) {
	compareStated(t, "go", 60, map[string]bool{})
	prog := func(body string) error {
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": body})
		return err
	}
	const same = "export fn f(x ∈ F64, y ∈ F64) (Bool) { x == y }\n"
	const rem = "export fn f(a ∈ -9..9) (Int) { a mod 5 }\n"
	if err := prog(same); err != nil {
		t.Errorf("a double's == on Go: %v", err)
	}
	if err := prog(rem); err != nil {
		t.Errorf("a mod on Go, the language's definition: %v", err)
	}
	ir.PlantAnyNoSort = true
	err := prog(same)
	ir.PlantAnyNoSort = false
	if err == nil || !strings.Contains(err.Error(), "takes operands of that sort") {
		t.Errorf("with a parameter over Any for integers alone: want the double refused, got %v", err)
	}
	emit.PlantDerivedUnbound = true
	err = prog(rem)
	emit.PlantDerivedUnbound = false
	if err == nil || !strings.Contains(err.Error(), "mod is not bound") {
		t.Errorf("with a derived operation left unbound: want mod refused, got %v", err)
	}
}

// compareStated holds target's statements to the search over its spellings: every name found both ways is the same declaration,
// first realization and checked form, but for the names apart, whose difference is the caller's to state.
func compareStated(t *testing.T, target string, least int, apart map[string]bool) {
	t.Helper()
	load := func() *emit.Target {
		tg, err := emit.LoadTargetLayers(target, []string{filepath.Join("..", "..", "targets")}, []string{filepath.Join("..", "..", "lib")})
		if err != nil {
			t.Fatal(err)
		}
		return tg
	}
	stated := load()
	if !stated.States() {
		t.Fatalf("%s states no realization: its names are found by spelling", target)
	}
	emit.PlantSpellingFault = true
	searched := load()
	emit.PlantSpellingFault = false
	var names []string
	for n := range stated.Realized {
		names = append(names, n)
	}
	sort.Strings(names)
	compared := 0
	for _, n := range names {
		a, ok := stated.Prims.Get(n)
		b, found := searched.Prims.Get(n)
		if !ok || !found || n == "!=" { // ≠ is derived, the search's alone by opAlias (ADR 0224)
			continue
		}
		compared++
		if same := a.Form == b.Form && a.Checked == b.Checked; same == apart[n] {
			t.Errorf("%s states %s as %q checked %q, and the search finds %q checked %q", target, n, a.Form, a.Checked, b.Form, b.Checked)
		}
	}
	if compared < least {
		t.Errorf("%s: %d names compared: the test says nothing", target, compared)
	}
}

// THE BROWSER STATES ITS REALIZATIONS, and with it every page's JavaScript (targets/js/realize.oro, ADR 0225). Each is what the
// search found but four: `*`, whose first realization adds 0, a product of integers having one zero, and `&`, `|` and `⊕`, whose first realization is the one that holds on the whole word, the split by 2³²,
// where the search's was the 32-bit operator, the operation only where the result is proven in S₃₂, now a later one. A later one
// is chosen by the operands and the result: with the result unasked, an and of two values below 2³² is written as ToInt32 of it.
func TestTheBrowserStatesItsRealizations(t *testing.T) {
	compareStated(t, "browser", 45, map[string]bool{"&": true, "|": true, "⊕": true, "*": true})
	gen := func(src string) string {
		out, err := surfaceGen(t, "browser", map[string]string{"p.oro": src})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	const unsigned = "export fn f(a ∈ 0..2^32-1, b ∈ 0..2^32-1) (Int) { a & b }\n"
	for _, c := range []struct{ src, has string }{
		{"export fn f(a ∈ 0..2^31-1, b ∈ 0..2^32-1) (Int) { a & b }\n", "((v0 & v1))"},
		{unsigned, "((v0 & v1) >>> 0)"},
		{"export fn f(a ∈ 0..2^40, b ∈ 0..2^50) (Int) { a & b }\n", "/ 4294967296) & "},
		{"export fn f(a ∈ 0..2^40, k ∈ 0..31) (Int) { a >> k }\n", "Math.floor("},
		{"export fn f(a ∈ 0..2^32-1, k ∈ 0..31) (Int) { a >> k }\n", "v0 >>> v1"},
	} {
		if out := gen(c.src); !strings.Contains(out, c.has) {
			t.Errorf("want %q of %s%s", c.has, c.src, out)
		}
	}
	ir.PlantResultUnasked = true
	out := gen(unsigned)
	ir.PlantResultUnasked = false
	if strings.Contains(out, ">>> 0") {
		t.Errorf("with the result unasked, the and should be the signed 32-bit one:\n%s", out)
	}
}
