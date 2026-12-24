package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir/js"
	"github.com/hamzamez/oroboros/planted"
)

// A MAP'S LENGTH ON JAVASCRIPT is a variable beside the plain object its integer keys are held in, where a loop asks it (the browser review of 2026-12-24, 3.1): 1 more where a key is new, the same where it was there, and none for a map
// handed out of the block it was made in, or that two paths may have made.
func TestAMapsLengthIsKeptBesideIt(t *testing.T) {
	planted.Beside(t)
	const src = `use io
fn grown(n ∈ 0..100, step ∈ 1..9) (Int) {
    var m := map(64)
    ignore(loop i = 0 {
        i >= n -> i
        len(m) < 60 -> { m[(i * step) / 2] := i; again(i + 1) }
        else -> i
    })
    len(m)
}
fn made(n ∈ 0..100) (Map(Int, Int)) {
    var a := map(64)
    ignore(loop i = 0 { if i < n && len(a) < 60 { a[i / 2] := i; again(i + 1) } else { i } })
    a
}
export fn main() () {
    ignore(io.print_int(grown(40, 1))); ignore(io.print_int(grown(100, 2))); ignore(io.print_int(grown(0, 3)))
    loop k = 0 {
        if k < 3 {
            m = if k == 1 { abandon("no") } else { made(20 + k) }
            t = loop i = 0, s = 0 { if i < 3 { again(i + 1, s + len(m)) } else { s } }
            ignore(io.print_int(t)); again(k + 2)
        }
    }
    n = loop j = 0 { m = made(j + 9); if len(m) > 7 || j >= 50 { m } else { again(j + 1) } }
    ignore(loop i = 0, s = 0 { if i < 3 { again(i + 1, s + len(n)) } else { ignore(io.print_int(s)); s } })
}
`
	const want = "20 60 0 30 33 24"
	for _, target := range []string{"browser", "go"} {
		if got, err := runOn(t, src, target); err != nil || strings.Join(strings.Fields(got), " ") != want {
			t.Errorf("%s: %q, want %s: %v", target, got, want, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	js.PlantLengthOutOfItsBlock = true
	got, err := runOnMayFail(t, src, "browser")
	js.PlantLengthOutOfItsBlock = false
	if err == nil && strings.Join(strings.Fields(got), " ") == want {
		t.Error("the length of a map handed out of its block was read there, and the run went well")
	}
	listed := func() int {
		out := filepath.Join(t.TempDir(), "p.js")
		p := filepath.Join(t.TempDir(), "p.oro")
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := run("../../targets", p, "browser", out, "../../lib", false, false, ""); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Count(string(b), "Object.keys(")
	}
	kept := listed()
	js.PlantLengthListed = true
	if n := listed(); n <= kept {
		t.Errorf("the keys are listed %d times where the length is kept and %d where it is not", kept, n)
	}
	js.PlantLengthListed = false
}
