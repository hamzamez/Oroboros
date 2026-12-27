package gen

import (
	"github.com/hamzamez/oroboros/eval"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// THE SURFACE'S PROMISES (docs/book/README.md, plan item 4): what j.md says is
// built and the reader refused, each built and its rule's fault planted; and
// the diagnostics, each in J.

// surfaceGen compiles files["p.oro"] on target with the other files beside it,
// under the repository: the emitted text, or the refusal.
func surfaceGen(t *testing.T, target string, files map[string]string) (string, error) {
	t.Helper()
	dir, err := os.MkdirTemp(".", "surfacetest")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	for n, src := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, n)), 0o755); err != nil { // a file of a folder, a target's or a module's
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, n), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out := filepath.Join(dir, "p.out")
	if err := run("../../targets", filepath.Join(dir, "p.oro"), target, out, "", "../../lib", false, ""); err != nil {
		return "", err
	}
	b, err := os.ReadFile(out)
	return string(b), err
}

func onGo(t *testing.T, src string) (string, error) {
	t.Helper()
	return surfaceGen(t, "go", map[string]string{"p.oro": src})
}

// PREFIX MINUS IS THE ADDITIVE INVERSE (finding 5): −x = 0 − x in the ring ℤ,
// so `-n` reads as `0 - n`. THE PLANTED FAULT reads it as `-` applied to n
// alone, refused for its arity.
func TestPrefixMinusIsTheAdditiveInverse(t *testing.T) {
	const src = "export fn neg(n ∈ 0..100) (Int) { -n }\n"
	if code, err := onGo(t, src); err != nil || !strings.Contains(code, "0 - v0") {
		t.Fatalf("-n: %v\n%s", err, code)
	}
	core.PlantPrefixMinusUnary = true
	defer func() { core.PlantPrefixMinusUnary = false }()
	if _, err := onGo(t, src); err == nil || !strings.Contains(err.Error(), "takes 2 argument(s), given 1") {
		t.Errorf("with -n unary: %v; want its arity refused", err)
	}
}

// A CONSTANT IN A RANGE IS ITS VALUE (finding 13): `cap = 100` is an
// abbreviation, eliminable by unfolding (Padoa), so `0..cap` is the type
// 0..100, a parameter's and a result's. THE PLANTED FAULT leaves cap unfolded:
// `(int 0 cap)` is no type.
func TestAConstantInARangeIsItsValue(t *testing.T) {
	const src = "cap = 100\n\nexport fn small(n ∈ 0..cap) (0..cap) { n }\n"
	if _, err := onGo(t, src); err != nil {
		t.Fatalf("0..cap: %v", err)
	}
	core.PlantConstEndOpaque = true
	defer func() { core.PlantConstEndOpaque = false }()
	if _, err := onGo(t, src); err == nil || !strings.Contains(err.Error(), "is no end of a range") {
		t.Errorf("with cap unfolded nowhere: %v; want 0..cap no type", err)
	}
	core.PlantConstEndOpaque = false
	// and one that is computed of numerals and of other constants, as an end itself may be (finding 334)
	const sum = "k = 3 * 1000\ntop = k + 2^10 - 1\n\nexport fn small(n ∈ 0..top) (0..4023) { n }\n"
	if _, err := onGo(t, sum); err != nil {
		t.Errorf("0..top, top = k + 2^10 - 1: %v", err)
	}
	core.PlantConstOfANumeralOnly = true
	_, err := onGo(t, sum)
	core.PlantConstOfANumeralOnly = false
	if err == nil || !strings.Contains(err.Error(), "is no end of a range") {
		t.Errorf("with constants of one numeral only: %v; want 0..top no end", err)
	}
	// and by a name of two words, which the core spells another way
	const two = "cap_bytes = 100\n\nexport fn small(n ∈ 0..cap_bytes) (0..cap_bytes) { n }\n"
	if _, err := onGo(t, two); err != nil {
		t.Errorf("0..cap_bytes: %v", err)
	}
	core.PlantConstByItsSpelling = true
	defer func() { core.PlantConstByItsSpelling = false }()
	if _, err := onGo(t, two); err == nil || !strings.Contains(err.Error(), "is no end of a range") {
		t.Errorf("with a constant known by its spelling: %v; want 0..cap_bytes no type", err)
	}
}

// A TOP-LEVEL VALUE MAY CLAIM ITS SET (finding 14, j.md §2.2): `cap ∈ 0..100 =
// 64` is the(0..100; 64), decided as a block binder's claim is, so 640 is
// refused. THE PLANTED FAULT refuses the form at the reader.
func TestATopLevelValueMayClaimItsSet(t *testing.T) {
	const ok = "cap ∈ 0..100 = 64\n\nexport fn c() (Int) { cap }\n"
	const bad = "cap ∈ 0..100 = 640\n\nexport fn c() (Int) { cap }\n"
	if code, err := onGo(t, ok); err != nil || !strings.Contains(code, "64") {
		t.Fatalf("cap ∈ 0..100 = 64: %v", err)
	}
	if _, err := onGo(t, bad); err == nil || !strings.Contains(err.Error(), "the claim cap ∈ 0..100 is false") {
		t.Errorf("cap ∈ 0..100 = 640: %v; want the claim refused", err)
	}
	core.PlantTopClaimRefused = true
	defer func() { core.PlantTopClaimRefused = false }()
	if _, err := onGo(t, ok); err == nil || !strings.Contains(err.Error(), "begins no declaration") {
		t.Errorf("with the form unread: %v; want it refused at the reader", err)
	}
}

// A TELESCOPE IS A SEPARATION (finding 9, ADR 0061). `i ∈ 0..len(a)-1` is
// i ∈ 0.. where i <= len(a) - 1, a dependent product's set, and its hull on the
// target, 0..max_len - 1, is the export's representation of i: the word. A call
// outside it is refused by the `where`. THE PLANTED FAULTS: the range kept as
// written, no type; and the open end left open, i held above the word.
func TestATelescopeIsASeparation(t *testing.T) {
	const src = "export fn at(a ∈ Array(-2^63..2^63-1), i ∈ 0..len(a)-1) (Int) { a[i] }\n"
	const call = "fn at(a ∈ Array(Int), i ∈ 0..len(a)-1) (Int) { a[i] }\n\n" +
		"export fn f() (Int) { at(array { 1, 2, 3 }, 3) }\n"
	for _, tg := range []string{"go", "windows"} {
		if code, err := surfaceGen(t, tg, map[string]string{"p.oro": src}); err != nil {
			t.Fatalf("a telescope on %s: %v\n%s", tg, err, code)
		}
	}
	if _, err := onGo(t, call); err == nil || !strings.Contains(err.Error(), "where") {
		t.Errorf("at(a, 3) on a table of three: %v; want the telescope's where refused", err)
	}
	core.PlantTelescopeRefused = true
	_, err := onGo(t, src)
	core.PlantTelescopeRefused = false
	if err == nil || !strings.Contains(err.Error(), "is no end of a range") {
		t.Errorf("with the range as written: %v; want no type", err)
	}
}

// A MODULE FILE MAY HOLD AN UNDERSCORE (finding 16): a path is a file's name,
// kept as written, and its alias an identifier, spelled by σ_J⁻¹ as each
// reference is, so `use zz_b7` reads zz_b7.oro and `zz_b7.k` reaches it. THE
// PLANTED FAULT keeps the alias raw: zz_b7.k reads as zz-b7.k, which nothing
// imports.
func TestAModuleFileMayHoldAnUnderscore(t *testing.T) {
	files := map[string]string{
		"p.oro":     "use zz_b7\n\nexport fn run() (Int) { zz_b7.k() }\n",
		"zz_b7.oro": "pub fn k() (Int) { 7 }\n",
	}
	if code, err := surfaceGen(t, "go", files); err != nil || !strings.Contains(code, "7") {
		t.Fatalf("use zz_b7: %v\n%s", err, code)
	}
	core.PlantAliasRaw = true
	defer func() { core.PlantAliasRaw = false }()
	if _, err := surfaceGen(t, "go", files); err == nil || !strings.Contains(err.Error(), "is not imported") {
		t.Errorf("with the alias raw: %v; want zz_b7 not imported", err)
	}
}

// A TARGET'S MODULE MAY TOO, inside another's declaration: `use t/a_b` and `a_b.W` (windows-2026-12-24, whose drafts wrote `as ab`).
func TestATargetsModuleMayHoldAnUnderscore(t *testing.T) {
	files := map[string]string{
		"p.oro":            "use windows/c\n\nexport fn run() (Int) { c.f(7) }\n",
		"windows/more.oro": "module windows/a_b {\n    pub set W = 0..2^32-1\n}\nmodule windows/c {\n    use windows/a_b\n    pub fn f(n ∈ a_b.W) (r ∈ a_b.W) { host expr call F(n) stdcall lib \"kernel32\" }\n}\n",
	}
	if _, err := surfaceGen(t, "windows", files); err != nil {
		t.Fatalf("a_b.W: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	core.PlantAliasRaw = true
	defer func() { core.PlantAliasRaw = false }()
	if _, err := surfaceGen(t, "windows", files); err == nil || !strings.Contains(err.Error(), "a_b.W") {
		t.Errorf("with the alias raw: %v; want a_b.W unknown", err)
	}
}

// A RULE AT AN EXPORT'S BOUNDARY IS ITS EXTENSION (finding 6, ADR 0115):
// representation is fixed at the boundary (g5 §1), so a rule an export returns
// is the host's array, allocated there. THE PLANTED FAULT leaves the rule as it
// is: refused as never allocated.
func TestARuleAtTheBoundaryIsItsExtension(t *testing.T) {
	t.Parallel()
	const src = "export fn sq(n ∈ 0..100) (Array(Int)) { array { i * i : i ∈ 0..n - 1 } }\n"
	for _, tg := range []string{"go", "js", "java", "windows"} {
		if _, err := surfaceGen(t, tg, map[string]string{"p.oro": src}); err != nil {
			t.Fatalf("a rule returned on %s: %v", tg, err)
		}
	}
}

// A BIG VALUE AT A WORD PARAMETER IS REFUSED IN THE PROGRAM'S TERMS (finding 3):
// a statement's template reads its arguments as an expression's does, so Go's
// map store, a statement whose value parameter is go.Word, demands the word of
// its argument, and fact(30) is refused naming it. THE PLANTED FAULT skips a statement's
// arguments: the verifier's W5 refuses it in its own words.
func TestABigValueAtAWordParameterIsRefusedInTheProgramsTerms(t *testing.T) {
	everyLoopCode(t)
	// a host statement's word parameter: Go's map store `m[k] = v`, v ∈ go.Word
	// (io.print_int took every integer since ADR 0147, and was this test's
	// statement before)
	const src = "use go\n\nfn fact(n ∈ 0..30) (0..) {\n    loop i = 1, acc = 1 {\n        i > n -> acc\n" +
		"        else -> again(i + 1, acc * i)\n    }\n}\n\nexport fn main() {\n    m = go.make_map()\n" +
		"    ignore(go.set_map(m, \"k\", fact(30)))\n}\n"
	if _, err := onGo(t, src); err == nil || !strings.Contains(err.Error(), "argument 3 of go.set_map is held in arbitrary precision") {
		t.Fatalf("set_map(m, k, fact(30)) on Go: %v; want its argument refused, named", err)
	}
	ir.PlantStmtArgsUnasked = true
	defer func() { ir.PlantStmtArgsUnasked = false }()
	if _, err := onGo(t, src); err == nil || !strings.Contains(err.Error(), "W5") {
		t.Errorf("with a statement's arguments unasked: %v; want W5's refusal", err)
	}
}

// THE DIAGNOSTICS IN J (findings 4, 7, 11, 21): each refusal quotes the program
// as J writes it, not the core's terms or a deleted target's name.
func TestTheDiagnosticsAreInJ(t *testing.T) {
	t.Parallel()
	for what, c := range map[string]struct{ src, want, not string }{
		"a write to a value (4)": {"export fn f(n ∈ 0..9) (Int) {\n    x = n\n    x := 5\n    x\n}\n",
			"`:=` writes a `var`", "frozen table"},
		// a payload's range is the variant's parameter since ADR 0247: the claim it owes is said in J
		"a range payload (7)": {"set Shape = 'circle(0..1000) ∪ 'square(0..1000)\nfn area(s ∈ Shape) (Int) { case s { 'circle(r) -> r; 'square(a) -> a } }\n" +
			"export fn a(n ∈ 0..2000) (Int) { area('circle(n)) }\n", "is in 0..1000", "(int 0 1000)"},
		"the closure (7)": {"export fn mk(k ∈ 0..9) (Int) {\n    g = fn(v) { v * k }\n    g(2) + g\n}\n",
			"fn(v) { v * k }", "#1.0"},
		"the overflow hint (7)": {"use go\nexport fn sum(t ∈ Array(go.Word)) (Int) {\n    loop i = 0, acc = 0 {\n" +
			"        i < len(t) -> again(i + 1, go.wadd(acc + t[i], 1))\n        else -> acc\n    }\n}\n", "acc + t[i]", "t(i)"},
		"the step limit (11)": {"export fn t() (Int) { fn(a) { a(a) }(fn(a) { a(a) }) }\n", "fn() {|applying fn(a) { a(a) }", "(fn ()"}, // the old's words, or the evaluator's
		// two strings compare since ADR 0186; two sorts are the refusal now
		"equality (21)": {"export fn eq(a ∈ String, b ∈ 0..9) (Bool) { a == b }\n", "a relation on one sort", "x64"},
	} {
		_, err := onGo(t, c.src)
		if !says(err, c.want) || strings.Contains(err.Error(), c.not) {
			t.Errorf("%s: %v\n  want %q and not %q", what, err, c.want, c.not)
		}
	}
}

// everyLoopCode stages every loop as code for the test (ADR 0217's fuel 0): a witness whose program's loops read only literals,
// and whose subject is what the decision does with such a loop, would otherwise see it run by staging.
func everyLoopCode(t *testing.T) {
	t.Helper()
	was := eval.StaticLoopFuel
	eval.StaticLoopFuel = 0
	t.Cleanup(func() { eval.StaticLoopFuel = was })
}

// A MODULE'S HEADER NAMES ITS OWN VARIANT (the book's finding 335): `pub fn code(l ∈ Light)` beside `pub set Light` is the module's Light whoever uses it, a parameter's, a result's, one of a table's or an option's
// and an arrow's. It was no set once another file used the module, though a record's was and a binder's in the body.
func TestAModulesHeaderNamesItsOwnVariant(t *testing.T) {
	planted.Beside(t)
	files := map[string]string{
		"lights.oro": "pub set Light = 'red ∪ 'green\n\n" +
			"pub fn next(l ∈ Light) (Light) { case l { 'red -> 'green; 'green -> 'red } }\n" +
			"pub fn code(l ∈ Light) (Light × Int) { case l { 'red -> ('green, 0); 'green -> ('red, 1) } }\n" +
			"pub fn both(f ∈ fn(l ∈ Light) (Int) pure) (Int) { f('red) + f('green) }\n" +
			"pub fn twice(k ∈ 0..1) (Int) { (_, n) = code(next(next(if k == 0 { 'red } else { 'green }))); n }\n",
		"p.oro": "use lights\n\nexport fn f(k ∈ 0..1) (Int) { lights.twice(k) * 100 + lights.both(fn(l) { case l { lights.'red -> 5; lights.'green -> 6 } }) }\n",
	}
	for _, tg := range []string{"go", "browser", "java", "windows"} {
		if _, err := surfaceGen(t, tg, files); err != nil {
			t.Errorf("on %s: %v", tg, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	core.PlantHeaderSetUnqualified = true
	_, err := surfaceGen(t, "go", files)
	core.PlantHeaderSetUnqualified = false
	if err == nil || !strings.Contains(err.Error(), "which is no set") {
		t.Errorf("with a header's variant as it is written: %v; want it no set", err)
	}
}

// AN END IS A TERM WHEREVER A HEADER WRITES A SET (core/telescope.go): a result's over the parameters, a table's elements', a component's, and a function's result over its own parameters too. Each is a claim, known where the set is assumed and owed where
// it is claimed. A function's was dropped, neither known nor owed.
func TestAnEndIsATermWhereverASetIsWritten(t *testing.T) {
	planted.Beside(t)
	const apply = "fn app(n ∈ 1..9, m ∈ Nat, g ∈ fn(k ∈ Nat) (0..n - 1) pure) (r ∈ Int) ENSURE { g(m) }\nexport fn f(n ∈ 5..9) (Int) { app(n, 2, fn(k) { ANSWER }) }\n"
	fill := func(ensure, answer string) string {
		return strings.NewReplacer("ENSURE", ensure, "ANSWER", answer).Replace(apply)
	}
	for _, c := range []struct{ src, says string }{
		{"fn g(n ∈ 1..9) (r ∈ 0..n - 1) { n / 2 }\nexport fn f(n ∈ 5..6) (Int) { r = g(n); assert r < n; r }\n", ""},
		{"fn g(n ∈ 1..9) (r ∈ 0..n - 1) { if n < 9 { n } else { 0 } }\nexport fn f(n ∈ 5..6) (Int) { g(n) }\n", "does not establish"},
		{"fn g(n ∈ 1..9, t ∈ Array(0..n - 1)) (r ∈ Int) ensure r < n { if len(t) > 0 { t[0] } else { 0 } }\nexport fn f(n ∈ 5..6) (Int) { g(n, array { 1, 4 }) }\n", ""},
		{"fn g(n ∈ 1..9, t ∈ Array(0..n - 1)) (r ∈ Int) { if len(t) > 0 { t[0] } else { 0 } }\nexport fn f(n ∈ 5..6) (Int) { g(n, array { 1, 6 }) }\n", "g requires t ∈ Array(0..n - 1), which does not hold"},
		{"fn g(n ∈ 1..9) (a ∈ 0..n - 1, t ∈ Array(0..n)) { (n - 1, array { n : _ ∈ 0..3 }) }\nexport fn f(n ∈ 5..6) (Int) { (a, t) = g(n); assert a < n; assert t[2] <= n; t[1] - a }\n", ""},
		{"fn g(n ∈ 1..9) (a ∈ 0..n - 1, t ∈ Array(0..n)) { (n - 1, array { n + 1 : _ ∈ 0..3 }) }\nexport fn f(n ∈ 5..6) (Int) { (a, t) = g(n); a }\n", "does not establish"},
		{fill("ensure r < n", "3"), ""},
		{fill("", "5"), "app requires ∀ k ∈ Nat : g(k) ∈ 0..n - 1, which does not follow here"},
		// each over the function's own parameters, and one over another
		{"fn g(n ∈ 1..9, h ∈ fn(k ∈ 0..n - 1, j ∈ 0..k) (0..k + n) pure) (r ∈ Int) ensure r <= 2 * n - 1 { h(n - 1, 0) }\nexport fn f(n ∈ 5..6) (Int) { g(n, fn(k, j) { k + j }) }\n", ""},
		{"fn g(n ∈ 1..9, h ∈ fn(k ∈ 0..n - 1, j ∈ 0..k) (0..k + n) pure) (r ∈ Int) { h(n - 1, 0) }\nexport fn f(n ∈ 5..6) (Int) { g(n, fn(k, j) { k + n + 1 }) }\n", "h(k, j) ∈ 0..k + n"},
		// and a separation written out
		{"fn app(n ∈ 1..9, m ∈ Nat, g ∈ fn(k ∈ Nat) (set { x ∈ 0..8 : x < n }) pure) (r ∈ Int) ensure r < n { g(m) }\nexport fn f(n ∈ 5..9) (Int) { app(n, 2, fn(k) { 3 }) }\n", ""},
		{"fn g(a ∈ Array(0..9), t ∈ Array(0..len(a) - 1)) (r ∈ Int) { len(t) }\nexport fn f(n ∈ 5..6) (Int) { g(array { 1, 6 }, array { 1 }) }\n", "nothing before it says how large the ends of 0..len(a) - 1 are"},
		// the file's numbers beside a parameter, and a parameter of the same name its own
		{"CAP = 4 * SIDE\nSIDE = 4\nfn g(n ∈ 1..9, i ∈ 0..CAP * n - 1, t ∈ Array(0..CAP * n - 1)) (r ∈ 0..CAP * n - 1) { if len(t) > 0 { t[0] } else { i } }\nexport fn f(n ∈ 5..6) (Int) { g(n, 79, array { 30 }) }\n", ""},
		{"CAP = 16\nfn g(n ∈ 1..9, i ∈ 0..CAP * n - 1) (Int) { i }\nexport fn f(n ∈ 5..6) (Int) { g(n, 80) }\n", "80 <= CAP * n - 1"},
		{"CAP = 16\nfn g(n ∈ 1..9, CAP ∈ 0..3, i ∈ 0..CAP + n) (r ∈ 0..12) { i }\nexport fn f(n ∈ 5..6) (Int) { g(n, 2, 8) }\n", "8 <= 2 + n"},
	} {
		if _, err := onGo(t, c.src); (err == nil) != (c.says == "") || err != nil && !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s\n%v; want %q", c.src, err, c.says)
		}
	}
	if !planted.Due(t) {
		return
	}
	core.PlantArrowSeparationErased = true
	defer func() { core.PlantArrowSeparationErased = false }()
	if _, err := onGo(t, fill("", "5")); err != nil {
		t.Errorf("the function's end dropped, as before: %v; the test sees nothing", err)
	}
	core.PlantFileNumbersUnread = true
	defer func() { core.PlantFileNumbersUnread = false }()
	if _, err := onGo(t, "CAP = 16\nfn g(n ∈ 1..9, i ∈ 0..CAP * n - 1) (Int) { i }\nexport fn f(n ∈ 5..6) (Int) { g(n, 79) }\n"); err == nil {
		t.Error("the file's numbers unread, as before: accepted; the test sees nothing")
	}
}

// A LENT PLACE IS OF ITS SET WHEN IT IS LENT AND WHEN IT IS GIVEN BACK (ADR 0052, 0228): of a set between two numbers both were asked, of a separation the first alone of a table and neither of a number, which was refused.
func TestALentPlaceIsOfItsSetWhenGivenBack(t *testing.T) {
	planted.Beside(t)
	table := func(set, stored string) string {
		return "fn g(n ∈ 1..9, t ∈ Array(" + set + ") inout) () { if len(t) > 0 && n < 9 { t[0] := " + stored + " } }\nexport fn f(n ∈ 5..6) (Int) { var t := array { 0 : _ ∈ 0..3 }; g(n, t); g(n, t); t[0] }\n"
	}
	number := func(set, first, body string) string {
		return "fn g(n ∈ 1..9, x ∈ " + set + " inout) () { " + body + " }\nexport fn f(n ∈ 7..8) (Int) { var x := " + first + "; g(n, x); assert x < n; x }\n"
	}
	const step = "if x + 1 < n { x := x + 1 }"
	for _, c := range []struct{ src, says string }{
		{table("0..n - 1", "n - 1"), ""},
		{table("0..n - 1", "n"), "t' ∈ Array(0..n - 1)"},
		{table("set { x ∈ 0..8 : x < n }", "n"), "t' ∈ Array(set { x ∈ 0..8 : x < n })"},
		{number("0..n - 1", "0", step), ""},
		{number("set { y ∈ 0..9 : y < n }", "0", step), ""},
		{number("set { y ∈ 0..9 : y < n }", "0", "x := n"), "x' ∈ set { y ∈ 0..9 : y < n }"},
		{number("0..n - 1", "8", step), "g requires 8 ∈ 0..n - 1, which does not hold"},
	} {
		if _, err := onGo(t, c.src); (err == nil) != (c.says == "") || err != nil && !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s\n%v; want %q", c.src, err, c.says)
		}
	}
	if !planted.Due(t) {
		return
	}
	core.PlantPlaceLeftAsItIs = true
	defer func() { core.PlantPlaceLeftAsItIs = false }()
	if _, err := onGo(t, strings.Replace(table("0..n - 1", "n"), "g(n, t); g(n, t)", "g(n, t)", 1)); err != nil {
		t.Errorf("asked at the call alone, as before: %v; the test sees nothing", err)
	}
}

// A RESULT'S NAME IS ITS OWN beside a place that is handed back (the wrong answer of ascribed-2026-12-26): `ensure i < 5` was asked of the value before i, and a function that answers 8 was accepted. And a result's set may end at a result before it, and at the parameters.
func TestAResultsNameIsItsOwn(t *testing.T) {
	planted.Beside(t)
	of := func(results, ensure, answer, use string) string {
		return "fn g(n ∈ 1..9, b ∈ Array(0..9) inout) (" + results + ") " + ensure + " { if len(b) > 0 { b[0] := n }; " + answer + " }\nexport fn f(n ∈ 5..6) (Int) { var t := array { 0 : _ ∈ 0..3 }; " + use + " }\n"
	}
	const three = "b' ∈ Array(0..9), c ∈ 0..9, i ∈ 0..9"
	false_ := of(three, "ensure i < 5", "(b, 3, n)", "(u, c, i) = g(8, t); i")
	for _, c := range []struct{ src, says string }{
		{false_, "does not establish its `ensure`, i < 5"},
		{of(three, "ensure c < 5 && i == n", "(b, 3, n)", "(u, c, i) = g(8, t); assert i == 8; c"), ""},
		{of("b' ∈ Array(0..9), c ∈ 1..9", "ensure c <= n", "(b, n)", "(u, c) = g(n, t); assert c <= n; c"), ""},
		{of("c ∈ 1..9, b' ∈ Array(0..9), i ∈ 0..9", "ensure c <= n && i <= c", "(n, b, n - 1)", "(c, u, i) = g(n, t); assert i <= c; c"), ""},
		{of("b' ∈ Array(0..9), c ∈ 1..n, i ∈ 0..c - 1", "", "(b, n, n - 1)", "(u, c, i) = g(n, t); assert i < c; i"), ""},
		{of("b' ∈ Array(0..9), c ∈ 1..n, i ∈ 0..c - 1", "", "(b, n, if n < 9 { n } else { 0 })", "(u, c, i) = g(n, t); i"), "i ∈ 0..c - 1"},
		{of("b' ∈ Array(0..n)", "", "b", "u = g(n, t); u[0]"), "b' ∈ Array(0..n)"},
		{of("i ∈ 0..c - 1, c ∈ 1..n", "", "(0, n)", "(i, c) = g(n, t); i"), "no end of a range"}, // after it, and not before
	} {
		if _, err := onGo(t, c.src); (err == nil) != (c.says == "") || err != nil && !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s\n%v; want %q", c.src, err, c.says)
		}
	}
	if !planted.Due(t) {
		return
	}
	core.PlantHandedBackUncounted = true
	defer func() { core.PlantHandedBackUncounted = false }()
	if _, err := onGo(t, false_); err != nil {
		t.Errorf("the value before it asked, as before: %v; the test sees nothing", err)
	}
}

// AN `ensure` OF SEVERAL CONJUNCTS SAYS THE ONE THAT FAILS, as a call's `where` does, and that it is false where its negation is proven; the results' own sets are in it, in the order they are written.
// A REFUSAL NAMES THE PART THAT FAILS where another of the condition's parts says nothing at the call: one true there, and a function's set at a λ, which the logic holds nothing of. `heap.push` with a number too large said three lines (libowed-2026-12-26).
func TestARefusalNamesThePartThatFails(t *testing.T) {
	planted.Beside(t)
	at := func(where, call string) string {
		return "fn at(n ∈ 1..9, x ∈ Int, f ∈ fn(i ∈ 0..n - 1) (Int)) (Int) where " + where + " { f(0) + x }\nexport fn g(i ∈ 0..200) (Int) { " + call + " }\n"
	}
	one := at("n < 8 && x < 100", "at(3, i, fn(k) { k })")
	for _, c := range []struct{ src, says, not string }{
		{one, "at requires i < 100, which does not follow here", "3 < 8"},
		{at("n < 8 && x >= 0 && x < 100 && x != 50", "at(3, i, fn(k) { k })"), "at requires i < 100, which does not follow here", "i >= 0"},
		{at("n < 8 && x < 300 && x != 50", "at(3, i, fn(k) { k })"), "at requires i != 50, which does not follow here", "300"},
	} {
		if _, err := onGo(t, c.src); err == nil || !strings.Contains(err.Error(), c.says) || strings.Contains(err.Error(), c.not) {
			t.Errorf("%s\n%v; want %q", c.src, err, c.says)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantPartsByCount = true
	defer func() { eval.PlantPartsByCount = false }()
	if _, err := onGo(t, one); err == nil || !strings.Contains(err.Error(), "3 < 8 && i < 100") {
		t.Errorf("by their count, as before: %v; the test sees nothing", err)
	}
}

func TestAnEnsureSaysTheConjunctThatFails(t *testing.T) {
	planted.Beside(t)
	of := func(results, ensure, answer string) string {
		return "fn g(n ∈ 2..9) (" + results + ") " + ensure + " { " + answer + " }\nexport fn f(n ∈ 5..6) (Int) { (a, b) = g(n); a }\n"
	}
	last := of("a ∈ Int, b ∈ Int", "ensure a >= 0 && a + b == n && a <= b", "(n - n / 2, n / 2)")
	for _, c := range []struct{ src, says, not string }{
		{last, "does not establish its `ensure`, a <= b", "a + b == n"},
		{of("a ∈ Int, b ∈ Int", "ensure a <= b && a + b == n", "(n / 2 - 1, n - n / 2)"), "a + b == n, which does not hold", "&&"},
		{of("a ∈ 1..n - 1, b ∈ 1..a", "", "(n / 2, n - n / 2)"), "does not establish its `ensure`, b ∈ 1..a", "a ∈ 1..n - 1"},
	} {
		if _, err := onGo(t, c.src); err == nil || !strings.Contains(err.Error(), c.says) || strings.Contains(err.Error(), c.not) {
			t.Errorf("%s\n%v; want %q", c.src, err, c.says)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantEnsureWhole = true
	defer func() { eval.PlantEnsureWhole = false }()
	if _, err := onGo(t, last); err == nil || !strings.Contains(err.Error(), "a + b == n && a <= b") {
		t.Errorf("said whole, as before: %v; the test sees nothing", err)
	}
}

// AN ARGUMENT LEFT OUT IS COUNTED, before what a declaration states of its arguments is asked: `bstr.copy(t, d)`, whose third bounds the others, was told "n is not bound", a name the program never wrote (2026-12-27).
func TestALeftOutArgumentIsCounted(t *testing.T) {
	planted.Beside(t)
	src := `use windows/bstr
export fn main() () {
    case bstr.of(array { 104, 0 }) { 'some(t) -> { var d := array { 0 : _ ∈ 0..3 }; bstr.copy(t, d) }; 'none -> () }
}
`
	_, err := surfaceGen(t, "windows", map[string]string{"p.oro": src})
	if err == nil || !strings.Contains(err.Error(), "copy takes 3 argument(s), given 2") {
		t.Fatalf("%v; want its arguments counted", err)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantOwedBeforeCounted = true
	defer func() { eval.PlantOwedBeforeCounted = false }()
	if _, err := surfaceGen(t, "windows", map[string]string{"p.oro": src}); err == nil || !strings.Contains(err.Error(), "n is not bound") {
		t.Errorf("with the condition asked first: %v; want it told of n", err)
	}
}
