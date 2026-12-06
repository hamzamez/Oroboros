package ir

import (
	"oroboros/core"
	"oroboros/emit"
)

// A PARAMETER'S SET IS ASSUMED INSIDE (ADR 0028): owed at each call and decided there, it holds in the body. A realization's
// instance staged by the evaluator (realize.go) is substituted at each site after the decision, where its statements are
// decided again by the intervals (decide.go: a term's own operation is the program's obligation where not proven there), and
// substitution replaces each parameter, its declared type with it, by the argument: the set the instance was decided under is
// gone at the site. The reducer's lowered instance stated it, conjuncts of its `where`; the evaluator's had it only as the
// parameter's type. So `ascii_of`'s lo ∈ 0..2^63-1 no longer narrowed the site's `top`, and the copy's size `98 - top`, which
// the site computes from it, was unbounded: the fixed limbs' five differential cases refused with the realizations by the
// evaluator (assessment-2026-12-06 §4, `lang.ascii_of`'s copy nested in `lang.render`).
//
// AssumeParams states each parameter's range inside the word at the body's head, the two comparisons and an `assume` of
// each, as the reducer's instance did: substituted, they narrow the argument itself, a fact that holds since the call owed
// the set and the site decided it.

// AssumeParams states f's parameters' ranges as `assume`s at its head, and reports how many parameters it stated.
func AssumeParams(tg *emit.Target, f *Func) int {
	if PlantParamSetsUnassumed {
		return 0
	}
	var head []Stmt
	n := 0
	for _, p := range f.Params {
		ty := f.Types[p]
		lo, hi, ok := core.IntRangeBig(ty)
		if !ok || lo == nil || hi == nil || tg.Word.Exceeds(ty) {
			continue
		}
		for _, end := range []struct {
			op Op
			c  int64
		}{{OGe, lo.Int64()}, {OLe, hi.Int64()}} {
			k, b := f.fresh("int"), f.fresh("bool")
			head = append(head, Stmt{Op: OConst, Lit: core.Int(end.c), Res: []V{k}},
				Stmt{Op: end.op, Args: []V{p, k}, Res: []V{b}}, Stmt{Op: OAssume, Args: []V{b}})
		}
		n++
	}
	f.Body.Stmts = append(head, f.Body.Stmts...)
	return n
}

// PlantParamSetsUnassumed states no parameter's set, as before: a staged realization's parameters known only by their
// types, which substitution replaces, and `ascii_of`'s copy unbounded at the site (TestARealizationsParametersAreAssumed).
var PlantParamSetsUnassumed bool

// fresh is a new value of type ty.
func (f *Func) fresh(ty string) V {
	v := V(len(f.Types))
	f.Types = append(f.Types, ty)
	return v
}
