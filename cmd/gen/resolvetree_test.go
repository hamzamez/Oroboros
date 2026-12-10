package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"oroboros/core"
)

// RESOLUTION ON THE TREES IS RESOLUTION ON THE TERMS (frontend-research step 3): each definition of a program, its library
// modules' included, resolves on its declaration tree to the global names its term does (resolveName, the one rule, with a
// clause per binder of the trees). A parameter shadowing a definition of its module is the binder's witness: planted,
// core.PlantTreeParamsUnbound leaves a λ's parameters unbound, and the tree's `twice` resolves to the definition.
func TestResolutionOnTheTreesIsResolutionOnTheTerms(t *testing.T) {
	const src = "use io\nuse m\n\nmodule m {\n    pub fn twice(k ∈ 0..9) (Int) { k * 2 }\n    pub fn g(twice ∈ 0..9) (Int) { twice + 1 }\n}\n\n" +
		"export fn main(n ∈ 0..9) { io.print_int(m.g(n) + m.twice(n)) }\n"
	compare := func(file string) ([]string, int) {
		core.CompareTreeResolution, core.TreeResolutionDiffs, core.TreeResolutionCompared = true, nil, 0
		defer func() { core.CompareTreeResolution = false }()
		out := filepath.Join(t.TempDir(), "p.go")
		if err := run("../../targets", file, "go", out, "", "../../lib", false, ""); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		return core.TreeResolutionDiffs, core.TreeResolutionCompared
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
