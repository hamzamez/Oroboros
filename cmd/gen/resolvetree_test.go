package gen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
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
