package gen

import (
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
	"strings"
	"testing"
)

// A REFUSAL'S VALUES ARE RUN (eval/falseat.go; falserun-2026-12-17): the `false at:` values are a model of what the prover knows,
// so the entry is staged with its parameters those constants, a run of it, and decided. At n = 10 `g requires n < 10` is false
// there; at n = 7 x = n makes 100 / (x - 7) a division by 0, false there; at n = 1, n * n - 2 is -1, and the requirement holds there:
// the model was the product's envelope's, no run's. A table parameter is no run. THE PLANTED FAULTS ask no run, and decide the run
// by its intervals alone, which do not ask a division's requirement, so n = 7 is said to hold.
func TestARefusalsValuesAreRun(t *testing.T) {
	planted.Beside(t)
	cases := []struct{ src, want string }{
		{"fn g(n ∈ 0..20) (Int) where n < 10 { n }\nexport fn f(n ∈ 0..20) (Int) { g(n) }\n", "run at n = 10: false there"},
		{"export fn f(n ∈ 0..10) (Int) { x = loop i = 0, x = 0 { i >= n -> x; else -> again(i + 1, x + 1) }; 100 / (x - 7) }\n", "run at n = 7: false there"},
		{"export fn f(n ∈ 0..10) (Int) { x = n & (n - 1); 100 / (x - 3) }\n", "run at n = 4: it holds there"},
		{"export fn f(t ∈ Array(Int), i ∈ 0..100) (Int) { if i < len(t) + 2 { t[i] } else { 0 } }\n", ""},
		// a parameter the model does not name takes a value of its set: total, beside people
		{"fn first(a, b) { a }\nexport fn share(total ∈ 0..100, people ∈ 0..10) (Int) { first(total, total / people) }\n", "run at total = 0, people = 0: false there"},
		// a host's answer is not known at the values either: 0 has no digit that is 1, by an induction nothing here makes
		{"use go/math/bits\nexport fn f(n ∈ 0..20) (Int) { k = bits.OnesCount64(n); assert k <= n; k }\n", "run at n = 0: not decided there either"},
	}
	say := func(src string) string {
		_, err := genGo(t, src)
		if err == nil {
			t.Fatalf("want refused:\n%s", src)
		}
		return err.Error()
	}
	for _, c := range cases {
		msg := say(c.src)
		if c.want == "" && strings.Contains(msg, "run at") || c.want != "" && !strings.Contains(msg, c.want) {
			t.Errorf("want %q:\n%s", c.want, msg)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantRunAtFalseUnasked = true
	msg := say(cases[0].src)
	eval.PlantRunAtFalseUnasked = false
	if strings.Contains(msg, "run at") {
		t.Errorf("with no run asked, the refusal says one:\n%s", msg)
	}
	eval.PlantRunUndecidedIsFalse = true
	msg = say(cases[5].src)
	eval.PlantRunUndecidedIsFalse = false
	if !strings.Contains(msg, "run at n = 0: false there") {
		t.Errorf("with what is not decided there called false, the test sees:\n%s", msg)
	}
	eval.PlantRunNeedsEveryValue = true
	msg = say(cases[4].src)
	eval.PlantRunNeedsEveryValue = false
	if strings.Contains(msg, "run at") {
		t.Errorf("with a run only where every parameter is named: want none for share, the test sees:\n%s", msg)
	}
	eval.PlantRunByIntervalsAlone = true
	msg = say(cases[1].src)
	eval.PlantRunByIntervalsAlone = false
	if !strings.Contains(msg, "it holds there") {
		t.Errorf("with the run decided by its intervals alone: want the division at n = 7 said to hold, the test sees:\n%s", msg)
	}
}
