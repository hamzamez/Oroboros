package gen

import (
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// THE LOGIC IS ERASED (ADR 0049, ADR 0177 item 4): the library's bottom-up merge sort proven sorted once, its runs stated by run
// tables rs and rt that only invariants and assertions read (examples/logic/msort.oro). Once every verdict is taken and counted,
// an assumption that reads a table the computation does not is erased, and with it the tables, their fill and their swap, and
// the program printed is the sort's: two tables made (the copy and the other buffer), five loops. A wrong merge, the larger head
// taken, is refused: the proof can fail. THE PLANTED FAULTS: those assumptions kept (the two run tables made and filled again),
// and a loop the decision proved ends kept with nothing in it (two counting loops again).
func TestTheLogicIsErased(t *testing.T) {
	src, err := os.ReadFile("../../examples/logic/msort.oro")
	if err != nil {
		t.Fatal(err)
	}
	shape := func(out string) (makes, loops int) { return strings.Count(out, "make("), strings.Count(out, "for ") }
	out, err := genGo(t, string(src))
	if err != nil {
		t.Fatalf("msort: %v", err)
	}
	if m, l := shape(out); m != 2 || l != 5 {
		t.Errorf("msort: %d tables made and %d loops, want 2 and 5 (the run tables erased)\n%s", m, l, out)
	}
	if _, err := genGo(t, strings.Replace(string(src), "c(a[j], a[i]) < 0 ->", "c(a[j], a[i]) > 0 ->", 1)); err == nil ||
		!strings.Contains(err.Error(), "invariant does not hold") {
		t.Errorf("msort with the larger head taken: want its merge's invariant refused, got %v", err)
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		plant        *bool
		makes, loops int
	}{{&ir.PlantGhostKept, 4, 7}, {&ir.PlantEndingLoopKept, 2, 7}} {
		*c.plant = true
		out, err := genGo(t, string(src))
		*c.plant = false
		if m, l := shape(out); err != nil || m != c.makes || l != c.loops {
			t.Errorf("under a planted fault: %d tables and %d loops, want %d and %d (%v)", m, l, c.makes, c.loops, err)
		}
	}
}

// A LOOP NOTHING READS GOES, where the logic had no table too: the table lent is filled, then replaced whole, and its filling's loop went on, empty,
// to the end of its count. One that ends only for some n stays, since a run that does not end is no value. THE PLANTED FAULT leaves it.
func TestALoopNothingReadsGoes(t *testing.T) {
	planted.Beside(t)
	const src = "use io\nfn sw(b inout, n) { b := array { n % 10, 1 } }\n" +
		"export fn run(n ∈ 0..100) { var k := alloc(array { 5 : _ ∈ 0..2 }); sw(k, n); k[0] }\n"
	const stays = "use io\nexport fn run(n ∈ 0..100) { loop i = n { i == 3 -> (); else -> again((i + 2) % 100) }; n }\n"
	loops := func(src string) int {
		out, err := genGo(t, src)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Count(out, "for ")
	}
	if n := loops(src); n != 0 {
		t.Errorf("%d loops, want none", n)
	}
	if n := loops(stays); n != 1 {
		t.Errorf("a loop that may not end: %d loops, want it kept", n)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantIdleLoopLeft = true
	n := loops(src)
	ir.PlantIdleLoopLeft = false
	if n != 1 {
		t.Errorf("planted: %d loops, want the filling's", n)
	}
	eval.PlantAssignedAtHome = true
	n = loops(src)
	eval.PlantAssignedAtHome = false
	if n == 0 {
		t.Error("a table given where its place was made, put in a buffer: want the loop that copies it")
	}
}
