// Package core is the atom: lambda calculus in which the normal form is a
// parameter. See docs/the-atom.md and docs/spec/core-0.md.
//
// It holds the terms, and what makes them: J's reader (jlex, jparse, jreadtarget), the trees and D (abs, decl, desugar), the loading of modules (reduce), the declared sets, records and variants as the reader has them, and Σ_L, the language's own names.
package core

import (
	"fmt"
	"strconv"
	"strings"
)

type Kind uint8

const (
	KName  Kind = iota // a variable or a global reference
	KInt               // integer literal
	KDec               // a numeral of sort N = ℚ, exact, in lowest terms (ADR 0086, 0188, num.go)
	KStr               // string literal
	KBool              // boolean literal, `true` or `false` (booleans.md)
	KFn                // (fn (p...) body)  — Params, Kids[0] = body
	KApp               // (f a...)          — Kids[0] = operator, Kids[1:] = operands
	KBound             // a bound variable, by index — never written in source
)

// Term is a pointer tree rather than the flat index-based arena of ADR 0005.
// A reducer allocates new terms on every substitution, so an append-only arena
// would grow without bound; the flat form is right for the IR file format
// (ADR 0006) and wrong here. Recorded as a deliberate deviation.
type Term struct {
	Kind Kind
	// Line is the source line of the tree node this term is D's image of, 0 where none (a term the compiler made): an
	// attribute of the annotated algebra, copied by each rewrite and read by no meaning, only a refusal's message
	// (set-aside-2026-12-10 §2). In Kind's padding, so a term is no larger.
	Line   int32
	Name   string
	Str    string
	Int    int64
	Dec    *Dec     // KDec: the element, exactly
	Params []string // KFn: naming HINTS. The body refers to them by index.
	Index  int      // KBound: which parameter
	Depth  int      // KBound: how many binders out (0 = nearest)
	Kids   []*Term
	// Tag is KInt's set of tags where the literal is a variant's tag (ADR
	// 0196, tagset.go): an annotation, no part of the integer
	Tag *TagSet
}

func Name(s string) *Term { return &Term{Kind: KName, Name: s} }
func Int(v int64) *Term   { return &Term{Kind: KInt, Int: v} }
func Str(v string) *Term  { return &Term{Kind: KStr, Str: v} }

// Bool is the fourth literal kind. It carries its value in Int rather than in a
// field of its own: Term is allocated on every substitution, and a bool field
// would cost every term in the program a byte for the benefit of one kind.
func Bool(v bool) *Term {
	if v {
		return &Term{Kind: KBool, Int: 1}
	}
	return &Term{Kind: KBool}
}

// IsTrue reports which of the two a boolean literal is. Meaningless on any
// other kind, and callers check Kind first.
func (t *Term) IsTrue() bool { return t.Int != 0 }

// Fn builds an abstraction from an OPEN body, closing it. Adding a binder
// shifts anything already pointing outward.
func Fn(params []string, body *Term) *Term {
	return &Term{Kind: KFn, Params: params,
		Kids: []*Term{closeTerm(shift(body, 0, 1), params, 0)}}
}

// FnClosed builds one from an already-closed body. Reduction uses this: it never
// holds an open body, which is what keeps open/close round-trips out of the
// reducer entirely.
func FnClosed(params []string, body *Term) *Term {
	return &Term{Kind: KFn, Params: params, Kids: []*Term{body}}
}

func App(op *Term, args ...*Term) *Term {
	return &Term{Kind: KApp, Kids: append([]*Term{op}, args...)}
}

// Body OPENS the abstraction: its body with its parameters by name.
func (t *Term) Body() *Term { return openTerm(t.Kids[0], t.Params, 0) }

// Closed is the body with indices intact.
func (t *Term) Closed() *Term { return t.Kids[0] }
func (t *Term) Op() *Term     { return t.Kids[0] }
func (t *Term) Args() []*Term { return t.Kids[1:] }

// String renders a term as an s-expression. A numeral prints exactly, so that
// printing and reading are inverses (ADR 0009 — a value must not change by
// being written down).
func (t *Term) String() string {
	var sb strings.Builder
	t.write(&sb)
	return sb.String()
}

func (t *Term) write(sb *strings.Builder) {
	switch t.Kind {
	case KName:
		sb.WriteString(t.Name)
	case KInt:
		sb.WriteString(strconv.FormatInt(t.Int, 10))
	case KStr:
		sb.WriteString(strconv.Quote(t.Str))
	case KBool:
		if t.IsTrue() {
			sb.WriteString("true")
		} else {
			sb.WriteString("false")
		}
	case KDec:
		// Exactly, and at sort N: an integral numeral prints as 1.0 (num.go).
		sb.WriteString(t.Dec.String())
	case KFn:
		sb.WriteString("(fn (")
		sb.WriteString(strings.Join(t.Params, " "))
		sb.WriteString(") ")
		t.Body().write(sb)
		sb.WriteString(")")
	case KBound:
		// Never reaches a printed residual: printing goes through Body, which
		// opens. Rendered so a bug is visible rather than silent.
		fmt.Fprintf(sb, "#%d.%d", t.Depth, t.Index)
	case KApp:
		sb.WriteString("(")
		for i, k := range t.Kids {
			if i > 0 {
				sb.WriteString(" ")
			}
			k.write(sb)
		}
		sb.WriteString(")")
	default:
		fmt.Fprintf(sb, "#<bad kind %d>", t.Kind)
	}
}

// Equal is structural equality of terms whose bound variables are indices, and so equality up to α: a parameter's name is a hint. Tests compare printed forms, which is stricter and catches accidental renaming.
func (t *Term) Equal(u *Term) bool {
	if t.Kind != u.Kind {
		return false
	}
	switch t.Kind {
	case KName:
		return t.Name == u.Name
	case KInt:
		return t.Int == u.Int
	case KDec:
		return t.Dec.Equal(u.Dec)
	case KStr:
		return t.Str == u.Str
	case KBool:
		return t.Int == u.Int
	case KBound:
		// A BOUND VARIABLE IS ITS INDEX. Without this case two leaves with no
		// kids compared equal, so any two bound variables were "equal", and
		// `(if (< n m) n m)` passed for `(if c a a)` the first time a law asked
		// (oskinds-2026-10-06).
		return t.Depth == u.Depth && t.Index == u.Index
	}
	// α-EQUIVALENCE. A binder's parameters are hints, and meaning is in the
	// indices (locally nameless), so two abstractions are equal when they bind
	// as many and their closed bodies are equal: the hygiene that names binders
	// apart (ADR 0036) made two copies of one definition unequal by hint alone.
	if len(t.Params) != len(u.Params) || len(t.Kids) != len(u.Kids) {
		return false
	}
	for i := range t.Kids {
		if !t.Kids[i].Equal(u.Kids[i]) {
			return false
		}
	}
	return true
}

// Rename2 substitutes TERMS for names, capture-avoiding.
//
// It used to reimplement substitution, justified by a comment saying its input
// "contains no binders". That comment was true and the code was still wrong:
// it neither dropped shadowed names when descending under a λ nor freshened a
// binder that would capture. It was a second substitution written two hours
// after the first, which is exactly the fragility a locally nameless
// representation removes (concerns.md §1.3).
//
// The fix is to have one substitution, not two.
func Rename2(t *Term, m map[string]*Term) *Term {
	if t == nil {
		return nil
	}
	return substPublic(t, m)
}

// ---------------------------------------------------------------- locally nameless
//
// A FREE variable is a name; a BOUND variable is an index (concerns.md §1.3, s1).
// `Fn` closes its body and `Body` opens it, so substitution replaces a name while
// binders hold indices — capture is not avoided, it is unrepresentable.
//
// `Params` survives as a naming HINT, so the emitters keep producing `acc` and
// `i` rather than gensyms. A hint cannot cause a wrong answer: meaning is in the
// indices.
//
// Depth counts binders outward from the use; Index selects a parameter of that
// binder. Two levels, because an abstraction here takes several parameters at
// once.

func Bound(depth, index int) *Term { return &Term{Kind: KBound, Depth: depth, Index: index} }

// A REWRITE THAT CHANGES NOTHING UNDER A NODE IS THAT NODE. A term is never written once it is in another, so the two are one. Each binder of a block is a λ over the rest of it, and
// opening, closing or shifting one copied all the rest: a function of 1,600 statements allocated 4 GB and held 1.4 (bigcompile-2026-12-22). A variable is of the few statements that use it.
// PlantRewriteCopies copies, as before.

// under is the λ t with the body b.
func (t *Term) under(b *Term) *Term {
	if b == t.Kids[0] && !PlantRewriteCopies {
		return t
	}
	return &Term{Kind: KFn, Line: t.Line, Params: t.Params, Kids: []*Term{b}}
}

// over is the application t with f of each of its terms.
func (t *Term) over(f func(*Term) *Term) *Term {
	var kids []*Term
	for i, k := range t.Kids {
		n := f(k)
		if kids == nil && (n != k || PlantRewriteCopies) {
			kids = append(make([]*Term, 0, len(t.Kids)), t.Kids[:i]...)
		}
		if kids != nil {
			kids = append(kids, n)
		}
	}
	if kids == nil {
		return t
	}
	return &Term{Kind: KApp, Kids: kids, Line: t.Line}
}

// PlantRewriteCopies copies every node a rewrite of the bound variables passes, as before (TestALongFunctionsTermsAreShared).
var PlantRewriteCopies bool

// shift adds `by` to every bound variable pointing at or beyond `cutoff`.
//
// This is the part I omitted on the first attempt, and it is not an edge case:
// `duplicable` deliberately admits abstractions, because a duplicated λ must be
// substituted or fusion dies. Moving λs across binder depths is the mechanism
// this project runs on, and every such move needs a shift.
// THE LINE IS COPIED BY EACH CLAUSE of a structural rewrite (the annotated algebra, set-aside-2026-12-10 §2): a rebuilt node
// keeps its line, so closing D's body over its binders (Fn) loses none.
func shift(t *Term, cutoff, by int) *Term {
	if by == 0 {
		return t
	}
	switch t.Kind {
	case KBound:
		if t.Depth >= cutoff {
			return Bound(t.Depth+by, t.Index)
		}
		return t
	case KName, KInt, KDec, KStr, KBool:
		return t
	case KFn:
		return t.under(shift(t.Kids[0], cutoff+1, by))
	}
	return t.over(func(k *Term) *Term { return shift(k, cutoff, by) })
}

// PlantUnderscoreBinds lets a binder `_` take the `_` of a pattern under it, as before (TestAPatternsUnderscoreIsItsOwn).
var PlantUnderscoreBinds bool

// closeTerm replaces free occurrences of `params` with bound indices.
func closeTerm(t *Term, params []string, depth int) *Term {
	switch t.Kind {
	case KName:
		if t.Name == "_" && !PlantUnderscoreBinds {
			return t // `_` binds nothing, so nothing is of it: a pattern's, under a `loop _`, was taken for the loop's variable (golib-system-2026-12-23)
		}
		for i, p := range params {
			if t.Name == p {
				b := Bound(depth, i)
				b.Line = t.Line
				return b
			}
		}
		return t
	case KInt, KDec, KStr, KBool, KBound:
		return t
	case KFn:
		return t.under(closeTerm(t.Kids[0], params, depth+1))
	}
	return t.over(func(k *Term) *Term { return closeTerm(k, params, depth) })
}

// openTerm replaces the bound variables of one binder level with names.
func openTerm(t *Term, names []string, depth int) *Term {
	switch t.Kind {
	case KBound:
		if t.Depth == depth && t.Index < len(names) {
			n := Name(names[t.Index])
			n.Line = t.Line
			return n
		}
		return t
	case KName, KInt, KDec, KStr, KBool:
		return t
	case KFn:
		return t.under(openTerm(t.Kids[0], names, depth+1))
	}
	return t.over(func(k *Term) *Term { return openTerm(k, names, depth) })
}

// OpenWith is β: replace this abstraction's bound variables with terms and drop
// the binder level. A substituted term is shifted to its new depth; anything
// that pointed *through* the removed binder shifts down.
//
// No freshening, no free-variable computation, no capture avoidance.
func (t *Term) OpenWith(args []*Term) *Term { return openWith(t.Kids[0], args, 0) }

func openWith(t *Term, args []*Term, depth int) *Term {
	switch t.Kind {
	case KBound:
		if t.Depth == depth {
			if t.Index < len(args) {
				return shift(args[t.Index], 0, depth)
			}
			return t
		}
		if t.Depth > depth {
			return Bound(t.Depth-1, t.Index) // the binder it looked through is gone
		}
		return t
	case KName, KInt, KDec, KStr, KBool:
		return t
	case KFn:
		return t.under(openWith(t.Kids[0], args, depth+1))
	}
	return t.over(func(k *Term) *Term { return openWith(k, args, depth) })
}

// ParseTerm reads a core term's text, what String prints: the IR's raw
// s-expressions (ReadRaw), with each (fn (x…) b) an abstraction. It is the
// printer's inverse, ParseTerm(t.String()) = t, for tests and tools that state
// a residual; a program is read in J (core/jparse.go).
func ParseTerm(src string) (*Term, error) {
	ts, err := ReadRaw(src)
	if err != nil {
		return nil, err
	}
	if len(ts) != 1 {
		return nil, fmt.Errorf("one term expected, %d read", len(ts))
	}
	return termOfText(ts[0])
}

func termOfText(t *Term) (*Term, error) {
	if t.Kind != KApp {
		return t, nil
	}
	if len(t.Kids) == 3 && t.Kids[0].Kind == KName && t.Kids[0].Name == "fn" && t.Kids[1].Kind == KApp {
		var params []string
		for _, p := range t.Kids[1].Kids {
			if p.Kind != KName {
				return nil, fmt.Errorf("a parameter is a name, not %s", p)
			}
			params = append(params, p.Name)
		}
		body, err := termOfText(t.Kids[2])
		if err != nil {
			return nil, err
		}
		return Fn(params, body), nil
	}
	kids := make([]*Term, len(t.Kids))
	for i, k := range t.Kids {
		c, err := termOfText(k)
		if err != nil {
			return nil, err
		}
		kids[i] = c
	}
	return App(kids[0], kids[1:]...), nil
}
