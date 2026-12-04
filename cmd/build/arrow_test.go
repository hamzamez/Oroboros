package main

import (
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/ir"
)

const arrowLaws = "    where (∀ u ∈ Int : ∀ v ∈ Int : c(u, v) == -c(v, u)) &&\n" +
	"          (∀ u ∈ Int : ∀ v ∈ Int : ∀ w ∈ Int : c(u, v) >= 0 && c(v, w) >= 0 ⇒ c(u, w) >= 0)\n"

const max3Src = "use io\n\nfn max3(x ∈ Int, y ∈ Int, z ∈ Int, c ∈ fn(u ∈ Int, v ∈ Int) (Int) pure) (r ∈ Int)\n" +
	arrowLaws +
	"    ensure c(r, x) >= 0 && c(r, y) >= 0 && c(r, z) >= 0\n{\n" +
	"    m = if c(x, y) >= 0 { x } else { y }\n    if c(m, z) >= 0 { m } else { z }\n}\n\n" +
	"export fn main() {\n    io.print_int(max3(3, 7, 5, fn(u, v) { u - v }))\n" +
	"    io.print_int(max3(3, 7, 5, fn(u, v) { v - u }))\n}\n"

const cycleSrc = "use io\n\nfn cyc(a ∈ Int, b ∈ Int, d ∈ Int, c ∈ fn(u ∈ Int, v ∈ Int) (Int) pure) (r ∈ Int)\n" +
	"    where (∀ u ∈ Int : ∀ v ∈ Int : c(u, v) == -c(v, u)) &&\n" +
	"          (∀ u ∈ Int : ∀ v ∈ Int : ∀ w ∈ Int : c(u, v) > 0 && c(v, w) > 0 ⇒ c(u, w) > 0) &&\n" +
	"          c(a, b) > 0 && c(b, d) > 0\n    ensure r < 0\n{\n    c(d, a)\n}\n\n" +
	"export fn main() {\n    io.print_int(cyc(9, 5, 1, fn(u, v) { u - v }))\n}\n"

const pickSrc = "use io\n\nfn pick(x ∈ 0..9, f ∈ fn(u ∈ Int, v ∈ Int) (Int)) (r ∈ Int) ensure r < 10 {\n" +
	"    if f(x, x) > 0 { x } else { 0 }\n}\n\nexport fn main() { io.print_int(pick(7, fn(u, v) { u - 3 })) }\n"

const codomainSrc = "use io\n\nfn twice(x ∈ 0..1000, f ∈ fn(u ∈ Nat) (0..9) pure) (r ∈ 0..18) {\n" +
	"    f(x) + f(x + 1)\n}\n\nexport fn main() {\n    io.print_int(twice(3, fn(u) { u % 10 }))\n}\n"

// A COMPARATOR IS A PURE ARROW (ADR 0178, sorted-research §3.1). A parameter
// whose set is `fn(u ∈ S, v ∈ S) (R) pure` is a function symbol of the logic:
// its applications at equal arguments are one value, a ∀ over its arguments
// is instantiated at every tuple of the sequent's argument terms (Ψ-locality,
// complete for the comparator's laws), and a let of its application is the
// name's meaning. So max3's `ensure` is proven once at the definition from the
// laws (A) and (T) with c uninterpreted, and each call owes the laws for its
// own λ. The three-point cycle is refuted only through (T)'s instance at
// (a, b, d), whose c(a, d) the sequent never held: the instantiation's
// completeness. The codomain, ∀ u ∈ S : f(u) ∈ R, is a sentence of the `where`,
// assumed in the body where u ∈ S and owed at the call. The argument owes
// purity: a λ writing a captured cell, or running an effect, is refused.
// Refusals: the laws dropped, a wrong body, a comparator breaking the law, a
// λ outside the codomain, an unclaimed function. THE PLANTED FAULTS: the
// arrow's purity ignored, a symbol's let unread, the symbol's applications
// opaque, the argument's purity unowed, the claim refused as over an
// unclaimed function, the codomain dropped; each refuses what it proved, or
// accepts what it refused. And a fact over c is shown as J writes it, `c(m,
// z)`, its fault the linear layer's key, `app(c m z)`.
func TestAComparatorIsAPureArrow(t *testing.T) {
	for _, target := range []string{"go", "js", "java", "windows"} {
		if out, err := runOn(t, max3Src, target); err != nil || out != "7 3" {
			t.Errorf("%s: max3: %q, %v; want 7 3", target, out, err)
		}
	}
	for _, c := range []struct{ name, src, want string }{
		{"the cycle", cycleSrc, "-8"},
		{"the codomain", codomainSrc, "7"},
	} {
		if out, err := runOn(t, c.src, "go"); err != nil || out != c.want {
			t.Errorf("%s: %q, %v; want %s", c.name, out, err, c.want)
		}
	}
	refused := []struct{ name, src, says string }{
		{"without transitivity", strings.Replace(max3Src, " &&\n          (∀ u ∈ Int : ∀ v ∈ Int : ∀ w ∈ Int : c(u, v) >= 0 && c(v, w) >= 0 ⇒ c(u, w) >= 0)", "", 1),
			"does not establish its `ensure`"},
		{"a wrong body", strings.Replace(max3Src, "if c(m, z) >= 0 { m } else { z }", "m", 1), "does not establish its `ensure`"},
		{"a comparator breaking the law", strings.Replace(max3Src, "fn(u, v) { v - u }", "fn(u, v) { u }", 1), "max3 requires"},
		{"a λ writing a cell", strings.Replace(strings.Replace(max3Src, "export fn main() {", "export fn main() {\n    var k := 0", 1),
			"fn(u, v) { v - u }", "fn(u, v) { k := k + 1; v - u }", 1), "writes k"},
		{"a λ running an effect", strings.Replace(max3Src, "fn(u, v) { v - u }", "fn(u, v) { io.print_int(u); v - u }", 1), "runs an effect"},
		{"a definition running an effect", strings.Replace(strings.Replace(max3Src, "export fn main() {",
			"fn down(u ∈ Int, v ∈ Int) (Int) { io.print_int(u); v - u }\n\nexport fn main() {", 1),
			"fn(u, v) { v - u }", "down", 1), "runs an effect, down"},
		{"an impure arrow", strings.Replace(max3Src, "(Int) pure) (r ∈ Int)", "(Int)) (r ∈ Int)", 1), "does not establish its `ensure`"},
		// and a fact over c is shown as the program writes it (shownApps)
		{"without the laws", strings.Replace(max3Src, arrowLaws, "", 1), "known: assumed -c(m, z) <= 0|does not establish its `ensure`, c(result, x) >= 0"},
		{"outside the codomain", strings.Replace(codomainSrc, "fn(u) { u % 10 }", "fn(u) { u }", 1), "twice requires ∀ u"},
		{"a codomain over Int", strings.Replace(codomainSrc, "fn(u ∈ Nat)", "fn(u ∈ Int)", 1), "twice requires ∀ u ∈ `Int`"},
	}
	for _, c := range refused {
		if _, err := buildAndRunNoExec(t, c.src, "go"); !says(err, c.says) {
			t.Errorf("%s: want a refusal saying %q, got %v", c.name, c.says, err)
		}
	}
	// A CONSTANT BOUND OVER A PURE ARROW IS THE LOGIC'S, and a false one is
	// refused: before, it was decided by nothing and compiled (the cycle's
	// `ensure r > 0`, printing -8). Over an arrow without `pure`, a claim
	// that does not rest on f's value is the logic's by the IR's route, where
	// an unclaimed function's is refused for having no set (pick).
	falseBound := strings.Replace(cycleSrc, "ensure r < 0", "ensure r > 0", 1)
	if _, err := buildAndRunNoExec(t, falseBound, "go"); err == nil || !strings.Contains(err.Error(), "does not establish its `ensure`") {
		t.Errorf("a false bound over a pure arrow should be refused: %v", err)
	}
	if out, err := runOn(t, pickSrc, "go"); err != nil || out != "7" {
		t.Errorf("a claim over an impure arrow: %q, %v; want 7", out, err)
	}
	defer oldPath()() // the old checker's faults; the evaluator's are TestAPureArrowsArgumentIsAFunction's
	for _, f := range []struct {
		name string
		on   *bool
		src  string
		says string // "" when the fault accepts what is refused
	}{
		{"the arrow's purity ignored", &emit.PlantArrowPurityIgnored, max3Src, "does not establish its `ensure`"},
		{"a symbol's let unread", &emit.PlantSymbolLetsUnread, max3Src, "does not establish its `ensure`"},
		{"the symbol's applications opaque", &emit.PlantUninterpretedOpaque, max3Src, "does not establish its `ensure`"},
		{"the claim refused as over an unclaimed function", &ir.PlantArrowClaimRefused, pickSrc, "no set to decide it over"},
		{"the codomain dropped", &core.PlantArrowCodomainDropped, codomainSrc, "does not establish"},
		{"the argument's purity unowed", &core.PlantArrowArgPurityUnowed, refused[3].src, ""},
		// accepted at its definition, and false where its caller's value is computed
		{"a pure arrow's bounds left to the intervals", &emit.PlantArrowBoundsToIntervals, falseBound, "a proven claim's `where` is false"},
		{"a fact over c shown raw", &emit.PlantAppsShownRaw, strings.Replace(max3Src, arrowLaws, "", 1), "app(c m z)"},
	} {
		*f.on = true
		_, err := buildAndRunNoExec(t, f.src, "go")
		*f.on = false
		switch {
		case f.says == "" && err != nil:
			t.Errorf("%s: the fault should accept what is refused: %v", f.name, err)
		case f.says != "" && (err == nil || !strings.Contains(err.Error(), f.says)):
			t.Errorf("%s: want a refusal saying %q, got %v", f.name, f.says, err)
		}
	}
}
