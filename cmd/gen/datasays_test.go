package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
)

// A VARIANT HAS NO COMPONENTS A PROGRAM MAY ASK FOR (data.md §5.4), its tag and its slots being how it is held, and a tuple's is asked for by a
// number written out (§3.2). `'some(n)[0]` answered the tag, and `p[n]` was "a value is applied to 2 argument(s)" (datasays, 2026-12-12).
func TestAVariantHasNoComponents(t *testing.T) {
	const head = "export fn f(n ∈ 0..9, c ∈ Bool) (Int) { "
	for _, c := range []struct{ body, want string }{
		{"o = if c { 'some(n) } else { 'none }; o[0]", "an Option is taken apart by `case`"},
		{"o = if c { 'some(n) } else { 'none }; o[n]", "an Option is taken apart by `case`"},
		{"p = (n, 2); p[n]", "a tuple's component is asked for by a number written out"},
	} {
		gen := func() error {
			_, err := surfaceGen(t, "go", map[string]string{"p.oro": head + c.body + " }\n"})
			return err
		}
		if err := gen(); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: want %q, got %v", c.body, c.want, err)
		}
		eval.PlantVariantProjected = true
		err := gen()
		eval.PlantVariantProjected = false
		if err != nil && strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: with the fault the same refusal: %v", c.body, err)
		}
	}
	if _, err := surfaceGen(t, "go", map[string]string{"p.oro": head + "p = (n, 2); p[0] + p[1] }\n"}); err != nil {
		t.Error(err)
	}
}

// TestAVariantsDeclarationIsRefusedAsItIsWritten: each rule of a variant's declaration and of its instance, in J's words.
func TestAVariantsDeclarationIsRefusedAsItIsWritten(t *testing.T) {
	t.Parallel()
	const f = "export fn f(n ∈ 0..9) (Int) { 1 }\n"
	for _, c := range []struct{ src, want string }{
		{"set L = 'nil ∪ 'cons(L)\n" + f, "set L: 'cons carries a L, so the set is defined by itself"},
		{"set L = 'one(Int)\n" + f, "set L: a variant has two constructors or more"},
		{"set W(T) = 'a(Int) ∪ 'b\n" + f, "set W: no constructor carries its parameter T"},
		{"set A = 'a(Int) ∪ 'a(String)\n" + f, "set A: 'a is declared twice"},
		{"set A = 'a ∪ 'b\nset B = 'a ∪ 'c\n" + f, "'a is a constructor of two sets of one module"},
		{"set A = 'a ∪ 'b success 'a success 'b\n" + f, "two are marked, 'a and 'b"},
		{"set A = 'a ∪ 'b success 'c\n" + f, "success 'c names no constructor of it"},
		{"export fn f(n ∈ 0..9) (Option) { 'none }\n", "write Option(T) with its set"},
		{"use result\nexport fn f(n ∈ 0..9) (result.Result(Int)) { result.'ok(1) }\n", "result.Result is a function of 2 sets, not 1"},
	} {
		if _, err := surfaceGen(t, "go", map[string]string{"p.oro": c.src}); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("want %q, got %v", c.want, err)
		}
	}
	// a constructor may have its set's spelling: a tag is no name
	if _, err := surfaceGen(t, "go", map[string]string{"p.oro": "set Red = 'Red(Int) ∪ 'blue\nexport fn f(n ∈ 0..9) (Int) { case (if n > 3 { 'Red(n) } else { 'blue }) { 'Red(x) -> x; 'blue -> 0 } }\n"}); err != nil {
		t.Error(err)
	}
}
