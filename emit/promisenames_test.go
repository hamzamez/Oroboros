package emit

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
)

// strayNames are the names in tg's promises, `where` and `ensure`, that nothing binds. A promise that names a function that is not there is loaded, a symbol of nothing: it is never false and never of use, so no program says that it is wrong
// (`ensure FileSet.Base(r) == 1` in go/token, golib3-tools).
func strayNames(tg *Target) map[string]string {
	// the language's, and what the loader writes: a quantifier, a segment, a result by its number
	own := map[string]bool{"..": true, "!=": true, "ne": true, "Int": true, "elems": true, "bytes-of-string": true, "point": true, "pow2": true,
		"hamming.weight": true, "sort.count": true} // of lib/, a logic's function each
	for of, fs := range tg.Defs { // a definition the target makes, as how wide an address is
		for _, f := range fs {
			if f.Name != "" {
				own[of+"."+f.Name] = true
			}
		}
	}
	out := map[string]string{}
	for name, p := range tg.Prims.All() {
		params := map[string]bool{"r": true}
		for _, q := range p.Names {
			params[q] = true
		}
		var walk func(x *core.Term, bound map[string]bool)
		walk = func(x *core.Term, bound map[string]bool) {
			switch x.Kind {
			case core.KName:
				of, _, _ := strings.Cut(strings.TrimSuffix(x.Name, "'"), ".") // a parameter after the call, and its field
				if bound[of] || own[x.Name] || strings.HasPrefix(x.Name, "#") || strings.HasPrefix(x.Name, "result") || core.LanguageSignature[x.Name] {
					return
				}
				if _, ok := tg.Prims.Get(x.Name); !ok {
					out[x.Name] = name
				}
			case core.KApp:
				for _, k := range x.Kids {
					walk(k, bound)
				}
			case core.KFn:
				in := map[string]bool{}
				for k := range bound {
					in[k] = true
				}
				for _, q := range x.Params {
					in[q] = true
				}
				walk(x.Body(), in)
			}
		}
		for _, x := range []*core.Term{p.Where, p.Ensures} {
			if x != nil {
				walk(x, params)
			}
		}
	}
	return out
}

// EVERY NAME A PROMISE SAYS IS BOUND, in every target shipped. The one planted is the go/token's that was found by hand.
func TestEveryNameAPromiseSaysIsBound(t *testing.T) {
	t.Parallel()
	for _, of := range []string{"go", "browser", "windows"} {
		tg, err := LoadTargetLayers(of, []string{"../targets"}, []string{"../lib"})
		if err != nil {
			t.Fatal(err)
		}
		for n, in := range strayNames(tg) {
			t.Errorf("%s: %s's promise names %s, which nothing here binds: write its whole path", of, in, n)
		}
	}
	root := t.TempDir()
	writeTarget(t, filepath.Join(root, "x"), "a", "backend go\nmodule m {\n    pub set S = host \"*S\"\n    pub fn new() (r ∈ S) ensure S.Base(r) == 1 { host expr \"new(S)\" }\n    module S {\n        pub fn Base(s ∈ S) (Int) pure { host expr \"${s}.Base()\" }\n    }\n}\n")
	tg, err := LoadTargetLayers("x", []string{root}, []string{"../lib"})
	if err != nil {
		t.Fatal(err)
	}
	if len(strayNames(tg)) == 0 {
		t.Error("a child module's function named bare: nothing said, so this test sees nothing")
	}
}
