package ir

import "github.com/hamzamez/oroboros/emit"

// THE MUTABLE BIGNUM, ON THE IR.
//
// Go's math/big writes into its receiver, so `d.Mul(a, b)` computes a·b into
// storage d instead of allocating. Whose an object is, is the one fixed point's
// (release.go, ownership, its resources the host's integers); which object an
// operation of a loop computes into is the pool's (bigpool.go), an operand's
// that dies there being the case that asks for no spare one.
//
// Java's BigInteger and JavaScript's BigInt are immutable: those targets
// declare no destination forms, and nothing is written into.

var bigDest = map[string]string{"big+": "big+!", "big-": "big-!", "big*": "big*!", "big/": "big/!", "big%": "big%!"}

type reuse struct {
	tg   *emit.Target
	f    *Func
	def  map[V]*Stmt
	pis  map[V]V
	objs *relCtx // the relations of the host's integers
	own  map[V]bool
}

func reuseBig(tg *emit.Target, f *Func) {
	u := &reuse{tg: tg, f: f, def: map[V]*Stmt{}, pis: map[V]V{}}
	var loops []*Stmt
	var walk func(r *Region)
	walk = func(r *Region) {
		for _, pi := range r.Pis {
			u.pis[pi.V] = pi.Of
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, v := range s.Res {
				u.def[v] = s
			}
			for _, sub := range s.Sub {
				walk(sub)
			}
			if s.Op == OLoop {
				loops = append(loops, s)
			}
		}
		if r.T == TBranch {
			walk(r.Then)
			walk(r.Else)
		}
	}
	walk(f.Body)
	pre := map[*Stmt][]Stmt{}
	for _, l := range loops { // the inner first
		u.pooled(l, pre)
	}
	insertBefore(f, pre)
}

// obj follows a value to the one it renames: a π's source.
func (u *reuse) obj(v V) V {
	return names(u.pis).root(v)
}

func destSource(name string) (string, bool) {
	for src, d := range bigDest {
		if d == name {
			return src, true
		}
	}
	return "", false
}

// PlantStoredStillOwned writes into the object a table holds (modes.go: a store borrows it): a power's table is then all
// its last entry (TestATableIsRepresentedPositionByPosition).
var PlantStoredStillOwned bool

// readsIn reports a read of a holder in statements and every region they own.
func readsIn(ss []Stmt, h map[V]bool) bool {
	for _, s := range ss {
		for _, a := range s.Args {
			if h[a] {
				return true
			}
		}
		for _, sub := range s.Sub {
			if readsRegion(sub, h) {
				return true
			}
		}
	}
	return false
}

func readsRegion(r *Region, h map[V]bool) bool {
	for _, pi := range r.Pis {
		if h[pi.Of] || (pi.Other >= 0 && h[pi.Other]) {
			return true
		}
	}
	return readsIn(r.Stmts, h) || readsExit(r, h)
}

// readsExit is a read in a region's terminator, and in its arms for a branch.
func readsExit(r *Region, h map[V]bool) bool {
	for _, a := range r.Args {
		if h[a] {
			return true
		}
	}
	if r.T == TBranch {
		return h[r.Cond] || readsRegion(r.Then, h) || readsRegion(r.Else, h)
	}
	return false
}
