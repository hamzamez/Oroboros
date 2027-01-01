package eval

import (
	"slices"

	"github.com/hamzamez/oroboros/ir"
)

// A DEFINITION'S LOOPS END WHERE ITS CLAIM IS PROVEN (onceends-2027-01-01). Whether a loop ends is a question of the definition: proven at unknowns of its header's sets, it is so at every argument a call may give, and a copy staged at
// arguments known is the same loop from some of the same states. It was asked of each copy, among the facts of the program it was copied into, and a copy of a body proven whole is staged without that body's claims, so union-find's `find`
// ended where it is proven and nowhere else. So the ends are found where the claim is, of the loops the definition itself writes and of no other's, and kept by the order they are written in, which is the same in every program.

// PlantEndsOfEachCopy asks each copy whether its loops end, as before (TestALoopEndsOnce).
var PlantEndsOfEachCopy bool

// PlantEndsOfThoseItCalls keeps with a definition the ends of the loops of what it calls too, proven at the arguments it gives (TestALoopEndsOnce).
var PlantEndsOfThoseItCalls bool

// endsIn says of name's loops, in order, which are proven to end in f, its body at unknowns as it was before its claims were decided, which they now are.
func (p *Program) endsIn(name string, f *ir.Func) []byte {
	nodes := p.loopsOf(name)
	out := make([]byte, len(nodes))
	if f == nil || len(nodes) == 0 {
		return out
	}
	ends := ir.LoopsEnding(p.Target, f)
	for i, n := range nodes {
		if ends[n] {
			out[i] = 1
		}
	}
	if PlantEndsOfThoseItCalls {
		if p.endsAt == nil {
			p.endsAt = map[int]bool{}
		}
		for n, is := range ends {
			p.endsAt[n] = p.endsAt[n] || is
		}
	}
	return out
}

// asItWas is f for endsIn, nil where name writes no loop.
func (p *Program) asItWas(name string, f *ir.Func) *ir.Func {
	if PlantEndsOfEachCopy || len(p.loopsOf(name)) == 0 {
		return nil
	}
	return f.Clone()
}

// endsKept keeps what endsIn said of name.
func (p *Program) endsKept(name string, ends []byte) {
	if !slices.Contains(ends, 1) || PlantEndsOfEachCopy {
		return
	}
	if p.ends == nil {
		p.ends, p.endsAt = map[string][]byte{}, orNew(p.endsAt)
	}
	p.ends[name] = ends
	if nodes := p.loopsOf(name); len(nodes) == len(ends) {
		for i, n := range nodes {
			p.endsAt[n] = p.endsAt[n] || ends[i] == 1
		}
	}
}

func orNew(m map[int]bool) map[int]bool {
	if m == nil {
		m = map[int]bool{}
	}
	return m
}

// endsOfWhole are the ends of a definition proven whole, whose proof may be one a compile before made: found with it, or read where it is stored, or asked once more.
func (p *Program) endsOfWhole(name, text string, found []byte) {
	if PlantEndsOfEachCopy || len(p.loopsOf(name)) == 0 {
		return
	}
	get, put := ir.Keeps(p.Target, "ends", name, text)
	if found == nil && get != nil {
		if b := get(); len(b) == len(p.loopsOf(name)) {
			p.endsKept(name, b)
			return
		}
	}
	if found == nil {
		f, err := p.stagedAtUnknowns(name)
		if err != nil {
			return
		}
		found = p.endsIn(name, f)
	}
	if put != nil {
		put(found)
	}
	p.endsKept(name, found)
}

// endsMarked marks the loops of f that are copies of one proven to end.
func (p *Program) endsMarked(f *ir.Func) {
	if len(p.endsAt) == 0 {
		return
	}
	f.Walk(func(r *ir.Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == ir.OLoop && p.endsAt[s.Node] {
				s.Halts, s.HaltsAsked = true, true
			}
		}
	})
}
