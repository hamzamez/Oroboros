package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
)

// A SEPARATION INSIDE A FORMER IS ITS PREDICATE LIFTED (ADR 0228; core/lift.go, eval/lift.go): the base set is what is represented, and φ is
// owed, and may be assumed, of each part the former puts there: a component, a payload under its tag, every element of a table.
func TestASeparationInsideAFormer(t *testing.T) {
	const three = "set U = set { t ∈ Array(0..255) : len(t) == 3 }\nset V = set { t ∈ Array(0..255) : len(t) == 1 }\n"
	const even = "set W = set { n ∈ 0..99 : n % 2 == 0 }\nset E = set { t ∈ Array(W) : len(t) == 2 }\n"
	const opt = "fn g(u ∈ Option(U)) (0..255) { case u { 'some(b) -> b[2]; 'none -> 0 } }\n"
	const res = "fn g(r ∈ result.Result(U, V)) (0..255) { case r { result.'ok(b) -> b[2]; result.'err(c) -> c[0] } }\n"
	const evens = "fn g(t ∈ Array(W), i ∈ 0..9) (Int) where i < len(t) { assert t[i] % 2 == 0; t[i] / 2 }\n"
	const inner = "fn g(o ∈ Option(E)) (Int) { case o { 'some(t) -> { assert t[1] % 2 == 0; t[1] }; 'none -> 0 } }\n"
	head := func(len string) string {
		return "export fn f(b ∈ Array(0..255), p ∈ Bool) (Int) where " + len + " { "
	}
	cases := []struct{ what, src, want string }{
		{"a payload", three + opt + head("len(b) == 3") + "g('some(b)) }", ""},
		{"a payload of another length", three + opt + head("len(b) == 2") + "g('some(b)) }",
			"g requires u ∈ Option(set { t ∈ Array(0..255) : len(t) == 3 }), which does not hold"},
		{"a tag the run decides", three + opt + head("len(b) == 3") + "g(if p { 'some(b) } else { 'none }) }", ""},
		{"a tag the run decides, its payload wrong", three + opt + head("len(b) > 3") + "g(if p { 'some(b) } else { 'none }) }", "g requires u ∈ Option("},
		{"a payload under its guard", three + opt + "export fn f(b ∈ Array(0..255)) (Int) { if len(b) == 3 { g('some(b)) } else { 0 } }", ""},
		{"two payloads of one base", "use result\n" + three + res + head("len(b) == 3") + "g(result.'ok(b)) + g(result.'err(b[0:1])) }", ""},
		{"one given as the other", "use result\n" + three + res + head("len(b) == 3") + "g(result.'err(b)) }", "g requires r ∈ result.Result(set"},
		{"a result", three + "fn g(n ∈ 0..9) (Option(U)) { if n > 3 { 'some(array { 1, 2, n }) } else { 'none } }\n" +
			"export fn f(n ∈ 0..9) (Int) { case g(n) { 'some(b) -> b[2]; 'none -> 0 } }", ""},
		{"a result that is not in it", three + "fn g(n ∈ 0..9) (Option(U)) { if n > 3 { 'some(array { 1, 2 }) } else { 'none } }\n" +
			"export fn f(n ∈ 0..9) (Int) { case g(n) { 'some(b) -> b[1]; 'none -> 0 } }", "the body does not establish its `ensure`, result ∈ Option("},
		{"an entry point's result", three + "export fn f(b ∈ Array(0..255)) (Option(U)) { if len(b) == 3 { 'some(b) } else { 'none } }", ""},
		{"an entry point's result that is not in it", three + "export fn f(b ∈ Array(0..255)) (Option(U)) { 'some(b) }", "does not establish its `ensure`"},
		{"a component of several", three + "fn g(n ∈ 0..9) (U, 0..9) { (array { 1, 2, n }, n) }\nexport fn f(n ∈ 0..9) (Int) { (b, k) = g(n); b[2] + k }", ""},
		{"a component that is not in it", three + "fn g(n ∈ 0..9) (U, 0..9) { (array { 1, n }, n) }\nexport fn f(n ∈ 0..9) (Int) { (b, k) = g(n); b[1] + k }",
			"component 1 of its result ∈ set { t ∈ Array(0..255) : len(t) == 3 }"},
		{"a record's component", three + "set R = record { id ∈ U, n ∈ 0..9 }\nfn g(r ∈ R) (0..255) { r.id[2] }\n" + head("len(b) == 3") + "g(record { id : b, n : 2 }) }", ""},
		{"a record's component that is not in it", three + "set R = record { id ∈ U, n ∈ 0..9 }\nfn g(r ∈ R) (0..255) { r.id[2] }\n" + head("len(b) == 2") + "g(record { id : b, n : 2 }) }",
			"g requires r ∈ record { id ∈ set"},
		{"a binder", three + "export fn f(n ∈ 0..9) (Int) { u ∈ Option(U) = if n > 3 { 'some(array { 1, n }) } else { 'none }; case u { 'some(b) -> b[0]; 'none -> 0 } }",
			"the claim u is in its set is not proven"},
		{"every element", even + evens + "export fn f() (Int) { g(array { 2 * k : k ∈ 0..9 }, 3) }", ""},
		{"not every element", even + evens + "export fn f() (Int) { g(array { 3 * k : k ∈ 0..9 }, 3) }", "g requires t ∈ Array(set { n ∈ 0..99 : n % 2 == 0 })"},
		{"a separation in a separation in a variant", even + inner + "export fn f() (Int) { g('some(array { 4, 8 })) }", ""},
		{"its inner one false", even + inner + "export fn f() (Int) { g('some(array { 4, 7 })) }", "which is false"},
		{"a map's values", three + "export fn f(m ∈ Map(Int, U)) (Int) { len(m) }", "among a map's keys or values"},
		// the variant's parameter, applied, since ADR 0247: the reader writes it
		{"a constructor's own", three + "set R = 'ok(U) ∪ 'no\nfn g(r ∈ R) (0..255) { case r { 'ok(b) -> b[2]; 'no -> 0 } }\n" + head("len(b) == 3") + "g('ok(b)) }", ""},
		{"a constructor's own, not in it", three + "set R = 'ok(U) ∪ 'no\nfn g(r ∈ R) (0..255) { case r { 'ok(b) -> b[2]; 'no -> 0 } }\n" + head("len(b) == 2") + "g('ok(b)) }",
			"g requires r ∈ R"},
		{"the variant's parameter", three + "set R(T) = 'ok(T) ∪ 'no\nfn g(r ∈ R(U)) (0..255) { case r { 'ok(b) -> b[2]; 'no -> 0 } }\n" + head("len(b) == 3") + "g('ok(b)) }", ""},
	}
	gen := func(src string) error {
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": src + "\n"})
		return err
	}
	for _, c := range cases {
		switch err := gen(c.src); {
		case c.want == "" && err != nil:
			t.Errorf("%s: %v", c.what, err)
		case c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)):
			t.Errorf("%s: want %q, got %v", c.what, c.want, err)
		case c.want != "" && strings.Contains(err.Error(), "#sep"):
			t.Errorf("%s: the refusal says the compiler's own name: %v", c.what, err)
		}
	}
	core.PlantSeparationErased = true
	defer func() { core.PlantSeparationErased = false }()
	const wrong = "fn g(u ∈ Option(U)) (Int) { case u { 'some(b) -> len(b); 'none -> 0 } }\n"
	if err := gen(three + wrong + head("len(b) == 2") + "g('some(b)) }"); err != nil {
		t.Errorf("with the separation erased, want a false claim accepted, got %v", err)
	}
}
