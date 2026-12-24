package emit

import (
	"fmt"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// COMPANIONS, AND WHAT AN AXIOM GIVES ONE
// (spec/theories.md §3.3, §6.1, §6.2).
//
// A TYPE'S COMPANION is the child module sharing its name: the operations on
// `go/io.Writer` are declared in module `go/io/Writer`. That is how a host type's
// methods are written, and it is the only way an INTERFACE gets any — which is
// the wall `encoding/hex` recorded: `Close` on an `io.WriteCloser` was
// unreachable, so the acceptance program's dump was missing exactly what `Close`
// would write (hex-2026-09-14 §6).
//
// `axiom T ⊆ I` GIVES T's COMPANION I's NAMES (ADR 0268 item 4). Each element of
// `io.WriteCloser` is a `Writer` and a `Closer`, so what may be asked of either
// may be asked of it: every declaration of I's companion is one of T's with its
// receiver retyped, the inclusion's Reynolds coercion. That the axiom is true is
// the host's to say, and is checked against it: `T ≤ I` iff `methods(I) ⊆
// methods(T)` (interfaces.md §2; gauntlet/stdlib).

// companionOf is the module that holds a type's operations: `go/io.Writer` has
// companion `go/io/Writer`. The last `.` separates a module path from a member,
// so the companion is that member as a child module.
func companionOf(ty string) (string, bool) {
	i := strings.LastIndex(ty, ".")
	if i <= 0 || i == len(ty)-1 {
		return "", false
	}
	return ty[:i] + "/" + ty[i+1:], true
}

// typeOfCompanion inverts it: `go/io/Writer` is the companion of `go/io.Writer`.
func typeOfCompanion(mod string) (string, bool) {
	i := strings.LastIndex(mod, "/")
	if i <= 0 || i == len(mod)-1 {
		return "", false
	}
	return mod[:i] + "." + mod[i+1:], true
}

// expandCompanions gives each companion the names its axioms entail. It runs once
// on the merged target, because the other set's companion may
// be declared in another file or another layer — the same reason `addCore` runs
// at the end (layers-2026-09-07).
func (tg *Target) expandCompanions() error {
	if len(tg.Implements) == 0 || PlantAxiomGivesNoNames {
		return nil
	}
	subs := make([]string, 0, len(tg.Implements))
	for s := range tg.Implements {
		subs = append(subs, s)
	}
	sort.Strings(subs) // a total order: the emitter is a function of its input
	// each module's names, walked once and kept as names are added: a companion is whole before one below it reads it
	under := namesByModule(tg)
	const open, done = 1, 2
	state := map[string]int{}
	var expand func(ty string)
	expand = func(ty string) {
		mod, ok := companionOf(ty)
		if !ok || tg.cut[mod] || state[ty] != 0 { // two sets each in the other are one set, and each gives the other what it has when it is read
			return
		}
		state[ty] = open
		ups := append([]string(nil), tg.Implements[ty]...)
		sort.Strings(ups)
		for _, up := range ups {
			expand(up)
		}
		for _, up := range ups {
			inc, ok := companionOf(up)
			if !ok || up == ty {
				continue
			}
			sort.Strings(under[inc])
			for _, name := range under[inc] {
				into := mod + "." + name[len(inc)+1:]
				if _, have := tg.Prims.Get(into); have {
					continue // its own declaration wins, and of two above it either is true of it
				}
				p := tg.Prims.At(name)
				if !ofReceiver(p, up) {
					continue
				}
				p.Name = into
				p.Args = append([]string(nil), p.Args...)
				for i, a := range p.Args {
					if a == up && (i == 0 || PlantEveryArgumentRetyped) { // the receiver alone: what else is given is any member of up
						p.Args[i] = ty
					}
				}
				tg.SetPrim(into, p)
				tg.Names = append(tg.Names, into)
				under[mod] = append(under[mod], into)
			}
		}
		state[ty] = done
	}
	for _, s := range subs {
		expand(s)
	}
	return nil
}

// ofReceiver says p is asked of a member of ty, its first argument one: a name of ty's companion that is given none, the constructor
// `Event.new`, is about ty and not about what is below it. PlantConstructorInherited.
func ofReceiver(p Prim, ty string) bool {
	return PlantConstructorInherited || len(p.Args) > 0 && (p.Args[0] == ty || core.CellElem(p.Args[0]) == ty)
}

// PlantEveryArgumentRetyped asks a method's other arguments of the subset too, as before: `AudioNode.connect(g, m)` of a gain and a merger refused
// (TestAConstructorIsNotInherited).
var PlantEveryArgumentRetyped bool

// PlantConstructorInherited gives a companion every name of the ones above it, as before (TestAConstructorIsNotInherited).
var PlantConstructorInherited bool

// PlantAxiomGivesNoNames leaves a companion with its own names alone (TestAnAxiomGivesACompanionsNames).
var PlantAxiomGivesNoNames bool

// namesByModule is namesUnder of every module, in one pass over the target's names: a check that asks an interface's for each edge scanned
// every name for each, a fifth of a small Go compile's load (timing-2026-12-12). Read while no name is added.
func namesByModule(tg *Target) map[string][]string {
	by := map[string][]string{}
	for n := range tg.Prims.All() {
		if d, ok := DeclaredName(n); ok {
			n = d
		}
		if i := strings.LastIndexByte(n, '.'); i >= 0 {
			by[n[:i]] = append(by[n[:i]], n)
		}
	}
	for _, ns := range by {
		sort.Strings(ns)
	}
	return by
}

// checkViews is §6.1: an `implements` edge is a VIEW from the interface's
// companion to the subject's, and a view is CHECKED rather than believed. For
// every term `m` the interface's companion declares, the subject's companion must
// declare `m` at a type at least as specific.
//
// An interface with no companion checks nothing, and that is not a gap: a
// generated survey declares thousands of edges and no interface methods, so there
// is nothing to compare. What the check refuses is a claim made where the
// declarations are present to contradict it.
func (tg *Target) checkViews() error {
	under := namesByModule(tg)
	var subs []string
	for s := range tg.Implements {
		subs = append(subs, s)
	}
	sort.Strings(subs)
	for _, sub := range subs {
		subComp, ok := companionOf(sub)
		if !ok {
			continue
		}
		for _, iface := range tg.Implements[sub] {
			ifComp, ok := companionOf(iface)
			if !ok {
				continue
			}
			for _, m := range under[ifComp] {
				local := m[len(ifComp)+1:]
				if strings.Contains(local, "#") {
					continue // a call over a segment is derived from a method, and is none (segment.go)
				}
				got, have := tg.Prims.Get(subComp + "." + local)
				// A VIEW IS A FACT ABOUT THE HOST'S METHOD SETS, and a method
				// declared fallible is the host's method under its raw name: the
				// retraction changed what a program sees, not the host's method
				// (emit/retract.go).
				if !have {
					got, have = tg.Prims.Get(RawName(subComp + "." + local))
				}
				if !have {
					continue // PlantAxiomGivesNoNames alone leaves one out
				}
				want, ok := tg.Prims.Get(m)
				if !ok {
					want = tg.Prims.At(RawName(m))
				}
				if !ofReceiver(want, iface) {
					continue
				}
				if len(got.Args) > len(want.Args) { // it takes every call the interface's does where what it has more may be left out (ADR 0280)
					n := core.ShorterName(subComp+"."+local, len(want.Args))
					if q, ok := tg.Prims.Get(n); ok {
						got = q
					} else if q, ok := tg.Prims.Get(RawName(n)); ok {
						got = q
					}
				}
				if err := tg.viewAgrees(sub, iface, local, want, got); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// sameSlice reports a buffer and a table of one element: the same host slice,
// declared once as written and once as read. Which is which is a claim about
// what the host does to it (host-buffers.md) that a hand file makes and a
// generated one cannot (ADR 0023), so a generated method taking an array meets
// a hand interface's buffer: the hand-declaration checker accepts the same
// difference (gotarget-2026-09-30 §11).
func sameSlice(a, b string) bool {
	ca, ea, oka := tableParts(a)
	cb, eb, okb := tableParts(b)
	return oka && okb && ca != cb && ea == eb
}

// viewAgrees compares one method of the interface with the subject's, ignoring
// the receiver, which is the one argument the two are REQUIRED to differ in.
func (tg *Target) viewAgrees(sub, iface, local string, want, got Prim) error {
	if len(want.Args) != len(got.Args) {
		return fmt.Errorf("`axiom %s ⊆ %s`: %s takes %d argument(s) on %s and %d on %s",
			core.ShowSet(sub), core.ShowSet(iface), core.ShowName(local), len(want.Args), core.ShowSet(iface), len(got.Args), core.ShowSet(sub))
	}
	for i := range want.Args {
		if i == 0 {
			continue // the receiver
		}
		if !compatible(tg, want.Args[i], got.Args[i]) && !tg.SameHostType(want.Args[i], got.Args[i]) &&
			!sameSlice(want.Args[i], got.Args[i]) {
			return fmt.Errorf("`axiom %s ⊆ %s`: %s's argument %d is %s on %s and %s on %s",
				core.ShowSet(sub), core.ShowSet(iface), core.ShowName(local), i+1, core.ShowSet(want.Args[i]), core.ShowSet(iface), core.ShowSet(got.Args[i]), core.ShowSet(sub))
		}
	}
	// THE RECEIVER HANDED BACK is the state's next value, of the receiver's sort on each side: a view substitutes that sort,
	// iface ↦ sub, so a result that is each side's receiver agrees, as the receiver argument does (`Reset` returning Hash on Hash
	// and SHA3 on SHA3)
	threaded := len(want.Args) > 0 && len(got.Args) > 0 && want.Result == want.Args[0] && got.Result == got.Args[0]
	if !threaded && !compatible(tg, want.Result, got.Result) && !tg.SameHostType(want.Result, got.Result) {
		return fmt.Errorf("`axiom %s ⊆ %s`: %s returns %s on %s and %s on %s",
			core.ShowSet(sub), core.ShowSet(iface), core.ShowName(local), core.ShowSet(want.Result), core.ShowSet(iface), core.ShowSet(got.Result), core.ShowSet(sub))
	}
	// AND SEVERAL RESULTS, which were never compared: a fallible method's raw
	// call has two or more, and a view compares the host's methods. A
	// write-borrow, B ⊸ B ⊗ R, hands its buffer back as a leading result the
	// host's method does not have (host-buffers.md), so the host's results are
	// compared: R on both sides.
	wr, gr := hostResults(want), hostResults(got)
	if len(wr) != len(gr) {
		return fmt.Errorf("`axiom %s ⊆ %s`: %s returns %d results on %s and %d on %s",
			core.ShowSet(sub), core.ShowSet(iface), core.ShowName(local), len(wr), core.ShowSet(iface), len(gr), core.ShowSet(sub))
	}
	for i := range wr {
		if !compatible(tg, wr[i], gr[i]) && !tg.SameHostType(wr[i], gr[i]) && !sameSlice(wr[i], gr[i]) {
			return fmt.Errorf("`axiom %s ⊆ %s`: %s's result %d is %s on %s and %s on %s",
				core.ShowSet(sub), core.ShowSet(iface), core.ShowName(local), i+1, core.ShowSet(wr[i]), core.ShowSet(iface), core.ShowSet(gr[i]), core.ShowSet(sub))
		}
	}
	return nil
}

// hostResults are a declaration's results as its host method has them: a
// write-borrow's leading buffer, which is the borrowed argument handed back,
// is not one of them.
func hostResults(p Prim) []string {
	rs := p.Results
	if len(rs) == 0 {
		return nil
	}
	if strings.HasPrefix(rs[0], "buffer ") {
		rs = rs[1:]
	}
	return rs
}
