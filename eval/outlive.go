package eval

import "github.com/hamzamez/oroboros/ir"

// A BLOCK'S CELL LIVES WITH WHAT REACHES IT (ADR 0307). A block opens its places and answers a value; where no name of a place stands in what follows the block,
//
//	{ c = { var n := 0; R }; rest }   =   { var n := 0; c = R; rest }
//
// the associativity of a block's binding (the third law of a monad's `let`; scope extrusion in the π-calculus), and binders are named apart (ADR 0036), so none ever does.
// The two sides are one program, and a place of the first is the enclosing block's place as of the second, by nothing but its name. What reaches a place past its block is a
// FUNCTION, static and gone from the program that runs: so the place goes to the block around for as long as the functions of the value read or write it, and no further.
// A value that is the place itself still leaves as what it holds.

// PlantCellEndsWithItsBlock ends every place with the block it is written in, as before (TestABlockAnswersFunctionsOverItsCell).
var PlantCellEndsWithItsBlock bool

// PlantCellFrozenWithItsBlock freezes a table the value holds beside a function that writes it, though its place goes on (TestATableBesideTheFunctionThatWritesIt).
var PlantCellFrozenWithItsBlock bool

// PlantLoopCellsForgotten takes back the numbers of the places a loop run by staging made, though a function of its value reaches one (TestAFunctionLeavesALoop).
var PlantLoopCellsForgotten bool

// holdsFunction is whether a function is among v's leaves.
func holdsFunction(v Val) bool {
	switch v := v.(type) {
	case clo:
		return true
	case tup:
		for _, x := range v.vs {
			if holdsFunction(x) {
				return true
			}
		}
	case rec:
		for _, x := range v.vs {
			if holdsFunction(x) {
				return true
			}
		}
	}
	return false
}

// outlive are the places from first on that functions of v reach, by what their text names: themselves, by a function they call, and by what such a place holds.
func (e *ev) outlive(v Val, first int) map[int]bool {
	if e.nloc < first || !holdsFunction(v) || PlantCellEndsWithItsBlock {
		return nil
	}
	type under struct {
		id int
		en *env
	}
	ls, seen := map[int]bool{}, map[under]bool{}
	var of func(v Val)
	of = func(v Val) {
		switch v := v.(type) {
		case place:
			if v.l >= first && !ls[v.l] {
				if x, ok := e.store[v.l]; ok {
					ls[v.l] = true
					of(x)
				}
			}
		case tup:
			for _, x := range v.vs {
				of(x)
			}
		case rec:
			for _, x := range v.vs {
				of(x)
			}
		case seg:
			of(v.b)
		case shifted:
			of(v.b)
		case clo:
			for _, m := range v.methods {
				of(m)
			}
			if k := (under{v.lam.id, v.env}); v.env == nil || seen[k] {
				return
			} else {
				seen[k] = true
			}
			walkExp(v.lam.Body, 0, func(x Exp, d int) bool {
				if n, ok := x.(Var); ok && n.D > d {
					of(v.env.at(n.D-d-1, n.I))
				}
				return true
			})
		}
	}
	if _, ok := v.(place); !ok {
		of(v)
	}
	return ls
}

// holdsStorage is whether v is a version of a buffer one of these places holds.
func (e *ev) holdsStorage(v Val, ls map[int]bool) bool {
	mine := storage(v)
	if len(mine) == 0 || len(ls) == 0 || PlantCellFrozenWithItsBlock {
		return false
	}
	var in func(w Val) bool
	in = func(w Val) bool {
		for _, a := range storage(w) {
			for _, b := range mine {
				if a == b {
					return true
				}
			}
		}
		switch w := w.(type) {
		case tup:
			for _, x := range w.vs {
				if in(x) {
					return true
				}
			}
		case rec:
			for _, x := range w.vs {
				if in(x) {
					return true
				}
			}
		}
		return false
	}
	for l := range ls {
		if in(e.store[l]) {
			return true
		}
	}
	return false
}

// reachedPast are the places a round of a loop run by staging made that a function of what it leaves reaches: their numbers are not given again.
func (e *ev) reachedPast(o exit, outer int) map[int]bool {
	if PlantLoopCellsForgotten {
		return nil
	}
	was := e.store
	e.store = o.store
	defer func() { e.store = was }()
	return e.outlive(o.val, outer+1)
}

// PlantFunctionLeavesAsItIs lets a function out of a loop's one exit with the loop's own values in it, as before: the IR's verifier refused the program, "%23 is used outside its scope" (TestAFunctionLeavesALoop).
var PlantFunctionLeavesAsItIs bool

// across is a value with functions in it as it leaves by the one way out there is: what a function names of the region it leaves is given on, as what the region answers is, and so are the places it reaches
// that are not outer's, which it answers. A λ is its text and what its free names are, so this is the join of the one value, made of its parts.
func (e *ev) across(v Val, store, outer map[int]Val, mark ir.V, cols *[][]Val, res *[]ir.V) (Val, map[int]bool) {
	was := e.store
	e.store = store
	on := e.outlive(v, 1)
	e.store = was
	for id := range on {
		if _, ok := outer[id]; ok {
			delete(on, id)
		}
	}
	if PlantFunctionLeavesAsItIs {
		return v, on
	}
	given := map[ir.V]Val{}
	var of func(v Val) Val
	each := func(vs []Val) []Val {
		out := make([]Val, len(vs))
		for i, x := range vs {
			out[i] = of(x)
		}
		return out
	}
	of = func(v Val) Val {
		switch w := v.(type) {
		case place, glob, set:
			return v
		case dyn:
			if _, ok := given[w.v]; !ok {
				given[w.v] = e.join([]Val{w}, mark, cols, res)
			}
			return given[w.v]
		case tup:
			return w.with(each(w.vs))
		case rec:
			return rec{w.labels, each(w.vs)}
		case seg:
			w.b, w.lo, w.hi = of(w.b), of(w.lo), of(w.hi)
			return w
		case clo:
			if w.env == nil {
				return w
			}
			type name struct{ d, i int }
			named := map[name]bool{}
			walkExp(w.lam.Body, 0, func(x Exp, d int) bool {
				if n, ok := x.(Var); ok && n.D > d {
					named[name{n.D - d - 1, n.I}] = true
				}
				return true
			})
			var up func(en *env, d int) *env
			up = func(en *env, d int) *env {
				if en == nil {
					return nil
				}
				out := &env{append([]Val(nil), en.vs...), up(en.up, d+1)}
				for i, x := range en.vs {
					if named[name{d, i}] {
						out.vs[i] = of(x)
					}
				}
				return out
			}
			w.env = up(w.env, 0)
			return w
		}
		return e.join([]Val{v}, mark, cols, res)
	}
	return of(v), on
}
