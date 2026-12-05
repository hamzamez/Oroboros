package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/eval"
)

// AN ENTRY POINT'S `Any` IS A STATED SET (ADR 0206 with ADR 0045; step 5's LOST, stepfive-2026-12-03). `x ∈ Any` claims the
// host's whole set of values, and `x` claims nothing; the core had spelled both `any`, so the evaluator refused the browser's
// `tally(text ∈ Any)` as stating no set. An unstated parameter is now `_` in the core, read as `any` marked Unstated. The two
// faults put each reading back: `Any` read as unstated refuses the first program, and an unstated parameter spelled `any`
// accepts the second.
func TestAnEntryPointsAnyIsAStatedSet(t *testing.T) {
	was := useEval // the switch as this test found it, restored (5(d)(ii))
	useEval = true
	defer func() { useEval = was }()
	dir := t.TempDir()
	gen := func(src string) error {
		f := filepath.Join(dir, "p.oro")
		if err := os.WriteFile(f, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		return run("../../targets", f, "browser", filepath.Join(dir, "o.mjs"), "p", "../../lib", false, "")
	}
	stated, unstated := "export fn f(x ∈ Any) (Any) { x }\n", "export fn f(x) (Any) { x }\n"
	refusal := "states no set"
	if err := gen(stated); err != nil {
		t.Errorf("x ∈ Any: %v", err)
	}
	if err := gen(unstated); err == nil || !strings.Contains(err.Error(), refusal) {
		t.Errorf("x with no set: want ADR 0206's refusal, got %v", err)
	}
	eval.PlantAnyIsUnstated = true
	if err := gen(stated); err == nil {
		t.Errorf("PlantAnyIsUnstated: x ∈ Any is still accepted, so this test cannot see the fault")
	}
	eval.PlantAnyIsUnstated = false
	core.PlantUnstatedParamIsAny = true
	if err := gen(unstated); err != nil && strings.Contains(err.Error(), refusal) {
		t.Errorf("PlantUnstatedParamIsAny: x with no set is still refused by ADR 0206, so this test cannot see the fault")
	}
	core.PlantUnstatedParamIsAny = false
}
