package ir

// WHAT IS ONE VALUE IS ASKED ABOUT ONCE (ADR 0239 item 1, carried-research §5 step 2; names-2026-12-14). A test gives a value a name in each of its arms, with what the test shows of it (a π); the name is the identity on the value. Whatever is asked of a value, how it is held, who owns
// it, what made it, is asked of the value, so a question goes by the name's root. The rule was written out by hand in some twenty-five places, nine of them this loop letter for letter, and the one that chooses the
// double word had it for a name's uses and not for its reading: `x / 2^62` was computed in two words, and `if x > 2^40 { x / 2^62 } else …` in integers of any size.
type names map[V]V

// namesOf are the names f's tests give.
func namesOf(f *Func) names {
	n := names{}
	f.Walk(func(r *Region) { n.say(r) })
	return n
}

// say takes the names a region gives.
func (n names) say(r *Region) {
	for _, p := range r.Pis {
		n[p.V] = p.Of
	}
}

// root is the value v is a name of, v itself where it is no name.
func (n names) root(v V) V {
	for {
		u, ok := n[v]
		if !ok {
			return v
		}
		v = u
	}
}

// rename reads each name of n by its value, wherever f says it, and the names may be taken out. Written four times, three of them forgot a table's storage (Store), whose size is a value as any.
func (f *Func) rename(n names) {
	if len(n) == 0 {
		return
	}
	all := func(vs []V) []V { // written anew where a name is in it: a list may be another function's too
		for i, v := range vs {
			if n.root(v) == v {
				continue
			}
			out := append([]V(nil), vs...)
			for j := i; j < len(out); j++ {
				out[j] = n.root(out[j])
			}
			return out
		}
		return vs
	}
	f.Walk(func(r *Region) {
		for i := range r.Pis {
			r.Pis[i].Of, r.Pis[i].Other = n.root(r.Pis[i].Of), n.root(r.Pis[i].Other)
		}
		for i := range r.Stmts {
			r.Stmts[i].Args = all(r.Stmts[i].Args)
			if !PlantStoreNotRenamed {
				r.Stmts[i].Store = all(r.Stmts[i].Store)
			}
		}
		r.Args = all(r.Args)
		if r.T == TBranch {
			r.Cond = n.root(r.Cond)
		}
	})
}

// PlantStoreNotRenamed leaves the names in a table's storage (TestARenamingReachesTheStorage).
var PlantStoreNotRenamed bool

// isTerm is whether s's result is its operation's value over ℤ, so that what is known of the one is known of the other. ONE COMPUTED MODULO THE WORD IS NOT: its result is the term's residue (Fuse, HoldResidues). Read as the term, a product computed wrapping for a reader `mod 2^40` was the product another read `mod 890181671`:
// the prover gives a value its term's name, the wrapped one is in the word, and so the true one was proven to be and was computed in it, a wrong answer (modes-2026-12-14). What reads a value through what makes it (the prover's def, the intervals') reads no other. PlantWrapIsItsTerm.
func (s *Stmt) isTerm() bool {
	return s.Mode != MWrap && s.Mode != MWrapPair || PlantWrapIsItsTerm
}

// PlantWrapIsItsTerm takes an operation computed modulo the word for its value over ℤ (TestAWrappedOperationIsNotItsTerm).
var PlantWrapIsItsTerm bool
