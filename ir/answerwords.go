package ir

import (
	"slices"

	"github.com/hamzamez/oroboros/emit"
)

// A TABLE OF TEXTS A FUNCTION ANSWERS (docs/ownership-research.md; bodyowner-2026-12-27.md). What a call answers is made there, so its caller gives it back; and the words in it? A caller sees no one put them
// there, so it gave back the table and kept every word: an `Array(String)` answered by a body compiled once lost its words at each call. It is a message's question (sentwords.go), and its answer is the same: the
// function says of each table of texts it answers that EVERY WORD IN IT IS THE TABLE'S, moved in or a literal's, and then the caller has it as it has a message's.
//
// It is said where nothing else has one of them: no word was given to what keeps it, and nothing answered beside the table may be a word of it.

// PlantAnsweredWordsUnsaid says it of no table, as before (TestTheWordsAFunctionAnswersAreGivenBack: they are lost).
var PlantAnsweredWordsUnsaid bool

// PlantAnsweredWordsUnasked says it of every table (the same: a word is read after its end).
var PlantAnsweredWordsUnasked bool

// answersWords says of each of f's results that it is a table of texts whose words are its own.
func answersWords(tg *emit.Target, f *Func) []bool {
	if !slices.ContainsFunc(f.Results, func(t string) bool { return ElemOf(tg, t) == "string" }) || !ownMessages(tg) || PlantAnsweredWordsUnsaid {
		return nil
	}
	c := newRelCtx(tg, f)
	find, made, owned := c.classes(), c.madeHere(), c.ownership()
	drops := c.drops(func(v V) bool { return owned[v] })
	kept := map[V]bool{} // the classes a word of which, or the table, is where no one follows it
	for v, us := range c.uses {
		if slices.ContainsFunc(us, func(u use) bool { return u.kind == useEscape }) {
			kept[find(v)] = true
		}
	}
	own := func(v V) bool {
		cls := find(c.rootOf(v))
		if kept[cls] || !c.ownWords(v, find) {
			return false
		}
		return !c.strOwns[cls] || drops[c.rootOf(v)] == -1
	}
	out := make([]bool, len(f.Results))
	for j, t := range f.Results {
		out[j] = ElemOf(tg, t) == "string"
	}
	for _, y := range yieldsOf(f.Body) {
		for j, a := range y.Args {
			if j >= len(out) || !out[j] || PlantAnsweredWordsUnasked {
				continue
			}
			out[j] = own(a)
			for k, b := range y.Args {
				switch {
				case k == j:
				case isString(c.f.Types[b]):
					out[j] = out[j] && (made(b) || c.textNobodys(b))
				case c.holdsWords(b):
					out[j] = out[j] && find(c.rootOf(a)) != find(c.rootOf(b)) && own(b)
				}
			}
		}
	}
	return out
}
