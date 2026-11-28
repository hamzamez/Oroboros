package emit

import (
	"hash/maphash"
	"sync"
)

// AN ENTAILMENT IS A FUNCTION OF ITS QUESTION, SO IT IS TABULATED
// (docs/rendercost-research.md, proposal D; entailmemo-2026-11-28).
//
// The refinement layer's entailment, Γ ⊢ g ≤ 0, is decided by entailsFM, which
// reads only Γ's inequalities and equations (f.le and f.eq, through substituted
// and substitute) and the goal: no other field of the fact set, and no planted
// fault (linear.go's switches act where a linear term is built, before any
// question is asked). So its answer is a function of (le, eq, g), and the same
// question asked twice has one answer. One render build asked 114,529 questions,
// 94,508 of them (82.5%) asked before, 12.8 s of the build in them.
//
// The key is that question, hashed: each inequality in its order, the equations
// as a multiset of (name, term), the goal, each term by an order-free multiset
// hash of its (variable, coefficient) pairs kept on the term (a term is not
// changed once stored; the checked mode recomputes every kept hash). The first
// key printed every term (linear.String) at every question and cost 6.6 s of
// render's 8.2 s in the table; 128 bits, maphash under two independent seeds,
// so two different questions collide with probability 2⁻¹²⁸ each. The
// table is the process's: a pure function needs no scope. It is cleared when
// it passes entailMemoMax entries, so a long test process's memory is bounded.

// PlantEntailMemoOff decides every question afresh.
var PlantEntailMemoOff bool

// PlantEntailMemoChecked decides every question afresh at a hit too, and counts
// a hit whose recorded answer differs (TestTheEntailmentMemoChangesNoAnswer).
var PlantEntailMemoChecked bool

// PlantEntailKeyNoEq keys a question without its equations: two fact sets
// differing only in an equation then share an answer, which the checked mode
// must see.
var PlantEntailKeyNoEq bool

const entailMemoMax = 1 << 20

var (
	entailMu       sync.Mutex
	entailMemo     = map[[2]uint64]bool{}
	entailSeeds    = [2]maphash.Seed{maphash.MakeSeed(), maphash.MakeSeed()}
	entailHits     int // for the tests
	entailMismatch int
)

// termHash is l's hash under seed i, a multiset hash of its (variable,
// coefficient) pairs and its constant: Σ H(v, c) + H(konst) mod 2⁶⁴, the same
// whatever order its map yields them (Clarke et al., "Incremental multiset hash
// functions", 2003), so no name is sorted. Kept on the term, computed once.
func termHash(l *linear) [2]uint64 {
	if l.hashed && !PlantEntailMemoChecked {
		return l.hk
	}
	var k [2]uint64
	for i, seed := range entailSeeds {
		var sum uint64
		for v, c := range l.coef {
			var h maphash.Hash
			h.SetSeed(seed)
			h.WriteString(v)
			h.WriteByte(0)
			writeInt(&h, c)
			sum += h.Sum64()
		}
		var h maphash.Hash
		h.SetSeed(seed)
		h.WriteByte(1)
		writeInt(&h, l.konst)
		k[i] = sum + h.Sum64()
	}
	if l.hashed && k != l.hk {
		// a term changed after it was hashed: the table's premise fails
		entailMu.Lock()
		entailMismatch++
		entailMu.Unlock()
	}
	l.hk, l.hashed = k, true
	return k
}

func writeInt(h *maphash.Hash, c int64) {
	var b [8]byte
	for j := 0; j < 8; j++ {
		b[j] = byte(uint64(c) >> (8 * j))
	}
	h.Write(b[:])
}

// entailKey is the question's hash: the inequalities in order, the equations
// as a multiset of (name, term) pairs, the goal.
func entailKey(f *facts, goal *linear) [2]uint64 {
	var k [2]uint64
	for i, seed := range entailSeeds {
		var h maphash.Hash
		h.SetSeed(seed)
		var b [8]byte
		put := func(x uint64) {
			for j := 0; j < 8; j++ {
				b[j] = byte(x >> (8 * j))
			}
			h.Write(b[:])
		}
		for _, l := range f.le {
			put(termHash(l)[i])
		}
		h.WriteByte(0)
		var eqs uint64
		if !PlantEntailKeyNoEq {
			for n, l := range f.eq {
				var e maphash.Hash
				e.SetSeed(seed)
				e.WriteString(n)
				e.WriteByte(0)
				t := termHash(l)[i]
				for j := 0; j < 8; j++ {
					b[j] = byte(t >> (8 * j))
				}
				e.Write(b[:])
				eqs += e.Sum64()
			}
		}
		put(eqs)
		put(termHash(goal)[i])
		k[i] = h.Sum64()
	}
	return k
}

// entailsMemo is entailsFM through the table.
func (f *facts) entailsMemo(goal *linear) bool {
	if PlantEntailMemoOff {
		return f.entailsFM(goal)
	}
	k := entailKey(f, goal)
	entailMu.Lock()
	v, hit := entailMemo[k]
	entailMu.Unlock()
	if hit {
		entailMu.Lock()
		entailHits++
		entailMu.Unlock()
		if PlantEntailMemoChecked {
			if fresh := f.entailsFM(goal); fresh != v {
				entailMu.Lock()
				entailMismatch++
				entailMu.Unlock()
				return fresh
			}
		}
		return v
	}
	v = f.entailsFM(goal)
	entailMu.Lock()
	if len(entailMemo) >= entailMemoMax {
		entailMemo = map[[2]uint64]bool{}
	}
	entailMemo[k] = v
	entailMu.Unlock()
	return v
}

// EntailMemoStats is the table's hits and checked mismatches since its reset,
// for the witness (TestTheEntailmentMemoChangesNoAnswer).
func EntailMemoStats() (hits, mismatches int) {
	entailMu.Lock()
	defer entailMu.Unlock()
	return entailHits, entailMismatch
}

// ResetEntailMemo empties the table and its counts.
func ResetEntailMemo() {
	entailMu.Lock()
	defer entailMu.Unlock()
	entailMemo = map[[2]uint64]bool{}
	entailHits, entailMismatch = 0, 0
}
