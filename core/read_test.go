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
