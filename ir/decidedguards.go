package ir

import (
	"math/big"

	"oroboros/core"
	"oroboros/emit"
)

// A WORD AGAINST A CONSTANT OUTSIDE THE WORDS IS DECIDED (guards-2026-12-13). The order of ℤ, restricted to S × {c} for a c past either end of S, is constant: s < c for every s
// where c is above, and for none where it is below; and so is it on any interval c is outside of. So such a test is its answer, and the arm it rules out is no part of the program. Left a test it asked a representation for both
// sides, a pair of digits for a number that may be negative, or a Number for 2^63, and both were refused in programs that are correct; and the arm it ruled out was decided again
// after the rung, where nothing said that no execution enters it.
//
// Only such a test is decided here: one between two words is the host's to run, stays as it was written, and may be what bounds a counter after the rung, where what bounded it before,
// a value held exactly that shrinks, says nothing (examples/big/render.oro). BUT WHAT IS COMPUTED WHERE NO EXECUTION ARRIVES IS ANY NUMBER, so 0, in a function with a value past the
// words: what said that nothing arrives may be a fact of such a value, and the decision after the rung was asked of an m * m that is never computed.

// PlantDeadComputed leaves what no execution computes an operation (TestGuardsOverTheIntegers).
var PlantDeadComputed bool

// PlantDividedByNegative divides by a negative constant as it is written: windows refuses `x % -5` of a numeral (TestGuardsOverTheIntegers).
var PlantDividedByNegative bool

// PlantPastValueAlive computes what stands in an arm a value past the words rules out (TestAValuePastTheWordsDecides).
var PlantPastValueAlive bool

// PlantPastTheWordTested leaves such a test a test (TestGuardsOverTheIntegers).
var PlantPastTheWordTested bool

// decideGuards writes each such test's answer and drops the arms ruled out; f is renumbered, its facts gone, where it found one.
func decideGuards(tg *emit.Target, f *Func) bool {
	fs := f.facts
	if PlantPastTheWordTested || !tg.HoldsZ() || len(fs) != f.NV() {
		return false
	}
	g := &guards{f: f, konst: map[V]*big.Int{}, yes: map[V]bool{}, ren: map[V]V{}}
	past := func(v V) bool {
		c := g.konst[v]
		return c != nil && (c.Cmp(big.NewInt(tg.Word.Lo)) < 0 || c.Cmp(big.NewInt(tg.Word.Hi)) > 0)
	}
	of := func(v V) iv {
		if c := g.konst[v]; c != nil {
			if e, ok := fromBig(c); ok {
				return iv{lo: e, hi: e}
			}
		}
		return fs[v].v
	}
	exact := false
	for v := range fs {
		x := fs[v].v
		exact = exact || holdsAnInteger(tg, f, V(v)) && !x.bot && !x.within(ei(tg.Word.Lo), ei(tg.Word.Hi)) && !x.within(ep{}, u64Max)
	}
	// the answer of x op y where what is known of them gives it; of a value no execution has, either would do
	settled := func(op Op, x, y V) (bool, bool) {
		if !(past(x) || past(y)) || !holdsAnInteger(tg, f, x) || !holdsAnInteger(tg, f, y) {
			return false, false
		}
		if of(x).bot || of(y).bot {
			return false, true
		}
		d := decided(op, of(x), of(y))
		return d != nil && *d, d != nil
	}
	type at struct {
		r *Region
		i int
		k int64
	}
	var negated []at
	dead := false
	// leaves says what a dead operation would compute, of what its operands are before the tests that kill it, may be no word
	def, under := map[V]*Stmt{}, map[V]V{}
	f.Walk(func(r *Region) {
		for _, pi := range r.Pis {
			under[pi.V] = pi.Of
		}
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				def[v] = &r.Stmts[i]
			}
		}
	})
	var alive func(v V, deep int) iv
	alive = func(v V, deep int) iv {
		if w, ok := under[v]; ok && deep > 0 {
			return alive(w, deep-1)
		}
		if x := fs[v].v; !x.bot {
			return x
		}
		d := def[v]
		if d != nil && d.Op == OConst && d.Lit != nil {
			if c, ok := ConstValue(d.Lit); ok {
				if e, ok := fromBig(c); ok {
					return iv{lo: e, hi: e}
				}
			}
		}
		if d == nil || deep == 0 || len(d.Args) == 0 {
			return ivTop
		}
		switch x, y := alive(d.Args[0], deep-1), alive(d.Args[len(d.Args)-1], deep-1); {
		case d.Op == OAdd:
			return addIV(x, y)
		case d.Op == OSub:
			return subIV(x, y)
		case d.Op == OMul:
			return mulIV(x, y)
		case d.Op == OThe:
			return x
		}
		return ivTop
	}
	// a constant written by its digits is that constant wherever it stands
	closed := func(s *Stmt) bool {
		for _, a := range s.Args {
			if g.konst[a] == nil {
				return false
			}
		}
		return true
	}
	leaves := func(v V) bool { return !alive(v, 12).within(ei(tg.Word.Lo), ei(tg.Word.Hi)) }
	// AN ARM A VALUE PAST THE WORDS RULES OUT: `b < 0` of a b from 10^30 up. The test stays, since what it says is read after the rung, but held exactly it is the host's call, whose answer nothing knows,
	// so what stands in the arm was decided as if it ran, and the `a * k` in it refused (pidigits-2026-12-13). PlantPastValueAlive.
	ruled := map[*Region]bool{}
	far := func(v V) bool {
		x := fs[v].v
		return holdsAnInteger(tg, f, v) && !x.bot && !x.within(ei(tg.Word.Lo), ei(tg.Word.Hi)) && !x.within(ep{}, u64Max)
	}
	var under_ func(r *Region)
	under_ = func(r *Region) {
		ruled[r] = true
		for i := range r.Stmts {
			for _, q := range r.Stmts[i].Sub {
				under_(q)
			}
		}
		if r.T == TBranch {
			under_(r.Then)
			under_(r.Else)
		}
	}
	rule := func(c V, yes, no *Region) {
		d := def[c]
		if d == nil || !d.Op.IsCmp() || len(d.Args) != 2 || d.Name != "" || !(far(d.Args[0]) || far(d.Args[1])) || fs[d.Args[0]].v.bot || fs[d.Args[1]].v.bot || PlantPastValueAlive {
			return
		}
		if is := decided(d.Op, fs[d.Args[0]].v, fs[d.Args[1]].v); is != nil && *is {
			under_(no)
		} else if is != nil {
			under_(yes)
		}
	}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OIf {
				rule(s.Args[0], s.Sub[0], s.Sub[1])
			}
		}
		if r.T == TBranch {
			rule(r.Cond, r.Then, r.Else)
		}
	})
	found := false
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if len(s.Res) != 1 || s.Name != "" {
				continue
			}
			switch {
			case s.Op == OConst && s.Lit != nil:
				if c, ok := ConstValue(s.Lit); ok {
					g.konst[s.Res[0]] = c
				}
			case exact && (s.Op.IsArith() || s.Op.IsBit()) && holdsAnInteger(tg, f, s.Res[0]) && fs[s.Res[0]].v.bot && !closed(s) && (leaves(s.Res[0]) || ruled[r]) && !PlantDeadComputed:
				*s = Stmt{Op: OConst, Lit: core.Int(0), Res: s.Res, Src: s.Src}
				dead = true
			case (s.Op == OAdd || s.Op == OSub || s.Op == OMul) && len(s.Args) == 2 && s.Mode != MWrap && s.Mode != MWrapPair:
				if a, b := g.konst[s.Args[0]], g.konst[s.Args[1]]; a != nil && b != nil {
					c := new(big.Int)
					switch s.Op {
					case OAdd:
						c.Add(a, b)
					case OSub:
						c.Sub(a, b)
					default:
						c.Mul(a, b)
					}
					g.konst[s.Res[0]] = c
				}
			case (s.Op == ORem || s.Op == ODiv) && len(s.Args) == 2 && s.Mode != MWrap && s.Mode != MWrapPair && !PlantDividedByNegative:
				// BY −k IS BY k: a rem −k = a rem k, the remainder's sign its dividend's, and a / −k = −(a / k). A numeral's division is by a digit, and the unsigned word's of
				// two naturals, and a negative constant was refused in both
				k, a := g.konst[s.Args[1]], s.Args[0]
				if k == nil || k.Sign() >= 0 || !k.IsInt64() || !new(big.Int).Neg(k).IsInt64() || fs[a].v.within(ei(tg.Word.Lo), ei(tg.Word.Hi)) {
					continue
				}
				negated = append(negated, at{r, i, new(big.Int).Neg(k).Int64()})
			case s.Op.IsCmp() && len(s.Args) == 2:
				yes, ok := settled(s.Op, s.Args[0], s.Args[1])
				if !ok {
					continue
				}
				*s = Stmt{Op: OConst, Lit: core.Bool(yes), Res: s.Res, Src: s.Src}
				found = true
			}
		}
	})
	for n := len(negated) - 1; n >= 0; n-- { // the last first, so each index holds
		p := negated[n]
		s := p.r.Stmts[p.i]
		fresh := func() V {
			f.Types = append(f.Types, "int")
			return V(len(f.Types) - 1)
		}
		k := fresh()
		put := []Stmt{{Op: OConst, Lit: core.Int(p.k), Res: []V{k}}, s}
		put[1].Args = []V{s.Args[0], k}
		if s.Op == ODiv {
			q := fresh()
			put[1].Res = []V{q}
			zero := fresh()
			put = append(put, Stmt{Op: OConst, Lit: core.Int(0), Res: []V{zero}}, Stmt{Op: OSub, Args: []V{zero, q}, Res: s.Res, Src: s.Src})
		}
		p.r.Stmts = append(p.r.Stmts[:p.i:p.i], append(put, p.r.Stmts[p.i+1:]...)...)
	}
	if !found {
		if len(negated) == 0 && !dead {
			return false
		}
		Canonicalize(f)
		f.facts = nil
		return true
	}
	// what such a test told its arm says nothing that is not known
	f.Walk(func(r *Region) {
		out := r.Pis[:0]
		here := map[V]V{} // a name of this arm's is asked as what it was before the arm: what is known of it is what the arm's tests say, this one among them
		before := func(v V) V {
			for {
				w, ok := here[v]
				if !ok {
					return v
				}
				v = w
			}
		}
		for _, pi := range r.Pis {
			here[pi.V] = pi.Of
			if op, ok := opOfRel[pi.Rel]; ok && !pi.Len {
				if _, ok := settled(op, before(pi.Of), before(pi.Other)); ok {
					g.ren[pi.V] = pi.Of
					continue
				}
			}
			out = append(out, pi)
		}
		r.Pis = out
	})
	g.region(f.Body)
	renameAway(f, g.ren)
	Canonicalize(f)
	f.facts = nil
	return true
}

// opOfRel is the comparison a relation is.
var opOfRel = map[string]Op{"eq": OEq, "lt": OLt, "le": OLe, "gt": OGt, "ge": OGe, "ne": OEq}

type guards struct {
	f     *Func
	konst map[V]*big.Int
	yes   map[V]bool // the truth values known, true or false
	ren   map[V]V
}

// region puts in place of each choice whose answer is known the arm it takes.
func (g *guards) region(r *Region) {
	var out []Stmt
	var put func(ss []Stmt)
	put = func(ss []Stmt) {
		for i := range ss {
			s := ss[i]
			for _, sub := range s.Sub {
				g.region(sub)
			}
			if s.Op == OConst && s.Lit != nil && s.Lit.Kind == core.KBool && len(s.Res) == 1 {
				g.yes[s.Res[0]] = s.Lit.IsTrue()
			}
			if s.Op == OIf && len(s.Sub) == 2 {
				if yes, known := g.known(s.Args[0]); known {
					arm := s.Sub[1]
					if yes {
						arm = s.Sub[0]
					}
					if arm.T == TYield || arm.T == TBranch {
						for _, pi := range arm.Pis {
							g.ren[pi.V] = pi.Of
						}
						put(arm.Stmts)
						if arm.T == TYield {
							for j, v := range s.Res {
								g.ren[v] = arm.Args[j]
							}
							continue
						}
						s.Args, s.Sub = []V{arm.Cond}, []*Region{arm.Then, arm.Else}
					}
				} else if yes, same := g.same(&s); same {
					s = Stmt{Op: OConst, Lit: core.Bool(yes), Res: s.Res, Src: s.Src}
					g.yes[s.Res[0]] = yes
				}
			}
			out = append(out, s)
		}
	}
	put(r.Stmts)
	r.Stmts = out
	if r.T != TBranch {
		return
	}
	yes, known := g.known(r.Cond)
	if !known {
		g.region(r.Then)
		g.region(r.Else)
		return
	}
	arm := r.Else
	if yes {
		arm = r.Then
	}
	g.region(arm)
	for _, pi := range arm.Pis {
		g.ren[pi.V] = pi.Of
	}
	r.Stmts = append(r.Stmts, arm.Stmts...)
	r.T, r.Args, r.Cond, r.Then, r.Else = arm.T, arm.Args, arm.Cond, arm.Then, arm.Else
}

// known is a truth value's answer, followed through the names given it.
func (g *guards) known(v V) (bool, bool) {
	for {
		w, ok := g.ren[v]
		if !ok {
			break
		}
		v = w
	}
	yes, ok := g.yes[v]
	return yes, ok
}

// same says both arms of a choice do nothing but give one known answer: `a && false`.
func (g *guards) same(s *Stmt) (bool, bool) {
	if len(s.Res) != 1 {
		return false, false
	}
	var ans [2]bool
	for i, arm := range s.Sub {
		if arm.T != TYield || len(arm.Args) != 1 {
			return false, false
		}
		for _, t := range arm.Stmts {
			if t.Op != OConst && !(t.Name == "" && (t.Op.IsCmp() || t.Op.IsArith() && g.konst[t.Res[0]] != nil)) {
				return false, false
			}
		}
		yes, ok := g.known(arm.Args[0])
		if !ok {
			return false, false
		}
		ans[i] = yes
	}
	return ans[0], ans[0] == ans[1]
}
