package ir

import (
	"fmt"
	"math/big"
	"sort"

	"github.com/hamzamez/Oroboros/presburger"
)

// WHAT A TABLE'S ROWS HOLD (docs/rows-research.md, plan item 7). A loop that writes row w of a table of stride s, its columns
// t[s·w + b + j] := vⱼ, keeps every affine relation between a row's values and its index that the store's row map
// ρ : x̄ ↦ (v₀(x̄), …, v_{s−1}(x̄), w) keeps: the left kernel of ρ's linear part over the loop's variables (the kernel the
// prover computes for the loop variables' own relations, `kernel`). Each kernel form λ is a candidate over the rows written,
//
//	∀ k ∈ [lo, w) : Σⱼ λⱼ·t[s·k + b + j] + λ_k·k = c                                              (R)
//
// with lo the row variable's first value, kept by Houdini where inductive (`keepsRow` at a row of no name) and instantiated at
// a read's row (`rowAt`). It is outside the array property fragment (an offset read, the index in the value) and needs no
// procedure for it: (R) is assumed where proven and instantiated, never decided as a goal. A table of pairs' columns
// (`sp[w] := (w, w + 1)`) and a per-index content fact (`b[i] := i`) are its two first instances.

// rowShape is a candidate's rows: stride s, first column's offset b, the row variable w (its name in the loop's state), and
// lo, the row variable's first value. The candidate's form is over "@0" … "@{s−1}" (a row's columns) and "@k" (its index).
type rowShape struct {
	s, b int64
	w    string
	lo   presburger.Lin
}

const rowIndexVar = "@k"

func rowColVar(j int64) string { return fmt.Sprintf("@%d", j) }

// PlantRowHullOff takes no row candidate (TestARowsRelationHolds).
var PlantRowHullOff bool

// PlantRowStoreUnread keeps a row candidate unchecked, its preservation through the stores not asked (TestARowsRelationHolds):
// the false twin's relation is believed.
var PlantRowStoreUnread bool

// rowFormula is (R) at row k of table t, with w the row variable's value there.
func (c *cand) rowFormula(x *prover, t V, k, w presburger.Lin) *presburger.Formula {
	r := c.row
	l := presburger.ConstBig(presburger.KOf(c.l))
	for _, xc := range c.l.Terms() {
		v, a := xc.X, xc.C
		switch {
		case v == rowIndexVar:
			l = l.Plus(k, a)
		case len(v) > 1 && v[0] == '@':
			var j int64
			fmt.Sscanf(v[1:], "%d", &j)
			l = l.Plus(x.read(t, k.Scale(r.s).Add(presburger.Const(r.b+j), 1)), a)
		default:
			l = l.Plus(presburger.Var(v), a)
		}
	}
	below := presburger.Ge(r.lo.Add(k, -1).Add(presburger.Const(1), -1)) // k < lo
	past := presburger.Ge(k.Add(w, -1))                                  // k ≥ w
	return presburger.Or(below, past, presburger.EqF(l))
}

// rowAt instantiates a row candidate at the row a read is in, where its index is s·κ + b + j for a column j and a term κ.
func (q *query) rowAt(c *cand, rd *read) {
	x, r := q.x, c.row
	for j := int64(0); j < r.s; j++ {
		k, ok := rowIndex(rd.i.Add(presburger.Const(r.b+j), -1), r.s)
		if !ok {
			continue
		}
		x.assumes(c)
		q.said(rd.t, c.rowFormula(x, rd.t, k, presburger.Var(r.w)))
	}
}

// rowIndex is l / s where every coefficient and the constant are multiples of s.
func rowIndex(l presburger.Lin, s int64) (presburger.Lin, bool) {
	if s == 1 {
		return l, true
	}
	k := presburger.KOf(l)
	if new(big.Int).Rem(k, big.NewInt(s)).Sign() != 0 {
		return l, false
	}
	out := presburger.ConstBig(new(big.Int).Quo(k, big.NewInt(s)))
	for _, xc := range l.Terms() {
		v, a := xc.X, xc.C
		if !presburger.ZOf(s).Divides(a) {
			return l, false
		}
		out = out.Plus(presburger.Var(v), a.Over(presburger.ZOf(s)))
	}
	return out, true
}

// keepsRow decides a row candidate of a state: at a row of no name, of the table the state has.
func (x *prover) keepsRow(c *cand, r *Region, at int, vs []V) bool {
	if PlantRowStoreUnread {
		return true
	}
	k := x.newVar(nil)
	x.skolems = append(x.skolems, k)
	w, ok := x.state(c.loop, vs)[c.row.w]
	if !ok {
		return false
	}
	goal := c.rowFormula(x, vs[x.nth[c.tab]], presburger.Var(k), w)
	return x.decide(x.way(r, at, nil), presburger.Not(goal), 4) > 0
}

// rowCands are a loop's row candidates: for each table it carries, the rows its body stores on its first way back, each row's
// kernel forms.
func (x *prover) rowCands(s *Stmt, root func(V) V) []*cand {
	if PlantRowHullOff {
		return nil
	}
	body := s.Sub[0]
	conts := leaves(body, TContinue)
	if len(conts) == 0 {
		return nil
	}
	// the loop's state variables, and which move by exactly one on every way back
	stateVar := map[string]int{}
	for k, p := range body.Params {
		if isZ(x.f.Types[p]) && k < len(s.Args) {
			stateVar[fmt.Sprintf("v%d", p)] = k
		}
	}
	nexts := exitsOf(body, TContinue)
	stepsOne := func(k int) bool {
		p := x.lin(body.Params[k])
		for _, e := range nexts {
			d, ok := number(x.lin(e[k]).Add(p, -1))
			if !ok || d.Cmp(big.NewInt(1)) != 0 {
				return false
			}
		}
		return len(nexts) > 0
	}
	type key struct {
		w string
		s int64
	}
	var out []*cand
	for tk, p := range body.Params {
		if !isTable(x.f.Types[p]) || tk >= len(s.Args) || !hasIntElem(x.f.Types[p]) {
			continue
		}
		// the stores of p's versions on the first way back, by row variable and stride: offset → value
		rows := map[key]map[int64]presburger.Lin{}
		var order []key
		for _, st := range x.way(conts[0], len(conts[0].Stmts), body) {
			for i := 0; i < st.at && i < len(st.r.Stmts); i++ {
				t := &st.r.Stmts[i]
				if t.Op != OSet || root(t.Args[0]) != root(p) || !isZ(x.f.Types[t.Args[2]]) {
					continue
				}
				idx := x.lin(t.Args[1])
				if idx.Len() != 1 {
					continue
				}
				var w string
				var a int64
				for _, xc := range idx.Terms() {
					v, c := xc.X, xc.C
					w = v
					a, _ = c.Int64()
				}
				off := presburger.KOf(idx)
				if _, ok := stateVar[w]; !ok || a <= 0 || a > 16 || !off.IsInt64() {
					continue
				}
				kk := key{w, a}
				if rows[kk] == nil {
					rows[kk] = map[int64]presburger.Lin{}
					order = append(order, kk)
				}
				rows[kk][off.Int64()] = x.lin(t.Args[2])
			}
		}
		for _, kk := range order {
			if c := x.rowKernel(s, p, kk.w, kk.s, rows[kk], stateVar, stepsOne); c != nil {
				out = append(out, c...)
			}
		}
	}
	return out
}

// rowKernel is one row's candidates: its columns' values and its index as items over the loop's variables, and each form of
// their left kernel.
func (x *prover) rowKernel(s *Stmt, p V, w string, stride int64, offs map[int64]presburger.Lin, stateVar map[string]int,
	stepsOne func(int) bool) []*cand {
	if int64(len(offs)) != stride || !stepsOne(stateVar[w]) {
		return nil
	}
	var b int64 = 1 << 62
	for o := range offs {
		b = min(b, o)
	}
	items := make([]presburger.Lin, 0, stride+1)
	for j := int64(0); j < stride; j++ {
		v, ok := offs[b+j]
		if !ok {
			return nil
		}
		items = append(items, v)
	}
	items = append(items, presburger.Var(w))
	// the loop's variables the items move with; every other name must be made before the loop
	var edges []string
	seen := map[string]bool{}
	for _, it := range items {
		for _, xc := range it.Terms() {
			v := xc.X
			if seen[v] {
				continue
			}
			seen[v] = true
			if _, st := stateVar[v]; st {
				edges = append(edges, v)
			} else if !x.headed(s, presburger.Var(v)) {
				return nil
			}
		}
	}
	if len(edges) == 0 {
		return nil
	}
	sort.Strings(edges)
	ms := make([]move, len(items))
	for i, it := range items {
		ms[i].d = make([]*big.Int, len(edges))
		for e, v := range edges {
			ms[i].d[e] = it.Coef(v).Big()
		}
	}
	lo := x.lin(s.Args[stateVar[w]])
	if !x.headed(s, lo) {
		return nil
	}
	var out []*cand
	for _, lam := range kernel(ms) {
		if countNonzero(lam[:len(lam)-1]) == 0 {
			continue // a relation of the index alone says nothing of the table
		}
		// L = Σ λⱼ @j + λ_k @k, and its constant the items' parts that are not the loop's variables
		l, konst := presburger.Const(0), presburger.Const(0)
		for i, a := range lam {
			if a == 0 {
				continue
			}
			if i < len(lam)-1 {
				l = l.Add(presburger.Var(rowColVar(int64(i))), a)
			} else {
				l = l.Add(presburger.Var(rowIndexVar), a)
			}
			rest := presburger.ConstBig(presburger.KOf(items[i]))
			for _, xc := range items[i].Terms() {
				v, c := xc.X, xc.C
				if _, st := stateVar[v]; !st {
					rest = rest.Plus(presburger.Var(v), c)
				}
			}
			konst = konst.Add(rest, a)
		}
		out = append(out, &cand{loop: s, l: l.Add(konst, -1), eq: true, tab: p, row: &rowShape{s: stride, b: b, w: w, lo: lo}})
	}
	return out
}

func countNonzero(xs []int64) int {
	n := 0
	for _, x := range xs {
		if x != 0 {
			n++
		}
	}
	return n
}

func hasIntElem(t string) bool {
	e := elemOf(t)
	return len(e) >= 3 && e[:3] == "int"
}
