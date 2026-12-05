package main

import (
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/eval"
	"oroboros/ir"
	"oroboros/ir/js"
)

// eqProgram compares a value of every first-order sort with `==`: strings, a
// tuple and a record, options from a constructor, a map read and a loop, tables
// of integers and of strings, Booleans and maps.
const eqProgram = `use io

fn yes(b ∈ Bool) (String) { if b { "T" } else { "F" } }

// the map {1: 7}
fn seven() {
    var m := map(4)
    m[1] := 7
    m
}

// m(k): a map read's option, 'some(7) at 1, 'none elsewhere. Read outside the
// map buffer's scope: an option read inside it is not taken apart by an
// eliminator, a case included (eq-2026-11-27, found, not fixed)
fn look(k ∈ 0..9) { m = seven(); m[k] }

// the first even element, 'none where there is none: a loop's option
fn first_even(t ∈ Array(0..99)) {
    loop i = 0 {
        i >= len(t) -> 'none
        t[i] % 2 == 0 -> 'some(t[i])
        else -> again(i + 1)
    }
}

// the map {a: 10a, b: 10b}
fn mk(a ∈ 1..3, b ∈ 1..3) {
    var m := map(8)
    m[a] := 10 * a
    m[b] := 10 * b
    m
}

export fn main() {
    s = "abc"
    t = "ab" ++ "c"
    io.print_line(yes(s == t))
    io.print_line(yes(s == "abd"))
    io.print_line(yes((1, s) == (1, t)))
    io.print_line(yes(record { x : 2, y : "u" } == record { x : 2, y : "v" }))
    io.print_line(yes(look(1) == 'some(7)))
    io.print_line(yes(look(2) == 'none))
    io.print_line(yes(look(2) == look(3)))
    io.print_line(yes(look(1) == look(3)))
    io.print_line(yes(first_even(array { 1, 3 }) == look(5)))
    io.print_line(yes(first_even(array { 1, 4 }) == look(1)))
    a = array { 1, 2, 3 }
    io.print_line(yes(a == array { 1, 2, 3 }))
    io.print_line(yes(a == array { 1, 2 }))
    io.print_line(yes(array { "x", "y" } == array { "x", "y" }))
    io.print_line(yes((1 < 2) == (2 < 3)))
    io.print_line(yes(mk(1, 2) == mk(2, 1)))
    io.print_line(yes(mk(1, 2) == mk(1, 3)))
}
`

// The answers, the diagonal's: abc = ab·c; abc ≠ abd; (1, abc) = (1, abc);
// the records differ in y; some(7) = some(7); none = none, a read's and a
// constructor's; two reads' none; some(7) ≠ none; a loop's none and a read's;
// a loop's some(4) ≠ a read's some(7); [1,2,3] = [1,2,3]; their lengths
// differ; [x,y] = [x,y]; true = true; {1:10, 2:20} inserted in either order;
// {1:10, 2:20} ≠ {1:10, 3:30}.
const eqWant = "T F T F T T T F T F T F T T T F"

// EQUALITY IS THE DIAGONAL (ADR 0186), on every target: Δ_S at each sort by its
// construction, the host's equality where its representation is injective, the
// language's term where not. A function's is refused, extensional and
// undecidable, and two sorts' with Δ being on one. THE PLANTED FAULTS: the
// sorts but ℤ refused as before; JavaScript's absent payload left `undefined`,
// so a read 'none differs from a constructed one; the derived terms chosen
// everywhere (still the diagonal: the selection is a measurement's, so it must
// agree); an unselected slot compared, which agrees as the zero section holds.
func TestEqualityIsTheDiagonal(t *testing.T) {
	for _, target := range []string{"go", "js", "java", "windows"} {
		out, err := runOn(t, eqProgram, target)
		if err != nil || out != eqWant {
			t.Errorf("%s: printed %q, %v; want %s", target, out, err, eqWant)
		}
	}
	for _, src := range []struct{ prog, why string }{
		{"export fn same(a ∈ Int) (Bool) { f = fn(x) { x + a }; g = fn(x) { a + x }; f == g }\n", "extensional"},
		{"export fn same(s ∈ String, n ∈ 0..9) (Bool) { s == n }\n", "one sort"},
	} {
		if _, err := runOnMayFail(t, src.prog, "go"); err == nil || !strings.Contains(err.Error(), src.why) {
			t.Errorf("%q: refused %v, want the reason %q", src.prog, err, src.why)
		}
	}
	func() { // the evaluator's: a program with no main refused for that before what it says is decided
		defer newPath()()
		eval.PlantNoEntryFirst = true
		defer func() { eval.PlantNoEntryFirst = false }()
		if _, err := runOnMayFail(t, "export fn same(s ∈ String, n ∈ 0..9) (Bool) { s == n }\n", "go"); err != nil && strings.Contains(err.Error(), "one sort") {
			t.Error("eval.PlantNoEntryFirst: the sort still said, so this test cannot see the order")
		}
	}()
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	emit.PlantDiagonalRefused = true
	_, err := runOn(t, eqProgram, "go")
	emit.PlantDiagonalRefused = false
	if err == nil {
		t.Error("the sorts but ℤ refused: the program should be refused")
	}
	js.PlantAbsentUndefined = true
	out, err := runOn(t, eqProgram, "js")
	js.PlantAbsentUndefined = false
	if err != nil || out == eqWant {
		t.Error("an absent payload undefined: a read 'none should differ from a constructed one on JavaScript")
	}
	for _, plant := range []*bool{&emit.PlantDiagonalDerivedEverywhere, &core.PlantSlotJunkCompared} {
		*plant = true
		for _, target := range []string{"go", "java"} {
			if out, err := runOn(t, eqProgram, target); err != nil || out != eqWant {
				t.Errorf("%s, under a fault that keeps the answer: printed %q, %v", target, out, err)
			}
		}
		*plant = false
	}
}

// THE REST OF EQUALITY'S FAULTS, each refused where it was: a product left to
// the checker (two tuples typed but no lowering takes them); two map reads with
// their arity unread (the refinement layer reads one as a table's indexing);
// every `=` typed as ℤ's (a string flows into an integer comparison).
func TestEqualityFaultsAreRefused(t *testing.T) {
	defer oldPath()() // the old compiler's faults (core's, and IR rules its lowering reaches): they go at step 5(e1)
	for _, c := range []struct {
		plant *bool
		src   string
	}{
		{&core.PlantProductEqualityUnexpanded, "use io\nexport fn main() { io.print_line(if (1, \"a\") == (1, \"a\") { \"T\" } else { \"F\" }) }\n"},
		{&core.PlantMapReadOpaque, eqProgram},
		{&ir.PlantDiagonalAsInteger, "use io\nexport fn main() { s = \"a\" ++ \"b\"; io.print_line(if s == \"ab\" { \"T\" } else { \"F\" }) }\n"},
	} {
		if out, err := runOn(t, c.src, "go"); err != nil || out == "" {
			t.Fatalf("without its fault: %q, %v", out, err)
		}
		*c.plant = true
		_, err := runOn(t, c.src, "go")
		*c.plant = false
		if err == nil {
			t.Errorf("under its fault, %q should be refused", c.src)
		}
	}
}

// mapLenProgram compares two maps' lengths in a guard, each map the result of
// a kept definition, on windows, where a map is the table of its cells.
const mapLenProgram = `use io

fn mk(a ∈ 1..3, b ∈ 1..3) {
    var m := map(8)
    m[a] := 10 * a
    m[b] := 10 * b
    m
}

export fn main() {
    m = mk(1, 2)
    n = mk(2, 2)
    io.print_int(len(m) + len(n))
    io.print_line(if len(m) == len(n) { "same" } else { "differ" })
}
`

// A MAP'S LENGTH IS ITS DOMAIN'S AND A KEPT DEFINITION'S MAP RESULT IS ITS
// TABLE (ADR 0120, eq-2026-11-27): realized as the table of its cells, a map's
// π on its length is renamed away, since len(t) is the cell count and
// |dom m| map_size's; and a kept definition's declared map result is the
// realization's table of the word, which fixes its class. Both refused at HEAD
// before this step (W6, then W5). THE PLANTED FAULTS: the π kept, IR_P does
// not verify; the result judged a map, IR_P does not verify either, and with
// its class narrowed to bytes the caller read words.
func TestAMapsLengthComparedIsItsDomains(t *testing.T) {
	const want = "3 differ"
	if out, err := runOn(t, mapLenProgram, "windows"); err != nil || out != want {
		t.Errorf("printed %q, %v; want %s", out, err, want)
	}
	defer oldPath()() // the old compiler's lowering, which these faults are of: they go at step 5(e1)
	for _, plant := range []*bool{&ir.PlantMapLenPiKept, &ir.PlantMapResultKept} {
		*plant = true
		out, err := runOn(t, mapLenProgram, "windows")
		*plant = false
		if err == nil && out == want {
			t.Error("under its fault the program should be refused or print otherwise")
		}
	}
}
