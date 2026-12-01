package eval

import (
	"strings"

	"oroboros/core"
	"oroboros/ir"
)

// header is a definition's arguments as its header says they are: each in its parameter's set (spec/eval.md §5).
func (e *ev) header(f clo, as []Val) []Val {
	sig := e.p.Sigs[f.def]
	if f.def == "" || sig == nil || len(sig.Params) != len(as) {
		return as
	}
	out := append([]Val(nil), as...)
	for i, p := range sig.Params {
		out[i] = e.in(as[i], p.Type, f.def, p.Name)
	}
	return out
}

// answers is what a definition gives, in the set its header says.
func (e *ev) answers(f clo, v Val) Val {
	sig := e.p.Sigs[f.def]
	if f.def == "" || sig == nil || e.cur.closed {
		return v
	}
	if len(sig.Results) > 1 {
		if t, ok := v.(tup); ok && len(t.vs) == len(sig.Results) {
			vs := make([]Val, len(t.vs))
			for i := range vs {
				vs[i] = e.in(t.vs[i], sig.Results[i], "", "")
			}
			return tup{vs}
		}
		return v
	}
	return e.in(v, sig.Result, "", "")
}

// in is v as a value of a set, at def's parameter.
func (e *ev) in(v Val, ty, def, param string) Val {
	switch w := v.(type) {
	case tup:
		if cs := core.ProdTypes(ty); len(cs) == len(w.vs) && cs != nil {
			vs := make([]Val, len(cs))
			for i := range cs {
				vs[i] = e.in(w.vs[i], cs[i], def, param)
			}
			return tup{vs}
		}
	case rec:
		if core.IsRecord(ty) {
			ls, ts := core.RecordFields(ty)
			vs := append([]Val(nil), w.vs...)
			for i, l := range ls {
				for j, n := range w.labels {
					if n == l {
						vs[j] = e.in(vs[j], ts[i], def, param+"."+l)
					}
				}
			}
			return rec{w.labels, vs}
		}
	case dyn:
		lo, hi, ok := core.IntRangeBig(ty)
		if !ok || lo == nil && hi == nil && ty != core.ZRange || strings.HasPrefix(ty, "cell ") {
			return v
		}
		return e.one(ir.Stmt{Op: ir.OThe, Type: ty, Args: []ir.V{e.atom(w)}})
	case lit, num:
		lo, hi, ok := core.IntRangeBig(ty)
		n, isInt := intOf(v)
		if ok && isInt && (lo != nil && n.Cmp(lo) < 0 || hi != nil && n.Cmp(hi) > 0) && def != "" {
			e.refuse("%s's parameter %s is in %s, and is given %s", core.ShowName(def), core.ShowName(param), core.ShowSet(ty), n)
		}
	}
	return v
}

// zero is a record set's zero (data.md §4.6).
func (e *ev) zero(ty string) Val {
	ty = e.tg.UnfoldType("", ty)
	if _, r, ok := e.tg.CStruct(ty); ok {
		ty = r
	}
	if core.IsRecord(ty) {
		ls, ts := core.RecordFields(ty)
		vs := make([]Val, len(ts))
		for i, t := range ts {
			vs[i] = e.zero(t)
		}
		return rec{ls, vs}
	}
	switch {
	case strings.HasPrefix(ty, "int"):
		return integer(0)
	case strings.HasPrefix(ty, "option"):
		return e.global("none")
	case ty == "bool":
		return boolean(false)
	case ty == "string":
		return lit{core.Str("")}
	case ty == "ptr":
		return e.prim("llvm.null", nil)
	case ty == "f64" || ty == core.NumType:
		return lit{core.Decimal(core.DecOfFloat64(0))}
	}
	if core.ArrayElem(ty) != "" {
		return graph{}
	}
	e.refuse("zero(T) is a record set's zero (data.md §4.6), and %s has none", core.ShowSet(ty))
	return nil
}
