package emit_test

import (
	"regexp"
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/ir"
	"oroboros/ir/golang"
	"oroboros/ir/java"
	"oroboros/ir/js"
	"oroboros/ir/llvm"
)

func genOn(t *testing.T, target, src, name string) (string, error) {
	t.Helper()
	tg, err := emit.LoadTarget("../targets/" + target)
	if err != nil {
		t.Fatal(err)
	}
	forms, err := core.Read(src)
	if err != nil {
		t.Fatal(err)
	}
	prog, _, err := core.Load(forms)
	if err != nil {
		t.Fatal(err)
	}
	env, err := tg.Env(prog)
	if err != nil {
		t.Fatal(err)
	}
	q := prog.Exports[0]
	nf, err := core.Normalize(prog.Defs[q], env, core.DefaultFuel)
	if err != nil {
		t.Fatal(err)
	}
	switch target {
	case "js":
		return js.FromResidual(tg, name, prog.Sigs[q], nf)
	case "java":
		return java.FromResidual(tg, name, prog.Sigs[q], nf)
	case "windows":
		f, _, err := ir.Entry(tg, name, name, prog.Sigs[q], nf, nil, false, nil)
		if err != nil {
			return "", err
		}
		return llvm.FromFunc(tg, f)
	default:
		return golang.FromResidual(tg, name, prog.Sigs[q], nf)
	}
}

// The half that costs nothing: consumed in the same reduction, the product is
// gone before any backend sees it — which is why it measured 1.01x with zero
// allocations (product-2026-08-19) and why `values` is not a tuple.
func TestValuesVanishesWhenConsumed(t *testing.T) {
	code, err := genOn(t, "go", "use go\nfn divmod(a, b) { (go.`/`(a, b), go.`%`(a, b)) }\nexport fn f(a ∈ Int, b ∈ Int) (Int) where go.`!=`(b, 0) {\n    (q, r) = divmod(a, b)\n    go.`+`(q, r)\n}", "f")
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
		{"go", "use go\nexport fn d(a ∈ Int, b ∈ Int) (Int × Int) where go.`!=`(b, 0) { (go.`/`(a, b), go.`%`(a, b)) }",
			`\(v\d+ int, v\d+ int\) \(int, int\)`},
		{"js", "use js\nexport fn d(a ∈ Any, b ∈ Any) (Any × Any) { (js.`+`(a, b), js.`-`(a, b)) }",
			`return \{f0: \(v\d+ \+ v\d+\), f1: \(v\d+ - v\d+\)\};`},
		{"java", "use java\nexport fn d(a ∈ Int, b ∈ Int) (Int × Int) where java.`!=`(b, 0) { (java.`/`(a, b), java.`%`(a, b)) }",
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
	for k := range emit.JavaRecords {
		delete(emit.JavaRecords, k)
	}
	for _, n := range []string{"d", "e"} {
		if _, err := genOn(t, "java", "use java\nexport fn "+n+"(a ∈ Int, b ∈ Int) (Int × Int) { (java.`+`(a, b), java.`-`(a, b)) }", n); err != nil {
			t.Fatal(err)
		}
	}
	if len(emit.JavaRecords) != 1 {
		t.Errorf("two functions of one shape must share one record, got %d: %v",
			len(emit.JavaRecords), emit.JavaRecords)
	}
}

// The arity is checked against the signature, not guessed from the term.
func TestResultArityMustMatch(t *testing.T) {
	_, err := genOn(t, "go", `use go
export fn three(a ∈ Int) (Int × Int × Int) { (a, a) }`, "three")
	if err == nil || !strings.Contains(err.Error(), "does not produce them") {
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
	if err == nil || !strings.Contains(err.Error(), "does not produce them") {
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
		{"js", "use js\nexport fn f(n ∈ Any) (Any) { loop n = n { js.`===`(n, 0) -> 7; else -> again(js.`-`(n, 1)) } }",
			`let (v\d+) = (v\d+);`},
		{"go", "use go\nexport fn f(n ∈ Int) (Int) { loop n = n { n == 0 -> 7; else -> again(go.`-`(n, 1)) } }",
			`var (v\d+) int = (v\d+)`},
		{"java", "use java\nexport fn f(n ∈ Int) (Int) { loop n = n { n == 0 -> 7; else -> again(java.`-`(n, 1)) } }",
			`long (v\d+) = (v\d+);`},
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
		{"go", "use go\nexport fn g(s ∈ Int, n ∈ Int) (Int) {\n    loop s = s, n = n { s == 0 -> again(1, go.`-`(n, 1)); else -> n }\n}", "for "},
		{"js", "use js\nexport fn g(s ∈ Any, n ∈ Any) (Any) {\n    loop s = s, n = n { s == 0 -> again(1, js.`-`(n, 1)); else -> n }\n}", "for (;"},
		{"java", "use java\nexport fn g(s ∈ Int, n ∈ Int) (Int) {\n    loop s = s, n = n { s == 0 -> again(1, java.`-`(n, 1)); else -> n }\n}", "for (;"},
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
		{"go", "use go\nset Result = 'ok(Int) ∪ 'err(Int)\nexport fn d(a ∈ Int, b ∈ Int) (Result) { if b == 0 { 'err(0) } else { 'ok(go.`/`(a, b)) } }",
			[]string{`\(int, int\)`, `return 1, 0`, `return 0, \(?v\d+`}}, // the quotient, or written where it is read
		{"js", "use js\nset Result = 'ok(Any) ∪ 'err(Any)\nexport fn d(a ∈ Any, b ∈ Any) (Result) { if b == 0 { 'err(0) } else { 'ok(js.`/`(a, b)) } }",
			[]string{`return \{f0: 1, f1: 0\};`, `return \{f0: 0, f1: \(v\d+ / v\d+\)\};`}},
		{"java", "use java\nset Result = 'ok(Int) ∪ 'err(Int)\nexport fn d(a ∈ Int, b ∈ Int) (Result) { if b == 0 { 'err(0) } else { 'ok(java.`/`(a, b)) } }",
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
