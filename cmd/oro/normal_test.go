package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A NORMAL FORM IS THE EVALUATOR'S RESIDUAL, READ BACK IN J (ADR 0212). Each case is a book source and a line of its normal form
// that one rule makes, and the fault that undoes the rule, under which the line is not what oro prints. The rules are the
// reading's (ir/reify.go: where a value stands, ADR 0071 read backwards) and the evaluator's (a choice's laws and commuting
// conversions, the book's 5.9 and 5.10; a fold between pure terms, ADR 0114; η at an arrow).
func TestANormalForm(t *testing.T) {
	type fault struct {
		name string
		on   []*bool
	}
	cases := []struct {
		target, src, want string
		faults            []fault
	}{
		// an effect the program bound stays bound; and an effect written in keeps the residual's order of effects
		{"tutorial", "effects/order.oro", "as_written =\nfn() { a = whisper(2); b = shout(1); h(a, b) }", []fault{
			{"PlantBoundEffectWrittenIn", []*bool{&ir.PlantBoundEffectWrittenIn}}}},
		{"tutorial", "effects/three.oro", "not_moved =\nfn() { a = shout(1); b = whisper(2); h(b, a) }", []fault{
			{"PlantBoundEffectWrittenIn and PlantEffectsReordered", []*bool{&ir.PlantBoundEffectWrittenIn, &ir.PlantEffectsReordered}}}},
		// a pure value used once in one arm is written there
		{"tutorial", "effects/site.oro", "pure_goes_in =\nfn(c) { if c { f(5) } else { 0 } }", []fault{
			{"PlantArmValueBound", []*bool{&ir.PlantArmValueBound}}}},
		// a choice under an application distributes; a choice of functions is a value of staging
		{"tutorial", "choice/moves.oro", "applied =\nfn(c) { if c { f(7) } else { g(7) } }", []fault{
			{"PlantChoiceAppliedWhole and PlantChoiceOfFunctionsRefused", []*bool{&eval.PlantChoiceAppliedWhole,
				&eval.PlantChoiceOfFunctionsRefused}}}},
		// an arm that does something before it gives its function is no value of staging: the application distributes by
		// the tree, written where the choice is applied
		{"tutorial", "!export fn loud(c) { (if c { shout(1); f } else { g })(7) }",
			"loud =\nfn(c) { if c { shout(1); f(7) } else { g(7) } }", []fault{
				{"PlantChoiceAppliedWhole", []*bool{&eval.PlantChoiceAppliedWhole}}}},
		{"tutorial", "fn/hof.oro", "picked_later =\nfn(c) { if c { f(1) } else { g(1) } }", []fault{
			{"PlantChoiceOfFunctionsRefused", []*bool{&eval.PlantChoiceOfFunctionsRefused}}}},
		// a discarded choice is its arms' effects
		{"tutorial", "effects/stmt.oro", "one_armed =\nfn(c) { if c { shout(1); () } else { () }; tick() }", []fault{
			{"PlantDiscardedChoiceJoined", []*bool{&eval.PlantDiscardedChoiceJoined}}}},
		// L1, L2, L3
		{"tutorial", "choice/moves.oro", "same_test_twice =\nfn(c) { if c { f(1) } else { g(2) } }", []fault{
			{"PlantConditionForgotten", []*bool{&eval.PlantConditionForgotten}}}},
		{"tutorial", "choice/laws.oro", "and_true =\nfn(c) { c }", []fault{
			{"PlantChoiceOfTruthKept", []*bool{&eval.PlantChoiceOfTruthKept}}}},
		{"tutorial", "choice/laws.oro", "same_branches =\nfn(c) { f(1) }", []fault{
			{"PlantSameArmsKept", []*bool{&eval.PlantSameArmsKept}}}},
		// a fold is an equation between pure terms: tutorial-sloppy's `*` is no pure primitive
		{"tutorial-sloppy", "effects/sloppy.oro", "literals =\nfn() { 3 * 4 }", []fault{
			{"PlantFoldImpure", []*bool{&eval.PlantFoldImpure}}}},
		// a function is read back at its arrow
		{"tutorial", "fn/value.oro", "make =\nfn() { fn(n) { n * n } }", []fault{
			{"PlantNormalFormNoEta", []*bool{&eval.PlantNormalFormNoEta}}}},
		// an unknown applied is a neutral term, and a constant past the word is its literal: rules with no fault, said here
		{"tutorial", "fn/operator.oro", "a_function =\nfn() { fn(plus) { plus(1, 2) } }", nil},
		{"tutorial", "fn/fold.oro", "too_big =\nfn() { 18446744073709551616 }", nil},
	}
	dir := t.TempDir()
	oro := func(target, src string) string {
		var b bytes.Buffer
		path := "../../docs/book/code/" + src
		if text, ok := strings.CutPrefix(src, "!"); ok { // a program of the test's own
			path = filepath.Join(dir, "p.oro")
			if err := os.WriteFile(path, []byte(text+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if err := stage(&b, "../../targets", path, target, false, "../../lib", true); err != nil {
			b.WriteString("oro: " + err.Error())
		}
		return b.String()
	}
	for _, c := range cases {
		if got := oro(c.target, c.src); !strings.Contains(got, c.want+"\n") {
			t.Errorf("%s on %s: want\n%s\nin\n%s", c.src, c.target, c.want, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range cases {
		for _, f := range c.faults {
			for _, p := range f.on {
				*p = true
			}
			got := oro(c.target, c.src)
			for _, p := range f.on {
				*p = false
			}
			if strings.Contains(got, c.want+"\n") {
				t.Errorf("%s on %s: with %s the line is still\n%s", c.src, c.target, f.name, c.want)
			}
		}
	}
}
