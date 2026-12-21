package emit_test

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
)

// A HOST CALL'S CONTINUATION IS A TAIL POSITION (ADR 0027), on the compiler that ships: `again` under a tuple binding over a
// host's call is a back edge like any other. tailctx_test.go asks the old layer's walkers; this asks the evaluator's.

// THE BACK EDGE IS READ: `v` falls inside the continuation, so `0 <= v` does not hold and the index is refused; the rising
// control, bounded, is proven. (The old layer's rising control never ended, the carry of 5 + 6 being 0, and its `v + 1` left
// the word; the compiler that ships refuses that, rightly.)
func TestAHostContinuationsBackEdgeIsRead(t *testing.T) {
	const falling = "use go/math/bits as b\nexport fn f(t ∈ Array(Int)) (Int) {\n    loop v = 0, more = true {\n" +
		"        !more || v >= 100 -> if v < len(t) { t[v] } else { 0 }\n" +
		"        else -> { (s, c) = b.Add64(5, 6, 0); again(v - 1, c == 0) }\n    }\n}"
	if _, err := compileOn(t, "go", falling); err == nil || !strings.Contains(err.Error(), "0 <= v does not follow") {
		t.Errorf("v falls, so the index must be refused on 0 <= v; got %v", err)
	}
	rising := strings.Replace(falling, "again(v - 1", "again(v + 1", 1)
	if _, err := compileOn(t, "go", rising); err != nil {
		t.Errorf("v rises from 0 to 100, so the index is proven: %v", err)
	}
}

// A LOOP'S VARIABLE IS OF ONE SORT (eval/loop.go's loopSort), as a choice's value is: a back edge bringing a String to an Int
// variable is refused, under a host call's continuation, under a `let`, and from a host's run-time string. The evaluator
// widened any two scalars into a variable, and `loop i = 0 { …; else -> again("x") }` printed `v3 = "x"` into a Go int
// (emitstaged-2026-12-06). PLANTED: eval.PlantLoopSortsUnchecked widens them so again.
func TestALoopsVariableIsOfOneSort(t *testing.T) {
	bodies := []string{
		`again("x")`,
		`{ (v, err) = sc.ParseInt("5", 10, 64); ignore(err); again("x") }`,
		`{ y = i * 3; again(if y > 3 { "x" } else { "z" }) }`,
		`again(sc.Itoa(i))`,
	}
	src := func(body string) string {
		return "use go/strconv as sc\nexport fn f(n ∈ 0..10) (Int) { loop i = 0 { i >= n -> i; else -> " + body + " } }"
	}
	const says = "a value is of one sort"
	for _, body := range bodies {
		if _, err := compileOn(t, "go", src(body)); err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("%s: a string handed to an int loop variable must be refused as %q; got %v", body, says, err)
		}
	}
	eval.PlantLoopSortsUnchecked = true
	defer func() { eval.PlantLoopSortsUnchecked = false }()
	if _, err := compileOn(t, "go", src(bodies[0])); err != nil && strings.Contains(err.Error(), says) {
		t.Errorf("with the sorts unchecked the rule should not refuse, so the test can see it: %v", err)
	}
}
