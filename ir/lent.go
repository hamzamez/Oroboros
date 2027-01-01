package ir

import (
	"fmt"
	"slices"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// W18 AND W20: WHAT IS LENT IS READ WHILE IT IS WHAT IT WAS (ADR 0191 item 3, ADR 0294; window-research §4, keptin-2026-12-23).
//
// A table a host's call answers is a WINDOW where its declaration does not say it is given: a part of what an object holds, which means what it meant until something changes that object. A table of the program's that a call KEEPS is
// the object's from there on, and a call that may write what the object holds may write it. Both are one sentence, that a read is at the state the table was had at, and the order of the states says it (states.go). Nothing here
// asks who may reach what.
//
// WHAT IS LENT IS NOBODY'S TO GIVE, which is no question of order: a window is not answered by the function, and is given to no call that may write it or keep a part of it.

// CheckLent names f's states and refuses a table read when it may be another than it was, or given away.
func CheckLent(tg *emit.Target, f *Func) error {
	n := nameStates(tg, f, false)
	if err := n.givenAway(); err != nil {
		return err
	}
	return statesKept(f, n.why)
}

// givenAway refuses a window that leaves the function, or that a call may write or keep.
func (n *namer) givenAway() (err error) {
	if len(n.lent) == 0 || PlantWindowGivenAway {
		return nil
	}
	n.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OCall || err != nil {
				continue
			}
			p, ok := n.tg.Prims.Get(s.Name)
			if _, _, _, slot := slotLeafOf(s.Name); slot || ok && p.Pure {
				continue
			}
			for i, a := range s.Args {
				if len(n.lent[a]) > 0 && (!ok || p.Writes(i) || p.Left(i) != emit.LeftBack) {
					err = n.whileRead(a, s)
				}
			}
		}
	})
	var ends func(r *Region)
	ends = func(r *Region) {
		if r.T == TBranch {
			ends(r.Then)
			ends(r.Else)
		}
		if r.T != TYield || err != nil {
			return
		}
		for _, a := range r.Args {
			if len(n.lent[a]) > 0 {
				err = fmt.Errorf("%s is a window into the host's memory, and it leaves the function: its caller would read it after a call that ends it. "+
					"Answer a copy, or declare `ensure r ↦ _` where the host gives its memory (ADR 0191)", callText(n.viewOf(a, -1)))
			}
		}
	}
	ends(n.f.Body)
	return err
}

func (n *namer) whileRead(a V, s *Stmt) error {
	return fmt.Errorf("%s is a window into the host's memory, and it is given to %s, which may write that memory while it reads it, or keep it. Copy it first (ADR 0191)", callText(n.viewOf(a, -1)), callText(s))
}

// why says of a read of vs, by s or where the function ends, that is not at the state k, what changed it: by, nil where a call does while it reads.
func (n *namer) why(s *Stmt, vs []V, k State, by *Stmt) error {
	changed := callText(n.changer(by, k.P))
	if n.isHeld(k.P) {
		how := "and it is read after that"
		if s == nil {
			how = "and it is not this call's alone to give: another name has it, or it is a constant of the program's"
			vs = n.others
		}
		for _, h := range n.keeps {
			if p, ok := n.held[h.t]; ok && p == k.P {
				by := callText(h.s)
				return fmt.Errorf("%s keeps the table it is given, and %s may write it, being given what holds it, %s. Give %s a copy no one else has, one a call says is new (`bytes.Clone`)", by, changed, how, by)
			}
		}
	}
	for _, a := range vs {
		if slices.Contains(n.lentOf(a), k.P) {
			if by == nil {
				return n.whileRead(a, s)
			}
			return fmt.Errorf("%s is a window into the host's memory, and it is read after %s, which may write that memory. Copy it before that call, or read it before (ADR 0191)", callText(n.viewOf(a, k.P)), changed)
		}
	}
	return nil
}

// changer is the call in s that changes the place p, s itself where none in it does.
func (n *namer) changer(s *Stmt, p int32) *Stmt {
	if s == nil || s.Op == OCall {
		return s
	}
	for _, b := range s.Sub {
		var in func(r *Region) *Stmt
		in = func(r *Region) *Stmt {
			for i := range r.Stmts {
				if hasPlace(r.Stmts[i].To, p) {
					return n.changer(&r.Stmts[i], p)
				}
			}
			if r.T == TBranch {
				if s := in(r.Then); s != nil {
					return s
				}
				return in(r.Else)
			}
			return nil
		}
		if c := in(b); c != nil {
			return c
		}
	}
	return s
}

// viewOf is the call that answered the window the table v is, or is of: of an object at the place p, or of any for −1.
func (n *namer) viewOf(v V, p int32) *Stmt {
	back := map[V][]V{}
	for a, bs := range n.flow {
		for _, b := range bs {
			back[b] = append(back[b], a)
		}
	}
	seen := map[V]bool{v: true}
	for todo := []V{v}; len(todo) > 0; todo = todo[1:] {
		if x := todo[0]; slices.Contains(n.views, x) && (p < 0 || slices.Contains(n.lentOf(x), p)) {
			return n.def[x]
		}
		for _, y := range back[todo[0]] {
			if !seen[y] {
				seen[y] = true
				todo = append(todo, y)
			}
		}
	}
	return n.def[v]
}

// writesHeld is whether a call in f may write into an object f was given, as far as its types say: what is given a cell that has an object, and a function of the program's that has such a call.
func writesHeld(tg *emit.Target, f *Func) bool {
	n := &namer{tg: tg, f: f}
	holds := func(v V) bool { return n.mem(v) && !n.plain(v) }
	found, zero := false, map[*Stmt]map[V]bool{}
	f.Walk(func(r *Region) {
		emptyCells(r, zero)
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OCall {
				continue
			}
			p, ok := tg.Prims.Get(s.Name)
			for _, a := range s.Args {
				if ok && p.Program {
					found = found || p.WritesHeld && holds(a)
				} else {
					found = found || (!zero[s][a] || PlantBodysZeroHolds) && core.IsCell(f.Types[a]) && tg.HasMemory(core.CellElem(f.Types[a]))
				}
			}
		}
	})
	return found && slices.ContainsFunc(f.Params, holds)
}

// PlantBodysZeroHolds has an empty cell that a function gives a call hold what the function was given (TestAnEmptyCellHoldsNothing).
var PlantBodysZeroHolds bool

// PlantWindowGivenAway lets a window leave the function, or go to a call that may keep it (TestAWindowEnds).
var PlantWindowGivenAway bool

// The planted faults. A window is followed along no edge, along no back edge, and through no π; what a call keeps, and what one answers, is the function's still (TestAWindowEnds).
var PlantWindowNotShared, PlantWindowBackEdge, PlantPiForgetsItsWindow, PlantWindowOwnerKept, PlantWindowOwnerNew bool

// PlantOwnerGraphUnbuilt takes every answer of a call for one another name may have, whatever the call was given (TestAWindowsOwnersAreAComponent).
var PlantOwnerGraphUnbuilt bool

// PlantElementApart forgets that what is read out of a table is a part of the object that owns the table (TestAHandleOfAWindowIsAValue, TestAnElementIsItsTablesOwners).
var PlantElementApart bool

// PlantElementUnowned takes an element of any table for anyone's (TestAnElementIsItsTablesOwners).
var PlantElementUnowned bool

// PlantOwnerInATable forgets that a call given a table built of an object is given the object (TestAnObjectsFactOutlivesACallThatCannotReachIt).
var PlantOwnerInATable bool

// PlantPureAnswerShared reads a pure call's answer as a part of what it is given even where the declaration says it is new (TestAPureCallsNewAnswerIsNoWindow).
var PlantPureAnswerShared bool

// PlantPureNewAnyones takes what a pure call says is new for one another name may have, and PlantGivenBackIsKept an argument a call gives back, `ensure x' ↦ _` (TestAPureCallsNewObjectIsItsCallers).
var PlantPureNewAnyones, PlantGivenBackIsKept bool

// PlantLeftInACellIsNew takes an object a host's call left in a cell for the function's own (TestAnObjectLeftInACellIsAnyones).
var PlantLeftInACellIsNew bool

// PlantGivenIsTheFunctions takes an object the host hands to a function for the function's own (TestWhatAHostHandsAFunctionIsNotItsOwn).
var PlantGivenIsTheFunctions bool

// PlantKeptTableOwn takes every table a call keeps for the function's to give (TestATableAnObjectKeepsIsWrittenThroughIt).
var PlantKeptTableOwn bool
