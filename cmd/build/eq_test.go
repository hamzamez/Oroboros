package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/js"
	"github.com/hamzamez/oroboros/planted"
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
	everyLoopCode(t)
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
		eval.PlantNoEntryFirst = true
		defer func() { eval.PlantNoEntryFirst = false }()
		if _, err := runOnMayFail(t, "export fn same(s ∈ String, n ∈ 0..9) (Bool) { s == n }\n", "go"); err != nil && strings.Contains(err.Error(), "one sort") {
			t.Error("eval.PlantNoEntryFirst: the sort still said, so this test cannot see the order")
		}
	}()
	js.PlantAbsentUndefined, eval.PlantUnselectedCompared = true, true // the slot no tag selects holds what it likes, and is seen where it is compared
	out, err := runOn(t, eqProgram, "js")
	js.PlantAbsentUndefined, eval.PlantUnselectedCompared = false, false
	if err != nil || out == eqWant {
		t.Error("an absent payload undefined: a read 'none should differ from a constructed one on JavaScript")
	}
	for _, plant := range []*bool{&emit.PlantDiagonalDerivedEverywhere} {
		*plant = true
		for _, target := range []string{"go", "java"} {
			if out, err := runOn(t, eqProgram, target); err != nil || out != eqWant {
				t.Errorf("%s, under a fault that keeps the answer: printed %q, %v", target, out, err)
			}
		}
		*plant = false
	}
	// a sum's unselected slot is ∧'s unit, ⊤: compared as ⊥, two 'none are unequal
	eval.PlantAbsentUnequal, eval.PlantUnselectedCompared = true, true // where the tag is not asked first
	out, err = runOnMayFail(t, eqProgram, "go")
	eval.PlantAbsentUnequal, eval.PlantUnselectedCompared = false, false
	if err == nil && out == eqWant {
		t.Error("eval.PlantAbsentUnequal: the answer kept, so this test cannot see an unselected slot's unit")
	}
}

// THE REST OF EQUALITY'S FAULTS, each refused where it was: a product left to
// the checker (two tuples typed but no lowering takes them); two map reads with
// their arity unread (the refinement layer reads one as a table's indexing);
// every `=` typed as ℤ's (a string flows into an integer comparison).
func TestEqualityFaultsAreRefused(t *testing.T) {
	for _, c := range []struct {
		plant *bool
		src   string
	}{
		// a string the run makes: one of constants is its value while compiling (ratfold-2026-12-08)
		{&ir.PlantDiagonalAsInteger, "use io\nexport fn main() { t = alloc(array { 1 }); s = string_of(t[0] + 96) ++ \"b\"; io.print_line(if s == \"ab\" { \"T\" } else { \"F\" }) }\n"},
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
	for i, plant := range []*bool{&ir.PlantMapLenPiKept} { // ir.PlantMapResultKept, of the old keeping, went at 5(e1)
		*plant = true
		out, err := runOn(t, mapLenProgram, "windows")
		*plant = false
		if err == nil && out == want {
			t.Errorf("under its fault (%d) the program should be refused or print otherwise", i)
		}
	}
}

// TWO ABSENCES ARE EQUAL, whatever whoever made each left in the slot neither selects (the book session's review of the browser, 2026-12-24): an entry a map of numbers above the word does not have, beside a 'none the program writes, was
// unequal in the browser and on windows and ended a Go program on a nil pointer. And two present are equal by what they hold, in each slot its tag selects.
func TestTwoAbsencesAreEqual(t *testing.T) {
	planted.Beside(t)
	const src = `use io
set Shape = 'dot ∪ 'line(Int) ∪ 'name(String) ∪ 'side(Int)
fn bit(c ∈ Bool) (0..1) { if c { 1 } else { 0 } }
fn shape(n ∈ Int) (Shape) { case { n == 0 -> 'dot; n == 1 -> 'line(5); n == 2 -> 'name("a"); n == 3 -> 'side(5); else -> 'name("b") } }
fn same(a ∈ Shape, b ∈ Shape) (Bool) { a == b }
export fn main() {
    var m := map(4)
    m[1] := 2^100
    made = if len(m) > 5 { 'some(2^100 + 1) } else { 'none }
    ignore(io.print_int(bit(m[2] == made)))
    ignore(io.print_int(bit(made == m[2])))
    ignore(io.print_int(bit(m[2] == m[3])))
    ignore(io.print_int(bit(m[1] == made)))
    ignore(io.print_int(bit(m[1] == if len(m) < 5 { 'some(2^99 * 2) } else { 'none })))
    ignore(io.print_int(bit(m[1] == if len(m) < 5 { 'some(2^99) } else { 'none })))
    k = loop i = 0, c = 0 { i > 24 -> c; else -> again(i + 1, if same(shape(i / 5), shape(i % 5)) { c + 1 } else { c }) }
    io.print_int(k)
}
`
	const want = "1 1 1 0 1 0 5"
	for _, target := range []string{"go", "browser", "windows"} {
		if out, err := runOn(t, src, target); err != nil || out != want {
			t.Errorf("%s: printed %q, %v; want %s", target, out, err, want)
		}
	}
	if !planted.Due(t) {
		return
	}
	defer func() { eval.PlantUnselectedCompared = false }()
	eval.PlantUnselectedCompared = true
	if out, err := runOnMayFail(t, src, "browser"); err == nil && out == want {
		t.Error("planted, every slot compared under equal tags, and the answers are the same")
	}
}

// A CHOICE OF CONSTANTS ABOVE THE WORD is a numeral, as each is: its table's entries were given the hull of the digits chosen from, and the constants kept a digit's whole range, so windows refused the program for its own mistake.
func TestAChoiceOfConstantNumerals(t *testing.T) {
	planted.Beside(t)
	const src = `use io
fn bit(c ∈ Bool) (0..1) { if c { 1 } else { 0 } }
fn at(m ∈ Map(Int, 0..2^100), k ∈ Int, c ∈ Bool) (Bool) { case m[k] { 'some(v) -> v == (if c { 2^99 } else { 0 }); 'none -> false } }
export fn main() {
    m = { var m := map(4); m[1] := 2^99; m[2] := 0; m }
    ignore(io.print_int(bit(at(m, 1, len(m) == 2))))
    ignore(io.print_int(bit(at(m, 1, len(m) == 3))))
    io.print_int(bit(at(m, 2, len(m) == 3)))
}
`
	if out, err := runOn(t, src, "windows"); err != nil || out != "1 0 1" {
		t.Errorf("printed %q, %v; want 1 0 1", out, err)
	}
	if !planted.Due(t) {
		return
	}
	defer func() { ir.PlantNumeralNarrowed = false }()
	ir.PlantNumeralNarrowed = true
	if out, err := runOnMayFail(t, src, "windows"); err == nil && out == "1 0 1" {
		t.Error("planted, the choice narrowed without its arms, and the program is right")
	}
}
