package build

import (
	"slices"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir/plan"
	"github.com/hamzamez/oroboros/planted"
)

// A LOOP'S TABLE IS WRITTEN AGAIN WHERE IT ENDS WITH ITS ROUND (ir/plan's Rule R, ir.EndsInItsRound): a loop that makes a table each round writes into the one before the last. Sent, given to a function the host keeps, or
// carried on as a segment, that one is still read, and Rule R asked only whether the table went round under its own name: three wrong answers on Go.
func TestALoopsTableThatIsKeptIsNotWrittenAgain(t *testing.T) {
	planted.Beside(t)
	sorted := func(s string) string {
		l := strings.Split(s, "\n")
		slices.Sort(l)
		return strings.Join(l, "\n")
	}
	cases := []struct{ what, src, want string }{
		{"sent", `use io
use int
use os
set Row = 'row(Array(0..255)) ∪ 'end
fn row(i ∈ 0..200) (Array(0..255)) {
    var b := array { 0 : _ ∈ 0..3 }
    loop k = 0 { k == 4 -> (); else -> { b[k] := i; again(k + 1) } }
    b
}
set Done = 'done ∪ 'nothing
fn printer(to ∈ Address(Done)) () receive Row {
    loop {
        receive {
            'row(t) -> { ignore(io.print_line((if len(t) > 0 { int.decimal(t[0]) } else { "-" }) ++ " of " ++ int.decimal(len(t)))); again() }
            'end -> send(to, 'done)
        }
    }
}
export fn main() () receive Done {
    p = start(printer(self))
    loop i = 0, t = row(len(os.Args()) mod 2) {
        i == 5 -> send(p, 'end)
        else -> {
            send(p, 'row(t))
            again(i + 1, row((i + 1) mod 200))
        }
    }
    receive { 'done -> (); 'nothing -> () }
}
`, "1 of 4\n1 of 4\n2 of 4\n3 of 4\n4 of 4"},
		{"a kept function's", `use io
use int
use os
use go/sync
use go/sync/WaitGroup
fn row(i ∈ 0..200) (Array(0..255)) {
    var b := array { 0 : _ ∈ 0..3 }
    loop k = 0 { k == 4 -> (); else -> { b[k] := i; again(k + 1) } }
    b
}
export fn main() () {
    w = sync.newWaitGroup()
    loop i = 0, t = row(len(os.Args()) mod 2) {
        i == 6 -> ()
        else -> {
            ignore(WaitGroup.Go(w, fn() { ignore(io.print_line(int.decimal(i) ++ " " ++ (if len(t) > 0 { int.decimal(t[0]) } else { "-" }))) }))
            again(i + 1, row((i + 1) mod 200))
        }
    }
    ignore(WaitGroup.Wait(w))
}
`, "0 1\n1 1\n2 2\n3 3\n4 4\n5 5"},
		{"a segment's", `use io
use int
use os
fn row(i ∈ 0..200) (Array(0..255)) {
    var b := array { 0 : _ ∈ 0..3 }
    loop k = 0 { k == 4 -> (); else -> { b[k] := i; again(k + 1) } }
    b
}
fn sum(t ∈ Array(0..255)) (Int) { loop k = 0, s = 0 { k >= len(t) || k > 9 -> s; else -> again(k + 1, s + t[k]) } }
export fn main() {
    one = len(os.Args()) mod 2
    loop i = 0, t = row(one), seg = row(0)[0:2] {
        i == 6 -> ()
        else -> {
            next = row((i + 1) mod 200)
            ignore(io.print_line((if len(next) > 0 { int.decimal(next[0]) } else { "-" }) ++ " " ++ int.decimal(sum(t)) ++ " " ++ int.decimal(sum(seg))))
            again(i + 1, next, if len(t) >= 2 { t[0:2] } else { t })
        }
    }
    x = loop i = 0, t = row(one), s = 0 { i == 9 -> s; else -> again(i + 1, row((i + 2) mod 200), s + sum(t)) }
    ignore(io.print_line(int.decimal(x)))
}
`, "1 4 0\n180\n2 4 2\n3 8 2\n4 12 4\n5 16 6\n6 20 8"},
	}
	for _, c := range cases {
		if got := sorted(ownedRun(t, "go", c.src, "")); got != c.want {
			t.Errorf("%s: it prints\n%s", c.what, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range cases {
		plan.PlantSpareUnowned = true
		if got := sorted(ownedRun(t, "go", c.src, "")); got == c.want {
			t.Errorf("PlantSpareUnowned: %s table is written again, and it prints the same", c.what)
		}
		plan.PlantSpareUnowned = false
	}
}
