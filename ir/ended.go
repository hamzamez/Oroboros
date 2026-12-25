package ir

import (
	"fmt"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// WHAT ENDED A FACT (ADR 0261 item 5). A claim is of the state it stands in, and what was known of a buffer's places, or of an object, is known until a statement that may write them. Where a claim does not follow for that, the refusal names the statement.
//
// Which it is, is a question of the claim and not of the text: c ended what φ rests on where φ follows once c is assumed to leave every memory as it was, {R} c {R}, and does not without. So the prover is asked, of the claim refused and of no other, with the nearest n of
// the statements before it spared, for n from 1: the n-th is the one what φ rests on was known before. Not all of them at once and then fewer: the statement that made φ true is one too, and spared with the rest it makes nothing true. Where the assumption contradicts what is known after (a store the claim reads the value of), everything follows from it, so nothing is said.

// endedMost bounds the statements asked about: a refusal's cost, each question a proof of its one claim.
const endedMost = 8

// AN EXPLANATION COSTS NO MORE THAN WHAT IT EXPLAINS. Each question is a proof of its own, the invariants of the loops sought again with it, and in a program of a thousand lines eight of them took minutes after the refusal was
// known: from outside, a compiler that hangs (the raylib session's wall 8). So all of them together may make as many attempts as the function's own proof did, and explainLeast where that made few. They are
// counted and not timed, so that a refusal says the same on every machine.
var explainLeast = 2000

// PlantExplainsForEver gives them no end, as before (TestAnExplanationCostsNoMore).
var PlantExplainsForEver bool

// endedBy is the line that names what ended the fact a claim that does not follow rests on, "" where that is no reason.
func endedBy(tg *emit.Target, f *Func, claim *Stmt, most int) string {
	if PlantEndedUnsaid || f.spared != nil {
		return ""
	}
	cs := writesBefore(tg, f, claim)
	if len(cs) == 0 {
		return ""
	}
	defer func(p *Prop, k, i string) {
		f.spared, claim.Claim.P, claim.Claim.Known, claim.Claim.Instance = nil, p, k, i
	}(claim.Claim.P, claim.Claim.Known, claim.Claim.Instance)
	left := &most
	if PlantExplainsForEver {
		left = nil
	}
	follows := func(ss []*Stmt) bool {
		f.spared = map[*Stmt]bool{}
		for _, s := range ss {
			f.spared[s] = true
		}
		_, open := proveWith(tg, f, claim, true, left) // as a question is asked, the simplex's answer or none: it explains a refusal, and is not to cost what the refusal did
		return len(open) == 0                          // none, too, where the attempts are out
	}
	lo := 1
	for ; !follows(cs[:lo]); lo++ {
		if lo == min(len(cs), endedMost) || left != nil && *left < 0 {
			return ""
		}
	}
	p := claim.Claim.P
	claim.Claim.P = False
	absurd := follows(cs[:lo])
	claim.Claim.P = p
	if absurd && !PlantEndedAbsurd {
		return ""
	}
	s := cs[lo-1]
	what := "what it rests on ended at " + wroteText(s)
	if s.Op == OSet {
		return what + ", which may write the place it reads"
	}
	return what + ", which may write what it reads"
}

// writesBefore is the statements that may run before the claim and write memory, the nearest first: those above it, and of a loop it stands in those of its rounds.
func writesBefore(tg *emit.Target, f *Func, claim *Stmt) (out []*Stmt) {
	up := map[*Region]step{}
	owner := map[*Region]*Stmt{}
	var at step
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s == claim {
				at = step{r, i}
			}
			for _, q := range s.Sub {
				up[q], owner[q] = step{r, i}, s
			}
		}
		if r.T == TBranch {
			up[r.Then], up[r.Else] = step{r, len(r.Stmts)}, step{r, len(r.Stmts)}
		}
	})
	seen := map[*Stmt]bool{}
	var in func(r *Region, n int)
	in = func(r *Region, n int) {
		if n == len(r.Stmts) && r.T == TBranch {
			in(r.Else, len(r.Else.Stmts))
			in(r.Then, len(r.Then.Stmts))
		}
		for i := n - 1; i >= 0; i-- {
			s := &r.Stmts[i]
			for k := len(s.Sub) - 1; k >= 0; k-- {
				in(s.Sub[k], len(s.Sub[k].Stmts))
			}
			if s.Wrote != nil && !seen[s] && !ownStore(s) {
				seen[s] = true
				out = append(out, s)
			}
		}
	}
	for r, n := at.r, at.at; r != nil; {
		for i := n - 1; i >= 0; i-- { // not the arms below r's branch, which the claim is in one of
			s := &r.Stmts[i]
			for k := len(s.Sub) - 1; k >= 0; k-- {
				in(s.Sub[k], len(s.Sub[k].Stmts))
			}
			if s.Wrote != nil && !seen[s] && !ownStore(s) {
				seen[s] = true
				out = append(out, s)
			}
		}
		if o := owner[r]; o != nil && o.Op == OLoop {
			in(r, len(r.Stmts))
		}
		p, ok := up[r]
		if !ok {
			break
		}
		r, n = p.r, p.at
	}
	return out
}

// ownStore is a store the program did not write: of `var t := array { n : _ ∈ 0..1 }`, D's loop fills t at its own #i (core's localBinder). It is t's making and ended nothing, and a message of it showed “…`[#i] := n` (the book's no-lend). PlantOwnStoreNamed.
func ownStore(s *Stmt) bool {
	k := s.Wrote.Kids
	return s.Op == OSet && len(k) == 4 && k[2].Kind == core.KName && strings.HasPrefix(k[2].Name, "#") && !PlantOwnStoreNamed
}

// wroteText is a store as `b[i] := x`, a call as the program writes it.
func wroteText(s *Stmt) string {
	k := s.Wrote.Kids
	if s.Op == OSet && len(k) == 4 {
		return fmt.Sprintf("`%s[%s] := %s`", core.ShowTerm(k[1]), core.ShowTerm(k[2]), core.ShowTerm(k[3]))
	}
	return "`" + strings.ReplaceAll(core.ShowTerm(s.Wrote), "`", "") + "`"
}

// PlantOwnStoreNamed names the store of a loop the compiler wrote (TestARefusalNamesWhatEndedItsFact).
var PlantOwnStoreNamed bool

// PlantEndedUnsaid names nothing, as before (TestARefusalNamesWhatEndedItsFact).
var PlantEndedUnsaid bool

// PlantEndedAbsurd names a statement whose sparing contradicts what is known after it (TestARefusalNamesWhatEndedItsFact).
var PlantEndedAbsurd bool

// ExplainLeast sets explainLeast for a test, and gives back what it was.
func ExplainLeast(n int) int {
	was := explainLeast
	explainLeast = n
	return was
}
