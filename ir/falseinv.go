package ir

import "github.com/hamzamez/oroboros/emit"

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
			said := s.Claim.Say
			if said == "" {
				said = s.Claim.What
			}
			if no.at != "" {
				said += "\n  false at: " + no.at
			}
			return f.at(s) + ": " + said
		}
	}
	return ""
}
