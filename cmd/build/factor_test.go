package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// LEGALITY PER INSTANCE, REPRESENTATION PER SHAPE (factor-research.md, eval/factor.go): a definition called at two ranges is kept
// as one function, decided under the hull of its calls' facts, and each call computes what its instance inlined computed. The
// planted fault decides it under its first call's facts alone: the call at 4·10¹² then reads a function whose parameter is in
// 4..6, and on both triples the answer is wrong.
func TestAKeptDefinitionIsDecidedAtTheHullOfItsCalls(t *testing.T) {
	const src = `use win/print

fn mix(x) { x / 3 + x % 7 }

export fn main() {
    loop i = 0 {
        i < 3 -> { ignore(print.print_int(mix(4 + i))); again(i + 1) }
        else -> ()
    }
    loop j = 0 {
        j < 3 -> { ignore(print.print_int(mix(4000000000000 + j))); again(j + 1) }
        else -> ()
    }
}
`
	want := "5 6 8 1333333333337 1333333333338 1333333333340"
	for _, tg := range []string{"windows", "windows32"} {
		kept := eval.Factored.Kept.Get()
		out, err := buildAndRun(t, src, tg, "")
		if got := strings.Join(strings.Fields(out), " "); err != nil || got != want {
			t.Fatalf("%s: %q, %v; want %s", tg, got, err, want)
		}
		if eval.Factored.Kept.Get() == kept {
			t.Fatalf("%s: nothing kept, so the hull decided nothing", tg)
		}
		eval.PlantShapeOneInstance = true
		out, err = buildAndRun(t, src, tg, "")
		eval.PlantShapeOneInstance = false
		if got := strings.Join(strings.Fields(out), " "); err == nil && got == want {
			t.Errorf("%s: a function decided at its first call's facts answered every call right, so the hull is not witnessed", tg)
		}
	}
}

// ONE SHAPE OF SEVERAL CALLS (ADR 0214): a definition called once shares nothing, and is inlined; kept, it is a call and its
// specialization lost. The planted fault keeps the caret's definitions called once (examples/native/caret-win.oro), and windows' module
// grows, 62 to 64 kB (TinyRetroPad's four helpers were the program until it left the repository, 2026-12-21).
func TestADefinitionCalledOnceIsInlined(t *testing.T) {
	planted.Beside(t)
	module := func(plant string) string {
		out := filepath.Join(t.TempDir(), "p.ll")
		cmd := exec.Command("go", "run", "-tags", "tree", "./cmd/oro", "gen", "-root=.", "-target=windows", "-o", out, "examples/native/caret-win.oro")
		cmd.Dir = "../.."
		cmd.Env = append(witnessEnv(plant), planted.ReadsBy(t))
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%q: %v\n%s", plant, err, b)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	inlined := module("")
	if !planted.Due(t) {
		return
	}
	if kept := module("eval.PlantShapeOfOneCall"); len(kept) <= len(inlined) {
		t.Errorf("the caret's definitions called once, kept: %d bytes of module, inlined %d; want it larger, so the rule is seen", len(kept), len(inlined))
	}
}
