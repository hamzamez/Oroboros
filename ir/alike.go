package ir

import "slices"

// A CHOICE OF ONE ARM TWICE IS THAT ARM, AGAIN WHERE THE CLAIMS ARE GONE (L3, eval's sameArms). Two arms that owe different things are two while they are proven; proven, what they owed
// prints nothing (ADR 0049), and `if c { g(x) } else { h(x) }`, g and h differing in their `where` alone, would leave a test that chooses nothing. The condition is an atom made already, so
// nothing is done less. PlantAlikeArmsKept keeps the choice.
func joinAlike(f *Func) {
	if PlantAlikeArmsKept {
		return
	}
	as := map[V]V{}
	var of func(r *Region)
	of = func(r *Region) {
		if r == nil {
			return
		}
		of(r.Then)
		of(r.Else)
		var out []Stmt
		for i, s := range r.Stmts {
			for _, q := range s.Sub {
				of(q)
			}
			if s.Op == OIf && len(s.Sub) == 2 && len(s.Res) > 0 && alike(s.Sub[0], s.Sub[1]) {
				if out == nil {
					out = append(make([]Stmt, 0, len(r.Stmts)+len(s.Sub[0].Stmts)), r.Stmts[:i]...)
				}
				out = append(out, s.Sub[0].Stmts...)
				for j, v := range s.Res {
					as[v] = s.Sub[0].Args[j]
				}
				continue
			}
			if out != nil {
				out = append(out, s)
			}
		}
		if out != nil {
			r.Stmts = out
		}
		if r.T == TBranch && r.Then != nil && r.Else != nil && alike(r.Then, r.Else) { // a choice in a tail
			r.Stmts = append(r.Stmts, r.Then.Stmts...)
			r.T, r.Args, r.Cond, r.Then, r.Else = r.Then.T, r.Then.Args, 0, nil, nil
		}
	}
	of(f.Body)
	if len(as) > 0 {
		f.rename(as)
	}
}

// PlantAlikeArmsKept: see joinAlike (TestAnArmOwesItsOwnClaim).
var PlantAlikeArmsKept bool

// alike is whether two arms are one, up to the names of what each makes: the statements, with none inside another, and what they yield.
func alike(a, b *Region) bool {
	if len(a.Pis) > 0 || len(b.Pis) > 0 || a.T != b.T || a.T != TYield || len(a.Stmts) != len(b.Stmts) || len(a.Args) != len(b.Args) {
		return false
	}
	to := map[V]V{}
	same := func(xs, ys []V) bool {
		for i, x := range xs {
			if w, ok := to[x]; ok {
				x = w
			}
			if x != ys[i] {
				return false
			}
		}
		return true
	}
	for i := range a.Stmts {
		s, t := &a.Stmts[i], &b.Stmts[i]
		if !s.like(t) || !same(s.Args, t.Args) || !same(s.Store, t.Store) {
			return false
		}
		for k, v := range s.Res {
			to[v] = t.Res[k]
		}
	}
	return same(a.Args, b.Args)
}

// like is whether two statements with no region differ in their operands' names at most.
func (s *Stmt) like(t *Stmt) bool {
	return s.Op == t.Op && s.Name == t.Name && s.Mode == t.Mode && s.Type == t.Type && s.Via == t.Via && s.Scoped == t.Scoped && s.RawW == t.RawW &&
		len(s.Args) == len(t.Args) && len(s.Res) == len(t.Res) && len(s.Store) == len(t.Store) && len(s.Sub) == 0 && len(t.Sub) == 0 &&
		(s.Lit == nil) == (t.Lit == nil) && (s.Lit == nil || s.Lit.String() == t.Lit.String()) && s.Claim.Same(t.Claim)
}

// SameText is whether two functions' texts are one up to the names of their values (α-equivalence), and those of b that a's are: every statement the same in all that a pass or a printer
// reads of it, with what each value is declared to be the same too.
func SameText(a, b *Region, as, bs []V, declA, declB func(V) string) bool {
	to := map[V]V{}
	binds := func(xs, ys []V) bool {
		if len(xs) != len(ys) {
			return false
		}
		for i, x := range xs {
			if declA(x) != declB(ys[i]) {
				return false
			}
			to[x] = ys[i]
		}
		return true
	}
	uses := func(xs, ys []V) bool {
		return slices.EqualFunc(xs, ys, func(x, y V) bool { z, ok := to[x]; return ok && z == y })
	}
	var same func(a, b *Region) bool
	same = func(a, b *Region) bool {
		if a == nil || b == nil {
			return a == b
		}
		if a.T != b.T || !binds(a.Params, b.Params) || len(a.Pis) != len(b.Pis) || len(a.Stmts) != len(b.Stmts) {
			return false
		}
		for i, p := range a.Pis {
			q := b.Pis[i]
			if p.Rel != q.Rel || p.Len != q.Len || !uses([]V{p.Of}, []V{q.Of}) || !uses([]V{p.Other}, []V{q.Other}) || !binds([]V{p.V}, []V{q.V}) {
				return false
			}
		}
		for i := range a.Stmts {
			s, t := &a.Stmts[i], &b.Stmts[i]
			if s.Op != t.Op || s.Mode != t.Mode || s.Name != t.Name || s.Type != t.Type || s.Via != t.Via || s.Scoped != t.Scoped || s.Realized != t.Realized || s.FromTerm != t.FromTerm ||
				s.Lemma != t.Lemma || s.Digit != t.Digit || s.RawW != t.RawW || (s.Lit == nil) != (t.Lit == nil) || s.Lit != nil && s.Lit.String() != t.Lit.String() ||
				!s.Claim.Same(t.Claim) || s.Claim != nil && s.Claim.Asked != t.Claim.Asked || !uses(s.Args, t.Args) || !uses(s.Store, t.Store) || !slices.EqualFunc(s.Sub, t.Sub, same) || !binds(s.Res, t.Res) {
				return false
			}
		}
		if a.T == TBranch && to[a.Cond] != b.Cond {
			return false
		}
		return uses(a.Args, b.Args) && same(a.Then, b.Then) && same(a.Else, b.Else)
	}
	return binds(as, bs) && same(a, b)
}
