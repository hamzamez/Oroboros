package eval_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// closedOnWindows compiles a program of the corpus for Windows, and is its IR and how many of its bodies went back to their calls.
func closedOnWindows(t *testing.T, program string) (text string, opened int) {
	t.Helper()
	if !strings.Contains(program, "/") {
		program = "../examples/win/" + program
	}
	was, fell := eval.Bodies.Opened.Get(), eval.Bodies.Fell.Get()
	units, err := compileWith("windows", program, "", "gen", false, nil)
	if err != nil {
		t.Fatal(err)
	}
	p := &ir.Program{Target: "windows", Stage: ir.StageA}
	for _, u := range units {
		p.Funcs = append(p.Funcs, u.Func)
	}
	return ir.Print(p), eval.Bodies.Opened.Get() - was + 100*(eval.Bodies.Fell.Get()-fell)
}

// WHAT A BODY ANSWERS IS ENDED BY ITS CALLER, a kind the compiler ends too (ADR 0292): a shortcut holds its thread's apartment, and both are made in bodies of their own; where the shortcut was not made its slot
// is none, and is ended by nobody.
func TestWhatABodyAnswersIsEnded(t *testing.T) {
	for _, p := range []string{"lnk.oro", "outline.oro"} {
		if _, n := closedOnWindows(t, p); n != 0 {
			t.Errorf("%s: %d bodies went back to their calls", p, n)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantEmptySlotUnknown = true
	_, n := closedOnWindows(t, "outline.oro")
	ir.PlantEmptySlotUnknown = false
	if n == 0 {
		t.Error("PlantEmptySlotUnknown: no body was opened")
	}
}

// A BODY ANSWERS NO TABLE OF DIGITS FOR A NUMBER. How often a loop goes round is said by what it calls, which finds the next place: that is opened, and the count is a word again.
func TestABodyAnswersNoDigits(t *testing.T) {
	const adds = "(array (int 0 18446744073709551615))"
	if text, n := closedOnWindows(t, "vouched.oro"); n != 1 || strings.Contains(text, adds) {
		t.Errorf("%d bodies went back to their calls, and the count is held in digits: %v; want one, and a word", n, strings.Contains(text, adds))
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantLoopsCallsKept = true
	text, _ := closedOnWindows(t, "vouched.oro")
	eval.PlantLoopsCallsKept = false
	if !strings.Contains(text, adds) {
		t.Error("PlantLoopsCallsKept: the count is a word all the same")
	}
	eval.PlantDigitsAnswered = true
	text, _ = closedOnWindows(t, "vouched.oro") // the program stands: the count is right, and is held in digits
	eval.PlantDigitsAnswered = false
	if !strings.Contains(text, adds) {
		t.Error("PlantDigitsAnswered: the count is a word all the same")
	}
}

// A CLAIM OF A TABLE'S ENTRIES IS NOT HOW THEY ARE HELD: `next/json`'s `places` answers an `Array(Nat)` of positions below 2^26, and the table it makes is of words whatever its header claims. Held as integers of any size, the body went
// back to its calls; and the type of a table of numerals answered was left as the program has it, so the text did not verify, which another way of compiling then hid (jsonplaces-2027-01-02).
func TestABodysTableIsHeldAsItsFactsAre(t *testing.T) {
	const src = `use io
use os

// the first place from i on where t has a space, len(t) where it has none
fn after(t ∈ Array(0..255), i ∈ Nat) (r ∈ Nat) ensure r <= len(t) {
    loop j = i { j >= len(t) -> len(t); t[j] == 32 -> j; else -> again(j + 1) }
}

fn places(t ∈ Array(0..255), n ∈ 0..1000) (Array(Nat)) {
    var at := array { 0 : _ ∈ 0..n - 1 }
    loop k = 0, j = 0 invariant 0 <= k && 0 <= j { k >= n || j >= len(t) -> (); else -> { at[k] := j; again(k + 1, after(t, j + 1)) } }
    at
}

export fn main() {
    m = len(os.Args()) % 50 + 1
    x = alloc(array { if k % 3 == 0 { 32 } else { 65 + k % 7 } : k ∈ 0..m * 5 })
    a = places(x, m)
    io.print_int(len(a) + (if len(a) > 2 { a[2] } else { 0 }))
    io.print_line("")
}
`
	program := filepath.Join(t.TempDir(), "p.oro") // as places is, and its caller's one call; json/tasks itself was 38 s a compile, and 230 with the fault
	if err := os.WriteFile(program, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	defer func(n int) { eval.CloseFrom = n }(eval.CloseFrom)
	eval.CloseFrom = 1
	asked := func() (stands bool, hidden string) {
		units, err := compileWith("windows", program, "", "gen", false, func(s string) {
			if strings.Contains(s, "did not verify") {
				hidden = s
			}
		})
		if err != nil {
			t.Fatal(err)
		}
		for _, u := range units {
			stands = stands || strings.HasSuffix(u.Func.Name, "places")
		}
		return stands, hidden
	}
	if stands, hidden := asked(); !stands || hidden != "" {
		t.Errorf("places stands: %v, and one way was given up for a fault of the compiler's: %q", stands, hidden)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantClaimIsASize = true
	stands, hidden := asked()
	ir.PlantNumeralsAnsweredBare = true
	_, bare := asked()
	ir.PlantNumeralsAnsweredBare = false
	ir.PlantClaimIsASize = false
	if stands || hidden != "" {
		t.Errorf("PlantClaimIsASize: places stands: %v, given up: %q; want it opened, and nothing hidden", stands, hidden)
	}
	if bare == "" {
		t.Error("PlantNumeralsAnsweredBare: every way's text verifies")
	}
}

// standsUnless is that a program's bodies stand, none opened, and that one is with the fault.
func standsUnless(t *testing.T, program, fault string, p *bool) {
	t.Helper()
	if _, n := closedOnWindows(t, program); n != 0 {
		t.Errorf("%s: %d bodies went back to their calls", program, n)
	}
	if !planted.Due(t) {
		return
	}
	*p = true
	defer func() { *p = false }()
	if _, n := closedOnWindows(t, program); n == 0 {
		t.Errorf("%s: no body of %s was opened", fault, program)
	}
}

// A RECORD A BODY IS GIVEN IS ITS PARTS, each of the set the header says (partsaid-2026-12-28). `step` is given what it answered, by a loop that goes on for as many turns as a file has bytes: what its calls give it was
// widened to the word, and its text said less than its claims had been proven by.
func TestARecordsPartsAreOfTheirSets(t *testing.T) {
	defer func(n int) { eval.CloseFrom = n }(eval.CloseFrom)
	eval.CloseFrom = 1
	path := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(path, []byte(recordGivenBack), 0o644); err != nil {
		t.Fatal(err)
	}
	given := func() string {
		units, err := compileWith("go", path, "", "gen", false, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, u := range units {
			if strings.Contains(u.Func.Name, "step") {
				var tys []string
				for _, p := range u.Func.Params {
					tys = append(tys, u.Func.Types[p])
				}
				return strings.Join(tys, ", ")
			}
		}
		return "no body of step"
	}
	const want = "int 0 1000, int 0 70, int 0 9"
	if got := given(); got != want {
		t.Errorf("step is given %s; want %s", got, want)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantRecordsSetUnsaid = true
	got := given()
	eval.PlantRecordsSetUnsaid = false
	if got == want {
		t.Error("PlantRecordsSetUnsaid: a record's parts are said to be of their sets all the same")
	}
}

const recordGivenBack = `use io
use os
set Sums = record { a ∈ 0..1000, b ∈ record { c ∈ 0..70 } }
fn step(s ∈ Sums, k ∈ 0..9) (Sums) {
    n = loop i = 0, x = s.a { i >= k -> x; else -> again(i + 1, if x + i <= 1000 { x + i } else { 1000 }) }
    record { a : n, b : record { c : if s.b.c < 70 { s.b.c + 1 } else { 0 } } }
}
export fn main() () {
    n = len(os.Args())
    s = loop i = 0, s = record { a : 0, b : record { c : 0 } } { i >= n -> s; else -> again(i + 1, step(step(s, i mod 10), 3)) }
    io.print_int(s.a + s.b.c)
}
`

// A FUNCTION WRITES NO TABLE IT READS: what Windows restored is bytes, and a body that compares it with another table is given bytes, one the call that restored it is known to have written alone.
func TestAFunctionWritesNoTableItReads(t *testing.T) {
	// the table it restores into holds something here: one of zeros is known as that, whatever a function is taken to write
	src, err := os.ReadFile("../examples/win/squeeze.oro")
	if err != nil {
		t.Fatal(err)
	}
	const zeros = "var y := array { 0 : k ∈ 0..len(x)-1 }"
	if strings.Count(string(src), zeros) != 1 {
		t.Fatal("squeeze.oro restores into another table")
	}
	held := filepath.ToSlash(filepath.Join(t.TempDir(), "held.oro"))
	if err := os.WriteFile(held, []byte(strings.Replace(string(src), zeros, "var y := array { k % 256 : k ∈ 0..len(x)-1 }", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	standsUnless(t, held, "PlantBodyWritesWhatItReads", &ir.PlantBodyWritesWhatItReads)
}

// AN EMPTY CELL HOLDS NOTHING, in a function as where it is called: the events of a log are asked of the query one at a time, each put in a cell made for it, and the query's own name is not written by that.
func TestAnEmptyCellHoldsNothing(t *testing.T) {
	standsUnless(t, "events.oro", "PlantBodysZeroHolds", &ir.PlantBodysZeroHolds)
}

// A CLAIM SPEAKS OF A FUNCTION THAT MAKES TEXTS: what it makes them of asks the heap and stops where a text would be too long for any, and neither is what the function does. Taken for that, a call of it did
// something, and `expenses`, whose `join` asks `fits` of what it is given, had both opened.
func TestAClaimSpeaksOfAFunctionThatMakesTexts(t *testing.T) {
	was := eval.CloseFrom
	eval.CloseFrom = 1
	defer func() { eval.CloseFrom = was }()
	says := func() bool {
		text, _ := closedOnWindows(t, "testdata/claims/claimtext.oro")
		i := strings.Index(text, "(func gen-ends?")
		if i < 0 {
			t.Fatal("ends? is no body")
		}
		head, _, _ := strings.Cut(text[i:], "\n")
		return strings.Contains(head, "(pure)")
	}
	if !says() {
		t.Error("ends? is said to do more than answer")
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantStopsAreEffects = true
	defer func() { eval.PlantStopsAreEffects = false }()
	if says() {
		t.Error("PlantStopsAreEffects: ends? only answers all the same")
	}
}
