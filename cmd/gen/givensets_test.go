package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
)

// WHAT A HEADER SAYS OF A FUNCTION IT IS GIVEN IS OWED, WHATEVER THE SET (givensets-2026-12-26). `op ∈ fn(a ∈ S) (R)` is id_R ∘ f ∘ id_S: S is owed where the body applies it and R of what it answers. A range of integers was owed, and of every other set, a table, a pair, an option, doubles between two, a set
// with a condition and one that ends at another parameter, nothing was asked: `(Array(0..9))` was given a function that answers 14. THE PLANTED FAULTS: PlantArrowSetsOfRangesAlone, PlantArrowConditionDropped, each as before.
func TestAGivenFunctionsSetsAreOwed(t *testing.T) {
	const sets = "set Unit = set { y ∈ F64 : 0.0 <= y && y <= 1.0 }\nset Even = set { y ∈ 0..100 : y mod 2 == 0 }\n"
	src := func(op, body, call string) map[string]string {
		return map[string]string{"p.oro": sets + "fn once(a ∈ Array(0..9), op ∈ " + op + ", x ∈ 0..9, d ∈ Unit) (Bool) { " + body + " }\nexport fn f(t ∈ Array(0..9), x ∈ 0..9, d ∈ Unit) (Bool) { once(t, " + call + ", x, d) }\n"}
	}
	cases := []struct {
		name, op         string
		wrong, call      string
		right, rightCall string
		want             string
		conditions       bool
	}{
		{"a table answered", "fn(k ∈ 0..9) (Array(0..9)) pure", "op(x)[0] == 3", "fn(k) { array { k + 5, 1 } }", "op(x)[0] == 3", "fn(k) { array { k, 1 } }", "Array(0..9), which is not proven here", false},
		{"a pair answered", "fn(k ∈ 0..9) ((0..9, 0..9)) pure", "(p, q) = op(x); p == q", "fn(k) { (k + 5, 1) }", "(p, q) = op(x); p == q", "fn(k) { (k, 1) }", "is in 0..9, which is not proven here", false},
		{"an option answered", "fn(k ∈ 0..9) (Option(0..9)) pure", "case op(x) { 'some(v) -> v == 3; 'none -> false }", "fn(k) { if k > 2 { 'some(k + 5) } else { 'none } }", "case op(x) { 'some(v) -> v == 3; 'none -> false }", "fn(k) { if k > 2 { 'some(k) } else { 'none } }", "is in 0..9, which is not proven here", false},
		{"doubles answered", "fn(u ∈ Unit, v ∈ Unit) (Unit) pure", "op(d, d) <= 0.5", "fn(u, v) { round(F64, u + v) }", "op(d, d) <= 0.5", "fn(u, v) { round(F64, u * v) }", "it is in [0, 2]", false},
		{"a table given", "fn(b ∈ Array(0..9)) (Int) pure", "op(array { x + 5, 1 }) == 3", "fn(b) { b[0] }", "op(array { x, 1 }) == 3", "fn(b) { b[0] }", "Array(0..9), which is not proven here", false},
		{"an option given", "fn(b ∈ Option(0..9)) (Int) pure", "op('some(x + 5)) == 3", "fn(b) { case b { 'some(v) -> v; 'none -> 0 } }", "op('some(x)) == 3", "fn(b) { case b { 'some(v) -> v; 'none -> 0 } }", "is in 0..9, which is not proven here", false},
		{"doubles given", "fn(u ∈ Unit) (Bool) pure", "op(round(F64, d + d))", "fn(u) { u <= 0.5 }", "op(round(F64, d * d))", "fn(u) { u <= 0.5 }", "it is in [0, 2]", false},
		{"a condition", "fn(e ∈ Even) (Int) pure", "op(x) == 3", "fn(e) { e / 2 }", "op(2 * x) == 3", "fn(e) { e / 2 }", "is applied where its header says", true},
		{"an end at another parameter", "fn(i ∈ 0..len(a) - 1) (Int) pure", "op(len(a)) == 3", "fn(i) { i }", "if x < len(a) { op(x) == 3 } else { false }", "fn(i) { i }", "is applied where its header says", true},
	}
	for _, target := range []string{"go", "windows"} {
		for _, c := range cases {
			if _, err := surfaceGen(t, target, src(c.op, c.right, c.rightCall)); err != nil {
				t.Errorf("%s, %s: a right program refused: %v", target, c.name, err)
			}
			if _, err := surfaceGen(t, target, src(c.op, c.wrong, c.call)); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("%s, %s: want a refusal saying %q, got %v", target, c.name, c.want, err)
			}
		}
	}
	for _, c := range cases {
		fault := &eval.PlantArrowSetsOfRangesAlone
		if c.conditions {
			fault = &core.PlantArrowConditionDropped
		}
		planting(t, []*bool{fault}, func() {
			if _, err := surfaceGen(t, "go", src(c.op, c.wrong, c.call)); err != nil {
				t.Errorf("%s: with the fault, want it accepted as before, got %v", c.name, err)
			}
		})
	}
}
