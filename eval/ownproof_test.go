package eval

import (
	"path/filepath"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A PROOF IS OF ITS DEFINITION'S TEXT ALONE, since its verdict is stored under that text for every program that has it. How often a definition is called, which decides whether its claims are taken as proven or proven where it stands, was
// counted from the program's entries inside another's proof too: a program that asked for two roads was refused from an empty store and accepted after one that asked for one (libowed-2026-12-26).
func TestAProofIsOfItsTextAlone(t *testing.T) {
	planted.Beside(t)
	tg, err := emit.LoadTargetLayers("go", []string{filepath.Join("..", "targets")}, []string{filepath.Join("..", "lib")})
	if err != nil {
		t.Fatal(err)
	}
	// what `low` is in the proof of `mid`, and in the program itself, where the program calls mid by one path and by three
	asked := func(calls string) (inProof, inProgram, after int) {
		forms, err := core.ReadModule("fn low(n ∈ 0..9) (0..10) { n + 1 }\nfn mid(n ∈ 0..9) (0..10) { low(n) }\nfn twice(n ∈ 0..9) (0..20) { low(n) + low(n) }\nexport fn f(n ∈ 0..9) (Int) { "+calls+" }\n", "x.oro", "x")
		if err != nil {
			t.Fatal(err)
		}
		r, err := core.LoadResolved(forms, core.SearchPath([]string{filepath.Join("..", "lib")}), tg)
		if err != nil {
			t.Fatal(err)
		}
		p := New(tg, r)
		name := func(n string) string {
			for d := range p.Defs {
				if core.ShowName(d) == n || d == "x."+n {
					return d
				}
			}
			t.Fatalf("no %s among the definitions", n)
			return ""
		}
		inProgram = p.paths(name("low"))
		end := p.proves(name("mid"))
		inProof = p.paths(name("low"))
		two := p.proves(name("twice")) // a proof asked within another is its own
		if n := p.paths(name("low")); n != 2 && !PlantProofByItsProgram {
			t.Errorf("%s: in twice's proof low is come to by %d paths; want its two", calls, n)
		}
		two()
		end()
		return inProof, inProgram, p.paths(name("low"))
	}
	for _, c := range []struct {
		calls string
		paths int
	}{{"mid(n)", 1}, {"mid(n) + mid(n) + mid(n)", 3}} {
		if in, of, after := asked(c.calls); in != 1 || of != c.paths || after != of {
			t.Errorf("%s: low is come to by %d paths in mid's proof, by %d in the program and %d after; want 1, %d, %d", c.calls, in, of, after, c.paths, c.paths)
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantProofByItsProgram = true
	in, _, _ := asked("mid(n) + mid(n) + mid(n)")
	PlantProofByItsProgram = false
	if in != 3 {
		t.Errorf("counted from the program, as before: %d paths in mid's proof, want its 3; the test sees nothing", in)
	}
}
