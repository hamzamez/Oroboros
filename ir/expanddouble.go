package ir

import (
	"fmt"
	"math/big"
	"math/bits"

	"oroboros/core"
	"oroboros/emit"
)

// THE DOUBLE WORD EXPANDED INTO ITS THEORY (iota-research §3.1, stage B): on a target whose printer would write E's operations
// out itself (Go's), each value of E becomes its two digits of U, each of E's sums, differences, negations and products the
// theory's instance (emit/double.oro) inlined at its site, each comparison of E the theory's order, a ring operation read back
// into a word the low digits' own, and a loop's variable of E two variables. A word enters E by its sign's extension, (x >> 63, x),
// or a natural by its zero's, (0, x). What is left of E is the theory's kernel, a product of two digits read back by a shift,
// which the printer writes. A function with a use of E the expansion does not take (a quotient, a shift, a mask, a table of E,
// an `if`'s value in E) is left whole to the printer.

// PlantDoubleDigitsSwapped enters a word into E with its digits swapped: TestTheDoubleWordIsItsTheoryOnGo must see a wrong answer.
var PlantDoubleDigitsSwapped bool

// PlantExpandUnproven expands a function the decision did not prove whole, its trapped operations Held as proven: a -checked
// sum beside the double word loses its trap (TestBlochsMidpointIsProven).
var PlantExpandUnproven bool

// ExpandDouble expands f's double word into its theory, where the target's printer is Go's: whether it did.
func ExpandDouble(tg *emit.Target, f *Func, leg *Legality) (bool, error) {
	if b, err := tg.ResolveBackend(); err != nil || b != "go" || tg.DoubleWidth != 128 {
		return false, nil
	}
	// ONLY A PROGRAM THE DECISION PROVED WHOLE: its legality is kept through the expansion (Held), and a trapped or refused
	// operation is the printer's
	if !PlantExpandUnproven && (leg == nil || leg.Proven != leg.Ops) {
		return false, nil
	}
	dbl := Doubles(f)
	if len(dbl) == 0 {
		return false, nil
	}
	x := &dexp{tg: tg, f: f, dbl: dbl, dig: map[V][2]V{}, ren: map[V]V{}, alias: map[V]V{}, def: map[V]*Stmt{}}
	x.fs = analyse(tg, f)
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				x.def[v] = &r.Stmts[i]
			}
		}
	})
	if !x.expandable(f.Body) {
		return false, nil
	}
	if err := x.region(f.Body); err != nil {
		return false, err
	}
	// what the expansion wrote is the theory's term; everything else is the program's, as the decision proved it
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; !s.FromTerm {
				s.Held = true
			}
		}
	})
	renameAway(f, x.ren)
	Canonicalize(f)
	f.facts = nil
	return true, nil
}

type dexp struct {
	tg    *emit.Target
	f     *Func
	fs    []fact
	dbl   map[V]bool
	dig   map[V][2]V // a value of E's digits, (h, l)
	ren   map[V]V    // a result renamed to an inlined body's value
	alias map[V]V    // a π of E, its source
	loops [][]V      // the loops' variables, innermost last
	def   map[V]*Stmt
	err   error
}

// natural is a value's fact's upper end where the fact is a finite natural one, the digits' facts following from it.
func (x *dexp) natural(v V) (*big.Int, bool) {
	r := x.root(v)
	if int(r) >= len(x.fs) {
		return nil, false
	}
	f := x.fs[r].v
	if !f.finite() || f.lo.lt(ei(0)) {
		return nil, false
	}
	return f.hi.big(), true
}

// pow2 is k where v is the constant 2^k, 1 <= k <= 63.
func (x *dexp) pow2(v V) (int, bool) {
	d := x.def[v]
	if d == nil || d.Op != OConst || d.Lit == nil || d.Lit.Kind != core.KInt || d.Lit.Int <= 1 || d.Lit.Int&(d.Lit.Int-1) != 0 {
		return 0, false
	}
	return bits.TrailingZeros64(uint64(d.Lit.Int)), true
}

// split gives a value of E its digits. (Its fact carried to the high digit, ⌊hi / 2⁶⁴⌋, waits for the quotient by a general
// divisor, whose precondition h < d needs it; a quotient by 2^k is total and needs none.)
func (x *dexp) split(out []Stmt, v V, h, l V) []Stmt {
	x.dig[v] = [2]V{h, l}
	return out
}

func (x *dexp) root(v V) V {
	for {
		w, ok := x.alias[v]
		if !ok {
			return v
		}
		v = w
	}
}

func (x *dexp) isE(v V) bool { return v >= 0 && x.dbl[x.root(v)] }

var dexpOps = map[Op]string{OAdd: "add", OSub: "sub", OMul: "mul", ONeg: "neg"}

// expandable says every use of E in r is one the expansion takes.
func (x *dexp) expandable(r *Region) bool {
	if r == nil {
		return true
	}
	for _, pi := range r.Pis {
		if x.dbl[pi.V] {
			x.alias[pi.V] = pi.Of
		}
	}
	for i := range r.Stmts {
		s := &r.Stmts[i]
		readsE := false
		for _, a := range s.Args {
			readsE = readsE || x.isE(a)
		}
		switch {
		case s.Mode == MDouble:
			if _, ok := dexpOps[s.Op]; !ok || s.Name != "" || len(s.Res) != 1 {
				return false
			}
		case s.Op == OLoop && len(s.Sub) == 1:
			// a loop's variables in E take words or E's values (ADR 0153)
		case s.Op == OIf:
			for _, v := range s.Res {
				if x.dbl[v] {
					return false
				}
			}
		case readsE && s.Name == "" && len(s.Res) == 1 && (s.Op == OAdd || s.Op == OSub || s.Op == OMul) && !x.dbl[s.Res[0]]:
			// read back into a word by the low digits
		case readsE && s.Name == "" && len(s.Res) == 1 && s.Op.IsCmp():
		case readsE && s.Name == "" && len(s.Res) == 1 && (s.Op == ODiv || s.Op == ORem || s.Op == OMod) && x.isE(s.Args[0]) &&
			!x.isE(s.Args[1]) && !x.dbl[s.Res[0]]:
			k, ok := x.pow2(s.Args[1])
			if !ok {
				return false
			}
			if _, nat := x.natural(s.Args[0]); !nat && s.Op == ORem && k > 62 {
				return false // 2^63 is no word: a signed truncated remainder by it is no word's
			}
		case readsE:
			return false
		}
		if s.Op == OIndex || s.Op == OSet || s.Op == OArray {
			for _, v := range append(append([]V(nil), s.Args...), s.Res...) {
				if DoubleTable(x.f.Types[v]) {
					return false
				}
			}
		}
		for _, sub := range s.Sub {
			if !x.expandable(sub) {
				return false
			}
		}
	}
	if r.T == TBranch {
		return x.expandable(r.Then) && x.expandable(r.Else)
	}
	return true
}

func (x *dexp) fresh(ty string) V {
	v := V(len(x.f.Types))
	x.f.Types = append(x.f.Types, ty)
	return v
}

func (x *dexp) emit(out []Stmt, s Stmt) ([]Stmt, V) {
	if len(s.Res) == 0 {
		s.Res = []V{x.fresh("int")}
	}
	s.FromTerm = true
	return append(out, s), s.Res[0]
}

// digits are a value's two digits: its own where it is E's, a word's by its extension.
func (x *dexp) digits(out []Stmt, a V) ([]Stmt, V, V) {
	if x.isE(a) {
		d := x.dig[x.root(a)]
		return out, d[0], d[1]
	}
	u := func(out []Stmt, v V) ([]Stmt, V) {
		if x.f.Types[v] == core.U64Type {
			return out, v
		}
		return x.emit(out, Stmt{Op: OCall, Name: rowConv[[2]int{rowS, rowU}], Args: []V{v}, Res: []V{x.fresh(core.U64Type)}})
	}
	out, l := u(out, a)
	nat := x.f.Types[a] == core.U64Type || int(a) < len(x.fs) && !x.fs[a].v.lo.lt(ei(0)) && !x.fs[a].v.nlo
	var h V
	if nat {
		var z V
		out, z = x.emit(out, Stmt{Op: OConst, Lit: core.Int(0), Res: []V{x.fresh("int")}})
		out, h = u(out, z)
	} else {
		var k, s V
		out, k = x.emit(out, Stmt{Op: OConst, Lit: core.Int(63), Res: []V{x.fresh("int")}})
		out, s = x.emit(out, Stmt{Op: OShr, Args: []V{a, k}, Res: []V{x.fresh("int")}})
		out, h = u(out, s)
	}
	if PlantDoubleDigitsSwapped {
		return out, l, h
	}
	return out, h, l
}

// call inlines the theory's fn on args, its results res.
func (x *dexp) call(out []Stmt, fn string, args, res []V) []Stmt {
	callee, err := doubleCallee(x.tg, fn)
	if err != nil {
		x.err = fmt.Errorf("the double word's theory: %v", err)
		return out
	}
	n := len(out)
	out = inlineInto(x.f, out, callee, args, res, x.ren)
	// the theory's statements are its term's (FromTerm), decided under the site's facts and counted only if unproven
	var mark func(ss []Stmt)
	mark = func(ss []Stmt) {
		for i := range ss {
			ss[i].FromTerm = true
			for _, sub := range ss[i].Sub {
				mark(sub.Stmts)
			}
		}
	}
	mark(out[n:])
	return out
}

func (x *dexp) region(r *Region) error {
	if r == nil {
		return nil
	}
	var pis []Pi
	for _, pi := range r.Pis {
		if x.isE(pi.V) || x.isE(pi.Of) || x.isE(pi.Other) {
			continue // a π of E is its source, and a guard against E's value is the theory's order now
		}
		pis = append(pis, pi)
	}
	r.Pis = pis
	var out []Stmt
	for i := range r.Stmts {
		out = x.stmt(out, r.Stmts[i])
		if x.err != nil {
			return x.err
		}
	}
	// AN EXIT INTO A LOOP'S VARIABLES OF E gives each its digits
	if r.T == TContinue && len(x.loops) > 0 {
		ps := x.loops[len(x.loops)-1]
		var args []V
		for j, a := range r.Args {
			if j < len(ps) && x.dbl[ps[j]] {
				var h, l V
				out, h, l = x.digits(out, a)
				args = append(args, h, l)
				continue
			}
			args = append(args, a)
		}
		r.Args = args
	}
	r.Stmts = out
	if r.T == TBranch {
		if err := x.region(r.Then); err != nil {
			return err
		}
		return x.region(r.Else)
	}
	return nil
}

// breakArgs gives a loop's results of E their digits at its breaks.
func (x *dexp) breakArgs(r *Region, res []V) {
	if r == nil {
		return
	}
	if r.T == TBreak {
		var args []V
		out := r.Stmts
		for j, a := range r.Args {
			if j < len(res) && x.dbl[res[j]] {
				var h, l V
				out, h, l = x.digits(out, a)
				args = append(args, h, l)
				continue
			}
			args = append(args, a)
		}
		r.Stmts, r.Args = out, args
	}
	for i := range r.Stmts {
		if r.Stmts[i].Op != OLoop { // an inner loop's breaks are its own
			for _, sub := range r.Stmts[i].Sub {
				x.breakArgs(sub, res)
			}
		}
	}
	if r.T == TBranch {
		x.breakArgs(r.Then, res)
		x.breakArgs(r.Else, res)
	}
}

func (x *dexp) stmt(out []Stmt, s Stmt) []Stmt {
	switch {
	case s.Mode == MDouble:
		var args []V
		for _, a := range s.Args {
			var h, l V
			out, h, l = x.digits(out, a)
			args = append(args, h, l)
		}
		d := [2]V{x.fresh(core.U64Type), x.fresh(core.U64Type)}
		out = x.call(out, dexpOps[s.Op], args, d[:])
		return x.split(out, s.Res[0], d[0], d[1])
	case s.Op == OLoop && len(s.Sub) == 1:
		body := s.Sub[0]
		var params, inits []V
		for j, p := range body.Params {
			if x.dbl[p] {
				d := [2]V{x.fresh(core.U64Type), x.fresh(core.U64Type)}
				body.Stmts = x.split(body.Stmts, p, d[0], d[1])
				params = append(params, d[0], d[1])
				if j < len(s.Args) {
					var h, l V
					out, h, l = x.digits(out, s.Args[j])
					inits = append(inits, h, l)
				}
				continue
			}
			params = append(params, p)
			if j < len(s.Args) {
				inits = append(inits, s.Args[j])
			}
		}
		old := append([]V(nil), body.Params...)
		body.Params, s.Args = params, inits
		var res []V
		var after []Stmt
		for _, v := range s.Res {
			if x.dbl[v] {
				d := [2]V{x.fresh(core.U64Type), x.fresh(core.U64Type)}
				after = x.split(after, v, d[0], d[1])
				res = append(res, d[0], d[1])
				continue
			}
			res = append(res, v)
		}
		x.loops = append(x.loops, old)
		x.err = x.region(body)
		x.loops = x.loops[:len(x.loops)-1]
		// the breaks after the body, whose values' digits it made
		x.breakArgs(body, s.Res)
		s.Res = res
		return append(append(out, s), after...)
	case s.Name == "" && len(s.Res) == 1 && (s.Op == OAdd || s.Op == OSub || s.Op == OMul) && (x.isE(s.Args[0]) || x.isE(s.Args[1])):
		// READ BACK INTO A WORD: ℤ → ℤ/2⁶⁴ is a ring homomorphism, so the result is the low digits' own operation
		var ls []V
		for _, a := range s.Args {
			var l V
			out, _, l = x.digits(out, a)
			ls = append(ls, l)
		}
		if x.f.Types[s.Res[0]] == core.U64Type {
			return append(out, Stmt{Op: OCall, Name: intRows[rowU].ops[s.Op], Args: ls, Res: s.Res, Src: s.Src, FromTerm: true})
		}
		var u V
		out, u = x.emit(out, Stmt{Op: OCall, Name: intRows[rowU].ops[s.Op], Args: ls, Res: []V{x.fresh(core.U64Type)}})
		return append(out, Stmt{Op: OCall, Name: rowConv[[2]int{rowU, rowS}], Args: []V{u}, Res: s.Res, Src: s.Src, FromTerm: true})
	case s.Name == "" && len(s.Res) == 1 && (s.Op == ODiv || s.Op == ORem || s.Op == OMod) && x.isE(s.Args[0]):
		// A QUOTIENT OR REMAINDER BY 2^k: its low digit, the theory's shift or mask at k; a signed dividend's quotient raised
		// first (shrs), its truncated remainder signed (rems), and `mod` the low bits whatever the sign
		k, _ := x.pow2(s.Args[1])
		var h, l V
		out, h, l = x.digits(out, s.Args[0])
		_, nat := x.natural(s.Args[0])
		var fn string
		switch {
		case s.Op == ODiv && nat:
			fn = fmt.Sprintf("shrq~%d", k)
		case s.Op == ODiv:
			fn = fmt.Sprintf("shrs~%d", k)
		case s.Op == ORem && !nat:
			// a word read signed, the result's own
			return x.call(out, fmt.Sprintf("rems~%d", k), []V{h, l}, s.Res)
		default:
			fn = fmt.Sprintf("remp~%d", k)
		}
		if x.f.Types[s.Res[0]] == core.U64Type {
			return x.call(out, fn, []V{h, l}, s.Res)
		}
		u := x.fresh(core.U64Type)
		out = x.call(out, fn, []V{h, l}, []V{u})
		return append(out, Stmt{Op: OCall, Name: rowConv[[2]int{rowU, rowS}], Args: []V{u}, Res: s.Res, Src: s.Src, FromTerm: true})
	case s.Name == "" && len(s.Res) == 1 && s.Op.IsCmp() && (x.isE(s.Args[0]) || x.isE(s.Args[1])):
		a, b := s.Args[0], s.Args[1]
		out, ah, al := x.digits(out, a)
		out, bh, bl := x.digits(out, b)
		nat := func(v V) bool { r := x.root(v); return int(r) < len(x.fs) && !x.fs[r].v.nlo && !x.fs[r].v.lo.lt(ei(0)) }
		lt := "lts"
		if nat(a) && nat(b) {
			lt = "ltu"
		}
		// each relation by the theory's two: a < b, b < a, ¬(b < a), ¬(a < b), a = b, ¬(a = b)
		fn, args, neg := lt, []V{ah, al, bh, bl}, false
		switch s.Op {
		case OGt:
			args = []V{bh, bl, ah, al}
		case OLe:
			args, neg = []V{bh, bl, ah, al}, true
		case OGe:
			neg = true
		case OEq:
			fn = "eq"
		case ONe:
			fn, neg = "eq", true
		}
		if !neg {
			return x.call(out, fn, args, s.Res)
		}
		t := x.fresh("bool")
		out = x.call(out, fn, args, []V{t})
		yes, no := x.fresh("bool"), x.fresh("bool")
		then := &Region{Stmts: []Stmt{{Op: OConst, Lit: core.Bool(false), Res: []V{yes}, FromTerm: true}}, T: TYield, Args: []V{yes}}
		els := &Region{Stmts: []Stmt{{Op: OConst, Lit: core.Bool(true), Res: []V{no}, FromTerm: true}}, T: TYield, Args: []V{no}}
		return append(out, Stmt{Op: OIf, Args: []V{t}, Res: s.Res, Sub: []*Region{then, els}, Src: s.Src})
	}
	for _, sub := range s.Sub {
		if err := x.region(sub); err != nil {
			x.err = err
		}
	}
	return append(out, s)
}
