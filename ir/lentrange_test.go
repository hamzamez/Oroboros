package ir

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// EACH LENT BUFFER KEEPS ITS RANGE: dups' walk writes two, a path and a size, and the size's table holds 0..2^62-1 by the
// analysis; its class's type says so, and every buffer a λ is lent there says a range (dups-2026-12-20). With the lent
// parameters fixed at their written types, as before, the sizes' class is the word's, and the judge owed eight ranges.
func TestEachLentBufferKeepsItsRange(t *testing.T) {
	planted.Beside(t)
	ranged := func() (n, of int) {
		_, p := compileFinal(t, "examples/os/dups.oro", "go")
		for _, f := range p.Funcs {
			f.Walk(func(r *Region) {
				for _, s := range r.Stmts {
					if s.Op != OFn || len(s.Args) < 2 {
						continue
					}
					ps := s.Sub[0].Params
					for _, q := range ps[len(ps)-len(s.Args):] {
						el := core.ArrayElem(unbuffer(f.Types[q]))
						if el == "" || el == "go.bytestring" {
							continue
						}
						of++
						if _, _, ok := core.RangeEnds(el); ok {
							n++
						}
					}
				}
			})
		}
		return
	}
	if n, of := ranged(); of == 0 || n != of {
		t.Fatalf("%d of the %d lent buffers of integers say a range; want every one", n, of)
	}
	if planted.Due(t) {
		PlantLentParamsFixed = true
		defer func() { PlantLentParamsFixed = false }()
		if n, of := ranged(); of == 0 || n == of {
			t.Errorf("with the lent parameters fixed, %d of %d say a range; want one at least to lose it", n, of)
		}
	}
}

// A CELL SAYS WHAT IT HOLDS: dups' count of files and its status are cells its walk writes, 0..100000 and 0..1 by what is put
// there; the text says so, where the judge reads them. Said as the bare word, as before, each read was owed a reason.
func TestACellSaysWhatItHolds(t *testing.T) {
	planted.Beside(t)
	cells := func() (said []string) {
		_, p := compileFinal(t, "examples/os/dups.oro", "go")
		for _, f := range p.Funcs {
			f.Walk(func(r *Region) {
				for _, s := range r.Stmts {
					if s.Op == OCellRef {
						said = append(said, f.Types[s.Res[0]])
					}
				}
			})
		}
		return
	}
	if got := strings.Join(cells(), ", "); got != "cell int 0 100000, cell int 0 1, cell int 0 1" {
		t.Fatalf("dups' cells say %q; want cell int 0 100000, cell int 0 1, cell int 0 1", got)
	}
	if planted.Due(t) {
		PlantCellsUnranged = true
		defer func() { PlantCellsUnranged = false }()
		if got := strings.Join(cells(), ", "); got != "cell int, cell int, cell int" {
			t.Errorf("with cells unranged, they say %q; want the bare word", got)
		}
	}
}
