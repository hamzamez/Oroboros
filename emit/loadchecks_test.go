package emit

import (
	"strings"
	"testing"
)

// THE LOADER'S CHECKS OF MEANING, EACH MET (ADR 0220 step 2, loadercensus-2026-12-11): 111 of the loader's 164 refusals were
// reached by no test, 56 of them checks of meaning rather than a form's shape. Step 2 moves the loader's work to phase 0,
// and a check moved untested is a path nothing runs. Each case is a target fragment that meets one check, which must refuse
// it saying why; beside them, a fragment of each loader's kind loads, so the table cannot pass by refusing everything.
func TestTheLoadersChecksOfMeaningAreMet(t *testing.T) {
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
		{"a name realized two ways", "fn a(x ∈ Int, y ∈ Int) (Int) pure { host expr \"${x}+${y}\" }\nfn b(x ∈ Int, y ∈ Int) (Int) pure { host expr \"${x}+${y}\" }\nrealize `+` = a\nrealize `+` = b", "is declared as a| and as b|"},
	} {
		if _, err := loadOne(t, c.body); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: want it refused saying %q, got %v", c.name, c.says, err)
		}
	}
	for _, c := range []struct{ name, decl, says string }{
		{"a C argument of no C type", "    fn F(x ∈ Bool) (Int) { host expr call F(x) }", "argument x's set Bool is no C type"},
		{"a C string without nulfree", "    fn F(s ∈ String) (Int) { host expr call F(s) }", "so it needs `where nulfree(s)`"},
		{"len of what is no byte table", "    fn F(s ∈ String) (0..2^32-1) where nulfree(s) && len(s) <= 2^32-1 { host expr call F(s, len(s)) }", "is a byte table's length"},
		{"kept, of no function and no struct", "    fn F(x ∈ ptr kept) (0..2^32-1) { host expr call F(x) }", "which is no function and no C struct's cell"},
	} {
		if _, err := loadCDecl(t, c.decl); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: want it refused saying %q, got %v", c.name, c.says, err)
		}
	}
}
