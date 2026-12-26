package emit

import (
	"fmt"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// InPlace is one component of a threaded result that is an argument's own
// storage handed back (Prim.InPlace, ADR 0070).
type InPlace struct{ Result, Arg int }

// THE ALGEBRA (host-buffers.md §1, ADR 0070). A host call that writes a buffer
// is aspect 1, and aspect 1 is two arrows:
//
//	a write-borrow       B ⊸ B ⊗ R,  the B handed back the SAME storage as the B given
//	a consume-and-return B ⊸ B ⊗ R,  the B handed back storage the host returns,
//	                                  possibly new (an append that grows)
//
// The core needs only the threaded arrow, B ⊗ R, the state-passing translation's
// (core/place.go). The host's own call returns R for a write-borrow and B ⊗ R
// for a consume. So a write-borrow's handed-back B is the identity on its
// argument, and a host primitive whose results are R alone is the call a Go
// programmer writes, `n := hex.Encode(dst, src)`, with no closure to manufacture
// the pair.

// HostResults are the results the host's own call gives: the threaded results
// without the in-place components.
func HostResults(p Prim) []string {
	all := p.Results
	if len(all) == 0 && p.Result != "" {
		all = []string{p.Result}
	}
	if len(p.InPlace) == 0 {
		return all
	}
	skip := map[int]bool{}
	for _, ip := range p.InPlace {
		skip[ip.Result] = true
	}
	var out []string
	for j, r := range all {
		if !skip[j] {
			out = append(out, r)
		}
	}
	return out
}

// HostName is the name of the primitive the IR calls for a primitive with
// in-place components. The `#` keeps a program from writing it.
func HostName(q string) string { return "#host:" + strings.ReplaceAll(q, ".", ":") }

// hostPrims derives, for each primitive with in-place components, the host
// primitive the IR calls: its arguments, template, purity and imports, and the
// host's own results. It runs after the retractions, so a fallible write-borrow's
// raw call is the one derived from, its components the host's values.
func (tg *Target) hostPrims() error {
	var names []string
	for n, p := range tg.Prims.All() {
		if len(p.InPlace) > 0 {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		p := tg.Prims.At(n)
		for _, ip := range p.InPlace {
			if ip.Arg >= len(p.Args) || !strings.HasPrefix(p.Args[ip.Arg], "buffer ") {
				return fmt.Errorf("%s: an in-place result is argument %d, which is no buffer", n, ip.Arg+1)
			}
		}
		res := HostResults(p)
		if len(res) == 0 {
			return fmt.Errorf("%s writes its buffer in place and its host returns nothing: "+
				"a host that returns nothing is a `stmt`, and one that lends two buffers is not built (ADR 0070)", n)
		}
		h := p
		h.Name, h.InPlace, h.Host, h.Ensures, h.Retract = HostName(n), nil, "", nil, nil
		if len(p.New) > 0 && !PlantGiftUnmoved { // what is given is said by its place among the header's answers, and the host has none of the buffers handed back before it
			h.New = nil
			moved := func(j int) int {
				at := j
				for _, ip := range p.InPlace {
					if ip.Result < j {
						at--
					}
				}
				return at
			}
			for _, j := range p.New {
				h.New = append(h.New, moved(j))
			}
			if len(p.Holding) > 0 {
				h.Holding = map[int]int{}
				for i, j := range p.Holding {
					h.Holding[i] = moved(j)
				}
			}
		}
		h.Result, h.Results = "", nil
		if len(res) == 1 {
			h.Result = res[0]
		} else {
			h.Results = res
		}
		tg.SetPrim(h.Name, h)
		p.Host = h.Name
		tg.SetPrim(n, p)
	}
	return nil
}

// lendingStatement is the write-borrow of a host that returns nothing, B ⊸ B ⊗ 1,
// and B ⊗ 1 ≅ B: the threaded result is the buffer alone, and a host statement's
// value is an argument, so it is that one, wherever the header has it (Value). Its
// storage is its own, so its length is (a theorem of the arrow and no `ensure`). A
// statement returns no storage, so `x'` among its results is refused: read as the
// first argument, a writer whose buffer came second handed back its source.
func lendingStatement(p *Prim, path string) error {
	if p.Kind != "stmt" {
		return nil
	}
	if p.Result != "" && core.IsBuffer(p.Result) && len(p.InPlace) == 0 && !PlantStatementFirst {
		x := "x"
		for i, a := range p.Args {
			if core.IsBuffer(a) && i < len(p.Names) && p.Names[i] != "" {
				x = core.Spell(p.Names[i])
			}
		}
		return fmt.Errorf("%s: %s is a host statement, which returns nothing, and its header hands back %s': leave the "+
			"result out, and %s is the buffer after the call, its own storage (ADR 0070)", path, core.ShowName(p.Name), x, x)
	}
	if len(p.InPlace) != 1 || len(p.Results) > 0 || p.InPlace[0].Result != 0 || p.InPlace[0].Arg >= len(p.Args) ||
		!core.IsBuffer(p.Args[p.InPlace[0].Arg]) {
		return nil
	}
	at := p.InPlace[0].Arg
	p.Value, p.InPlace = at, nil
	if PlantStatementFirst {
		p.Value = 0
	}
	return nil
}

// PlantStatementFirst reads a lending statement's value as its first argument, as
// before: a writer whose buffer comes second hands back its source
// (TestAStatementOverABuffer).
var PlantStatementFirst bool

// PlantGiftUnmoved leaves an answer's gift at its place among the header's answers, a lent buffer's before it counted, as before (TestAGiftBesideALentTable).
var PlantGiftUnmoved bool
