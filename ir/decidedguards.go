package ir

import (
	"maps"
	"math/big"
	"slices"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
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

// PlantQuotientKeepsTheFact leaves a / −k's fact on the a / k it is computed by (TestAQuotientsFactIsItsOwn).
var PlantQuotientKeepsTheFact bool

// PlantPastValueAlive computes what stands in an arm a value past the words rules out (TestAValuePastTheWordsDecides).
var PlantPastValueAlive bool

// PlantPastTheWordTested leaves such a test a test (TestGuardsOverTheIntegers).
var PlantPastTheWordTested bool

// PlantUnequalUnread leaves x = c under x ≠ c a test (TestASettledTestOfAPastValue).
var PlantUnequalUnread bool

// A TEST BETWEEN TWO WORDS IS DECIDED BY WHAT IS PROVEN OF THEM: `if len(t) <= 16 { insertion(t) } else { merge(t) }` is one meaning with two bodies, and where a `where` or a test above says how long t is, the
// proof has chosen, and the other body is no part of the program. chooseBodies asks it of f's first facts, before what else is proven is sought, so that what follows is of the body chosen (chosen-2026-12-29).
//
// Only of what a later decision knows too: a length, a parameter or a constant, by any names, each name's test one against a constant. A loop's counter may be bounded by a value that a rung above the word holds,
// of which less is known after it, and the test is then what bounds it (examples/big/render.oro): the host runs that one.
func chooseBodies(tg *emit.Target, f *Func) bool {
	fs := f.facts
	if PlantProvenTestKept || len(fs) != f.NV() {
		return false
	}
	def, under := map[V]*Stmt{}, map[V]Pi{}
	f.Walk(func(r *Region) {
		for _, pi := range r.Pis {
			under[pi.V] = pi
		}
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				def[v] = &r.Stmts[i]
			}
		}
	})
	// what is assumed is no test: decided by the fact it gives, it would be `assume true`, and the fact gone
	assumed := map[V]bool{}
	var given func(v V)
	given = func(v V) {
		if d := def[v]; d != nil && !assumed[v] && !PlantAssumedDecided {
			assumed[v] = true
			for _, a := range d.Args {
				given(a)
			}
			for _, r := range d.Sub {
				for _, a := range r.Args {
					given(a)
				}
			}
		}
	}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OAssume {
				for _, a := range s.Args {
					given(a)
				}
			}
		}
	})
	constant := func(v V) bool { return def[v] != nil && def[v].Op == OConst }
	var stays func(v V) bool
	stays = func(v V) bool {
		if pi, ok := under[v]; ok {
			return constant(pi.Other) && stays(pi.Of)
		}
		if d := def[v]; d != nil {
			return d.Op == OConst || d.Op == OLen
		}
		return slices.Contains(f.Params, v)
	}
	g := &guards{f: f, konst: map[V]*big.Int{}, yes: map[V]bool{}, ren: map[V]V{}}
	found := false
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if !s.Op.IsCmp() || len(s.Args) != 2 || len(s.Res) != 1 || s.Name != "" || assumed[s.Res[0]] || !stays(s.Args[0]) || !stays(s.Args[1]) || !holdsAnInteger(tg, f, s.Args[0]) || !holdsAnInteger(tg, f, s.Args[1]) {
				continue
			}
			x, y := fs[s.Args[0]].v, fs[s.Args[1]].v
			if x.bot || y.bot {
				continue
			}
			if is := decided(s.Op, x, y); is != nil {
				*s = Stmt{Op: OConst, Lit: core.Bool(*is), Res: s.Res, Src: s.Src}
				found = true
			}
		}
	})
	if !found {
		return false
	}
	g.region(f.Body, nil)
	f.rename(g.ren)
	g.restate(f)
	dropUnimplied(tg, f)
	Canonicalize(f)
	f.facts = nil
	return true
}

// PlantAssumedDecided decides what is assumed too, and nothing is left of it (TestABodyIsChosenByProof).
var PlantAssumedDecided bool

// PlantProvenTestKept leaves such a test the host's, whatever is proven, as before (TestABodyIsChosenByProof).
var PlantProvenTestKept bool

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
	wide := func(s *Stmt) bool { // of a number that may be no word
		for _, a := range s.Args {
			if leaves(a) {
				return true
			}
		}
		return false
	}
	// AN ARM NO EXECUTION ENTERS COMPUTES NOTHING, in a function with a value past the words: what is computed of a number that may be no word is any number, so 0. The test stays the host's, since what it says is read
	// after the rung (examples/big/render.oro); but then nothing says the arm is dead, and what stands in it was decided as if it ran: the `a * k` under `b < 0` of a b from 10^30 up (pidigits-2026-12-13, PlantPastValueAlive). What it hands on is of the choice's set as any arm's is (big.go, flows).
	ruled := map[*Region]bool{}
	// AND BY WHICH TEST: one of two words the decision after the rung reads again, and knows the arm dead by it; one of a value past them is the host's then, and nothing knows. So of an arm such a test rules out no operation is left that the facts give no value,
	// one of words alone too: the `a * k` above, a and k words (nightly-2026-12-22).
	unseen := map[*Region]bool{}
	above := map[V]Pi{} // what the arm that gives a name says of it
	f.Walk(func(r *Region) {
		for _, pi := range r.Pis {
			above[pi.V] = pi
		}
	})
	// x ≠ c, said by a test above, is no interval's: it answers x = c (deadarms-2026-12-22)
	lit := func(v V) *big.Int {
		if d := def[v]; d != nil && d.Op == OConst && d.Lit != nil {
			if c, ok := ConstValue(d.Lit); ok {
				return c
			}
		}
		return nil
	}
	differs := func(x, y V) bool {
		c := lit(y)
		if c == nil || PlantUnequalUnread {
			return false
		}
		for pi, ok := above[x]; ok; pi, ok = above[pi.Of] {
			if d := lit(pi.Other); pi.Rel == "ne" && !pi.Len && d != nil && d.Cmp(c) == 0 {
				return true
			}
		}
		return false
	}
	// truth is a guard's answer where the facts give it, through the choices `&&`, `||` and `!` are.
	var truth func(c V, deep int) (yes, ok bool)
	truth = func(c V, deep int) (bool, bool) {
		d := def[c]
		switch {
		case d == nil || deep == 0 || d.Name != "":
		case d.Op == OConst && d.Lit != nil && d.Lit.Kind == core.KBool:
			return d.Lit.IsTrue(), true
		case d.Op.IsCmp() && len(d.Args) == 2 && holdsAnInteger(tg, f, d.Args[0]) && holdsAnInteger(tg, f, d.Args[1]):
			if is := decided(d.Op, fs[d.Args[0]].v, fs[d.Args[1]].v); is != nil {
				return *is, true
			}
			if (d.Op == OEq || d.Op == ONe) && (differs(d.Args[0], d.Args[1]) || differs(d.Args[1], d.Args[0])) {
				return d.Op == ONe, true
			}
		case d.Op == OIf && len(d.Res) == 1 && len(d.Sub) == 2 && d.Sub[0].T == TYield && d.Sub[1].T == TYield:
			a, aok := truth(d.Sub[0].Args[0], deep-1)
			b, bok := truth(d.Sub[1].Args[0], deep-1)
			if c, ok := truth(d.Args[0], deep-1); ok && c {
				return a, aok
			} else if ok {
				return b, bok
			}
			return a, aok && bok && a == b
		}
		return false, false
	}
	// tested is whether a guard is, or is a connective over, a comparison of a number that may be no word.
	var tested func(c V, deep int) bool
	tested = func(c V, deep int) bool {
		d := def[c]
		switch {
		case d == nil || deep == 0:
		case d.Op.IsCmp():
			return wide(d)
		case d.Op == OIf && len(d.Sub) == 2 && d.Sub[0].T == TYield && d.Sub[1].T == TYield && len(d.Res) == 1:
			return tested(d.Args[0], deep-1) || tested(d.Sub[0].Args[0], deep-1) || tested(d.Sub[1].Args[0], deep-1)
		}
		return false
	}
	var hands func(r *Region, never, hidden bool)
	hands = func(r *Region, never, hidden bool) {
		ruled[r] = never && !PlantPastValueAlive
		unseen[r] = hidden && !PlantPastValueAlive
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for k, q := range s.Sub {
				dies, hid := never, hidden
				if s.Op == OIf && len(s.Sub) == 2 {
					if is, ok := truth(s.Args[0], 8); ok && is == (k == 1) {
						dies, hid = true, hidden || tested(s.Args[0], 8)
					}
				}
				hands(q, dies, hid)
			}
		}
		if r.T == TBranch {
			is, ok := truth(r.Cond, 8)
			hid := ok && tested(r.Cond, 8)
			hands(r.Then, never || ok && !is, hidden || hid && !is)
			hands(r.Else, never || ok && is, hidden || hid && is)
		}
	}
	if exact {
		hands(f.Body, false, false)
	}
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
			case exact && (s.Op.IsArith() || s.Op.IsBit()) && holdsAnInteger(tg, f, s.Res[0]) && !closed(s) && !PlantDeadComputed && (fs[s.Res[0]].v.bot && (leaves(s.Res[0]) || unseen[r]) || ruled[r] && wide(s)):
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
			neg := Stmt{Op: OSub, Args: []V{zero, q}, Res: s.Res, Src: s.Src}
			// WHAT IS KNOWN OF A VALUE STAYS WITH THE VALUE: the statement carried a fact of a / −k (HoldResidues' or AskFits'), and is a / k's now. Left there, q was in a set of negative numbers and in one of natural ones, so in none, and what no execution computes is 0:
			// a program that prints 7 printed 0 on windows (quotfact-2026-12-22). PlantQuotientKeepsTheFact.
			if !PlantQuotientKeepsTheFact {
				neg.Lemma, neg.Type = s.Lemma, s.Type
				put[1].Held, put[1].Lemma, put[1].Type = false, false, ""
			}
			put = append(put, Stmt{Op: OConst, Lit: core.Int(0), Res: []V{zero}}, neg)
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
	g.region(f.Body, nil)
	f.rename(g.ren)
	g.restate(f)
	dropUnimplied(tg, f)
	Canonicalize(f)
	f.facts = nil
	return true
}

type guards struct {
	f     *Func
	konst map[V]*big.Int
	yes   map[V]bool // the truth values known, true or false
	ren   map[V]V
	left  map[State]State // the state a choice taken out was said to leave, as the one it leaves now
}

// restate names in every statement the states that are left. A choice says with states of its own what its arms left (spec/states.md), and where one arm stands in its place each is the arm's last of that place, or the one
// before the choice where that arm changed nothing (wholefill-2026-12-29).
func (g *guards) restate(f *Func) {
	if len(g.left) == 0 || PlantTakenArmUnstated {
		return
	}
	of := func(ks []State) {
		for i, k := range ks {
			for {
				w, ok := g.left[k]
				if !ok || w == k {
					break
				}
				k = w
			}
			ks[i] = k
		}
	}
	f.Walk(func(r *Region) {
		of(r.At)
		for i := range r.Stmts {
			s := &r.Stmts[i]
			of(s.At)
			of(s.To)
			of(s.In)
		}
	})
}

// PlantTakenArmUnstated leaves the choice's own states with who reads them (TestAChoiceTakenOutLeavesItsArmsStates).
var PlantTakenArmUnstated bool

// region puts in place of each choice whose answer is known the arm it takes; at is the state each place is in where r begins, as far as r's function has said.
func (g *guards) region(r *Region, at map[int32]int32) {
	at = maps.Clone(at)
	if at == nil {
		at = map[int32]int32{}
	}
	now := func(ks []State) {
		for _, k := range ks {
			at[k.P] = k.K
		}
	}
	var out []Stmt
	var put func(ss []Stmt)
	put = func(ss []Stmt) {
		for i := range ss {
			s := ss[i]
			for _, sub := range s.Sub {
				in := at
				if len(s.In) > 0 {
					in = maps.Clone(at)
					for _, k := range s.In {
						in[k.P] = k.K
					}
				}
				g.region(sub, in)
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
							for _, k := range s.To {
								if g.left == nil {
									g.left = map[State]State{}
								}
								g.left[k] = State{k.P, at[k.P]}
							}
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
			now(s.To)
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
		g.region(r.Then, at)
		g.region(r.Else, at)
		return
	}
	arm := r.Else
	if yes {
		arm = r.Then
	}
	g.region(arm, at)
	for _, pi := range arm.Pis {
		g.ren[pi.V] = pi.Of
	}
	r.Stmts = append(r.Stmts, arm.Stmts...)
	r.T, r.Args, r.Cond, r.Then, r.Else = arm.T, arm.Args, arm.Cond, arm.Then, arm.Else
}

// known is a truth value's answer, followed through the names given it.
func (g *guards) known(v V) (bool, bool) {
	yes, ok := g.yes[names(g.ren).root(v)]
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
