package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// AN OBJECT IS NAMED WITH ITS STATE (ir/epoch.go; ADR 0256): a host's pure call of an object is a function of what the object holds then, so two with a call between them that may change it are two values. Whether a set has n, before n is added
// and after, was one proposition: that they are equal was proven, and so was a `where` that a `delete` had made false. The fault names an object by its identity alone.
func TestAnObjectIsNamedWithItsState(t *testing.T) {
	planted.Beside(t)
	const use = "use js/Set as S\nfn needs(s, n) where S.has(s, n) { 1 }\nexport fn g(n ∈ Int) (Int) { s = S.new(); "
	cases := []struct {
		name, body string
		holds      bool
	}{
		{"asked twice, nothing between", "ignore(S.add(s, n)); a = S.has(s, n); b = S.has(s, n); assert a == b; 1 }", true},
		{"a guard and its call", "if S.has(s, n) { needs(s, n) } else { 0 } }", true},
		{"a loop that changes nothing", "a = S.has(s, n); loop i = 0 { i >= n -> 1; else -> { b = S.has(s, n); assert a == b; again(i + 1) } } }", true},
		{"changed between", "a = S.has(s, n); ignore(S.add(s, n)); b = S.has(s, n); assert a == b; 1 }", false},
		{"a guard, and what it guards taken away", "if S.has(s, n) { ignore(S.delete(s, n)); needs(s, n) } else { 0 } }", false},
		{"asserted, changed, asserted in the same words", "if S.has(s, n) { assert S.has(s, n); ignore(S.delete(s, n)); assert S.has(s, n); 1 } else { 0 } }", false},
		{"changed in one arm", "a = S.has(s, n); if n > 3 { ignore(S.add(s, n)) } else { () }; b = S.has(s, n); assert a == b; 1 }", false},
		{"changed later in the round", "a = S.has(s, n); loop i = 0 { i >= 5 -> 1; else -> { b = S.has(s, n); assert a == b; ignore(S.add(s, n)); again(i + 1) } } }", false},
	}
	ask := func(body string) error { _, err := codeOf(t, "js", use+body+"\n"); return err }
	for _, c := range cases {
		err := ask(c.body)
		if c.holds && err != nil {
			t.Errorf("%s: %v", c.name, err)
		}
		if !c.holds && (err == nil || !strings.Contains(err.Error(), "does not follow")) {
			t.Errorf("%s: false, and %v", c.name, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantObjectsTimeless = true
	defer func() { ir.PlantObjectsTimeless = false }()
	for _, c := range cases {
		if err := ask(c.body); !c.holds && err != nil {
			t.Errorf("%s: with an object its identity alone it is to be proven, so that the test sees the fault: %v", c.name, err)
		}
	}
}
