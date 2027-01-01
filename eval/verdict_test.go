package eval_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

func refused(err error, why string) bool { return err != nil && strings.Contains(err.Error(), why) }

// A VERDICT IS KEPT (verdicts-2027-01-01): that a definition's header is proven of its body is read by a later compile, and by no compile of another text: its own edited, or what it calls edited, is proven again. What its body asserts is no part of it, and is
// refused in the second compile as in the first. PLANTED: none kept; one kept by the name alone; one read and the ledger not told.
func TestAVerdictIsKept(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	p := filepath.Join(t.TempDir(), "p.oro")
	compile := func(src string) (read int, err error) {
		t.Helper()
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		was := eval.VerdictsRead.Get()
		_, err = compileWith("go", p, "", "a", false, nil)
		return eval.VerdictsRead.Get() - was, err
	}
	fresh := func() { t.Setenv("ORO_CACHE_DIR", t.TempDir()) }

	src := func(step, more string) string {
		return `use io
use os
fn step(x ∈ Int) { ` + step + ` }
fn f(x ∈ 0..9, k ∈ 0..3) (r ∈ 0..10) ensure r >= x { if k == 2 { ` + more + `9 } else { step(x) } }
export fn main() { n = len(os.Args()) % 4; io.print_int(f(n, n)) }
`
	}
	const good, past = "x + 1", "x + 2"

	fresh()
	if n, err := compile(src(good, "")); err != nil || n != 0 {
		t.Errorf("the first compile read %d verdicts: %v", n, err)
	}
	if n, err := compile(src(good, "")); err != nil || n == 0 {
		t.Errorf("the second compile read %d verdicts: %v", n, err)
	}
	if _, err := compile(src(past, "")); !refused(err, "does not establish") {
		t.Errorf("what f calls was edited, and f's claim is false: %v", err)
	}
	for _, at := range []string{"first", "second"} {
		if _, err := compile(src(good, "assert x <= 1; ")); !refused(err, "assert") {
			t.Errorf("the %s compile of a body whose assertion is false: %v", at, err)
		}
	}

	fresh()
	eval.PlantVerdictForgotten = true
	compile(src(good, ""))
	if n, _ := compile(src(good, "")); n != 0 {
		t.Errorf("PlantVerdictForgotten: %d are read", n)
	}
	eval.PlantVerdictForgotten = false

	// a large program is compiled two ways on Windows, and what the first proves the second reads, in the one compile
	twoWays := func() int {
		defer func(was int) { eval.CloseFrom = was }(eval.CloseFrom)
		eval.CloseFrom = 2
		fresh()
		was := eval.VerdictsRead.Get()
		if _, err := compileWith("windows", p, "", "a", false, nil); err != nil {
			t.Error(err)
		}
		return eval.VerdictsRead.Get() - was
	}
	compile(src(good, ""))
	both := twoWays()
	eval.PlantVerdictByWay = true
	each := twoWays()
	if eval.PlantVerdictByWay = false; both <= each {
		t.Errorf("one compile of two ways reads %d verdicts, and %d where each way has its own", both, each)
	}

	fresh()
	eval.PlantVerdictKeyedByName = true
	compile(src(good, ""))
	if _, err := compile(src(past, "")); refused(err, "does not establish") {
		t.Errorf("PlantVerdictKeyedByName: the claim is proven again, and refused: %v", err)
	}
	eval.PlantVerdictKeyedByName = false

	fresh()
	eval.ToldUnderPlants = true
	eval.PlantVerdictUntold = true
	defer func() { eval.PlantVerdictUntold, eval.ToldUnderPlants = false, false }()
	compile(src(good, "")) // kept under the fault, whose compiler is another
	if _, err := compile(src(good, "")); !refused(err, "asked of nobody") {
		t.Errorf("PlantVerdictUntold: %v", err)
	}
}

// A DEFINITION THAT HANDS ITS TABLE ON IS PROVEN BY ITSELF, whatever its rows are: records of numbers, which lie in one column, and records or Options that hold a variant, a column to the tag and one to each slot. Each was proven again at every call, in
// every program (verdicts-2027-01-01). Seen by the verdicts a second compile reads, which are kept of what is proven by itself alone. And a table of other rows is refused as it was. PLANTED: the one column asked whether it is a table of rows; a row with a
// variant left one column.
func TestATableOfRecordsIsHandedOn(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	p := filepath.Join(t.TempDir(), "p.oro")
	compile := func(src string) (read int, err error) {
		t.Helper()
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		was := eval.VerdictsRead.Get()
		_, err = compileWith("go", p, "", "a", false, nil)
		return eval.VerdictsRead.Get() - was, err
	}
	kept := func(src string) int {
		t.Helper()
		t.Setenv("ORO_CACHE_DIR", t.TempDir())
		if _, err := compile(src); err != nil {
			t.Fatal(err)
		}
		n, err := compile(src)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	// over rows of the set T, made by the rule row, and a number read of one by of: `after` asserts nothing, `second` hands its table to it
	src := func(sets, of, row string) string {
		return `use io
use os
` + sets + `
fn after(t ∈ Array(T), j ∈ Nat) (r ∈ Nat) where j < len(t) ensure j < r && r <= len(t) { a = ` + of + `; if j < a && a <= len(t) { a } else { len(t) } }
fn second(t ∈ Array(T), i ∈ Nat) (r ∈ Nat) ensure r <= len(t) { if i + 1 < len(t) { after(t, i + 1) } else { len(t) } }
export fn main() { n = len(os.Args()) % 9; t = array { ` + row + ` : k ∈ 0..n }; io.print_int(second(t, n)) }
`
	}
	const state = "set S = 'on ∪ 'off(Nat)\n"
	for _, c := range []struct {
		what, src string
		plant     *bool
	}{
		{"records of numbers", src("set T = record { a ∈ Nat, b ∈ Nat }", "t[j].b", "record { a : k, b : k + 1 }"), &eval.PlantRowsAskedAsColumn},
		{"pairs of numbers", src("set T = Nat × Nat", "{ (_, q) = t[j]; q }", "(k, k + 1)"), &eval.PlantRowsAskedAsColumn},
		{"records with a variant", src(state+"set T = record { a ∈ S, b ∈ Nat }", "case t[j].a { 'on -> t[j].b; 'off(m) -> m }", "record { a : if k > 3 { 'on } else { 'off(k) }, b : k + 1 }"), &eval.PlantRowsOfVariantsOneColumn},
		{"Options of a variant", src(state+"set T = Option(S)", "case t[j] { 'none -> 0; 'some(s) -> case s { 'on -> 1; 'off(m) -> m } }", "if k == 2 { 'none } else { 'some(if k > 3 { 'on } else { 'off(k) }) }"), &eval.PlantRowsOfVariantsOneColumn},
	} {
		n := kept(c.src)
		*c.plant = true
		without := kept(c.src)
		*c.plant = false
		if n <= without {
			t.Errorf("%s: %d definitions are proven by themselves, and %d with the fault planted", c.what, n, without)
		}
	}
	t.Setenv("ORO_CACHE_DIR", t.TempDir())
	good := src("set T = record { a ∈ Nat, b ∈ Nat }\nset U = record { c ∈ Nat, d ∈ Nat }\nset V = record { a ∈ Nat, b ∈ Nat, c ∈ Nat }", "t[j].b", "record { a : k, b : k + 1 }")
	for _, of := range []string{"Array(U)", "Array(V)", "Array(Nat)", "Array(Int)", "Array(Nat × Nat)", "Array(String)"} {
		if _, err := compile(strings.Replace(good, "fn second(t ∈ Array(T)", "fn second(t ∈ "+of, 1)); err == nil {
			t.Errorf("a table in %s is handed on as one of records of two other numbers, and it is taken", of)
		}
	}
}
