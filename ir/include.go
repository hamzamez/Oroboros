package ir

import (
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// AN INTEGER GIVEN WHERE A FLOAT IS ASKED IS THAT NUMBER. The numbers are one sort and F64 a set of them (ADR 0188), so an integer of it is an element of it, and `fn f(n ∈ 0..9) (F64) { n }` is true as it is
// written; what differs is the representation, a word and a double. So the inclusion ι : ℤ ∩ F64 ↪ F64 stands at every flow of an integer into what is held as a double: what a function answers, what an `if` or a
// loop chooses, a table's entry and what is stored in one. What a host's function is given has it since the staging (eval's asDouble). It is written as a rounding that is one of an element alone, RoundIncluded, and is
// owed there: |n| ≤ 2⁵³ (doubles.go). A constant is a literal of its place's kind and needs none.
//
// Each such flow was refused by the verifier (W5) or by the header's sorts, so no program that was accepted has one, and nothing it prints changes.

// RoundIncluded is the mode of a rounding no program wrote: of a number of the set alone, which it leaves as it is.
const RoundIncluded = "included"

// includeIntegers writes the inclusions f owes, and says whether there is one: f is then typed again.
func includeIntegers(tg *emit.Target, f *Func, decl map[V]string, declared []string) bool {
	if PlantIntegerNotIncluded {
		return false
	}
	asks := func(ty string) bool { return core.IsF64Set(ty) || tg.IsHostDouble(ty) && tg.OwedAt(ty) == "" }
	if !slices.ContainsFunc(declared, asks) && !slices.ContainsFunc(f.Types, func(ty string) bool { return core.IsF64Set(ty) || strings.HasSuffix(ty, " "+core.F64Name) }) {
		called := false
		f.Walk(func(r *Region) {
			for i := range r.Stmts {
				if s := &r.Stmts[i]; s.Op == OCall && !called {
					called = slices.ContainsFunc(tg.Prims.At(s.Name).Args, asks)
				}
			}
		})
		if !called {
			return false
		}
	}
	_, dbl := numSorts(tg, f, decl)
	def := map[V]*Stmt{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				def[v] = &r.Stmts[i]
			}
		}
	})
	// A TABLE GIVEN WHERE ANYTHING MAY STAND IN IT, what fmt.Println is given, is of no set, and each entry is what it was: beside a double an integer was printed as one, 5.430005e+12 (included-2026-12-29).
	ofAnything := map[V]bool{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OCall && !PlantAnythingIsADouble {
				for j, ty := range tg.Prims.At(s.Name).Args {
					if j < len(s.Args) && tg.IsEmptyInterface(core.ArrayElem(ty)) {
						ofAnything[s.Args[j]] = true
					}
				}
			}
		}
	})
	integer := func(v V) bool {
		s := def[v]
		ty := f.Types[v]
		_, _, ranged := core.IntRangeBig(ty)
		return (ty == "int" || ty == core.BigType || ranged) && !dbl[v] && (s == nil || s.Op != OConst)
	}
	changed := false
	include := func(args []V, j int, at *[]Stmt, line int32, said string) {
		if !integer(args[j]) {
			return
		}
		if s := def[args[j]]; line == 0 && s != nil {
			line = s.Line
		}
		v := f.fresh(core.F64Name)
		*at = append(*at, Stmt{Op: ORound, Type: core.F64Name, Name: RoundIncluded, Args: []V{args[j]}, Res: []V{v}, Line: line, Src: included(core.Name(said))})
		args[j], changed = v, true
	}
	const chosen, answered, entry = "what is chosen here", "what it answers", "an entry of the table"
	var exits func(r *Region, k Term, to func(j int) bool, line int32, said string)
	exits = func(r *Region, k Term, to func(j int) bool, line int32, said string) {
		if r.T == k {
			for j := range r.Args {
				if to(j) {
					include(r.Args, j, &r.Stmts, line, said)
				}
			}
		}
		if r.T == TBranch {
			exits(r.Then, k, to, line, said)
			exits(r.Else, k, to, line, said)
		}
	}
	into := func(vs []V) func(j int) bool { return func(j int) bool { return j < len(vs) && dbl[vs[j]] } }
	f.Walk(func(r *Region) {
		old := r.Stmts
		r.Stmts = nil
		for i := range old {
			s := &old[i]
			switch s.Op {
			case OIf:
				for _, sub := range s.Sub {
					exits(sub, TYield, into(s.Res), s.Line, chosen)
				}
			case OLoop:
				for j := range s.Args {
					if into(s.Sub[0].Params)(j) {
						include(s.Args, j, &r.Stmts, s.Line, chosen)
					}
				}
				exits(s.Sub[0], TContinue, into(s.Sub[0].Params), s.Line, chosen)
				exits(s.Sub[0], TBreak, into(s.Res), s.Line, chosen)
			case OArray:
				for j := range s.Args {
					if dbl[s.Res[0]] && !ofAnything[s.Res[0]] {
						include(s.Args, j, &r.Stmts, s.Line, entry)
					}
				}
			case OCall: // of a loop's integer: the staging, which does not know its kind before the loop is typed, left it as it is (eval's asDouble)
				if ts := tg.Prims.At(s.Name).Args; !PlantCallsIntegerLeft {
					for j := range s.Args {
						if j < len(ts) && asks(ts[j]) {
							include(s.Args, j, &r.Stmts, s.Line, "what "+core.ShowName(s.Name)+" is given")
						}
					}
				}
			case OSet:
				if dbl[s.Args[0]] {
					include(s.Args, 2, &r.Stmts, s.Line, entry)
				}
			}
			r.Stmts = append(r.Stmts, *s)
		}
	})
	exits(f.Body, TYield, func(j int) bool { return j < len(declared) && asks(declared[j]) }, 0, answered)
	return changed
}

// included is the text of an inclusion's rounding, for a message.
func included(of *core.Term) *core.Term {
	return core.App(core.Name(core.RoundName), core.Str(core.F64Name), of, core.Str(core.RoundNearest))
}

// PlantIntegerNotIncluded leaves an integer that is answered, chosen or stored as a double to the verifier, as before (TestAnIntegerIsADoubleWhereOneIsAsked).
var PlantIntegerNotIncluded bool

// PlantAnythingIsADouble includes an integer among anything beside a double (TestAnIntegerAmongAnythingIsOne).
var PlantAnythingIsADouble bool

// PlantCallsIntegerLeft includes no integer that a host's function is given, as before (TestAChosenIntegerIsOneBesideADouble).
var PlantCallsIntegerLeft bool
