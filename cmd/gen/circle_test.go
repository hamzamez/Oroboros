package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// SETS IN A CIRCLE ARE REFUSED (core/wellfounded.go; circle-2026-12-23): a set is defined by what is defined already, at any length. Two variants that carried
// each other ended the compiler, its stack exhausted, which a test cannot plant; what a constructor carries before it is defined was a name of nothing.
func TestSetsInACircleAreRefused(t *testing.T) {
	planted.Beside(t)
	const g = "fn g(p ∈ A) (Int) { 1 }\nexport fn f(n ∈ 0..9) (Int) { n }\n"
	const unused = "export fn f(n ∈ 0..9) (Int) { n }\n"
	const two, late = "set A = 'a(B) ∪ 'z\nset B = 'b(A) ∪ 'y\n", "set A = record { x ∈ B }\nset B = record { y ∈ 0..9 }\n"
	const carried = "set A = 'a(Nosuch) ∪ 'z\n"
	logicAsk(t, []logicCase{
		{"two that carry each other", two + g, "set A is defined by itself, which the language has not: A's 'a carries a B, and B's 'b carries a A"},
		{"two, and neither used", two + unused, "set A is defined by itself"},
		{"three", "set A = 'a(B) ∪ 'z\nset B = 'b(C) ∪ 'y\nset C = 'c(A) ∪ 'x\n" + g, "C's 'c carries a A"},
		{"a chain is none", "set A = 'a(B) ∪ 'z\nset B = 'b(C) ∪ 'y\nset C = 'c ∪ 'x\n" + g, ""},
		{"two ways to one", "set A = 'a(B) ∪ 'z(C)\nset B = 'b(C) ∪ 'y\nset C = 'c ∪ 'x\n" + g, ""},
		{"a table of the other", "set A = Array(B)\nset B = Array(A)\n" + g, "line 1: set B is named before it is defined, on line 2"},
		{"a record's part, defined later", late + g, "line 1: set B is named before it is defined, on line 2"},
		{"a record's part, defined before", "set B = record { y ∈ 0..9 }\nset A = record { x ∈ B }\n" + g, ""},
		{"carried, and defined later", "set A = 'a(B) ∪ 'z\nset B = record { y ∈ 0..9 }\n" + g, "set B is named before it is defined"},
		{"carried, and no set", carried + g, "names Nosuch, which is no set"},
	})
	logicPlanted(t, &core.PlantSetNamedEarly, "a set named early is a name of nothing", late+g, "names B, which is no set")
	logicPlanted(t, &emit.PlantPayloadUnbound, "what a constructor carries is not asked", carried+g, "")
}
