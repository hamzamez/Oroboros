package ir

// THEOREM E THROUGH A CALL. A guard a function of the program answers implies, at its caller, what the function's body implies of
// that result: along each route of the body to a yield where the result may be b, the route's literals, each read at the caller by
// what it is of there, a parameter its argument and a yielded value the call's result; a literal of the body's own values is said of
// nothing the caller has, and is dropped. The meet over the routes is the call's. Sound for the same reason as for a choice: a route
// is how the value can be b, and the call is its body with its parameters bound (rewrite-research §3.4, Outline).

// calleeOf is a program function's body, where the call is of one.
func (v *verifier) calleeOf(name string) *Func {
	calleeMu.Lock()
	defer calleeMu.Unlock()
	reg := regOf(v.tg)
	if f := reg.text[name]; f != nil && !PlantTextsCalleesUnread {
		return f
	}
	return reg.callees[calleeKey{name, false}]
}

// PlantTextsCalleesUnread has a program read back from its text say nothing of what a call's truth value implies (TestAGuardOfACallIsReadBack).
var PlantTextsCalleesUnread bool

// view is a function's definitions and renamings, for its guards' literals; nothing of it is checked.
func view(v *verifier, g *Func) *verifier {
	w := &verifier{tg: v.tg, f: g, add: func(string, ...any) {}}
	nv := g.NV()
	w.alias = make([]V, nv)
	w.def = map[V]*Stmt{}
	for i := range w.alias {
		w.alias[i] = V(i)
	}
	g.Walk(func(r *Region) {
		for _, pi := range r.Pis {
			if pi.Of >= 0 && int(pi.Of) < nv && int(pi.V) < nv {
				w.alias[pi.V] = pi.Of
			}
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, x := range s.Res {
				w.def[x] = s
			}
			if s.Op == OThe && len(s.Res) == 1 && len(s.Args) == 1 {
				w.alias[s.Res[0]] = s.Args[0]
			}
		}
	})
	return w
}

// constant is a value of the caller that is the constant of a literal.
func (v *verifier) constant(lit string) (V, bool) {
	if v.consts == nil {
		v.consts = map[string]V{}
		for x, d := range v.def {
			if d.Op == OConst && d.Lit != nil {
				if y, ok := v.consts[d.Lit.String()]; !ok || x < y {
					v.consts[d.Lit.String()] = x
				}
			}
		}
	}
	x, ok := v.consts[lit]
	return x, ok
}

// throughCall is what the call s's k-th result being b implies at the caller.
func (v *verifier) throughCall(s *Stmt, k int, b bool, depth int) ([]literal, bool) {
	g := v.calleeOf(s.Name)
	if g == nil || len(g.Params) != len(s.Args) || depth > 32 {
		return nil, true
	}
	w := view(v, g)
	at := map[V]V{}
	for i, p := range g.Params {
		at[w.root(p)] = s.Args[i]
	}
	var meet []literal
	any := false
	var walk func(r *Region, path []literal)
	walk = func(r *Region, path []literal) {
		switch r.T {
		case TBranch:
			for _, side := range []struct {
				arm  *Region
				take bool
			}{{r.Then, true}, {r.Else, false}} {
				l, ok := w.implied(r.Cond, side.take, depth+1)
				if ok {
					walk(side.arm, append(append([]literal(nil), path...), l...))
				}
			}
		case TYield:
			if k >= len(r.Args) {
				return
			}
			lits, ok := w.implied(r.Args[k], b, depth+1)
			if !ok {
				return // the result is not b on this route
			}
			here := map[V]V{}
			for x, y := range at {
				here[x] = y
			}
			for j, a := range r.Args {
				if j < len(s.Res) {
					here[w.root(a)] = s.Res[j]
				}
			}
			// a constant of the body is the caller's of its literal, as `same` reads constants
			at := func(x V) (V, bool) {
				if y, ok := here[w.root(x)]; ok {
					return y, true
				}
				if d := w.def[w.root(x)]; d != nil && d.Op == OConst && d.Lit != nil {
					return v.constant(d.Lit.String())
				}
				return 0, false
			}
			var out []literal
			for _, l := range append(append([]literal(nil), path...), lits...) {
				x, ok1 := at(l.x)
				y, ok2 := at(l.y)
				if ok1 && ok2 {
					out = append(out, literal{x, y, l.rel})
				}
			}
			if !any {
				meet, any = out, true
			} else {
				meet = v.intersect(meet, out)
			}
		}
	}
	walk(g.Body, nil)
	return meet, any
}
