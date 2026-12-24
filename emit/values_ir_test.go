package emit_test

import (
	"regexp"
	"strings"
	"testing"
)

// genOn prints src's exports on target by the compiler that ships (compiledCode); name is the old route's, kept for the callers.
func genOn(t *testing.T, target, src, name string) (string, error) {
	t.Helper()
	return compiledCode(t, target, src)
}

// The half that costs nothing: consumed in the same reduction, the product is
// gone before any backend sees it — which is why it measured 1.01x with zero
// allocations (product-2026-08-19) and why `values` is not a tuple.
func TestValuesVanishesWhenConsumed(t *testing.T) {
	code, err := genOn(t, "go", "fn divmod(a, b) { (a / b, a % b) }\nexport fn f(a ∈ -2^62..2^62, b ∈ 1..1000) (Int) {\n    (q, r) = divmod(a, b)\n    q + r\n}", "f")
	if err != nil {
		t.Fatal(err)
	}
	// Reduced away: a quotient, a remainder and their sum, and one result.
	// (the quotient and the remainder are each read once, so each may be written inside the sum that reads it)
	for _, want := range []string{`\(v\d+ / v\d+\)`, `\(v\d+ % v\d+\)`, `\(\(?v\d+[^\n]* \+ \(?v\d+`, `\) int \{`} {
		if !regexp.MustCompile(want).MatchString(code) {
			t.Errorf("the product must reduce away entirely (%s):\n%s", want, code)
		}
	}
	if strings.Contains(code, "func(") || strings.Contains(code, "struct") {
		t.Errorf("nothing may be built:\n%s", code)
	}
}

// EVERY TARGET IMPLEMENTS IT. This is the test the reverted version could not
// have passed, and it is the rule: a construct promoted to the language works
// on every target and the compiler finds the implementation.
func TestEveryTargetHasMultipleResults(t *testing.T) {
	cases := []struct{ target, src, want string }{
		{"go", "export fn d(a ∈ -2^62..2^62, b ∈ 1..1000) (Int × Int) { (a / b, a % b) }",
			`\(v\d+ int, v\d+ int\) \(int, int\)`},
		{"js", "export fn d(a ∈ -2^40..2^40, b ∈ -2^40..2^40) (Int × Int) { (a + b, a - b) }",
			`return \{f0: \(v\d+ \+ v\d+\), f1: \(v\d+ - v\d+\)\};`},
		{"java", "export fn d(a ∈ -2^62..2^62, b ∈ 1..1000) (Int × Int) { (a / b, a % b) }",
			`return new Tup_long_long\(`},
		{"windows", "export fn d(a ∈ -2^63+1..2^63-1, b ∈ -2^63..2^63-1) (Int × Int) where b != 0 { (a / b, a % b) }",
			`ret \{ i64, i64 \} %`},
	}
	for _, c := range cases {
		code, err := genOn(t, c.target, c.src, "d")
		if err != nil {
			t.Errorf("%s: %v", c.target, err)
			continue
		}
		if !regexp.MustCompile(c.want).MatchString(code) {
			t.Errorf("%s: missing %s:\n%s", c.target, c.want, code)
		}
	}
}

// Java shares one record per result SHAPE rather than generating one per
// function, so two functions returning (int int) do not make two types.
func TestJavaSharesRecordsByShape(t *testing.T) {
	var both string // one program: compiled apart, as they were, each has the one record whatever is shared
	for _, n := range []string{"d", "e"} {
		both += "export fn " + n + "(a ∈ -2^62..2^62, b ∈ 1..1000) (Int × Int) { (a + b, a - b) }\n"
	}
	if _, err := genOn(t, "java", both, "d"); err != nil {
		t.Fatal(err)
	}
	if len(lastOn.Printed().JavaRecords) != 1 {
		t.Errorf("two functions of one shape must share one record, got %d: %v",
			len(lastOn.Printed().JavaRecords), lastOn.Printed().JavaRecords)
	}
}

// The arity is checked against the signature, not guessed from the term. (`Int` here is ℤ at the boundary, ADR 0147.)
func TestResultArityMustMatch(t *testing.T) {
	_, err := genOn(t, "go", `use go
export fn three(a ∈ Int) (Int × Int × Int) { (a, a) }`, "three")
	if err == nil || !strings.Contains(err.Error(), "its header says it answers Int × Int × Int, and its body answers a tuple") {
		t.Errorf("declaring 3 results and producing 2 must be refused, got %v", err)
	}
}

// The disambiguator is the SIGNATURE. `(fn (k) (k a b))` read one way is a
// product and read the other way is a genuine higher-order function; without a
// multi-result signature it stays an escaping closure and stays refused.
func TestWithoutAMultiResultSigItIsStillAClosure(t *testing.T) {
	_, err := genOn(t, "go", `use go
export fn pair(a ∈ Int, b ∈ Int) (Any) { (a, b) }`, "pair")
	// The IR lowers a product natively, so this is an arity mismatch with the
	// one result the signature declares, which is the boundary.
	if err == nil || !strings.Contains(err.Error(), "its header says it answers Any, and its body gives (Int, Int)") {
		t.Errorf("no multi-result sig means no product, got %v", err)
	}
}

// A loop variable that REUSES a parameter's name emitted `let n = n;` inside
// `function f(n)` on JavaScript — a SyntaxError, so the module did not parse at
// all. Go and Java seeded their fresh-name set from the parameters from the
// start; JS did not, and nothing noticed for five months because no program had
// written `(loop ((n n)) …)`. `match` makes it the common case, because a
// scrutinee that is a bare name becomes the loop variable under that name.
func TestLoopMayShadowAParameter(t *testing.T) {
	cases := []struct{ target, src, want string }{
		{"js", "export fn f(n ∈ 0..1000) (Int) { loop n = n, s = 0 { n == 0 -> s; else -> again(n - 1, (s * 3 + n) mod 97) } }",
			`let (v\d+) = (v\d+);`},
		{"go", "export fn f(n ∈ 0..1000) (Int) { loop n = n, s = 0 { n == 0 -> s; else -> again(n - 1, (s * 3 + n) mod 97) } }",
			`var (v\d+) int = (v\d+)`},
		{"java", "export fn f(n ∈ 0..1000) (Int) { loop n = n, s = 0 { n == 0 -> s; else -> again(n - 1, (s * 3 + n) mod 97) } }",
			`(long|int) (v\d+) = (v\d+);`},
	}
	for _, c := range cases {
		code, err := genOn(t, c.target, c.src, "f")
		if err != nil {
			t.Errorf("%s: %v", c.target, err)
			continue
		}
		// The loop variable is its own variable, initialised from the
		// parameter: two different names.
		distinct := false
		for _, m := range regexp.MustCompile(c.want).FindAllStringSubmatch(code, -1) {
			if m[1] != m[2] {
				distinct = true
			}
		}
		if !distinct {
			t.Errorf("%s: a loop variable must not redeclare a parameter; "+
				"wanted %s in:\n%s", c.target, c.want, code)
		}
	}
}

// `match` reaches all four backends through `loop` and needs nothing from any
// of them — the point of desugaring rather than adding a term kind.
func TestMatchReachesEveryBackend(t *testing.T) {
	cases := []struct{ target, src, want string }{
		{"go", "export fn g(s ∈ 0..1, n ∈ 0..1000) (Int) {\n    loop s = s, n = n { s == 0 -> again(1, n - 1); else -> n }\n}", "for "},
		{"js", "export fn g(s ∈ 0..1, n ∈ 0..1000) (Int) {\n    loop s = s, n = n { s == 0 -> again(1, n - 1); else -> n }\n}", "for (;"},
		{"java", "export fn g(s ∈ 0..1, n ∈ 0..1000) (Int) {\n    loop s = s, n = n { s == 0 -> again(1, n - 1); else -> n }\n}", "for (;"},
		{"windows", "export fn g(s ∈ -2^63..2^63-1, n ∈ -2^63+1..2^63-1) (Int) {\n    loop s = s, n = n { s == 0 -> again(1, n - 1); else -> n }\n}", "br label %.head"},
	}
	for _, c := range cases {
		code, err := genOn(t, c.target, c.src, "g")
		if err != nil {
			t.Errorf("%s: %v", c.target, err)
			continue
		}
		if !strings.Contains(code, c.want) {
			t.Errorf("%s: match must reach the backend as a loop:\n%s", c.target, code)
		}
	}
}

// A SUM crossing a boundary, on all four targets. It is the tag/payload product
// (docs/spec/sums.md), so nothing new is emitted anywhere — but a function
// returning a sum returns from SEVERAL PLACES, which the single-leaf multiFunc
// could not express and multiTail now does.
func TestSumCrossesEveryBoundary(t *testing.T) {
	cases := []struct {
		target, src string
		want        []string
	}{
		{"go", "set Result = 'ok(Int) ∪ 'err(Int)\nexport fn d(a ∈ -2^62..2^62, b ∈ 0..1000) (Result) { if b == 0 { 'err(0) } else { 'ok(a / b) } }",
			[]string{`\(int, int\)`, `return 1, 0`, `return 0, \(?v\d+`}}, // the quotient, or written where it is read
		{"js", "set Result = 'ok(Int) ∪ 'err(Int)\nexport fn d(a ∈ -2^40..2^40, b ∈ 0..1000) (Result) { if b == 0 { 'err(0) } else { 'ok(a / b) } }",
			[]string{`return \{f0: 1, f1: 0\};`, `return \{f0: 0, f1: \(\(Math\.trunc\(v\d+ / v\d+\) \+ 0\)\)\};`}},
		{"java", "set Result = 'ok(Int) ∪ 'err(Int)\nexport fn d(a ∈ -2^62..2^62, b ∈ 0..1000) (Result) { if b == 0 { 'err(0) } else { 'ok(a / b) } }",
			[]string{`Tup_long_long`, `return new Tup_long_long\(1, 0\);`}},
		{"windows", "set Result = 'ok(Int) ∪ 'err(Int)\nexport fn d(a ∈ -2^63+1..2^63-1, b ∈ -2^63..2^63-1) (Result) { if b == 0 { 'err(0) } else { 'ok(a / b) } }",
			[]string{`insertvalue \{ i64, i64 \} undef, i64 1, 0`, `insertvalue \{ i64, i64 \} undef, i64 0, 0`}},
	}
	for _, c := range cases {
		code, err := genOn(t, c.target, c.src, "d")
		if err != nil {
			t.Errorf("%s: %v", c.target, err)
			continue
		}
		for _, w := range c.want {
			if !regexp.MustCompile(w).MatchString(code) {
				t.Errorf("%s: missing %s:\n%s", c.target, w, code)
			}
		}
		// No product is BUILT: the tag and the payload are the two results.
		if strings.Contains(code, "struct{") || strings.Contains(code, "interface{") {
			t.Errorf("%s: a sum must not build anything:\n%s", c.target, code)
		}
	}
}
