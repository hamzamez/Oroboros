package ir

import (
	"math/big"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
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
		lo, hi, ok := core.RangeEnds(ty)
		if !ok || lo == nil && hi == nil || tg.Word.Exceeds(ty) || PlantOpenSetUnassumed && (lo == nil || hi == nil) {
			continue
		}
		for _, end := range []struct {
			op Op
			at *big.Int
		}{{OGe, lo}, {OLe, hi}} {
			if end.at == nil || !end.at.IsInt64() { // a set of no end says the one it has: `n ∈ Nat` was told to no one, and the allocator's text had an n below 0 named in 0.. (evidence-2026-12-14)
				continue
			}
			k, b := f.fresh("int"), f.fresh("bool")
			head = append(head, Stmt{Op: OConst, Lit: core.Int(end.at.Int64()), Res: []V{k}},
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

// claimsToCalls keeps, on each call the target realizes by a term, what the claims proven before it say of its arguments, as the claims go. ascii_of(out, top, 98 − top) is owed 0 <= top, and it is proven by the prover, and not by the intervals: with the claim gone no one knew it, and the body that is put at the call assumed it on no one's word. PlantClaimForgotten.
func (f *Func) claimsToCalls(tg *emit.Target) {
	if PlantClaimForgotten {
		return
	}
	type ends struct{ lo, hi *big.Int }
	var of func(p *Prop, args []V, say func(v V, rel string, n *big.Int))
	of = func(p *Prop, args []V, say func(v V, rel string, n *big.Int)) {
		switch {
		case p == nil:
		case p.K == PAnd:
			for _, q := range p.Subs {
				of(q, args, say)
			}
		case p.K == PCmp && p.L.K == EArg && p.R.K == EConst && p.L.I < len(args):
			say(args[p.L.I], p.Rel, p.R.N)
		case p.K == PCmp && p.R.K == EArg && p.L.K == EConst && p.R.I < len(args):
			say(args[p.R.I], flip(p.Rel), p.L.N)
		}
	}
	var walk func(r *Region, known map[V]ends)
	walk = func(r *Region, above map[V]ends) {
		if r == nil {
			return
		}
		known := map[V]ends{}
		for v, e := range above {
			known[v] = e
		}
		made, through := map[V]*Stmt{}, true // the operations of r that every run makes only to come here
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if through = comesPast(tg, s); !through {
				made = map[V]*Stmt{}
			}
			if countedOp(s) && s.Type == "" && !PlantClaimNotOfItsMaker {
				made[s.Res[0]] = s
			}
			if s.Op == OThe && s.Name == "" && len(s.Args) == 1 && made[s.Args[0]] != nil { // the value itself, by the name a binding or a header gives it
				made[s.Res[0]] = made[s.Args[0]]
			}
			if s.Op == ORequire && s.Claim != nil && !s.Claim.Asked {
				of(s.Claim.P, s.Args, func(v V, rel string, n *big.Int) {
					e, one := known[v], big.NewInt(1)
					lo, hi := (*big.Int)(nil), (*big.Int)(nil)
					switch rel {
					case "ge":
						lo = n
					case "gt":
						lo = new(big.Int).Add(n, one)
					case "le":
						hi = n
					case "lt":
						hi = new(big.Int).Sub(n, one)
					case "eq":
						lo, hi = n, n
					}
					if lo != nil && (e.lo == nil || lo.Cmp(e.lo) > 0) {
						e.lo = lo
					}
					if hi != nil && (e.hi == nil || hi.Cmp(e.hi) < 0) {
						e.hi = hi
					}
					known[v] = e
					if by := made[v]; by != nil {
						if len(by.Shown) == 1 { // said of it by another name
							if was := by.Shown[0]; was.Lo != nil && (e.lo == nil || was.Lo.Cmp(e.lo) > 0) {
								e.lo = was.Lo
							}
							if was := by.Shown[0]; was.Hi != nil && (e.hi == nil || was.Hi.Cmp(e.hi) < 0) {
								e.hi = was.Hi
							}
						}
						by.Shown = []Shown{{ofResult, e.lo, e.hi}}
					}
				})
			}
			if s.Op == OCall {
				if _, _, ok := tg.RealizedNames(s.Name); ok {
					s.Shown = nil
					for k, a := range s.Args {
						if e, ok := known[a]; ok && (e.lo != nil || e.hi != nil) {
							s.Shown = append(s.Shown, Shown{k, e.lo, e.hi})
						}
					}
				}
			}
			for _, sub := range s.Sub {
				walk(sub, known)
			}
		}
		walk(r.Then, known)
		walk(r.Else, known)
	}
	walk(f.Body, nil)
}

// ofResult is the Arg of what is shown of a statement's own value.
const ofResult = -1

// comesPast is whether a run at s always comes to what follows it, by what s is alone. A claim proven is passed; a loop, a choice and a host's call may be where a run ends, and what a claim past one says is not of the value made before it.
func comesPast(tg *emit.Target, s *Stmt) bool {
	switch s.Op {
	case OLoop, OIf:
		return PlantClaimOfEarlierMaker
	case OCall:
		p, ok := tg.Prims.Get(s.Name)
		return ok && p.Pure || PlantClaimOfEarlierMaker
	}
	return true
}

// tellMade gives each operation what a claim proven of its value says that the intervals do not know, as its lemma, which is a fact wherever the value is read. WHAT IS PROVEN OF A VALUE IS KNOWN OF IT (ascribed-2026-12-26): to[i] - from[i] is proven
// not below 0 by what is claimed of the two tables, the claim went when it was proven, and the browser's `ascii`, which takes a natural, was given a number of -309..309. It is asked once, after the first decision, whose facts it is met with.
func (f *Func) tellMade(tg *emit.Target) int {
	var fs []fact
	n := 0
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if len(s.Shown) != 1 || s.Shown[0].Arg != ofResult {
				continue
			}
			e := s.Shown[0]
			s.Shown = nil
			if !countedOp(s) || s.Type != "" || s.Mode == MWrap || s.Mode == MWrapPair {
				continue // of another number
			}
			if fs == nil {
				fs = analyse(tg, f)
			}
			was := fs[s.Res[0]].v
			x := was
			if e.Lo != nil {
				if at, ok := fromBig(e.Lo); ok {
					x = meetIV(x, iv{lo: at, phi: true})
				}
			}
			if e.Hi != nil {
				if at, ok := fromBig(e.Hi); ok {
					x = meetIV(x, iv{hi: at, nlo: true})
				}
			}
			// in the target's word, or its representation is still another's to choose: `hi`, known not below 0 and not within the signed word, was held in the unsigned one for it
			if x != was && !x.bot && x.within(ei(tg.Word.Lo), ei(tg.Word.Hi)) {
				s.Lemma, s.Type = true, rangeText(x)
				n++
			}
		}
	})
	if n > 0 {
		f.facts = nil
	}
	return n
}

// PlantClaimNotOfItsMaker lets what a claim proved of a value go with it, and PlantClaimOfEarlierMaker says it of one made before a statement that may be the run's last (TestWhatIsProvenOfAValueIsKnownOfIt).
var PlantClaimNotOfItsMaker, PlantClaimOfEarlierMaker bool

// PlantClaimForgotten keeps nothing of a proven claim on the call it was owed for (TestAProvenClaimGoesWithItsCall).
var PlantClaimForgotten bool

// whereShown is c with the assumptions of its parameters' sets that the arguments of s are shown to keep, by the facts where it is put or by the claims proven for it, and no others. WHAT IS ASSUMED AT A SITE IS WHAT THE SITE HAS SHOWN. The allocator assumes its size is a natural, which the program owes: put in unshown, the assumption was what proved it, and a table of a size in
// -5..5 was accepted; and a map's body, whose capacity no one owes, would have told the arm that tests it below 0 that it never runs (lengths-2026-12-14). Unshown it is left out, and what it would have proven is owed as it was. PlantAssumedUnshown.
func (c *Func) whereShown(s *Stmt, fs []fact) *Func {
	if PlantAssumedUnshown {
		return c
	}
	unshown := map[V]bool{}
	for k, p := range c.Params {
		lo, hi, ok := core.RangeEnds(c.Types[p])
		if !ok || k >= len(s.Args) {
			continue
		}
		x := ivTop
		if a := s.Args[k]; int(a) < len(fs) {
			x = fs[a].v
		}
		for _, e := range s.Shown {
			if e.Arg == k && e.Lo != nil && lo != nil && e.Lo.Cmp(lo) >= 0 {
				lo = nil
			}
			if e.Arg == k && e.Hi != nil && hi != nil && e.Hi.Cmp(hi) <= 0 {
				hi = nil
			}
		}
		if !x.bot && (lo != nil && (x.nlo || x.lo.big().Cmp(lo) < 0) || hi != nil && (x.phi || x.hi.big().Cmp(hi) > 0)) {
			unshown[p] = true
		}
	}
	if len(unshown) == 0 {
		return c
	}
	of := map[V]bool{} // the comparisons AssumeParams made of them, at the body's head
	for _, t := range c.Body.Stmts {
		if (t.Op == OGe || t.Op == OLe) && len(t.Args) == 2 && unshown[t.Args[0]] && len(t.Res) == 1 {
			of[t.Res[0]] = true
		}
	}
	g := c.Clone()
	out := g.Body.Stmts[:0]
	for i, t := range g.Body.Stmts {
		if i < 6*len(c.Params) && t.Op == OAssume && of[t.Args[0]] {
			continue
		}
		out = append(out, t)
	}
	g.Body.Stmts = out
	is := namesOf(g)
	for v, t := range g.Types { // nor does a name of it say the set
		if _, _, ok := core.RangeEnds(t); ok && unshown[is.root(V(v))] {
			g.Types[v] = "int"
		}
	}
	return g
}

// PlantAssumedUnshown puts every assumption in, shown or not (TestWhatIsAssumedAtASiteIsShownThere).
var PlantAssumedUnshown bool

// PlantOpenSetUnassumed states no set that has one end (TestAParametersOneEndIsAssumed).
var PlantOpenSetUnassumed bool

// fresh is a new value of type ty.
func (f *Func) fresh(ty string) V {
	v := V(len(f.Types))
	f.Types = append(f.Types, ty)
	return v
}
