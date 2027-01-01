package ir

import (
	"maps"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// TWO READS OF ONE PLACE WITH NO WRITE BETWEEN ARE ONE VALUE (slotset-2026-12-24): get ∘ get = get, and a read after a write is what was written, get ∘ set(v) = v, the laws of a lens (Foster et al. 2007).
//
// A cell a kept function shares with its program is read by a call at each mention, and each was a value of its own, so `left == 0 -> …; else -> left := left - 1` was refused: the guard's fact was the first
// read's. What may come between is the effects' (effect.go): any call that may run a function of the program's, a step's lock, a write of the leaf. A loop's body is entered with what the whole loop leaves
// alone, a function's with nothing.

// ReadForClaim says that what was read since from is read for a claim of the place and by no code of the program's: it is what is known to be there, where something is, and no
// read of the program's is taken for it, which would move the program's own to where the claim is asked.
func (b *Builder) ReadForClaim(from V) {
	for v := from; v < b.Next(); v++ {
		if b.forClaim == nil {
			b.forClaim = map[V]bool{}
		}
		b.forClaim[v] = true
	}
}

// PlantRereadBlind keeps a read across the calls between (TestAKeptCellsSetIsItsStores).
var PlantRereadBlind bool

// PlantReadAtEach leaves each read its own, as before (TestAClaimedCallReadsOnlyWhatItsEnsureNames).
var PlantReadAtEach bool

// PlantEntryReadAtEach leaves each read of an entry of a state's table its own (TestAKeptFunctionFillsATable).
var PlantEntryReadAtEach bool

func rereads(tg *emit.Target, f *Func) {
	if PlantReadAtEach {
		return
	}
	fx, same := EffectsOf(tg, f.Body), names{}
	// what was read: a leaf, or one entry of a leaf that is a table, by its index, a constant's or a value's (a select after a store at its index is what was stored, and a store at another that may be the same one leaves nothing known)
	type entry struct {
		slotLeaf
		i V
		k string
	}
	type have map[entry]V
	consts, is := map[V]string{}, namesOf(f)
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OConst && s.Lit != nil && s.Lit.Kind == core.KInt && len(s.Res) == 1 {
				consts[s.Res[0]] = s.Lit.String()
			}
		}
	})
	entryAt := func(at slotLeaf, i V) entry {
		for w, ok := same[i]; ok || is.root(i) != i; w, ok = same[i] { // and what a guard has named again is the index it was
			if i = is.root(i); ok {
				i = w
			}
		}
		if k := consts[i]; k != "" {
			return entry{at, -1, k}
		}
		return entry{at, i, ""}
	}
	after := func(in have, s *Stmt) have {
		out := maps.Clone(in)
		for _, p := range fx.Stmt(s).Writes {
			switch {
			case p.kind == inSlot && p.leaf >= 0:
				maps.DeleteFunc(out, func(at entry, _ V) bool { return at.slotLeaf == slotLeaf{p.slot, p.leaf} })
			case p.kind != inCell && !PlantRereadBlind: // the world's: what a host's call may run; or a lock's
				return have{}
			}
		}
		return out
	}
	var walk func(r *Region, in have)
	walk = func(r *Region, in have) {
		for _, p := range r.Pis {
			for at, v := range in {
				if v == p.Of {
					in[at] = p.V
				}
			}
		}
		keep := r.Stmts[:0]
		for i := range r.Stmts {
			s := r.Stmts[i]
			n, k, op, isSlot := slotLeafOf(s.Name)
			isSlot = isSlot && s.Op == OCall
			at := entry{slotLeaf{n, k}, -1, ""}
			if isSlot && (op == "at" || op == "put") && !PlantEntryReadAtEach {
				at = entryAt(at.slotLeaf, s.Args[0])
			}
			if isSlot && (op == "get" || op == "at" && !PlantEntryReadAtEach) && len(s.Res) == 1 && plainLeaf(f.Types[s.Res[0]]) {
				if v, ok := in[at]; ok {
					same[s.Res[0]] = v
					continue
				}
				if !s.ForClaim {
					in[at] = s.Res[0]
				}
				keep = append(keep, s)
				continue
			}
			left := after(in, &s)
			for _, sub := range s.Sub {
				switch s.Op {
				case OIf:
					walk(sub, maps.Clone(in))
				case OFn:
					walk(sub, have{})
				default:
					walk(sub, maps.Clone(left))
				}
			}
			if in = left; isSlot && op == "set" && len(s.Args) == 1 && plainLeaf(f.Types[s.Args[0]]) {
				in[at] = s.Args[0]
			} else if isSlot && op == "put" && len(s.Args) == 2 && plainLeaf(f.Types[s.Args[1]]) && !PlantEntryReadAtEach {
				in[at] = s.Args[1]
			}
			keep = append(keep, s)
		}
		r.Stmts = keep
		if r.T == TBranch {
			walk(r.Then, maps.Clone(in))
			walk(r.Else, maps.Clone(in))
		}
	}
	walk(f.Body, have{})
	f.rename(same)
}

// plainLeaf is a leaf that is a value and no storage: an integer or a Boolean.
func plainLeaf(ty string) bool {
	return ty == "int" || ty == "bool" || len(ty) > 4 && ty[:4] == "int "
}
