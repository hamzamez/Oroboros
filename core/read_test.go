package core

import (
	"strings"
	"testing"
)

// core-0 §1.1 — NFC. Without it, `é` as U+00E9 and as e+U+0301 are two
// distinct identifiers that display identically.
func TestNonNFCIsRejected(t *testing.T) {
	if _, err := Read("caf\u0065\u0301 = 1"); err == nil || !strings.Contains(err.Error(), "NFC") {
		t.Fatal("a decomposed é must be rejected")
	}
	if _, err := Read("café = 1"); err != nil {
		t.Errorf("a precomposed é is NFC and must pass: %v", err)
	}
	// A combining mark with no precomposed form is NFC-stable, and rejecting
	// it would break every script that needs one.
	if _, err := Read("q̇x = 1"); err != nil {
		t.Errorf("q + combining dot above has no precomposed form: %v", err)
	}
}

// §1.1 — case is preserved and significant for IDENTITY. What the rule forbids
// is case carrying MEANING, as in Shen's capitals-are-variables or Go's
// capitals-are-exported.
func TestCaseIsSignificantForIdentity(t *testing.T) {
	forms, err := Read("t = f(Xr, xr, XR)")
	if err != nil {
		t.Fatal(err)
	}
	kids := forms[0].Term.Kids
	seen := map[string]bool{}
	for _, k := range kids[1:] {
		seen[k.Name] = true
	}
	if len(seen) != 3 {
		t.Errorf("Xr, xr and XR must be three distinct names, got %d: %v", len(seen), seen)
	}
}

// A repeated binder in ONE abstraction is ill-formed: β substituted parameter
// by parameter, so ((fn (x x) x) 1 2) reduced to 2 and the first argument
// vanished with no way to name it.
func TestDuplicateParameterIsRejected(t *testing.T) {
	if _, err := Read("fn t(x, x) { x }"); err == nil || !strings.Contains(err.Error(), "binds x twice") {
		t.Fatalf("fn t(x, x) must be rejected, got %v", err)
	}
	if _, err := Read("fn t(a, b) { a }"); err != nil {
		t.Errorf("distinct parameters must pass: %v", err)
	}
	// Nested shadowing is two abstractions, and stays legal.
	if _, err := Read("fn t(x) { fn(x) { x } }"); err != nil {
		t.Errorf("nested shadowing must stay legal: %v", err)
	}
}

// A λ'S PARAMETERS ARE BINDERS separated by commas. The reader took any token
// as one, so `fn(m ∈ 0..9) { m }` was a λ of five parameters, `m`, `∈`, `0`,
// `..` and `9`, and failed at its call with an arity no source states
// (jswitch5b). A λ now reads a definition's header (ADR 0051, 0158): a binder
// is a name with an optional set, and a claimed λ is lifted to a definition.
// A mode is a named definition's, and a claimed λ capturing state is refused.
func TestALambdasParametersAreBinders(t *testing.T) {
	for _, src := range []string{"fn t(n) { g = fn(a b) { a }; g(n) }", "fn t(n) { g = fn(1) { n }; g(n) }"} {
		if _, err := Read(src); err == nil || !strings.Contains(err.Error(), "in a λ's parameters") {
			t.Errorf("%s must be refused at its parameters, got %v", src, err)
		}
	}
	for _, src := range []string{"fn t(n) { g = fn(a, b) { a }; g(n, n) }", "fn t(n) { g = fn(m ∈ 0..9) (0..9) where m >= 0 { m }; g(n) }"} {
		if _, err := Read(src); err != nil {
			t.Errorf("%s: a λ's binders with their sets are its parameters: %v", src, err)
		}
	}
	if _, err := Read("fn t(n) { g = fn(m ∈ Int inout) { m }; g(n) }"); err == nil || !strings.Contains(err.Error(), "anonymous λ's parameter m") {
		t.Errorf("a mode on an anonymous λ's parameter must be refused, got %v", err)
	}
	if _, err := Read("fn t() { var n := 0\n    g = fn(x ∈ 0..9) { n := n + x }\n    g(1)\n    n }"); err == nil || !strings.Contains(err.Error(), "captures n, which is state") {
		t.Errorf("a claimed λ capturing a cell must be refused, got %v", err)
	}
	// THE LIFTED DEFINITION: the λ's free variable bound around it, k, a
	// parameter of its definition, keeps its set; the λ is η-expanded at its place
	decls, err := ReadProgram("fn t(k ∈ 0..5) { fn(n ∈ 0..9) (0..14) { n + k }(3) }", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range DeclTerms(decls) {
		got = append(got, f.String())
	}
	all := strings.Join(got, "\n")
	for _, want := range []string{"(def t#λ1 (fn (k n) (+ n k)))", "(sig t#λ1 ((k (int 0 5)) (n (int 0 9))) (int 0 14))", "(fn (n) (t#λ1 k n))"} {
		if !strings.Contains(all, want) {
			t.Errorf("the lifted form should contain %s, got\n%s", want, all)
		}
	}
}

// Name resolution — a separate question from the covering check, and one this
// project had been answering only by accident.
//
//	scope    — is this name bound anywhere at all?  A PROGRAM error.
//	covering — can THIS target provide it?          A portability property.
//
// Three holes came from conflating them: `oro` warned and exited 0, `gen` never
// checked, and a name appearing only in an unreached definition was never
// looked at.
func TestScopeCheck(t *testing.T) {
	env := func(src string) (*Env, []*Term) {
		t.Helper()
		forms, err := Read(src)
		if err != nil {
			t.Fatal(err)
		}
		prog, terms, err := Load(forms)
		if err != nil {
			t.Fatal(err)
		}
		e := &Env{Defs: prog.Defs, Prim: map[string]bool{"add": true},
			Pure: map[string]bool{"add": true}, Rec: map[string]bool{}}
		e.MarkRecursive()
		return e, terms
	}

	e, terms := env("fn t(x) { y }")
	if err := e.CheckProgram(terms); err == nil {
		t.Error("a free variable in a body must be reported")
	}

	// The classic one: a typo in a definition the program never reaches.
	e, terms = env(`fn unused(x) { nope }
t = add(1, 2)`)
	err := e.CheckProgram(terms)
	if err == nil {
		t.Fatal("a typo in an unreached definition must be reported")
	}
	if !strings.Contains(err.Error(), "unused") {
		t.Errorf("the report should name the definition, got %v", err)
	}

	// Parameters, definitions and primitives are all in scope.
	e, terms = env(`fn f(a) { add(a, 1) }
fn t(x) { f(x) }`)
	if err := e.CheckProgram(terms); err != nil {
		t.Errorf("bound names must pass: %v", err)
	}

	// A recursive definition refers to itself, which IS in scope — the two
	// questions are separate, and only the second one rejects it (ADR 0014).
	e, terms = env(`fn loop_forever(n) { loop_forever(n) }
t = loop_forever(1)`)
	if err := e.checkScope(terms); err != nil {
		t.Errorf("a recursive definition is in its own scope: %v", err)
	}
	err = e.CheckProgram(terms)
	if err == nil {
		t.Fatal("recursion must be rejected")
	}
	for _, want := range []string{"loop-forever", "`loop` with `again`", "0014", "0015"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
}

// ADR 0014. Recursion reduces correctly and no backend emits it, so it must
// fail at the earliest honest point rather than at the emitter — `oro` used to
// accept a program `build` refused.
func TestRecursionIsRejected(t *testing.T) {
	load := func(src string, prims ...string) error {
		t.Helper()
		forms, err := Read(src)
		if err != nil {
			t.Fatal(err)
		}
		prog, terms, err := Load(forms)
		if err != nil {
			t.Fatal(err)
		}
		return testEnv(prog, prims...).CheckProgram(terms)
	}

	// Mutual recursion, named in full.
	err := load(`fn even?(n) { odd?(n) }
fn odd?(n) { even?(n) }
t = even?(3)`, "sub")
	if err == nil {
		t.Fatal("mutual recursion must be rejected")
	}
	for _, want := range []string{"even?", "odd?", "mutually recursive", "`loop` with `again`"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
	// It names the construct the language has: fold-range left with the
	// portable layer (portable-2026-09-29), and the message kept it until
	// docs-2026-10-25.
	if strings.Contains(err.Error(), "fold-range") {
		t.Errorf("error %q names fold-range, which the language no longer has", err)
	}

	// An unused recursive definition is still rejected: every definition is
	// checked, which is what turns a typo'd self-reference into an error.
	if err := load(`fn size(v) { size(v) }
t = add(1, 2)`, "add"); err == nil {
		t.Error("an unused recursive definition must be rejected")
	}

	// But NOT when the target provides the name natively: δ never unfolds the
	// definition, so the cycle is unreachable. This is ADR 0002's "compiling
	// up", and rejecting it would break every program built against a target
	// that happens to implement one of the library's functions.
	if err := load(`fn sort(v) { sort(v) }
t = sort(1)`, "sort"); err != nil {
		t.Errorf("a definition the target shadows must not be rejected: %v", err)
	}
}

// A binder must be a SIMPLE name. Binding a qualified one is meaningless — a λ
// cannot bind into a module — and it let a parameter shadow a module-qualified
// primitive, after which reduction applied a number to two arguments.
func TestQualifiedNameCannotBeAParameter(t *testing.T) {
	if _, err := Read("fn t(a.b) { a.b }"); err == nil {
		t.Fatal("fn t(a.b) must be rejected")
	}
	if _, err := Read("fn t(`num/f64`.add) { 1 }"); err == nil {
		t.Fatal("binding a module-qualified name must be rejected")
	}
	// A quoted name is one name, whatever it holds.
	if _, err := Read("fn t(`a/b`) { `a/b` }"); err != nil {
		t.Errorf("a quoted name is one simple name: %v", err)
	}
}

// A definition names a member of THIS module, so `.` cannot appear in it — a
// qualified name in a term always resolves to an import. Before this rule,
// `(def a.b …)` was accepted and no term could ever refer to it.
func TestQualifiedNameCannotBeDefined(t *testing.T) {
	if _, err := Read("fn a.b(n) { n }"); err == nil {
		t.Fatal("fn a.b must be rejected")
	}
	if _, err := Read("fn `a/b`(n) { n }"); err != nil {
		t.Errorf("a quoted name is one simple name: %v", err)
	}
}

// Reduction never opens a binder, so a term captured mid-flight has bound
// variables with no name and prints as `#1.0`. Both errors that carry a term
// reclose it as the stack unwinds, so the message is spelled like the source.
func TestDiagnosticsUnderABinderKeepTheirNames(t *testing.T) {
	forms, err := Read("fn t(n) { fn(a, b) { h(a, b) }(n) }")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	prog, terms, err := Load(forms)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	_, err = Normalize(entryTerm(t, prog, terms), testEnv(prog, "h"), DefaultFuel)
	if err == nil {
		t.Fatal("applying a 2-parameter fn to 1 argument must fail")
	}
	if strings.Contains(err.Error(), "#") {
		t.Errorf("diagnostic leaks the internal representation: %v", err)
	}
	// the application itself, its argument n by the source's name (the
	// export's binder is opened back, not quoted around it)
	for _, want := range []string{"(fn(a, b) { h(a, b) })(n)", "applied to 1 argument"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}

	forms, err = Read("t = fn(n) { fn(a) { a(a) }(fn(a) { a(a) }) }")
	if err != nil {
		t.Fatal(err)
	}
	prog, terms, err = Load(forms)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = Normalize(entryTerm(t, prog, terms), testEnv(prog), DefaultFuel); err == nil {
		t.Fatal("Ω under a binder must exhaust fuel")
	}
	if strings.Contains(err.Error(), "#") {
		t.Errorf("fuel diagnostic leaks the internal representation: %v", err)
	}
}

// def.md §11. A definition the target provides natively is the parasite model
// working — the note exists because the file that decides it is one the program
// never names. It must fire on exactly that collision and nothing else.
func TestShadowedByTargetIsReported(t *testing.T) {
	forms, err := Read(`fn dot(a, b) { mul(a, b) }
fn near(a) { dot(a, a) }`)
	if err != nil {
		t.Fatal(err)
	}
	prog, _, err := Load(forms)
	if err != nil {
		t.Fatal(err)
	}
	if got := testEnv(prog, "mul").Shadowed(); len(got) != 0 {
		t.Errorf("no collision, but reported %v", got)
	}
	e := testEnv(prog, "mul", "dot")
	got := e.Shadowed()
	if len(got) != 1 || got[0] != "dot" {
		t.Fatalf("expected [dot], got %v", got)
	}
	// And the definition really is the one that loses.
	out, err := Normalize(prog.Defs["near"], e, DefaultFuel)
	if err != nil {
		t.Fatal(err)
	}
	if s := out.String(); s != "(fn (a) (dot a a))" {
		t.Errorf("the target's dot must win, got %s", s)
	}
}

// Chapter 3. Four module diagnostics, each of which pointed at the wrong thing.
func TestModuleDiagnostics(t *testing.T) {
	load := func(files map[string]string, src string, prims ...string) error {
		t.Helper()
		forms, err := Read(src)
		if err != nil {
			t.Fatal(err)
		}
		prog, terms, err := LoadWith(forms, snippetResolver(files))
		if err != nil {
			return err
		}
		e := testEnv(prog, prims...)
		e.SetUnresolved(prog.Unresolved)
		return e.CheckProgram(terms)
	}
	geo := "pub fn area(w, h) { mul(w, h) }\nhidden = 1\n"
	files := map[string]string{"geo": geo}

	for _, tc := range []struct{ name, src, want string }{
		// A member that exists but is not `pub`, versus one that does not exist (ADR 0078).
		{"private", `use geo
t = geo.hidden()`, "defines hidden and does not make it `pub`"},
		{"absent", `use geo
t = geo.volume()`, "has no member volume"},
		// The anonymous entry scope printed as `module ""`.
		{"clash", `use geo
use geo/other as geo
t = geo.area(1, 2)`, "the program binds geo to"},
		// A misspelled path is silent at the import and fails on the member,
		// which is the wrong half of the name to look at.
		{"typo", `use gee
t = gee.area(1, 2)`, "matched no file on the search path"},
	} {
		err := load(files, tc.src, "mul")
		if err == nil {
			t.Errorf("%s: expected an error", tc.name)
			continue
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %q does not contain %q", tc.name, err, tc.want)
		}
	}

	// A module the TARGET provides must not get the misspelled-path hint.
	if err := load(files, `use math/trig
t = trig.sin(1)`, "math/trig.sin"); err != nil {
		t.Errorf("a target-provided module must resolve: %v", err)
	}

	// A file is the module its path names (ADR 0064 item 1): it writes no
	// header, so neither a second module in one file nor a header that names
	// another path can be written, which today's notation refused here.
}

// An integer literal is never a FLOAT, whatever its size.
//
// One too large for int64 used to fall through to ParseFloat, so
// `9223372036854775808` silently became a float and the program's type changed
// underneath it — at a threshold ten bits past the portable window and named in
// no specification (docs/spec/data-model.md §1.1). It is now desugared into
// in-window arithmetic instead, and the thing that must not regress is that it
// stays an integer.
func TestOversizedIntegerLiteralIsRefused(t *testing.T) {
	for _, ok := range []string{"0", "-7", "9007199254740991", "9223372036854775807",
		"-9223372036854775808", "1e20", "1.5", "-0.25"} {
		if _, err := ReadTerm(ok); err != nil {
			t.Errorf("%s should read: %v", ok, err)
		}
	}
	// AND ONE PAST int64 IS NO LONGER REFUSED — it desugars into in-window
	// arithmetic (see TestABigLiteralIsAValueBuiltFromSmallOnes). What must not
	// regress is that it is never a FLOAT: the bug this test was written for was
	// `9223372036854775808` falling through to ParseFloat.
	for _, big := range []string{"9223372036854775808", "99999999999999999999",
		"-99999999999999999999"} {
		got, err := ReadTerm(big)
		if err != nil {
			t.Errorf("%s should read as a desugared spine: %v", big, err)
			continue
		}
		if got.Kind == KDec {
			t.Errorf("%s became a float", big)
		}
	}
	// And the ones that DO read are integers, not floats.
	for _, n := range []string{"9007199254740991", "9223372036854775807"} {
		got, err := ReadTerm(n)
		if err != nil {
			t.Fatal(err)
		}
		if got.Kind != KInt {
			t.Errorf("%s read as kind %d, want KInt", n, got.Kind)
		}
	}
}

// THE STEP LIMIT QUOTES ITS REDEX: a reduction with no end is named by the
// outermost application it was inside, Ω itself, where the innermost subterm,
// re-wrapped by its binders, quoted `fn() { fn(k) { k } }`, the identity, a term
// the program never had (the book's chapter 1 §1.13). PlantFuelInnermost quotes
// it again.
func TestTheStepLimitQuotesItsRedex(t *testing.T) {
	omega := "export fn run() { fn(k) { k(k) }(fn(k) { k(k) }) }\n"
	msg := func() string {
		forms, err := Read(omega)
		if err != nil {
			t.Fatal(err)
		}
		p, _, err := Load(forms)
		if err != nil {
			t.Fatal(err)
		}
		_, err = Normalize(p.Defs["run"], testEnv(p), DefaultFuel)
		if err == nil {
			t.Fatal("Ω reduced to a normal form")
		}
		return err.Error()
	}
	if m := msg(); !strings.Contains(m, "k(k)") {
		t.Errorf("the step limit should quote Ω, its redex: %s", m)
	}
	PlantFuelInnermost = true
	m := msg()
	PlantFuelInnermost = false
	if strings.Contains(m, "k(k)") {
		t.Errorf("with the innermost subterm quoted, the message should not show Ω: %s", m)
	}
}

// THE ARITY REFUSAL QUOTES ITS APPLICATION: a function applied to the wrong
// number of arguments is named by the application, opened back through the
// binders it was closed under, so its variables have the source's names. It
// quoted the function alone inside the export's binder, `fn() { fn(a, b) { h(a,
// b) } }`, no term the program has. PlantArityClosed quotes it so again.
func TestTheArityRefusalQuotesItsApplication(t *testing.T) {
	msg := func() string {
		forms, err := Read("export fn run(x) { fn(a, b) { h(a, x) }(1) }\n")
		if err != nil {
			t.Fatal(err)
		}
		p, _, err := Load(forms)
		if err != nil {
			t.Fatal(err)
		}
		_, err = Normalize(p.Defs["run"], testEnv(p, "h"), DefaultFuel)
		if err == nil {
			t.Fatal("a function of two parameters applied to one reduced")
		}
		return err.Error()
	}
	if m := msg(); !strings.Contains(m, "(fn(a, b) { h(a, x) })(1)") || strings.Contains(m, "fn(x) {") {
		t.Errorf("the refusal should quote the application, x by its name: %s", m)
	}
	PlantArityClosed = true
	m := msg()
	PlantArityClosed = false
	if !strings.Contains(m, "fn(x) {") {
		t.Errorf("with the application quoted closed, the export's binder should show: %s", m)
	}
}

// A CHILD MODULE IS A BLOCK OF ITS PARENT'S FILE (ADR 0166, the book's §4.6):
// paths are a tree, a file a node of it, so `module inner { … }` in holder.oro
// is holder/inner, reached by `use holder/inner` whatever else is loaded. A
// path names one module: a file holder/inner.oro beside the block is refused
// from either side. The faults: the block named absolutely, as before (then a
// bare `use inner` works only after `use holder` read the file, the load-order
// dependence the rule removes); the child never looked for in its parent; the
// path both a file and a block, admitted.
func TestAChildModuleIsABlockOfItsParent(t *testing.T) {
	block := map[string]string{"holder": "module inner {\n    pub fn k(u) { u }\n}\n"}
	load := func(src string, files map[string]string) (*Program, error) {
		forms, err := Read(src)
		if err != nil {
			t.Fatal(err)
		}
		p, _, err := LoadWith(forms, snippetResolver(files))
		return p, err
	}
	has := func(p *Program, d string) bool { _, ok := p.Defs[d]; return p != nil && ok }
	const child = "use holder/inner\n\nfn t(u) { inner.k(u) }\n"
	p, err := load(child, block)
	if err != nil || !has(p, "holder/inner.k") {
		t.Fatalf("`use holder/inner` should load the block as holder/inner: %v", err)
	}
	// a bare `use inner` is another module, and the block is not it
	p, err = load("use holder\nuse inner\n\nfn t(u) { inner.k(u) }\n", block)
	if err != nil || has(p, "inner.k") || !has(p, "holder/inner.k") {
		t.Errorf("after `use holder` the block is holder/inner and no module inner: %v", err)
	}
	PlantChildAbsolute = true
	p, err = load("use holder\nuse inner\n\nfn t(u) { inner.k(u) }\n", block)
	PlantChildAbsolute = false
	if err != nil || !has(p, "inner.k") {
		t.Errorf("with the block named absolutely, inner is reachable through holder: the witness cannot fail: %v", err)
	}
	PlantChildUnresolved = true
	p, err = load(child, block)
	PlantChildUnresolved = false
	if err == nil && has(p, "holder/inner.k") {
		t.Errorf("with the parent never read, holder/inner is still found: the case cannot fail")
	}
	both := map[string]string{"holder": block["holder"], "holder/inner": "pub fn k(u) { u * 2 }\n"}
	for _, src := range []string{child, "use holder\n\nfn t(u) { u }\n"} {
		if _, err := load(src, both); err == nil || !strings.Contains(err.Error(), "holder/inner is two modules") {
			t.Errorf("a path that is a file and a block: %v, want it refused naming both", err)
		}
	}
	PlantChildTwiceUnchecked = true
	_, err = load(child, both)
	PlantChildTwiceUnchecked = false
	if err != nil {
		t.Errorf("with the path's two modules unchecked the program is still refused (%v): the case cannot fail", err)
	}
}
