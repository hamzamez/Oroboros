package emit

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
)

// A BARE TYPE NAME RESOLVES LEXICALLY (theories.md §3.4, ADR 0021 item 2):
// the declaring module, then each enclosing module by PATH, then the root —
// on the glued target, with shadowing refused. Every test loads a real layer.

func loadNames(t *testing.T, files map[string]string) (*Target, error) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "x")
	writeTarget(t, dir, "a", `backend go`)
	for name, body := range files {
		writeTarget(t, dir, name, body)
	}
	return LoadTargetLayers("x", []string{filepath.Dir(dir)})
}

func TestABareTypeResolvesInItsOwnModule(t *testing.T) {
	t.Parallel()
	tg, err := loadNames(t, map[string]string{"m": `set error = host "error"
module m {
    set T = host "t"
    fn f(a ∈ T) (T × error) pure { host expr "f(${a})" }
}`})
	if err != nil {
		t.Fatal(err)
	}
	p := tg.Prims.At("m.f")
	if len(p.Args) != 1 || p.Args[0] != "m.T" || len(p.Results) != 2 || p.Results[0] != "m.T" || p.Results[1] != "error" {
		t.Errorf("m.f is %v -> %v; want (m.T) -> (m.T error): a root name stays bare", p.Args, p.Results)
	}
	// AND BY THE OTHER LOADER. LoadTarget (one directory) and LoadTargetLayers
	// each carried a copy of the finishing sequence, and the resolution first
	// went into one of them only.
	dir := filepath.Join(t.TempDir(), "x")
	writeTarget(t, dir, "a", `backend go`)
	writeTarget(t, dir, "m", `module m {
    set T = host "t"
    fn f(a ∈ T) (Int) pure { host expr "f(${a})" }
}`)
	one, err := LoadTarget(dir)
	if err != nil {
		t.Fatal(err)
	}
	if q := one.Prims.At("m.f"); len(q.Args) != 1 || q.Args[0] != "m.T" {
		t.Errorf("LoadTarget left m.f taking %v; want m.T", q.Args)
	}
}

// A COMPANION NAMES ITS TYPE WITHOUT QUALIFICATION — theories.md §3.4's own
// example — and it is the path that encloses, so the flat spelling agrees.
func TestACompanionNamesItsTypeBare(t *testing.T) {
	t.Parallel()
	for _, body := range []string{
		`module m {
    set T = host "t"
    module T {
        fn g(self ∈ T) (Int) pure { host expr "g(${self})" }
    }
}`,
		`module m {
    set T = host "t"
}
module m/T {
    fn g(self ∈ T) (Int) pure { host expr "g(${self})" }
}`,
	} {
		tg, err := loadNames(t, map[string]string{"m": body})
		if err != nil {
			t.Fatal(err)
		}
		if p := tg.Prims.At("m/T.g"); len(p.Args) != 1 || p.Args[0] != "m.T" {
			t.Errorf("m/T.g takes %v; want m.T, found in the enclosing module\n%s", p.Args, body)
		}
	}
}

// RESOLUTION RUNS ON THE GLUED TARGET: the type in one file, its use bare in
// another file of the same module and layer.
func TestResolutionSeesTheWholeTarget(t *testing.T) {
	t.Parallel()
	tg, err := loadNames(t, map[string]string{
		"types": `module m {
    set T = host "t"
}`,
		"sigs": `module m {
    fn f(a ∈ T) (Int) pure { host expr "f(${a})" }
}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	if p := tg.Prims.At("m.f"); len(p.Args) != 1 || p.Args[0] != "m.T" {
		t.Errorf("m.f takes %v; want m.T, declared in another file of the module", p.Args)
	}
}

// A CONSTANT IS A NAME LIKE ANY OTHER: one declared in an enclosing module is
// a range endpoint in its child.
func TestAConstantResolvesThroughAnEnclosingModule(t *testing.T) {
	t.Parallel()
	tg, err := loadNames(t, map[string]string{"m": `module m {
    Max ∈ set { 99 } = host "Max"
    module k {
        fn f(a ∈ 0..Max) (Int) pure { host expr "f(${a})" }
    }
}`})
	if err != nil {
		t.Fatal(err)
	}
	if p := tg.Prims.At("m/k.f"); len(p.Args) != 1 || p.Args[0] != "int 0 99" {
		t.Errorf("m/k.f takes %v; want (int 0 99), Max found in m", p.Args)
	}
}

// TWO SCOPES' DECLARATIONS OF ONE NAME ARE TWO SYMBOLS, AND A BARE USE BOTH GIVE IS REFUSED, naming both (ADR 0218):
// the weakest rule under which a declaration a fragment adds never rebinds a use in silence. m.T and m/k.T load; a bare T
// under k is refused, `m/k`.T under k is k's, and a bare T in a sibling of k, which only m gives, is m's. A root type and a
// module's alike. THE PLANTED FAULT: nearest-wins, under which the bare T under k is k's in silence.
func TestABareNameTwoScopesGiveIsRefused(t *testing.T) {
	src := func(use string) string {
		return `module m {
    set T = host "t"
    module k {
        set T = host "u"
        fn f(a ∈ ` + use + `) (Int) pure { host expr "f(${a})" }
    }
    module j {
        fn g(a ∈ T) (Int) pure { host expr "g(${a})" }
    }
}`
	}
	for _, c := range []struct{ body, want string }{
		{src("T"), "a bare T in m/k is declared by two scopes on its chain, m/k.T and m.T"},
		{`set T = host "t"
module m {
    set T = host "u"
    fn f(a ∈ T) (Int) pure { host expr "f(${a})" }
}`, "a bare T in m is declared by two scopes on its chain, m.T and T"},
	} {
		_, err := loadNames(t, map[string]string{"m": c.body})
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("want a refusal naming %q, got %v\n%s", c.want, err, c.body)
		}
	}
	tg, err := loadNames(t, map[string]string{"m": src("`m/k`.T")})
	if err != nil {
		t.Fatalf("m.T and m/k.T are two symbols, and each use names one: %v", err)
	}
	if p := tg.Prims.At("m/k.f"); len(p.Args) != 1 || p.Args[0] != "m/k.T" {
		t.Errorf("m/k.f takes %v; want m/k.T, as written", p.Args)
	}
	if p := tg.Prims.At("m/j.g"); len(p.Args) != 1 || p.Args[0] != "m.T" {
		t.Errorf("m/j.g takes %v; want m.T, the one scope on its chain that gives T", p.Args)
	}
	if _, err := loadNames(t, map[string]string{"m": `module a {
    set T = host "t"
}
module b {
    set T = host "u"
}`}); err != nil {
		t.Errorf("a.T and b.T are siblings, on no one chain: %v", err)
	}
	core.PlantNearestWins = true
	defer func() { core.PlantNearestWins = false }()
	if _, err := loadNames(t, map[string]string{"m": src("T")}); err != nil {
		t.Errorf("planted (nearest-wins): the bare T under k should be k's in silence, got %v", err)
	}
}

// AN AXIOM'S SUBJECT IS A DECLARED SET (golibdraw-2026-12-09): inside a module the subject is the module's own, so another
// module's type written there names a set nothing declares, and its edge was dropped in silence. Refused, naming the set; the
// same axiom at the file's root loads, its edge there. THE PLANTED FAULT: the subject unchecked, the edge silently gone.
func TestAnAxiomsSubjectIsADeclaredSet(t *testing.T) {
	inside := `module a {
    set T = host "t"
}
module b {
    set I = host "i"
    axiom ` + "`a`" + `.T ⊆ ` + "`b`" + `.I
}`
	if _, err := loadNames(t, map[string]string{"m": inside}); err == nil || !strings.Contains(err.Error(), "no set") {
		t.Errorf("an axiom inside b over a's type: %v; want it refused, its subject b's own and no set", err)
	}
	root := `module a {
    set T = host "t"
}
module b {
    set I = host "i"
}
axiom ` + "`a`" + `.T ⊆ ` + "`b`" + `.I
`
	tg, err := loadNames(t, map[string]string{"m": root})
	if err != nil {
		t.Fatalf("the axiom at the root: %v", err)
	}
	if !tg.Subsumes("a.T", "b.I") {
		t.Errorf("the axiom at the root gives no edge a.T ⊆ b.I: %v", tg.Implements["a.T"])
	}
	PlantAxiomSubjectUnchecked = true
	defer func() { PlantAxiomSubjectUnchecked = false }()
	if _, err := loadNames(t, map[string]string{"m": inside}); err != nil {
		t.Errorf("planted (the subject unchecked): %v, so this test cannot see it", err)
	}
}
