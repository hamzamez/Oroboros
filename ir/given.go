package ir

import (
	"fmt"
	"slices"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// WHAT A FUNCTION SAYS OF MEMORY IS DECIDED AT ITS BODY (ADR 0261 item 4).
//
// `ensure r ↦ _`: the memory of the answer is new, and no other name has it. `ensure x' ↦ _`: x is given back, and no part of it is kept, by the answer or by the host. Of a host's function they are believed, read off its declaration; of a program's they are
// questions of the connection graph (goes.go), which is what the values of a function may share, closed over the statements. What the graph does not know it over-approximates, so a claim is refused that may be true and none is taken that may be false.
//
//	r ↦ _   what may share r's memory, back to where it was made, is made here: by the program, or by a call that says it gives it. No parameter is among it, no
//	        window, no answer of a call that does not say; and no host's call that may keep it was given it.
//	x' ↦ _  what may share x's memory, on from the head, is no part of the answer, and no host's call that may keep it was given it.

// MemoryClaim is which of the two a claim is, or neither.
type MemoryClaim uint8

const (
	GivesNew MemoryClaim = 1 + iota
	GivesBack
	// GivenIt is no claim but what a body is told of a parameter: it is given up here, `where p ↦ _`, or where another parameter says it is there, `where (t = 1 ⇒ p ↦ _)` (bodygives.go)
	GivenIt
)

// decideMemory refuses f where what it says of memory does not follow from its body.
func decideMemory(tg *emit.Target, f *Func) error {
	var claims []*Stmt
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == ORequire && s.Claim != nil && s.Claim.Memory != 0 && s.Claim.Memory != GivenIt {
				claims = append(claims, s)
			}
		}
	})
	if len(claims) == 0 || PlantMemoryBelieved {
		return nil
	}
	w := whereItGoes(tg, f)
	on := w.shared()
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
		n, m := s.Claim.Subjects, len(s.Args)-s.Claim.Held
		of, others := s.Args[:n], map[V]bool{}
		for _, a := range s.Args[n:m] {
			if w.mem(a) {
				others[a] = true
			}
		}
		if s.Claim.Held > 0 { // `ensure k ↦ x` of a record is of what in it is given up, the device it carries being its caller's (ADR 0292)
			of = slices.DeleteFunc(slices.Clone(of), func(v V) bool { return len(tg.TakenBy(f.Types[v])) == 0 })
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
		why, holds := "", (*HoldsUnsaid)(nil)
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
				if why = w.notGiven(v); why == "" {
					if holds = w.holdsMore(v, w.sharing(on, back, s.Args[m:])); holds != nil {
						why = holds.why
					}
				}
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
		if holds != nil {
			return fmt.Errorf("%s: the body does not establish its `ensure`, %s: %w (ADR 0261)", f.at(s), s.Claim.What, holds)
		}
		if why != "" {
			return fmt.Errorf("%s: the body does not establish its `ensure`, %s: %s (ADR 0261)", f.at(s), s.Claim.What, why)
		}
		s.Claim.End.done()
	}
	return nil
}

// shared takes a value to those that may have its memory, or a part of it, after it.
func (w *goesTo) shared() map[V][]V {
	on := map[V][]V{}
	for _, by := range []map[V][]V{w.flow, w.same, w.asks} {
		for a, bs := range by {
			for _, b := range bs {
				if w.mem(a) && w.mem(b) {
					on[a] = append(on[a], b)
				}
			}
		}
	}
	return on
}

// sharing are the values that may be a name of one of vs, or share its memory.
func (w *goesTo) sharing(on, back map[V][]V, vs []V) map[V]bool {
	out := map[V]bool{}
	todo := slices.Clone(vs)
	for _, v := range vs {
		out[v] = true
	}
	for len(todo) > 0 {
		v := todo[0]
		todo = todo[1:]
		for _, u := range slices.Concat(on[v], back[v]) {
			if !out[u] {
				out[u] = true
				todo = append(todo, u)
			}
		}
	}
	return out
}

// holdsMore is what the answer v of a call holds that is none of said, "" where that is nothing: a claim that k is new says too what it holds (ADR 0292).
func (w *goesTo) holdsMore(v V, said map[V]bool) *HoldsUnsaid {
	s := w.def[v]
	if s == nil || s.Op != OCall || PlantHoldingUnsaid {
		return nil
	}
	p, _ := w.tg.Prims.Get(s.Name)
	for i, k := range p.Holding {
		if (k < 0 || s.Res[k] == v) && !said[s.Args[i]] {
			if d := w.def[s.Args[i]]; d != nil && d.Op == OGlobal { // a table of constants is written by no one, and never given back
				continue
			}
			return &HoldsUnsaid{Of: slices.Index(w.f.Params, s.Args[i]), why: fmt.Sprintf("%s gives it holding a table, `ensure k ↦ %s`, and the header does not say that it holds one: name the parameter on the right of `↦`", callText(s), core.Spell(paramName(p, i)))}
		}
	}
	return nil
}

// PlantStatementAnswers takes what a host's statement was given for its answer, as before, so that it kept nothing (TestABodyKeepsWhatItsHostDoes).
var PlantStatementAnswers bool

// PlantPureKeeps has a pure call that answers a number keep what it read, as before (TestWhatAPureCallReadIsGivenBack).
var PlantPureKeeps bool

// PlantHoldingUnsaid lets a function answer what holds a table without saying so (TestATableIsHeldUntilItsHolderEnds).
var PlantHoldingUnsaid bool

// notGiven is why the memory of v may have another name where it is made, "" where it is made here.
func (w *goesTo) notGiven(v V) string {
	s := w.def[v]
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
			return fmt.Sprintf("it may be a part of what %s answers, a window into the host's memory. Answer a copy", callText(s))
		}
		return fmt.Sprintf("it may be what %s answers, whose declaration does not say it gives it, `ensure r ↦ _`", callText(s))
	}
	return ""
}

// keptBy is what keeps one of the names once the function is over: a function the host keeps, which has it; a table of the caller's, which it is put in; a message; or a call that may keep it, where no name of it is what the call answers:
// a value made of another is one with it.
func (w *goesTo) keptBy(names map[V]bool) (why string) {
	kept, callers := KeptFns(w.tg, w.f), w.callers()
	w.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if why != "" {
				return
			}
			if !PlantOnlyHostsKeep {
				switch {
				case s.Op == OFn && kept[s.Res[0]]:
					free(s.Sub[0], func(v V) {
						if names[v] {
							why = "a function the host keeps has it, and is run when this one is over"
						}
					})
				case (s.Op == OSet || s.Op == OInsert) && callers(s.Args[0]) && slices.ContainsFunc(s.Args[1:], func(v V) bool { return names[v] }):
					why = "it is put in a table the caller has. Put a copy"
				}
			}
			if s.Op != OCall {
				continue
			}
			p, ok := w.tg.Prims.Get(s.Name)
			ours := ok && (p.Program || p.Kind == emit.ProcessKind) && !PlantOnlyHostsKeep
			if ok && !p.HostCall() && !ours || isNull(s.Name) && !PlantNicheKeeps {
				continue // a niche's test compares an address and keeps nothing
			}
			if slices.ContainsFunc(s.Res, func(v V) bool { return names[v] }) && (p.Kind != "stmt" || PlantStatementAnswers) {
				continue // and a statement answers nothing: its result is what it was given, by the name it has after
			}
			for k, a := range s.Args {
				switch {
				case !names[a] || p.Left(k) != emit.LeftAnyone && !(PlantPureKeeps && p.Left(k) == emit.LeftAnswer && !holdsArg(p, k)): // what gives it up has it on a path of its own, W19's to ask; and what a pure call answers of it would be a name of it
				case ok && p.Kind == emit.ProcessKind:
					why = "it is given to a process, which has it when this function is over"
				case ours:
					why = fmt.Sprintf("%s keeps it", callText(s))
				default:
					why = fmt.Sprintf("%s is given it and may keep a part of it, its declaration not saying `ensure %s' ↦ _`", callText(s), core.Spell(paramName(p, k)))
				}
			}
		}
	})
	return why
}

// callers says which tables under change are the caller's: a parameter, after any of its changes, by any path.
func (w *goesTo) callers() func(V) bool {
	from := map[V][]V{}
	for a, bs := range w.same {
		for _, b := range bs {
			from[b] = append(from[b], a)
		}
	}
	for _, s := range w.def {
		if s.Op == OSet || s.Op == OInsert {
			from[s.Res[0]] = append(from[s.Res[0]], s.Args[0])
		}
	}
	var is func(v V, on map[V]bool) bool
	is = func(v V, on map[V]bool) bool {
		if slices.Contains(w.f.Params, v) {
			return true
		}
		if on[v] {
			return false
		}
		on[v] = true
		return slices.ContainsFunc(from[v], func(a V) bool { return is(a, on) })
	}
	return func(v V) bool { return is(v, map[V]bool{}) }
}

// PlantOnlyHostsKeep asks who keeps a value of the host's calls alone, as before (TestAFunctionSaysWhatItGives).
var PlantOnlyHostsKeep bool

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
