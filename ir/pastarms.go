package ir

// WHAT BOTH ARMS KNOW OF A VALUE IS KNOWN PAST THE CONDITIONAL (sixgaps-2026-12-29, 2). The runs past `if c { A } else { B }` are those that came to A's end or to B's, and a value from before it is the same past it. So its fact there is met with the hull of what it is at the two ends:
// the join of a forward analysis, α(X ∪ Y) = α(X) ⊔ α(Y) (Cousot and Cousot 1977), of every value and not only of those the arms yield. An arm that does not come to its end adds nothing.
//
// An arm's facts were taken back as it was left, all of them. Where the program held the value in a cell, the arms' names of it were joined, as a φ's are, and the hull came with them; where it had given the value a name, `n = q.size`, nothing did: `if n >= len(t) { if n > 2^29 { abandon(…) } …; t := longer }; t[n] := x`
// left n below no table's length, and the size after it was refused on Windows as past the word.
//
// Where the two arms only part what was known, the hull is what was known and nothing is learned.
//
// OF A DIFFERENCE OF TWO VALUES NOTHING IS CARRIED. An arm is dead while a loop's variables climb and not when they are there, and what the other says then is of that round's variables: x - b >= 0 while a subtraction's borrow b is 0, the first round's, kept for every round, printed 2^169 - 1 wrong.
// A value from outside the loop is the same in every round, the first among them, and one made in it is made again.

// PlantArmsForgotten takes back all an arm knows, as before (TestWhatBothArmsKnowStays).
var PlantArmsForgotten bool

// PlantOneArmBelieved takes the first arm's facts for both's (TestWhatBothArmsKnowIsTrue).
var PlantOneArmBelieved bool

// endFact is what a value is at an arm's end.
type endFact struct {
	v V
	f fact
}

// armEnd collects what is known at the end of arm r of the values its condition, sv, and its statements narrowed.
type armEnd struct {
	r  *Region
	sv []savedFact
	ks []endFact
}

// atEnd notes the facts as r's end is come to, before they are taken back.
func (a *intervals) atEnd(r *Region, saved []savedFact) {
	e := a.ending
	if e == nil || e.r != r || PlantArmsForgotten {
		return
	}
	depth := a.depthOf(r)
	for _, xs := range [2][]savedFact{e.sv, saved} {
		for i := range xs {
			x := &xs[i]
			if !x.bot && !x.diff && a.before(x.v, depth) && a.fs[x.v] != x.was(a.fs[x.v]) {
				e.ks = append(e.ks, endFact{x.v, a.fs[x.v]})
			}
		}
	}
}

// was is the fact x takes back, of a value whose fact is now f.
func (x *savedFact) was(f fact) fact {
	if x.full != nil {
		return *x.full
	}
	f.v = x.old
	return f
}

// before is whether v is made outside every region of that depth it may be seen in.
func (a *intervals) before(v V, depth int) bool {
	p, ok := a.made[v]
	return !ok || a.depthOf(p.r) < depth
}

// pastArms learns what the two ends know, of the runs that come past the conditional: ok1 and ok2 are whether each arm comes to its end.
func (a *intervals) pastArms(e1, e2 *armEnd, ok1, ok2 bool) {
	if PlantArmsForgotten || a.frame == nil || !ok1 && !ok2 {
		return
	}
	if PlantOneArmBelieved {
		ok2 = false
	}
	one, other := e1.ks, e2.ks
	switch {
	case !ok1:
		one, other = other, nil
	case !ok2:
		other = nil
	case len(one) == 0 || len(other) == 0:
		return
	}
	if len(one) == 0 {
		return
	}
	both := ok1 && ok2
	defer a.pastIt()()
	if fr := a.frame; fr.at == len(fr.r.Stmts) && !(a.regionEnds(fr.r.Then) && a.regionEnds(fr.r.Else)) { // a region's own branch is none of its statements, of which until asks
		a.until()
		fr.stop = fr.at + 1
	}
	for _, x := range one {
		if both {
			i := 0
			for i < len(other) && other[i].v != x.v {
				i++
			}
			if i == len(other) {
				continue
			}
			x.f = joinF(x.f, other[i].f)
		}
		f := a.fs[x.v]
		f.v = meetIV(f.v, x.f.v)
		if f.hasLn && x.f.hasLn {
			f.ln = meetIV(f.ln, x.f.ln)
		}
		a.learn(x.v, f)
	}
}

// pastIt stands past the statement being evaluated, a conditional, until the function it gives is called: what is learned here is of the runs that came to its end, and until asks of it, as of those before it, whether every run does.
func (a *intervals) pastIt() func() {
	fr := a.frame
	at := fr.at
	if !PlantPastIsBefore {
		fr.at = min(at+1, len(fr.r.Stmts))
	}
	return func() { fr.at = at }
}

// PlantPastIsBefore learns it as if it were known before the conditional, whose arm may be where the run ends (TestWhatBothArmsKnowIsTrue).
var PlantPastIsBefore bool
