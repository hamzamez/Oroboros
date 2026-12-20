package eval_test

import (
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/emit"
	"github.com/hamzamez/Oroboros/eval"
	"github.com/hamzamez/Oroboros/ir"
)

// WHAT IS PROVEN OF A SPEC IS TRUE (ADR 0230): a spec's equation is in a claim's text, and the oracle computes it by its recursion, so what
// induction and the ring's laws prove of a sum, a power and a polynomial is asked again of numbers, by nothing the prover shares. It is shown able to
// fail twice: with a lemma that rests on itself a false bound is proven, and found false; and with the equation left out of the text nothing that speaks
// of a spec is asked.
func TestWhatIsProvenOfASpecIsTrue(t *testing.T) {
	run := func(src string) (held int, bad, refused string) {
		path := filepath.Join(t.TempDir(), "p.oro")
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		var proven []*ir.Func
		var tg *emit.Target
		ir.ProveHook = func(t *emit.Target, f *ir.Func) { proven, tg = append(proven, f.Clone()), t }
		err := guard(func() error { return compileNoting("go", path, true, func(string) {}) })
		ir.ProveHook = nil
		if err != nil {
			return 0, "", err.Error()
		}
		p, err := ir.Read(ir.Print(&ir.Program{Target: "go", Stage: ir.StageA, Funcs: proven}))
		if err != nil {
			t.Fatal(err)
		}
		r := rand.New(rand.NewSource(7))
		for _, f := range p.Funcs {
			for k := 0; k < 200 && bad == ""; k++ {
				var n int
				n, _, bad = runOnce(tg, f, r)
				held += n
			}
		}
		return held, bad, ""
	}
	whole := map[string]int{}
	for _, name := range []string{"sum", "horner"} {
		src, err := os.ReadFile(filepath.Join("..", "examples", "logic", name+".oro"))
		if err != nil {
			t.Fatal(err)
		}
		held, bad, refused := run(string(src))
		if bad != "" || refused != "" || held < 500 {
			t.Errorf("%s: %d claims held, false: %q, refused: %q", name, held, bad, refused)
		}
		whole[name] = held
		ir.PlantSpecUnprinted = true
		if less, _, _ := run(string(src)); less >= held {
			t.Errorf("%s: with a spec's equation left out of the text as many claims were asked, %d of %d: none of them was of the spec", name, less, held)
		}
		ir.PlantSpecUnprinted = false
	}
	t.Logf("claims held: %v", whole)

	const bound = "spec sum(t ∈ Array(Int), n ∈ Nat) (Int) { if n == 0 { 0 } else { sum(t, n - 1) + t[n - 1] } }\n" +
		"lemma b(t ∈ Array(0..100), n ∈ Nat) where n <= len(t) ensure sum(t, n) <= 50 * n { if n > 0 { assert b(t, n + 0) } }\n" +
		"export fn f(t ∈ Array(0..100)) (Int) { assert b(t, len(t)); 1 }\n"
	if _, _, refused := run(bound); !strings.Contains(refused, "n + 0 < n is false, so this is no induction") {
		t.Errorf("a false bound by itself: %q", refused)
	}
	eval.PlantInductionUngrounded = true
	held, bad, refused := run(bound)
	eval.PlantInductionUngrounded = false
	if bad == "" {
		t.Errorf("a false bound proven under the fault, and the oracle held %d claims without finding it false; %q", held, refused)
	}
	t.Logf("found: %s", bad)
}
