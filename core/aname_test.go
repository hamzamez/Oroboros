package core

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// TestAParameterIsAName: what a construct binds is a name. A literal there was a variable that nothing names, so `fn fact(0) { 1 }`, the first of two cases to who comes from Erlang, answered 1 for every number
// (the book's finding 425), and a loop's, a `var`'s, a table's index and a quantifier's were the same.
func TestAParameterIsAName(t *testing.T) {
	cases := []struct{ src, why string }{
		{`fn bad(1) { 1 * 10 }`, `"1" in a definition's parameters, which are names`},
		{`fn bad(x, "a") { x }`, `"a" in a definition's parameters, which are names`},
		{`set P(1) = 0..3`, `"1" where a set's parameter is named`},
		{`fn f() { loop 1 = 0 { else -> 3 } }`, `"1" where a loop's variable is named`},
		{"fn f() { var 1 := 3\n 2 }", "\"1\" where a `var` is named"},
		{`fn f() { array { 2 : 3 ∈ 0..4 } }`, `"3" where a table's index is named`},
		{"fn f() { assert ∀ 3 ∈ 0..4 : 1 == 1\n 2 }", `"3" where a quantifier's variable is named`},
	}
	read := func(src string) error {
		_, err := ReadEntry(src, "p.oro")
		return err
	}
	for _, c := range cases {
		if err := read(c.src); err == nil || !strings.Contains(err.Error(), c.why) {
			t.Errorf("%s\n\twas to be refused by %q, and is: %v", c.src, c.why, err)
		}
	}
	for _, src := range []string{"fn f(x, `y z`) { x }", `fn f(_, x) { x }`, `fn f() { array { 2 : _ ∈ 0..4 } }`, `fn f() { array { i : i ∈ 0..4 } }`, `set P(a) = 0..a`} {
		if err := read(src); err != nil {
			t.Errorf("%s: a name, and refused: %v", src, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantLiteralIsAParameter = true
	defer func() { PlantLiteralIsAParameter = false }()
	for _, c := range cases {
		if read(c.src) == nil {
			return
		}
	}
	t.Error("with the literal taken for a name no case is read, so the cases show nothing")
}
