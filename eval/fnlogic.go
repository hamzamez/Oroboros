package eval

import (
	"fmt"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
)

// A FUNCTION OF THE LOGIC MAY TAKE A FUNCTION (ADR 0299): total(m, t, n), the fold of a table's first n by a monoid, is one equation for each m it is given, as a definition's code is one for each function it is given. The
// symbol of the logic is total⟨op⟩, of the first-order parameters alone, its right side the body with op in it: a symbol where op is a definition's own parameter, and what the λ says where it is one. It is staging, so the
// logic stays first-order. Two givings are one symbol where the function's text is one; and a function passed on must be the parameter itself, or each use would be of a new symbol.

// fnsOf is a call's arguments of a function of the logic, the functions apart from the rest.
func (e *ev) fnsOf(name string, as []Val) (fns, rest []Val) {
	sig := e.p.Sigs[name]
	as = e.parts(clo{def: name}, as)
	if sig == nil || len(as) != len(sig.Params) {
		panic(undecided{fmt.Sprintf("%s is a function of %d, given %d", core.ShowName(name), len(e.p.Defs[name].Params), len(as))})
	}
	for i, q := range sig.Params {
		if q.Arrow != nil {
			fns = append(fns, e.read(as[i]))
		} else {
			rest = append(rest, as[i])
		}
	}
	return
}

// PlantOneSymbolForAll gives every function one symbol, so a sum is proven a product (TestAFoldHasItsLaws).
var PlantOneSymbolForAll bool

// symbolOf is name's symbol at the functions it is given.
func (e *ev) symbolOf(name string, fns []Val) string {
	if len(fns) == 0 {
		return name
	}
	var ks []string
	for _, f := range fns {
		t, why := e.textOf(f, 0)
		if t == nil {
			panic(undecided{fmt.Sprintf("%s is a function of the logic and is given a function that %s", core.ShowName(name), why)})
		}
		if t.Kind == core.KName {
			if p, ok := e.tg.Prims.Get(t.Name); strings.HasPrefix(t.Name, "#arrow:") && (!ok || !p.Pure) || ok && !p.Pure {
				panic(undecided{fmt.Sprintf("%s is a function of the logic, and %s, which it is given, is no pure function of integers", core.ShowName(name), core.ShowName(strings.TrimPrefix(t.Name, "#arrow:")))})
			}
		}
		if !PlantOneSymbolForAll {
			ks = append(ks, core.ShowTerm(t))
		}
	}
	return name + "⟨" + strings.Join(ks, ", ") + "⟩"
}

// textOf is a function's text with what it holds written in, nil where it holds what only the run has.
func (e *ev) textOf(v Val, depth int) (*core.Term, string) {
	switch v := e.read(v).(type) {
	case lit:
		return v.t, ""
	case glob:
		return core.Name(v.name), ""
	case clo:
		if v.def != "" {
			return core.Name(v.def), ""
		}
		at, ok := e.rd.lams[v.lam.id]
		if !ok || at.t == nil || depth > 16 {
			return nil, "is not written in the program"
		}
		why := ""
		var walk func(t *core.Term, inner int) *core.Term
		walk = func(t *core.Term, inner int) *core.Term {
			if t.Kind == core.KBound {
				if t.Depth < inner {
					return t
				}
				u, no := e.textOf(v.env.at(t.Depth-inner, t.Index), depth+1)
				if u == nil {
					why = no
					return t
				}
				return u
			}
			if len(t.Kids) == 0 {
				return t
			}
			if t.Kind == core.KFn {
				inner++
			}
			u := *t
			u.Kids = make([]*core.Term, len(t.Kids))
			for i, k := range t.Kids {
				u.Kids[i] = walk(k, inner)
			}
			return &u
		}
		if t := walk(at.t, 0); why == "" {
			return t, ""
		}
		return nil, why
	}
	return nil, "holds a value of the running program"
}

// symbolAt is a term of the logic for a call of a function of it.
func (e *ev) symbolAt(name string, as []Val) Val {
	fns, rest := e.fnsOf(name, as)
	x := e.symbolOf(name, fns)
	s := e.prog.spec(name, x, fns)
	xs := make([]*ir.Expr, len(rest))
	for i, a := range rest {
		xs[i] = e.termOf(e.ruled(e.read(a)))
	}
	f := &ir.Expr{K: ir.ESym, X: x, Args: xs, Spec: s}
	if e.prog.denotes(e.p.Sigs[name].Result) == "bool" {
		return prop{&ir.Prop{K: ir.PBool, L: f}}
	}
	return term{f}
}

// ownFns are the functions a definition takes, as its own proof has them.
func (p *Program) ownFns(name string) (fns []Val) {
	for _, q := range p.Sigs[name].Params {
		if q.Arrow != nil {
			fns = append(fns, glob{arrowName(q.Name)})
		}
	}
	return
}

// amongFirst is the place of parameter i among those that are no function, and amongWritten its place among the arguments as a call writes them, -1 for a part of a record of functions.
func amongFirst(sig *core.Sig, i int) int {
	n := 0
	for _, q := range sig.Params[:i] {
		if q.Arrow == nil {
			n++
		}
	}
	return n
}

func amongWritten(sig *core.Sig, i int) int {
	for _, p := range sig.Packs {
		at := p.At
		switch {
		case i < at:
			return i
		case i < at+len(p.Paths):
			return -1
		}
		i -= len(p.Paths) - 1
	}
	return i
}
