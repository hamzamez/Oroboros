package gen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// RESOLUTION ON THE TREES IS RESOLUTION ON THE TERMS (frontend-research step 3): each definition of a program, its library
// modules' included, resolves on its declaration tree to the global names its term does (resolveName, the one rule, with a
// clause per binder of the trees). A parameter shadowing a definition of its module is the binder's witness: planted,
// core.PlantTreeParamsUnbound leaves a λ's parameters unbound, and the tree's `twice` resolves to the definition.
func TestResolutionOnTheTreesIsResolutionOnTheTerms(t *testing.T) {
	const src = "use io\nuse m\n\nmodule m {\n    pub fn twice(k ∈ 0..9) (Int) { k * 2 }\n    pub fn g(twice ∈ 0..9) (Int) { twice + 1 }\n}\n\n" +
		"export fn main(n ∈ 0..9) { io.print_int(m.g(n) + m.twice(n)) }\n"
	compare := func(file string) ([]string, int) {
		core.CompareTreeResolution, core.TreeResolutionDiffs = true, nil
		core.TreeResolutionCompared.Zero()
		defer func() { core.CompareTreeResolution = false }()
		out := filepath.Join(t.TempDir(), "p.go")
		if err := run("../../targets", file, "go", out, "", "../../lib", false, ""); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		return core.TreeResolutionDiffs, core.TreeResolutionCompared.Get()
	}
	path := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{path, "../../examples/io/freq.oro", "../../examples/hash/fnv.oro"} {
		diffs, n := compare(file)
		if n == 0 || len(diffs) > 0 {
			t.Errorf("%s: %d definitions compared, differing: %s", file, n, strings.Join(diffs, "; "))
		}
	}
	core.PlantTreeParamsUnbound = true
	diffs, _ := compare(path)
	core.PlantTreeParamsUnbound = false
	if len(diffs) == 0 {
		t.Error("core.PlantTreeParamsUnbound: the shadowing parameter still resolves as bound, so this test cannot see the binder")
	}
}

// THE VALUE OF A SET AND WHAT IS MADE OF A LIFTED FUNCTION (judgeread-2027-01-01): the names in a set's parts are looked up among sets, and `by#λ3#where` is the body of `by#λ3` again. Compared as definitions are, each was a difference with no fault in
// the compiler, and the line that said so was accepted with its program's emission. PLANTED: each compared, which refuses the program, and the differences said and the program taken.
func TestResolutionOnTheTreesOfSetsAndLiftedFunctions(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	const src = "use io\nuse go/net/netip as netip\nuse m\n\nmodule m {\n    fn least(S, u ∈ S, v ∈ S) (Int) { case S { Int -> if u < v { u } else { v }; else -> 0 } }\n" +
		"    pub fn by(S) { fn(u ∈ S, v ∈ S) (Int) { least(S, u, v) } }\n}\n\nset Asked = record { from ∈ netip.Addr, n ∈ 0..9 }\n\n" +
		"export fn main(n ∈ 0..9) { f = m.by(0..9); io.print_int(f(n, 3)) }\n"
	path := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ORO_TREECOMPARE", "1")
	compile := func() error {
		core.TreeResolutionDiffs = nil
		defer func() { core.CompareTreeResolution = false }()
		return Run(Options{Targets: "../../targets", Src: path, Target: "go", Out: filepath.Join(t.TempDir(), "p.go"), Path: "../../lib", Package: "main"})
	}
	if err := compile(); err != nil {
		t.Fatalf("with no fault: %v", err)
	}
	core.PlantSetsAreCompared = true
	sets := compile()
	PlantTreeDiffsSaidAlone = true
	alone := compile()
	PlantTreeDiffsSaidAlone, core.PlantSetsAreCompared = false, false
	if sets == nil || !strings.Contains(sets.Error(), "Asked: term [], tree [go/net/netip.Addr]") {
		t.Errorf("PlantSetsAreCompared: %v", sets)
	}
	if alone != nil {
		t.Errorf("PlantTreeDiffsSaidAlone: refused all the same: %v", alone)
	}
	core.PlantMadeOfLiftedCounted = true
	lifted := compile()
	core.PlantMadeOfLiftedCounted = false
	if lifted == nil || !strings.Contains(lifted.Error(), "m.by: term [m.least m.least], tree [m.least]") {
		t.Errorf("PlantMadeOfLiftedCounted: %v", lifted)
	}
}

// A REFUSAL OF RESOLUTION SAYS WHERE: the definition's tree, resolved by the same rule, refuses at a node with its line, given
// where the refusal is the term's own. Planted: core.PlantRefusalUnlined, and the refusal says no line.
func TestARefusalOfResolutionSaysWhere(t *testing.T) {
	const src = "use io\n\nfn f(n ∈ 0..9) (Int) {\n    a = n + 1\n    m.twice(a)\n}\n\nexport fn main(n ∈ 0..9) { io.print_int(f(n)) }\n"
	path := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	refusal := func() string {
		err := run("../../targets", path, "go", filepath.Join(t.TempDir(), "p.go"), "", "../../lib", false, "")
		if err == nil {
			t.Fatal("m.twice with no `use m` compiled")
		}
		return err.Error()
	}
	if r := refusal(); !strings.Contains(r, "f, line 5: m is not imported") {
		t.Errorf("want the refusal at line 5, got %q", r)
	}
	core.PlantRefusalUnlined = true
	r := refusal()
	core.PlantRefusalUnlined = false
	if strings.Contains(r, "line 5") {
		t.Errorf("core.PlantRefusalUnlined: the refusal still says its line, so this test cannot see it: %q", r)
	}
}
