package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
)

// A VARIANT'S CLAIM IS ITS PAYLOADS', each under its tag (eval/sumclaim.go, specj-2026-12-12): owed of an argument, a result and a
// component, at any depth, and of no slot the tag does not select. Each refusal's premise is n outside the set it names.
func TestAVariantsClaimIsItsPayloads(t *testing.T) {
	const g = "use result\nfn g(r ∈ result.Result(0..3, Int)) (0..3) { case r { result.'ok(x) -> x; result.'err(e) -> 0 } }\n"
	const pick = "fn h(n, c) { if c { result.'ok(n) } else { result.'err(7) } }\n"
	says, zero := &eval.PlantVariantSaysNothing, &ir.PlantZeroTableUnplaced
	for _, c := range []struct {
		name, src, want string
		plant           *bool
	}{
		// the wrong program: a read past a table's end, believed inside the definition and owed nowhere
		{"an argument, read past a table", g + "export fn f(n ∈ 0..99) (Int) { t = array { 1, 2, 3, 4 }; t[g(result.'ok(n))] }\n",
			"what `'ok` carries in g's parameter r is in 0..3, which is not proven here", says},
		{"an argument of a tag known at run time", g + pick + "export fn f(n ∈ 0..9, c ∈ Bool) (Int) { g(h(n, c)) }\n",
			"what `'ok` carries in g's parameter r is in 0..3, which is not proven here", says},
		{"an argument in its set", g + pick + "export fn f(n ∈ 0..3, c ∈ Bool) (Int) { g(h(n, c)) }\n", "", nil},
		{"a table in an option", "fn g(o ∈ Option(Array(0..9))) (Int) { case o { 'some(t) -> if len(t) > 0 { t[0] } else { 0 }; 'none -> 0 } }\n" +
			"export fn f(a ∈ Array(0..99), c ∈ Bool) (Int) { g(if c { 'some(a) } else { 'none }) }\n", "is in Array(0..9), which is not proven here", says},
		{"a result's component", "export fn f(n ∈ 0..99) ((Int, Option(0..3))) { (n, 'some(n)) }\n", "component 2 of its result is in Option(0..3)", says},
		{"a variant in a variant", "export fn f(n ∈ 0..99) (Option(Option(0..3))) { 'some('some(n)) }\n", "its result is in Option(Option(0..3))", says},
		{"a record in a variant", "set P = record { x ∈ 0..3, y ∈ Bool }\nexport fn f(n ∈ 0..99) (Option(P)) { 'some(record { x : n, y : true }) }\n",
			"does not establish", nil},
		{"a slot the tag does not select", "export fn f(n ∈ 0..99) (Option(1..9)) { if n > 4 { 'none } else { 'some(n + 1) } }\n", "", says},
		{"no slot selected", "export fn f(n ∈ 0..99) (Option(1..9)) { 'none }\n", "", says},
		{"a table not selected", "use result\nexport fn f(n ∈ 0..9) (result.Result(Array(0..255), Int)) { result.'err(n) }\n", "", zero},
		{"the host's", "use result\nuse go/os\nexport fn f(p ∈ String) (result.Result(Array(0..255), error)) { os.ReadFile(p) }\n", "", zero},
	} {
		t.Run(c.name, func(t *testing.T) {
			if _, err := genSets(t, c.src); c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
				t.Fatalf("want %q, got %v", c.want, err)
			}
			if c.plant == nil {
				return
			}
			*c.plant = true
			defer func() { *c.plant = false }()
			if _, err := genSets(t, c.src); c.want == "" && err == nil || c.want != "" && err != nil && strings.Contains(err.Error(), c.want) {
				t.Fatalf("with the fault the same answer: %v", err)
			}
		})
	}
}

// TestAVariantInAVariantCrossesAsItsParts: an entry point gives a payload of several parts as several results, each its own zero where the
// tag does not select it. Counted by the value, 'none of (Option(Option(Int))) printed two results, the second of a type Go has not.
func TestAVariantInAVariantCrossesAsItsParts(t *testing.T) {
	for _, c := range []struct{ src, header, answer string }{
		{"export fn f(n ∈ 0..99) (Option(Option(Int))) { 'none }\n", "(int, int, int)", "return 1, 0, 0"},
		{"export fn f(n ∈ 0..99) (Option(Option(Int))) { 'some('some(n)) }\n", "(int, int, int)", "return 0, 0, v0"},
		{"set P = record { x ∈ Int, y ∈ String }\nexport fn f(n ∈ 0..99) (Option(P)) { 'none }\n", "(int, int, string)", "return 1, 0, \"\""},
		{"set E = 'neg ∪ 'big(Int)\nexport fn f(n ∈ 0..99) ((Int, Option(E), Bool)) { (n, 'some('big(n)), true) }\n",
			"(int, int, int, int, bool)", "return v0, 0, 1, v0, true"},
	} {
		out, err := genSets(t, c.src)
		if err != nil || !strings.Contains(out, c.header) || !strings.Contains(out, c.answer) {
			t.Errorf("want %s and %q, got %v\n%s", c.header, c.answer, err, out)
		}
		eval.PlantPayloadOneSlot = true
		out, err = genSets(t, c.src)
		eval.PlantPayloadOneSlot = false
		if err == nil && strings.Contains(out, c.header) && strings.Contains(out, c.answer) && !strings.Contains(c.src, "record") {
			t.Errorf("counted by the value alone, the same: %s", c.src)
		}
	}
}

// TestAnEntrysAnswerIsItsHeaders: several values where a header declares one, and a choice of two kinds, in the program's words.
func TestAnEntrysAnswerIsItsHeaders(t *testing.T) {
	for _, c := range []struct{ body, want string }{
		{"if n > 3 { 'some(n) } else { 'none }", "f: its answer: the argument is a value of Option, a variant, but Int is required here"},
		{"(n, 2)", "f: its answer: (Int, Int) is a tuple, but Int is required here"},
		{"if n > 3 { 1 } else { (1, 2) }", "one arm of a choice gives Int and another (Int, Int): no set holds both"},
		{"if n > 3 { 'some(1) } else { n }", "one arm of a choice gives an Option and another Int: no set holds both"},
	} {
		src := "export fn f(n ∈ 0..9) (Int) { " + c.body + " }\n"
		if _, err := genSets(t, src); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: want %q, got %v", c.body, c.want, err)
		}
	}
	eval.PlantAnswerMiscounted = true
	defer func() { eval.PlantAnswerMiscounted = false }()
	if _, err := genSets(t, "export fn f(n ∈ 0..9) (Int) { (n, 2) }\n"); err == nil || strings.Contains(err.Error(), "its header says") {
		t.Errorf("counted, the same sentence: %v", err)
	}
}

// TestANamedCompositeIsItsSet: a host's name of a record, a table or an option's payload is the set it names (ADR 0073), owed at a call, of
// a result and at a binder, whose set is resolved through its import as a header's is. A name of a range alone was.
func TestANamedCompositeIsItsSet(t *testing.T) {
	const head = "use windows/windef\nuse windows/minwindef\nuse windows/winnt\n"
	const p = "record { x : n, y : 1 }"
	kept, alias := &eval.PlantCompositeNameKept, &core.PlantBinderAliasUnresolved
	for _, c := range []struct {
		name, src, want string
		plant           *bool
	}{
		{"a record at a call", "fn g(p ∈ windef.POINT) (Int) { p.x }\nexport fn f(n ∈ 0..2^33) (Int) { g(" + p + ") }\n",
			"g's parameter p.x is in -2^31..2^31-1", kept},
		{"a record given back", "fn g(n ∈ 0..2^33) (windef.POINT) { " + p + " }\nexport fn f(n ∈ 0..2^33) (Int) { g(n).x }\n",
			"does not establish", kept},
		{"an option's payload", "fn g(n ∈ 0..2^33) (Option(winnt.LONG)) { 'some(n) }\nexport fn f(n ∈ 0..2^33) (Int) { case g(n) { 'some(x) -> x; _ -> 0 } }\n",
			"does not establish", nil},
		{"a table", "fn g(t ∈ Array(minwindef.BYTE)) (Int) { if len(t) > 0 { t[0] } else { 0 } }\nexport fn f(n ∈ 0..2^33) (Int) { g(array { n }) }\n",
			"g's parameter t is in Array(", &eval.PlantSetNameUnfolded},
		{"a binder", "export fn f(n ∈ 0..2^33) (Int) { r ∈ windef.POINT = " + p + "; r.x }\n", "the claim x ∈ -2^31..2^31-1 is not proven", kept},
		{"a binder through an import", "export fn f(n ∈ 0..9) (Int) { r ∈ windef.POINT = " + p + "; r.x }\n", "", alias},
	} {
		gen := func() error {
			_, err := surfaceGen(t, "windows", map[string]string{"p.oro": head + c.src})
			return err
		}
		if err := gen(); c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: want %q, got %v", c.name, c.want, err)
		}
		if c.plant == nil {
			continue
		}
		*c.plant = true
		err := gen()
		*c.plant = false
		if c.want == "" && err == nil || c.want != "" && err != nil && strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: with the fault the same answer: %v", c.name, err)
		}
	}
}
