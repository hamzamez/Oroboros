package main

import (
	"strings"
	"testing"

	"oroboros/ir"
)

const mergeNoClaims = "use io\n\n" +
	"fn merge(x ∈ Array(Int), y ∈ Array(Int), c ∈ fn(u ∈ Int, v ∈ Int) (Int) pure) (Array(Int))\n{\n" +
	"    var b := array { 0 : _ ∈ 0..len(x) + len(y) - 1 }\n    loop i = 0, j = 0\n    {\n" +
	"        i < len(x) && j < len(y) && c(x[i], y[j]) <= 0 -> { b[i + j] := x[i]; again(i + 1, j) }\n" +
	"        i < len(x) && j < len(y) -> { b[i + j] := y[j]; again(i, j + 1) }\n" +
	"        i < len(x) -> { b[i + j] := x[i]; again(i + 1, j) }\n" +
	"        j < len(y) -> { b[i + j] := y[j]; again(i, j + 1) }\n" +
	"        else -> b\n    }\n}\n\n" +
	"export fn main() {\n    r = merge(array { 1, 4, 9 }, array { 2, 3, 10, 11 }, fn(u, v) { u - v })\n" +
	"    loop k = 0 {\n        k < len(r) -> { io.print_int(r[k]); again(k + 1) }\n        else -> ()\n    }\n}\n"

// A LOOP'S THRESHOLDS READ A TABLE'S LENGTH (preorder-2026-11-26; ir/interval.go's
// loopThresholds, E_L): a table's fact is a product of its value's interval,
// its length's and its elements', and the loop reads each, so each one's ends
// are thresholds. The merge's i is advanced only under i < len(x), and passed
// through by the arm that advances j, where i ≥ len(x) bounds it from below
// only: [len(x), ∞) sustains itself, so narrowing cannot recover i ≤ len(x),
// and the widening must stop there. THE PLANTED FAULT: the table's value
// interval alone, as before, and the index i + j is past the word.
func TestALoopsThresholdsReadATablesLength(t *testing.T) {
	for _, target := range []string{"go", "js", "java", "windows"} {
		if out, err := runOn(t, mergeNoClaims, target); err != nil || out != "1 2 3 4 9 10 11" {
			t.Errorf("%s: the merge: %q, %v; want 1 2 3 4 9 10 11", target, out, err)
		}
	}
	// the evaluator proves i + j by its claims' prover too, so the intervals' fault does not show there: a witness on its path owed
	defer oldPath()()
	ir.PlantTableEndsUnread = true
	_, err := buildAndRunNoExec(t, mergeNoClaims, "go")
	ir.PlantTableEndsUnread = false
	// its upper end past the word (its lower end the arms' own, 4 since a
	// guard's difference is the zone's, disjuncts-2026-11-27)
	if err == nil || !strings.Contains(err.Error(), "9223372036854775809], which is outside target go's signed word") {
		t.Errorf("the length's ends unread: the index i + j should leave the word: %v", err)
	}
}
