package core

import (
	"fmt"
	"strings"
)

// A PARAMETER WHOSE SET IS A RECORD OF FUNCTIONS IS A PARAMETER FOR EACH LABEL (theory sets, ADR 0298). A record is the dependent product Π_{l∈L} S_l, and
//
//	Π(m ∈ Π_{l} S_l). R(m)  ≅  Π(m.l₁ ∈ S₁) … Π(m.lₙ ∈ Sₙ). R(⟨m.l₁, …, m.lₙ⟩)
//
// is currying, so `m ∈ { r ∈ record { unit ∈ S, op ∈ fn(…) (S) pure } : φ }` is the two parameters m.unit and m.op with φ[m/r] a conjunct of the `where`. A lone function's
// set is an arrow already (ADR 0178) and a law on it an obligation at each call (preorder-research §3), so each law of a theory is owed where a model is given, and assumed
// in the definition, by what is built for one function. The body reads m as the record of its parts, which staging takes apart.
//
// A record with no function in it stays one parameter: it is a value of the run, and has a representation.

// PackMark stands in a part's name between its parameter's and its label's, `m#@op`, which no program writes; a message says m.op.
const PackMark = "#@"

// A Pack is a parameter written as one and taken apart: its place among the parameters written, and its parts' paths, in the order of the parameters they are.
type Pack struct {
	At    int
	Name  string
	Paths [][]string
}

// PacksName heads a signature's packs, (#packs (#pack AT "m" "op" "unit" …) …), a nested label's path joined by spaces.
const PacksName = "#packs"

// LawsName marks a signature whose `where` is its functions' laws alone (Sig.Laws).
const LawsName = "#laws"

// OfSetsName marks a signature whose `where` is its parameters' sets alone (Sig.OfSets).
const OfSetsName = "#of-sets"

// InSetName marks a signature whose `ensure` is its result's set alone (Sig.InSet).
const InSetName = "#in-set"

// holdsArrow is whether a set is a record with a function's set among its labels', at any depth.
func holdsArrow(e Expr) bool {
	e = baseOf(e)
	_, sets := recSet(e)
	for _, s := range sets {
		if isArrow(s) || holdsArrow(s) {
			return true
		}
	}
	return false
}

func isArrow(e Expr) bool {
	e = baseOf(e)
	a, ok := e.(*Apply)
	if !ok {
		return false
	}
	v, ok := a.Fn.(*Var)
	return ok && v.Name == ArrowSetName
}

// holdsArrowTerm is whether a set, as a term, has a record of functions in it.
func holdsArrowTerm(t *Term) bool {
	if t == nil || PlantTheoryPlaceUnsaid {
		return false
	}
	if isRecSet := t.Kind == KApp && len(t.Kids) > 2 && t.Kids[0].Kind == KName && t.Kids[0].Name == RecSetName; isRecSet {
		for _, k := range t.Kids[2:] {
			if k.Kind == KApp && len(k.Kids) > 0 && k.Kids[0].Kind == KName && k.Kids[0].Name == ArrowSetName {
				return true
			}
		}
	}
	for _, k := range t.Kids {
		if holdsArrowTerm(k) {
			return true
		}
	}
	return false
}

// PlantTheoryPlaceUnsaid says a record of functions where it cannot stand is no type (TestARecordOfFunctionsIsAParameters).
var PlantTheoryPlaceUnsaid bool

// recSet is a record set's labels and their sets, nil for any other.
func recSet(e Expr) ([]string, []Expr) {
	a, ok := e.(*Apply)
	if !ok || len(a.Args) < 2 {
		return nil, nil
	}
	v, isVar := a.Fn.(*Var)
	l, isLit := a.Args[0].(*Lit)
	if !isVar || v.Name != RecSetName || !isLit || l.T.Kind != KStr {
		return nil, nil
	}
	return strings.Fields(l.T.Str), a.Args[1:]
}

// unpacked is the declarations with each definition's records of functions taken apart.
func unpacked(decls []Decl) ([]Decl, error) {
	var out []Decl
	for i, dc := range decls {
		dd, ok := dc.(*DefDecl)
		if !ok {
			continue
		}
		l, ok := dd.Value.(*Lam)
		if !ok || l.Claim == nil {
			continue
		}
		u, err := unpack(dd.Name, l)
		if err != nil {
			return nil, err
		}
		if u == nil {
			continue
		}
		if out == nil {
			out = append([]Decl(nil), decls...)
		}
		d := *dd
		d.Value = u
		out[i] = &d
	}
	if out == nil {
		return decls, nil
	}
	return out, nil
}

// unpack is l with each parameter whose set is a record of functions as its parts, nil where it has none.
func unpack(name string, l *Lam) (*Lam, error) {
	c := l.Claim
	any := false
	for _, p := range c.Params {
		any = any || p.Name != "" && holdsArrow(p.Set)
	}
	if !any || len(l.Params) != len(c.Params) {
		return nil, nil
	}
	nl, nc := *l, *c
	nl.Params, nc.Params, nc.packs = nil, nil, nil
	nl.Claim = &nc
	at := map[string]Expr{} // each record taken apart, as the record of its parts
	var pre []Expr
	put := func(e Expr) (Expr, error) {
		if e == nil {
			return nil, nil
		}
		x, ok := substExpr(e, at)
		if !ok {
			return nil, fmt.Errorf("%s, line %d: what this header says of its record of functions is not read inside this formula: say it of a part, with no function written in it",
				ShowName(name), LineOf(e))
		}
		markLine(x, LineOf(e))
		return x, nil
	}
	var binds []LetBind
	for i, p := range c.Params {
		if p.Name == "" || !holdsArrow(p.Set) {
			s, err := put(p.Set)
			if err != nil {
				return nil, err
			}
			p.Set = s
			nc.Params, nl.Params = append(nc.Params, p), append(nl.Params, l.Params[i])
			continue
		}
		pack := Pack{At: i, Name: p.Name}
		var apart func(set Expr, path []string) (Expr, error)
		apart = func(set Expr, path []string) (Expr, error) {
			x, s, phi, sep := flat(set)
			labels, sets := recSet(s)
			if labels == nil || !holdsArrow(set) && len(path) > 0 && !isArrow(set) { // a part: a function, or a value of the run
				n := p.Name + PackMark + strings.Join(path, ".")
				pack.Paths = append(pack.Paths, path)
				q := p
				q.Name = n
				var err error
				if q.Set, err = put(set); err != nil {
					return nil, err
				}
				nc.Params, nl.Params = append(nc.Params, q), append(nl.Params, n)
				return &Var{Name: n}, nil
			}
			args := []Expr{&Lit{T: Str(strings.Join(labels, " "))}}
			for j, k := range labels {
				e, err := apart(sets[j], append(append([]string(nil), path...), k))
				if err != nil {
					return nil, err
				}
				args = append(args, e)
			}
			r := &Apply{Fn: &Var{Name: RecName}, Args: args}
			if sep && !PlantTheoryLawsDropped {
				q, ok := substExpr(phi, map[string]Expr{x: r})
				if !ok {
					return nil, fmt.Errorf("%s, line %d: a law of %s's is not read: its formula holds a form a set's has not", ShowName(name), LineOf(phi), Spell(p.Name))
				}
				if q, err := put(q); err != nil {
					return nil, err
				} else {
					markLine(q, LineOf(phi))
					pre = append(pre, q)
				}
			}
			return r, nil
		}
		r, err := apart(p.Set, nil)
		if err != nil {
			return nil, err
		}
		at[p.Name] = r
		binds = append(binds, LetBind{Pat: &PVar{Name: p.Name}, Value: r})
		nc.packs = append(nc.packs, pack)
	}
	nc.laws = c.Pre == nil
	var err error
	// EVERY PARAMETER IS IN SCOPE IN EVERY SET: a set may be of a record that stands behind it, `fn f(q ∈ One(m), m ∈ Way)`, whose parts were not known when the set was read above. Its
	// condition then named m, which is no parameter any more, and was dropped (onerecord-2026-12-29 §4).
	if !PlantLaterWayUnread {
		for i := range nc.Params {
			if nc.Params[i].Set, err = put(nc.Params[i].Set); err != nil {
				return nil, err
			}
		}
		for i := range pre {
			if pre[i], err = put(pre[i]); err != nil {
				return nil, err
			}
		}
	}
	if nc.Pre, err = put(c.Pre); err != nil {
		return nil, err
	}
	if nc.Pre != nil {
		pre = append(pre, nc.Pre)
	}
	switch len(pre) {
	case 0:
	case 1:
		nc.Pre = pre[0]
	default:
		nc.Pre = &And{Xs: pre}
	}
	if nc.Post, err = put(c.Post); err != nil {
		return nil, err
	}
	if nc.Result, err = put(c.Result); err != nil {
		return nil, err
	}
	nl.Body = &Let{Binds: binds, Body: l.Body}
	markLine(nl.Body, LineOf(l.Body))
	return &nl, nil
}

// PlantLaterWayUnread reads a set's record of functions only where it stands before (TestASetIsOfWhatStandsBehindIt).
var PlantLaterWayUnread bool

// PlantTheoryLawsDropped takes a record of functions apart and drops what its set says of it, so a subtraction is given for a monoid (TestAMonoidIsASet).
var PlantTheoryLawsDropped bool

// packsTerm is a claim's packs as its signature carries them, nil where it has none.
func packsTerm(c *Claim) *Term {
	if len(c.packs) == 0 {
		return nil
	}
	t := App(Name(PacksName))
	for _, p := range c.packs {
		q := App(Name("#pack"), Int(int64(p.At)), Str(p.Name))
		for _, path := range p.Paths {
			q.Kids = append(q.Kids, Str(strings.Join(path, " ")))
		}
		t.Kids = append(t.Kids, q)
	}
	return t
}

// readPacks reads packsTerm's.
func readPacks(t *Term) []Pack {
	var out []Pack
	for _, q := range t.Kids[1:] {
		p := Pack{At: int(q.Kids[1].Int), Name: q.Kids[2].Str}
		for _, k := range q.Kids[3:] {
			p.Paths = append(p.Paths, strings.Fields(k.Str))
		}
		out = append(out, p)
	}
	return out
}

// WrittenAt is where parameter i stands among a call's arguments as written, −1 for a part of a record of functions.
func (s *Sig) WrittenAt(i int) int {
	for _, p := range s.Packs {
		switch {
		case i < p.At:
			return i
		case i < p.At+len(p.Paths):
			return -1
		}
		i -= len(p.Paths) - 1
	}
	return i
}

// WrittenArity is how many parameters a header was written with, a record of functions one of them.
func (s *Sig) WrittenArity() int {
	n := len(s.Params)
	for _, p := range s.Packs {
		n -= len(p.Paths) - 1
	}
	return n
}
