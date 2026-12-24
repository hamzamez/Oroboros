package gen

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A HELPER WHOSE HEADER STATES NO SETS IS PROVEN ONCE AT ITS CALLS (ir/copies.go): at the hull of what they give it, which the intervals have found; where its claims are not proven there, each call owes its own as
// before. What is refused is refused as before, and what is accepted too: only what is asked of the prover is less.
func TestAHelperIsProvenAtItsCalls(t *testing.T) {
	was := ir.NoCache
	ir.NoCache = true
	defer func() { ir.NoCache = was }() // it counts proofs, and a program proven once on a machine is not proven again (bfcaa043)
	const small = "fn small(i) { assert i < 10; i + 1 }\nexport fn f(n ∈ 0..4, m ∈ 0..4) (Int) { CALLS }\n"
	const at = "fn at(i, n) { assert i < n; n - i }\nexport fn f(n ∈ 1..4, m ∈ 1..4) (Int) { CALLS }\n"
	const both = "fn both(p) { assert p.a < 10; assert p.b >= 0; p.a + p.b }\nexport fn f(n ∈ 0..4, m ∈ -3..4) (Int) { CALLS }\n"
	const first = "fn first(t) { if len(t) > 0 { assert t[0] < 100; t[0] } else { 0 } }\nexport fn f(a ∈ Array(0..9), b ∈ Array(0..HI)) (Int) { first(a) + first(b) }\n"
	const long = "fn first(t) { t[0] }\nexport fn f(a ∈ Array(0..9), b ∈ Array(0..9)) (Int) where len(a) > 0 && len(b) >= LO { first(a) + first(b) }\n"
	const nested = "fn inner(i) { assert i < 10; i + 1 }\nfn outer(i) { inner(i) + inner(i + 1) }\nexport fn f(n ∈ 0..4, m ∈ 0..4) (Int) { CALLS }\n"
	gen := func(src string) (int, error) {
		was := ir.CopiesTaken.Get()
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": src})
		return ir.CopiesTaken.Get() - was, err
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

// A MAP'S VALUES ARE OWED AT THE CALL, as a table's elements are (ADR 0197), so a definition of a map is proven once of every map of its set, and each call owes that its map is one.
func TestAMapsValuesAreNotAssumedOfACall(t *testing.T) {
	planted.Beside(t)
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
	eval.PlantMapValuesUnowed = true
	defer func() { eval.PlantMapValuesUnowed = false }()
	if _, err := surfaceGen(t, "go", prog("()", "9", "500")); err != nil {
		t.Errorf("with a map's values assumed of every call, 500 is to pass the body's claim, got %v", err)
	}
}

// lin is a·x + b·y + c.
type lin struct{ a, b, c int }

func (l lin) at(x, y int) int { return l.a*x + l.b*y + l.c }
func (l lin) say(x, y string) string {
	return fmt.Sprintf("%d * %s + %d * %s + %d", l.a, x, l.b, y, l.c)
}

// RANDOM HELPERS WITHOUT SETS, AND THE TRUTH BY RUNNING EVERY INPUT: an inner one that asserts, an outer that asserts and calls it twice, an entry that calls both, each argument a linear form of its caller's. A
// program with a false assertion on some input is refused, whatever was taken at a hull; and some are taken, or this asks nothing.
func TestNoRandomHelpersFalseClaimIsTaken(t *testing.T) {
	seed := planted.Seed(t)
	if v := os.Getenv("ORO_SEED"); v != "" {
		fmt.Sscan(v, &seed)
	}
	// a program proven is not proven again (verdict-2026-12-23), and then takes nothing at a hull: a seed repeated is to count as it did
	defer func(was bool) { ir.NoCache = was }(ir.NoCache)
	ir.NoCache = true
	r := rand.New(rand.NewSource(seed))
	draw := func(w int) lin { return lin{r.Intn(2*w+1) - w, r.Intn(2*w+1) - w, r.Intn(9) - 4} }
	taken, falseOnes, accepted := 0, 0, 0
	for k := range planted.Sample(100) {
		var inner, outer lin  // what each asserts is at most its bound
		var in, out [2][2]lin // the arguments of the two calls of each
		inner, outer = draw(2), draw(2)
		for i := range in {
			in[i], out[i] = [2]lin{draw(1), draw(1)}, [2]lin{draw(1), draw(1)}
		}
		hi, ho := -1<<30, -1<<30
		for n := range 5 {
			for m := range 5 {
				for _, o := range out {
					x, y := o[0].at(n, m), o[1].at(n, m)
					ho = max(ho, outer.at(x, y))
					for _, i := range in {
						hi = max(hi, inner.at(i[0].at(x, y), i[1].at(x, y)))
					}
				}
			}
		}
		bi, bo := hi+r.Intn(12)-1, ho+r.Intn(12)-1 // one time in twelve one short of the truth
		// and one program in eight so whatever is drawn: of a quarter's 25, none was false one run in eighty
		if k%8 == 7 {
			bi = hi - 1
		}
		src := fmt.Sprintf("fn inner(x, y) { assert %s <= %d; x - y }\nfn outer(x, y) { assert %s <= %d; inner(%s, %s) + inner(%s, %s) }\n"+
			"export fn f(n ∈ 0..4, m ∈ 0..4) (Int) { outer(%s, %s) + outer(%s, %s) }\n", inner.say("x", "y"), bi, outer.say("x", "y"), bo,
			in[0][0].say("x", "y"), in[0][1].say("x", "y"), in[1][0].say("x", "y"), in[1][1].say("x", "y"),
			out[0][0].say("n", "m"), out[0][1].say("n", "m"), out[1][0].say("n", "m"), out[1][1].say("n", "m"))
		was := ir.CopiesTaken.Get()
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": src})
		if err == nil {
			accepted++
			if ir.CopiesTaken.Get() > was {
				taken++
			}
		}
		if bi < hi || bo < ho {
			if falseOnes++; err == nil {
				t.Fatalf("seed %d, case %d: accepted, and an assertion of it is false (inner reaches %d, outer %d):\n%s", seed, k, hi, ho, src)
			}
		}
	}
	t.Logf("seed %d: %d accepted, %d of them with a claim taken at a hull, %d false", seed, accepted, taken, falseOnes)
	if taken == 0 || falseOnes == 0 {
		t.Errorf("seed %d: %d taken and %d false, so nothing is asked here", seed, taken, falseOnes)
	}
}
