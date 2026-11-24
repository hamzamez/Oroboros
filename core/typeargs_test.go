package core

import (
	"reflect"
	"testing"
)

// TYPE ARGUMENTS ON VARIANT TYPES (spec/data.md §5.5.3–§5.5.5).
//
// A declaration `(variant (F T…) (c P)…)` is a type constructor F : Typeⁿ → Type,
// an instance is the substitution σ = [A⃗/T⃗] applied to every payload, and it
// is identified APPLICATIVELY by the declaration and its arguments. Arguments
// are never inferred: inside a program reduction erases every variant, and at a
// boundary the signature writes them, which is the only place one is needed.

func TestAnAppliedTypeHasOneCanonicalSpelling(t *testing.T) {
	for src, want := range map[string]string{
		"(result int string)":         "result(int, string)",
		"(result (option int) int)":   "result(option(int), int)",
		"(result (int 0 255) string)": "result(int 0 255, string)",
		"(int int)":                   "", // `int` is the type language's own head
		"(result (buffer int) int)":   "", // ADR 0020 rule 6
	} {
		term, err := ParseTerm(src)
		if err != nil {
			t.Fatal(err)
		}
		if got := TypeTerm(term); got != want {
			t.Errorf("%s spells %q, want %q", src, got, want)
		}
	}
	// THE AMBIGUITY WITNESS: `(p string)` is a named parameter wherever a
	// parameter list is read, so TypeName, which reads parameter lists, must not
	// take it for `p` applied to `string`. Admitting it there renamed every
	// named parameter and broke every refinement keyed by one.
	if term, _ := ParseTerm("(p string)"); TypeName(term) != "" {
		t.Errorf("TypeName read the named parameter (p string) as an applied type")
	}
	head, args, ok := Applied("result(option(int), int 0 255)")
	if !ok || head != "result" || !reflect.DeepEqual(args, []string{"option(int)", "int 0 255"}) {
		t.Errorf("an argument may itself be applied or contain spaces: %q %q %v", head, args, ok)
	}
	if _, _, ok := Applied("prod(int, int)"); ok {
		t.Error("a tuple is not an applied variant type")
	}
}

// AN INSTANCE AT A BOUNDARY is its tag and its substituted payload — k = 1, the
// representation every existing sum already has, so nothing new is emitted.
func TestAnInstanceAtABoundaryIsItsTagAndItsPayload(t *testing.T) {
	p, err := loadSrc(t, `set Result(T) = 'ok(T) ∪ 'err(T)
fn pick(n ∈ Int) (Result(String)) { 'ok("x") }
fn find(n ∈ Int) (Option(Int)) { 'some(n) }
`)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string][]string{"pick": {"int", "string"}, "find": {"int", "int"}} {
		if got := p.Sigs[name].Results; !reflect.DeepEqual(got, want) {
			t.Errorf("%s returns %v, want %v", name, got, want)
		}
	}
}

func TestTypeArgumentsAreWrittenAndCounted(t *testing.T) {
	decl := "set Result(T, E) = 'ok(T) ∪ 'err(E)\n"
	mustLoadFail(t, decl+"fn f(n ∈ Int) (Result) { 'ok(n) }", "write (result T E) with its arguments")
	mustLoadFail(t, decl+"fn f(n ∈ Int) (Result(Int)) { 'ok(n) }", "takes 2 type arguments, not 1")
	mustLoadFail(t, "fn f(n ∈ Int) (nothing(Int)) { n }",
		"not a parameterised variant type in scope")
	// A SUM AT A PARAMETER (ADR 0165): an entry point's is not built, and a
	// definition's is reduced away with it
	mustLoadFail(t, decl+"export fn g(r ∈ result(Int, Int)) (Int) { 0 }",
		"not built")
	if _, err := loadSrc(t, decl+"fn g(r ∈ result(Int, Int)) (Int) { 0 }"); err != nil {
		t.Errorf("a definition taking a sum: %v, want it loaded", err)
	}
	// k > 1 is Theorem R's encoding: the declaration's slots under the
	// substitution, which stay two when the instance makes them equal.
	for ty, want := range map[string][]string{
		"Result(Int, String)": {"int", "int", "string"},
		"Result(Int, Int)":    {"int", "int", "int"},
		"Result((), Int)":     {"int", "int", "int"}, // 1 is represented by {0} ⊂ int
	} {
		p, err := loadSrc(t, decl+"fn f(n ∈ Int) ("+ty+") { 'ok(n) }")
		if err != nil {
			t.Errorf("%s: %v", ty, err)
			continue
		}
		if got := p.Sigs["f"].Results; !reflect.DeepEqual(got, want) {
			t.Errorf("%s returns %v, want %v", ty, got, want)
		}
	}
}

// §5.5.4, each rule the consequence of one stated elsewhere.
func TestAParameterisedDeclarationIsWellFormed(t *testing.T) {
	mustLoadFail(t, `set R(T, T) = 'ok(T) ∪ 'err(T)`, "declared twice")
	// a parameter spelled as its set is the set, which then contains itself
	mustLoadFail(t, `set R(R) = 'ok(R) ∪ 'err(Int)`, "contains itself")
	// a higher-kinded parameter has no spelling: the grammar refuses it
	mustLoadFail(t, `set R(F(Int)) = 'ok(Int) ∪ 'err(Int)`, "")
	mustLoadFail(t, `set R(T, E) = 'ok(T) ∪ 'err(T)`, "phantom")
	mustLoadFail(t, `set Tree = 'leaf ∪ 'node(Tree)`, "recursive type")
}

// Inside a program the argument is never needed: a parameterised variant reduces
// exactly as an unparameterised one does.
func TestAParameterisedVariantVanishesInsideAProgram(t *testing.T) {
	got := reduceTo(t, "use go\nset Result(T, E) = 'ok(T) ∪ 'err(E)\nfn f(n) {\n    case if go.`>`(n, 0) { 'ok(n) } else { 'err(0) } { 'ok(v) -> go.`+`(v, 1); 'err(e) -> e }\n}", "f")
	if got != "(fn (n) (if (go.> n 0) (go.+ n 1) 0))" {
		t.Errorf("a parameterised variant must leave nothing behind: %s", got)
	}
}
