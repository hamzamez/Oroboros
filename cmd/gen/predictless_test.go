package main

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"oroboros/ir"
)

// THE LEVELS NEVER MEET (rho-research §11, rowsonce-2026-12-03, move 5d): the double word's selection after the rung is its
// prediction at the rung's input less what the rung holds in ℤ, E′ = P ∖ Z, value by value through the origins, and nothing made
// since. The proof: the rung's rules close ℤ under every edge of E's (flow forward, need backward, a comparison's pair, a join's
// inputs), so P ∖ Z is closed under E's rules after the rung, hence inside the greatest fixed point E′; and E′'s candidates are
// C ∖ Z, so E′ ⊆ gfp(C) ∖ Z = P ∖ Z. The witness is a program where P ∩ Z is not empty: x·x and x·x + y lie in E by their facts and (x·x + y) / 2⁶² back in the word, and
// y = p / 2⁵⁰ is held in ℤ (p is), so the rung takes the sum by flow and x·x by need. The fault drops need, the theorem's premise.
func TestTheDoubleWordAfterTheRungIsThePredictionLessZ(t *testing.T) {
	defer oldPath()() // the old pipeline's rung, read by its function names: the test goes with it at step 5(e1)
	src := filepath.Join(t.TempDir(), "meet.oro")
	if err := os.WriteFile(src, []byte(`export fn meet(p ∈ 0..2^100, x ∈ 0..2^62) (Nat) {
  y = p / 2^50
  v = x * x
  w = v + y
  w / 2^62
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	type sets struct{ pred, z, got []ir.V }
	trace := func(target string) (sets, error) {
		var out sets
		ir.RhoPredictedE = map[*ir.Func]map[ir.V]bool{}
		ir.RhoTrace = func(stage string, f *ir.Func) {
			pred, ok := ir.RhoPredictedE[f]
			if stage != "words" || !ok {
				return
			}
			delete(ir.RhoPredictedE, f)
			for v := range pred {
				out.pred = append(out.pred, v)
			}
			for v := range ir.Doubles(f) {
				out.got = append(out.got, f.Origin(v)) // −1 for a value made since
			}
			for v := 0; v < f.NV(); v++ {
				if o := f.Origin(ir.V(v)); o >= 0 && f.Types[v] == "big" {
					out.z = append(out.z, o)
				}
			}
		}
		defer func() { ir.RhoTrace, ir.RhoPredictedE = nil, nil }()
		err := run("../../targets", src, target, filepath.Join(t.TempDir(), "o"), "", "../../lib", false, "")
		for _, s := range [][]ir.V{out.pred, out.z, out.got} {
			sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
		}
		return out, err
	}
	less := func(a, b []ir.V) []ir.V {
		in := map[ir.V]bool{}
		for _, v := range b {
			in[v] = true
		}
		var out []ir.V
		for _, v := range a {
			if !in[v] {
				out = append(out, v)
			}
		}
		return out
	}
	same := func(a, b []ir.V) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	}
	for _, target := range []string{"go", "java"} {
		s, err := trace(target)
		if err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		t.Logf("%s: P %v, Z %v, E′ %v", target, s.pred, s.z, s.got)
		if len(s.pred) == len(less(s.pred, s.z)) {
			t.Errorf("%s: P ∩ Z is empty, so the witness shows nothing", target)
		}
		if !same(s.got, less(s.pred, s.z)) {
			t.Errorf("%s: E′ = %v, not P ∖ Z = %v", target, s.got, less(s.pred, s.z))
		}
	}
	ir.PlantRungNeedsNothing = true
	s, err := trace("go")
	ir.PlantRungNeedsNothing = false
	if err == nil && same(s.got, less(s.pred, s.z)) {
		t.Errorf("PlantRungNeedsNothing: E′ = P ∖ Z still (%v), so this test cannot see the fault", s.got)
	}
	t.Logf("PlantRungNeedsNothing: %v; P %v, Z %v, E′ %v", err, s.pred, s.z, s.got)
}
