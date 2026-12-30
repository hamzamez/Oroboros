package gen

import (
	"crypto/sha256"
	"fmt"
	"github.com/hamzamez/oroboros/planted"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/presburger"
)

const sumSpec = "fn sum(t ∈ Array(Int), n ∈ Nat) (Int) { if n == 0 { 0 } else { sum(t, n - 1) + t[n - 1] } }\n"
const powSpecs = "fn pow(x ∈ Int, n ∈ Nat) (Int) { if n == 0 { 1 } else { pow(x, n - 1) * x } }\n" +
	"fn poly(t ∈ Array(Int), x ∈ Int, n ∈ Nat) (Int) { if n == 0 { 0 } else { poly(t, x, n - 1) + t[n - 1] * pow(x, n - 1) } }\n"

type logicCase struct{ what, src, want string }

func logicGen(t *testing.T, src string) error {
	_, err := surfaceGen(t, "go", map[string]string{"p.oro": src + "\n"})
	if d := os.Getenv("ORO_HARVEST"); d != "" && err == nil { // the proven ones, for ir/testdata/claims.txt (changed_test.go)
		h := sha256.Sum256([]byte(src))
		_ = os.WriteFile(filepath.Join(d, fmt.Sprintf("%x.oro", h[:8])), []byte(src+"\n"), 0o644)
	}
	return err
}

func logicAsk(t *testing.T, cases []logicCase) {
	t.Helper()
	for _, c := range cases {
		switch err := logicGen(t, c.src); {
		case c.want == "" && err != nil:
			t.Errorf("%s: %v", c.what, err)
		case c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)):
			t.Errorf("%s: want %q, got %v", c.what, c.want, err)
		}
	}
}

func logicPlanted(t *testing.T, p *bool, what, src, want string) {
	t.Helper()
	if !planted.DueAt(t, 1) { // the faults are the daily run's, but in the file that calls this edited
		return
	}
	*p = true
	defer func() { *p = false }()
	if err := logicGen(t, src); want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
		t.Errorf("%s: want %q, got %v", what, want, err)
	}
}

// logicPlantedTwo is logicPlanted of two faults at once, for what two rules each refuse.
func logicPlantedTwo(t *testing.T, p, q *bool, what, src, want string) {
	t.Helper()
	if !planted.DueAt(t, 1) {
		return
	}
	*p, *q = true, true
	defer func() { *p, *q = false, false }()
	if err := logicGen(t, src); want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
		t.Errorf("%s: want %q, got %v", what, want, err)
	}
}

// A LEMMA IS AN INDUCTION (ADR 0230; eval/lemma.go): proven once at unknowns, its conclusion owed at the end of each case, and used at a smaller argument
// inside its own proof. Each way to prove a false one is asked.
func TestALemmaIsAnInduction(t *testing.T) {
	planted.Beside(t)
	const g = "export fn g(n ∈ 0..9) (Int) { n }"
	b := func(ensure, steps string) string {
		return sumSpec + "fn b(t ∈ Array(0..100), n ∈ Nat) () where n <= len(t) ensure " + ensure + " { " + steps + " }\n"
	}
	const le, step = "sum(t, n) <= 100 * n", "if n > 0 { assert b(t, n - 1) }"
	const isFalse = "fn f(n ∈ Nat) () ensure n < 0 { assert f(n - 1) }\n"
	logicAsk(t, []logicCase{
		{"a bound", b(le, step) + g, ""},
		{"a bound too tight", b("sum(t, n) <= 99 * n", step) + g, "b, line 2: the body does not establish its `ensure`, sum(t, n) <= 99 * n"},
		{"no step", b(le, "") + g, "does not establish its `ensure`"},
		{"itself at itself", b(le, "if n > 0 { assert b(t, n) }") + g, "no parameter of it falls at every mention"},
		{"itself at a larger", b(le, "if n > 0 { assert b(t, n + 1) }") + g, "b uses itself where n does not fall: n + 1 < n is false"},
		{"itself at a larger, its parameter named nowhere else", "fn odds(n ∈ Nat) (Int) { if n == 0 { 0 } else { odds(n - 1) + 2 * n - 1 } }\nfn b(n ∈ Nat) () ensure odds(n) == n * n { assert b(n + 1) }\n" + g, "b uses itself where n does not fall: n + 1 < n is false"}, // PlantLemmaUnnamed
		{"itself below its set", b(le, "assert b(t, n - 1)") + g, "b's parameter n is in"},
		{"a definition of doubles nothing calls, its parameters named nowhere else", "use num\nfn half(w ∈ F64, h ∈ F64) (num.F32) { round(num.F32, w * h) }\n" + g, "round(float(2, 24, -126, 127), w * h)"}, // PlantLemmaUnnamed
		{"a premise owed", b(le, step) + "export fn h(t ∈ Array(0..100), n ∈ 0..9) (Int) { assert b(t, n); n }", "b requires n <= len(t), which does not follow"},
		{"a set owed", b(le, step) + "export fn h(t ∈ Array(0..200)) (Int) { assert b(t, 0); 1 }", "b's parameter t is in Array(0..100)"},
		{"a false one unused", isFalse + g, "f's parameter n is in"},
		{"two by each other", "fn a(n ∈ Nat) () ensure n < 0 { assert c(n) }\nfn c(n ∈ Nat) () ensure n < 0 { assert a(n) }\n" + g, "a, c are mutually recursive"},
		{"one by another", "fn a(n ∈ Nat) () ensure n >= 0 { }\nfn c(n ∈ Nat) () ensure n + 1 > 0 { assert a(n) }\n" + g, ""},
		{"a choice before the end", "fn a(n ∈ Nat) () ensure n >= 0 { if n > 0 { assert n > 0 }; assert n >= 0 }\n" + g, "a choice in a proof is its last step"},
		{"two cases", "fn a(n ∈ 0..99) () ensure n / 2 * 2 == n || n / 2 * 2 == n - 1 { if n % 2 == 0 { assert n / 2 * 2 == n } else { assert n / 2 * 2 == n - 1 } }\n" + g, ""},
		{"of no set, a function no call of which is", "fn a(n) () ensure n >= 0 { }\n" + g, ""},
		{"of no set, called where it is false", "fn a(n) () ensure n >= 0 { }\nexport fn h(n ∈ -9..9) (Int) { a(n); n }", "does not establish its `ensure`"},
		{"as a value", "fn a(n ∈ Nat) () ensure n >= 0 { }\nexport fn h(n ∈ 0..9) (Int) { 1 + a(n) }", "() is a tuple, but Int is required here"},
		{"as an entry point, a function that does nothing", "export fn a(n ∈ 0..9) () ensure n >= 0 { }\n" + g, ""},
		{"as an entry point, false", "export fn a(n ∈ 0..9) () ensure n >= 1 { }\n" + g, "does not establish its `ensure`"},
		{"the sum of 1..n", "fn tri(n ∈ Nat) (Int) { if n == 0 { 0 } else { tri(n - 1) + n } }\nfn gauss(n ∈ Nat) () ensure 2 * tri(n) == n * (n + 1) { if n > 0 { assert gauss(n - 1) } }\n" + g, ""},
		{"a wrong one", "fn tri(n ∈ Nat) (Int) { if n == 0 { 0 } else { tri(n - 1) + n } }\nfn gauss(n ∈ Nat) () ensure 2 * tri(n) == n * (n + 2) { if n > 0 { assert gauss(n - 1) } }\n" + g, "does not establish its `ensure`"},
		{"the sum of squares", "fn sq(n ∈ Nat) (Int) { if n == 0 { 0 } else { sq(n - 1) + n * n } }\nfn pyramid(n ∈ Nat) () ensure 6 * sq(n) == n * (n + 1) * (2 * n + 1) { if n > 0 { assert pyramid(n - 1) } }\n" + g, ""},
		{"the law of powers", powSpecs + "fn law(x ∈ Int, a ∈ Nat, b ∈ Nat) () ensure pow(x, a + b) == pow(x, a) * pow(x, b) { if b > 0 { assert law(x, a, b - 1) } }\n" + g, ""},
		{"a false one of powers", powSpecs + "fn law(x ∈ Int, a ∈ Nat, b ∈ Nat) () ensure pow(x, a + b) == pow(x, a) + pow(x, b) { if b > 0 { assert law(x, a, b - 1) } }\n" + g, "does not establish its `ensure`"},
	})
	// what keeps a false theorem out: with a mention's argument unowed, `n < 0` of every n proves itself, and reads past a table
	const used = "fn f(n ∈ Int) () ensure n < 0 { assert f(n) }\nexport fn h(t ∈ Array(0..9), n ∈ 0..9) (Int) where len(t) == 3 { assert f(n); t[n] }"
	logicAsk(t, []logicCase{{"a false theorem by itself", used, "no parameter of it falls at every mention"}})
	logicPlanted(t, &eval.PlantInductionUngrounded, "with no descent owed, a false theorem is proven", strings.Replace(used, "n ∈ Int) ensure", "n ∈ 0..9) ensure", 1), "no parameter of it falls")
	logicPlanted(t, &eval.PlantInductionUngrounded, "with no descent owed, a false bound is proven", b("sum(t, n) <= 99 * n", "if n > 0 { assert b(t, n + 0) }")+g, "")
	logicPlanted(t, &eval.PlantLemmaUnnamed, "with its parameters unnamed, a refused step says …", "fn odds(n ∈ Nat) (Int) { if n == 0 { 0 } else { odds(n - 1) + 2 * n - 1 } }\nfn b(n ∈ Nat) () ensure odds(n) == n * n { assert b(n + 1) }\n"+g, "`…` + 1 < `…` is false")
}

// A SPEC IS A SYMBOL WITH ITS EQUATION (ir/spec.go), a function because every application inside it is at a smaller argument.
func TestASpecIsItsEquation(t *testing.T) {
	planted.Beside(t)
	const g = "export fn g(n ∈ 0..9) (Int) { n }"
	const tri = "fn tri(n ∈ Nat) (Int) { if n == 0 { 0 } else { tri(n - 1) + n } }\n"
	logicAsk(t, []logicCase{
		{"unfolded twice", tri + "export fn h() (Int) { assert tri(1) == 1; 1 }", ""},
		{"a constant's chain", tri + "export fn h() (Int) { assert tri(9) == 45; 1 }", ""},
		{"a constant's chain, wrong", tri + "export fn h() (Int) { assert tri(9) == 44; 1 }", "is false"},
		{"past what is followed", tri + "export fn h() (Int) { assert tri(99) == 4950; 1 }", "does not follow"},
		{"a false value", tri + "export fn h() (Int) { assert tri(1) == 2; 1 }", "`assert`"},
		{"equal arguments", tri + "export fn h(a ∈ 0..9, b ∈ 0..9) (Int) where a == b { assert tri(a) == tri(b); 1 }", ""},
		{"of one table", sumSpec + "export fn h(t ∈ Array(0..9), i ∈ 0..9) (Int) where i == len(t) { assert sum(t, i) == sum(t, len(t)); 1 }", ""},
		{"of two tables", sumSpec + "export fn h(t ∈ Array(0..9), u ∈ Array(0..9)) (Int) where len(t) == 3 && len(u) == 3 { assert sum(t, 3) == sum(u, 3); 1 }", "does not follow"},
		{"of itself at itself", "fn bad(n ∈ Nat) (Int) { bad(n) + 1 }\n" + g, "no parameter of it falls"},
		{"of itself at a larger", "fn bad(n ∈ Nat) (Int) { bad(n + 1) + 1 }\n" + g, "(n + 1) < n is false, so its equation defines nothing"},
		{"of itself past its least", "fn bad(n ∈ Nat) (Int) { bad(n - 1) + 1 }\n" + g, "may define nothing"},
		{"run", tri + "export fn h(n ∈ 0..9) (Int) { tri(n) }", "tri calls itself, so it is a function of the logic: it is never run"},
		{"of no set", "fn s(n ∈ Nat) { if n == 0 { 0 } else { s(n - 1) } }\n" + g, "recursive"},
		{"of a premise", "fn s(n ∈ Nat) (Int) where n > 0 { if n == 1 { 1 } else { s(n - 1) } }\n" + g, "it takes no `where` or `ensure`"},
		{"of a promise", "fn s(n ∈ Nat) (r ∈ Int) ensure r >= 0 { if n == 0 { 0 } else { s(n - 1) } }\n" + g, "it takes no `where` or `ensure`"},
		{"as an entry point", "export fn s(n ∈ 0..9) (Int) { if n == 0 { 0 } else { s(n - 1) } }\n", "recursive"},
		{"in a set smaller than ℤ", "fn s(n ∈ Nat) (Nat) { if n == 0 { 0 } else { s(n - 1) } }\n" + g, ""},
		{"in the texts", "fn s(n ∈ Nat) (String) { if n == 0 { \"\" } else { s(n - 1) } }\n" + g, ""},
		{"in a set of tables", "fn s(n ∈ Nat) (Array(Int)) { if n == 0 { array { 1 } } else { s(n - 1) } }\n" + g, "such a function's values are integers, truths or texts"},
	})
	logicPlanted(t, &ir.PlantSpecNoEquation, "with no equation", tri+"export fn h() (Int) { assert tri(1) == 1; 1 }", "does not follow")
	logicPlanted(t, &ir.PlantSpecWrongArgument, "with the equation at its own argument", "fn c(n ∈ Nat) (Int) { if n == 0 { 0 } else { c(n - 1) } }\nexport fn h() (Int) { assert c(1) == 0; 1 }", "does not follow")
	logicPlanted(t, &ir.PlantSpecTableIncongruent, "with a table's spec out of congruence", sumSpec+"export fn h(t ∈ Array(0..9), i ∈ 0..9) (Int) where i == len(t) { assert sum(t, i) == sum(t, len(t)); 1 }", "does not follow")
}

// A LOOP COMPUTES ITS SPEC: its invariant says how much of the function is done, and its step is the function's equation.
func TestALoopComputesItsSpec(t *testing.T) {
	planted.Beside(t)
	total := func(step string) string {
		return sumSpec + "fn total(t ∈ Array(0..100)) (r ∈ Int) where len(t) <= 1000 ensure r == sum(t, len(t)) {\n" +
			"    loop i = 0, s = 0 invariant i <= len(t) && s == sum(t, i) { i >= len(t) -> s; else -> again(i + 1, " + step + ") }\n}\n" +
			"export fn f(t ∈ Array(0..100)) (Int) where len(t) <= 1000 { total(t) }"
	}
	horner := func(step string) string {
		return powSpecs + "fn horner(t ∈ Array(-9..9), x ∈ -3..3) (r ∈ Int) where len(t) <= 8 ensure r == poly(t, x, len(t)) {\n" +
			"    loop i = len(t), r = 0 invariant 0 <= i && i <= len(t) && r * pow(x, i) + poly(t, x, i) == poly(t, x, len(t)) { i <= 0 -> r; else -> again(i - 1, " + step + ") }\n}\n" +
			"export fn f(t ∈ Array(-9..9), x ∈ -3..3) (Int) where len(t) <= 8 { horner(t, x) }"
	}
	own := "fn h(t ∈ Array(Int), x ∈ Int, n ∈ Nat) (Int) { if n == 0 { 0 } else { h(t, x, n - 1) * x + t[n - 1] } }\n" +
		"export fn f(t ∈ Array(-9..9), x ∈ -3..3) (r ∈ Int) where len(t) <= 8 ensure r == h(t, x, len(t)) {\n" +
		"    loop i = 0, r = 0 invariant i <= len(t) && r == h(t, x, i) { i >= len(t) -> r; else -> again(i + 1, r * x + t[i]) }\n}"
	fib := func(next string) string {
		return "fn fib(n ∈ Nat) (Int) { if n < 2 { n } else { fib(n - 1) + fib(n - 2) } }\n" +
			"export fn f(n ∈ 0..80) (r ∈ Int) ensure r == fib(n) { loop i = 0, a = 0, b = 1 invariant i <= n && a == fib(i) && b == fib(i + 1) { i >= n -> a; else -> again(i + 1, b, " + next + ") } }"
	}
	const kept = "a loop's invariant does not hold at every iteration"
	logicAsk(t, []logicCase{
		{"a sum", total("s + t[i]"), ""},
		{"a sum of the first", total("s + t[0]"), kept},
		{"a sum and one", total("s + t[i] + 1"), kept},
		{"Horner's rule and the powers", horner("r * x + t[i - 1]"), ""},
		{"Horner's and one", horner("r * x + t[i - 1] + 1"), kept},
		{"Horner's without its factor", horner("r + t[i - 1]"), kept},
		{"Horner's own recursion", own, ""},
		{"Fibonacci's", fib("a + b"), ""},
		{"not Fibonacci's", fib("a + b + 1"), kept},
	})
	logicPlanted(t, &ir.PlantEquationUnmultiplied, "with no equation multiplied", powSpecs+"fn law(x ∈ Int, a ∈ Nat, b ∈ Nat) () ensure pow(x, a + b) == pow(x, a) * pow(x, b) "+
		"{ if b > 0 { assert law(x, a, b - 1) } }\nexport fn g(n ∈ 0..9) (Int) { n }", "does not establish its `ensure`")
	const swapped = "export fn f(a ∈ 0..99, x ∈ 0..99, b ∈ 0..99) (Int) where a == b { assert a * x == x * b; 1 }"
	logicAsk(t, []logicCase{{"a product's factors by the one they share", swapped, ""}})
	if !planted.Due(t) {
		return
	}
	ir.PlantProductsApart, ir.PlantNameInAProduct = true, true // a ≤ b and b ≤ a say it as well (grows), and a == b times x (multiplied)
	defer func() { ir.PlantProductsApart, ir.PlantNameInAProduct = false, false }()
	logicPlanted(t, &ir.PlantProductSided, "with products compared side by side", swapped, "does not follow")
}

// A POLYNOMIAL IDENTITY IS DECIDED (ir/prove.go, expanded): a product of sums is the sum of its monomials, each in one order.
func TestAPolynomialIdentityIsDecided(t *testing.T) {
	of := func(claim string) string {
		return "export fn f(a ∈ -99..99, b ∈ -99..99) (Int) { assert " + claim + "; 1 }"
	}
	logicAsk(t, []logicCase{
		{"a square of a sum", of("(a + b) * (a + b) == a * a + 2 * a * b + b * b"), ""},
		{"a wrong one", of("(a + b) * (a + b) == a * a + a * b + b * b"), "`assert`"},
		{"a difference of squares", of("(a + b) * (a - b) == a * a - b * b"), ""},
		{"a cube", of("(a + b) * (a + b) * (a + b) == a * a * a + 3 * a * a * b + 3 * a * b * b + b * b * b"), ""},
		{"a wrong cube", of("(a + b) * (a + b) * (a + b) == a * a * a + 3 * a * a * b + 2 * a * b * b + b * b * b"), "`assert`"},
		{"factors in another order", of("a * b * a == b * a * a"), ""},
	})
	wrong := of("(a + b) * (a + b) * (a + b) == a * a * a + 3 * a * a * b + 2 * a * b * b + b * b * b")
	// AND A MODEL ENDS THE ROUND (quicksat-2026-12-15): the quick decision's model of every hypothesis is one of each subset the Omega test is asked after it, so a false claim's rounds ask it nothing
	asked := func(p *bool) (int, int) {
		if p != nil {
			*p = true
			defer func() { *p = false }()
		}
		from, models := presburger.ExactN.Get(), ir.ModelsBelieved.Get()
		if err := logicGen(t, wrong); err == nil || !strings.Contains(err.Error(), "`assert`") {
			t.Fatalf("the wrong cube: %v", err)
		}
		return presburger.ExactN.Get() - from, ir.ModelsBelieved.Get() - models
	}
	exact, models := asked(nil)
	if models == 0 {
		t.Error("the wrong cube's refusal: no model ended a round")
	}
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &ir.PlantProductUnexpanded, "with products opaque", of("(a + b) * (a - b) == a * a - b * b"), "does not follow")
	// AND A PRODUCT'S ENVELOPE IS NO CASE OF THE SEARCH (polybox-2026-12-15): each corner's premise is the box of what its factors are of, a literal of the question each, closed by the unit rule. On its factors' ends, a ≥ A of a sum, no literal decided
	// it, and every corner was three cases in each of which the Omega test eliminated again: the wrong cube's refusal made 23 times the rows, and took 25 minutes while the test of exactness was quadratic in them
	rows := func(p *bool) int64 {
		if p != nil {
			*p = true
			defer func() { *p = false }()
		}
		from := presburger.Rows.Load()
		if err := logicGen(t, wrong); err == nil || !strings.Contains(err.Error(), "`assert`") {
			t.Fatalf("the wrong cube: %v", err)
		}
		return presburger.Rows.Load() - from
	}
	if boxed, ends := rows(nil), rows(&ir.PlantEnvelopeOnItsEnds); 4*boxed > ends {
		t.Errorf("the wrong cube's refusal made %d rows, and %d with each corner on its factors' ends: want a quarter at most", boxed, ends)
	}
	unbelieved, _ := asked(&ir.PlantModelUnbelieved)
	if exact >= unbelieved {
		t.Errorf("the wrong cube's refusal: the Omega test asked %d times, and %d with no model believed", exact, unbelieved)
	}
}

// WHAT IS BELIEVED AND NEVER RUN ENDS, AND DOES NOTHING (ADR 0230; ir/prove.go's endsUnrun): after a loop with no end everything is proven, and after a call that stopped the
// program what stopped it is not so. A program that runs either is not past it; a lemma is never run, and gave its conclusion: t[n + 50] of a table of 10 compiled.
func TestALemmaEndsAndDoesNothing(t *testing.T) {
	planted.Beside(t)
	const loop = "loop i = 0, h = 0 invariant i == 2 * h && 0 <= h && h <= 50 { i % 2 == 1 -> i; h >= 50 -> again(0, 0); else -> again(i + 2, h + 1) }"
	const bad = "fn bad(n ∈ Int) (r ∈ Int) ensure r <= 100 && n < r - 1000 { " + loop + " }\n"
	const need = "fn need(n ∈ Int) (r ∈ Int) ensure r >= 5 { if n < 5 { abandon(\"never\") } else { n } }\n"
	use := func(i string) string {
		return "\nexport fn f(t ∈ Array(0..9), n ∈ 0..9) (Int) where len(t) == 10 { assert no(n); t[" + i + "] }"
	}
	own := "fn no(n ∈ Int) () ensure n < 0 { x = " + loop + "; assert x <= 100 && n < x - 1000 }" + use("n + 50")
	called := bad + "fn no(n ∈ Int) () ensure n < 0 { x = bad(n); assert x <= 100 && n < x - 1000 }" + use("n + 50")
	stops := need + "fn no(n ∈ Int) () ensure n >= 5 { x = need(n); assert x >= 5 && x == n }" + use("14 - n")
	logicAsk(t, []logicCase{
		{"its own loop", own, "a loop in a proof is not proven to end"},
		{"a called function's", called, "a loop in a proof is not proven to end"},
		{"a call that stops, which is no proof and runs", stops, "abandon has an effect, and a claim has none"},
		{"run where it is called", strings.Replace(stops, "assert no(n)", "no(n)", 1), ""},
		{"a loop that ends", "fn up(n ∈ 0..9) () ensure n <= 9 { x = loop i = 0 invariant i <= n { i >= n -> i; else -> again(i + 1) }; assert x == n }\n" +
			"export fn f(n ∈ 0..9) (Int) { assert up(n); n }", ""},
		{"the stop in a program, run", need + "export fn f(t ∈ Array(0..9), n ∈ 0..9) (Int) where len(t) == 10 { x = need(n); assert x == n; t[14 - n] }", ""},
	})
	logicPlanted(t, &ir.PlantEndlessInLemma, "with a lemma's loop believed to end", own, "")
	logicPlanted(t, &ir.PlantEndlessInLemma, "with a called function's believed to", called, "")
	if !planted.Due(t) {
		return
	}
	// a theorem whose steps have an effect taken for a proof is heard by the prover twice more: it does something, and what stops may not come back (ADR 0269)
	core.PlantEffectInAProof = true
	defer func() { core.PlantEffectInAProof = false }()
	logicAsk(t, []logicCase{{"with an effect in a proof", stops, "which has an effect, and a proof is never run"}})
	logicPlanted(t, &ir.PlantStopInLemma, "with a lemma's stop believed passed", stops, "not proven to end")
	logicPlantedTwo(t, &ir.PlantStopInLemma, &ir.PlantEndlessInLemma, "with a lemma's stop believed passed, and its call's end", stops, "")
}

// logicFault runs a check with a fault on, where faults are due.
func logicFault(t *testing.T, p *bool, check func()) {
	t.Helper()
	if !planted.DueAt(t, 1) {
		return
	}
	*p = true
	defer func() { *p = false }()
	check()
}
