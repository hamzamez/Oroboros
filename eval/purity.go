package eval

import (
	"github.com/hamzamez/oroboros/core"
)

// A PURE ARROW'S ARGUMENT OWES ITS PURITY (ADR 0178): a parameter whose set is `fn(u ∈ S, …) (R) pure` is a function symbol of the
// logic, its applications at equal arguments one value, so the definition's claim is proven of a function. A λ that writes a
// place it captures, or runs an effect, is no function, and the claim proven of one is false of it: max3 given a comparator
// counting its calls. The evaluator took it. What the argument does is read off its tree: an assignment to a variable bound
// outside it writes a captured place; an application of an impure primitive, or of a definition whose body has one, runs an
// effect. PlantArgPurityUnowed takes it again.

// deeds is what a function does that no function does: a place it did not make that it writes, and an effect it runs, "" where it does neither.
// reads is the host's call that asks an object, which does nothing and answers of the object as it is then.
// within is whether all it runs is a table made, one of its own written, or the program stopped.
type deeds struct {
	writes, runs, reads string
	within              bool
}

// WHAT A FUNCTION DOES TO TABLES OF ITS OWN NOBODY SEES (Lucassen and Gifford 1988, the masking of an effect; Launchbury and Peyton Jones 1994): `fn(s) { var seen := …; … }` at equal arguments has one
// value, as any function has, and one that stops the program has none, of which nothing false is said. So a pure arrow takes both, and `fn(ir) { … }` of a printer that keeps a table was refused
// (ADR 0315). What it writes of another's is `writes`. Where a rule is read as often as it is named (byRule) they are work, and count. PlantOwnTableIsAnEffect.
var ownWork = map[string]bool{"alloc": true, core.BuildName: true, "set": true, "build-map": true, core.InsertName: true, core.RemovedName: true, core.RemoveName: true, "abandon": true}

// PlantOwnTableIsAnEffect refuses at a pure arrow what writes a table of its own, as before (TestAPureArrowTakesWhatWritesItsOwn).
var PlantOwnTableIsAnEffect bool

// impurity is why f is no function, or "".
func (e *ev) impurity(f Val) string {
	d := e.deedsOf(f, map[string]bool{})
	if d.writes != "" {
		return "writes " + d.writes
	}
	if d.within && !PlantOwnTableIsAnEffect {
		return ""
	}
	return d.runs
}

func (e *ev) deedsOf(f Val, seen map[string]bool) deeds {
	switch g := f.(type) {
	case glob:
		if p, ok := e.tg.Prims.Get(g.name); ok && !p.Pure {
			return deeds{runs: "runs an effect, " + core.ShowName(g.name)}
		} else if ok && e.tg.AsksObject(p) {
			return deeds{reads: core.ShowName(g.name)}
		}
		if d := e.p.Defs[g.name]; d != nil && !seen[g.name] {
			seen[g.name] = true
			return e.deedsOf(e.global(g.name), seen)
		}
	case clo:
		d := e.bodyDeeds(g, seen)
		if d.runs == "runs an effect" && g.def != "" {
			d.runs += ", " + core.ShowName(g.def)
		}
		return d
	}
	return deeds{}
}

// bodyDeeds is what a closure's body does.
func (e *ev) bodyDeeds(c clo, seen map[string]bool) (did deeds) {
	outside := func(x Exp, d int) (string, bool) { // a place the closure did not make, by its name
		v, ok := baseVar(x)
		if !ok || v.D <= d || c.env == nil {
			return "", false
		}
		if p, ok := c.env.at(v.D-d-1, v.I).(place); ok && e.placeName[p.l] != "" {
			return core.ShowName(e.placeName[p.l]), true
		}
		return "a place it captures", true
	}
	with := func(o deeds) {
		if did.writes == "" {
			did.writes = o.writes
		}
		if o.runs != "" {
			did.within = o.within && (did.runs == "" || did.within)
			did.runs = "runs an effect"
		}
		if did.reads == "" {
			did.reads = o.reads
		}
	}
	walkExp(c.lam.Body, 0, func(x Exp, d int) bool {
		if did.writes != "" && did.runs != "" && !did.within && did.reads != "" {
			return false
		}
		switch t := x.(type) {
		case Assign:
			if n, ok := outside(t.P, d); ok && did.writes == "" {
				did.writes = n
			}
		case App:
			// a function of the program held by a name outside, `g = fn(k) { io.print_int(k); k }`: its application is its body's
			if v, ok := t.F.(Var); ok && v.D > d && c.env != nil && !PlantHeldFunctionPure {
				with(e.deedsOf(c.env.at(v.D-d-1, v.I), seen))
			}
			// a lemma used, or a spec, is of the logic: it runs nothing (nearbits-2026-12-22; PlantLemmaImpure reads it as a value, which it is not)
			if g, ok := t.F.(Glob); ok && (e.prog.logicKind(g.Name) == "" || PlantLemmaImpure) {
				if p, ok := e.tg.Prims.Get(g.Name); ok && !p.Pure {
					with(deeds{runs: "runs an effect", within: ownWork[g.Name]})
				} else if ok && e.tg.AsksObject(p) {
					with(deeds{reads: core.ShowName(g.Name)})
				} else if e.p.Defs[g.Name] != nil {
					f, _ := e.global(g.Name).(clo)
					// a place lent to a definition is its to write (inout, linear), as a store is
					if lent := e.modes(g.Name, f); lent != nil && !PlantLentUnwritten {
						for i, a := range t.Args {
							if n, ok := outside(a, d); ok && lent(i) && did.writes == "" {
								did.writes = n
							}
						}
					}
					if !seen[g.Name] && !PlantDeedsOfItsOwn {
						seen[g.Name] = true
						of := e.bodyDeeds(f, seen)
						with(deeds{runs: of.runs, reads: of.reads, within: of.within})
					}
				}
			}
		}
		return true
	})
	return did
}

// assigned is the places a function's text assigns, of the ones there are, its own and those of the functions it names: a guess at what it writes, asked of its staging (callback), so a wrong one costs a
// round and no more.
func (e *ev) assigned(f Val, seen map[int]bool, to map[int]bool) {
	c, ok := f.(clo)
	if !ok || seen[c.lam.id] {
		return
	}
	seen[c.lam.id] = true
	named := func(x Exp, d int) Val {
		if v, ok := baseVar(x); ok && v.D > d && c.env != nil {
			return c.env.at(v.D-d-1, v.I)
		}
		return nil
	}
	write := func(x Exp, d int) {
		p, ok := named(x, d).(place)
		if _, static := e.store[p.l].(slot); ok && !static && e.store[p.l] != nil { // a slot is read where it lies, whoever writes it
			to[p.l] = true
		}
	}
	walkExp(c.lam.Body, 0, func(x Exp, d int) bool {
		switch t := x.(type) {
		case Assign:
			write(t.P, d)
		case Var:
			e.assigned(named(t, d), seen, to)
		case App:
			if g, ok := t.F.(Glob); ok && e.p.Defs[g.Name] != nil {
				f, _ := e.global(g.Name).(clo)
				if lent := e.modes(g.Name, f); lent != nil {
					for i, a := range t.Args {
						if lent(i) {
							write(a, d)
						}
					}
				}
			}
		}
		return true
	})
}

// PlantDeedsOfItsOwn reads what a definition does off its own text, a definition it calls doing nothing (TestATreesEffectIsNoLessThanItsCodes).
var PlantDeedsOfItsOwn bool

// PlantLentUnwritten reads a place lent to a definition as left alone by it (TestARulesEffectHappensOnce).
var PlantLentUnwritten bool

// baseVar is the variable a place expression names, through its components and windows.
func baseVar(x Exp) (Var, bool) {
	switch t := x.(type) {
	case Var:
		return t, true
	case Get:
		return baseVar(t.X)
	case Segment:
		return baseVar(t.B)
	}
	return Var{}, false
}

// walkExp visits x and what is under it, each with the number of scopes opened since the walk began (everyPath's frames).
func walkExp(x Exp, d int, f func(Exp, int) bool) {
	if x == nil || !f(x, d) {
		return
	}
	all := func(d int, ts ...Exp) {
		for _, t := range ts {
			walkExp(t, d, f)
		}
	}
	switch t := x.(type) {
	case Lam:
		all(d+1, t.Body)
	case Tuple:
		all(d+1, t.Xs...)
	case App:
		all(d, t.F)
		all(d, t.Args...)
	case If:
		all(d, t.C, t.A, t.B)
	case Loop:
		all(d, t.Inits...)
		all(d+1, t.Body)
	case Again:
		all(d, t.Args...)
	case Rec:
		all(d, t.Xs...)
	case Get:
		all(d, t.X)
	case With:
		all(d, t.X, t.V)
	case Cell:
		all(d, t.Init)
		all(d+1, t.Body)
	case Borrow:
		all(d, t.Xs...)
		all(d+1, t.Body)
	case Build:
		all(d, t.N)
		all(d+1, t.Body)
	case Adopt:
		all(d, t.X)
		all(d+1, t.Body)
	case Assign:
		all(d, t.P, t.X)
	case Ignore:
		all(d, t.X)
	case Require:
		all(d, t.X)
	case Where:
		all(d, t.Cond, t.Body)
	case Claim:
		all(d, t.X)
	case The:
		all(d, t.X)
	case Notation:
		all(d, t.X)
	case Written:
		all(d, append([]Exp{t.A, t.E}, t.Xs...)...)
	case Round:
		all(d, t.X)
	case MapLit:
		for _, r := range t.Rows {
			all(d, r[0], r[1])
		}
	case Segment:
		all(d, t.B, t.Lo, t.Hi)
	case Spread:
		all(d, t.X)
	}
}

// owesPurity refuses an argument that is no function at a definition's pure arrow.
func (e *ev) owesPurity(def string, i int, q core.SigParam, a Val) {
	if q.Arrow == nil || PlantArgPurityUnowed || e.logic != nil {
		return
	}
	if _, _, pure := core.ArrowParts(q.Arrow); !pure {
		return
	}
	if why := e.impurity(e.read(a)); why != "" {
		e.refuse("argument %d of %s, at its pure arrow %s, %s: a pure arrow's argument is a function, which writes no place it "+
			"captures and runs no effect (ADR 0178)", i+1, core.ShowName(def), core.ShowName(q.Name), why)
	}
}

// PlantHeldFunctionPure reads the application of a function held by a name as doing nothing (TestARulesEffectHappensOnce).
var PlantHeldFunctionPure bool

// PlantLemmaImpure reads a lemma a function's body uses as a value of it (TestAComparatorsFunctionMayUseALemma).
var PlantLemmaImpure bool

// PlantArgPurityUnowed takes a pure arrow's argument whatever it does (TestAPureArrowsArgumentIsAFunction).
var PlantArgPurityUnowed bool
