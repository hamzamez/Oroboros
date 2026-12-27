package ir

import (
	"slices"

	"github.com/hamzamez/oroboros/emit"
)

// A TABLE OF TEXTS IN A MESSAGE (docs/ownership-research.md, "A table of texts sent to a process"). A MESSAGE'S TABLE OWNS EVERY WORD IN IT: whoever has it last ends each word, and then the table. So
//   - one sent has each of its words for its own, moved in or shared (owedShares), and where that is not known, what a function answered or a caller gave, a table of its own is sent instead, each word a share;
//   - one received owns its words, as one filled here does, and a word read out of it is lent by it;
//   - one received whose words may have left it is KEPT: `pick(t)` may answer t's word, and were t given up here, another who has it would end that word while it is read here.

// PlantTextsSentKept has a message hold a table of texts for good, as before (TestATableOfTextsInAMessageIsGivenBack).
var PlantTextsSentKept bool

// PlantAnothersWordsSent sends a table as it is, whosever its words are (the same: the receiver ends a word the caller reads).
var PlantAnothersWordsSent bool

// PlantReceivedGivenUp gives up a table received whose words may have left it (the same).
var PlantReceivedGivenUp bool

// PlantWordsUnasked ends a table's words without asking whether another has the table (the same: W11 refuses it).
var PlantWordsUnasked bool

// holdsWords says v is a table of texts.
func (c *relCtx) holdsWords(v V) bool { return ElemOf(c.tg, c.f.Types[v]) == "string" }

// wordsSent are the classes of tables of texts given to a message or a process.
func (c *relCtx) wordsSent(find func(V) V) map[V]bool {
	is := map[V]bool{}
	if !c.messagesOwn() {
		return is
	}
	c.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OCall && c.tg.Prims.At(s.Name).Kind == emit.ProcessKind {
				for _, a := range s.Args {
					if c.sendable(a) && c.holdsWords(a) {
						is[find(c.rootOf(a))] = true
					}
				}
			}
		}
	})
	return is
}

// ownWords says every word of v is v's own, or a literal's: what a message's table must be.
func (c *relCtx) ownWords(v V, find func(V) V) bool {
	cls := find(c.rootOf(v))
	if !c.f.Process || !c.messagesOwn() {
		for _, p := range c.f.Params {
			if find(c.rootOf(p)) == cls {
				return false // the caller's
			}
		}
	}
	if c.strOwns[cls] {
		return true
	}
	for u := range c.unknownFill {
		if find(c.rootOf(u)) == cls {
			return false
		}
	}
	return !slices.ContainsFunc(c.stored, func(st storedAt) bool { return find(c.rootOf(st.via)) == cls && !c.nobodys(st.a) })
}

// copySent sends, for each table of texts whose words are not known to be its own, `array { share(t[k]) : k ∈ 0..len(t) - 1 }`.
func copySent(tg *emit.Target, f *Func) int {
	if PlantAnothersWordsSent || !ownMessages(tg) || !HasProcesses(f) {
		return 0
	}
	c := newRelCtx(tg, f)
	find := c.classes()
	before := map[loc][]Stmt{}
	fresh := func(ty string) V { f.Types = append(f.Types, ty); return V(len(f.Types) - 1) }
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if n, _ := opOf(s); n == "" {
				continue
			}
			own := map[V]V{} // one copy a message, however often it holds it
			for j, a := range s.Args {
				if !c.sendable(a) || !c.holdsWords(a) || c.ownWords(a, find) {
					continue
				}
				w, ok := own[c.rootOf(a)]
				if !ok {
					n, k, x, y := fresh("int"), fresh("int"), fresh("string"), fresh("string")
					w = fresh(f.Types[a])
					body := &Region{Params: []V{k}, T: TYield, Args: []V{y}, Stmts: []Stmt{{Op: OIndex, Args: []V{a, k}, Res: []V{x}, FromTerm: true},
						{Op: OCall, Name: shareName, Args: []V{x}, Res: []V{y}, FromTerm: true}}}
					before[loc{r, i}] = append(before[loc{r, i}], Stmt{Op: OLen, Args: []V{a}, Res: []V{n}, FromTerm: true},
						Stmt{Op: OTabulate, Args: []V{n}, Res: []V{w}, Sub: []*Region{body}, FromTerm: true})
					own[c.rootOf(a)] = w
				}
				s.Args[j] = w
			}
		}
	})
	if len(before) == 0 {
		return 0
	}
	insertAt(before)
	f.facts = nil
	Storage(tg, f)
	return len(before)
}

// keepReceived keeps for good each table received whose words are not known to be its own any more.
func (c *relCtx) keepReceived(find func(V) V) {
	if PlantReceivedGivenUp && !c.w11 {
		return
	}
	for _, v := range sorted(c.received) {
		if d := c.defOf[v]; d != nil && c.tg.Prims.At(d.Name).Program {
			continue // no other has it: what may have left it is its words alone, and it is given back without them
		}
		if !c.strOwns[find(c.rootOf(v))] {
			c.uses[c.rootOf(v)] = append(c.uses[c.rootOf(v)], use{at: c.def[c.rootOf(v)], kind: useEscape})
		}
	}
}
