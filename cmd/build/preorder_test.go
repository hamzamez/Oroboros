package main

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/ir"
)

const antisymLarger = "use io\n\n" +
	"set Antisym(S) = set { c ∈ fn(u ∈ S, v ∈ S) (Int) pure : ∀ u ∈ S : ∀ v ∈ S : c(u, v) == -c(v, u) }\n\n" +
	"fn larger(x ∈ Int, y ∈ Int, c ∈ Antisym(Int)) (r ∈ Int)\n    ensure c(r, x) >= 0 && c(r, y) >= 0\n{\n" +
	"    if c(x, y) >= 0 { x } else { y }\n}\n\n" +
	"export fn main() { io.print_int(larger(3, 7, fn(u, v) { u - v })) }\n"

const preorderMax3 = "use io\nuse order\n\n" +
	"fn max3(x ∈ Int, y ∈ Int, z ∈ Int, c ∈ order.Preorder(Int)) (r ∈ Int)\n" +
	"    ensure c(r, x) >= 0 && c(r, y) >= 0 && c(r, z) >= 0\n{\n" +
	"    m = if c(x, y) >= 0 { x } else { y }\n    if c(m, z) >= 0 { m } else { z }\n}\n\n" +
	"export fn main() {\n    io.print_int(max3(3, 7, 5, fn(u, v) { u - v }))\n" +
	"    io.print_int(max3(3, 7, 5, fn(u, v) { v - u }))\n}\n"

// A SET-VALUED FUNCTION IS AN ABBREVIATION (ADR 0180, j.md §2.2, ADR 0064 item
// 7): `set F(x̄) = e` is unfolded at F(ā), e[ā/x̄] (Padoa: a definition is
// eliminable), by a capture-avoiding substitution; a separation may range
// over an arrow, `set { c ∈ fn(…) pure : φ }`, the comparators obeying φ; and
// a `pub` one is named from a module that uses its own, as `order.Preorder`.
// THE PLANTED FAULTS: the application left as it is, and the imported one not
// read; each leaves a name that is no set.
func TestASetValuedFunctionIsUnfolded(t *testing.T) {
	if out, err := runOn(t, antisymLarger, "go"); err != nil || out != "7" {
		t.Errorf("a local set-valued function: %q, %v; want 7", out, err)
	}
	if _, err := buildAndRunNoExec(t, strings.Replace(antisymLarger, "fn(u, v) { u - v }", "fn(u, v) { u }", 1), "go"); err == nil ||
		!strings.Contains(err.Error(), "larger requires") {
		t.Errorf("a λ breaking the set's law should be refused at the call: %v", err)
	}
	for _, target := range []string{"go", "js", "java", "windows"} {
		if out, err := runOn(t, preorderMax3, target); err != nil || out != "7 3" {
			t.Errorf("%s: max3 over order.Preorder(Int): %q, %v; want 7 3", target, out, err)
		}
	}
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	for _, f := range []struct {
		name string
		on   *bool
		src  string
	}{
		{"the application left as it is", &core.PlantSetFnUnfolded, antisymLarger},
		{"the imported one not read", &core.PlantSetFnsUnimported, preorderMax3},
	} {
		*f.on = true
		_, err := buildAndRunNoExec(t, f.src, "go")
		*f.on = false
		if err == nil {
			t.Errorf("%s: the fault should refuse the program", f.name)
		}
	}
}

// A PREORDER IS READ THROUGH ITS RANK (ADR 0180, preorder-research §1–2). A
// total preorder is the pullback of ℤ's order along a rank, so where c is
// used only against 0, c(s, t) ⋈ 0 is ρ(s) ⋈ ρ(t) and transitivity is ℤ's:
// a chain of sixteen comparisons, whose (T) would be instantiated at 17³
// triples, past the budget, is proven at once. The reading is licensed by a
// proof that c's laws imply a preorder's, φ ⊨ T≲: a comparator promising only
// antisymmetry is no preorder, and its chain of two is refused. THE PLANTED
// FAULTS: no rank reading (the chain refused), and the reading unlicensed (the
// antisymmetric chain accepted, a claim on transitivity never promised).
func TestAPreorderIsReadThroughItsRank(t *testing.T) {
	const n = 17
	var params, where, args []string
	for i := 0; i < n; i++ {
		params = append(params, fmt.Sprintf("a%d ∈ Int", i))
		args = append(args, fmt.Sprint(i))
		if i+1 < n {
			where = append(where, fmt.Sprintf("c(a%d, a%d) <= 0", i, i+1))
		}
	}
	chain := fmt.Sprintf("use io\nuse order\n\nfn chain(%s, c ∈ order.Preorder(Int)) (Int)\n    where %s\n"+
		"    ensure c(a0, a%d) <= 0\n{\n    a0\n}\n\nexport fn main() { io.print_int(chain(%s, fn(u, v) { u - v })) }\n",
		strings.Join(params, ", "), strings.Join(where, " && "), n-1, strings.Join(args, ", "))
	if out, err := runOn(t, chain, "go"); err != nil || out != "0" {
		t.Errorf("a chain of sixteen through the rank: %q, %v; want 0", out, err)
	}
	antisym := "use io\n\n" +
		"set Antisym(S) = set { c ∈ fn(u ∈ S, v ∈ S) (Int) pure : ∀ u ∈ S : ∀ v ∈ S : c(u, v) == -c(v, u) }\n\n" +
		"fn chain3(a ∈ Int, b ∈ Int, d ∈ Int, c ∈ Antisym(Int)) (Int)\n    where c(a, b) <= 0 && c(b, d) <= 0\n" +
		"    ensure c(a, d) <= 0\n{\n    a\n}\n\nexport fn main() { io.print_int(chain3(1, 2, 3, fn(u, v) { u - v })) }\n"
	if _, err := buildAndRunNoExec(t, antisym, "go"); err == nil || !strings.Contains(err.Error(), "does not establish its `ensure`") {
		t.Errorf("antisymmetry alone is no preorder: the chain of two should be refused: %v", err)
	}
	unread, unlicensed := &emit.PlantRankUnread, &emit.PlantRankUnlicensed // each path's own: the old's rewriting, the evaluator's axiom
	if useEval {
		unread, unlicensed = &ir.PlantRankAxiomUnread, &ir.PlantRankLicenseUnproven
	}
	*unread = true
	_, err := buildAndRunNoExec(t, chain, "go")
	*unread = false
	if err == nil {
		t.Error("with no rank reading, the chain of sixteen should pass the budget and be refused")
	}
	*unlicensed = true
	_, err = buildAndRunNoExec(t, antisym, "go")
	*unlicensed = false
	if err != nil {
		t.Errorf("the reading unlicensed: the antisymmetric chain should be accepted, a false proof: %v", err)
	}
}

// THE MERGE IS PROVEN ONCE (examples/logic/merge.oro, preorder-2026-11-26): its
// `ensure`, the result sorted by c, and its invariant decided at the definition
// for every comparator `order.Preorder(Int)` holds, each call owing its
// `where`; a comparator by the last digit keeps ties in the left table's order,
// on every target.
func TestTheMergeIsProvenOnce(t *testing.T) {
	src, err := os.ReadFile("../../examples/logic/merge.oro")
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"go", "js", "java", "windows"} {
		if out, err := runOn(t, string(src), target); err != nil || out != "1 2 3 4 9 10 11 10 21 31 11 2" {
			t.Errorf("%s: the merge: %q, %v; want 1 2 3 4 9 10 11 10 21 31 11 2", target, out, err)
		}
	}
}

// A RANK OVER A RANGE IS GUARDED (ADR 0181, sortensure-research §3): the lemma
// holds of the values in S, so c(s, t) ⋈ 0 is read (s ∈ S ∧ t ∈ S) ⇒ ρ(s) ⋈
// ρ(t) where assumed and s ∈ S ∧ t ∈ S ∧ ρ(s) ⋈ ρ(t) where owed. A chain of
// sixteen over 0..9 is proven at once; a chain through a y in ℤ, where c's laws
// promise nothing, is refused, its claim false of a comparator that is a
// preorder on 0..9 and anything outside it. THE PLANTED FAULTS: the rank over
// ℤ only (the chain past the budget) and no guard (the false chain believed).
func TestARankOverARangeIsGuarded(t *testing.T) {
	const n = 17
	var params, where, args []string
	for i := 0; i < n; i++ {
		params = append(params, fmt.Sprintf("a%d ∈ 0..9", i))
		args = append(args, fmt.Sprint(i%10))
		if i+1 < n {
			where = append(where, fmt.Sprintf("c(a%d, a%d) <= 0", i, i+1))
		}
	}
	chain := fmt.Sprintf("use io\nuse order\n\nfn chain(%s, c ∈ order.Preorder(0..9)) (Int)\n    where %s\n"+
		"    ensure c(a0, a%d) <= 0\n{\n    a0\n}\n\nexport fn main() { io.print_int(chain(%s, fn(u, v) { 0 })) }\n",
		strings.Join(params, ", "), strings.Join(where, " && "), n-1, strings.Join(args, ", "))
	if out, err := runOn(t, chain, "go"); err != nil || out != "0" {
		t.Errorf("a chain of sixteen over 0..9 through the guarded rank: %q, %v; want 0", out, err)
	}
	outside := "use io\nuse order\n\n" +
		"fn through(x ∈ 0..9, y ∈ Int, z ∈ 0..9, c ∈ order.Preorder(0..9)) (Int)\n    where c(x, y) <= 0 && c(y, z) <= 0\n" +
		"    ensure c(x, z) <= 0\n{\n    x\n}\n\nexport fn main() { io.print_int(through(1, 2, 3, fn(u, v) { u - v })) }\n"
	if _, err := buildAndRunNoExec(t, outside, "go"); err == nil || !strings.Contains(err.Error(), "does not establish its `ensure`") {
		t.Errorf("a chain through a value outside S should be refused: %v", err)
	}
	if !useEval { // the old's: its rank over ℤ alone; the evaluator's reads the laws' own domain, and has no such rule to plant
		emit.PlantRankOverZOnly = true
		_, err := buildAndRunNoExec(t, chain, "go")
		emit.PlantRankOverZOnly = false
		if err == nil {
			t.Error("the rank over ℤ only: the chain over 0..9 should pass the budget and be refused")
		}
	}
	unguarded := &emit.PlantRankUnguarded
	if useEval {
		unguarded = &ir.PlantRankUnguardedIR
	}
	*unguarded = true
	_, err := buildAndRunNoExec(t, outside, "go")
	*unguarded = false
	if err != nil {
		t.Errorf("no guard: the chain through y should be believed, a false proof: %v", err)
	}
}
