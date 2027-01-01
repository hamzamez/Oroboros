package ir

import (
	"slices"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// WHAT DOING SOMETHING DOES beside giving its results (ADR 0269, effects-research §2): a footprint, what of the memory and the world is read, written and made, and
// the ways it may not come back. Of two in sequence, of two arms, of a loop's rounds it is the union, so one pass over a region is it, and it is one meaning that every
// reader puts its own condition to. What a declaration does not say is the top. Eleven walks each had a rule, and a host given a function that never ends was called where
// one looked and dropped where another did.

// Ways are the ways of not coming back.
type Ways uint8

const (
	Abandons Ways = 1 << iota // the program is stopped: `abandon`, a trap under -checked
	Endless                   // a loop not proven to end
)

// Effect is one.
type Effect struct {
	Calls   string // the first host's call that is not pure: it reads and writes the world and what it is given, and may not come back
	Reads   Places // φ (places.go): what of the memory and the world is read
	Writes  Places // and written, or lent to be
	Stores  bool   // a table or a map written, which the IR threads as a new version
	Makes   bool   // a table or a map made to be filled
	Partial bool   // a division, which has a value only where its obligation holds: done early it may stop the machine
	Loops   bool   // a loop, proven to end or not
	Claims  bool   // a claim owed
	Assumes bool   // a claim taken
	Out     Ways

	// Written is no effect: it is done by a statement of the host's, so a printer writes it at its place and never inside an expression. Declared pure and not read, it goes as any other.
	Written bool
}

// PlantStatementIsAnEffect takes a pure call written as a statement for one that does something (TestAPureStatementNotReadIsLeftOut).
var PlantStatementIsAnEffect bool

// Or is the union.
func (e Effect) Or(f Effect) Effect {
	if e.Calls == "" {
		e.Calls = f.Calls
	}
	e.Reads, e.Writes = e.Reads.Or(f.Reads), e.Writes.Or(f.Writes)
	e.Stores, e.Makes = e.Stores || f.Stores, e.Makes || f.Makes
	e.Loops, e.Claims, e.Assumes, e.Out = e.Loops || f.Loops, e.Claims || f.Claims, e.Assumes || f.Assumes, e.Out|f.Out
	e.Partial, e.Written = e.Partial || f.Partial, e.Written || f.Written
	return e
}

// Seen is whether anyone but the reader of its results can tell that it was done: it wrote the world or a cell, or did not come back. A table written is a new version of
// it, a result. What is not seen and not read may be left out (effects-research §3; with Endless, Benton, Kennedy, Beringer and Hofmann 2007 §8).
func (e Effect) Seen() bool { return len(e.Writes) > 0 || e.Out != 0 }

// Fixed is whether it is done where it stands, seen or not: a slot's load writes nothing, so unread it goes, and read it is of what the slot holds there.
func (e Effect) Fixed() bool { return e.Calls != "" || e.Seen() }

// Asks is whether a cell is read.
func (e Effect) Asks() bool { return e.Reads.has(inCell) }

// Effects are those of a function's statements and regions, each found once.
type Effects struct {
	tg  *emit.Target
	fns map[V]*Region // the λs, whose effect is their call's
	of  map[*Region]Effect
	tys []string // the values' sets, nil where only a part of a function was given and its objects are not asked of
}

// EffectsOf reads body, a function's or a part of one that holds the λs it gives to calls.
func EffectsOf(tg *emit.Target, body *Region) *Effects {
	x := &Effects{tg: tg, fns: map[V]*Region{}, of: map[*Region]Effect{}}
	(&Func{Body: body}).Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OFn && len(s.Res) > 0 && len(s.Sub) == 1 {
				x.fns[s.Res[0]] = s.Sub[0]
			}
		}
	})
	return x
}

func (x *Effects) cell(v V) Place { return Place{kind: inCell, v: v} }

// alone is what s itself reads and writes, its bodies apart: the one reading of a declaration's footprint, the states' too (statename.go).
func (x *Effects) alone(s *Stmt) (reads, writes Places) {
	switch s.Op {
	case OCall:
		q, ok := x.tg.Prims.Get(s.Name)
		return x.touches(s, q, ok)
	case OCellSet:
		return nil, Places{x.cell(s.Args[0])}
	case OCellRef, OCellFresh:
		return nil, Places{x.cell(s.Res[0])}
	case OCellGet:
		return Places{x.cell(s.Args[0])}, nil
	}
	return nil, nil
}

// touches is what a host's call reads and writes: declared pure, what it is given is read and nothing is written; else it reads and writes what it is given and the world, but for what it says it leaves, `ensure x' == x`. A slot's load and store are
// of their leaf alone. PlantStoreIsALoad.
func (x *Effects) touches(s *Stmt, q emit.Prim, known bool) (reads, writes Places) {
	if n, k, op, ok := slotLeafOf(s.Name); ok {
		at := Places{{kind: inSlot, slot: n, leaf: k}}
		switch {
		case op == "get" || op == "at" || op == "set" && PlantStoreIsALoad:
			return at, nil
		case op == "put": // the rest of the table stays as it was
			return at, at
		case op == "set":
			return nil, at
		}
		lock := Places{{kind: inSlot, slot: n, leaf: -1}} // what orders the steps, a place of its own
		return lock, lock
	}
	var rs, ws []Place
	pure := known && q.Pure
	for i, a := range s.Args {
		if x.tys == nil || int(a) >= len(x.tys) || a < 0 || !x.tg.Object(x.tys[a]) {
			continue
		}
		p := Place{kind: inObject, v: a}
		rs = append(rs, p)
		if !pure && !(i < len(q.Names) && q.Unwritten[q.Names[i]]) {
			ws = append(ws, p)
		}
	}
	if !pure {
		rs, ws = append(rs, World), append(ws, World)
	}
	// WHAT A CALL ANSWERS THROUGH A CELL IT WRITES THERE, pure or not (the book's finding 377): pure is of the declaration as a program sees it, whose answer the cell's content is, and here the cell is the caller's. A struct passed `_In_` is only read.
	for i, a := range s.Args {
		if i >= len(q.Args) || !core.IsCell(q.Args[i]) || PlantPureWritesNoCell {
			continue
		}
		rs = append(rs, x.cell(a))
		if !slices.Contains(q.InStructs, i) {
			ws = append(ws, x.cell(a))
		}
	}
	return placesOf(rs...), placesOf(ws...)
}

// PlantPureWritesNoCell takes a pure call for one that writes nothing: what it answers through a cell is lost with it (TestAPureCallWritesItsCells).
var PlantPureWritesNoCell bool

// Region is the effect of running r.
func (x *Effects) Region(r *Region) Effect {
	if r == nil {
		return Effect{}
	}
	if e, ok := x.of[r]; ok {
		return e
	}
	var e Effect
	for i := range r.Stmts {
		e = e.Or(x.Stmt(&r.Stmts[i]))
	}
	if r.T == TBranch {
		e = e.Or(x.Region(r.Then)).Or(x.Region(r.Else))
	} // an end that is not reached does nothing: what stands before it did not come back
	x.of[r] = e
	return e
}

// Stmt is the effect of doing s. Making a λ has none, and THE CALL IT IS GIVEN TO HAS ITS BODY'S, the latent effect (Lucassen and Gifford 1988). PlantLatentEffectUnread.
func (x *Effects) Stmt(s *Stmt) Effect {
	var e Effect
	if s.Mode == MTrap {
		e.Out |= Abandons
	}
	switch s.Op {
	case OFn:
		if s.Type == ProofRegion && len(s.Sub) == 1 && !PlantProofPruned { // no call is given it: what it claims is owed where it stands
			e.Claims = x.Region(s.Sub[0]).Claims
		}
		return e
	case OCall:
		q, ok := x.tg.Prims.Get(s.Name)
		if !ok || !q.Pure || PlantStatementIsAnEffect && q.Kind == "stmt" {
			e.Calls = s.Name
			if _, _, _, slot := slotLeafOf(s.Name); !slot || PlantLoadIsSeen { // a load and a store always come back
				e.Out |= Abandons | Endless
			}
		}
		e.Reads, e.Writes = x.alone(s)
		e.Written = ok && q.Kind == "stmt"
		for _, a := range s.Args {
			if b := x.fns[a]; b != nil && !PlantLatentEffectUnread {
				e = e.Or(x.Region(b))
			}
		}
	case OCellSet, OCellRef, OCellFresh, OCellGet:
		e.Reads, e.Writes = x.alone(s)
	case OSet, OInsert:
		e.Stores = true
	case ONew, ONewMap, OTabulate:
		e.Makes = true
	case ODiv, ORem, OMod:
		e.Partial = true
	case ORequire:
		e.Claims = true
	case OAssume:
		e.Assumes = true
	case OLoop:
		e.Loops = true
		if !s.Halts && !PlantEndlessUnread {
			e.Out |= Endless
		}
	}
	for _, sub := range s.Sub {
		e = e.Or(x.Region(sub))
	}
	return e
}

// PlantLatentEffectUnread takes a call given a λ for doing no more than the host does (TestALatentEffectKeepsTheCall, TestACallOfWhatNeverEndsStays).
// PlantEndlessUnread takes every loop to end (TestACallOfWhatNeverEndsStays).
var PlantLatentEffectUnread, PlantEndlessUnread bool

// PlantStoreIsALoad takes a slot's store for a load: calls that write one place are apart (TestTheOrderOfOverlappingCallsIsSaid).
//
// PlantLoadIsSeen takes a slot's load for a call that may not come back, which stays unread (the same).
var PlantStoreIsALoad, PlantLoadIsSeen bool
