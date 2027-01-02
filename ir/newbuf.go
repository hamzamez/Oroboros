package ir

import (
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/emit"
)

// A BUFFER AS A STATEMENT (spec/eval.md §7): `new` is `build` without its region, so what a region said of its buffer, which
// calls write it and what comes after it, is read off the buffer's versions.

// bufRoots is a representative of each value's buffer: the versions of one buffer, through every store, join, loop and π, are
// one class; any other value is its own.
func bufRoots(f *Func) func(V) V {
	up := make([]V, f.NV())
	for i := range up {
		up[i] = V(i)
	}
	var root func(v V) V
	root = func(v V) V {
		for up[v] != v {
			up[v] = up[up[v]]
			v = up[v]
		}
		return v
	}
	table := func(v V) bool {
		t := f.Types[v]
		return strings.HasPrefix(t, "buffer") || strings.HasPrefix(t, "array") || strings.HasPrefix(t, "map")
	}
	join := func(a, b V) {
		if a >= 0 && b >= 0 && int(a) < len(up) && int(b) < len(up) && table(a) && table(b) {
			up[root(a)] = root(b)
		}
	}
	joins := func(a, b []V) {
		for i := range a {
			if i < len(b) {
				join(a[i], b[i])
			}
		}
	}
	f.Walk(func(r *Region) {
		for _, p := range r.Pis {
			join(p.V, p.Of)
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			switch s.Op {
			case OSet, OInsert, OFreeze, OThe:
				joins(s.Res, s.Args[:1])
			case OIf:
				for _, sub := range s.Sub {
					for _, e := range exitsOf(sub, TYield) {
						joins(s.Res, e)
					}
				}
			case OLoop:
				joins(s.Sub[0].Params, s.Args)
				for _, e := range exitsOf(s.Sub[0], TContinue) {
					joins(s.Sub[0].Params, e)
				}
				for _, e := range exitsOf(s.Sub[0], TBreak) {
					joins(s.Res, e)
				}
			case OCall:
				for _, a := range s.Args {
					if strings.HasPrefix(f.Types[a], "buffer") {
						for _, x := range s.Res {
							if strings.HasPrefix(f.Types[x], "buffer") {
								join(x, a)
							}
						}
					}
				}
			case OFn:
				if k := len(s.Args); k > 0 && len(s.Sub[0].Params) >= k {
					ps := s.Sub[0].Params
					for i, x := range s.Args {
						join(ps[len(ps)-k+i], x)
					}
				}
			}
		}
	})
	return root
}

// hostWritesTo is what hosts may have stored into the buffer b begins, wherever the function calls them: at any depth of the
// region tree, a branch's arms included, which are no statement's (p8-2026-11-15: a buffer written by a call in a `branch` arm
// was read as its zero fill, windows' repair writing through a kept `put` in every arm of its automaton).
func (a *intervals) hostWritesTo(b V) (iv, bool) {
	if a.roots == nil {
		a.roots = bufRoots(a.f)
		a.written = map[V]iv{}
		walk := a.f.Walk
		if PlantWritesNoBranch {
			walk = a.f.walkNoArms
		}
		walk(func(r *Region) {
			for i := range r.Stmts {
				s := &r.Stmts[i]
				if s.Op != OCall {
					continue
				}
				p, known := a.tg.Prims.Get(s.Name)
				if known && p.Pure {
					continue
				}
				for j, x := range s.Args {
					if x < 0 || int(x) >= len(a.f.Types) || !strings.HasPrefix(a.f.Types[x], "buffer") && !(known && writesIn(p, j)) || known && p.LendOf != "" && j >= p.LendArg && j < p.LendArg+p.Lends() {
						continue
					}
					// A FUNCTION OF THE PROGRAM WRITES THE TABLE IT IS LENT, AND NO TABLE IT IS GIVEN TO READ: taken for a host that may write it, one that compared a table of bytes with another
					// had put any integer in it, and was then declared of words while its caller held bytes.
					if known && p.Program && j < len(p.Args) && !strings.HasPrefix(p.Args[j], "buffer") && !PlantBodyWritesWhatItReads {
						continue
					}
					if known && emit.StoresNothingNew(p, j) && !PlantKeptElementsAreWritten { // what it puts there was there: a table sorted in place is of what it was
						continue
					}
					el := ivTop
					if known && j < len(p.Args) {
						if d := a.declared(p.Args[j]); d.hasEl {
							el = d.el
						}
					}
					w, ok := a.written[a.roots(x)]
					if !ok {
						w = ivBot
					}
					a.written[a.roots(x)] = joinIV(w, el)
				}
			}
		})
	}
	w, ok := a.written[a.roots(b)]
	return w, ok
}

// writesIn says that a call's function declares that it writes the table at argument j. ASKED OF THE DECLARATION and not of the value's type: while the sets of a body are sought, a table it is lent is typed as one that is read (hullsOf), and its
// writes were then no host's (filledparam-2027-01-02).
func writesIn(p emit.Prim, j int) bool {
	return j < len(p.Args) && strings.HasPrefix(p.Args[j], "buffer") && !PlantWriteOfABufferAlone
}

// PlantKeptElementsAreWritten takes a host that says it leaves a table's elements where others were for one that writes any of its type (TestAHostFillsWhatItIsLent).
var PlantKeptElementsAreWritten bool

// PlantWriteOfABufferAlone records a host's write in a table typed a buffer alone (TestAHostFillsWhatItIsLent).
var PlantWriteOfABufferAlone bool

// writerSaid names the host's function that may have written the least or the greatest of what table v holds, el: what the refusal is of, where no store of the program's put it there. "" where there is none.
func writerSaid(tg *emit.Target, f *Func, v V, el iv) (said string) {
	if PlantWriterUnsaid {
		return ""
	}
	a := &intervals{tg: tg, f: f}
	roots := bufRoots(f)
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			p, ok := tg.Prims.Get(s.Name)
			if said != "" || s.Op != OCall || !ok || !p.HostCall() || p.Pure {
				continue
			}
			for j, x := range s.Args {
				if x < 0 || roots(x) != roots(v) && !slices.Contains(s.Res, v) || !writesIn(p, j) || emit.StoresNothingNew(p, j) {
					continue
				}
				if d := a.declared(p.Args[j]); d.hasEl && !d.el.bot && (meetIV(d.el, el) == el || d.el.lo == el.lo && d.el.nlo == el.nlo || d.el.hi == el.hi && d.el.phi == el.phi) {
					said = ", which " + callText(s) + " may write in it"
				}
			}
		}
	})
	return said
}

// PlantWriterUnsaid names no function of the host's in the refusal of a table it wrote in (TestAHostFillsWhatItIsLent).
var PlantWriterUnsaid bool

// hostFilled adds to what the elements of v may be all that hosts store in it. A table has one storage for all its versions, and a host given a part of it, or all of it, makes no version: so wherever a table begins for this function, where it is made, where it is
// lent by a caller and where a call it was lent to hands it back, it is of what hosts write in it too. Asked where one is made alone, a parameter `b ∈ Array(0..9) inout` was 0..9 after a file had been read into it (filledparam-2027-01-02).
func (a *intervals) hostFilled(v V) {
	f := &a.fs[v]
	if PlantParameterUnfilled || !f.hasEl {
		return
	}
	if w, ok := a.hostWritesTo(v); ok {
		if el := joinIV(f.el, w); el != f.el {
			f.el, f.cols = el, columns{}
		}
	}
}

// PlantParameterUnfilled reads a table that a function is lent, or is handed back, as what its header says alone (TestAHostFillsWhatItIsLent).
var PlantParameterUnfilled bool

// PlantBodyWritesWhatItReads has a function of the program write every table it is given (TestAFunctionWritesNoTableItReads).
var PlantBodyWritesWhatItReads bool

// after is the statements that follow s in its region.
func after(f *Func, s *Stmt) []Stmt {
	var out []Stmt
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if &r.Stmts[i] == s || len(r.Stmts[i].Res) > 0 && len(s.Res) > 0 && r.Stmts[i].Res[0] == s.Res[0] {
				out = r.Stmts[i+1:]
			}
		}
	})
	return out
}

// PlantWritesNoBranch walks statements' regions only, a branch's arms unvisited: TestABranchArmsWriteIsSeen must then see a
// host's write in an arm read as the zero fill.
var PlantWritesNoBranch bool

// walkNoArms is Walk without a branch's arms, PlantWritesNoBranch's walk.
func (f *Func) walkNoArms(visit func(r *Region)) {
	var walk func(r *Region)
	walk = func(r *Region) {
		visit(r)
		for i := range r.Stmts {
			for _, s := range r.Stmts[i].Sub {
				walk(s)
			}
		}
	}
	walk(f.Body)
}
