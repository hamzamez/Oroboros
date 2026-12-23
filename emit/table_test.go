package emit

import (
	"testing"
)

// docs/spec/tables.md, the emitters' half. INDEXING IS APPLICATION, so `(a i)`
// lowers to each host's own indexing and no target declares any of it.

// `(array V)` resolves through ONE declaration per target instead of an entry
// per element type. That enumeration — 54 declarations across four targets —
// is the surface this construct deletes.
func TestArrayTypeIsOneDeclaration(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ target, want string }{
		{"go", "[]float64"},
		{"java", "double[]"},
	} {
		tg, err := LoadTarget("../targets/" + c.target)
		if err != nil {
			t.Fatal(err)
		}
		if got := tg.ty("array f64"); got != c.want {
			t.Errorf("%s: (array f64) is %q, want %q", c.target, got, c.want)
		}
	}
}

// The language's `len` and a host's own `len` are DIFFERENT KEYS, because
// tg.Prims is keyed by the qualified name. `go.len` works on maps and channels
// and stays reachable; the language's works on tables.
func TestLanguageLenDoesNotShadowTheHosts(t *testing.T) {
	t.Parallel()
	tg, err := LoadTarget("../targets/go")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := tg.Prims.Get("len"); !ok {
		t.Error("the language's `len` must be injected")
	}
	if _, ok := tg.Prims.Get("go.len"); !ok {
		t.Error("go.len must still be reachable")
	}
}

// --- THE WRITE SIDE, ADR 0018 -----------------------------------------------

// The allocator is the TARGET's, and a target that declares none is told so —
// which is ADR 0002's division made concrete: `alloc` and `build` are the
// language's, and where the bytes come from is the host's.
func TestATargetWithNoAllocatorIsTold(t *testing.T) {
	t.Parallel()
	tg, err := LoadTarget("../targets/windows")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := tg.findAlloc(); !ok {
		t.Error("windows declares VirtualAlloc and findAlloc must see it")
	}
	bare := &Target{Prims: OverlayOf(map[string]Prim{})}
	if _, ok := bare.findAlloc(); ok {
		t.Error("a target with no allocator must not appear to have one")
	}
}
