package core

import (
	"strconv"
	"strings"
)

// visit calls f on every expression of a tree, outermost first.
func visit(t Tail, f func(Expr)) {
	var tail func(t Tail)
	var expr func(e Expr)
	exprs := func(es []Expr) {
		for _, e := range es {
			if e != nil {
				expr(e)
			}
		}
	}
	binds := func(bs []LetBind) {
		for _, b := range bs {
			expr(b.Value)
		}
	}
	expr = func(e Expr) {
		if e == nil {
			return
		}
		f(e)
		switch e := e.(type) {
		case *Lam:
			expr(e.Body)
		case *Apply:
			expr(e.Fn)
			exprs(e.Args)
		case *Index:
			expr(e.Table)
			expr(e.At)
		case *Let:
			binds(e.Binds)
			expr(e.Body)
		case *Case:
			expr(e.Scrut)
			for _, a := range e.Arms {
				expr(a.Pat)
				expr(a.Body)
			}
		case *Loop:
			exprs(e.Inits)
			for _, a := range e.Arms {
				if a.Guard != nil {
					expr(a.Guard)
				}
				if a.When != nil {
					expr(a.When)
				}
				tail(a.Body)
			}
		case *Local:
			for _, b := range e.Binds {
				expr(b.Init)
			}
			expr(e.Body)
		case *The:
			expr(e.Set)
			expr(e.E)
		case *If:
			expr(e.C)
			expr(e.A)
			expr(e.B)
		case *And:
			exprs(e.Xs)
		case *Or:
			exprs(e.Xs)
		case *Not:
			expr(e.X)
		case *Cond:
			for _, a := range e.Arms {
				if a.Guard != nil {
					expr(a.Guard)
				}
				expr(a.Body)
			}
		case *Seq:
			exprs(e.Xs)
		case *Monad:
			exprs(e.Items)
			expr(e.Body)
		case *Write:
			exprs(e.Values)
			for _, pl := range e.Places {
				exprs(pl.At)
			}
		}
	}
	tail = func(t Tail) {
		switch t := t.(type) {
		case *Again:
			exprs(t.Args)
		case *TLet:
			binds(t.Binds)
			tail(t.Body)
		case *TLocal:
			for _, b := range t.Binds {
				expr(b.Init)
			}
			tail(t.Body)
		case *TSeq:
			exprs(t.Xs)
			tail(t.Last)
		case *TRound:
			expr(t.Set)
			tail(t.Body)
		case *TMonad:
			exprs(t.Items)
			tail(t.Body)
		case *TIf:
			expr(t.C)
			tail(t.A)
			tail(t.B)
		case *TCase:
			expr(t.Scrut)
			for _, a := range t.Arms {
				expr(a.Pat)
				tail(a.Body)
			}
		case Expr:
			expr(t)
		}
	}
	tail(t)
}

// renameExpr and renameTail rename free occurrences of names, as D's renameFree
// does for a match arm (core/desugar.go): a binder that rebinds a name stops it.
func renameExpr(e Expr, m map[string]string) Expr {
	if len(m) == 0 || e == nil {
		return e
	}
	return rename(e, m).(Expr)
}

func renameTail(t Tail, m map[string]string) Tail {
	if len(m) == 0 {
		return t
	}
	return rename(t, m)
}

func without(m map[string]string, names ...string) map[string]string {
	out := map[string]string{}
	for k, v := range m {
		out[k] = v
	}
	for _, n := range names {
		delete(out, n)
	}
	return out
}

// rename is t with its free names renamed, each node at the line it was written on.
func rename(t Tail, m map[string]string) Tail {
	out := renamed(t, m)
	if !PlantStoreLineLost {
		markLine(out, LineOf(t))
	}
	return out
}

func renamed(t Tail, m map[string]string) Tail {
	re := func(e Expr) Expr { return renameExpr(e, m) }
	res := func(es []Expr) []Expr {
		out := make([]Expr, len(es))
		for i, e := range es {
			out[i] = renameExpr(e, m)
		}
		return out
	}
	switch t := t.(type) {
	case *Var:
		if n, ok := m[t.Name]; ok {
			return &Var{Name: n}
		}
		// a projection of a renamed binder is renamed with it (renameFree's rule)
		if i := strings.Index(t.Name, "."); i > 0 && !PlantCaseBinderUnbound {
			if n, ok := m[t.Name[:i]]; ok {
				return &Var{Name: n + t.Name[i:]}
			}
		}
		return t
	case *Lam:
		return &Lam{Params: t.Params, Body: renameExpr(t.Body, without(m, t.Params...)), Claim: t.Claim, Line: t.Line}
	case *Apply:
		return &Apply{Fn: re(t.Fn), Args: res(t.Args)}
	case *Index:
		return &Index{Table: re(t.Table), At: re(t.At)}
	case *If:
		return &If{C: re(t.C), A: re(t.A), B: re(t.B)}
	case *TIf:
		return &TIf{C: re(t.C), A: renameTail(t.A, m), B: renameTail(t.B, m)}
	case *TRound:
		return &TRound{Set: re(t.Set), Body: renameTail(t.Body, m)}
	case *And:
		return &And{Xs: res(t.Xs)}
	case *Or:
		return &Or{Xs: res(t.Xs)}
	case *Not:
		return &Not{X: re(t.X)}
	case *Seq:
		return &Seq{Xs: res(t.Xs)}
	case *Again:
		return &Again{Args: res(t.Args)}
	case *Write:
		places := make([]Place, len(t.Places))
		for i, pl := range t.Places {
			name := pl.Name
			if n, ok := m[name]; ok {
				name = n
			}
			places[i] = Place{Name: name, In: pl.In, At: res(pl.At), Path: pl.Path}
		}
		return &Write{Places: places, Values: res(t.Values)}
	case *Let:
		binds, inner := renameBinds(t.Binds, m)
		return &Let{Binds: binds, Body: renameExpr(t.Body, inner)}
	case *TLet:
		binds, inner := renameBinds(t.Binds, m)
		return &TLet{Binds: binds, Body: renameTail(t.Body, inner)}
	case *TSeq:
		return &TSeq{Xs: res(t.Xs), Last: renameTail(t.Last, m)}
	case *Cond:
		arms := make([]CondArm, len(t.Arms))
		for i, a := range t.Arms {
			arms[i] = CondArm{Guard: renameExpr(a.Guard, m), Body: re(a.Body)}
		}
		return &Cond{Arms: arms}
	}
	// A form with binders of its own (case, loop, local, monad) is returned as
	// it is: no match arm in the corpus renames into one, and a rename that
	// stopped short would be refused by the round trip of step 3, not hidden.
	return t
}

// substExpr is e with each free occurrence of a name in m replaced by its
// expression: the unfolding of a set-valued function's application, F(ā) =
// e[ā/x̄] (ADR 0064 item 7, preorder-research §3.2), capture-avoiding by the
// binders a set's body has: a λ's parameters (a quantifier's binder) and a
// separation's, which binds its x in φ and not in S. ok is false on any other
// binding form, which a set's body does not contain, rather than a
// substitution that stopped short.
func substExpr(e Expr, m map[string]Expr) (Expr, bool) {
	if len(m) == 0 || e == nil {
		return e, true
	}
	all := func(es []Expr, m map[string]Expr) ([]Expr, bool) {
		out := make([]Expr, len(es))
		for i, x := range es {
			y, ok := substExpr(x, m)
			if !ok {
				return nil, false
			}
			out[i] = y
		}
		return out, true
	}
	drop := func(m map[string]Expr, names ...string) map[string]Expr {
		out := map[string]Expr{}
		for k, v := range m {
			out[k] = v
		}
		for _, n := range names {
			delete(out, n)
		}
		return out
	}
	// A BINDER THAT AN ARGUMENT NAMES IS NAMED APART: with `set Up(n) = set { x ∈ Int : x < n }`, `y ∈ Up(x)` says y < x of the caller's x, and read y < y
	apart := func(m map[string]Expr, names ...string) (map[string]Expr, []string) {
		in, out := drop(m, names...), append([]string(nil), names...)
		for i, n := range names {
			said := false
			for _, v := range in {
				said = said || exprNames(v, n)
			}
			for k := 1; said && !PlantSetsBinderCaptures; k++ {
				to := n + "#" + strconv.Itoa(k)
				if said = exprNames(e, to); said {
					continue
				}
				for _, v := range in {
					said = said || exprNames(v, to)
				}
				if !said {
					out[i] = to
				}
			}
		}
		for i, n := range names {
			if out[i] != n {
				in[n] = &Var{Name: out[i]}
			}
		}
		return in, out
	}
	switch t := e.(type) {
	case *Var:
		if t.Made && !PlantMadeWordIsAName {
			return t, true
		}
		if x, ok := m[t.Name]; ok {
			return x, true
		}
		if i := strings.Index(t.Name, "."); i > 0 { // a projection of a name put in: the part, or the projection of the part
			if x, ok := m[t.Name[:i]]; ok {
				return partOf(x, t.Name[i+1:]), true
			}
		}
		return t, true
	case *Lit:
		return t, true
	case *Lam:
		if t.Claim != nil {
			return nil, false
		}
		in, params := apart(m, t.Params...)
		body, ok := substExpr(t.Body, in)
		return &Lam{Params: params, Body: body, Line: t.Line}, ok
	case *Apply:
		if v, isVar := t.Fn.(*Var); isVar && v.Name == SepName && len(t.Args) == 3 {
			x, isX := t.Args[0].(*Var)
			if !isX {
				return nil, false
			}
			s, ok1 := substExpr(t.Args[1], m)
			in, names := apart(m, x.Name)
			phi, ok2 := substExpr(t.Args[2], in)
			return &Apply{Fn: v, Args: []Expr{&Var{Name: names[0]}, s, phi}}, ok1 && ok2
		}
		if v, isVar := t.Fn.(*Var); isVar && v.Name == ImageName { // its binders bind its formula, not their own sets
			bound := make([]string, 0, len(t.Args)/2)
			args := append([]Expr(nil), t.Args...)
			good := true
			for i := 1; i+1 < len(args); i += 2 {
				bound = append(bound, args[i].(*Var).Name)
				s, ok := substExpr(args[i+1], m)
				args[i+1], good = s, good && ok
			}
			in, names := apart(m, bound...)
			body, ok := substExpr(args[0], in)
			args[0] = body
			for i, n := range names {
				args[1+2*i] = &Var{Name: n}
			}
			return &Apply{Fn: v, Args: args}, good && ok
		}
		fn, ok1 := substExpr(t.Fn, m)
		args, ok2 := all(t.Args, m)
		return &Apply{Fn: fn, Args: args}, ok1 && ok2
	case *Index:
		tab, ok1 := substExpr(t.Table, m)
		at, ok2 := substExpr(t.At, m)
		return &Index{Table: tab, At: at}, ok1 && ok2
	case *If:
		c, ok1 := substExpr(t.C, m)
		a, ok2 := substExpr(t.A, m)
		b, ok3 := substExpr(t.B, m)
		return &If{C: c, A: a, B: b}, ok1 && ok2 && ok3
	case *And:
		xs, ok := all(t.Xs, m)
		return &And{Xs: xs}, ok
	case *Or:
		xs, ok := all(t.Xs, m)
		return &Or{Xs: xs}, ok
	case *Not:
		x, ok := substExpr(t.X, m)
		return &Not{X: x}, ok
	}
	return nil, false
}

// PlantSetsBinderCaptures leaves a set's own binder named as it is where an argument names the same (TestASetsNamesAreItsOwn).
var PlantSetsBinderCaptures bool

// exprNames reports whether e says the name x, itself or a part of it.
func exprNames(e Expr, x string) bool {
	found := false
	namesOf(e, func(n string) { found = found || n == x || strings.HasPrefix(n, x+".") })
	return found
}

// partOf is the part of x a projection's labels say, `op` or `a.op`: x's own where x is a record as written, or else its name's.
func partOf(x Expr, labels string) Expr {
	l, rest, more := strings.Cut(labels, ".")
	if a, ok := x.(*Apply); ok {
		if v, isVar := a.Fn.(*Var); isVar && v.Name == RecName {
			for i, k := range strings.Fields(a.Args[0].(*Lit).T.Str) {
				if k == l && more {
					return partOf(a.Args[i+1], rest)
				} else if k == l {
					return a.Args[i+1]
				}
			}
		}
	}
	if v, ok := x.(*Var); ok {
		return &Var{Name: v.Name + "." + labels}
	}
	y := recordProjection(x, l)
	if more {
		return partOf(y, rest)
	}
	return y
}

func renameBinds(bs []LetBind, m map[string]string) ([]LetBind, map[string]string) {
	out := make([]LetBind, len(bs))
	for i, b := range bs {
		out[i] = LetBind{Pat: b.Pat, Value: renameExpr(b.Value, m)}
		switch p := b.Pat.(type) {
		case *PVar:
			m = without(m, p.Name)
		case *PTuple:
			m = without(m, p.Names...)
		}
	}
	return out, m
}
