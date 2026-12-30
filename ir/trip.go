package ir

import (
	"math/big"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/tally"
)

// TRIP-BOUNDED PARAMETERS (docs/spec/ir.md §7). The interval of a counter a
// loop only ever advances is bounded by how many times the loop goes round,
// which intervals alone cannot see: the tokeniser's token count rises by at
// most one per iteration, and nothing else bounds it.
//
// THEOREM 1. If every execution of a loop takes at most B back edges, and
// every continue passes for parameter p a value whose difference from p lies
// in Δ (the join over the continues), then at every iteration
//
//	p ∈ [z.lo + B·min(Δ.lo, 0),  z.hi + B·max(Δ.hi, 0)]
//
// where z is p's initial interval. Proof: by induction on the number k ≤ B of
// back edges taken, p = z + a sum of k values in Δ, and a sum of k ≤ B values
// in Δ lies in [B·min(Δ.lo,0), B·max(Δ.hi,0)]. ∎
//
// THEOREM 2. B is bounded by any RANKING parameter r:
//   - increasing: Δ_r.lo ≥ 1 and r ≤ H at every continue (its fact there,
//     under the arm's guards) give B ≤ H − z.lo + 1, since before the k-th
//     back edge r ≥ z.lo + k − 1;
//   - decreasing: Δ_r.hi ≤ −1 and r ≥ L at every continue give
//     B ≤ z.hi − L + 1;
//   - geometric: every continue passes r / c for a literal c ≥ 2, and r ≥ 1 at
//     every continue, give B ≤ ⌊log_c z.hi⌋ + 1, since r_k ≤ z.hi / cᵏ and
//     r_k ≥ 1 is needed to go round again. ∎
//
// The step Δ is computed symbolically (delta). This is the IR's form of the
// term analysis's trip counts and loop monotonicity (emit/bound.go,
// emit/monotone.go).

// rankBound is Theorem 2's bound from one parameter, increasing or
// decreasing: z its initial interval, pre its fact at the continues, step its
// Δ. ok is false when the parameter does not rank the loop.
func rankBound(z, pre, step iv) (*big.Int, bool) {
	if z.bot || pre.bot || step.bot {
		return nil, false
	}
	one := big.NewInt(1)
	switch {
	case !step.nlo && step.lo.sign() > 0 && !pre.phi && !z.nlo:
		b := new(big.Int).Sub(pre.hi.big(), z.lo.big())
		return nonNeg(b.Add(b, one)), true
	case !step.phi && step.hi.sign() < 0 && !pre.nlo && !z.phi:
		b := new(big.Int).Sub(z.hi.big(), pre.lo.big())
		return nonNeg(b.Add(b, one)), true
	}
	return nil, false
}

// geoBound is Theorem 2's geometric bound: r divided by c ≥ 2 at every
// continue, r ≥ 1 there, and r starting in z.
func geoBound(z, pre iv, c int64) (*big.Int, bool) {
	if c < 2 || z.bot || pre.bot || pre.nlo || pre.lo.sign() <= 0 || z.phi || z.hi.sign() <= 0 {
		return nil, false
	}
	return big.NewInt(floorLog(z.hi.big(), c) + 1), true
}

func nonNeg(b *big.Int) *big.Int {
	if b.Sign() < 0 {
		return new(big.Int)
	}
	return b
}

// tripInterval is Theorem 1's interval for a parameter starting in z and
// stepping by Δ = step on each of at most b back edges. An end it cannot
// bound, or that leaves E, is infinite.
//
// b = nil is B = ∞, which is still an argument: a side whose step is zero
// (Δ.lo ≥ 0 below, Δ.hi ≤ 0 above) stays at its initial end on every
// iteration, because the induction step p_{k+1} ≥ p_k (or ≤) needs no count.
// It is what bounds a buffer that is only ever given fresh values, in a loop
// no parameter ranks.
func tripInterval(z, step iv, b *big.Int) iv {
	out := iv{nlo: true, phi: true}
	if z.bot || step.bot {
		return out
	}
	if b == nil {
		if !step.nlo && step.lo.sign() >= 0 && !z.nlo {
			out.lo, out.nlo = z.lo, false
		}
		if !step.phi && step.hi.sign() <= 0 && !z.phi {
			out.hi, out.phi = z.hi, false
		}
		return out.norm()
	}
	if !step.nlo && !z.nlo {
		lo := new(big.Int).Mul(b, minE(step.lo, ep{}).big())
		if v, ok := fromBig(lo.Add(lo, z.lo.big())); ok {
			out.lo, out.nlo = v, false
		}
	}
	if !step.phi && !z.phi {
		hi := new(big.Int).Mul(b, maxE(step.hi, ep{}).big())
		if v, ok := fromBig(hi.Add(hi, z.hi.big())); ok {
			out.hi, out.phi = v, false
		}
	}
	return out.norm()
}

// tripRefine meets each parameter's post-fixpoint fact with Theorem 1's
// interval, using the least bound any parameter gives by Theorem 2. It reports
// whether anything tightened.
func (a *intervals) tripRefine(s *Stmt, init, cur []fact, lc *exitFacts) bool {
	body := s.Sub[0]
	conts := exitsOf(body, TContinue)
	if len(conts) == 0 || !lc.hasPre || len(init) != len(body.Params) || len(lc.pre) != len(body.Params) {
		return false
	}
	steps := make([]iv, len(body.Params))
	for j := range steps {
		steps[j] = ivBot
	}
	for _, cr := range exitRegions(body, TContinue) {
		rec, taken := lc.at[cr]
		if !taken {
			continue // a dead arm's continue is never taken: it adds no step
		}
		undo := a.atContinue(body.Params, rec[1])
		for j, q := range body.Params {
			// Two sound bounds on v − p at this continue, met: the symbolic
			// step, and the difference of the two facts there, each under
			// this arm's guards. The second is what a reset to a literal has:
			// `(again 0 …)` under v ∈ [1, 9] steps by [−9, −1].
			steps[j] = joinIV(steps[j], meetIV(a.delta(cr.Args[j], q, 4), subIV(rec[0][j].v, rec[1][j].v)))
		}
		undo()
	}
	var best *big.Int
	consider := func(b *big.Int, ok bool) {
		if ok && (best == nil || b.Cmp(best) < 0) {
			best = b
		}
	}
	for j, q := range body.Params {
		consider(rankBound(init[j].v, lc.pre[j].v, steps[j]))
		if c, ok := a.geometric(conts, j, q); ok {
			consider(geoBound(init[j].v, lc.pre[j].v, c))
		}
	}
	// best stays nil when no parameter ranks the loop: B = ∞ (tripInterval).
	a.trips[s] = best
	refined := false
	for j, q := range body.Params {
		if m := meetIV(cur[j].v, tripInterval(init[j].v, steps[j], best)); m != cur[j].v {
			cur[j].v = m
			refined = true
		}
		if cur[j].hasEl && init[j].hasEl {
			if m := meetIV(cur[j].el, a.elemInterval(conts, j, q, init[j].el, best)); m != cur[j].el {
				cur[j].el = m
				refined = true
			}
		}
	}
	if a.pairRefine(body, init, cur, lc, best) {
		refined = true
	}
	if !PlantNoProductBound {
		for j := range body.Params {
			if m := meetIV(cur[j].v, a.productInterval(body, init, steps, lc, j, best)); m != cur[j].v {
				cur[j].v = m
				refined = true
			}
		}
	}
	return refined
}

// THEOREM 3, A PRODUCT ALONG A LOOP (ADR 0179). If p ≥ 0 at entry and every
// continue passes for p either p itself or p · f with f ≥ 0, then after k ≤ B
// back edges
//
//	p_k ≤ z.hi · Π_{i<k} uᵢ,    uᵢ ≥ the factor at the i-th back edge,
//
// and the head's fact is the greatest of these over k ≤ B (a factor may be 0),
// by induction, each factor and p being non-negative so a product of upper
// bounds bounds the product; and p_k ≥ z.lo when every factor is at least 1
// (p never falls), p_k ≥ 0 otherwise. uᵢ is the factor's fact at its continue,
// F, the geometric bound z.hi · F^B; and where the factor is a loop parameter
// q that steps by at most d ≥ 0, uᵢ = min(q₀.hi + i·d, F), Theorem 1 at the
// i-th edge: acc · i over i = 2, 3, … is then the exact product of an
// arithmetic progression, 50!, 40! or 200!, where F^B is 50⁴⁹, 40³⁹ or 200¹⁹⁹.
//
// AND HORNER'S RECURRENCE, p · f + g with g ≥ 0: M_{i+1} = max over the continues of M_i·uᵢ + G, G the
// addend's fact at its continue, bounds p_{i+1} by the same induction, since x ↦ x·u + G is
// monotone. It is what reading a numeral in a base is, v · b + d: four digits in base 60 from 0 are
// at most 60⁴ − 1. With F ≥ 1 and past 2¹⁶ edges, M_B ≤ (z.hi + B·G) · F^B.
// The product is computed exactly; past 2^(2²⁰) bits, or with B unbounded and
// some uᵢ > 1, the upper end is ∞.
func (a *intervals) productInterval(body *Region, init []fact, steps []iv, lc *exitFacts, j int, best *big.Int) iv {
	z := init[j].v
	if z.bot || z.nlo || z.phi || z.lo.sign() < 0 {
		return ivTop
	}
	p := body.Params[j]
	// per continue: a factor, its fact there, and the parameter it is, if any
	type factor struct {
		f   iv
		par int      // index of the loop parameter the factor is, or −1
		add *big.Int // the addend's greatest value, 0 where there is none
	}
	var fs []factor
	for _, cr := range exitRegions(body, TContinue) {
		rec, taken := lc.at[cr]
		if !taken {
			continue
		}
		arg := cr.Args[j]
		if a.pl(arg) == a.pl(p) {
			fs = append(fs, factor{f: exactIV(1), par: -1, add: new(big.Int)})
			continue
		}
		d := a.def[arg]
		for d != nil && d.Op == OThe && len(d.Args) == 1 {
			arg = d.Args[0]
			d = a.def[arg]
		}
		by, fv, rest, side, ok := a.horner(arg, p)
		if !ok {
			return ivTop
		}
		undo := a.atContinue(body.Params, rec[1])
		giv := rest.eval(a)
		if side >= 0 {
			giv = meetIV(giv, a.fs[side].v)
		}
		undo()
		if giv.bot {
			continue
		}
		if giv.nlo || giv.lo.sign() < 0 || giv.phi {
			return ivTop
		}
		add := giv.hi.big()
		fiv, par := by, -1
		if fv >= 0 {
			undo = a.atContinue(body.Params, rec[1])
			fiv = a.fs[fv].v
			for k, q := range body.Params {
				if a.pl(q) == a.pl(fv) {
					par = k
					fiv = meetIV(fiv, rec[1][k].v)
				}
			}
			undo()
		}
		if fiv.bot {
			continue
		}
		if fiv.nlo || fiv.lo.sign() < 0 {
			return ivTop
		}
		fs = append(fs, factor{f: fiv, par: par, add: add})
	}
	if len(fs) == 0 {
		return ivTop
	}
	out := iv{lo: ep{}, phi: true}
	grows, rises := false, true
	for _, f := range fs {
		if f.f.lo.big().Cmp(big.NewInt(1)) < 0 {
			rises = false
		}
		if f.f.phi || f.f.hi.big().Cmp(big.NewInt(1)) > 0 || f.add.Sign() > 0 {
			grows = true
		}
	}
	if rises {
		out.lo = z.lo
	}
	if !grows {
		out.hi, out.phi = z.hi, false
		return out.norm()
	}
	if best == nil {
		return out.norm()
	}
	// uᵢ: the largest factor's bound at the i-th edge over every continue
	bound := func(i int64) *big.Int {
		var u *big.Int
		for _, f := range fs {
			var ui *big.Int
			if !f.f.phi {
				ui = f.f.hi.big()
			}
			if f.par >= 0 {
				q0, st := init[f.par].v, steps[f.par]
				if !q0.phi && !st.phi && st.hi.sign() >= 0 {
					c := new(big.Int).Mul(big.NewInt(i), st.hi.big())
					c.Add(c, q0.hi.big())
					if ui == nil || c.Cmp(ui) < 0 {
						ui = c
					}
				}
			}
			if ui == nil {
				return nil
			}
			if u == nil || ui.Cmp(u) > 0 {
				u = ui
			}
		}
		return u
	}
	most := new(big.Int) // the greatest addend of any continue
	stepping := false    // whether a factor's bound is another at each edge
	for _, f := range fs {
		stepping = stepping || f.par >= 0
		if f.add.Cmp(most) > 0 {
			most = f.add
		}
	}
	prod := z.hi.big()
	if !best.IsInt64() || best.Int64() > 1<<16 {
		// past 2¹⁶ edges, the geometric bound F^B alone
		// every uᵢ is at most the last one, a parameter's bound rising with i: the first is the
		// least, and z.hi · u₀^B bounded 70000! by 1 (PlantFirstFactorIsTheLargest)
		u := (*big.Int)(nil)
		if best.IsInt64() && best.Sign() > 0 {
			u = bound(best.Int64() - 1)
		}
		if PlantFirstFactorIsTheLargest {
			u = bound(0)
		}
		if u == nil || powBits(u.BitLen(), best).Cmp(big.NewInt(endCap)) >= 0 || !best.IsInt64() {
			return out.norm()
		}
		if u.Sign() == 0 {
			u = big.NewInt(1) // the entry's value is the head's too
		}
		prod = new(big.Int).Add(prod, new(big.Int).Mul(most, best))
		prod.Mul(prod, new(big.Int).Exp(u, best, nil))
	} else if u := bound(0); u != nil && !stepping && !PlantLastProductIsTheLargest {
		at, ok := afterEdges(prod, u, most, best.Int64())
		if !ok {
			return out.norm()
		}
		prod = at
	} else {
		for i := int64(0); i < best.Int64(); i++ {
			u := bound(i)
			if u == nil {
				return out.norm()
			}
			// THE FACT IS THE HEAD'S AT EVERY k ≤ B, so it is the greatest of the products and not
			// the last: a factor that is 0 takes the last to 0 and leaves z at the entry
			if next := new(big.Int).Add(new(big.Int).Mul(prod, u), most); PlantLastProductIsTheLargest || next.Cmp(prod) > 0 {
				prod = next
			}
			if prod.BitLen() >= endCap {
				return out.norm()
			}
		}
	}
	if v, ok := fromBig(prod); ok {
		out.hi, out.phi = v, false
	}
	return out.norm()
}

// PlantAddendOfTheLastEdge counts the addend of the last edge alone (TestAProductAlongALoopIsItsClosedForm).
var PlantAddendOfTheLastEdge bool

// afterEdges is the greatest of M₀ … M_B, M₀ = z and M_{i+1} = max(M_i, M_i·u + g), of one factor u and one addend g, all in ℕ: where u ≥ 1 it is the last, z·u^B + g·(u^B − 1)/(u − 1), and where u = 0 the greater of
// z and g. It is log B squarings, where the edges are B products of a number that grows at each: a hash of 65,536 bytes was a fifth of its program's compile (nearfirst-2026-12-27). False where it has endCap bits or more.
func afterEdges(z, u, g *big.Int, b int64) (*big.Int, bool) {
	one := big.NewInt(1)
	out := new(big.Int)
	switch {
	case b <= 0 || z.Sign() == 0 && g.Sign() == 0:
		out.Set(z)
	case u.Sign() == 0:
		if out.Set(z); g.Cmp(z) > 0 {
			out.Set(g)
		}
	case u.Cmp(one) == 0:
		out.Add(z, out.Mul(g, big.NewInt(b)))
	default:
		if least := new(big.Int).Mul(big.NewInt(int64(u.BitLen()-1)), big.NewInt(b-1)); least.Cmp(big.NewInt(endCap)) >= 0 { // u^(B−1) ≤ M_B has more
			return nil, false
		}
		pow := new(big.Int).Exp(u, big.NewInt(b), nil)
		sum := new(big.Int).Sub(pow, one)
		if sum.Mul(sum.Quo(sum, new(big.Int).Sub(u, one)), g); PlantAddendOfTheLastEdge {
			sum = g
		}
		out.Add(out.Mul(z, pow), sum)
	}
	return out, out.BitLen() < endCap
}

// horner reads a value as p · f + rest, off its linear form, so that where the sum's
// parentheses stand is nothing to it: `10 * n + b[i] - 48` is (10·n + b[i]) − 48, and was no
// step of Horner's, where `10 * n + (b[i] - 48)` was one (PlantHornerByShape). f is a constant, by, or a
// value, fv, which is −1 for a constant; side is a term of the sum that is the whole rest,
// whose own fact may say more than its form, and −1 where there is none.
func (a *intervals) horner(arg, p V) (by iv, fv V, rest lform, side V, ok bool) {
	form, pp := a.linForm(arg, 8), a.pl(p)
	fv, side = -1, -1
	at := V(-1) // the atom that is p's product, or p
	if c := form.terms[pp]; c != nil && c.Sign() > 0 {
		e, fits := fromBig(c)
		if !fits {
			return by, fv, rest, side, false
		}
		by, at = iv{lo: e, hi: e}, pp
	} else {
		for v, c := range form.terms {
			d := a.def[v]
			if d == nil || d.Op != OMul || d.Name != "" || len(d.Args) != 2 || c.Cmp(big.NewInt(1)) != 0 {
				continue
			}
			for k := range d.Args {
				if a.pl(d.Args[k]) == pp && (at < 0 || v < at) { // the least, so that the answer is one whatever order the map is read in
					fv, at = d.Args[1-k], v
				}
			}
		}
	}
	if at < 0 {
		return by, fv, rest, side, false
	}
	rest = lform{terms: map[V]*big.Int{}, names: form.names, k: form.k}
	for v, c := range form.terms {
		if v != at {
			rest.terms[v] = c
		}
	}
	if PlantNoHornerBound && !rest.is(lform{k: exactIV(0)}) {
		return by, fv, rest, side, false
	}
	if d := a.def[arg]; d != nil && d.Op == OAdd && len(d.Args) == 2 {
		for _, m := range d.Args {
			if rest.is(a.linForm(m, 7)) {
				side = m
			}
		}
	} else if PlantHornerByShape && d != nil && d.Op == OSub {
		return by, fv, rest, side, false
	}
	return by, fv, rest, side, true
}

// PlantHornerByShape reads no step of Horner's in a difference (TestANumeralInABase).
var PlantHornerByShape bool

// PlantFirstFactorIsTheLargest and PlantLastProductIsTheLargest are Theorem 3 as it was built: the
// factorial in 0..1 over 0..70000, and a product by a counter from 0 in 0..0, each accepted
// (TestAProductsBoundHoldsAtEveryIteration).
var PlantFirstFactorIsTheLargest, PlantLastProductIsTheLargest bool

// PlantNoHornerBound bounds no p · f + g along a loop: a numeral read in a base is then unbounded
// above (TestANumeralInABase).
var PlantNoHornerBound bool

// PlantNoProductBound bounds no product along a loop: `fact`'s acc · i is then
// unbounded above, and its claim 0..2^300 refused (TestAProductAlongALoopIsBounded).
var PlantNoProductBound bool

// THEOREM 1 ON A DIFFERENCE. φ = p − q is a function of the parameters, so
// Theorem 1 applies to it as to a parameter: φ ∈ [φ₀.lo + B·min(Δφ.lo, 0),
// φ₀.hi + B·max(Δφ.hi, 0)], where φ₀ = z_p − z_q and Δφ is the join over the
// continues of (p′ − p) − (q′ − q). Then p = φ + q gives p ∈ φ + fact(q).
//
// The step is computed on LINEAR FORMS (linForm), so atoms cancel before any
// interval is taken: jsonfmt's scanner continue has n′ = n + pad + (ni − i)
// and i′ = ni, so (n′ − n) − (i′ − i) = pad, where interval arithmetic would
// see pad + [−65536, 65536] − [1, 65536]. It is the relational counter the term
// analysis had: n ≤ i + 128·B, where the parameter alone gave n ≤ 65663·B.
// Each atom left after cancelling is evaluated by its fact at that continue,
// which is sound; the rest is ℤ's arithmetic on the forms.
func (a *intervals) pairRefine(body *Region, init, cur []fact, lc *exitFacts, best *big.Int) bool {
	var taken []*Region
	for _, cr := range exitRegions(body, TContinue) {
		if _, ok := lc.at[cr]; ok {
			taken = append(taken, cr)
		}
	}
	if len(taken) == 0 {
		return false
	}
	ps := body.Params
	n := len(ps)
	// the steps of every pair, back edge by back edge: what is known at one is set up once for it, and each argument has one form there. Set up for each pair, it was a seventh of the compile of a grammar's program (modular-2026-12-26)
	step, asked := make([]iv, n*n), make([]bool, n*n)
	for j := range ps {
		for k := range ps {
			step[j*n+k] = ivBot
			// a difference unbounded both ways at entry is so at every turn
			asked[j*n+k] = j != k && !init[j].hasEl && !init[k].hasEl && subIV(init[j].v, init[k].v) != ivTop
		}
	}
	forms := make([]lform, n)
	for _, cr := range taken {
		undo := a.atContinue(ps, lc.at[cr][1])
		for j, v := range cr.Args {
			forms[j] = a.linForm(v, 6)
			forms[j].add(a.pl(ps[j]), big.NewInt(-1))
		}
		for i := range step {
			if asked[i] {
				step[i] = joinIV(step[i], forms[i/n].sub(forms[i%n]).eval(a))
			}
		}
		undo()
	}
	refined := false
	for j := range ps {
		for k := range ps {
			if !asked[j*n+k] || step[j*n+k].bot {
				continue
			}
			phi := tripInterval(subIV(init[j].v, init[k].v), step[j*n+k], best)
			if m := meetIV(cur[j].v, addIV(phi, cur[k].v)); m != cur[j].v {
				cur[j].v = m
				refined = true
			}
		}
	}
	return refined
}

// lform is Σ cₐ·a + k: an integer-coefficient combination of atoms (values,
// by their π-source) plus an interval constant. The coefficients are ℤ's: held in 64
// bits, k · 2³⁰ · 2³⁰ · 2³⁰ was 0 · k, and a loop that adds it was believed never to
// grow (PlantFormWraps). An atom is cancelled by its source and known by its names: `b[i]`
// under `48 <= b[i]` is a π of the read, and what the guard says is the π's (names).
type lform struct {
	terms map[V]*big.Int
	names map[V][]V
	k     iv
}

// named adds m's names of atoms to l's.
func (l *lform) named(m lform) {
	for v, ns := range m.names {
		for _, n := range ns {
			if !slices.Contains(l.names[v], n) {
				if l.names == nil {
					l.names = map[V][]V{}
				}
				l.names[v] = append(l.names[v][:len(l.names[v]):len(l.names[v])], n)
			}
		}
	}
}

// PlantAtomsUnnamed knows an atom by its source alone, as it was (TestANumeralInABase).
var PlantAtomsUnnamed bool

// PlantFormWraps holds a linear form's coefficients in 64 bits, as they were (TestAFormsCoefficientIsAnInteger).
var PlantFormWraps bool

func (l *lform) add(v V, c *big.Int) {
	n := new(big.Int).Set(c)
	if o := l.terms[v]; o != nil {
		n.Add(n, o)
	}
	if PlantFormWraps {
		n.SetInt64(int64(new(big.Int).And(n, new(big.Int).SetUint64(1<<64-1)).Uint64()))
	}
	l.terms[v] = n
}

func (l lform) sub(m lform) lform {
	out := lform{terms: map[V]*big.Int{}, k: subIV(l.k, m.k)}
	for v, c := range l.terms {
		out.add(v, c)
	}
	for v, c := range m.terms {
		out.add(v, new(big.Int).Neg(c))
	}
	out.named(l)
	out.named(m)
	return out
}

// is: the two forms are one, so their values are equal.
func (l lform) is(m lform) bool {
	d := l.sub(m)
	for _, c := range d.terms {
		if c.Sign() != 0 {
			return false
		}
	}
	return !d.k.bot && !d.k.nlo && !d.k.phi && d.k.lo.sign() == 0 && d.k.hi.sign() == 0
}

// eval is the form's interval: each atom with a nonzero coefficient by its
// fact, times the coefficient.
func (l lform) eval(a *intervals) iv {
	out := l.k
	for v, c := range l.terms {
		if c.Sign() == 0 {
			continue
		}
		e, ok := fromBig(c)
		if !ok {
			return ivTop
		}
		of := a.fs[v].v
		for _, n := range l.names[v] {
			of = meetIV(of, a.fs[n].v)
		}
		out = addIV(out, mulIV(iv{lo: e, hi: e}, of))
	}
	return out
}

// linForm reads a value as a lform form: a literal is a constant, `+` and
// `−` combine forms, `·` by a literal scales one, and anything else (a
// parameter, a loop's result, a read, a promoted host operation outside the
// word) is an atom. Depth bounds the walk; past it the value is an atom too,
// which is exact, only less cancelling.
func (a *intervals) linForm(v V, depth int) lform {
	atom := lform{terms: map[V]*big.Int{a.pl(v): big.NewInt(1)}, k: exactIV(0)}
	if u := a.pl(v); u != v && !PlantAtomsUnnamed {
		atom.names = map[V][]V{u: {v}}
	}
	d := a.def[v]
	if depth < 0 || d == nil || (d.Name != "" && d.Op.IsArith() && !a.inWord(a.fs[v].v)) {
		return atom
	}
	switch d.Op {
	case OConst:
		if c, ok := a.constOf(v); ok {
			return lform{terms: map[V]*big.Int{}, k: exactIV(c)}
		}
	case OAdd, OSub:
		x, y := a.linForm(d.Args[0], depth-1), a.linForm(d.Args[1], depth-1)
		if d.Op == OAdd {
			y = lform{terms: map[V]*big.Int{}, k: exactIV(0)}.sub(y)
		}
		return x.sub(y)
	case OMul:
		for _, pr := range [][2]V{{d.Args[0], d.Args[1]}, {d.Args[1], d.Args[0]}} {
			if c, ok := a.constOf(pr[1]); ok && c > -1<<31 && c < 1<<31 {
				x := a.linForm(pr[0], depth-1)
				out := lform{terms: map[V]*big.Int{}, k: mulIV(exactIV(c), x.k)}
				for u, cu := range x.terms {
					out.add(u, new(big.Int).Mul(cu, big.NewInt(c)))
				}
				out.named(x)
				return out
			}
		}
	}
	return atom
}

// THEOREM 3 (bounded increments; smashfd-2026-09-16's, on the IR). Let a
// loop take at most B back edges, and let buffer parameter p's cells start in
// z. Suppose every continue passes for p a chain of stores into p itself, and
// each stored value w satisfies, on each side, either
//   - w ≤ Zhi (a FRESH value), or
//   - w − e ≤ Δhi for some read e of p (an INCREMENT of a cell),
//
// and symmetrically below. Then every cell of p lies in
//
//	[min(z.lo, Zlo) + B·min(Δlo, 0),  max(z.hi, Zhi) + B·max(Δhi, 0)].
//
// Proof. Let M_k bound p's cells after k back edges. A read e of p is a cell
// of p at the iteration's start, so e ≤ M_k, and every store of the
// iteration writes at most max(M_k + Δhi, Zhi): a cell after it is untouched
// (≤ M_k) or stored. So M_{k+1} ≤ max(M_k + max(Δhi,0), Zhi), and by
// induction M_k ≤ max(z.hi, Zhi) + k·max(Δhi,0) with k ≤ B. Below is the
// mirror. ∎
//
// A MAP IS THE SAME (ADR 0189 item 7): its cells are its values, an insert a store, a read's
// payload a read, 0 where the key is absent (the sum's section), so 0 joins the fresh ends.
//
// A VALUE IS IN GENERAL BOTH: `(some(n) -> n; none -> 0) + 1` is at most max(e + 1, 1), so
// each stored w is taken as w ≤ max(F, e + δ) (extreme), the max-plus form of which a fresh
// value (δ = −∞) and an increment (F = −∞) are the ends. The induction is the one above.
//
// Where the reads are of p, the iteration's start, the bound is the iteration's
// MAX increment, not a sum of them, which is where it is sharper than the term
// theorem's T·s; of a table the chain has already stored into, and through an
// inner loop, it is their sum (growth). A chain that passes anything else for p (a
// host call) gives no bound.
func (a *intervals) elemInterval(conts [][]V, j int, p V, z iv, b *big.Int) iv {
	g := noGrowth
	for _, c := range conts {
		one, ok := a.grows(c[j], a.pl(p), 8)
		if !ok {
			return ivTop
		}
		g = g.or(one)
	}
	lo, hi := joinIV(z, g.lo), joinIV(z, g.hi)
	if p >= 0 && int(p) < len(a.f.Types) && strings.HasPrefix(a.f.Types[p], "map ") {
		lo, hi = joinIV(lo, exactIV(0)), joinIV(hi, exactIV(0)) // an absent key's payload
	}
	return tripInterval(iv{lo: lo.lo, nlo: lo.nlo, hi: hi.hi, phi: hi.phi}, g.step, b)
}

// growth bounds the cells of a table that was stored into by those of the table it was, M: each is at most max(M, F) + S, F the upper end of hi, the fresh values', and S of step, at least 0. Below is the mirror, of lo's lower end and step's.
//
// THEOREM 3 COMPOSES (ascribed-2026-12-26). A store of w ≤ max(F′, e + δ), e a read of the first table, gives (max(F, F′), max(S, δ⁺)), as in the theorem; where e is a read of the table stored into, so of one already bounded, (max(F, F′), S + δ⁺). A choice has the larger of each arm's. AN INNER LOOP whose variable starts at a table bounded
// by (F, S), takes at most B back edges, each of them (F₁, S₁) of that variable, and breaks at (F₂, S₂) of it, gives (max(F, F₁, F₂), S + B·S₁ + S₂), by the theorem for the inner loop. So a cell a loop in a loop counts in grows by at most the product of their trips.
type growth struct{ lo, hi, step iv }

var noGrowth = growth{ivBot, ivBot, exactIV(0)}

func (g growth) or(h growth) growth {
	return growth{joinIV(g.lo, h.lo), joinIV(g.hi, h.hi), joinIV(g.step, h.step)}
}

func (g growth) then(h growth) growth {
	return growth{joinIV(g.lo, h.lo), joinIV(g.hi, h.hi), addIV(g.step, h.step)}
}

// ofStore bounds a value stored by the reads base accepts, a fresh value, an increment, or both (extreme).
func (a *intervals) ofStore(w V, base func(V) bool) (growth, bool) {
	g := noGrowth
	f, d := a.fs[w].v, a.deltaFrom(w, base, 4)
	if f.bot {
		return g, true
	}
	switch {
	case !f.phi:
		g.hi = iv{lo: f.hi, hi: f.hi}
	case !d.phi && !d.bot:
		g.step.hi = maxE(g.step.hi, d.hi)
	default:
		e, ok := a.extreme(w, base, 6, true)
		if !ok || PlantElemFreshOrStep {
			return g, false
		}
		if e.hasF {
			g.hi = iv{lo: e.fresh, hi: e.fresh}
		}
		if e.hasS {
			g.step.hi = maxE(g.step.hi, e.step)
		}
	}
	switch {
	case !f.nlo:
		g.lo = iv{lo: f.lo, hi: f.lo}
	case !d.nlo && !d.bot:
		g.step.lo = minE(g.step.lo, d.lo)
	default:
		e, ok := a.extreme(w, base, 6, false)
		if !ok || PlantElemFreshOrStep {
			return g, false
		}
		if e.hasF {
			g.lo = iv{lo: e.fresh, hi: e.fresh}
		}
		if e.hasS {
			g.step.lo = minE(g.step.lo, e.step)
		}
	}
	return g, true
}

// PlantMapElemUnread reads no map's read as a read of its cells, and PlantElemFreshOrStep
// takes a stored value as fresh or as an increment and never as both: a count kept in a map
// is then refused (TestACountKeptInAMapIsBounded).
var PlantMapElemUnread, PlantElemFreshOrStep bool

// maxPlus is a bound max(fresh, e + step) above a value, or the mirror below one, each part
// there or not.
type maxPlus struct {
	fresh, step ep
	hasF, hasS  bool
}

// extreme bounds v above (up) or below by a fresh value and by e + δ, e a read the predicate
// accepts: a read by itself, an `if` by the join of its arms', a sum with a value bounded on
// that side by both parts moved, and anything else by its own fact.
func (a *intervals) extreme(v V, base func(V) bool, depth int, up bool) (maxPlus, bool) {
	if v < 0 || int(v) >= len(a.fs) {
		return maxPlus{}, false
	}
	f := a.fs[v].v
	if f.bot {
		return maxPlus{}, true
	}
	// end is a fact's on this side, or on the other
	end := func(x iv, up bool) (ep, bool) {
		if up {
			return x.hi, !x.phi
		}
		return x.lo, !x.nlo
	}
	pick := func(x, y ep) ep {
		if up {
			return maxE(x, y)
		}
		return minE(x, y)
	}
	if base(v) {
		return maxPlus{step: ep{}, hasS: true}, true
	}
	if e, ok := end(f, up); ok {
		return maxPlus{fresh: e, hasF: true}, true
	}
	d := a.def[v]
	if d == nil || depth < 0 || d.Name != "" {
		return maxPlus{}, false
	}
	shift := func(m maxPlus, by ep) (maxPlus, bool) {
		sum := func(x ep, there bool) (ep, bool) {
			if !there {
				return x, true
			}
			return x.add(by)
		}
		var ok1, ok2 bool
		m.fresh, ok1 = sum(m.fresh, m.hasF)
		m.step, ok2 = sum(m.step, m.hasS)
		return m, ok1 && ok2
	}
	switch d.Op {
	case OThe:
		if len(d.Args) == 1 {
			return a.extreme(d.Args[0], base, depth-1, up)
		}
	case OIf:
		k := resIndex(d, v)
		var out maxPlus
		a.intoArms(d)
		for _, arm := range d.Sub {
			for _, y := range exitsOf(arm, TYield) {
				if k >= len(y) {
					return maxPlus{}, false
				}
				m, ok := a.extreme(y[k], base, depth-1, up)
				if !ok {
					return maxPlus{}, false
				}
				if m.hasF {
					if !out.hasF {
						out.fresh = m.fresh
					}
					out.fresh, out.hasF = pick(out.fresh, m.fresh), true
				}
				if m.hasS {
					if !out.hasS {
						out.step = m.step
					}
					out.step, out.hasS = pick(out.step, m.step), true
				}
			}
		}
		return out, true
	case OAdd:
		for _, o := range [][2]V{{d.Args[0], d.Args[1]}, {d.Args[1], d.Args[0]}} {
			if by, ok := end(a.fs[o[1]].v, up); ok {
				if m, ok := a.extreme(o[0], base, depth-1, up); ok {
					return shift(m, by)
				}
			}
		}
	case OSub:
		if by, ok := end(a.fs[d.Args[1]].v, !up); ok {
			if m, ok := a.extreme(d.Args[0], base, depth-1, up); ok {
				return shift(m, by.neg())
			}
		}
	}
	return maxPlus{}, false
}

// readsOf is whether a value is a read of the table t.
func (a *intervals) readsOf(t V) func(V) bool {
	return func(x V) bool {
		d := a.def[x]
		return d != nil && (d.Op == OIndex ||
			d.Op == ORead && len(d.Res) > 1 && d.Res[0] != x && !PlantMapElemUnread) && a.pl(d.Args[0]) == t
	}
}

// grows walks a table v back to the table pp through stores, the arms of an `if`, `restrict` and the loops between, and bounds its cells by pp's (growth). It reports false for anything else.
func (a *intervals) grows(v, pp V, depth int) (growth, bool) {
	if a.pl(v) == pp {
		return noGrowth, true
	}
	d := a.def[v]
	if d == nil || depth < 0 {
		return noGrowth, false
	}
	switch d.Op {
	case OSet, OInsert:
		g, ok := a.grows(d.Args[0], pp, depth-1)
		if !ok {
			return g, false
		}
		ws := d.Args[2:]
		if d.Op == OSet {
			ws = d.Args[2:3]
		}
		out := g
		for _, w := range ws {
			one, ok := a.ofStore(w, a.readsOf(pp))
			if !ok {
				if one, ok = a.ofStore(w, a.readsOf(a.pl(d.Args[0]))); !ok || PlantGrowthOfOneLoop {
					return g, false
				}
				one = g.then(one)
			}
			out = out.or(one)
		}
		return out, true
	case ORestrict:
		return a.grows(d.Args[0], pp, depth-1)
	case OIf:
		k := resIndex(d, v)
		a.intoArms(d)
		out := noGrowth
		for _, arm := range d.Sub {
			for _, y := range exitsOf(arm, TYield) {
				if k >= len(y) {
					return out, false
				}
				one, ok := a.grows(y[k], pp, depth-1)
				if !ok {
					return out, false
				}
				out = out.or(one)
			}
		}
		return out, true
	case OLoop:
		if PlantGrowthOfOneLoop {
			return noGrowth, false
		}
		k := resIndex(d, v)
		inner := d.Sub[0]
		a.intoArms(d)
		for q, param := range inner.Params {
			if q >= len(d.Args) || !a.fs[param].hasEl {
				continue
			}
			if g, ok := a.growsInLoop(d, inner, q, k, pp, depth-1); ok {
				return g, true
			}
		}
	}
	return noGrowth, false
}

// growsInLoop is grows of a loop's result k by its variable q.
func (a *intervals) growsInLoop(d *Stmt, inner *Region, q, k int, pp V, depth int) (growth, bool) {
	of := a.pl(inner.Params[q])
	turn, end := noGrowth, noGrowth
	for _, b := range exitsOf(inner, TBreak) {
		if k >= len(b) {
			return end, false
		}
		one, ok := a.grows(b[k], of, depth)
		if !ok {
			return end, false
		}
		end = end.or(one)
	}
	for _, c := range exitsOf(inner, TContinue) {
		one, ok := a.grows(c[q], of, depth)
		if !ok {
			return end, false
		}
		turn = turn.or(one)
	}
	g, ok := a.grows(d.Args[q], pp, depth)
	if !ok {
		return g, false
	}
	if !PlantInnerTripOnce {
		turn.step = tripInterval(exactIV(0), turn.step, a.trips[d])
	}
	return g.then(turn).then(end), true
}

// PlantGrowthOfOneLoop bounds no table that a loop within the loop stored into, nor one stored into twice by its own reads, as before (TestATableCountedInALoopWithinALoop); PlantInnerTripOnce takes the inner loop's step once.
var PlantGrowthOfOneLoop, PlantInnerTripOnce bool

// delta is an interval containing ⟦v⟧ − ⟦p⟧ wherever v is evaluated, for a
// loop parameter p: Theorem 1's step. It reads v's definition:
//
//	p (or a π of it)       [0, 0]
//	x + y                  Δ(x) + Y,  or Δ(y) + X
//	x − y                  Δ(x) − Y
//	an `if`'s result       the join of the arms' yields' Δ
//	an inner loop's result [Δ(q₀).lo, +∞) when every break yields the inner
//	                       parameter q, q never decreases there, and q
//	                       starts at q₀ (loop monotonicity, emit/monotone.go)
//
// and ⊤ otherwise. Each clause is ℤ's arithmetic on the values, so the result
// contains every difference that occurs.
func (a *intervals) delta(v, p V, depth int) iv {
	pp := a.pl(p)
	return a.deltaFrom(v, func(x V) bool { return a.pl(x) == pp }, depth)
}

// DifferencesAsked counts the values followed to know how each differs from another.
var DifferencesAsked tally.N

// PlantTableHasASize asks how a table changes at a round, as before (TestALoopThatWritesManyTablesIsCompiled).
var PlantTableHasASize bool

// deltaFrom is delta against a BASE: an interval containing ⟦v⟧ − e for some
// value e the predicate accepts, wherever v is evaluated. For a parameter the
// base is the parameter; for a buffer's element (elemRefine) it is any read
// of the buffer.
func (a *intervals) deltaFrom(v V, base func(V) bool, depth int) iv {
	DifferencesAsked.Inc()
	if depth < 0 || v < 0 {
		return ivTop
	}
	// A VALUE NO EXECUTION DEFINES has no differences: its step is ⊥, the
	// identity of every join and minimum below. It is a dead arm's yield or a
	// dead exit's argument (the dead-arm rule, interval.go), and without this
	// it read as ⊤ and spoiled the join it sat in (tree.oro's scanner).
	if int(v) < len(a.fs) && a.fs[v].v.bot {
		return ivBot
	}
	if base(v) {
		return exactIV(0)
	}
	// A DIFFERENCE IS OF NUMBERS: a table written in a choice in a choice was followed through every arm it might have come by, and a loop that writes four tables of six fields has twenty-four of them, asked each against each (raylib's wall 55)
	if int(v) < len(a.f.Types) && !isZ(a.f.Types[v]) && !PlantTableHasASize {
		return ivTop
	}
	d := a.def[v]
	if d == nil {
		// a name of no statement, a loop's variable or a π of one: what the guards the step is taken under say of it and the base, so
		// `m + 1` moves lo up where `m >= lo` stands (goeson-2026-12-20). PlantGuardOfNamesAlone.
		if a.stepAt != nil && !PlantGuardOfNamesAlone {
			return a.orderedAt(a.stepAt, v, base)
		}
		return ivTop
	}
	if d.Name != "" && d.Op.IsArith() && !a.inWord(a.fs[v].v) {
		return ivTop // a promoted host operation outside the word is the host's
	}
	switch d.Op {
	case OThe:
		// an ascription is the identity on its value, its fact a theorem
		// about it: a step through one is the step under it (the rung's
		// ascriptions, big.go's ascribe, rename a loop's word variable so)
		if len(d.Args) == 1 {
			return a.deltaFrom(d.Args[0], base, depth-1)
		}
	case OAdd:
		if x := a.midpoint(d, base); x != ivTop {
			return x
		}
		if x := a.deltaFrom(d.Args[0], base, depth-1); x != ivTop {
			return addIV(x, a.fs[d.Args[1]].v)
		}
		if y := a.deltaFrom(d.Args[1], base, depth-1); y != ivTop {
			return addIV(y, a.fs[d.Args[0]].v)
		}
	case OSub:
		if x := a.deltaFrom(d.Args[0], base, depth-1); x != ivTop {
			return subIV(x, a.fs[d.Args[1]].v)
		}
	case OMul:
		// c·x − p = (x − p) + (c − 1)·x: the width that doubles, 2·w − w = w. PlantMultipleIsItself.
		for k := range d.Args {
			x, c := d.Args[k], subIV(a.fs[d.Args[1-k]].v, exactIV(1))
			if PlantMultipleIsItself {
				c = exactIV(1)
			}
			if dx := a.deltaFrom(x, base, depth-1); dx != ivTop && !PlantMultipleUnread {
				return addIV(dx, mulIV(c, a.fs[x].v))
			}
		}
	case ODiv:
		if base(d.Args[0]) {
			return a.quotientStep(d.Args[0], a.fs[d.Args[1]].v)
		}
		if h := a.halfSum(d, base); h != ivTop {
			return h
		}
		return a.quotientOfAStep(d.Args[0], a.fs[d.Args[1]].v, base, depth)
	case OShr:
		// x >> k is ⌊x / 2ᵏ⌋ on ℤ, for a k written out
		if k, ok := a.constOf(d.Args[1]); ok && k >= 1 && k <= 62 && !PlantBitStepUnread {
			if base(d.Args[0]) {
				return a.quotientStep(d.Args[0], exactIV(1<<k))
			}
			return a.quotientOfAStep(d.Args[0], exactIV(1<<k), base, depth)
		}
	case OAnd:
		// x & y has no bit that either has not: it is at most each, where neither is below 0, so x & (x − 1), x without its lowest bit, is below x
		x, y := a.fs[d.Args[0]].v, a.fs[d.Args[1]].v
		if PlantBitStepUnread || !PlantAndOfNegatives && (x.bot || y.bot || x.nlo || y.nlo || x.lo.sign() < 0 || y.lo.sign() < 0) {
			break
		}
		out := ivTop
		for _, o := range d.Args {
			if dx := a.deltaFrom(o, base, depth-1); !dx.bot && !dx.phi {
				out = meetIV(out, iv{hi: dx.hi, nlo: true})
			}
		}
		return out
	case ORem:
		if base(d.Args[1]) {
			return a.remainderStep(d.Args[0], d.Args[1])
		}
	case OCall:
		switch {
		case len(d.Args) == 1 && (d.Name == "u64-of" || d.Name == "int-of-u64"):
			// The residue map is the identity on S ∩ U = [0, 2⁶³): a step
			// through a conversion of a value there is the step under it.
			if a.fs[d.Args[0]].v.within(ep{}, ei(1<<63-1)) {
				return a.deltaFrom(d.Args[0], base, depth-1)
			}
		case len(d.Args) == 2 && d.Name == "u64/" && base(d.Args[0]):
			return a.quotientStep(d.Args[0], a.fs[d.Args[1]].v)
		case len(d.Args) == 2 && d.Name == "u64%" && base(d.Args[1]):
			return a.remainderStep(d.Args[0], d.Args[1])
		case len(d.Args) == 2 && emit.ArithOp(d.Name, 2) == "shr" && base(d.Args[0]):
			// x >> k = ⌊x / 2ᵏ⌋ for x ≥ 0: a quotient by 2ᵏ ≥ 2 when k ≥ 1.
			if k, ok := a.constOf(d.Args[1]); ok && k >= 1 && k <= 62 {
				return a.quotientStep(d.Args[0], exactIV(1<<k))
			}
		}
	case OIf:
		k := resIndex(d, v)
		out, has := ivTop, false
		a.intoArms(d)
		for _, arm := range d.Sub {
			for _, yr := range exitRegions(arm, TYield) {
				y := yr.Args
				if k >= len(y) {
					return ivTop
				}
				dy := a.deltaFrom(y[k], base, depth-1)
				if dy == ivTop {
					dy = a.orderedAt(yr, y[k], base)
				}
				if has {
					out = joinIV(out, dy)
				} else {
					out, has = dy, true
				}
			}
		}
		if has {
			return out
		}
	case OLoop:
		// An inner loop's result r, against an inner parameter q that never
		// decreases and starts at q₀: at a break yielding b,
		// r − p = (b − q) + (q − q₀) + (q₀ − p) ≥ Δ(b, q).lo + 0 + Δ(q₀, p).lo.
		// So r − p ≥ min over the breaks of Δ(b, q).lo, plus Δ(q₀, p).lo. The
		// scanner that returns `j + 1` at the closing quote and `j` elsewhere
		// is one; the best q is taken.
		k := resIndex(d, v)
		inner := d.Sub[0]
		breaks := exitsOf(inner, TBreak)
		best, found := ep{}, false
		for qi, q := range inner.Params {
			if qi >= len(d.Args) || len(breaks) == 0 {
				continue
			}
			ok := true
			for _, c := range exitsOf(inner, TContinue) {
				// A ⊥ step is a continue no execution takes: it constrains nothing.
				if st := a.delta(c[qi], q, depth-1); !st.bot && (st.nlo || st.lo.sign() < 0) {
					ok = false
				}
			}
			d0 := a.deltaFrom(d.Args[qi], base, depth-1)
			if !ok || d0.bot || d0.nlo {
				continue
			}
			m, have := ep{}, false
			for _, b := range breaks {
				if k >= len(b) {
					ok = false
					break
				}
				db := a.delta(b[k], q, depth-1)
				if db.bot {
					continue // a break no execution takes: the minimum's identity
				}
				if db.nlo {
					ok = false
					break
				}
				if !have || db.lo.lt(m) {
					m, have = db.lo, true
				}
			}
			if !ok || !have {
				continue
			}
			lo, fit := m.add(d0.lo)
			if fit && (!found || best.lt(lo)) {
				best, found = lo, true
			}
		}
		if found {
			return iv{lo: best, phi: true}
		}
	}
	return ivTop
}

// midpoint is x + ⌊(y − x) / k⌋ − y for the base y: with d = y − x it is ⌊d / k⌋ − d, the quotient's own step, below 0 where d ≥ 1 and k ≥ 2. Binary search's middle is below its end, so that
// `again(lo, m)` comes nearer (midpoint-2026-12-19). PlantMidpointUnread; PlantMidpointOfAnyEnd takes any difference for the one the base is in.
func (a *intervals) midpoint(s *Stmt, base func(V) bool) iv {
	for k, q := range s.Args {
		if len(s.Args) != 2 || PlantMidpointUnread {
			break
		}
		x, div := a.pl(s.Args[1-k]), a.def[q]
		if div == nil || div.Op != ODiv {
			continue
		}
		if d := a.def[div.Args[0]]; d != nil && d.Op == OSub && a.pl(d.Args[1]) == x && (base(d.Args[0]) || PlantMidpointOfAnyEnd) {
			return a.quotientStep(div.Args[0], a.fs[div.Args[1]].v)
		}
	}
	return ivTop
}

// halfSum is ⌊(x + y) / 2⌋ − y for the base y: it is ⌊(x − y) / 2⌋, what the guards and the facts say of x − y halved, where x + y ≥ 0, the division being the floor there alone.
func (a *intervals) halfSum(s *Stmt, base func(V) bool) iv {
	d := a.def[s.Args[0]]
	if c, ok := a.constOf(s.Args[1]); !ok || c != 2 || d == nil || d.Op != OAdd || PlantMidpointUnread {
		return ivTop
	}
	if f := a.fs[s.Args[0]].v; f.bot || f.nlo || f.lo.sign() < 0 {
		return ivTop
	}
	for k, y := range d.Args {
		if !base(y) {
			continue
		}
		x := d.Args[1-k]
		diff := meetIV(subIV(a.fs[x].v, a.fs[y].v), meetIV(a.guardDiff(x, y), negIV(a.guardDiff(y, x))))
		if diff.bot {
			return ivTop
		}
		out := iv{nlo: diff.nlo, phi: diff.phi}
		if !diff.nlo {
			out.lo = floorDivE(diff.lo, ei(2))
		}
		if !diff.phi {
			out.hi = floorDivE(diff.hi, ei(2))
		}
		return out.norm()
	}
	return ivTop
}

// PlantMidpointUnread and PlantMidpointOfAnyEnd: see midpoint (TestABinarySearchEnds).
var PlantMidpointUnread, PlantMidpointOfAnyEnd bool

// PlantBitStepUnread reads no step of a shift or an `and`; PlantAndOfNegatives takes x & y for at most each whatever their signs (TestALoopOfLargeNumbersEnds).
var PlantBitStepUnread, PlantAndOfNegatives bool

// PlantQuotientOfZeroFalls has 0 / b below 0 (TestABinarySearchEnds).
var PlantQuotientOfZeroFalls bool

// orderedAt is what the guards region r stands under say of v − e, for a value e the base accepts: where `lo < n` holds, n − lo ≥ 1, whatever n was made of. A guard holds in the whole of the region it
// enters, and so where a value leaves an arm of it (Miné 2001's entry, as guardDiff reads it of a value's own names): `again(if w < n - lo { lo + w } else { n })` moves lo up by its second arm too,
// which by intervals is n − lo ∈ ⊤ (sortends-2026-12-19). PlantGuardsUnreadAtExits reads none, and PlantGuardOfTheOtherArm the other arm's.
func (a *intervals) orderedAt(r *Region, v V, base func(V) bool) iv {
	out := ivTop
	if PlantGuardsUnreadAtExits {
		return out
	}
	for _, g := range a.guardsOf(r, v) {
		if base(g.of) {
			a.looksOut(g.at)
			out = meetIV(out, g.d)
		}
	}
	return out
}

// guardOf is what one guard says of a value v: v − of ∈ d.
type guardOf struct {
	of V
	d  iv
	at *Region // the region it enters
}

type guardedValue struct {
	r *Region
	v V
}

// guardsOf are the guards r stands under that name v. What they are is the function's text and no fact of a round, so they are found once: asked for each
// pair of a loop's variables at each of its back edges, over all the guards of a parser's arms, they were half of a compile (bigcompile-2026-12-23).
func (a *intervals) guardsOf(r *Region, v V) []guardOf {
	k := guardedValue{r, v}
	if gs, ok := a.guards[k]; ok {
		return gs
	}
	var gs []guardOf
	same := func(u V) bool { return a.oneValue(u, v) }
	for ; r != nil; r = a.guardedAbove(r) {
		pis := r.Pis
		if up := a.regionAbove(r); PlantGuardOfTheOtherArm && up != nil {
			for i := range up.Stmts {
				if s := &up.Stmts[i]; s.Op == OIf && slices.Contains(s.Sub, r) {
					pis = s.Sub[1-slices.Index(s.Sub, r)].Pis
				}
			}
		}
		for _, pi := range pis {
			if pi.Len || pi.Other < 0 {
				continue
			}
			if same(pi.Other) {
				gs = append(gs, guardOf{pi.V, negIV(diffOf(pi.Rel)), r})
			}
			if same(pi.V) {
				gs = append(gs, guardOf{pi.Other, diffOf(pi.Rel), r})
			}
		}
	}
	if a.guards == nil {
		a.guards = map[guardedValue][]guardOf{}
	}
	a.guards[k] = gs
	return gs
}

// oneValue is whether two names are one value: of one place, which a length asked again has too (PlantComputedAgainApart), or of one constant, a guard's 5 and an arm's 5.
func (a *intervals) oneValue(u, v V) bool {
	if a.pl(u) == a.pl(v) {
		return true
	}
	c, ok := a.constOf(u)
	d, too := a.constOf(v)
	return ok && too && c == d
}

// PlantGuardOfNamesAlone reads a guard of a step that is a name, and not of a name in it (TestARoundThatGoesOnIsReadBefore).
var PlantGuardOfNamesAlone bool

// guardedAbove is the nearest region r stands in that a guard names values of, the only ones orderedAt reads: a parser's arms stand deep in regions that say nothing.
func (a *intervals) guardedAbove(r *Region) *Region {
	if a.guarded == nil {
		a.guarded = map[*Region]*Region{}
	}
	if g, ok := a.guarded[r]; ok {
		return g
	}
	g := a.regionAbove(r)
	for g != nil && len(g.Pis) == 0 && !PlantGuardOfTheOtherArm {
		g = a.regionAbove(g)
	}
	a.guarded[r] = g
	return g
}

// regionAbove is the region r stands in, nil for the function's body.
func (a *intervals) regionAbove(r *Region) *Region {
	if a.above == nil {
		a.above = map[*Region]*Region{}
		a.f.Walk(func(r *Region) {
			for i := range r.Stmts {
				for _, s := range r.Stmts[i].Sub {
					a.above[s] = r
				}
			}
			if r.T == TBranch {
				a.above[r.Then], a.above[r.Else] = r, r
			}
		})
	}
	return a.above[r]
}

// The steps' planted faults (TestAWidthThatDoublesEnds): the two laws unread, and each read wrong.
var PlantMultipleUnread, PlantMultipleIsItself, PlantGuardsUnreadAtExits, PlantGuardOfTheOtherArm bool

// geometric reports whether every continue passes parameter j divided by a
// literal c ≥ 2, and the least such c.
func (a *intervals) geometric(conts [][]V, j int, p V) (int64, bool) {
	c := int64(0)
	for _, args := range conts {
		d := a.def[args[j]]
		if d == nil || len(d.Args) != 2 || a.pl(d.Args[0]) != a.pl(p) {
			return 0, false
		}
		k, ok := a.constOf(d.Args[1])
		switch {
		case d.Op == ODiv:
		case d.Op == OCall && d.Name == "u64/":
			// ℤ's truncating division on U ⊆ [0, ∞): ⌊r / c⌋, the same law.
		case d.Op == OCall && emit.ArithOp(d.Name, 2) == "shr" && ok && k >= 1 && k <= 62:
			// r >> k is ⌊r / 2ᵏ⌋ where r ≥ 0, which Theorem 2's geometric case
			// already requires (r ≥ 1 at every continue): SelectShifts' form of
			// the same division.
			k = 1 << k
		default:
			return 0, false
		}
		if !ok || k < 2 {
			return 0, false
		}
		if c == 0 || k < c {
			c = k
		}
	}
	return c, c >= 2
}

// floorLog is ⌊log_c n⌋ for n ≥ 1, c ≥ 2, in integers.
func floorLog(n *big.Int, c int64) int64 {
	k, m, bc := int64(0), new(big.Int).Set(n), big.NewInt(c)
	for m.Cmp(bc) >= 0 {
		m.Quo(m, bc)
		k++
	}
	return k
}

func resIndex(s *Stmt, v V) int {
	for i, r := range s.Res {
		if r == v {
			return i
		}
	}
	return 0
}

// exitRegions is the regions of r's branch chain ending in terminator k: the
// continues of a loop body, by region (exitsOf gives their arguments).
func exitRegions(r *Region, k Term) []*Region {
	var out []*Region
	var walk func(r *Region)
	walk = func(r *Region) {
		if r.T == k {
			out = append(out, r)
		}
		if r.T == TBranch {
			walk(r.Then)
			walk(r.Else)
		}
	}
	walk(r)
	return out
}

// THE DESCENT LAWS OF DIVISION, as steps (size-change termination's
// `v / k` and Euclid's `x mod y`, Lee, Jones and Ben-Amram 2001):
//
//	x ≥ 1, b ≥ 2:  0 ≤ ⌊x / b⌋ ≤ x − 1, so ⌊x / b⌋ − x ∈ [−x.hi, −1]; of x ≥ 0, ∈ [−x.hi, 0]
//	x ≥ 0, y ≥ 1:  0 ≤ x mod y ≤ y − 1, so (x mod y) − y ∈ [−y.hi, −1]
//
// The first because x − ⌊x/b⌋ ≥ x − x/2 ≥ 1 for x ≥ 2, and ⌊1/b⌋ = 0; the
// division is truncating, which is the floor on x ≥ 0 (integers.md §3). The
// facts are the operands' where the step is taken, under that arm's guards.

// quotientStep is ⌊x / b⌋ − x for the value x and divisor range b.
func (a *intervals) quotientStep(x V, b iv) iv {
	fx := a.fs[x].v
	if fx.bot || b.bot || fx.nlo || fx.lo.sign() < 0 || b.nlo || b.lo.lt(ei(2)) {
		return ivTop
	}
	out := iv{hi: ei(-1), nlo: fx.phi}
	if fx.lo.sign() == 0 && !PlantQuotientOfZeroFalls { // ⌊0 / b⌋ = 0: no nearer, and no farther
		out.hi = ep{}
	}
	if !fx.phi {
		out.lo = fx.hi.neg()
	}
	return out.norm()
}

// quotientOfAStep is ⌊x / b⌋ − p where x is a step from p itself: (⌊x / b⌋ − x) + (x − p), so a heap's `again((i - 1) / 2)` comes nearer 0, where x is p less one and ⌊x / 2⌋ no more than x.
func (a *intervals) quotientOfAStep(x V, b iv, base func(V) bool, depth int) iv {
	q := a.quotientStep(x, b)
	if q == ivTop || PlantQuotientOfAStepUnread {
		return ivTop
	}
	dx := a.deltaFrom(x, base, depth-1)
	if dx == ivTop || dx.bot {
		return ivTop
	}
	if PlantStepOfAQuotientForgotten {
		return q
	}
	return addIV(q, dx)
}

// PlantQuotientOfAStepUnread reads a quotient's step of the variable alone; PlantStepOfAQuotientForgotten takes the quotient's own fall for the whole step's.
var PlantQuotientOfAStepUnread, PlantStepOfAQuotientForgotten bool

// remainderStep is (x mod y) − y for the dividend x and divisor y.
func (a *intervals) remainderStep(x, y V) iv {
	fx, fy := a.fs[x].v, a.fs[y].v
	if fx.bot || fy.bot || fx.nlo || fx.lo.sign() < 0 || fy.nlo || fy.lo.sign() <= 0 {
		return ivTop
	}
	out := iv{hi: ei(-1), nlo: fy.phi}
	if !fy.phi {
		out.lo = fy.hi.neg()
	}
	return out.norm()
}

// atContinue installs the parameters' facts AT one continue, under that arm's
// guards (its record), for reading the steps taken there; the returned
// function restores them. A guard with no π, such as `u64=`, narrows a
// parameter only while its arm is evaluated (cond), and the steps are read
// after: without this the quotient law saw v's fact without `v ≠ 0`.
func (a *intervals) atContinue(params []V, pre []fact) func() {
	saved := make([]fact, len(params))
	for i, p := range params {
		saved[i] = a.fs[p]
		if i < len(pre) {
			a.fs[p] = pre[i]
		}
	}
	return func() {
		for i, p := range params {
			a.fs[p] = saved[i]
		}
	}
}
