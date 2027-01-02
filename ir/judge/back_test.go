package judge_test

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/judge"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE HANDED BACK IS AS LONG AS IT WAS (ADR 0336): through a store, a loop, a choice and another function that hands it back; and not where one way out gives another table.
func TestATableHandedBackIsAsLong(t *testing.T) {
	const text = `(ir 1 (target go) (stage P) (ops const add ge new set call if loop yield break continue branch)
(func f (params (%0 bool)) (results (buffer (int 0 9))) (long (%3 3 3)) (region (val (%1 (int 3 3)) (const 3)) (val (%2 (buffer (int 0 9))) (new %1)) (val (%3 (buffer (int 0 9))) (call g %2 %0)) (yield %3)))
(func g (params (%0 (buffer (int 0 9))) (%1 bool)) (results (buffer (int 0 9))) (internal) (region (branch %1 (region WAY) (region (val (%2 (buffer (int 0 9))) (call put %0)) (yield %2)))))
(func put (params (%0 (buffer (int 0 9)))) (results (buffer (int 0 9))) (internal) (region (val (%1 (int 0 0)) (const 0)) (val (%2 (buffer (int 0 9))) (set %0 %1 %1)) (yield %2))))`
	owed := func(way string) int {
		p, err := ir.Read(strings.Replace(text, "WAY", way, 1))
		if err != nil {
			t.Fatal(err)
		}
		r := judge.Read(p, host)
		if len(r.Wrong) > 0 {
			t.Errorf("denied: %v", r.Wrong)
		}
		return len(r.Owed)
	}
	const as, another = "(yield %0)", "(val (%3 (int 4 4)) (const 4)) (val (%4 (buffer (int 0 9))) (new %3)) (yield %4)"
	const looped = `(val (%3 (buffer (int 0 9))) (loop (init %0) (region (params (%4 (buffer (int 0 9)))) (branch %1 (region (break %4)) (region (val (%5 (buffer (int 0 9))) (call put %4)) (continue %5)))))) (yield %3)`
	for way, want := range map[string]int{as: 0, looped: 0, another: 1} {
		if n := owed(way); n != want {
			t.Errorf("%d lengths with no reason, want %d, where a way out is\n%s", n, want, way)
		}
	}
	if !planted.Due(t) {
		return
	}
	// the last way is the one taken to speak for all: put first, another table is answered and g's own is not looked at
	was := strings.Replace(text, "(region WAY) (region (val (%2 (buffer (int 0 9))) (call put %0)) (yield %2))", "(region (val (%2 (buffer (int 0 9))) (call put %0)) (yield %2)) (region "+another+")", 1)
	p, err := ir.Read(was)
	if err != nil {
		t.Fatal(err)
	}
	judge.PlantBackOfAnyWay = true
	n := len(judge.Read(p, host).Owed)
	judge.PlantBackOfAnyWay = false
	if m := len(judge.Read(p, host).Owed); n != 0 || m != 1 {
		t.Errorf("one way out speaks for all: %d owed, and %d without the fault; want 0 and 1", n, m)
	}
}
