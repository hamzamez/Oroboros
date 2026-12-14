package judge_test

import (
	"strings"
	"testing"

	"oroboros/ir"
	"oroboros/ir/judge"
)

// WHAT THE TEXT SAYS IS ASKED, AND NOT BELIEVED: each of these says a range its statements do not give, or one they deny, or no more than they do.
func TestTheTextIsAsked(t *testing.T) {
	const loop = `(val (%%9 (int 0 10)) (loop (init %%1) (region (params (%%2 RANGE)) (val (%%3 (int 10 10)) (const 10)) (val (%%4 bool) (ge %%2 %%3)) (branch %%4
	  (region (pi %%5 (int 10 10) (%%2 ge %%3)) (break %%5)) (region (pi %%6 (int 0 9) (%%2 lt %%3)) (val (%%7 (int 1 1)) (const 1)) (val (%%8 (int 1 10)) (add exact %%6 %%7)) (continue %%8))))))`
	for _, c := range []struct{ what, body, want string }{
		{"a sum", `(val (%1 (int 1 10)) (add exact %0 %0)) (yield %1)`, "owed"},
		{"a sum that is", `(val (%1 (int 0 18)) (add exact %0 %0)) (yield %1)`, ""},
		{"a sum that cannot be", `(val (%1 (int 30 40)) (add exact %0 %0)) (yield %1)`, "wrong"},
		{"a loop's variable", `(val (%1 (int 0 0)) (const 0)) ` + strings.NewReplacer("%%", "%", "RANGE", "(int 0 10)").Replace(loop) + ` (yield %9)`, ""},
		{"a loop's variable, less than goes round", `(val (%1 (int 0 0)) (const 0)) ` + strings.NewReplacer("%%", "%", "RANGE", "(int 0 9)").Replace(loop) + ` (yield %9)`, "owed"},
		{"a loop's variable, unsaid: what comes in is not all it is", `(val (%1 (int 0 0)) (const 0)) ` + strings.NewReplacer("%%", "%", "RANGE", "int").Replace(loop) + ` (yield %9)`, "owed"},
		{"an arm no run takes says nothing", `(val (%1 (int 20 20)) (const 20)) (val (%2 bool) (gt %0 %1)) (val (%3 (int 0 9)) (if %2 (region (val (%4 (int 7 7)) (const 8)) (yield %4)) (region (yield %0)))) (yield %3)`, ""},
		{"one that a run may", `(val (%1 (int 2 2)) (const 2)) (val (%2 bool) (gt %0 %1)) (val (%3 (int 0 9)) (if %2 (region (val (%4 (int 7 7)) (const 8)) (yield %4)) (region (yield %0)))) (yield %3)`, "wrong"},
		{"a truth value decided by a choice", `(val (%1 (int 20 20)) (const 20)) (val (%2 bool) (gt %0 %1)) (val (%3 bool) (if %2 (region (val (%4 bool) (const true)) (yield %4)) (region (val (%5 bool) (const false)) (yield %5)))) (val (%6 (int 0 9)) (if %3 (region (val (%7 (int 7 7)) (const 8)) (yield %7)) (region (yield %0)))) (yield %6)`, ""},
		{"a length that nothing gives", `(val (%1 (int 3 3)) (const 3)) (val (%2 (array (int 0 9))) (tabulate %1 (region (params (%3 (int 0 2))) (yield %0)))) (val (%4 (int 3 3)) (len %2)) (yield %4)`, ""},
	} {
		p, err := ir.Read("(ir 1 (target go) (stage P) (ops const add ge gt len tabulate if loop yield break continue branch)\n(func f (params (%0 (int 0 9))) (results int) (region " + c.body + ")))")
		if err != nil {
			t.Fatalf("%s: %v", c.what, err)
		}
		r := judge.Read(p, 1<<31-1, func(string) judge.Call { return judge.Call{} })
		got := ""
		switch {
		case len(r.Wrong) > 0:
			got = "wrong"
		case len(r.Owed) > 0:
			got = "owed"
		}
		if got != c.want {
			t.Errorf("%s: %q, and to be %q: %v %v", c.what, got, c.want, r.Owed, r.Wrong)
		}
	}
}
