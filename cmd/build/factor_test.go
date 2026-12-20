package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/eval"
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
		kept := eval.Factored.Kept
		out, err := buildAndRun(t, src, tg, "")
		if got := strings.Join(strings.Fields(out), " "); err != nil || got != want {
			t.Fatalf("%s: %q, %v; want %s", tg, got, err, want)
		}
		if eval.Factored.Kept == kept {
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
// specialization lost. The planted fault keeps TinyRetroPad's four helpers, each called once, and its executable grows.
func TestADefinitionCalledOnceIsInlined(t *testing.T) {
	size := func() int64 {
		exe := filepath.Join(t.TempDir(), "p.exe")
		if err := run("../../targets", filepath.Join("..", "..", "examples", "trp", "trp.oro"), "windows", exe, "../../lib", false, false, ""); err != nil {
			t.Fatal(err)
		}
		st, err := os.Stat(exe)
		if err != nil {
			t.Fatal(err)
		}
		return st.Size()
	}
	inlined := size()
	eval.PlantShapeOfOneCall = true
	kept := size()
	eval.PlantShapeOfOneCall = false
	if kept <= inlined {
		t.Errorf("trp.exe with its helpers called once kept: %d bytes, inlined %d; want it larger, so the rule is seen", kept, inlined)
	}
}
