package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A HELPER WHOSE HEADER STATES NO SETS IS PROVEN ONCE AT ITS CALLS (ir/copies.go): at the hull of what they give it, which the intervals have found; where its claims are not proven there, each call owes its own as
// before. What is refused is refused as before, and what is accepted too: only what is asked of the prover is less.
func TestAHelperIsProvenAtItsCalls(t *testing.T) {
	const small = "fn small(i) { assert i < 10; i + 1 }\nexport fn f(n ∈ 0..4, m ∈ 0..4) (Int) { CALLS }\n"
	const at = "fn at(i, n) { assert i < n; n - i }\nexport fn f(n ∈ 1..4, m ∈ 1..4) (Int) { CALLS }\n"
	const both = "fn both(p) { assert p.a < 10; assert p.b >= 0; p.a + p.b }\nexport fn f(n ∈ 0..4, m ∈ -3..4) (Int) { CALLS }\n"
	const first = "fn first(t) { if len(t) > 0 { assert t[0] < 100; t[0] } else { 0 } }\nexport fn f(a ∈ Array(0..9), b ∈ Array(0..HI)) (Int) { first(a) + first(b) }\n"
	const long = "fn first(t) { t[0] }\nexport fn f(a ∈ Array(0..9), b ∈ Array(0..9)) (Int) where len(a) > 0 && len(b) >= LO { first(a) + first(b) }\n"
	const nested = "fn inner(i) { assert i < 10; i + 1 }\nfn outer(i) { inner(i) + inner(i + 1) }\nexport fn f(n ∈ 0..4, m ∈ 0..4) (Int) { CALLS }\n"
	gen := func(src string) (int, error) {
		was := ir.CopiesTaken
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": src})
		return ir.CopiesTaken - was, err
	}
	cases := []struct {
		what, src string
		taken     bool
		why       string
	}{
		{"at a range each", strings.Replace(small, "CALLS", "small(n) + small(m + 5)", 1), true, ""},
		{"the second false", strings.Replace(small, "CALLS", "small(n) + small(m + 6)", 1), false, openAssert},
		{"the first false", strings.Replace(small, "CALLS", "small(m + 6) + small(n)", 1), false, openAssert},
		{"what the hull forgets is each call's", strings.Replace(at, "CALLS", "at(n - 1, n) + at(m, m + 1)", 1), false, ""},
		{"and false there", strings.Replace(at, "CALLS", "at(n - 1, n) + at(m, m)", 1), false, "assert"},
		{"a record's fields", strings.Replace(both, "CALLS", "both(record { a : n, b : n }) + both(record { a : m, b : 7 })", 1), true, ""},
		{"a field's false", strings.Replace(both, "CALLS", "both(record { a : n, b : n }) + both(record { a : n, b : m })", 1), false, openAssert},
		{"a table's elements", strings.Replace(first, "HI", "99", 1), true, ""},
		{"an element past", strings.Replace(first, "HI", "100", 1), false, openAssert},
		{"a length is each call's", strings.Replace(long, "LO", "1", 1), false, ""},
		{"and false there", strings.Replace(long, "LO", "0", 1), false, "indexing"},
		{"one in another", strings.Replace(nested, "CALLS", "outer(n) + outer(m + 4)", 1), true, ""},
		{"false within", strings.Replace(nested, "CALLS", "outer(n) + outer(m + 5)", 1), false, openAssert},
		{"in a loop", strings.Replace(small, "CALLS", "loop i = 0, s = 0 { i < 8 && s < 1000 -> again(i + 1, s + small(i) + small(i + 1)); else -> s + n + m }", 1), true, ""},
		{"false in a loop's last round", strings.Replace(small, "CALLS", "loop i = 0, s = 0 { i < 10 && s < 1000 -> again(i + 1, s + small(i) + small(i + 1)); else -> s + n + m }", 1), false, openAssert},
	}
	for _, c := range cases {
		n, err := gen(c.src)
		if c.why == "" && err != nil || c.why != "" && (err == nil || !strings.Contains(err.Error(), c.why)) {
			t.Errorf("%s: want %q, got %v", c.what, c.why, err)
		}
		if c.taken != (n > 0) {
			t.Errorf("%s: %d copies were taken at the hull, want some %v", c.what, n, c.taken)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, p := range []struct {
		plant *bool
		what  string
		src   string
	}{
		{&ir.PlantHullOfOneCall, "proven at the first call alone, the second's false claim", cases[1].src},
		{&ir.PlantHullUnproven, "taken unproven, a false claim", cases[2].src},
	} {
		*p.plant = true
		_, err := gen(p.src)
		*p.plant = false
		if err != nil {
			t.Errorf("%s is to pass, got %v", p.what, err)
		}
	}
	ir.PlantHullUnasked = true
	n, err := gen(cases[0].src)
	ir.PlantHullUnasked = false
	if n != 0 || err != nil {
		t.Errorf("unasked, none is taken and each call proves its own: %d, %v", n, err)
	}
}

// A MAP'S VALUES ARE PROMISED BY NO CALL'S OWN PROOF, so a definition of a map is proven once of a map of any values of their kind (eval/define.go, unsaid): what needs no more of them is taken at every call, and what
// needs their set is each call's, decided of what that call gives.
func TestAMapsValuesAreNotAssumedOfACall(t *testing.T) {
	const head = "fn get(m ∈ Map(Int, 0..9), k ∈ 0..3) (Int) { CLAIM; case m[k] { 'some(v) -> { assert v <= TOP; v }; 'none -> 0 } }\n" +
		"export fn f(n ∈ 0..3) (Int) {\n    var a := map(4)\n    a[1] := 5\n    var b := map(4)\n    b[1] := VALUE\n    get(a, n) + get(b, n)\n}\n"
	prog := func(claim, top, value string) map[string]string {
		return map[string]string{"p.oro": strings.NewReplacer("CLAIM", claim, "TOP", top, "VALUE", value).Replace(head)}
	}
	for _, c := range []struct {
		what string
		src  map[string]string
		why  bool
	}{
		{"both in the set", prog("()", "9", "6"), false},
		{"one past what the claim says", prog("()", "5", "6"), true},
		{"one past the set", prog("()", "9", "500"), true},
		{"a claim that needs none of them", prog("assert k * k <= 9", "9", "6"), false},
		{"and false", prog("assert k * k <= 8", "9", "6"), true},
	} {
		if _, err := surfaceGen(t, "go", c.src); (err != nil) != c.why {
			t.Errorf("%s: want it refused %v, got %v", c.what, c.why, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantMapValuesAssumed = true
	defer func() { eval.PlantMapValuesAssumed = false }()
	if _, err := surfaceGen(t, "go", prog("()", "9", "500")); err != nil {
		t.Errorf("with a map's values assumed of every call, 500 is to pass the body's claim, got %v", err)
	}
}
