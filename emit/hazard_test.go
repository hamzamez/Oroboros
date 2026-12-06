package emit_test

import (
	"strings"
	"testing"

	"oroboros/emit"
	"oroboros/ir"
	"oroboros/ir/golang"
)

// THE OBLIGATIONS OF A PROGRAM ARE A FUNCTION OF THE PROGRAM AND THE TARGET
// (hazard-2026-10-02). None of these tests performs a driver's ritual: each
// makes the target's environment, reduces, and goes on. Until this step that
// gave a residual with no marks at all, and every program below compiled.

// hazardProgram is one obligation of each kind: a host function's parameter
// range, a definition's, a definition's `where`, with an argument the program
// bounds, one it does not, a literal inside and a literal outside.
func hazardProgram(body string) string {
	return `use go
use go/math/bits as bits
fn digit(x ∈ 0..9) (Int) { x + 48 }
fn half(x ∈ Int) (Int) where x >= 0 { x / 2 }
export fn f(n ∈ Int, k ∈ 0..5) (Int) { ` + body + ` }`
}

// IR_A CARRIES THEM, on the compiler that ships (ADR 0204: a line owes what it says, where it says it). Staged by the evaluator
// with nothing decided (stagedOn): an argument that is not a literal leaves a `require` of its claim; a literal at a
// definition's parameter is decided where it is staged, inside its set leaving nothing and outside it refused there; a literal
// at a host's parameter leaves its `require`, which the decision proves.
func TestIRACarriesItsObligations(t *testing.T) {
	tg, err := emit.LoadTargetLayers("go", []string{"../targets"}, []string{"../lib"})
	if err != nil {
		t.Fatal(err)
	}
	requires := func(f *ir.Func) map[string]bool {
		out := map[string]bool{}
		f.Walk(func(r *ir.Region) {
			for _, s := range r.Stmts {
				if s.Op == ir.ORequire && s.Claim != nil {
					out[s.Claim.Of] = true
				}
			}
		})
		return out
	}
	for _, c := range []struct{ body, of, why string }{
		{"bits.Len32(n)", "go/math/bits.Len32", "a host parameter's range"},
		{"digit(n)", "digit", "a definition's range"},
		{"half(n)", "half", "a definition's where"},
		{"bits.Len32(9)", "go/math/bits.Len32", "a host's literal, decided by the decision"},
	} {
		f, err := stagedOn(t, tg, hazardProgram(c.body), "")
		if err != nil {
			t.Fatalf("%s: %v", c.body, err)
		}
		if !requires(f)[c.of] {
			t.Errorf("%s: IR_A of %s carries no require of %s", c.why, c.body, c.of)
		}
	}
	for _, c := range []struct{ body, says string }{
		{"digit(12)", "digit's parameter x is declared in 0..9, and a call passes 12"},
		{"half(-4)", "half's `where` is false at a call"},
	} {
		if _, err := stagedOn(t, tg, hazardProgram(c.body), ""); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: a literal outside its contract is refused where it is staged, saying %q; got %v", c.body, c.says, err)
		}
	}
	for _, body := range []string{"digit(7)", "half(4)"} {
		f, err := stagedOn(t, tg, hazardProgram(body), "")
		if err != nil {
			t.Fatal(err)
		}
		if len(requires(f)) != 0 {
			t.Errorf("%s: a literal that satisfies a definition's contract left a require: %v", body, requires(f))
		}
	}
}

// NOTHING READS AN UNDECIDED IR AS IF IT WERE DECIDED: a function printed with its `require`s still in it is refused by the
// verifier's W9 (IR_P has none) before any printer writes a line.
func TestAnUndecidedObligationIsNotCompiled(t *testing.T) {
	tg, err := emit.LoadTargetLayers("go", []string{"../targets"}, []string{"../lib"})
	if err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{"digit(n)", "half(n)", "x = half(n); x + x"} {
		f, err := stagedOn(t, tg, hazardProgram(body), "")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := golang.FromFunc(tg, f); err == nil || !strings.Contains(err.Error(), "W9: (require …) in IR_P") {
			t.Errorf("%s: a function with its requires undecided was printed: %v", body, err)
		}
	}
}

// EVERY WAY FROM A RESIDUAL TO EMITTED TEXT DECIDES THEM. The pipeline
// (ir.Entry, through entryGo) and a backend's FromResidual each decide the
// marks they are given, by the routes the drivers use, with no set and no
// callback: what the program bounds is proven, and the rest is refused with
// the obligation's own message.
func TestEveryPipelineDecidesItsObligations(t *testing.T) {
	// refused: the old route's words (FromResidual); says: the compiler that ships's (entryGo)
	for _, c := range []struct{ body, refused, says string }{
		{"bits.Len32(k)", "", ""},
		{"digit(k)", "", ""},
		{"if n >= 0 { half(n) } else { 0 }", "", ""},
		{"digit(7)", "", ""},
		{"bits.Len32(n)", "`go/math/bits`.Len32's parameter x, declared in 0..2^32-1, requires", "Len32 requires n >= 0, which does not follow"},
		{"bits.Len32(-1)", "`go/math/bits`.Len32's parameter x is declared in 0..2^32-1, and a call passes -1", "Len32 requires -1 >= 0"},
		{"digit(n)", "digit's parameter x, declared in 0..9, requires", "digit's parameter x is in 0..9, which is not proven here"},
		{"digit(12)", "digit's parameter x is declared in 0..9, and a call passes 12", "digit's parameter x is declared in 0..9, and a call passes 12"},
		{"half(n)", "half requires n >= 0 at a call", "half requires n >= 0, which does not follow here"},
		{"half(-4)", "half's `where` is false at a call: -4 >= 0", "half's `where` is false at a call"},
	} {
		src := hazardProgram(c.body)
		_, viaEntry := entryGo(t, src)
		tg, nf, sig := normGo(t, src)
		_, viaResidual := golang.FromResidual(tg, "f", sig, nf)
		for how, err := range map[string]error{"the compiler that ships": viaEntry, "FromResidual": viaResidual} {
			want := c.refused
			if how != "FromResidual" {
				want = c.says
			}
			switch {
			case want == "" && err != nil:
				t.Errorf("%s through %s: %v", c.body, how, err)
			case want != "" && (err == nil || !strings.Contains(err.Error(), want)):
				t.Errorf("%s through %s: want a refusal naming %q, got %v", c.body, how, want, err)
			}
		}
	}
}
