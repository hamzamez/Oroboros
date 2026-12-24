package ir

import (
	"regexp"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A HOST IS GIVEN THE ONE ZERO (numbers.md §6.3; the Go review of 2026-12-24, 1.2). d : doubles → F64 is onto and has one pair in its kernel, d(−0) = d(+0) = 0. The language's own operations respect it: a comparison and a sum of doubles give
// what depends on d(x) alone. A host's function need not, and a `pure` one was two functions: with z = round(F64, k*0) at k = −1, z == 0 and math.Signbit(z) was true where math.Signbit(0) is false, Atan2(z, −1) was −π, and Println wrote -0. So
// a number that leaves the language, to a host's call, a value of the host's own set, a function the host runs, or an exported result, is taken to its class's representative, s(x) = x + 0: IEEE 754 §6.3 has −0 + (+0) = +0 when rounding to
// nearest, and every other x is unchanged. No compiler may drop the sum, since x + 0 is not x at −0.
//
// It is written where the number leaves and not where one is made, since numbers leave less often than they are multiplied, and only where the value may be −0. That is a greatest fixed point over what makes them: −0 is no literal and no
// integer's double; a sum is −0 only of two −0s, a difference only of −0 and +0 (§6.3); a product or a quotient of two values that are ≥ 0, neither −0, is not, and a square is not. What a caller or a host gives may be.
//
// A table's elements are not taken so: a host that is lent a table of doubles sees each as it is held (not-built.md, one-zero).
func oneZero(tg *emit.Target, f *Func) {
	add := ""
	kind := map[string]string{}
	for _, r := range realizationsOf(tg) {
		switch t := r.term; {
		case t.Kind == core.KName:
			kind[r.prim] = "int"
		case t.Kids[1].Kind == core.KName && t.Kids[2].Kind == core.KName && len(r.params) == 2 && t.Kids[1].Name == r.params[0] && t.Kids[2].Name == r.params[1]:
			kind[r.prim] = t.Kids[0].Name
			if t.Kids[0].Name == "+" && add == "" {
				add = r.prim
			}
		default:
			kind[r.prim] = "other"
		}
	}
	if add == "" || PlantHostGivenTwoZeros {
		return
	}
	is64 := func(v V) bool { return v >= 0 && int(v) < len(f.Types) && f.Types[v] == core.F64Name }
	leaves := false
	// a number put in a table of the host's values, what a variadic is given
	boxes := func(s *Stmt) bool {
		x := core.ArrayElem(unbuffer(f.Types[s.Res[0]]))
		return x != "" && tg.IsEmptyInterface(x)
	}
	asks := func(s *Stmt) bool {
		if s.Op != OCall {
			return s.Op == OArray && boxes(s)
		}
		p := tg.Prims.At(s.Name)
		return kind[s.Name] == "" && !IsProgramFunc(tg, s.Name) && (!reRespects.MatchString(p.Form) || strings.Contains(p.Form, "/") && p.Where == nil)
	}
	from := map[V][]V{} // what flows into a variable or a result
	def := map[V]*Stmt{}
	into := func(res, args []V) {
		for k, a := range args {
			if k < len(res) && is64(res[k]) {
				from[res[k]] = append(from[res[k]], a)
			}
		}
	}
	var walk func(r *Region, brk, cont, yield []V, out bool, see func(r *Region, i int, k int))
	walk = func(r *Region, brk, cont, yield []V, out bool, see func(r *Region, i int, k int)) {
		if r == nil {
			return
		}
		for i := 0; i < len(r.Stmts); i++ {
			s := &r.Stmts[i]
			switch s.Op {
			case OLoop:
				walk(s.Sub[0], s.Res, s.Sub[0].Params, nil, false, see)
			case OFn:
				for _, sub := range s.Sub {
					walk(sub, nil, nil, nil, true, see)
				}
			case OIf:
				for _, sub := range s.Sub {
					walk(sub, brk, cont, s.Res, false, see)
				}
			default:
				for _, sub := range s.Sub {
					walk(sub, brk, cont, []V{}, false, see)
				}
			}
			if s = &r.Stmts[i]; asks(s) {
				n := len(r.Stmts)
				for k := range s.Args {
					if is64(r.Stmts[i+len(r.Stmts)-n].Args[k]) {
						see(r, i+len(r.Stmts)-n, k)
					}
				}
				i += len(r.Stmts) - n
			}
		}
		dest, gives := yield, out && r.T == TYield
		switch r.T {
		case TBreak:
			dest = brk
		case TContinue:
			dest = cont
		}
		for k, a := range r.Args { // out of a function, or into what is of the host's own set
			if is64(a) && (gives || k < len(dest) && !is64(dest[k])) {
				see(r, -1, k)
			}
		}
		walk(r.Then, brk, cont, yield, out, see)
		walk(r.Else, brk, cont, yield, out, see)
	}
	walk(f.Body, nil, nil, nil, !f.Internal, func(*Region, int, int) { leaves = true })
	if !leaves {
		return
	}
	var flows func(r *Region, brk, cont, yield []V)
	flows = func(r *Region, brk, cont, yield []V) {
		if r == nil {
			return
		}
		for _, p := range r.Pis {
			if is64(p.V) {
				from[p.V] = append(from[p.V], p.Of)
			}
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, v := range s.Res {
				if is64(v) {
					def[v] = s
				}
			}
			switch s.Op {
			case OLoop:
				into(s.Sub[0].Params, s.Args)
				flows(s.Sub[0], s.Res, s.Sub[0].Params, nil)
			case OIf:
				for _, sub := range s.Sub {
					flows(sub, brk, cont, s.Res)
				}
			default:
				for _, sub := range s.Sub {
					flows(sub, brk, cont, nil)
				}
			}
		}
		switch r.T {
		case TBreak:
			into(brk, r.Args)
		case TContinue:
			into(cont, r.Args)
		case TYield:
			into(yield, r.Args)
		}
		flows(r.Then, brk, cont, yield)
		flows(r.Else, brk, cont, yield)
	}
	flows(f.Body, nil, nil, nil)
	// the greatest sets closed under what makes them: never −0, and never below 0
	notNeg, natural := map[V]bool{}, map[V]bool{}
	for v := range f.Types {
		if is64(V(v)) && (def[V(v)] != nil || len(from[V(v)]) > 0) {
			notNeg[V(v)], natural[V(v)] = true, true
		}
	}
	same := func(a, b V) bool {
		for len(from[a]) == 1 {
			a = from[a][0]
		}
		for len(from[b]) == 1 {
			b = from[b][0]
		}
		return a == b
	}
	judge := func(v V) (one, up bool) {
		if len(from[v]) > 0 {
			one, up = true, true
			for _, a := range from[v] {
				one, up = one && notNeg[a], up && natural[a]
			}
			return one, up
		}
		s := def[v]
		switch s.Op {
		case OConst:
			return true, s.Lit != nil && s.Lit.Dec != nil && s.Lit.Dec.Rat().Sign() >= 0
		case OThe:
			return notNeg[s.Args[0]], natural[s.Args[0]]
		case OCall:
			if len(s.Args) == 1 && kind[s.Name] == "int" {
				return true, natType(f.Types[s.Args[0]])
			}
			if len(s.Args) == 0 && tg.Prims.At(s.Name).Pure { // a constant of the host's, Math.PI: no host writes one as −0
				return true, false
			}
			if len(s.Args) != 2 {
				return false, false
			}
			a, b := s.Args[0], s.Args[1]
			both := natural[a] && natural[b]
			switch kind[s.Name] {
			case "+":
				return notNeg[a] || notNeg[b], both
			case "-":
				return notNeg[a], false
			case "*":
				return both && notNeg[a] && notNeg[b] || same(a, b), both || same(a, b)
			case core.QuoName:
				return both && notNeg[a] && notNeg[b], both
			}
		}
		return false, false
	}
	for changed := true; changed; {
		changed = false
		for v := range notNeg {
			one, up := judge(v)
			if !one && notNeg[v] || !up && natural[v] {
				notNeg[v], natural[v], changed = one && notNeg[v], up && natural[v], true
			}
		}
	}
	zero := V(-1)
	made := map[*Region]map[V]V{}
	walk(f.Body, nil, nil, nil, !f.Internal, func(r *Region, i, k int) {
		args := r.Args
		at := len(r.Stmts)
		if i >= 0 {
			args, at = r.Stmts[i].Args, i
		}
		v := args[k]
		if notNeg[v] {
			return
		}
		if w, ok := made[r][v]; ok {
			args[k] = w
			return
		}
		fresh := func() V {
			return f.fresh(core.F64Name)
		}
		if zero < 0 {
			zero = fresh()
		}
		w := fresh()
		args[k] = w
		if made[r] == nil {
			made[r] = map[V]V{}
		}
		made[r][v] = w
		rest := append([]Stmt{{Op: OCall, Name: add, Res: []V{w}, Args: []V{v, zero}}}, r.Stmts[at:]...)
		r.Stmts = append(r.Stmts[:at:at], rest...)
	})
	if zero >= 0 {
		f.Body.Stmts = append([]Stmt{{Op: OConst, Lit: core.Decimal(core.DecOfFloat64(0)), Res: []V{zero}}}, f.Body.Stmts...)
		if !PlantZeroUnnumbered {
			Canonicalize(f) // what is printed is what the text says, in its numbers
		}
	}
}

// PlantZeroUnnumbered leaves the values it made at the end of the numbers, so the program and its text name every other by another (TestAValueMadeAfterTheDecisionIsNumbered).
var PlantZeroUnnumbered bool

// natType says an integer's type has no value below 0.
func natType(ty string) bool {
	lo, _, ok := core.IntRangeBig(ty)
	return ty == core.U64Type || ok && lo != nil && lo.Sign() >= 0
}

// reRespects is a host's own operator written between two holes, `%s < %s`. IEEE 754's on every host, and what it gives of two doubles is, but for the sign of a zero it gives, what it gives of the reals they are, a quotient's where its
// declaration has a divisor that is not 0: 1/−0 is −∞. That sign is kept where the result is of the host's own set, `go.f*(z, 1.0)`: whoever writes a host's operator by its name has the host's zeros (not-built.md, one-zero).
var reRespects = regexp.MustCompile(`^\(?%s (?:[-+*/<>]|[<>=!]=|[=!]==) %s\)?$`)

// PlantHostGivenTwoZeros gives a host a number as it is held, −0 and all, as before (TestAHostIsGivenOneZero).
var PlantHostGivenTwoZeros bool
