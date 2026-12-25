package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

const monoidSet = `use io
set Monoid(S) = set { m ∈ record { unit ∈ S, op ∈ fn(a ∈ S, b ∈ S) (S) pure } :
    (∀ a ∈ S : m.op(m.unit, a) == a && m.op(a, m.unit) == a) &&
    (∀ a ∈ S : ∀ b ∈ S : ∀ c ∈ S : m.op(m.op(a, b), c) == m.op(a, m.op(b, c))) }
set Semiring(S) = set { r ∈ record { plus ∈ Monoid(S), times ∈ Monoid(S) } :
    ∀ a ∈ S : ∀ b ∈ S : ∀ c ∈ S : r.times.op(a, r.plus.op(b, c)) == r.plus.op(r.times.op(a, b), r.times.op(a, c)) }
set Codec(A, B) = set { c ∈ record { to ∈ fn(a ∈ A) (B) pure, from ∈ fn(b ∈ B) (A) pure } : ∀ a ∈ A : c.from(c.to(a)) == a }
sums = record { unit : 0, op : fn(a, b) { a + b } }
products = record { op : fn(a, b) { a * b }, unit : 1 }
fn combine(t ∈ Array(Int), m ∈ Monoid(Int)) (Int) { loop i = 0, acc = m.unit { i == len(t) -> acc; else -> again(i + 1, m.op(acc, t[i])) } }
fn twice(t ∈ Array(Int), m ∈ Monoid(Int)) (Int) { m.op(combine(t, m), combine(t, m)) }
fn regroup(x ∈ Int, y ∈ Int, z ∈ Int, m ∈ Monoid(Int)) (r ∈ Int) ensure r == m.op(x, m.op(y, z)) { m.op(m.op(x, y), z) }
fn dot(r ∈ Semiring(Int), a ∈ Array(Int), b ∈ Array(Int)) (Int) where len(a) == len(b) {
    loop i = 0, acc = r.plus.unit { i == len(a) -> acc; else -> again(i + 1, r.plus.op(acc, r.times.op(a[i], b[i]))) }
}
fn there(c ∈ Codec(0..255, 0..255), x ∈ 0..255) (r ∈ 0..255) ensure r == x { c.from(c.to(x)) }
fn raise(m ∈ Monoid(0..100), b ∈ Array(0..100) inout, x ∈ 0..100, n ∈ 0..100 inout) () {
    loop i = 0 { i >= len(b) -> (); else -> { b[i] := m.op(x, b[i]); n := m.op(n, b[i]); again(i + 1) } }
}
fn pick(m ∈ Monoid(Int)) (Int) { m = record { unit : 5, op : m.op }; loop m = m, i = 0 { i == 3 -> m.op(m.unit, 1); else -> again(m, i + 1) } }
`

// gone is a program built and run on Go, or why it is refused.
func gone(t *testing.T, src string) (string, error) { t.Helper(); return runOnMayFail(t, src, "go") }

// A MONOID IS A SET (packs.go, ADR 0298): a record of functions with its laws is a definition's parameter, each law owed where a model is given and known in the definition. The record is taken apart in the header and at
// each call, whatever the order its labels are written in, whatever it is called there, nested or handed on, before a place that is lent or after it.
func TestAMonoidIsASet(t *testing.T) {
	const main = `export fn main() () {
    top = record { op : fn(a, b) { if a >= b { a } else { b } }, unit : 0 }
    var b := array { 0 : _ ∈ 0..2 }
    var n := 4
    raise(top, b, 9, n)
    ignore(io.print_int(twice(array { 3, 4, 5 }, sums)))
    ignore(io.print_int(combine(array { 3, 4, 5 }, products)))
    ignore(io.print_int(regroup(1, 2, 3, sums)))
    ignore(io.print_int(dot(record { plus : sums, times : products }, array { 1, 2, 3 }, array { 4, 5, 6 })))
    ignore(io.print_int(there(record { to : fn(x) { 255 - x }, from : fn(y) { 255 - y } }, 41)))
    ignore(io.print_int(b[0] + b[2] + n))
    ignore(io.print_int(pick(sums)))
}
`
	const want = "24 60 6 32 41 27 6"
	for _, target := range []string{"go", "browser", "windows"} {
		if got, err := runOnMayFail(t, monoidSet+main, target); err != nil || got != want {
			t.Errorf("%s: %q, %v, want %s", target, got, err, want)
		}
	}
	refused := func(call, why string) {
		t.Helper()
		_, err := gone(t, monoidSet+"export fn main() () { ignore(io.print_int("+call+")) }\n")
		if err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%s: %v, want %s", call, err, why)
		}
	}
	minus := "combine(array { 3, 4 }, record { unit : 0, op : fn(a, b) { a - b } })"
	refused(minus, "combine requires ∀ a ∈ ")
	refused("combine(array { 3, 4 }, record { unit : 2, op : fn(a, b) { a * b } })", "m.op(m.unit, a) == a && m.op(a, m.unit) == a, which does not hold")
	refused("combine(array { 3, 4 }, record { unit : 2 })", "combine's parameter m has a part op, and the record given has none")
	refused("combine(array { 3, 4 }, 7)", "combine's parameter m is a record of functions, `record { op : …, unit : … }`, and is given Int")
	refused("combine(array { 3, 4 })", "a function of 2 argument(s) is given 1")
	refused("there(record { to : fn(x) { x / 2 }, from : fn(y) { y } }, 4)", "there requires c.from(c.to(1)) == 1, which is false")
	refused("there(record { to : fn(x) { x + 1 }, from : fn(y) { if y > 0 { y - 1 } else { 0 } } }, 4)", "there requires c.to(255) <= 255, which is false")
	refused("there(record { to : fn(x) { ignore(io.print_int(x)); x }, from : fn(y) { y } }, 4)", "at its pure arrow c.to, runs an effect")
	refused("dot(record { plus : products, times : sums }, array { 1 }, array { 2 })", "dot requires ")
	if !planted.Due(t) {
		return
	}
	core.PlantTheoryLawsDropped = true
	defer func() { core.PlantTheoryLawsDropped = false }()
	if _, err := gone(t, monoidSet+"export fn main() () { ignore(io.print_int("+minus+")) }\n"); err != nil && strings.Contains(err.Error(), "combine requires") {
		t.Errorf("PlantTheoryLawsDropped: the law is still owed: %v", err)
	}
}

// A RECORD OF FUNCTIONS IS A PARAMETER'S SET ALONE, and a refusal says so where it is written elsewhere.
func TestARecordOfFunctionsIsAParameters(t *testing.T) {
	srcs := []string{
		"fn f(x ∈ Int) (Monoid(Int)) { sums }\nexport fn main() () { ignore(io.print_int(f(1).unit)) }\n",
		"fn f(t ∈ Array(Monoid(Int))) (Int) { t[0].unit }\nexport fn main() () { ignore(io.print_int(f(array { sums }))) }\n",
		"fn f(m ∈ Monoid(Int) inout) () { m := sums }\nexport fn main() () { var m := sums; f(m); ignore(io.print_int(m.unit)) }\n",
	}
	const why = "a record of functions is the set of a definition's parameter alone"
	for _, src := range srcs {
		if _, err := runOnMayFail(t, monoidSet+src, "go"); err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%s: %v", src, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	core.PlantTheoryPlaceUnsaid = true
	defer func() { core.PlantTheoryPlaceUnsaid = false }()
	if _, err := gone(t, monoidSet+srcs[1]); err != nil && strings.Contains(err.Error(), why) {
		t.Errorf("PlantTheoryPlaceUnsaid: still said: %v", err)
	}
}

// A LAW OVER A RANGE IS ITS CASES (ir/finite.go): a product modulo 101 is associative on 0..100, 1,030,301 cases that no procedure of the prover's says, run compiled.
func TestALawOverARangeIsItsCases(t *testing.T) {
	law := func(op string) error {
		_, err := gone(t, monoidSet+"fn three(m ∈ Monoid(0..100), x ∈ 0..100) (0..100) { m.op(x, m.op(x, x)) }\n"+
			"export fn main() () { ignore(io.print_int(three(record { unit : 1, op : fn(a, b) { "+op+" } }, 7))) }\n")
		return err
	}
	if err := law("(a * b) mod 101"); err != nil {
		t.Errorf("(a * b) mod 101: %v", err)
	}
	if err := law("if a == 1 { b } else if b == 1 { a } else { (a * b + 1) mod 101 }"); err == nil || !strings.Contains(err.Error(), "three requires m.op(m.op(") {
		t.Errorf("a product and one more: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantLawUncounted = true
	defer func() { eval.PlantLawUncounted = false }()
	if err := law("(a * b) mod 101"); err == nil {
		t.Error("PlantLawUncounted: the prover's own procedures prove it")
	}
}

// A TABLE KEEPS A FUNCTION'S ANSWERS: op ∈ fn(…) (0..100) answers in 0..100, a fact of each application where the definition is proven, whose arguments are owed the arrow's sets at each call.
func TestATableKeepsAFunctionsAnswers(t *testing.T) {
	gen := func(at, given string) error {
		_, err := gone(t, `use io
fn fill(b ∈ Array(0..100) inout, op ∈ fn(a ∈ 0..100, b ∈ 0..100) (0..100) pure, x ∈ 0..500) () { loop i = 0 { i >= len(b) -> (); else -> { b[i] := op(0, `+at+`); again(i + 1) } } }
export fn main() () {
    var b := array { 0 : _ ∈ 0..2 }
    fill(b, fn(a, b) { if a >= b { a } else { b } }, `+given+`)
    ignore(io.print_int(b[0]))
}
`)
		return err
	}
	if err := gen("x / 5", "7"); err != nil {
		t.Error(err)
	}
	if err := gen("x", "107"); err == nil || !strings.Contains(err.Error(), "is declared in 0..100") {
		t.Errorf("an argument past the arrow's set: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantArrowAnswerUnknown = true
	defer func() { eval.PlantArrowAnswerUnknown = false }()
	if err := gen("x / 5", "7"); err == nil || !strings.Contains(err.Error(), "its elements are") {
		t.Errorf("PlantArrowAnswerUnknown: %v", err)
	}
}
