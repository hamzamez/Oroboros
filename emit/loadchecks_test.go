package emit

import (
	"github.com/hamzamez/oroboros/planted"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// THE LOADER'S CHECKS OF MEANING, EACH MET (ADR 0220 step 2, loadercensus-2026-12-11): 111 of the loader's 164 refusals were
// reached by no test, 56 of them checks of meaning rather than a form's shape. Step 2 moves the loader's work to phase 0,
// and a check moved untested is a path nothing runs. Each case is a target fragment that meets one check, which must refuse
// it saying why; beside them, a fragment of each loader's kind loads, so the table cannot pass by refusing everything.
func TestTheLoadersChecksOfMeaningAreMet(t *testing.T) {
	planted.Beside(t)
	if _, err := loadOne(t, mod("fn f(a ∈ Array(Int)) (Int) variadic { host expr \"f(${a}...)\" }")); err != nil {
		t.Fatalf("a legal Go-shaped fragment: want it loaded, got %v", err)
	}
	if _, err := loadCDecl(t, "    fn F(s ∈ String) (0..2^32-1) where nulfree(s) { host expr call F(s) }"); err != nil {
		t.Fatalf("a legal C fragment: want it loaded, got %v", err)
	}
	for _, c := range []struct{ name, body, says string }{
		{"a C call on a target with no C", mod("fn F(x ∈ Int) (Int) { host expr call F(x) }"), "only an LLVM target calls"},
		{"comma_ok over a result no Option", mod("fn g() (Int) { host expr \"f()\" comma_ok }"), "so the declared result is Option(E)"},
		{"a static parameter bound twice", mod("fn g(T, T) { fn(x ∈ T) (T) pure { host expr \"${x}\" } }"), "g binds T twice"},
		{"the language's literal", "fn true() (Bool) pure { host expr \"true\" }", "is a literal of the language"},
		{"the language's name", "fn len(x ∈ Int) (Int) pure { host expr \"len(${x})\" }", "len belongs to the language"},
		{"the language's power", "fn `^`(a ∈ Int, b ∈ Int) (Int) pure { host expr \"p\" }", "a target declares `^`, the language's power"},
		{"two imports", mod("fn g() (Int) { host expr \"1\" import \"a\" import \"b\" }"), "has a second `import`"},
		{"no template", mod("fn g() (Int) { host expr \"\" }"), "needs an emission template"},
		{"a variadic whose last is no list", mod("fn f(a ∈ Int) (Int) variadic { host expr \"f(${a}...)\" }"), "its last parameter is the list"},
		{"a variadic with no spread", mod("fn f(a ∈ Array(Int)) (Int) variadic { host expr \"f(${a})\" }"), "its template spreads the list"},
		{"a spread not declared variadic", mod("fn f(a ∈ Array(Int)) (Int) { host expr \"f(${a}...)\" }"), "declare it variadic"},
		{"a callback's count of no naturals", mod("fn f(g ∈ fn(x ∈ Int) (Int) calls -1..2) (Int) { host expr \"f(${g})\" }"), "count is a set of naturals"},
		{"an axiom to no set", mod("set A = host \"a\"\naxiom A ⊆ Nope"), "no set Nope is declared"},
		{"a realization of no declaration", "fn a(x ∈ Int, y ∈ Int) (Int) pure { host expr \"${x}+${y}\" }\nrealize `+` = zzz", "the target declares no zzz"},
		{"a quotient by 2^k by no declaration", "fn a(x ∈ Int, y ∈ Int) (Int) pure { host expr \"${x}+${y}\" }\nrepr shift 31 by a, zzz", "`repr shift 31`: the target declares no zzz"},
		{"a residue of no declaration", "fn a(x ∈ Int, y ∈ Int) (Int) pure { host expr \"${x}+${y}\" }\nrepr wrap 32\nrealize `+` = a wrap zzz", "the target declares no zzz"},
		{"a residue of another width", "fn a(x ∈ Int, y ∈ Int) (Int) pure { host expr \"${x}+${y}\" }\nfn w(x ∈ Int, y ∈ Int) (0..2^32-1) pure { host expr \"${x}+${y}\" }\nrepr wrap 32\nrealize `+` = a wrap w", "the residue at this target's 32 bits is in -2^31..2^31-1, and w declares its result 0..2^32-1"},
		{"Array of two parameters", "set Array(A, B) = host \"x\"", "`set Array(A) = host \"…\"` or"},
		{"a static parameter's bound no set", mod("fn g(T ⊆ 3) { fn(x ∈ T) (T) pure { host expr \"${x}\" } }"), "a static parameter is a name, ranging over every set"},
		{"a claim's binder's set no set", mod("fn f(g ∈ fn(x ∈ \"a\") (Int)) (Int) { host expr \"f(${g})\" }"), "is no set a claim can state"},
		{"a former's parameter no name", mod("set F(3) = host \"x\""), "a former's parameter is a name"},
		{"an axiom that is no bound of a table's length", "axiom ∀ a ∈ Array(A) : len(a) >= 3", "what a target may state today is"},
		{"a word that is gone", "structural foo expr pure", "begins no form of a target file"},
		{"index on one parameter", mod("fn at(v ∈ Array(Int)) (Int) pure index { host expr \"${v}[0]\" }"), "is marked index but does not take a container and an index"},
		{"a segment call over a parameter lent no buffer", mod("fn f(x ∈ Int) () { host stmt \"f(${x})\" segment \"g(${x}, ${x.lo}, ${x.hi})\" }"), "a segment is of a table lent, `inout`"},
		{"a target with no word", "// no-word\nfn g() (Int) { host expr \"1\" }", "does not say what interval its native integers hold exactly"},
		// D's refusal of a target's own definition is the target's: DeclTerms ignored it, and the definition vanished
		// (targetforms-2026-12-11)
		{"a definition D refuses, a binder of a language name", mod("fn g(`if`) { 1 }"), "a binder in g names `if`"},
		{"a name realized two ways", "fn a(x ∈ Int, y ∈ Int) (Int) pure { host expr \"${x}+${y}\" }\nfn b(x ∈ Int, y ∈ Int) (Int) pure { host expr \"${x}+${y}\" }\nrealize `+` = a\nrealize `+` = b", "+ is realized two ways, as `a` and as `b`"},
	} {
		if _, err := loadOne(t, c.body); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: want it refused saying %q, got %v", c.name, c.says, err)
		}
	}
	// and the counts the refusal offers are accepted: `1`, a literal, which had read as no set, and `0..`, which has no top
	// and had been read as a finite range (programnames-2026-12-21)
	offered := func() (refused []string) {
		for _, calls := range []string{"1", "0..1", "0.."} {
			if _, err := loadOne(t, mod("fn f(g ∈ fn(x ∈ Int) (Int) calls "+calls+") (Int) { host expr \"f(${g})\" }")); err != nil {
				refused = append(refused, calls)
			}
		}
		return
	}
	if r := offered(); len(r) > 0 {
		t.Errorf("the counts the refusal offers, refused: %v", r)
	}
	if planted.Due(t) {
		PlantCallsLiteralUnread = true
		r := offered()
		PlantCallsLiteralUnread = false
		if len(r) != 1 || r[0] != "1" {
			t.Errorf("with a literal count unread, refused %v; want calls 1 alone", r)
		}
	}
	// an empty target directory
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadTargetLayers("x", []string{dir}); err == nil || !strings.Contains(err.Error(), "a target directory needs at least one .oro file") {
		t.Errorf("an empty target directory: want it refused, got %v", err)
	}
	for _, c := range []struct{ name, decl, says string }{
		{"a C argument of no C type", "    fn F(x ∈ Bool) (Int) { host expr call F(x) }", "argument x's set Bool is no C type"},
		{"a C string without nulfree", "    fn F(s ∈ String) (Int) { host expr call F(s) }", "so it needs `where nulfree(s)`"},
		{"len of what is no byte table", "    fn F(s ∈ String) (0..2^32-1) where nulfree(s) && len(s) <= 2^32-1 { host expr call F(s, len(s)) }", "is a table of a C type's length"},
		{"a C argument naming no parameter", "    fn F(x ∈ ptr) (0..2^32-1) { host expr call F(y) }", "a C argument names y, which is no parameter"},
		{"a C string constant holding a NUL", "    fn F(x ∈ ptr) (0..2^32-1) { host expr call F(x, \"a\\u{0}b\") }", "a C string constant ends at its first NUL"},
		{"size of nothing", "    fn F(x ∈ ptr) (0..2^32-1) { host expr call F(x, size(z)) }", "size(z) names no parameter and no result"},
		{"ctx of nothing", "    fn F(x ∈ ptr) (0..2^32-1) { host expr call F(x, ctx(z)) }", "ctx(z) names no callback parameter"},
		{"len of nothing", "    fn F(x ∈ ptr) (0..2^32-1) { host expr call F(x, len(z)) }", "len(z) names no parameter"},
		{"a member of a base declared by its arguments", family("call F(a, b)") + "    fn G(a ∈ 0..2^32-1) (0..2^32-1) { host expr call F(a, 7) }", "makes it a member of F's family"},
		{"a member's constant outside the base's set", family("call F") + "    fn G(a ∈ 0..2^32-1) (0..2^32-1) { host expr call F(a, 1099511627776) }", "is not in F's parameter set"},
		{"a member's arity", family("call F") + "    fn G(a ∈ 0..2^32-1) (0..2^32-1) { host expr call F(a, 1, 2) }", "passes 3 C arguments, and F's declaration takes 2"},
		{"kept, of no function and no struct", "    fn F(x ∈ 0..2^32-1 inout) (0..2^32-1) where x ↦ _ { host expr call F(x) }", "which is no function and no C struct's cell"},
	} {
		if _, err := loadCDecl(t, c.decl); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: want it refused saying %q, got %v", c.name, c.says, err)
		}
	}
}

// family is a base C declaration F of two DWORD-sized parameters, its host body `body`: a family's members call it at a
// constant (ADR 0141).
func family(body string) string {
	return "    fn F(a ∈ 0..2^32-1, b ∈ 0..2^32-1) (0..2^32-1) { host expr " + body + " }\n"
}

// AND TWO OF THE MODEL'S OWN, met on a constructed target: a runtime under none of its library directories (ADR 0123), and a
// target with no program layout, which no backend lays out.
func TestTheModelsLayoutChecksAreMet(t *testing.T) {
	t.Parallel()
	tg := &Target{Name: "x", Runtime: "rt/none.ll", LibDirs: []string{t.TempDir()}}
	if _, err := tg.RuntimeText(); err == nil || !strings.Contains(err.Error(), "is under none of its library directories") {
		t.Errorf("a runtime under no library directory: want it refused, got %v", err)
	}
	if err := (&Target{Name: "x", Backend: "nowhere"}).WriteProgram(t.TempDir(), "", "main"); err == nil || !strings.Contains(err.Error(), "has no program layout") {
		t.Errorf("a target no backend lays out: want it refused, got %v", err)
	}
}
