package gen

import (
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT HOLDS WHILE A PART IS STAGED ENDS WITH IT, GIVEN UP OR NOT (eval's during; wrong-answers.md, 2026-12-27). A loop is tried as a run first, and this one's try is given up inside heap.pop, a body proven whole,
// whose claims are taken as known: they were still taken so when the loop was staged as code, and so was every claim after it. t[n + 50] of a table of 10 compiled, and the ledger said nothing, pop's
// claims having been asked at the first heap's. The heap is the one of numbers the library had then (testdata), whose pop reaches the step limit where the loop is tried.
func TestWhatIsGivenUpHoldsNoMore(t *testing.T) {
	planted.Beside(t)
	const with = "use next/heap\nuse io\n" +
		"fn last_digit(x ∈ Nat, y ∈ Nat) (Int) { if x % 10 != y % 10 { x % 10 - y % 10 } else { x - y } }\n" +
		"fn lent(use_it) { use_it(heap.new(0..99, 0, 9, last_digit)) }\n" // the part that is staged is a function that is given
	const loop = "        q.push(34)\n        q.push(7)\n        loop i = 0 invariant 0 <= i && q.ok() { q.size() > 0 -> { io.print_int(q.pop()); again(i + 1) }; else -> () }\n"
	program := func(at string) string {
		return with + "export fn f(t ∈ Array(0..9), n ∈ 0..9) (Int) where len(t) == 10 {\n    var r := 0\n" +
			"    lent(fn(q) { q.push(3); q.push(4); io.print_int(q.pop()) })\n" +
			"    lent(fn(q) {\n" + strings.Replace(loop, " invariant 0 <= i && q.ok()", "", 1) + "        r := t[" + at + "]\n    })\n    r\n}"
	}
	const past = "t[n + 50] is an indexing, and n + 50 < len(t) is false here"
	logicAsk(t, []logicCase{
		{"an index past the table's end, after the loop", program("n + 50"), past},
		{"a heap emptied by a loop, in an order of two parts", with + "export fn f() () {\n    lent(fn(q) {\n" + loop + "    })\n}", ""},
	})
	if !planted.Due(t) {
		return
	}
	heap, err := os.ReadFile("testdata/heap_of_numbers.txt")
	if err != nil {
		t.Fatal(err)
	}
	src := strings.NewReplacer("next/heap", "held/heap", "heap.new(0..99, 0, 9, last_digit)", "heap.new(9, 100, last_digit)").Replace(program("n + 50"))
	asked := func() string {
		_, err := surfaceGen(t, "go", map[string]string{"held/heap.oro": string(heap), "p.oro": src})
		return errText(err)
	}
	if got := asked(); !strings.Contains(got, past) {
		t.Errorf("of the heap of numbers: want %s, got %s", past, got)
	}
	eval.PlantGivenUpHolds = true
	if got := asked(); got != "no refusal" {
		t.Errorf("PlantGivenUpHolds: what held left to what is staged next, it is refused all the same: %s", got)
	}
	eval.PlantGivenUpHolds = false
}

// A LOOP THAT NEVER GOES ROUND HAS ITS INVARIANT AT ITS ENTRY (core/desugar.go): with no `again` in it a loop is a binding, and the invariant's mark, which waits for a loop, met none. It was asked of nobody,
// a right program refused in the compiler's own words, and a false one no better.
func TestALoopThatNeverGoesRoundKeepsItsWord(t *testing.T) {
	planted.Beside(t)
	program := func(least string) string {
		return "fn f(n ∈ 2..99, c ∈ Bool) (d ∈ 0..99) ensure 1 < d { loop d = n invariant " + least + " < d && d <= n { c -> d; else -> d } }\n" +
			"export fn g(n ∈ 2..99) (Int) { f(n, n % 7 == 2) }"
	}
	logicAsk(t, []logicCase{
		{"true at its entry", program("1"), ""},
		{"false at its entry", program("2"), "a loop's invariant does not hold on entry: 2 < d && d <= n"},
	})
	if !planted.Due(t) {
		return
	}
	planting(t, []*bool{&core.PlantInvariantOfNoRoundUnasked}, func() {
		if err := logicGen(t, program("2")); err == nil || !strings.Contains(err.Error(), askedOfNobody) {
			t.Errorf("core.PlantInvariantOfNoRoundUnasked: %v, want %q", err, askedOfNobody)
		}
	})
}
