package emit_test

import (
	"regexp"
	"strings"
	"testing"
)

// These are the Go backend's tests, of the IR's Go printer (irstep4a-2026-09-26),
// each program printed by the compiler that ships (compiledCode). Four were
// retired with the term backend, each for a stated reason:
//   - TestEmitDot and the portable layer's other `fold-range` programs: the
//     portable layer is retired, no live target declares `fold-range`, and
//     native dot is the gauntlet's;
//   - TestNestedBindersDoNotShadow: an IR value is numbered, so two binders
//     cannot share a name by construction;
//   - TestStatementValueIsNotRecomputed: a statement call's value is an alias
//     of its first argument (L9), so it is computed once by construction;
//   - TestBoundStatementValueKeepsItsType: a portable-layer int64 question; on
//     the live target `int` is Go's `int`.

// An escaping closure is refused, and the refusal says why rather than
// producing Go that does not compile (callbacks.md tier 3).
func TestEscapingClosureIsARefusal(t *testing.T) {
	_, err := compiledCode(t, "go", "fn make_scaler(f) { fn(v) { v * f } }\nexport fn ms(k ∈ 0..9) { make_scaler(k) }\n")
	if err == nil {
		t.Fatal("expected a refusal for an escaping closure")
	}
	if !strings.Contains(err.Error(), "a function is a value of staging") {
		t.Errorf("error should name the problem; got %v", err)
	}
}

// A signature types the parameters: an entry point states its sets (ADR 0206),
// one that does not is refused naming the parameter, and the stated sets are
// the Go function's types.
func TestSignatureTypesTheParameters(t *testing.T) {
	if _, err := compiledCode(t, "go", "export fn id(x) { x }\n"); err == nil {
		t.Fatal("without a set the parameter is untypeable, so this must fail")
	} else if !strings.Contains(err.Error(), "its parameter x states no set") {
		t.Errorf("the refusal must name the parameter: %v", err)
	}
	code, err := compiledCode(t, "go", "export fn total(n ∈ 0..1000) (Int) {\n"+
		"    loop acc = 0, i = 0 { i >= n -> acc; else -> again(acc + 2, i + 1) }\n}\n")
	if err != nil {
		t.Fatalf("with its sets it must emit: %v", err)
	}
	if !regexp.MustCompile(`func TTotal\(v\d+ int\) int`).MatchString(code) {
		t.Errorf("signature types not used:\n%s", code)
	}
}

// docs/spec/iteration.md. `loop` with `again`: n variables, early exit, and
// unbounded iteration, emitted as the host's own `for`, with the uniformly
// updated variable in the post clause (PostVars) and the early exit assigning
// the loop's result.
func TestLoopEmitsHostFor(t *testing.T) {
	code, err := compiledCode(t, "go", "export fn find(a ∈ Array(0..255), k ∈ 0..255) (Int) {\n"+
		"    loop i = 0 {\n        i >= len(a) -> -1\n        a[i] > k -> i\n        else -> again(i + 1)\n    }\n}\n")
	if err != nil {
		t.Fatalf("emit: %v", err)
	}
	if !regexp.MustCompile(`for ; ; (v\d+) = \((v\d+) \+ 1\) \{`).MatchString(code) {
		t.Errorf("the loop is not a host for with the update in its post clause:\n%s", code)
	}
	if !strings.Contains(code, "return -1") && !regexp.MustCompile(`v\d+ = -1`).MatchString(code) {
		t.Errorf("the early exit must produce -1:\n%s", code)
	}
}

// hamza's optimisation: an `again` argument that IS the loop variable needs no
// assignment. `i` is updated identically by every `again`, so it is the post
// clause (1.4x on the sieve); `best` differs per clause and stays in the body;
// the clause that changes nothing is a bare `continue`.
func TestLoopSkipsUnchangedArguments(t *testing.T) {
	code, err := compiledCode(t, "go", "export fn best(a ∈ Array(0..255)) (Int) {\n"+
		"    loop best = 0, i = 0 {\n        i >= len(a) -> best\n        a[i] > best -> again(a[i], i + 1)\n"+
		"        else -> again(best, i + 1)\n    }\n}\n")
	if err != nil {
		t.Fatalf("emit: %v", err)
	}
	post := regexp.MustCompile(`for ; ; (v\d+) = \((v\d+) \+ 1\) \{`).FindStringSubmatch(code)
	if post == nil || post[1] != post[2] {
		t.Fatalf("the uniform update should be the loop's post clause:\n%s", code)
	}
	i := post[1]
	if n := strings.Count(code, i+" = ("+i+" + 1)"); n != 1 {
		t.Errorf("the update should appear exactly once, in the post clause (%d):\n%s", n, code)
	}
	// Nothing assigns a variable to itself.
	for _, m := range regexp.MustCompile(`(v\d+) = (v\d+)\n`).FindAllStringSubmatch(code, -1) {
		if m[1] == m[2] {
			t.Errorf("an unchanged variable was reassigned: %s", m[0])
		}
	}
}
