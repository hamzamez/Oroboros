package ir

import (
	"fmt"
	"math/big"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A CLAIM'S FORMULA (spec/eval.md §5, ADR 0145): logic over the values of the function, decided and never run. Its terms name a value
// by its place among the statement's operands, so what renames an operand renames the claim.

// ExprKind is a term's former.
type ExprKind uint8

const (
	EConst ExprKind = iota
	EArg            // the statement's operand I
	EVar            // a quantifier's variable X
	EAdd
	ESub
	EMul
	EDiv
	ERem
	EMod
	ELen // the length of L
	EAt  // L at R
	ESym // the symbol X at Args: a pure function the logic knows nothing of
	EIte // Cond ? L : R
)

// Expr is a term of the logic.
type Expr struct {
	K    ExprKind
	N    *big.Int
	I    int
	X    string
	L, R *Expr
	Args []*Expr
	Cond *Prop
	// Spec is what the symbol is, where it is a program's spec (spec.go): nil for a host's function, whose promise is Law
	Spec *Spec
	Law  *Law // a host function's promise of its value, nil where it makes none (spec.go)
}

// PropKind is a formula's former.
type PropKind uint8

const (
	PTrue PropKind = iota
	PFalse
	PCmp  // L Rel R
	PBool // the truth value L
	PAnd
	POr
	PNot
	PForall // for every X, where Dom holds: Subs[1]
	PExists
	PSet // L is in the set X, a set of numbers
)

// Prop is a formula. A quantifier's Subs are its domain and its body.
type Prop struct {
	K    PropKind
	Rel  string
	L, R *Expr
	X    string
	Subs []*Prop
}

func Const(n int64) *Expr                 { return &Expr{K: EConst, N: big.NewInt(n)} }
func ConstBig(n *big.Int) *Expr           { return &Expr{K: EConst, N: n} }
func Binary(k ExprKind, l, r *Expr) *Expr { return &Expr{K: k, L: l, R: r} }
func Cmp(rel string, l, r *Expr) *Prop    { return &Prop{K: PCmp, Rel: rel, L: l, R: r} }

var (
	True  = &Prop{K: PTrue}
	False = &Prop{K: PFalse}
)

// All is a conjunction, Any a disjunction, Neg a negation, each with its unit and zero taken.
func All(ps ...*Prop) *Prop {
	var out []*Prop
	for _, p := range ps {
		switch p.K {
		case PTrue:
		case PFalse:
			return False
		case PAnd:
			out = append(out, p.Subs...)
		default:
			out = append(out, p)
		}
	}
	switch len(out) {
	case 0:
		return True
	case 1:
		return out[0]
	}
	return &Prop{K: PAnd, Subs: out}
}

func Any(ps ...*Prop) *Prop {
	var out []*Prop
	for _, p := range ps {
		switch p.K {
		case PFalse:
		case PTrue:
			return True
		case POr:
			out = append(out, p.Subs...)
		default:
			out = append(out, p)
		}
	}
	switch len(out) {
	case 0:
		return False
	case 1:
		return out[0]
	}
	return &Prop{K: POr, Subs: out}
}

func Neg(p *Prop) *Prop {
	switch p.K {
	case PTrue:
		return False
	case PFalse:
		return True
	case PNot:
		return p.Subs[0]
	case PCmp:
		return &Prop{K: PCmp, Rel: negate(p.Rel), L: p.L, R: p.R}
	}
	return &Prop{K: PNot, Subs: []*Prop{p}}
}

func Implies(a, b *Prop) *Prop { return Any(Neg(a), b) }

// Claim is a statement's: what it claims, what a message says of it, and how it is called.
type Claim struct {
	P *Prop
	// Of is the definition whose claim it is, or a label; What the claim as the program wrote it.
	Of, What string
	// Assumed is a fact, and not an obligation: proven elsewhere, or a host's word.
	Assumed bool
	// Memory is a claim of memory (given.go), of the first Subjects of the statement's operands against the rest; P is then true
	Memory   MemoryClaim
	Subjects int
	// Held is how many of its last operands are what the subjects are said to hold, `ensure k ↦ x` (ADR 0292)
	Held int
	// When is where what a body is given is its own to give up: where the statement's second operand is in it, nil where it always is; and Found that the compiler wrote the claim, of a body, whose header says nothing of it (bodygives.go)
	When  emit.When
	Found bool
	// Asked is a question, and no claim: nothing after it may take it as known (fit.go).
	Asked bool
	// Unsought is a question no loop's invariants are searched for: what is known answers it, or nothing does (fit.go)
	Unsought bool
	// Theorem is an assumed fact the compiler has proven elsewhere, a lemma's conclusion or a definition's own claim, and no host's word
	// or caller's: an oracle holds it true of every run (TestWhatIsProvenOfASpecIsTrue).
	Theorem bool
	// Say is what the claim's kind says where it is not proven, False where its negation is (a binding's `the claim k ∈ S
	// is false`, a call's `g's `where` is false`, a result's `the body does not establish φ`); "" says it by What
	Say, False string
	// Parts are a conjunction's conjuncts as What says them, for a refusal to name the one that does not follow alone
	Parts []string
	// SayPart and FalsePart say a conjunct of Parts where Say and False say the whole: each a sentence with one %s, the conjunct
	// (a call's `where`, `g requires %s, which does not follow here`)
	SayPart, FalsePart string
	// Copy is the definition's copy the claim was staged in (Func.copies), 0 the function's own body. In memory only.
	Copy int
	// Key names the claim where it may be run, under -checked (eval/runclaim.go): an OpenClaims says which are open by it
	Key string
	// Known is what was known where it did not follow, in the program's names, set by Prove (known.go)
	Known string
	// Instance is values where the claim is false, a model of what is known with the goal negated (known.go's falseAt)
	Instance string
	// End is what the one who counts the program's claims is told of this one, by who decides it (eval's ledger, ADR 0294). In memory only.
	End *End
	// Root is the claim of a body's text that this one is, however often it was written again (OfText). In memory only.
	Root *Claim
}

// End is the end of a claim, or of a part of one: Done once somebody who decides such claims has found it to hold. A claim whose End nobody wrote was asked of nobody.
type End struct {
	Done bool
	Told func() // called as Done is written, each time: a second proof may stand where the first is thrown away
}

// Is writes that it holds.
func (x *End) Is() { x.done() }

func (x *End) done() {
	if x == nil {
		return
	}
	if x.Told != nil {
		x.Told()
	}
	x.Done = true
}

// Ends are the ends a statement's own claims have.
type Ends []*End

func (xs *Ends) done(j int) {
	if xs != nil && j < len(*xs) {
		(*xs)[j].done()
	}
}

// String is the claim's formula, its operands by their values.
func (p *Prop) show(arg func(int) string) string {
	join := func(op string) string {
		var out []string
		for _, s := range p.Subs {
			out = append(out, s.show(arg))
		}
		return "(" + strings.Join(out, op) + ")"
	}
	switch p.K {
	case PTrue:
		return "true"
	case PFalse:
		return "false"
	case PCmp:
		rel := map[string]string{"lt": "<", "le": "<=", "gt": ">", "ge": ">=", "eq": "=", "ne": "!="}[p.Rel]
		return p.L.show(arg) + " " + rel + " " + p.R.show(arg)
	case PBool:
		return p.L.show(arg)
	case PSet:
		return p.L.show(arg) + " ∈ " + core.ShowSet(p.X)
	case PAnd:
		return join(" && ")
	case POr:
		return join(" || ")
	case PNot:
		return "!(" + p.Subs[0].show(arg) + ")"
	case PForall:
		return fmt.Sprintf("∀ %s : %s ⇒ %s", p.X, p.Subs[0].show(arg), p.Subs[1].show(arg))
	case PExists:
		return fmt.Sprintf("∃ %s : %s && %s", p.X, p.Subs[0].show(arg), p.Subs[1].show(arg))
	}
	return "?"
}

func (x *Expr) show(arg func(int) string) string {
	bin := func(op string) string { return "(" + x.L.show(arg) + op + x.R.show(arg) + ")" }
	switch x.K {
	case EConst:
		return x.N.String()
	case EArg:
		return arg(x.I)
	case EVar:
		n, _ := core.Shorter(x.X) // a parameter's own (eval/lemma.go)
		return n
	case EAdd:
		return bin(" + ")
	case ESub:
		return bin(" - ")
	case EMul:
		return bin(" * ")
	case EDiv:
		return bin(" / ")
	case ERem:
		return bin(" % ")
	case EMod:
		return bin(" mod ")
	case ELen:
		return "len(" + x.L.show(arg) + ")"
	case EAt:
		return x.L.show(arg) + "[" + x.R.show(arg) + "]"
	case ESym:
		if len(x.Args) == 0 { // a constant, a string literal among them: `""`, not `""()`
			return x.X
		}
		var as []string
		for _, a := range x.Args {
			as = append(as, a.show(arg))
		}
		return x.X + "(" + strings.Join(as, ", ") + ")"
	case EIte:
		return "(if " + x.Cond.show(arg) + " { " + x.L.show(arg) + " } else { " + x.R.show(arg) + " })"
	}
	return "?"
}

// Show is the formula as a message has it, each operand as arg says.
func (p *Prop) Show(arg func(int) string) string { return p.show(arg) }

// Plain is whether p is true by its constants alone: `0 <= 97 && 97 <= 255`, and so for every k.
func (p *Prop) Plain() bool {
	switch p.K {
	case PTrue:
		return true
	case PCmp:
		ls, rs := p.L.choices(nil), p.R.choices(nil)
		for _, l := range ls {
			for _, r := range rs {
				if !compares(p.Rel, l.Cmp(r)) {
					return false
				}
			}
		}
		return len(ls) > 0 && len(rs) > 0
	case PAnd:
		return !slices.ContainsFunc(p.Subs, func(q *Prop) bool { return !q.Plain() })
	case POr:
		return slices.ContainsFunc(p.Subs, (*Prop).Plain)
	case PForall:
		return p.Subs[1].Plain()
	}
	return false
}

func compares(rel string, c int) bool {
	switch rel {
	case "lt":
		return c < 0
	case "le":
		return c <= 0
	case "gt":
		return c > 0
	case "ge":
		return c >= 0
	case "eq":
		return c == 0
	case "ne":
		return c != 0
	}
	return false
}

// choices are the integers x is one of, an entry of a table of literals being one of its entries, and none where it is not known.
func (x *Expr) choices(ns []*big.Int) []*big.Int {
	switch {
	case x.K == EConst:
		return append(ns, x.N)
	case x.K == EIte:
		if ls := x.L.choices(ns); len(ls) > len(ns) {
			if rs := x.R.choices(ls); len(rs) > len(ls) {
				return rs
			}
		}
	}
	return nil
}

// Placed is p with each operand at the place at says of it, sharing what has none.
func (p *Prop) Placed(at func(int) int) *Prop {
	q := *p
	q.L, q.R = p.L.placed(at), p.R.placed(at)
	moved := q.L != p.L || q.R != p.R
	for i, s := range p.Subs {
		if t := s.Placed(at); t != s {
			if &q.Subs[0] == &p.Subs[0] {
				q.Subs = append([]*Prop(nil), p.Subs...)
			}
			q.Subs[i], moved = t, true
		}
	}
	if !moved {
		return p
	}
	return &q
}

func (x *Expr) placed(at func(int) int) *Expr {
	if x == nil {
		return nil
	}
	y := *x
	if x.K == EArg {
		if y.I = at(x.I); y.I == x.I {
			return x
		}
		return &y
	}
	y.L, y.R = x.L.placed(at), x.R.placed(at)
	moved := y.L != x.L || y.R != x.R
	if x.Cond != nil {
		y.Cond = x.Cond.Placed(at)
		moved = moved || y.Cond != x.Cond
	}
	own := false
	for i, a := range x.Args {
		if b := a.placed(at); b != a {
			if !own {
				y.Args, own = append([]*Expr(nil), x.Args...), true
			}
			y.Args[i], moved = b, true
		}
	}
	if !moved {
		return x
	}
	return &y
}

// argsOf visits the arguments a formula speaks of.
func (p *Prop) argsOf(f func(i int)) {
	p.exprs(func(e *Expr) {
		if e.K == EArg {
			f(e.I)
		}
	})
}

// exprs visits a formula's terms.
func (p *Prop) exprs(f func(*Expr)) {
	var ex func(x *Expr)
	ex = func(x *Expr) {
		if x == nil {
			return
		}
		f(x)
		ex(x.L)
		ex(x.R)
		for _, a := range x.Args {
			ex(a)
		}
		if x.Cond != nil {
			x.Cond.exprs(f)
		}
	}
	ex(p.L)
	ex(p.R)
	for _, s := range p.Subs {
		s.exprs(f)
	}
}

// AffineFill is whether p, b[x] = e(x) or several, one a column, says of each only an e affine in x: what a loop writes at each index and no more is then
// derived of the loop (tablerows.go's hull of its rows), and a statement of it is said twice.
func AffineFill(p *Prop, x string) bool {
	switch p.K {
	case PCmp:
		_, _, ok := p.R.affine(x)
		return ok
	case PAnd:
		for _, q := range p.Subs {
			if !AffineFill(q, x) {
				return false
			}
		}
		return true
	}
	return false
}

// Quantified is whether p has a ∀ or an ∃ in it.
func Quantified(p *Prop) bool {
	if p.K == PForall || p.K == PExists {
		return true
	}
	for _, q := range p.Subs {
		if Quantified(q) {
			return true
		}
	}
	return false
}
