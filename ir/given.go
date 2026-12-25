package ir

import (
	"fmt"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// WHAT A FUNCTION SAYS OF MEMORY IS DECIDED AT ITS BODY (ADR 0261 item 4).
//
// `ensure r ↦ _`: the memory of the answer is new, and no other name has it. `ensure x' ↦ _`: x is given back, and no part of it is kept, by the answer or by the host. Of a host's function they are believed, read off its declaration; of a program's they are
// questions of the connection graph (window.go), which is what the values of a function may share, closed over the statements. What the graph does not know it over-approximates, so a claim is refused that may be true and none is taken that may be false.
//
//	r ↦ _   what may share r's memory, back to where it was made, is made here: by the program, or by a call that says it gives it. No parameter is among it, no
//	        window, no answer of a call that does not say; and no host's call that may keep it was given it.
//	x' ↦ _  what may share x's memory, on from the head, is no part of the answer, and no host's call that may keep it was given it.

// MemoryClaim is which of the two a claim is, or neither.
type MemoryClaim uint8

const (
	GivesNew MemoryClaim = 1 + iota
	GivesBack
)

// decideMemory refuses f where what it says of memory does not follow from its body.
func decideMemory(tg *emit.Target, f *Func) error {
	var claims []*Stmt
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == ORequire && s.Claim != nil && s.Claim.Memory != 0 {
				claims = append(claims, s)
			}
		}
	})
	if len(claims) == 0 || PlantMemoryBelieved {
		return nil
	}
	w := newWinCtx(tg, f)
	w.scan(f.Body)
	on := map[V][]V{} // a value to those that may share its memory
	for _, by := range []map[V][]V{w.flow, w.same, w.asks, w.draws, w.into} {
		for a, bs := range by {
			for _, b := range bs {
				if w.mem(a) && w.mem(b) {
					on[a] = append(on[a], b)
				}
			}
		}
	}
	back := map[V][]V{}
	for a, bs := range on {
		for _, b := range bs {
			back[b] = append(back[b], a)
		}
	}
	param := map[V]bool{}
	for _, p := range f.Params {
		param[p] = true
	}
	for _, s := range claims {
		n := s.Claim.Subjects
		of, others := s.Args[:n], map[V]bool{}
		for _, a := range s.Args[n:] {
			if w.mem(a) {
				others[a] = true
			}
		}
		by := back
		if s.Claim.Memory == GivesBack {
			by = on
		}
		if s.Claim.Memory == GivesNew { // two share memory where what they are made of does
			for more := true; more; {
				more = false
				for v := range others {
					for _, u := range back[v] {
						if !others[u] {
							others[u], more = true, true
						}
					}
				}
			}
		}
		names := map[V]bool{}
		var todo []V
		for _, v := range of {
			if w.mem(v) {
				names[v] = true
				todo = append(todo, v)
			}
		}
		why := ""
		for len(todo) > 0 && why == "" {
			v := todo[0]
			todo = todo[1:]
			switch {
			case s.Claim.Memory == GivesBack && others[v]:
				why = "its answer may be a part of it"
			case s.Claim.Memory == GivesNew && param[v]:
				why = "it may be a part of what the function is given"
			case s.Claim.Memory == GivesNew && others[v]:
				why = "it may be a part of another of its results, or of what it is given"
			case s.Claim.Memory == GivesNew:
				why = w.notGiven(v)
			}
			for _, u := range by[v] {
				if !names[u] {
					names[u] = true
					todo = append(todo, u)
				}
			}
		}
		if why == "" {
			why = w.keptBy(names)
		}
		if s.Claim.Memory == GivesNew {
			if f.saidNew == nil {
				f.saidNew = map[V]bool{}
			}
			for v := range names {
				f.saidNew[v] = true
			}
		}
		if why != "" {
			return fmt.Errorf("%s: the body does not establish its `ensure`, %s: %s (ADR 0261)", f.at(s), s.Claim.What, why)
		}
		s.Claim.End.done()
	}
	return nil
}

// notGiven is why the memory of v may have another name where it is made, "" where it is made here.
func (w *winCtx) notGiven(v V) string {
	s := w.madeBy(v)
	if s != nil && s.Op == OGlobal {
		return "it may be a table of constants, which is one for every call"
	}
	if s == nil || s.Op != OCall {
		return ""
	}
	p, ok := w.tg.Prims.Get(s.Name)
	if ok && !p.HostCall() {
		return ""
	}
	for j, x := range s.Res {
		if x != v || ok && p.Gives(j) {
			continue
		}
		if ok && w.tg.Window(p, j) {
			return fmt.Sprintf("it may be a part of what %s answers, a window into the host's memory. Answer a copy", w.text(s))
		}
		return fmt.Sprintf("it may be what %s answers, whose declaration does not say it gives it, `ensure r ↦ _`", w.text(s))
	}
	return ""
}

// keptBy is the host's call that may keep one of the names, where no name of it is what the call answers: a value made of another is one with it.
func (w *winCtx) keptBy(names map[V]bool) (why string) {
	w.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OCall || why != "" {
				continue
			}
			p, ok := w.tg.Prims.Get(s.Name)
			if ok && !p.HostCall() || emit.IsNiche(s.Name) && !PlantNicheKeeps {
				continue // a niche's test compares an address and keeps nothing
			}
			one := false
			for _, v := range s.Res {
				one = one || names[v]
			}
			if one {
				continue
			}
			for k, a := range s.Args {
				if names[a] && !(ok && !p.Lent(k).Keeps) {
					why = fmt.Sprintf("%s is given it and may keep a part of it, its declaration not saying `ensure %s' ↦ _`", w.text(s), core.Spell(paramName(p, k)))
				}
			}
		}
	})
	return why
}

func paramName(p emit.Prim, k int) string {
	if k < len(p.Names) && p.Names[k] != "" {
		return p.Names[k]
	}
	return "x"
}

// PlantNicheKeeps reads the test for a host's none as a call that may keep what it tests, as before (TestALockIsGivenUpOnce).
var PlantNicheKeeps bool

// PlantMemoryBelieved takes what a function says of memory without asking its body (TestAFunctionSaysWhatItGives).
var PlantMemoryBelieved bool

// madeBy is the statement that makes v, nil where none does.
func (w *winCtx) madeBy(v V) *Stmt {
	if d, ok := w.c.def[v]; ok {
		return stmtAt(d)
	}
	return nil
}
