package emit

import (
	"maps"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A LOAD WALKS THE LIBRARY ONCE for each list of roots, whatever the target glues: the fragments of every name of the chain are of one walk.
// windows reads its own name's and each glued name's, and each was a walk of its own, 17 ms of a small compile apiece (timing-2026-12-12).
func TestALoadWalksTheLibraryOnce(t *testing.T) {
	ForgetLoads() // what another test loaded is walked no more
	was := LibraryWalks.Load()
	tg, err := LoadTargetLayers("windows", []string{"../targets"}, []string{"../lib"})
	if err != nil {
		t.Fatal(err)
	}
	if len(tg.Glue) < 2 {
		t.Fatalf("windows glues %v: too few for the test to see a walk a name", tg.Glue)
	}
	if _, ok := tg.Defs["io"]; !ok {
		t.Error("the library's `provides win32 io` was not read: a glued name's fragments are the gluer's")
	}
	if n := LibraryWalks.Load() - was; n != 1 {
		t.Errorf("want one walk, got %d", n)
	}
}

// namesUnder is every declaration of one module, in a total order, by a scan of every name.
func namesUnder(tg *Target, mod string) []string {
	var out []string
	for n := range tg.Prims.All() {
		// A fallible declaration's raw call is the host's method, under the name
		// it was declared with (retract.go).
		if d, ok := DeclaredName(n); ok {
			n = d
		}
		if strings.HasPrefix(n, mod+".") && !strings.Contains(n[len(mod)+1:], ".") {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return out
}

// TestNamesByModuleIsNamesUnder: the one pass gives what the scan of each module gave, on every module of every target.
func TestNamesByModuleIsNamesUnder(t *testing.T) {
	t.Parallel()
	asked := 0
	for _, name := range []string{"go", "browser", "java", "windows"} {
		tg, err := LoadTargetLayers(name, []string{"../targets"}, []string{"../lib"})
		if err != nil {
			t.Fatal(err)
		}
		by := namesByModule(tg)
		mods := slices.Sorted(maps.Keys(by))
		step := max(len(mods)/300, 1) // the browser's 1,400 and Win32's, each scan a walk of all the target declares
		for i := int(planted.Seed(t) % int64(step)); i < len(mods); i += step {
			mod := mods[i]
			got := by[mod]
			if want := namesUnder(tg, mod); !slices.Equal(got, want) {
				t.Errorf("%s: %s: %v, the scan %v", name, mod, got, want)
			}
			asked++
		}
	}
	if asked < 100 {
		t.Fatalf("only %d modules compared", asked)
	}
}
