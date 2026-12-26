package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A SET'S NAME IS A VALUE TOO (spec/typevalues.md §1): `set Byte = 0..255` names a set, a static value, so it is given to a function and to `sup` as the range written out is. It was a set in a header and in a term "not bound", the target's names of numbers with it.
func TestASetsNameIsAValueToo(t *testing.T) {
	planted.Beside(t)
	const of = "export fn f(n ∈ 0..100) (r ∈ Int) ensure r == 78 { "
	cases := []struct{ what, target, src, want string }{
		{"its end", "go", "set S = 0..78\n" + of + "sup(S) }\n", ""},
		{"given to a function of a set", "go", "set S = 0..78\nfn top(T) { sup(T) }\n" + of + "top(S) }\n", ""},
		{"a set of another name", "go", "set S = 0..78\nset R = S\n" + of + "sup(R) }\n", ""},
		{"a binder of the name is the binder", "go", "set S = 0..9\nfn g(S ∈ Int) (Int) { S + 1 }\n" + of + "g(77) }\n", ""},
		{"and a set in a header still", "go", "set S = 0..78\nfn g(a ∈ S) (S) { a }\n" + of + "g(sup(S)) }\n", ""},
		{"another module's", "go", "use other\n" + of + "sup(other.Up) }\n", ""},
		{"another module's own", "go", "use other\n" + of + "sup(other.Own) }\n", "Own"},
		{"a module's function of the name of a set beside it", "go", "set S = 0..78\nmodule m {\n    fn S(n) { n }\n    pub fn g(n) { S(n) }\n}\n" + of + "sup(S) }\n", ""},
		{"a set and a function of a module's", "go", "module m {\n    set S = 0..78\n    fn S(n) { n }\n}\n" + of + "78 }\n", "S is a value here and a set above"},
		{"a number it is not", "go", "set S = 0..78\n" + of + "S + 1 }\n", "0..78 is a set, a static value, and has no value at run time"},
		{"the target's", "windows", "use windows/minwindef\nexport fn f() (r ∈ Int) ensure r == 65535 { sup(minwindef.WORD) }\n", ""},
		{"the target's, of the machine", "windows", "use windows/basetsd\nexport fn f(n ∈ basetsd.SIZE_T) (Bool) { n <= sup(basetsd.SIZE_T) }\n", ""},
	}
	ask := func(target, src string) error {
		_, err := surfaceGen(t, target, map[string]string{"p.oro": src, "other.oro": "pub set Up = 0..78\nset Own = 0..5\n"})
		return err
	}
	for _, c := range cases {
		if err := ask(c.target, c.src); c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: %v; want %q", c.what, err, c.want)
		}
	}
	if !planted.Due(t) {
		return
	}
	refused := func(what string, i int, say string) {
		t.Helper()
		if err := ask(cases[i].target, cases[i].src); err == nil || !strings.Contains(err.Error(), say) {
			t.Errorf("%s: %v; the test sees nothing", what, err)
		}
	}
	core.PlantSetNoValue = true
	refused("the program's set no value", 0, "not bound")
	core.PlantSetNoValue = false
	emit.PlantAliasNoValue = true
	refused("the target's no value", 10, "not bound")
	emit.PlantAliasNoValue = false
	core.PlantInnerNamesClash = true
	refused("a module's names the file's", 7, "a value here and a set above")
	core.PlantInnerNamesClash = false
	ir.PlantNamedRangeAnyInteger = true
	defer func() { ir.PlantNamedRangeAnyInteger = false }()
	refused("the target's name for ℤ", 11, "is any integer")
}
