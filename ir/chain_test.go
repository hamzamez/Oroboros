package ir

import (
	"github.com/hamzamez/oroboros/planted"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// A POINT'S CHAIN IS A FUNCTION OF THE POINT (release.go's chain): a context fixes the regions' nesting when it is made, so the
// chain is computed once a point and read after. The memo must change nothing ownership decides: every function as ownership leaves
// it, its copies, releases and reuses placed, is the same text with the chain computed at every call. roundtrip (texts, tables,
// its compile 3.68 → 2.13 s) and Catalan's numbers in a map (numerals, a map's table of them). THE PLANTED FAULT is the old way,
// which the comparison runs as its other side; that it changes nothing is what is asked.
func TestAChainIsItsPoints(t *testing.T) {
	cat := program(t, "fn cat(n ∈ 0..40) (Nat) {\n"+
		"    var m := map(64)\n"+
		"    m[0] := 1\n"+
		"    loop j = 1 {\n"+
		"        j > n -> case m[n] { 'some(x) -> x + 1; 'none -> 0 }\n"+
		"        else -> {\n"+
		"            c = loop i = 0, s = 0 {\n"+
		"                i >= j -> s\n"+
		"                else -> again(i + 1, s + case m[i] { 'some(x) -> x; 'none -> 0 } * case m[j - 1 - i] { 'some(x) -> x; 'none -> 0 })\n"+
		"            }\n"+
		"            m[j] := c\n"+
		"            again(j + 1)\n"+
		"        }\n"+
		"    }\n"+
		"}\n"+
		"export fn f(n ∈ 0..40) (0..999999) { cat(n) mod 1000000 }\n")
	// each function as ownership leaves it, by name: the library's numeral functions are built once a process and a key (natmemo,
	// the instance store), so a side sees those it built, and the two are compared where both did, the program's own always
	owned := func(path string) map[string]string {
		var mu sync.Mutex
		texts := map[string]string{}
		was, store := OwnedHook, NoCache
		NoCache = true
		OwnedHook = func(tg *emit.Target, f *Func) {
			mu.Lock()
			defer mu.Unlock()
			texts[f.Name] = strings.Join(funcLines(f, StageP), "\n")
		}
		defer func() { OwnedHook, NoCache = was, store }()
		if err := CompileWhole(path, "windows"); err != nil {
			t.Fatal(err)
		}
		return texts
	}
	// Catalan's in every run; roundtrip, the larger, where the faults are due
	for _, path := range []string{cat, "../examples/io/roundtrip.oro"} {
		memo := owned(path)
		if len(memo) == 0 {
			t.Fatalf("%s: no function reached ownership: the test sees nothing", path)
		}
		PlantChainUnmemoized = true
		each := owned(path)
		PlantChainUnmemoized = false
		var both []string
		for name, text := range memo {
			if other, ok := each[name]; ok {
				both = append(both, name)
				if text != other {
					t.Errorf("%s: %s, as ownership leaves it, differs with the chain memoized", path, name)
				}
			}
		}
		sort.Strings(both)
		own := false
		for _, name := range both {
			own = own || strings.HasPrefix(name, "t-")
		}
		if !own {
			t.Errorf("%s: the program's own functions compared by neither side: %v", path, both)
		}
		if !planted.Due(t) {
			return
		}
	}
}
