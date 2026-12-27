package ir

import (
	"fmt"

	"github.com/hamzamez/oroboros/emit"
)

// WHAT A BODY ANSWERS, IT GIVES (docs/ownership-research.md; wrong-answers.md, "A text a body was given and answers"). A definition compiled once may answer a text that is another's too: the one it was given, a
// word of a table it was given, one text in two places of its answer. Written out where it is called, such an answer is another name of what its caller has. Compiled apart it is a value the caller is handed, and
// the caller ends its own text when it is done with it: `u = center(s, 2)`, where s is wide enough and is what center answers, was read after s was given back, and printed what had been put there since.
//
// So a text that is not the body's own to give, once, has one owner more where it is answered, as one put in a table has; a table its storage's (share-table). Then every text answered is its caller's, and the
// caller is told so (answersMade). A body that ends in its arms has no join, where the rule of joins would have said it.

// PlantAnswerUnshared answers it as it is, as before (TestWhatABodyAnswersIsItsCallers).
var PlantAnswerUnshared bool

// PlantAnswerUnasked asks no body whose its answer is (the same: with no share either the program is compiled, and reads what was given back).
var PlantAnswerUnasked bool

// isBody says f is a definition compiled once, called by its program.
func isBody(tg *emit.Target, f *Func) bool { return tg.Prims.At(f.Name).Body }

// answersOf calls each with every text or table f answers, at which place, and how many of that one value the answer had before it.
func answersOf(c *relCtx, each func(y *Region, a V, before int)) {
	num := NumeralType(c.tg)
	for _, y := range yieldsOf(c.f.Body) {
		times := map[V]int{}
		for _, a := range y.Args {
			if int(a) >= len(c.f.Types) || !c.sendable(a) || c.nobodys(c.rootOf(a)) || c.f.Types[a] == num { // a number is copied where it is another's (contract.go)
				continue
			}
			if d := c.defOf[c.rootOf(a)]; d != nil && (d.Op == OZero || d.Op == OGlobal) {
				continue // the program's image is nobody's
			}
			each(y, a, times[c.rootOf(a)])
			times[c.rootOf(a)]++
		}
	}
}

// shareAnswers gives each text and table a body answers, and that is not its own to give there, one owner more.
func shareAnswers(tg *emit.Target, f *Func) int {
	if PlantAnswerUnshared || !isBody(tg, f) || !ownMessages(tg) {
		return 0
	}
	c := newRelCtx(tg, f)
	made := c.madeHere()
	var ps []put
	answersOf(c, func(y *Region, a V, before int) {
		if before > 0 || !made(a) && !made(c.rootOf(a)) {
			ps = append(ps, put{storedAt{c.rootOf(a), -1, loc{y, len(y.Stmts)}}, -1})
		}
	})
	if len(ps) == 0 {
		return 0
	}
	insertShares(f, c, ps)
	f.facts = nil
	return len(ps)
}

// CheckAnswers is W13 of a body: each text and table it answers is its own to give, made there and given once, or has a share for its caller.
func CheckAnswers(tg *emit.Target, f *Func) error {
	if PlantAnswerUnasked || !isBody(tg, f) || !ownMessages(tg) {
		return nil
	}
	c := newRelCtxOf(tg, f, true)
	made := c.madeHere()
	var err error
	answersOf(c, func(y *Region, a V, before int) {
		if c.sharesBefore(y, len(y.Stmts))[c.rootOf(a)] > before {
			return
		}
		if before > 0 || !made(a) && !made(c.rootOf(a)) {
			err = fmt.Errorf("W13: %s answers %%%d, which another has too, and its caller will end it", f.Name, a)
		}
	})
	return err
}
