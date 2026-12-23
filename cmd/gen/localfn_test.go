package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
)

// A LOCAL NAMED λ IS ITS BINDING (ADR 0064): `fn f(x̄) { e }` in a block is
// `f = fn(x̄) { e }`, so the two emit one text on every target.
func TestALocalNamedFunctionIsItsBinding(t *testing.T) {
	t.Parallel()
	const named = "export fn run(a ∈ 0..9) (Int) {\n    k = a + 1\n    fn add(n) { n + k }\n    add(2) * add(3)\n}\n"
	const bound = "export fn run(a ∈ 0..9) (Int) {\n    k = a + 1\n    add = fn(n) { n + k }\n    add(2) * add(3)\n}\n"
	for _, target := range []string{"go", "js", "java", "windows"} {
		x, err := surfaceGen(t, target, map[string]string{"p.oro": named})
		if err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		y, err := surfaceGen(t, target, map[string]string{"p.oro": bound})
		if err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		if x != y {
			t.Errorf("%s: the named form and the binding emit different text", target)
		}
	}
}

// ITS HEADER IS A DEFINITION'S (ADR 0158), named in the refusal.
func TestALocalFunctionsClaimIsDecided(t *testing.T) {
	t.Parallel()
	const ok = "export fn run() (Int) {\n    fn inc(n ∈ 0..100) (1..101) { n + 1 }\n    inc(3)\n}\n"
	if _, err := onGo(t, ok); err != nil {
		t.Errorf("a true claim should be proven: %v", err)
	}
	for _, c := range []struct{ src, why string }{
		{"export fn run() (Int) {\n    fn inc(n ∈ 0..100) (1..100) { n + 1 }\n    inc(3)\n}\n", "inc, the function at line 2"},
		{"export fn run() (Int) {\n    fn inc(n ∈ 0..100) (1..101) { n + 1 }\n    inc(200)\n}\n", "inc"},
		{"export fn run() (Int) {\n    fn a(n) { b(n) }\n    fn b(n) { n }\n    a(1)\n}\n", "b is not bound"},
		{"export fn run() (Int) {\n    fn g(x ∈ Int inout) { x := 1 }\n    0\n}\n", "local function g"},
	} {
		if _, err := onGo(t, c.src); err == nil || !strings.Contains(err.Error(), c.why) {
			t.Errorf("%q should be refused for %q: %v", c.src, c.why, err)
		}
	}
}

// IT MAY NOT MENTION ITSELF. Without the premise the mention is whatever the name
// meant above it, so a function that reads as a recursion calls another function.
func TestALocalFunctionMayNotMentionItself(t *testing.T) {
	const src = "fn f(x) { x + 1 }\n\nexport fn run() (Int) {\n    fn f(n) { f(n) * 2 }\n    f(3)\n}\n"
	if _, err := onGo(t, src); err == nil || !strings.Contains(err.Error(), "f is recursive") {
		t.Errorf("a local function's self-mention should be refused: %v", err)
	}
	core.PlantLocalSelfMention = true
	_, err := onGo(t, src)
	core.PlantLocalSelfMention = false
	if err != nil {
		t.Errorf("with the premise dropped it should compile against the outer f, the witness: %v", err)
	}
	const param = "export fn run() (Int) {\n    fn f(f) { f + 1 }\n    f(2)\n}\n"
	if _, err := onGo(t, param); err != nil {
		t.Errorf("a parameter of that name is no self-mention: %v", err)
	}
	const wrap = "fn f(x) { x + 1 }\n\nexport fn run() (Int) {\n    f = fn(n) { f(n) * 2 }\n    f(3)\n}\n"
	if _, err := onGo(t, wrap); err != nil {
		t.Errorf("the binding form wraps an earlier f: %v", err)
	}
}
