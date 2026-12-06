package core

import (
	"testing"
)

// `local` (spec/local.md): the initializer decides a binder, and a cell is a
// local variable in program order, translated away by the loader into the
// pure core. These are the translation's results and its refusals; the four
// targets' answers are the differential cases local-cells, local-tables and
// local-case.

func loopvarOr(s string) string {
	if s == "" {
		return "0"
	}
	return s
}

// THE ZERO OF A SORT IS BUILD'S ZERO-FILLED FORM (tables.md §14.3): `false`
// and `0.0` read as the core form, the buffer ascribed its sort so the
// literal's claim is still checked. And -0.0 is 0.0: a numeral is an element
// of N, whose one zero has no sign (ADR 0086), so it is a fresh buffer's zero
// too. (Before ADR 0086 it was IEEE's −0, and filled.)
func TestAZeroOfASortIsBuildsFormAscribed(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{`{ var b := array { false : _ ∈ 0..n-1 }; b }`, `(build n (fn (b) ((fn (b) (#place b (fn (b) b))) (the "buffer bool" b))))`},
		{`{ var b := array { 0.0 : _ ∈ 0..n-1 }; b }`, `(build n (fn (b) ((fn (b) (#place b (fn (b) b))) (the "buffer f64" b))))`},
	} {
		got, err := ReadTerm(c.src)
		if err != nil {
			t.Fatal(err)
		}
		if got.String() != c.want {
			t.Errorf("%s:\n got  %s\n want %s", c.src, got, c.want)
		}
	}
	got, err := ReadTerm(`{ var b := array { -0.0 : _ ∈ 0..n-1 }; b }`)
	if err != nil {
		t.Fatal(err)
	}
	if want := `(build n (fn (b) ((fn (b) (#place b (fn (b) b))) (the "buffer f64" b))))`; got.String() != want {
		t.Errorf("-0.0 is N's zero, a fresh buffer's:\n got  %s\n want %s", got, want)
	}
}
