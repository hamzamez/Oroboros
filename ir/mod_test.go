package ir

import (
	"testing"

	"oroboros/core"
	"oroboros/emit"
)

// `mod` IS THE LANGUAGE'S DEFINITION OVER `%` (ADR 0182): after the pipeline no
// `mod` is left on a target that states none, a dividend that may be negative
// gives the term (a remainder and a comparison with 0) and a non-negative one
// the remainder alone. THE PLANTED FAULT: `mod` the host's primitive, and the
// operation is still there for the printer's closure.
func TestModIsExpandedByItsDefinition(t *testing.T) {
	count := func(f *Func) (mods, rems, lts int) {
		f.Walk(func(r *Region) {
			for i := range r.Stmts {
				switch r.Stmts[i].Op {
				case OMod:
					mods++
				case ORem:
					rems++
				case OLt:
					lts++
				}
			}
		})
		return
	}
	for _, c := range []struct {
		src    string
		wantLt bool
		name   string
	}{
		{"export fn clock(h ∈ -1000..1000) (0..23) { h mod 24 }", true, "clock"},
		{"export fn digit(n ∈ 0..1000000) (0..9) { n mod 10 }", false, "digit"},
	} {
		for _, target := range []string{"go", "js", "java"} {
			f, err := entryOn(t, target, c.src)
			if err != nil {
				t.Fatalf("%s on %s: %v", c.name, target, err)
			}
			mods, rems, lts := count(f)
			if mods != 0 || rems != 1 || (lts > 0) != c.wantLt {
				t.Errorf("%s on %s: %d mod, %d rem, %d comparison with 0; want 0, 1 and the term's comparison %v",
					c.name, target, mods, rems, lts, c.wantLt)
			}
		}
	}
	PlantModPrimitive = true
	f, err := entryOn(t, "go", "export fn clock(h ∈ -1000..1000) (0..23) { h mod 24 }")
	PlantModPrimitive = false
	if err != nil {
		t.Fatal(err)
	}
	if mods, _, _ := count(f); mods != 1 {
		t.Errorf("mod the host's primitive: the operation should stay for the printer, %d left", mods)
	}
}

// A TERM'S CLOSED OPERATION IS NOT THE PROGRAM'S (ir/decide.go, Lemma C): Go's
// checked add is a term whose ⊕ and & take the wrapped sum and the operands;
// an entry's parameter with no set has the fact ⊤ and, under -checked, a word's
// value, so ⊕ of it is closed (in W given the traps), not proven, and the
// program's count is its one addition. THE PLANTED FAULT: the term's closed
// operations counted as the program's.
func TestATermsClosedOperationIsNotTheProgramsTerm(t *testing.T) {
	src := "export fn f(a, b) {\n" +
		"    t = { var t := array { 0 }; t[0] := a + b; t }\n    t[0]\n}\n"
	count := func() int {
		tg, err := emit.LoadTarget("../targets/go")
		if err != nil {
			t.Fatal(err)
		}
		forms, err := core.Read("use go\n" + src)
		if err != nil {
			t.Fatal(err)
		}
		prog, _, err := tg.LoadProgram(forms)
		if err != nil {
			t.Fatal(err)
		}
		env, err := tg.Env(prog)
		if err != nil {
			t.Fatal(err)
		}
		q := prog.Exports[0]
		nf, err := core.Normalize(prog.Defs[q], env, core.DefaultFuel)
		if err != nil {
			t.Fatal(err)
		}
		var sigs []*core.Sig
		for _, s := range prog.Sigs {
			sigs = append(sigs, s)
		}
		_, leg, err := Entry(tg, q, q, prog.Sigs[q], emit.EtaTails(tg, nf), sigs, true, nil)
		if err != nil {
			t.Fatal(err)
		}
		return leg.Ops
	}
	if n := count(); n != 1 {
		t.Errorf("the program's count: %d operations, want 1 (its addition)", n)
	}
	PlantTermClosedCounted = true
	n := count()
	PlantTermClosedCounted = false
	if n <= 1 {
		t.Errorf("the term's closed operations counted: %d, want more than 1", n)
	}
}
