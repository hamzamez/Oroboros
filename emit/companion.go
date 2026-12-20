package emit

import (
	"fmt"
	"sort"
	"strings"

	"github.com/hamzamez/Oroboros/core"
)

// COMPANIONS, `include`, AND WHY AN EDGE IS DERIVED RATHER THAN DECLARED
// (spec/theories.md §3.3, §6.1, §6.2).
//
// A TYPE'S COMPANION is the child module sharing its name: the operations on
// `go/io.Writer` are declared in module `go/io/Writer`. That is how a host type's
// methods are written, and it is the only way an INTERFACE gets any — which is
// the wall `encoding/hex` recorded: `Close` on an `io.WriteCloser` was
// unreachable, so the acceptance program's dump was missing exactly what `Close`
// would write (hex-2026-09-14 §6).
//
// `include` IS THEORY INCLUSION between companions. `io.WriteCloser` is DEFINED
// as `interface { Writer; Closer }`, so its companion includes theirs, and every
// declaration of the included companion becomes one of the includer's with its
// receiver retyped.
//
// AND THEN THE SUBTYPING IS A THEOREM, not a claim. `T ≤ I` iff
// `methods(I) ⊆ methods(T)` — the powerset lattice under reverse inclusion,
// Cardelli's record subtyping with method sets (interfaces.md §2) — and an
// inclusion is exactly that containment. So the edge is DERIVED from the
// declarations, where `(implements io-WriteCloser io-Writer)` had been written by
// hand beside them.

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

// expandCompanions resolves every `include` and derives the subtyping edges it
// entails. It runs once on the merged target, because an included companion may
// be declared in another file or another layer — the same reason `addCore` runs
// at the end (layers-2026-09-07).
func (tg *Target) expandCompanions() error {
	if len(tg.Includes) == 0 {
		return nil
	}
	mods := make([]string, 0, len(tg.Includes))
	for m := range tg.Includes {
		mods = append(mods, m)
	}
	sort.Strings(mods) // a total order: the emitter is a function of its input
	done := map[string]bool{}
	var expand func(mod string, path []string) error
	expand = func(mod string, path []string) error {
		if done[mod] {
			return nil
		}
		for _, p := range path {
			if p == mod {
				return fmt.Errorf("companion %s includes itself, through %s; the declarations of a "+
					"program admit a well-founded order (theories.md §1.3)", mod, strings.Join(path, " → "))
			}
		}
		ty, ok := typeOfCompanion(mod)
		if !ok || tg.Types[ty] == "" {
			return fmt.Errorf("`include …` in module %s, which is not a companion: it names no type %s "+
				"declared by its parent (theories.md §3.3)", mod, ty)
		}
		for _, inc := range tg.Includes[mod] {
			incTy, ok := typeOfCompanion(inc)
			if !ok || tg.Types[incTy] == "" {
				return fmt.Errorf("%s includes %s, which is not a companion: no type %s is declared",
					mod, inc, incTy)
			}
			if err := expand(inc, append(path, mod)); err != nil {
				return err
			}
			// THE DECLARATIONS, with the receiver retyped. A method of `Writer`
			// applies to a `WriteCloser` because a WriteCloser IS one, and the
			// host's own call syntax is the template either way.
			for _, name := range namesUnder(tg, inc) {
				local := name[len(inc)+1:]
				into := mod + "." + local
				if _, have := tg.Prims.Get(into); have {
					continue // the includer's own declaration wins: override, not glue
				}
				p := tg.Prims.At(name)
				p.Name = into
				p.Args = append([]string(nil), p.Args...)
				for i, a := range p.Args {
					if a == incTy {
						p.Args[i] = ty
					}
				}
				tg.SetPrim(into, p)
				tg.Names = append(tg.Names, into)
			}
			// AND THE EDGE, derived: methods(I) ⊆ methods(T) is what `T ≤ I` says.
			if tg.Implements == nil {
				tg.Implements = map[string][]string{}
			}
			if !contains(tg.Implements[ty], incTy) {
				tg.Implements[ty] = append(tg.Implements[ty], incTy)
			}
		}
		done[mod] = true
		return nil
	}
	for _, m := range mods {
		if err := expand(m, nil); err != nil {
			return err
		}
	}
	return nil
}

// namesUnder is every declaration of one module, in a total order.
func namesUnder(tg *Target, mod string) []string {
	var out []string
	for n := range tg.Prims.All() {
		// A fallible declaration's raw call is the host's method, under the name
		// it was declared with (retract.go).
		if d, ok := DeclaredName(n); ok {
			n = d
		}
		if strings.HasPrefix(n, mod+".") && !strings.Contains(n[len(mod)+1:], ".") {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return out
}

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
					return fmt.Errorf("`axiom %s ⊆ %s` is false: %s declares %s and %s does not "+
						"(theories.md §6.1). An edge is a view, and a view is checked",
						core.ShowSet(sub), core.ShowSet(iface), core.ShowSet(iface), core.ShowName(local), core.ShowSet(sub))
				}
				want, ok := tg.Prims.Get(m)
				if !ok {
					want = tg.Prims.At(RawName(m))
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
