package ir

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
