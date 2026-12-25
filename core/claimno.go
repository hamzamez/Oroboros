package core

import "sync/atomic"

// EVERY CLAIM A PROGRAM WRITES HAS A NUMBER, given by the syntax (ADR 0294, docs/middle-research.md §2.5). This walk reads the declarations' trees and nothing else: it knows no
// evaluator, no set's meaning and no rule of what is asked where, so a claim the compiler forgets to ask is still numbered. D carries the number to the claim's mark in the core term,
// in the unused Int of the mark's first leaf, and to the header's in the Int of its `sig`; what decides an instance ends its number (eval/ledger.go), and a number with no end is a
// claim nothing was asked of. The number is on the claim and not beside it: a stage that drops the claim, or makes it again without its number, leaves the number without an end, and
// it is told. A number is no text: no print of a term, of the IR or of a target reads it.
//
// WHAT A CLAIM MAY BE WRITTEN ON is the grammar's (spec/j.md §2.4 to §2.10): a header's parameter, `where`, result, `ensure` and `receive`, a definition's and a λ's alike; a binder's
// set, in a block or at the top of a file; an `assert`; a loop's `invariant`; and an `out S`. A pattern's `x ∈ S` is a test, and a host's declaration is a claim where it is called.

// ClaimKind is what a claim is written on.
type ClaimKind uint8

const (
	ClaimOfParam ClaimKind = iota
	ClaimOfWhere
	ClaimOfResult
	ClaimOfEnsure
	ClaimOfReceive
	ClaimOfBinder
	ClaimOfAssert
	ClaimOfInvariant
	ClaimOfOut
)

// Written is one claim a program writes: its number, the definition it is written in, what it is of, and its line.
type Written struct {
	No   int64
	Def  string
	Kind ClaimKind
	Name string // a parameter's or a binder's
	Line int
	// Maybe is a condition the header may not have: a union of ranges is a range or a formula, and which is its value's to say
	Maybe bool
	// Formula is a binder's set written with one, asked beside its kind and its constants
	Formula bool
}

// Says is a claim as a message names it.
func (w Written) Says() string {
	switch w.Kind {
	case ClaimOfParam:
		return "the set of its parameter " + ShowName(w.Name)
	case ClaimOfWhere:
		return "its `where`"
	case ClaimOfResult:
		return "its result's set"
	case ClaimOfEnsure:
		return "its `ensure`"
	case ClaimOfReceive:
		return "its `receive`"
	case ClaimOfBinder:
		return "the claim on " + ShowName(w.Name)
	case ClaimOfAssert:
		return "an `assert`"
	case ClaimOfInvariant:
		return "a loop's `invariant`"
	}
	return "an `out` cell's set"
}

// A header's claims are numbered together, from Claim.No: its n parameters first, then its `where`, its result, its `ensure` and its `receive`.
const (
	whereNo = iota
	resultNo
	ensureNo
	receiveNo
	headerNos
)

var claimSeq atomic.Int64

// PlantClaimsUnnumbered gives no claim a number (TestEveryClaimWrittenHasANumber).
var PlantClaimsUnnumbered bool

// PlantBinderNumberDropped has D make a binder's mark without its number, as a stage that rebuilds a claim might (TestALostNumberIsTold).
var PlantBinderNumberDropped bool

// numbered numbers the claims of a module's declarations, each declaration's by its place among them.
func numbered(decls []Decl) map[Decl][]Written {
	if PlantClaimsUnnumbered {
		return nil
	}
	out := map[Decl][]Written{}
	for _, d := range decls {
		n := numberer{}
		switch d := d.(type) {
		case *DefDecl:
			n.def, n.line = d.Name, d.Ln
			n.tail(d.Value)
		case *ClaimDecl:
			n.def, n.line = d.Name, d.Ln
			n.header(d.Claim)
		}
		if n.out != nil {
			out[d] = n.out
		}
	}
	return out
}

type numberer struct {
	def  string
	line int
	out  []Written
}

func (n *numberer) at(line int) int {
	if line > 0 {
		return line
	}
	return n.line
}

// one numbers a claim of its own, where it has none yet: a tree the reader put in two places is one claim.
func (n *numberer) one(no int64, k ClaimKind, name string, line int) int64 {
	if no == 0 {
		no = claimSeq.Add(1)
	}
	n.out = append(n.out, Written{No: no, Def: n.def, Kind: k, Name: name, Line: n.at(line)})
	return no
}

// header numbers a header's claims, those it states.
func (n *numberer) header(c *Claim) {
	if c == nil {
		return
	}
	k := int64(len(c.Params))
	if c.No == 0 {
		c.No = claimSeq.Add(k+headerNos) - (k + headerNos) + 1
	}
	add := func(i int64, k ClaimKind, name string, line int, maybe bool) {
		n.out = append(n.out, Written{c.No + i, n.def, k, name, n.at(line), maybe, false})
	}
	where, ensure := c.Pre != nil, c.Post != nil
	mayWhere, mayEnsure := false, false
	for i, p := range c.Params {
		if p.Set == nil {
			continue // no claim
		}
		add(int64(i), ClaimOfParam, p.Name, LineOf(p.Set), false)
		where, mayWhere = where || holdsFormula(p.Set), mayWhere || setAlgebra(p.Set)
	}
	if where || mayWhere {
		add(k+whereNo, ClaimOfWhere, "", LineOf(c.Pre), !where)
	}
	if c.Result != nil {
		add(k+resultNo, ClaimOfResult, "", LineOf(c.Result), false)
		ensure, mayEnsure = ensure || holdsFormula(c.Result), setAlgebra(c.Result)
	}
	if ensure || mayEnsure {
		add(k+ensureNo, ClaimOfEnsure, "", LineOf(c.Post), !ensure)
	}
	if c.Takes != nil {
		add(k+receiveNo, ClaimOfReceive, "", LineOf(c.Takes), false)
	}
}

// setAlgebra is whether a set is written with ∪, ∩ or ∖, or is an arrow, whose codomain is a sentence of the `where` when it bounds something.
func setAlgebra(e Expr) bool {
	a, ok := e.(*Apply)
	if !ok {
		return false
	}
	if v, ok := a.Fn.(*Var); ok && (v.Name == "∪" || v.Name == "∩" || v.Name == "∖" || v.Name == ArrowSetName) {
		return true
	}
	for _, x := range a.Args {
		if setAlgebra(x) {
			return true
		}
	}
	return false
}

// holdsFormula is whether a set is written with a formula, `{ x ∈ S : φ }`, or with an end that is a term, `0..len(a)-1`: what it asks beside its kind and its constants is a condition,
// which the header's `where` or `ensure` has.
func holdsFormula(e Expr) bool {
	a, ok := e.(*Apply)
	if !ok {
		return false
	}
	if v, ok := a.Fn.(*Var); ok {
		switch v.Name {
		case SepName:
			return true
		case "int":
			for _, x := range a.Args {
				if namesSomething(x) {
					return true
				}
			}
			return false
		case ArrowSetName:
			return false // setAlgebra's
		}
	}
	for _, x := range a.Args {
		if holdsFormula(x) {
			return true
		}
	}
	return false
}

// namesSomething is whether a term names a variable: a range's end that does is no constant.
func namesSomething(e Expr) bool {
	switch e := e.(type) {
	case *Var:
		return e.Name != "+inf" && e.Name != "-inf"
	case *Apply:
		for _, x := range e.Args {
			if namesSomething(x) {
				return true
			}
		}
	}
	return false
}

func (n *numberer) exprs(xs []Expr) {
	for _, x := range xs {
		n.tail(x)
	}
}

func (n *numberer) lets(bs []LetBind) {
	for _, b := range bs {
		n.tail(b.Value)
	}
}

func (n *numberer) locals(bs []LocalBind) {
	for _, b := range bs {
		n.tail(b.Init)
	}
}

// tail walks one tree, a clause for each of Σ's operators; a header's sets and a condition are claims themselves, and hold none.
func (n *numberer) tail(t Tail) {
	switch t := t.(type) {
	case nil, *Var, *Lit, *EmptyList:
	case *Lam:
		was := n.line
		n.line = n.at(t.Ln)
		n.header(t.Claim)
		n.line = was
		n.tail(t.Body)
	case *Apply:
		if v, ok := t.Fn.(*Var); ok && v.Name == RequireWhereName && len(t.Args) == 3 {
			if l, ok := t.Args[0].(*Lit); ok && l.T.Kind == KStr && l.T.Str == AssertDef {
				m := *l.T
				m.Int = n.one(m.Int, ClaimOfAssert, "", t.Ln)
				l.T = &m
				n.tail(t.Args[2])
				return
			}
		}
		if v, ok := t.Fn.(*Var); ok && IsOut(v.Name) {
			t.No = n.one(t.No, ClaimOfOut, "", t.Ln)
			return
		}
		n.tail(t.Fn)
		n.exprs(t.Args)
	case *Index:
		n.tail(t.Table)
		n.tail(t.At)
	case *Let:
		n.lets(t.Binds)
		n.tail(t.Body)
	case *TLet:
		n.lets(t.Binds)
		n.tail(t.Body)
	case *Case:
		n.tail(t.Scrut)
		for _, a := range t.Arms {
			n.tail(a.Body)
		}
	case *TCase:
		n.tail(t.Scrut)
		for _, a := range t.Arms {
			n.tail(a.Body)
		}
	case *Loop:
		n.exprs(t.Inits)
		if t.Invariant != nil {
			t.No = n.one(t.No, ClaimOfInvariant, "", LineOf(t.Invariant))
		}
		for _, a := range t.Arms {
			if a.Guard != nil {
				n.tail(a.Guard)
			}
			if a.When != nil {
				n.tail(a.When)
			}
			n.tail(a.Body)
		}
	case *Local:
		n.locals(t.Binds)
		n.tail(t.Body)
	case *TLocal:
		n.locals(t.Binds)
		n.tail(t.Body)
	case *Write:
		for _, p := range t.Places {
			n.exprs(p.At)
		}
		n.exprs(t.Values)
	case *BuildMap:
		n.exprs(t.Caps)
		n.tail(t.Body)
	case *The:
		if IsOut(t.Name) {
			t.No = n.one(t.No, ClaimOfOut, "", t.Ln)
		} else if t.Name != "" {
			t.No = n.one(t.No, ClaimOfBinder, t.Name, t.Ln)
			n.out[len(n.out)-1].Formula = holdsFormula(t.Set)
		}
		n.tail(t.E)
	case *If:
		n.tail(t.C)
		n.tail(t.A)
		n.tail(t.B)
	case *TIf:
		n.tail(t.C)
		n.tail(t.A)
		n.tail(t.B)
	case *And:
		n.exprs(t.Xs)
	case *Or:
		n.exprs(t.Xs)
	case *Not:
		n.tail(t.X)
	case *Cond:
		for _, a := range t.Arms {
			if a.Guard != nil {
				n.tail(a.Guard)
			}
			n.tail(a.Body)
		}
	case *Seq:
		n.exprs(t.Xs)
	case *TSeq:
		n.exprs(t.Xs)
		n.tail(t.Last)
	case *Monad:
		n.exprs(t.Items)
		n.tail(t.Body)
	case *TMonad:
		n.exprs(t.Items)
		n.tail(t.Body)
	case *Again:
		n.exprs(t.Args)
	case tailExpr:
		n.tail(t.Tail)
	default:
		panic("core: the numbering of claims does not know this tree (core/claimno.go)")
	}
}

func numberedName(s string, no int64) *Term {
	t := Name(s)
	t.Int = no
	return t
}

// numberedStr is a mark's name with its claim's number.
func numberedStr(s string, no int64) *Term {
	t := Str(s)
	t.Int = no
	return t
}
