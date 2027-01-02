package ir

import (
	"cmp"
	"unicode/utf8"

	"github.com/hamzamez/oroboros/emit"
)

// RunFalse is what a run of a definition's body, at unknowns of its sets, finds false of the claims asked of, "" where it finds none. A run only ever says no (runfalse.go): what it does not find is not proven by it.
func RunFalse(tg *emit.Target, f *Func, asked func(*Claim) bool) string {
	if _, err := SelectNumbers(tg, f); err != nil {
		return ""
	}
	x := newProver(tg, f)
	u := newRuns(x)
	if u == nil {
		return ""
	}
	for c := range u.left {
		if !asked(c) {
			delete(u.left, c)
		}
	}
	u.one = true
	u.slice(falseJudge)
	for s := range f.owing() {
		if no, ran := u.no[s.Claim]; ran {
			said := cmp.Or(s.Claim.False, s.Claim.Say)
			if said == "" {
				said = s.Claim.What
			}
			if at := u.simplest(s.Claim, no.at); at != "" {
				said += "\n  false at: " + at
			}
			return f.at(s) + ": " + said
		}
	}
	return ""
}

// simplest is the values, said in the fewest letters and the first in order of those, that a run is false at c with, of as many runs again: `n = 7` and not the 20 digits that were drawn first. It is asked of a program that is refused and of no other.
func (u *runs) simplest(c *Claim, at string) string {
	if PlantFirstFalseSaid {
		return at
	}
	for steps := falseJudge; steps > 0; {
		u.seed++
		r := newRun(u.x.tg, u.x.f, u.seed, u.near)
		r.asks, r.law, r.left = map[*Claim]bool{c: true}, u.law, hostSteps
		runSaid(r)
		steps -= hostSteps - max(r.left, 0) + 20
		if r.no == nil {
			continue
		}
		if x := u.x.valuesOf(r, r.no); x != "" && cmp.Or(cmp.Compare(utf8.RuneCountInString(x), utf8.RuneCountInString(at)), cmp.Compare(x, at)) < 0 && u.meets(r) {
			at = x
		}
	}
	return at
}

// PlantFirstFalseSaid says the values of the first run that is false (TestAFalseInvariantIsRefusedWhereItIsWritten).
var PlantFirstFalseSaid bool
