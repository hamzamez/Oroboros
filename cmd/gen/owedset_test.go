package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A FAILURE SAID TO BE IN ITS SET IS STILL OWED (relevance-2026-12-22). That a value of a relevant variant is used on every path was kept by where the value stood in memory, and a header that says the set of its payload,
// `Result(0..9, 0..9)`, made it again: the failure of a function so declared could be dropped, and nothing was said, where `Result(Int, Int)` was refused.
func TestAFailureInItsSetIsStillOwed(t *testing.T) {
	planted.Beside(t)
	const owed = "is a value of a relevant type"
	of := func(set, body string) string {
		return "use result\nfn half(n ∈ 0..9) (result.Result(" + set + ")) { if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(n) } }\n" +
			"fn again_(n ∈ 0..9) (result.Result(" + set + ")) { half(n) }\n" +
			"export fn f(n ∈ 0..9) (Int) {\n    " + body + "\n}\n"
	}
	const used = "case r { result.'ok(v) -> v; result.'err(e) -> e }"
	const inRange = "0..9, 0..9"
	dropped := of(inRange, "r = half(n)\n    0")
	spoken := of("Int, Int", "r = half(n)\n    loop i = 0 invariant r == r && i <= 9 { i >= n -> i; else -> again(i + 1) }")
	verdicts(t, []struct{ what, src, why string }{
		{"of any integers", of("Int, Int", "r = half(n)\n    0"), owed},
		{"of a range", dropped, owed},
		{"of a range, in no name", of(inRange, "half(n)\n    0"), owed},
		{"handed on by another", of(inRange, "r = again_(n)\n    0"), owed},
		{"used on one path alone", of(inRange, "r = half(n)\n    if n > 3 { "+used+" } else { 0 }"), owed},
		{"of a choice", of(inRange, "r = if n > 3 { half(n) } else { half(3) }\n    0"), owed},
		{"which an invariant alone speaks of", spoken, owed},

		{"used", of(inRange, "r = half(n)\n    "+used), ""},
		{"used on each path", of(inRange, "r = half(n)\n    if n > 3 { "+used+" } else { ignore(r); 0 }"), ""},
		{"discarded", of(inRange, "ignore(half(n))\n    0"), ""},
	})
	if err := logicGen(t, dropped); err == nil || !strings.Contains(err.Error(), "the result of half "+owed) {
		t.Errorf("whose it is: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		p   *bool
		src string
	}{{&eval.PlantRelevanceLeftBehind, dropped}, {&eval.PlantInvariantUses, spoken}} {
		*c.p = true
		err := logicGen(t, c.src)
		*c.p = false
		if err != nil {
			t.Errorf("with the fault the failure should be dropped in silence: %v", err)
		}
	}
}
