package ir

import (
	"fmt"
	"math/big"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/tally"
)

// A CLAIM A RUN MEETS IS ASKED OF THE RUN (claimends-2026-12-25). A notation's block that is not known by staging is run while compiling (notation.go), and its value is all that is kept: the code goes, and the claims
// in it with it, which nobody had proven. Each is a formula of values the run has, so it is decided there, true or false; what the run cannot say is refused, as what is not proven is.

// PlantRunClaimsUnasked runs a notation's block and asks none of its claims, as before (TestANotationsClaimsAreAskedOfItsRun).
var PlantRunClaimsUnasked bool

// ClaimFalse is a claim that a run while compiling met and that does not hold there.
type ClaimFalse struct{ Why string }

func (c ClaimFalse) Error() string { return c.Why }

// runQuantified is how many values of a bound variable a run asks of.
const runQuantified = 1 << 16

// asksClaim decides s's claim at the values the run has.
func (in *interp) asksClaim(s *Stmt) {
	c := s.Claim
	if c == nil || c.Assumed || PlantRunClaimsUnasked {
		return
	}
	holds, said := in.propAt(c.P, s.Args, nil)
	switch {
	case said && holds:
		c.End.done()
	case said && c.False != "":
		panic(ClaimFalse{c.False})
	case said:
		panic(ClaimFalse{c.Say})
	default:
		panic(ClaimFalse{c.Say + ": the run while compiling does not decide it"})
	}
}

// unreached ends the claims of a block whose run is over: one the run never came to, in an arm it did not take, is of code that is thrown away, and owed of nothing. Told as lost, a right
// program was refused with a message of the compiler's own (grammar-2026-12-26). PlantUnreachedOwed.
func unreached(r *Region) {
	if PlantRunClaimsUnasked || PlantUnreachedOwed {
		return
	}
	(&Func{Body: r}).Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Claim != nil {
				s.Claim.End.done()
			}
		}
	})
}

// PlantUnreachedOwed owes the claims of an arm that a notation's run did not take (TestANotationsClaimsAreAskedOfItsRun).
var PlantUnreachedOwed bool

// Sorts is how many claims of kinds b has been given.
func (b *Builder) Sorts() int { return len(b.sorts) }

// asksKinds decides claims of kinds by the values the run gave: a value's kind is one at every definition of it, so the last says it, and what the run never came to is not reached.
func (in *interp) asksKinds(claims []sortClaim, inside map[V]bool) {
	if PlantRunClaimsUnasked {
		return
	}
	for _, c := range claims {
		if !inside[c.v] {
			continue
		}
		x := in.env[c.v]
		have, want := x.kind(), in.tg.UnfoldType("", c.ty)
		switch {
		case x.unset || have == "" || kindHeld(in.tg, have, c.ty):
			c.end.done()
		case otherKind(have, want) && c.made != "":
			panic(ClaimFalse{fmt.Sprintf("line %d: this table is made of %s, and its elements are in %s", c.line, c.made, kindShown(core.ArrayElem(have)))})
		case otherKind(have, want) || objectsApart(in.tg, have, c.ty):
			panic(ClaimFalse{fmt.Sprintf("line %d: %s is %s, but %s is required here", c.line, c.said, kindShown(have), kindShown(want))})
		}
	}
}

// kind is a value's type by what it is, "" where it says nothing: a slot not chosen, and a table of no entry.
func (x cval) kind() string {
	switch {
	case x.none || x.tab && (len(x.arr) == 0 || x.fresh):
		return ""
	case x.tab && x.truths:
		return "array bool"
	case x.tab && x.arr[0] == nil:
		return "array _"
	case x.tab:
		return "array int"
	case x.text:
		return "string"
	case x.i != nil:
		return "int"
	}
	return "bool"
}

// quantified are a formula's variables at a point.
type quantified struct {
	x    string
	n    *big.Int
	next *quantified
}

func (b *quantified) of(x string) *big.Int {
	for ; b != nil; b = b.next {
		if b.x == x {
			return b.n
		}
	}
	return nil
}

// numAt is a term's value, nil where the run has none.
func (in *interp) numAt(e *Expr, args []V, at *quantified) *big.Int {
	if e == nil {
		return nil
	}
	table := func(e *Expr) ([]*big.Int, bool) {
		if e == nil || e.K != EArg {
			return nil, false
		}
		x := in.env[args[e.I]]
		return x.arr, x.tab && !x.none
	}
	switch e.K {
	case EConst:
		return e.N
	case EArg:
		if x := in.env[args[e.I]]; !x.tab && !x.text {
			return x.i
		}
	case EVar:
		return at.of(e.X)
	case ELen:
		if t, ok := table(e.L); ok {
			return bigOf(int64(len(t)))
		}
	case EAt:
		t, ok := table(e.L)
		if i := in.numAt(e.R, args, at); ok && i != nil && i.IsInt64() && i.Int64() >= 0 && i.Int64() < int64(len(t)) {
			return t[i.Int64()]
		}
	case EIte:
		if c, ok := in.propAt(e.Cond, args, at); ok && c {
			return in.numAt(e.L, args, at)
		} else if ok {
			return in.numAt(e.R, args, at)
		}
	case ESym:
		if e.Spec == nil && len(e.Args) == 2 && bitwise(e.X) {
			a, b := in.numAt(e.Args[0], args, at), in.numAt(e.Args[1], args, at)
			if a == nil || b == nil {
				return nil
			}
			switch LanguageOp[e.X] {
			case OAnd:
				return new(big.Int).And(a, b)
			case OOr:
				return new(big.Int).Or(a, b)
			}
			return new(big.Int).Xor(a, b)
		}
	case EAdd, ESub, EMul, EDiv, ERem, EMod:
		a, b := in.numAt(e.L, args, at), in.numAt(e.R, args, at)
		if a == nil || b == nil {
			return nil
		}
		z := new(big.Int)
		switch {
		case e.K == EAdd:
			return z.Add(a, b)
		case e.K == ESub:
			return z.Sub(a, b)
		case e.K == EMul:
			return z.Mul(a, b)
		case b.Sign() == 0:
		case e.K == EDiv:
			return z.Quo(a, b)
		case e.K == ERem:
			return z.Rem(a, b)
		case b.Sign() > 0:
			return z.Mod(a, b)
		}
	}
	return nil
}

// propAt is whether a formula holds at the run, and whether the run says.
func (in *interp) propAt(p *Prop, args []V, at *quantified) (holds, said bool) {
	switch p.K {
	case PTrue:
		return true, true
	case PFalse:
		return false, true
	case PBool:
		if p.L != nil && p.L.K == EArg {
			if x := in.env[args[p.L.I]]; !x.tab && !x.text && x.i == nil {
				return x.b, true
			}
		}
		if p.L != nil && p.L.K == ESym && p.L.X == "utf8-valid" && len(p.L.Args) == 1 && p.L.Args[0].K == EArg { // as `utf8_decode` asks of what it is given
			if b, ok := bytesIn(in.env[args[p.L.Args[0].I]]); ok {
				return utf8.Valid(b), true
			}
		}
	case PCmp:
		a, b := in.numAt(p.L, args, at), in.numAt(p.R, args, at)
		if a == nil || b == nil {
			return false, false
		}
		c := a.Cmp(b)
		switch p.Rel {
		case "lt":
			return c < 0, true
		case "le":
			return c <= 0, true
		case "gt":
			return c > 0, true
		case "ge":
			return c >= 0, true
		case "eq":
			return c == 0, true
		case "ne":
			return c != 0, true
		}
	case PAnd, POr:
		all := true
		for _, q := range p.Subs {
			h, s := in.propAt(q, args, at)
			if s && h == (p.K == POr) {
				return h, true
			}
			all = all && s
		}
		return p.K == PAnd, all
	case PNot:
		h, s := in.propAt(p.Subs[0], args, at)
		return !h, s
	case PForall, PExists:
		if at == nil {
			return in.overAll(p, args)
		}
		return in.each(p, args, at)
	}
	return false, false
}

// overAll is the last answer of a quantified formula, and what it read.
type overAll struct {
	of          []cval // the values it read, a table's entries copied; nil before the first
	holds, said bool
}

// THE ANSWER STANDS WHILE NOTHING IT READS HAS CHANGED: a formula is a function of the values it names, and an invariant over a table is asked at every turn of a loop that seldom writes it. A grammar's run asked 2,080 entries at 8,464 turns, and wrote one at 697
// (modular-2026-12-26). A number is no number's place, so a table is as it was where each entry is the same number still: looked at and not computed.
func (in *interp) overAll(p *Prop, args []V) (holds, said bool) {
	r := in.readOf(p)
	was := r.all
	if in.same(was, r.reads, args) {
		return was.holds, was.said
	}
	was.holds, was.said = in.each(p, args, nil)
	was.of = make([]cval, 0, len(r.reads))
	for _, i := range r.reads {
		x := in.env[args[i]]
		x.arr = slices.Clone(x.arr)
		was.of = append(was.of, x)
	}
	return was.holds, was.said
}

// PlantTableAsItWas answers of a table that was written since as of the one before (TestANotationsClaimsAreAskedOfItsRun).
var PlantTableAsItWas bool

// OversAsked counts the quantified formulas asked of a run, and those answered as before.
var OversAsked, OversKept tally.N

func (in *interp) same(was *overAll, reads []int, args []V) bool {
	OversAsked.Inc()
	if was.of == nil {
		return false
	}
	for k, i := range reads {
		x, y := in.env[args[i]], was.of[k]
		if x.tab != y.tab || x.text != y.text || x.none != y.none || x.b != y.b || (x.i == nil) != (y.i == nil) || x.i != nil && x.i.Cmp(y.i) != 0 ||
			!PlantTableAsItWas && !slices.Equal(x.arr, y.arr) {
			return false
		}
	}
	OversKept.Inc()
	return true
}

// readOf is a formula read once: the places among a statement's arguments that it names, in the order it names them, and its answers, which are of its form, whichever claim holds it: a loop's invariant is a claim at each of its ways round.
type readOf struct {
	reads []int
	all   *overAll
}

func (in *interp) readOf(p *Prop) readOf {
	if r, ok := in.reads[p]; ok {
		return r
	}
	var reads []int
	var b strings.Builder
	var ofE func(e *Expr)
	var ofP func(p *Prop)
	ofE = func(e *Expr) {
		if e == nil {
			b.WriteByte('_')
			return
		}
		at := e.I
		if e.K == EArg {
			if at = slices.Index(reads, e.I); at < 0 {
				at, reads = len(reads), append(reads, e.I)
			}
		}
		fmt.Fprintf(&b, "(%d %d %q %v ", e.K, at, e.X, e.N)
		ofE(e.L)
		ofE(e.R)
		ofP(e.Cond)
		for _, x := range e.Args {
			ofE(x)
		}
		b.WriteByte(')')
	}
	ofP = func(p *Prop) {
		if p == nil {
			b.WriteByte('_')
			return
		}
		fmt.Fprintf(&b, "[%d %s %q ", p.K, p.Rel, p.X)
		ofE(p.L)
		ofE(p.R)
		for _, q := range p.Subs {
			ofP(q)
		}
		b.WriteByte(']')
	}
	ofP(p)
	if in.overs == nil {
		in.overs, in.reads = map[string]*overAll{}, map[*Prop]readOf{}
	}
	k := b.String()
	if in.overs[k] == nil {
		in.overs[k] = &overAll{}
	}
	r := readOf{reads, in.overs[k]}
	in.reads[p] = r
	return r
}

// each asks a quantified formula of every value of its variable.
func (in *interp) each(p *Prop, args []V, at *quantified) (holds, said bool) {
	switch p.K {
	case PForall, PExists:
		// over the values its domain bounds: 0 <= x && x < len(t), whose two ends the run has
		lo, hi := in.endsOf(p.Subs[0], p.X, args, at)
		if lo == nil || hi == nil || new(big.Int).Sub(hi, lo).Cmp(bigOf(runQuantified)) > 0 {
			return false, false
		}
		all := true
		for x := new(big.Int).Set(lo); x.Cmp(hi) <= 0; x = new(big.Int).Add(x, bigOne) {
			there := &quantified{p.X, x, at}
			d, s := in.propAt(p.Subs[0], args, there)
			if s && !d {
				continue
			}
			h, t := in.propAt(p.Subs[1], args, there)
			if s && t && h == (p.K == PExists) {
				return h, true
			}
			all = all && s && t
		}
		return p.K == PForall, all
	}
	return false, false
}

// endsOf are the least and the greatest value of x that a domain leaves, each nil where no conjunct of it says one.
func (in *interp) endsOf(d *Prop, x string, args []V, at *quantified) (lo, hi *big.Int) {
	switch d.K {
	case PAnd:
		for _, q := range d.Subs {
			l, h := in.endsOf(q, x, args, at)
			if l != nil && (lo == nil || l.Cmp(lo) > 0) {
				lo = l
			}
			if h != nil && (hi == nil || h.Cmp(hi) < 0) {
				hi = h
			}
		}
		return lo, hi
	case PCmp:
		is := func(e *Expr) bool { return e != nil && e.K == EVar && e.X == x }
		rel, other := d.Rel, d.R
		if is(d.R) {
			other = d.L
			rel = map[string]string{"lt": "gt", "le": "ge", "gt": "lt", "ge": "le", "eq": "eq"}[rel]
		} else if !is(d.L) {
			return nil, nil
		}
		n := in.numAt(other, args, at)
		if n == nil {
			return nil, nil
		}
		switch rel {
		case "lt":
			return nil, new(big.Int).Sub(n, bigOne)
		case "le":
			return nil, n
		case "gt":
			return new(big.Int).Add(n, bigOne), nil
		case "ge":
			return n, nil
		case "eq":
			return n, n
		}
	}
	return nil, nil
}
