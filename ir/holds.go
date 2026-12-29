package ir

// A FACT HOLDS WHERE ITS DERIVATION DOES (ADR 0239, holds-2026-12-14). a.fs has one fact for a value, read wherever the value is in scope, by the evaluation, the decision, the prover and the choice of a representation. An assumption holds past its point: of the runs that come to it.
// So what it narrows of a value v stays only where every run that makes v comes to it, nothing between them that may not come to its end, or not at all; and else is taken back when the region it holds in is left, as an arm's guard is (back, restore).
//
// It stayed always, "an assumption sits at the function's entry", which was so when a `where` was the only one. An invariant is one at its loop's head, in an arm or not: past `if p / 2 >= 500 { 1 } else { loop … invariant p / 2 < 500 … }` p was below 1000 in both arms and after, and p · p · 4 of a p up to 2^40 was a word's.

// place is where a value is made: region r, by its statement at, or at its head (-1).
type place struct {
	r  *Region
	at int
}

// frame is a region being evaluated: its statement, what leaving it takes back, and up to which statement it is known to come to its end.
type frame struct {
	r     *Region
	at    int
	saved []savedFact
	out   *frame
	seen  int // the statements before it are looked at
	stop  int // one past the last of them that may not come to its end
}

// until is the region on leaving which what is learned here of the values vs is to be taken back: nil where it holds wherever they are read, every run that makes the last of them coming here.
//
// A LOOP'S HEAD IS COME TO WHERE THE LOOP IS, once at least, so what is assumed there holds from the loop on, of the region the loop is in; an arm is not, nor a table's rule. A loop's variables are narrowed by what is known of them in a round, and each round's facts have the first head's values among them, for which the assumption is true:
// so is what it says of a value from outside. `at` is the region it is said in, as far out as it was carried.
func (a *intervals) until(vs ...V) (fr, at *frame) {
	fr = a.frame
	for {
		for ; fr.seen < fr.at; fr.seen++ {
			if !a.ends(&fr.r.Stmts[fr.seen]) {
				fr.stop = fr.seen + 1
			}
		}
		made := false
		for _, v := range vs {
			if p, ok := a.made[v]; ok && p.r == fr.r {
				if made = true; p.at+1 >= fr.stop { // made by the one that may not end, v is made where it does
					return nil, fr
				}
			}
		}
		if made || fr.stop > 0 || fr.out == nil || PlantAssumptionLeftEarly {
			return fr, fr
		}
		if fr.out.at >= len(fr.out.r.Stmts) {
			return fr, fr
		}
		if s := &fr.out.r.Stmts[fr.out.at]; s.Op != OLoop || s.Sub[0] != fr.r {
			return fr, fr
		}
		fr = fr.out
	}
}

// PlantAssumptionLeftEarly takes back what a loop's head assumes on leaving the loop (TestAnAssumptionAtALoopsHeadIsOfTheLoop).
var PlantAssumptionLeftEarly bool

// learn is every write of what an assumption narrows.
func (a *intervals) learn(v V, f fact) {
	if a.fs[v] == f {
		return
	}
	if a.frame != nil && !PlantAssumptionStays {
		fr, at := a.until(v)
		a.say(learned{at: a.depthOf(at.r), v: v, was: a.fs[v], is: f})
		if fr != nil {
			old := a.fs[v]
			fr.saved = append(fr.saved, savedFact{v: v, full: &old})
			a.stays(v, fr.r)
		} else {
			a.stays(v, nil)
		}
	}
	a.fs[v] = f
}

func (a *intervals) learnV(v V, x iv) {
	f := a.fs[v]
	f.v = x
	a.learn(v, f)
}

// learned is one of them: a value's fact, or a difference's set, before and after, and how many regions the one it is said in stands in.
type learned struct {
	at      int
	diff    bool
	v       V
	was, is fact
	k       [2]V
	had     bool
	old, x  iv
}

func (a *intervals) say(l learned) {
	if len(a.evals) > 0 { // else nothing is recorded
		a.said = append(a.said, l)
	}
}

// PlantZoneReplayedStays has a body replayed write the differences it learned as if nothing took them back (TestWhatABodyLearnedOfOutsideIsReplayedAsLearned).
var PlantZoneReplayedStays bool

// PlantNothingSaidAgain has a body replayed say nothing of what is outside it (TestABodyReplayedSaysWhatItLearned).
var PlantNothingSaidAgain bool

// sayAgain is what a body replayed says of what is outside it (bodymemo.go), learned again where it now stands, so that it is taken back where it would have been. What it was learned from is asked: of another fact, nothing is said.
func (a *intervals) sayAgain(ls []learned) {
	for _, l := range ls {
		if PlantNothingSaidAgain {
			break
		}
		if !l.diff {
			if a.fs[l.v] == l.was {
				a.learn(l.v, l.is)
			}
			continue
		}
		if old, had := a.assumed[l.k]; had == l.had && old == l.old {
			if a.assumed == nil {
				a.assumed = map[[2]V]iv{}
			}
			if PlantZoneReplayedStays {
				a.assumed[l.k] = l.x
				continue
			}
			a.learnDiff(l.k, l.x)
		}
	}
}

// learnDiff is learn of a difference, which is of both its values: read where both are.
func (a *intervals) learnDiff(k [2]V, x iv) {
	old, had := a.assumed[k]
	if had && old == x {
		return
	}
	if a.frame != nil && !PlantAssumptionStays {
		fr, at := a.until(k[0], k[1])
		a.say(learned{at: a.depthOf(at.r), diff: true, k: k, had: had, old: old, x: x})
		if fr != nil {
			fr.saved = append(fr.saved, savedFact{diff: true, dk: k, old: old, dhad: had})
		}
	}
	a.assumed[k] = x
}

// PlantAssumptionStays keeps what an assumption narrows wherever the value is read (TestAnAssumptionHoldsWhereItIs).
var PlantAssumptionStays bool

// comesTo is whether a run at r's statement from always comes to its statement to.
func (a *intervals) comesTo(r *Region, from, to int) bool {
	for i := from; i < to; i++ {
		if !a.ends(&r.Stmts[i]) {
			return false
		}
	}
	return true
}

// ends is whether s always comes to its end: a loop proven to, and a host's pure function of what does. ARITHMETIC ALWAYS DOES, under -checked too: a fact is of the run over ℤ, where no operation traps, and the run on the target is that one up to its first trap, so each value it makes is the other's. The intervals take nothing from a trap, which is what it rests on.
// An exit or a back edge inside s leaves a loop that is in it.
//
// A CLAIM NOT YET PROVEN MAY BE WHERE THE RUN ENDS, so nothing past it is known before it. A loop's invariant is claimed on entry and then assumed at its head, and what the head assumed of a value from before the loop proved the claim: `i == n`, i from 0 and n in 0..1000, made n 0 and itself true, and a table of five was read at n
// (claims-2026-12-14). Once the claims are proven they are out of the function, and what their assumptions say holds from where the values are made.
func (a *intervals) ends(s *Stmt) bool {
	if PlantEveryStatementEnds {
		return true
	}
	switch {
	case s.Op == OLoop && !a.halted(s):
		return false
	case s.Op == ORequire && s.Claim != nil && !s.Claim.Assumed && !s.Claim.Asked && !PlantClaimEnds:
		return false
	case s.Op == OCall:
		if p, ok := a.tg.Prims.Get(s.Name); !ok || !p.Pure || a.tg.IsBottom(s.Name) { // one into ∅ is where the run ends (ADR 0090)
			return false
		}
		for _, x := range s.Args { // and of what it applies (ADR 0269)
			if d := a.def[x]; d != nil && d.Op == OFn && !PlantLatentEffectUnread && !a.regionEnds(d.Sub[0]) {
				return false
			}
		}
		return true
	case s.Op == OFn:
		return true // made, not run
	}
	for _, r := range s.Sub {
		if !a.regionEnds(r) {
			return false
		}
	}
	return true
}

func (a *intervals) regionEnds(r *Region) bool {
	if r == nil {
		return true
	}
	return a.comesTo(r, 0, len(r.Stmts)) && a.regionEnds(r.Then) && a.regionEnds(r.Else)
}

// PlantClaimEnds lets what a claim is assumed for be known before the claim (TestAnInvariantIsNotItsOwnEntry).
var PlantClaimEnds bool

// PlantEveryStatementEnds keeps an assumption's narrowing of a value made before a loop that may not end (TestAnAssumptionHoldsWhereItIs).
var PlantEveryStatementEnds bool

// RegionLeft, when a test sets it, is told of each value from outside a region whose fact the region left changed. EVALUATING A REGION LEAVES WHAT IS OUTSIDE IT AS IT WAS, but for what learn says holds further out, up to the region it does: every other write of a fact is of a value the region makes. Asked of the store after each region, whoever wrote.
var RegionLeft func(f *Func, r *Region, v V, was, is string)

// stays notes that what was learned of v holds until region up is left, or wherever it is read.
func (a *intervals) stays(v V, up *Region) {
	if RegionLeft == nil {
		return
	}
	if a.stayed == nil {
		a.stayed = map[V]*Region{}
	}
	if was, ok := a.stayed[v]; !ok || was != nil {
		a.stayed[v] = up
	}
}

// leaves is what region r is to have left alone, asked when it is left.
func (a *intervals) leaves(r *Region) func() {
	was, stayed := append([]fact(nil), a.fs...), a.stayed
	a.stayed = nil
	return func() {
		inside := map[*Region]bool{}
		var walk func(r *Region)
		walk = func(r *Region) {
			if r == nil {
				return
			}
			inside[r] = true
			walk(r.Then)
			walk(r.Else)
			for i := range r.Stmts {
				for _, s := range r.Stmts[i].Sub {
					walk(s)
				}
			}
		}
		walk(r)
		for v, f := range was {
			p, ok := a.made[V(v)]
			if up, kept := a.stayed[V(v)]; !ok || inside[p.r] || kept && up != r || a.fs[v] == f {
				continue
			}
			RegionLeft(a.f, r, V(v), show(f.v), show(a.fs[v].v))
		}
		for v, up := range a.stayed { // what holds further out is the region's about it to ask
			if up == r {
				delete(a.stayed, v)
			}
		}
		for v, up := range stayed {
			if a.stayed == nil {
				a.stayed = map[V]*Region{}
			}
			if now, ok := a.stayed[v]; !ok || now != nil {
				a.stayed[v] = up
			}
		}
	}
}
