package ir

import (
	"github.com/hamzamez/oroboros/tally"
	"math"
	"math/big"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// THE INTERVAL DOMAIN ON THE IR (research §5, irp3): one factor of the reduced
// product that decides a table's element representation (Finalize).
//
// SPARSE: every value has ONE fact, in a dense vector indexed by the value,
// because a guard's narrowing belongs to the π-parameter that renames the
// guarded value (spec §6, Theorem E). Nothing is copied at a branch.
//
// The domain is a small reduced product per value: an integer interval, and for
// a table its length interval and its ELEMENT interval (array smashing: every
// store joins its value into the element fact, a weak update). Each abstract
// operation over-approximates the concrete one of spec §5 (local soundness,
// Cousot and Cousot 1977), and a loop's fact is a POST-FIXPOINT: reached by
// widening, improved by descending iterations from it, and ⊤ if the iteration
// budget ends first. Global soundness is structural induction over regions.
//
// Every integer operation is decided by it (Decide), and a table's element representation (Finalize), each claim it does not settle going to the prover (prove.go).

type iv struct {
	lo, hi   ep
	nlo, phi bool // lo is −∞, hi is +∞
	bot      bool
}

var ivTop = iv{nlo: true, phi: true}
var ivBot = iv{bot: true}

func exactIV(n int64) iv { return iv{lo: ei(n), hi: ei(n)} }

// pointIV is {x}, or every integer where its ends are past what an end holds.
func pointIV(x *big.Int) iv {
	if e, ok := fromBig(x); ok {
		return iv{lo: e, hi: e}
	}
	return ivTop
}

func rangeIV(lo, hi int64) iv { return iv{lo: ei(lo), hi: ei(hi)} }
func rangeE(lo, hi ep) iv     { return iv{lo: lo, hi: hi} }

// ivU is U = [0, 2⁶⁴ − 1], the unsigned word.
var ivU = rangeE(ep{}, u64Max)

func (a iv) finite() bool { return !a.bot && !a.nlo && !a.phi }

// within reports a ⊆ [lo, hi]: ⊥ is inside everything.
func (a iv) within(lo, hi ep) bool { return a.bot || (a.finite() && lo.le(a.lo) && a.hi.le(hi)) }

// norm is an interval's CANONICAL form: an infinite end carries no number.
// Equality of facts is how a loop's iteration recognises its fixpoint, so two
// spellings of one interval must be one value; a number left under an
// infinite end kept moving (widenIVT, joinIV) and the walk in tree.oro never
// converged, taking ⊤ at the budget.
func (a iv) norm() iv {
	if a.bot {
		return ivBot
	}
	if a.nlo {
		a.lo = ep{}
	}
	if a.phi {
		a.hi = ep{}
	}
	return a
}

func joinIV(a, b iv) iv {
	switch {
	case a.bot:
		return b
	case b.bot:
		return a
	}
	out := iv{nlo: a.nlo || b.nlo, phi: a.phi || b.phi}
	out.lo, out.hi = minE(a.lo, b.lo), maxE(a.hi, b.hi)
	return out.norm()
}

func meetIV(a, b iv) iv {
	if a.bot || b.bot {
		return ivBot
	}
	out := a
	if !b.nlo && (out.nlo || out.lo.lt(b.lo)) {
		out.lo, out.nlo = b.lo, false
	}
	if !b.phi && (out.phi || b.hi.lt(out.hi)) {
		out.hi, out.phi = b.hi, false
	}
	if !out.nlo && !out.phi && out.hi.lt(out.lo) {
		return ivBot
	}
	return out.norm()
}

func widenIV(old, nw iv) iv {
	if old.bot {
		return nw
	}
	if nw.bot {
		return old
	}
	out := old
	if nw.nlo || nw.lo.lt(old.lo) {
		out.nlo = true
	}
	if nw.phi || old.hi.lt(nw.hi) {
		out.phi = true
	}
	return out.norm()
}

// addIV adds ends; a sum outside E is the infinity on its side. A low end past
// +2¹²⁶ keeps E's greatest end as its low end, which is sound (it says less)
// and leaves the high end infinite.
func addIV(a, b iv) iv {
	if a.bot || b.bot {
		return ivBot
	}
	out := iv{nlo: a.nlo || b.nlo, phi: a.phi || b.phi}
	if !out.nlo {
		if lo, ok := a.lo.add(b.lo); ok {
			out.lo = lo
		} else if lo.sign() < 0 {
			out.nlo = true
		} else {
			out.lo, out.phi = eMax, true
		}
	}
	if !out.phi {
		if hi, ok := a.hi.add(b.hi); ok {
			out.hi = hi
		} else if hi.sign() > 0 {
			out.phi = true
		} else {
			out.hi, out.nlo = eMax.neg(), true
		}
	}
	return out.norm()
}

func negIV(a iv) iv {
	if a.bot {
		return ivBot
	}
	return iv{lo: a.hi.neg(), hi: a.lo.neg(), nlo: a.phi, phi: a.nlo}.norm()
}

func subIV(a, b iv) iv { return addIV(a, negIV(b)) }

// mulIV is the hull of the four corners; a corner outside E makes its side
// infinite, and an infinite factor makes the product unbounded unless the
// other is exactly 0.
func mulIV(a, b iv) iv {
	if a.bot || b.bot {
		return ivBot
	}
	if !a.finite() || !b.finite() {
		return mulInf(a, b)
	}
	out, first := iv{}, true
	for _, x := range []ep{a.lo, a.hi} {
		for _, y := range []ep{b.lo, b.hi} {
			p, ok := x.mul(y)
			if !ok {
				if (x.sign() < 0) != (y.sign() < 0) {
					out.nlo = true
				} else {
					out.phi = true
				}
				continue
			}
			if first {
				out.lo, out.hi, first = p, p, false
			} else {
				out.lo, out.hi = minE(out.lo, p), maxE(out.hi, p)
			}
		}
	}
	if first { // every corner left E: on the side their signs agree, E's edge
		out.lo, out.hi = eMax.neg(), eMax
		if out.phi && !out.nlo { // all past +E: the product is above E
			out.lo = eMax
		}
		if out.nlo && !out.phi {
			out.hi = eMax.neg()
		}
	}
	return out.norm()
}

// A SQUARE IS ONE OPERAND TWICE (ADR 0110; ADR 0148: the box is exact only on
// independent atoms). mulIV takes x·x for x ∈ [lo, hi] as the product of two
// independent factors, so [−1000, 1000]² was [−10⁶, 10⁶], and a square's
// claim `(0..1000000)` was refused. In an ordered ring x² = |x|² and t ↦ t² is
// monotone on t ≥ 0, so the image of [lo, hi] is [m², M²]: M = max(|lo|, |hi|)
// and m the least |x|, lo for lo > 0, −hi for hi < 0, 0 when 0 ∈ [lo, hi]. An
// unbounded end makes M², and only M², infinite; an m² past E puts the whole
// image above E, as mulIV's corners do. The image is exact (each square in it
// is attained at some x) and inside mulIV's box, so never weaker.
func sqIV(x iv) iv {
	if x.bot {
		return ivBot
	}
	abs := func(e ep) ep {
		if e.sign() < 0 {
			return e.neg()
		}
		return e
	}
	m := ei(0)
	switch {
	case !x.nlo && x.lo.sign() > 0:
		m = x.lo
	case !x.phi && x.hi.sign() < 0:
		m = x.hi.neg()
	}
	lo, ok := m.mul(m)
	if !ok {
		return iv{lo: eMax, hi: eMax, phi: true}.norm()
	}
	if x.nlo || x.phi {
		return iv{lo: lo, hi: eMax, phi: true}.norm()
	}
	big := maxE(abs(x.lo), abs(x.hi))
	hi, ok := big.mul(big)
	if !ok {
		return iv{lo: lo, hi: eMax, phi: true}.norm()
	}
	return iv{lo: lo, hi: hi}.norm()
}

// PlantSquareBox takes x·x as two independent factors again
// (TestASquareIsOneOperandTwice).
var PlantSquareBox bool

// mulInf is the product of two intervals one of which has an infinite end:
// the hull of the four corner products over ℤ̄ (Hickey, Ju and van Emden
// 2001), with (±∞)·c = ±sign(c)·∞ for c ≠ 0 and 0·(±∞) = 0. The last is sound
// because an interval of ℤ never attains its infinite end: each of its
// elements is finite, and a factor 0 makes every product 0. A finite corner
// past E is the infinity of its sign, as in mulIV. It keeps the sign a
// product's facts carry when one factor is unbounded: [1, +∞)·[2, 30] is
// [2, +∞), where ⊤ lost a factorial's lower end (resultclaim-2026-11-02).
func mulInf(a, b iv) iv {
	// xe is an end of ℤ̄: inf −1 or +1 an infinity, 0 the finite v.
	type xe struct {
		inf int
		v   ep
	}
	ends := func(x iv) [2]xe {
		lo, hi := xe{v: x.lo}, xe{v: x.hi}
		if x.nlo {
			lo = xe{inf: -1}
		}
		if x.phi {
			hi = xe{inf: 1}
		}
		return [2]xe{lo, hi}
	}
	sgn := func(e xe) int {
		if e.inf != 0 {
			return e.inf
		}
		return e.v.sign()
	}
	less := func(p, q xe) bool { // p < q over ℤ̄
		if p.inf != q.inf {
			return p.inf < q.inf
		}
		return p.inf == 0 && p.v.lt(q.v)
	}
	var lo, hi xe
	first := true
	for _, x := range ends(a) {
		for _, y := range ends(b) {
			var p xe
			switch {
			case x.inf == 0 && y.inf == 0:
				if m, ok := x.v.mul(y.v); ok {
					p = xe{v: m}
				} else {
					p = xe{inf: sgn(x) * sgn(y)} // past E: the infinity of its sign
				}
			case sgn(x) == 0 || sgn(y) == 0:
				p = xe{v: ei(0)} // 0·(±∞) = 0: an infinite end is never attained
			default:
				p = xe{inf: sgn(x) * sgn(y)}
			}
			switch {
			case first:
				lo, hi, first = p, p, false
			case less(p, lo):
				lo = p
			case less(hi, p):
				hi = p
			}
		}
	}
	out := iv{lo: lo.v, hi: hi.v, nlo: lo.inf < 0, phi: hi.inf > 0}
	if lo.inf > 0 { // every corner +∞: values past E only, so E's edge bounds below
		out.lo = eMax
	}
	if hi.inf < 0 {
		out.hi = eMax.neg()
	}
	if out.nlo {
		out.lo = ep{}
	}
	if out.phi {
		out.hi = ep{}
	}
	if plantMulInfFault { // the planted fault: an infinite corner dropped
		return mulIV(iv{lo: a.lo, hi: a.lo}, iv{lo: b.lo, hi: b.hi}.norm())
	}
	return out.norm()
}

// plantMulInfFault, for TestTheProductOfUnboundedIntervalsIsSound: the
// infinite corners dropped, so [1, +∞)·[2, 30] is [2, 30], which 100·2 leaves.
var plantMulInfFault = false

// divIV is truncating division (integers.md §3). A strictly positive divisor
// with a finite dividend takes the corners; otherwise the dividend bound.
func divIV(a, b iv) iv {
	if a.bot || b.bot {
		return ivBot
	}
	if !b.finite() || !a.finite() {
		if !b.nlo && b.lo.sign() > 0 && !a.nlo && a.lo.sign() >= 0 { // a ≥ 0, b ≥ 1: 0 ≤ a/b ≤ a
			return iv{hi: a.hi, phi: a.phi}.norm()
		}
		// |a/b| ≤ |a| for every divisor b ≠ 0, and b ≠ 0 at every division
		// that runs: it is `div`'s domain condition, an obligation discharged
		// or the program refused (refinements.md §3a).
		return dividendBound(a)
	}
	// EXACT, BY MONOTONICITY: on a region where b keeps its sign, truncating
	// division is monotone in each argument, so its extremes are at the
	// region's corners. A divisor straddling 0 is two regions, [lo, −1] and
	// [1, hi] (b ≠ 0 is the obligation), and the quotient's hull is theirs. So
	// a quotient leaves the word exactly when the intervals allow a = −2⁶³ and
	// b = −1 (plan item 8, quotient-2026-11-03).
	var regions [][2]ep
	if b.lo.sign() < 0 {
		regions = append(regions, [2]ep{b.lo, minE(b.hi, ei(-1))})
	}
	if b.hi.sign() > 0 {
		regions = append(regions, [2]ep{maxE(b.lo, ei(1)), b.hi})
	}
	if len(regions) == 0 {
		return ivBot // b = 0: no division of it runs
	}
	var out iv
	for k, rg := range regions {
		c := []ep{a.lo.quo(rg[0]), a.lo.quo(rg[1]), a.hi.quo(rg[0]), a.hi.quo(rg[1])}
		if k == 0 {
			out = rangeE(c[0], c[0])
		}
		for _, x := range c {
			out.lo, out.hi = minE(out.lo, x), maxE(out.hi, x)
		}
	}
	return out
}

// remIV: |a rem b| < |b|, with the dividend's sign (truncating remainder), and
// |a rem b| ≤ |a| whatever the divisor.
func remIV(a, b iv) iv {
	if a.bot || b.bot {
		return ivBot
	}
	between := iv{lo: minE(a.lo, ep{}), hi: maxE(a.hi, ep{}), nlo: a.nlo, phi: a.phi}.norm()
	if !b.finite() {
		return between
	}
	mu := maxE(b.lo.abs(), b.hi.abs())
	if mu.sign() == 0 {
		return between
	}
	bound, _ := mu.sub(ei(1))
	switch {
	case !a.nlo && a.lo.sign() >= 0:
		hi := bound
		if !a.phi && a.hi.lt(hi) {
			hi = a.hi
		}
		return rangeE(ep{}, hi)
	case !a.phi && a.hi.sign() <= 0:
		lo := bound.neg()
		if !a.nlo && lo.lt(a.lo) {
			lo = a.lo
		}
		return rangeE(lo, ep{})
	}
	return meetIV(rangeE(bound.neg(), bound), between)
}

// dividendBound is what |q| ≤ |a| says of a quotient: q ∈ [−M, M] for M the
// dividend's largest magnitude, which is an end since E is symmetric.
func dividendBound(a iv) iv {
	if a.nlo || a.phi {
		return ivTop
	}
	m := maxE(a.lo.abs(), a.hi.abs())
	return rangeE(m.neg(), m)
}

// narrowIV is a π's fact: x where `x rel o` holds (Theorem E).
func narrowIV(x iv, rel string, o iv) iv {
	if x.bot || o.bot {
		return ivBot
	}
	one := ei(1)
	switch rel {
	case "lt":
		if !o.phi {
			if h, ok := o.hi.sub(one); ok {
				return meetIV(x, iv{hi: h, nlo: true})
			}
		}
	case "le":
		if !o.phi {
			return meetIV(x, iv{hi: o.hi, nlo: true})
		}
	case "gt":
		if !o.nlo {
			if l, ok := o.lo.add(one); ok {
				return meetIV(x, iv{lo: l, phi: true})
			}
		}
	case "ge":
		if !o.nlo {
			return meetIV(x, iv{lo: o.lo, phi: true})
		}
	case "eq":
		return meetIV(x, o)
	case "ne":
		// x ≠ o for o a single value removes it: from an end of x, or all of
		// x when x is that one value ({k} ∖ {k} = ∅).
		if o.finite() && o.lo == o.hi && x.finite() && x.lo == x.hi && x.lo == o.lo {
			return ivBot
		}
		// The one end is enough: a natural of no known size that is not 0 is at least 1 (goeson-2026-12-20), so x / 2 is below it.
		// PlantUnboundedKeepsItsEnd.
		if o.finite() && o.lo == o.hi && !x.bot && (x.finite() || !PlantUnboundedKeepsItsEnd) {
			if !x.nlo && x.lo == o.lo {
				if l, ok := x.lo.add(one); ok {
					x.lo = l
					return x
				}
			}
			if !x.phi && x.hi == o.lo {
				if h, ok := x.hi.sub(one); ok {
					x.hi = h
					return x
				}
			}
		}
	}
	return x
}

// PlantUnboundedKeepsItsEnd removes a value from an interval's end only where both ends are finite (TestHalvingEnds).
var PlantUnboundedKeepsItsEnd bool

// fact is one value's abstraction: its integer interval, and for a table its
// length and its element interval.
type fact struct {
	v            iv
	ln, el       iv
	hasLn, hasEl bool
	cols         columns // of a map of products, each component's hull (columns.go)
}

var topFact = fact{v: ivTop}

func joinF(a, b fact) fact {
	out := fact{v: joinIV(a.v, b.v)}
	if a.hasLn && b.hasLn {
		out.ln, out.hasLn = joinIV(a.ln, b.ln), true
	}
	if a.hasEl && b.hasEl {
		out.el, out.hasEl = joinIV(a.el, b.el), true
		out.cols = colsBy(a, b, joinIV)
	}
	return out
}

func widenF(old, nw fact) fact {
	out := fact{v: widenIV(old.v, nw.v)}
	if old.hasLn && nw.hasLn {
		out.ln, out.hasLn = widenIV(old.ln, nw.ln), true
	}
	if old.hasEl && nw.hasEl {
		out.el, out.hasEl = widenIV(old.el, nw.el), true
		out.cols = colsBy(old, nw, widenIV)
	}
	return out
}

func meetF(a, b fact) fact {
	out := fact{v: meetIV(a.v, b.v)}
	// WHAT ONE OF THEM DOES NOT SAY IT KNOWS NOTHING OF, and x ∧ ⊤ = x: what the other says stays. Forgotten, a numeral said once more to be an `Int`
	// had digits of any size (related-2026-12-14). PlantMeetForgets.
	one := func(x, y iv, hasX, hasY bool) (iv, bool) {
		switch {
		case hasX && hasY:
			return meetIV(x, y), true
		case hasX && !PlantMeetForgets:
			return x, true
		case hasY && !PlantMeetForgets:
			return y, true
		}
		return iv{}, false
	}
	out.ln, out.hasLn = one(a.ln, b.ln, a.hasLn, b.hasLn)
	out.el, out.hasEl = one(a.el, b.el, a.hasEl, b.hasEl)
	switch {
	case !a.hasEl:
		out.cols = b.cols
	case !b.hasEl:
		out.cols = a.cols
	default:
		out.cols = colsBy(a, b, meetIV)
	}
	return out
}

// PlantMeetForgets has the meet of two facts say nothing of a length or an element only one of them knows of (TestAMeetKeepsWhatEitherSays).
var PlantMeetForgets bool

// intervals analyses one function and returns every value's fact.
type intervals struct {
	partOf  func(*Stmt) string         // the set of a struct cell's leaf (PartsOf)
	fills   map[*Stmt]*Stmt            // of a buffer made, the loop that writes every entry of it, asked once (writtenWhole)
	stepAt  *Region                    // the back edge a loop's step is read at (terminates), nil elsewhere
	above   map[*Region]*Region        // the region each stands in (regionAbove)
	guarded map[*Region]*Region        // the nearest of those a guard names values of (guardedAbove)
	guards  map[guardedValue][]guardOf // what they say of a value (guardsOf)
	halting bool                       // whether each loop ends is asked, and not taken as the decision had it
	args    []fact                     // the facts of the arguments of the statements being evaluated (stmt)
	ints    map[*core.Term][]*big.Int  // a static table's integers, by its literal, read once and not at each index (globalInts)
	keyBuf  []byte                     // a body key's argument, serialized (bodymemo.go), reused
	// cur is the region being evaluated, and cmps the comparisons assumed in each (propagate.go)
	cur  *Region
	cmps map[*Region][]assumedCmp
	// frame is the region being evaluated with what leaving it takes back, and made is where each value is made (holds.go)
	frame  *frame
	made   map[V]place
	said   []learned     // what the body being evaluated has learned (evalBody)
	stayed map[V]*Region // what a region was let change outside it, and up to which region, nil for wherever it is read; for a test
	// roots and written are what hosts write, by buffer (newbuf.go)
	roots   func(V) V
	written map[V]iv
	tg      *emit.Target
	f       *Func
	maxLen  int64
	fs      []fact
	loops   []*exitFacts
	// climbing is whether a loop being evaluated is still ascending, and stood where each loop inside it was in its last round (goeson.go)
	climbing bool
	places   map[*Stmt]*loopPlaces // claimhull.go
	// haltsLater asks whether a loop ends, of one inside a loop that is climbing, and loopReads what each loop reads and defines (thresholds)
	haltsLater map[*Stmt]func() bool
	loopReads  map[*Stmt]*loopReads
	stood      map[*Stmt][]fact
	def        map[V]*Stmt
	piOf       names    // a π-parameter's source: the same value, renamed on an arm
	piRel      map[V]Pi // a π-parameter itself: its guard's relation and other side
	thresh     []ep     // the widening's thresholds (widenIVT), the function's
	// loopT is each loop's own structural thresholds, its constants and its
	// guards' images (loopThresholds); consts the function's integer constants.
	loopT  map[*Stmt][]ep
	consts map[V]int64
	// halts is each loop's termination verdict (sct.go), from its last
	// evaluation, which is the one under the final facts.
	halts map[*Stmt]bool
	// trips is each loop's bound B on the back edges an execution takes
	// (trip.go, Theorem 2), from its last evaluation, nil for none. It is
	// cleared when the loop is evaluated, so a bound computed under an
	// earlier, narrower round of an enclosing loop never survives it.
	trips map[*Stmt]*big.Int
	// held is, for each reference only the program writes (no host call
	// receives it, ADR 0143), what it holds: the join of its initial value and
	// every value stored through it. A read of it is that join.
	held map[V]iv
	// lentOut is, for each lent region's `fn` value, its buffer's fixpoint,
	// which the call it is given to hands back as b′ (emit/lend.go)
	lentOut  map[V][]fact
	together map[*Stmt][]*Stmt // the functions given to one call, by each (ofOneCall)
	nos      []factNo          // each value's fact's number, when it was last asked (noOf)
	pendAt   []int32           // the last asking whose pending conditions read each value, and the asking now (bodyKeyOf)
	pendNow  int32
	cones    map[V][]V  // of the conditions pending (condCone)
	numbered *factTable // of the records of loops' bodies (bodymemo.go)
	// carried is what the last analysis found of the loops' bodies, evals the bodies being evaluated, left the depth of the outermost region one of them looked at (carried.go)
	carried *carriedBodies
	evals   []*Region
	left    int
	depths  map[*Region]int
	subWith map[V][]V
	// fnCall is each value's consuming call, for a callback region's `over`: the function's text and no fact, so no body's record holds it
	fnCall map[V]*Stmt
	// assumed is what the entry's assumptions say of differences: for a
	// conjunct x rel y of a `where`, the half-line x − y lies in, keyed by the
	// two values' places. It is the zone domain's entry (Miné 2001) that an
	// assumption states, as guardDiff's is a guard's: the intervals keep x's and
	// y's ranges and forget that the two were compared.
	assumed map[[2]V]iv
	// others are, of each value, the second places of the entries it is the first of (zone.go)
	others [][]V
	// subPairs are the places some subtraction x − y reads, both orders
	subPairs map[[2]V]bool
	// pending is the enclosing arms' conditions, innermost last (arm)
	pending []pendingCond
	ending  *armEnd // the arm being evaluated (pastarms.go)
	// lossy: a refinement since it was cleared joined two live disjuncts,
	// which narrowed the places in support
	lossy   bool
	support []V
	// bodies are each loop's scope and its body's tabulated evaluations (bodymemo.go)
	bodies map[*Stmt]*bodyInfo
	// earlier is each operation's nearest name in scope of the same value (onevalue.go)
	earlier map[V]V
}

type exitFacts struct {
	cont, brk       []fact
	hasCont, hasBrk bool
	// The loop's parameters, and their facts AT each continue before the step,
	// joined: under that arm's guards, which is what bounds a ranking
	// parameter (trip.go, Theorem 2).
	params []V
	pre    []fact
	hasPre bool
	// at is each continue's own record, from the last evaluation: its
	// arguments' facts and the parameters' facts there, under that arm's
	// guards. A continue with no record was not evaluated: its arm is dead.
	at map[*Region][2][]fact
}

// loopBudget bounds a loop's ascending iteration. Widening after round 3 makes
// convergence certain in finitely many rounds for this domain; the budget is a
// guard, and a loop that exhausts it takes ⊤, which is sound.
//
// The widening with thresholds (widenIVT) has finite chains, but not SHORT
// ones: an end can stop at every threshold on its way, and a function that
// inlines a tokeniser has hundreds of constants, so a counter climbed one per
// round and exhausted the budget (tree.oro's walk). So thresholds are used for
// thresholdRounds rounds and the plain widening after them, whose chains are
// at most two steps per end (Blanchet et al. 2003 delay and then widen by the
// same schedule). What the jump loses, the descending iterations and the trip
// bounds recover.
//
// EACH PARAMETER HAS ITS OWN ROUNDS (Blanchet et al. 2003, the delay of a variable that begins to move late). Counted for the loop, they were spent by the first to move: where a counter of 90 came
// down before a flag let x move at all, x had no threshold left, and went past the 100 its own set says to the word's end, or to a guard of another variable's, and no descent brings back what
// an arm gives on unchanged (the raylib session's wall 7). A parameter's round is the number of times it has moved, and never less than the loop's own less lateRounds, so all are over in the end: the
// budget is what it was and lateRounds more. PlantRoundsOfTheLoop counts them for the loop.
const (
	thresholdRounds = 16
	guardRounds     = 16
	lateRounds      = 32
	loopBudget      = 80 + lateRounds
)

// PlantRoundsOfTheLoop is one count of rounds for all of a loop's parameters (TestAParameterThatMovesLate).
var PlantRoundsOfTheLoop bool

// PlantGuardsNotLast widens plainly as soon as the thresholds' rounds are over, as before (TestAStacksBoundIsItsGuards).
var PlantGuardsNotLast bool

// guardThresholds are where an end stops LAST, the thresholds' rounds being over and before it goes to infinity: at what a comparison of the loop compares with, a constant or the ends of a fact from outside, and
// a neighbour of either, but where it compares what a table holds (widening up to the guards: Halbwachs, Proy and Roumanoff 1997). An end that moves by one stops at each threshold on its way, so whether the machine of a grammar had its stack's pointer
// below 1024 was a question of how many constants stood below it: 44 thresholds and it was proven, 53, the same machine in a larger program, and `q - 1` was any integer (the book's finding 329). A guard is what can
// hold an end, and a loop has few.
func (a *intervals) guardThresholds(s *Stmt) []ep {
	if PlantGuardsNotLast {
		return nil
	}
	set := map[ep]bool{ei(a.tg.Word.Lo): true, ei(a.tg.Word.Hi): true, {}: true}
	if a.tg.Word.Unsigned {
		set[u64Max] = true
	}
	near := func(k ep) {
		set[k] = true
		if d, ok := k.sub(ei(1)); ok {
			set[d] = true
		}
		if u, ok := k.add(ei(1)); ok {
			set[u] = true
		}
	}
	defs, _ := defsOf(s.Sub[0])
	own := map[V]bool{}
	for _, v := range defs {
		own[v] = true
	}
	var walk func(r *Region)
	walk = func(r *Region) {
		for i := range r.Stmts {
			t := &r.Stmts[i]
			read := false // a comparison of what a table holds, which the table bounds: a scanner has one for each byte it knows
			for _, x := range t.Args {
				d := a.def[a.pl(x)]
				read = read || d != nil && (d.Op == OIndex || d.Op == ORead)
			}
			for _, x := range t.Args {
				if !t.Op.IsCmp() || read {
					break
				}
				if c, ok := a.consts[x]; ok {
					near(ei(c))
				} else if x >= 0 && int(x) < len(a.fs) && !own[x] && !a.fs[x].v.bot {
					if !a.fs[x].v.nlo {
						near(a.fs[x].v.lo)
					}
					if !a.fs[x].v.phi {
						near(a.fs[x].v.hi)
					}
				}
			}
			for _, sb := range t.Sub {
				walk(sb)
			}
		}
		if r.T == TBranch {
			walk(r.Then)
			walk(r.Else)
		}
	}
	walk(s.Sub[0])
	out := make([]ep, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].lt(out[j]) })
	return out
}

// EndsAsked counts the proofs that a loop ends, for a test.
var EndsAsked tally.N

// loopReads is what a loop reads of outside itself, a function of its text: the values, those whose length and whose elements it reads, and the ends its ascriptions state.
type loopReads struct {
	used    []V
	ends    []ep
	len, el map[V]bool
}

func (a *intervals) outerReads(s *Stmt) *loopReads {
	defined := map[V]bool{}
	var used []V
	var lemmaEnds []ep
	// the components of a table the loop reads: its length by `len`, its
	// elements by a read
	readsLen, readsEl := map[V]bool{}, map[V]bool{}
	var walk func(r *Region)
	walk = func(r *Region) {
		for _, p := range r.Params {
			defined[p] = true
		}
		for _, pi := range r.Pis {
			defined[pi.V] = true
			used = append(used, pi.Of)
			if pi.Other >= 0 {
				used = append(used, pi.Other)
			}
		}
		for i := range r.Stmts {
			t := &r.Stmts[i]
			for _, v := range t.Res {
				defined[v] = true
			}
			used = append(used, t.Args...)
			used = append(used, t.Store...)
			// A TERM'S LEMMA BOUND IS ONE OF ITS CONSTANTS (pow.go): a power's
			// products lie in [−M, M], so its loop's variables, joined from them,
			// do too, and the widening stops there rather than at ∞
			// AN ASCRIPTION'S ENDS ARE CONSTANTS THE LOOP STATES: `mod`'s definition (ADR 0182) has the remainder in
			// `the (int 3 20)`, where the `mod` had its divisor, and a variable another arm passes through was bounded by it
			if t.Lemma && t.Type != "" && !PlantLemmaNoThreshold || t.Op == OThe && t.Type != "" && !PlantAscriptionNoThreshold {
				if b := a.rangeOf(t.Type); !b.bot && b.finite() {
					lemmaEnds = append(lemmaEnds, b.lo, b.hi)
				}
			}
			if len(t.Args) > 0 {
				switch t.Op {
				case OLen:
					readsLen[t.Args[0]] = true
				case ORead:
					readsEl[t.Args[0]] = true
				}
			}
			for _, sb := range t.Sub {
				walk(sb)
			}
		}
		used = append(used, r.Args...)
		if r.T == TBranch {
			used = append(used, r.Cond)
			walk(r.Then)
			walk(r.Else)
		}
	}
	walk(s.Sub[0])
	used = append(used, s.Args...)
	out := &loopReads{ends: lemmaEnds, len: readsLen, el: readsEl}
	seen := map[V]bool{}
	for _, v := range used {
		if v >= 0 && !defined[v] && !seen[v] {
			seen[v] = true
			out.used = append(out.used, v)
		}
	}
	return out
}

// PlantHaltsAskedEachRound proves that a loop ends in each round of the loop outside it, as before (TestAProgramsLoopsAreSearchedOnce).
var PlantHaltsAskedEachRound bool

// halted is whether s is proven to end, asked now where it was left to who reads it.
func (a *intervals) halted(s *Stmt) bool {
	if ask := a.haltsLater[s]; ask != nil {
		delete(a.haltsLater, s)
		EndsAsked.Inc()
		a.halts[s] = ask()
	}
	return a.halts[s]
}

// PlantHaltsAskedAgain proves a loop's end at every analysis, as before (TestAnAnalysisForTheFactsProvesNoEnd).
var PlantHaltsAskedAgain bool

// AnalysisVersionLog, when a test sets it, is called with each analysis's target (cmd/build's TestAVersionIsOneValueOfItsTargetWhichIsFreed).
var AnalysisVersionLog func(tg *emit.Target)

// runAnalysis is f's interval analysis: its facts, trips and halting as region(f.Body) leaves them. A table of them keyed on f's content and the target's
// version was built, found to answer from a wrong key, mended, and left off, nothing of a compile's cost being there (analysismemofix-2026-11-28); it was taken out
// on 2026-12-19 (nightly-2026-12-19).
func runAnalysis(tg *emit.Target, f *Func, halting bool) *intervals {
	if analysisAsked != nil {
		asked := analysisAsked(tg, f, halting)
		a := runAnalysisOf(tg, f, halting)
		asked(a)
		return a
	}
	return runAnalysisOf(tg, f, halting)
}

// analysisAsked, when a test sets it, is told of each analysis before it is made, and answers what is to be told after.
var analysisAsked func(tg *emit.Target, f *Func, halting bool) func(*intervals)

func runAnalysisOf(tg *emit.Target, f *Func, halting bool) *intervals {
	a := newIntervals(tg, f)
	a.halting = halting // the decision, which asks whether each loop ends
	if AnalysisVersionLog != nil {
		AnalysisVersionLog(tg)
	}
	if a.carried = f.carriedFor(tg); a.carried != nil {
		a.numbered = &a.carried.facts
	}
	a.region(f.Body)
	if a.carried != nil {
		a.carried.was = nil // what neither was asked for nor made again
	}
	f.keepFacts(tg, a.fs)
	return a
}

// analyse is f's facts: its last analysis's, where nothing has changed f since (lastfacts.go).
func analyse(tg *emit.Target, f *Func) []fact {
	if fs, ok := f.lastFacts(tg); ok {
		return fs
	}
	return runAnalysis(tg, f, false).fs
}

// analyseTrips is analyse with each loop's bound on its back edges.
func analyseTrips(tg *emit.Target, f *Func) ([]fact, map[*Stmt]*big.Int) {
	a := runAnalysis(tg, f, false)
	return a.fs, a.trips
}

// newIntervals prepares the analysis of f without running it.
func newIntervals(tg *emit.Target, f *Func) *intervals {
	a := &intervals{tg: tg, f: f, partOf: PartsOf(tg, f), maxLen: tg.Word.Hi, fs: make([]fact, f.NV()), def: map[V]*Stmt{}, piOf: names{},
		halts: map[*Stmt]bool{}, trips: map[*Stmt]*big.Int{}, numbered: &factTable{}, left: nowhere}
	a.made = map[V]place{}
	for _, v := range f.Params {
		a.made[v] = place{f.Body, -1}
	}
	f.Walk(func(r *Region) {
		for _, v := range r.Params {
			a.made[v] = place{r, -1}
		}
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				a.made[v] = place{r, i}
			}
		}
		for _, pi := range r.Pis {
			a.made[pi.V] = place{r, -1}
			a.piOf[pi.V] = pi.Of
			if a.piRel == nil {
				a.piRel = map[V]Pi{}
			}
			a.piRel[pi.V] = pi
		}
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				if r.Stmts[i].isTerm() {
					a.def[v] = &r.Stmts[i]
				}
			}
		}
	})
	a.earlier = earlier(f)
	// WHAT IS COMPUTED AGAIN IS ANOTHER NAME OF WHAT IT WAS, as a π is of its source (onevalue.go): one place, so that what a guard said of n and len(a) is said of the len(a) read after it. Its fact alone was carried, and
	// `n <= len(a)` left len(a) - n, whose len(a) is read again, below 0 (guardname-2026-12-24). PlantComputedAgainApart.
	if !PlantComputedAgainApart {
		for v, w := range a.earlier {
			a.piOf[v] = w
		}
	}
	// the differences some x − y reads (relSub), the only zone entries a
	// guard's need record
	a.subPairs = map[[2]V]bool{}
	for _, d := range a.def {
		if d.Op == OSub && len(d.Args) == 2 {
			x, y := a.itself(d.Args[0]), a.itself(d.Args[1])
			a.subPairs[[2]V{x, y}], a.subPairs[[2]V{y, x}] = true, true
		}
	}
	for _, d := range a.def {
		if d.Op == OCall {
			a.premisePairs(tg, d)
		}
	}
	if tg.MaxLen > 0 && tg.MaxLen < a.maxLen {
		a.maxLen = tg.MaxLen
	}
	a.held = ownReferences(f)
	a.thresh = thresholds(tg, f)
	for _, x := range f.Params {
		a.fs[x] = a.declared(f.Types[x])
		a.hostFilled(x)
		a.rowsOf(x)
	}
	return a
}

// PlantComputedAgainApart gives what is computed again a place of its own, as before (TestAGuardOfALengthIsOfEachReadOfIt).
var PlantComputedAgainApart bool

// premisePairs adds the differences of its arguments that a call's ensure reads to those a
// guard's needs record.
func (a *intervals) premisePairs(tg *emit.Target, s *Stmt) {
	p := tg.Prims.At(s.Name)
	if raw, ok := tg.Prims.Get(strings.TrimPrefix(s.Name, "#host:")); ok && p.Ensures == nil {
		p = raw
	}
	at := func(t *core.Term) (V, bool) {
		for i, n := range p.Names {
			if t.Kind == core.KName && n == t.Name && i < len(s.Args) {
				return a.itself(s.Args[i]), true
			}
		}
		return 0, false
	}
	var walk func(t *core.Term)
	walk = func(t *core.Term) {
		if t == nil || t.Kind != core.KApp {
			return
		}
		if t.Op().Kind == core.KName && len(t.Args()) == 2 && emit.ArithOp(t.Op().Name, 2) == "sub" {
			x, ok1 := at(t.Args()[0])
			y, ok2 := at(t.Args()[1])
			if ok1 && ok2 {
				a.subPairs[[2]V{x, y}], a.subPairs[[2]V{y, x}] = true, true
			}
		}
		for _, k := range t.Args() {
			walk(k)
		}
	}
	walk(p.Ensures)
}

// flatOf is a declared type as the storage has it: C's array of structs is one table of their fields (ADR 0323), and a table of records, asked what its elements are, said nothing of what C may have written in it.
func flatOf(tg *emit.Target, ty string) string {
	if PlantRowsDeclaredWhole {
		return ty
	}
	return tg.Flat(ty)
}

// PlantRowsDeclaredWhole reads a table of structs' elements off its record (TestATableOfStructsCWritesIsReadBack).
var PlantRowsDeclaredWhole bool

// declared is what a declared type says of a value: an integer range, or a
// table's length and element range.
func (a *intervals) declared(ty string) fact {
	ty = flatOf(a.tg, ty)
	out := topFact
	out.v = a.rangeOf(ty)
	if e := ElemOf(a.tg, unbuffer(ty)); e != "" {
		out.hasLn, out.ln = true, rangeIV(0, a.maxLen)
		out.hasEl, out.el = true, a.rangeOf(e)
		if x, nested := innermost(a.tg, e); nested { // a table's elements, tables: the range is of the integers in them
			out.el = a.signedOr(a.rangeOf(x), ty)
			if x == "int" {
				out.el = rangeIV(a.tg.Word.Lo, a.tg.Word.Hi)
			}
		}
		// A TABLE'S ELEMENT IS HELD IN A WORD (tables.md §2.3, the book's §13):
		// every store into one owes its value in the word, and a host's table
		// is its word's array, so an `Array(Int)`'s element, ℤ by its set since
		// ADR 0147, lies in the signed word by its storage. `position(t ∈
		// Array(Int), x ∈ Int)` compares t[i] with an x of any size, and the
		// comparison widens t[i], which ⊤ refused
		if e == "int" && !PlantElementTop {
			out.el = rangeIV(a.tg.Word.Lo, a.tg.Word.Hi)
		}
		switch {
		case PlantTableSetUnassumed:
			out.el = ivTop
		case PlantTableSetNarrowed && out.el.finite():
			if h, ok := out.el.hi.sub(ei(1)); ok {
				out.el = rangeE(out.el.lo, h)
			}
		}
	}
	// AND A MAP'S VALUE, which a map literal's read returns: its cells are
	// words by storage as a table's are, so an `Int` value lies in the signed
	// word (a built map's reads are its inserted values, ORead)
	if _, v, ok := core.MapTypes(unbuffer(ty)); ok && !PlantElementTop {
		of := []string{v}
		if ps := core.ProdTypes(v); ps != nil { // a product's, the hull of its components'
			of = ps
		}
		out.hasEl, out.el = true, ivBot
		var xs []iv
		for _, c := range of {
			r := a.rangeOf(c)
			if c == "int" {
				r = rangeIV(a.tg.Word.Lo, a.tg.Word.Hi)
			}
			out.el = joinIV(out.el, r)
			xs = append(xs, r)
		}
		out.cols = toColumns(xs)
	}
	return out
}

// PlantMapLiteralDeclared reads a map literal's values as its type's range, the word: a literal past it is then read inside it
// (TestAMapLiteralsValuesAreItsEntries).
var PlantMapLiteralDeclared bool

// innermost is the set of the integers a set of tables of tables holds, nested false where ty is no table.
//
// A TABLE OF TABLES' RANGE IS OF ITS INNERMOST INTEGERS (nested-2026-12-12). t ∈ [0, n) → ([0, m) → S) is t ∈ Σᵢ[0, mᵢ) → S by currying, and
// the analysis's `el` is the hull of its image; indexed once it is a table of the same hull. Held as ⊤, the range of a grid's cells was lost
// and `g[r][c]` of g ∈ Array(Array(0..9)) was any integer. Who reads `el` to choose how an element is held asks holdsTables first: there the
// element is a table. PlantInnerRangeUnread holds it as ⊤.
func innermost(tg *emit.Target, ty string) (string, bool) {
	nested := false
	for !PlantInnerRangeUnread {
		e := ElemOf(tg, unbuffer(ty))
		if e == "" {
			break
		}
		ty, nested = e, true
	}
	return ty, nested
}

// holdsTables is whether v is a table whose elements are tables.
func holdsTables(tg *emit.Target, f *Func, v V) bool {
	if v < 0 || int(v) >= len(f.Types) {
		return false
	}
	e := ElemOf(tg, unbuffer(f.Types[v]))
	return e != "" && ElemOf(tg, unbuffer(e)) != ""
}

// cells is what v puts in the table t that holds it: the integer, or a table's own, held as t's type says its rows are.
func (a *intervals) cells(t, v V, f fact) iv {
	if PlantInnerRangeUnread || v < 0 || int(v) >= len(a.f.Types) || ElemOf(a.tg, unbuffer(a.f.Types[v])) == "" {
		return f.v
	}
	if !f.hasEl {
		return ivTop
	}
	return a.signedOr(f.el, a.f.Types[t])
}

// onlyZeros says v is the table of a slot no constructor selected, on every path to it. NO PROGRAM READS ITS LENGTH, so it has none in a join with the arms that chose the slot (OZero above); but a slot that is owned beside them is
// a copy (contract.go), and the copy reads it: a `len` that runs is of the empty table, 0. Said to be of nothing, the copy was as long as the other arm's table, and its storage of 9 bytes was used again as one of 200,000
// (reuse.go): a legal program ended in a segmentation fault on windows (corners-2026-12-25). PlantZeroCopiedLong.
func (a *intervals) onlyZeros(v V) bool {
	d := a.def[v]
	if d == nil || PlantZeroCopiedLong {
		return false
	}
	if d.Op != OIf || len(d.Res) != 1 {
		return d.Op == OZero
	}
	for _, sub := range d.Sub {
		for _, x := range exitsOf(sub, TYield) {
			if len(x) != 1 || !a.onlyZeros(x[0]) {
				return false
			}
		}
	}
	return true
}

// PlantZeroCopiedLong says nothing of the length of such a table, as before (cmd/gen, TestARowFindsTheWrongAnswers).
var PlantZeroCopiedLong bool

// globalInts are GlobalInts, a literal read once.
func (a *intervals) globalInts(s *Stmt) ([]*big.Int, bool) {
	if s.Op != OGlobal {
		return nil, false
	}
	if xs, ok := a.ints[s.Lit]; ok {
		return xs, true
	}
	xs, ok := GlobalInts(s)
	if ok {
		if a.ints == nil {
			a.ints = map[*core.Term][]*big.Int{}
		}
		a.ints[s.Lit] = xs
	}
	return xs, ok
}

// entries is what a literal table t may hold at an index in i: t(i) ∈ hull t([a, b]) for i ∈ [a, b], where the whole table's hull is the image of all its indices (α of a
// composite is below the composite of the αs). At a known index it is that entry: a power of ten read from its table at 0 was known as 1..10^18 where an inlined definition is a
// block and its argument a value, and a product by it left the words (intdecimal-2026-12-13). ⊤ where t is no literal, or is a place, whose entries a store may have changed, and past 64 indices.
func (a *intervals) entries(t V, i iv) iv {
	t = a.pl(t)
	d := a.def[t]
	if d == nil || len(d.Res) != 1 || d.Res[0] != t || !strings.HasPrefix(a.f.Types[t], "array ") || PlantEntryIsTheTables {
		return ivTop
	}
	xs, static := a.globalInts(d) // static data is a literal's too (ledger's 10^4, read of a table made static, was any of its powers: f64text-2026-12-23)
	if !static && d.Op != OArray {
		return ivTop
	}
	i = meetIV(i, rangeIV(0, int64(max(len(d.Args), len(xs)))-1))
	if i.bot || !i.finite() {
		return ivTop
	}
	lo, hi := i.lo.big().Int64(), i.hi.big().Int64()
	if hi-lo > 64 {
		return ivTop
	}
	out := ivBot
	if static {
		for _, x := range xs[lo : hi+1] {
			out = joinIV(out, a.signedOr(pointIV(x), a.f.Types[t]))
		}
		return out
	}
	for _, v := range d.Args[lo : hi+1] {
		out = joinIV(out, a.cells(t, v, a.fs[v]))
	}
	return out
}

// PlantEntryIsTheTables knows a read of a literal table at a known index by the whole table's range (TestAReadOfALiteralTableIsItsEntries).
var PlantEntryIsTheTables bool

// signedOr is x where it lies in the signed word, and no fact where it does not: an element in the unsigned word or past it is held by its
// table's class (words.go, ztable.go), which reads one level. Where the rows' own type says the unsigned word, as a numeral's digits' does
// (K(ℕ*), ADR 0106), every row is held so and the range is a fact: a table of numerals' digits (ADR 0189 item 6). PlantRowDigitsUnread.
func (a *intervals) signedOr(x iv, ty string) iv {
	if x.bot || x.within(ei(a.tg.Word.Lo), ei(a.tg.Word.Hi)) {
		return x
	}
	if e, _ := innermost(a.tg, ty); ty != "" && x.within(ep{}, u64Max) && a.tg.ValueType(e) == core.U64Type && !PlantRowDigitsUnread {
		return x
	}
	return ivTop
}

// PlantRowDigitsUnread has no range of a row's digits in the unsigned word (TestATableOfNumerals).
var PlantRowDigitsUnread bool

// PlantInnerRangeUnread holds nothing of a table inside a table (TestATableOfTablesKeepsItsCellsRange).
var PlantInnerRangeUnread bool

// PlantTableSetUnassumed reads a declared table's element as ⊤, its set unassumed; PlantTableSetNarrowed narrows it by one at
// its top (emit's TestATablesSetIsAFormula, the old layer's faults of the same names moved to the compiler that ships).
var PlantTableSetUnassumed, PlantTableSetNarrowed bool

// PlantElementTop reads an `Array(Int)`'s element as ⊤, as before: chapter 13's
// position is then refused at its comparison (TestATablesElementIsAWord).
var PlantElementTop bool

// rangeOf is the interval a type denotes: its declared range read exactly
// (U's top, 2⁶⁴ − 1, included), the realization's own range for a u64, and ⊤
// otherwise.
func (a *intervals) rangeOf(ty string) iv {
	if ty == unmade {
		return ivBot
	}
	// A RANGE'S ENDS, an infinite one included: `Nat` is [0, +∞], which ⊤ lost,
	// so a parameter in ℕ began knowing nothing of its sign
	// (resultclaim-2026-11-02). An end past E is the infinity on its side.
	if i, ok := saidIV(ty); ok {
		return i
	}
	if a.tg.ValueType(ty) == core.U64Type {
		return ivU
	}
	return ivTop
}

// saidIV is the interval of a range as a type spells it, `int LO HI`, either end of which may be infinite.
func saidIV(ty string) (iv, bool) {
	lo, hi, ok := core.RangeEnds(ty)
	if !ok {
		return ivTop, false
	}
	out := iv{nlo: lo == nil, phi: hi == nil}
	if lo != nil {
		l, okl := fromBig(lo)
		out.lo, out.nlo = l, !okl
	}
	if hi != nil {
		h, okh := fromBig(hi)
		out.hi, out.phi = h, !okh
	}
	return out.norm(), true
}

func (a *intervals) facts(vs []V) []fact {
	out := make([]fact, len(vs))
	for i, v := range vs {
		out[i] = a.fs[v]
	}
	return out
}

func joinAll(acc []fact, has bool, fs []fact) []fact {
	if !has {
		return append([]fact(nil), fs...)
	}
	for i := range acc {
		if i < len(fs) {
			acc[i] = joinF(acc[i], fs[i])
		}
	}
	return acc
}

// never gives the results of a statement that never completes the fact ⊥: the
// join of its exits, of which none is reached, is the join's identity (book
// finding 128). What follows it is unreachable, every transfer function is
// strict in ⊥, and each operation there is proven, ⊥ being inside every set,
// as an unreachable region's are (dead). Read as ⊤, the code after a loop that
// only crashes was refused on windows and computed in ℤ on Go.
func (a *intervals) never(res []V) {
	if PlantNeverIsTop {
		a.set(res, nil)
		return
	}
	for _, v := range res {
		a.fs[v] = fact{v: ivBot, ln: ivBot, el: ivBot, hasLn: true, hasEl: true}
	}
}

// PlantNeverIsTop gives a statement that never completes ⊤, as before: the code
// after a loop that only crashes is then refused on windows
// (TestWhatFollowsALoopThatNeverExitsIsUnreachable).
var PlantNeverIsTop bool

func (a *intervals) set(res []V, fs []fact) {
	for i, v := range res {
		if i < len(fs) {
			a.fs[v] = fs[i]
		} else {
			a.fs[v] = topFact
		}
	}
}

// region evaluates r and returns what it yields.
func (a *intervals) region(r *Region) ([]fact, bool) {
	if RegionLeft != nil {
		defer a.leaves(r)()
	}
	var saved []savedFact
	for _, pi := range r.Pis {
		x := a.fs[pi.Of]
		if pi.Len {
			if x.hasLn {
				x.ln = narrowIV(x.ln, pi.Rel, a.fs[pi.Other].v)
			}
		} else {
			x.v = narrowIV(x.v, pi.Rel, a.fs[pi.Other].v)
			// What the guard says of the compared value, it says of what that
			// value was computed from: backward, on this arm only. And `Of Rel
			// Other` is `Other flip(Rel) Of`: lowering makes a π only for a value
			// the arm reads, so the other side (the sieve's i·i against n) is
			// narrowed here, and propagated backward from.
			saved = a.back(pi.Of, x.v, saved, 3)
			if pi.Other >= 0 {
				o := narrowIV(a.fs[pi.Other].v, flip(pi.Rel), a.fs[pi.Of].v)
				saved = a.back(pi.Other, o, saved, 3)
			}
		}
		a.fs[pi.V] = x
		// AN ARM WHOSE π IS EMPTY IS NEVER TAKEN: the π is its source
		// restricted to the guard (Theorem E), and no value satisfies it.
		if (!pi.Len && x.v.bot) || (pi.Len && x.hasLn && x.ln.bot) {
			a.restore(saved)
			a.dead(r)
			return nil, false
		}
	}
	fr := &frame{r: r, saved: saved, out: a.frame}
	a.frame = fr
	defer func() { a.frame = fr.out; a.restore(fr.saved) }()
	outer := a.cur
	a.cur = r
	// THE COMPARISONS ASSUMED IN THIS PASS ALONE: a loop's body is evaluated once a round, and a comparison of the last round reads
	// terms whose facts are that round's until this one reaches them (propagate.go)
	delete(a.cmps, r)
	for i := range r.Stmts {
		fr.at = i
		a.stmt(&r.Stmts[i])
		a.cur = r
	}
	fr.at = len(r.Stmts)
	a.cur = outer
	switch r.T {
	case TYield:
		a.atEnd(r, fr.saved)
		return a.facts(r.Args), true
	case TBreak, TContinue:
		lc := a.loops[len(a.loops)-1]
		fs := a.facts(r.Args)
		if r.T == TBreak {
			lc.brk, lc.hasBrk = joinAll(lc.brk, lc.hasBrk, fs), true
		} else {
			lc.cont, lc.hasCont = joinAll(lc.cont, lc.hasCont, fs), true
			// EVERY EVALUATED BACK EDGE IS RECORDED, a loop's with no variables too: a continue with no record is a dead arm
			// (sct.go's terminates), and one that staging left with no variable (the evaluator's constants propagated,
			// `loop i = 0 { …; i % 2 == 0 -> again(i) }`) was read as dead, its loop counted as halting (viagen-2026-12-06)
			if lc.at != nil && (lc.params != nil || !PlantParamlessLoopHalts) {
				pre := a.facts(lc.params)
				lc.pre, lc.hasPre = joinAll(lc.pre, lc.hasPre, pre), true
				if lc.at != nil {
					lc.at[r] = [2][]fact{fs, pre}
				}
			}
		}
	case TBranch:
		y1, ok1, e1 := a.arm(r.Cond, true, r.Then)
		y2, ok2, e2 := a.arm(r.Cond, false, r.Else)
		a.pastArms(e1, e2, ok1, ok2)
		if ok1 || ok2 {
			a.atEnd(r, fr.saved)
		}
		switch {
		case ok1 && ok2:
			return joinAll(y1, true, y2), true
		case ok1:
			return y1, true
		case ok2:
			return y2, true
		}
	}
	return nil, false
}

// arms evaluates a conditional statement: each arm under its condition, and what it gives the join of what they yield.
func (a *intervals) arms(s *Stmt) {
	y1, ok1, e1 := a.arm(s.Args[0], true, s.Sub[0])
	y2, ok2, e2 := a.arm(s.Args[0], false, s.Sub[1])
	a.pastArms(e1, e2, ok1, ok2)
	switch {
	case ok1 && ok2:
		a.set(s.Res, joinAll(y1, true, y2))
	case ok1:
		a.set(s.Res, y1)
	case ok2:
		a.set(s.Res, y2)
	default:
		a.never(s.Res) // neither arm yields: the join of no exits
	}
}

// stmt is a statement's transfer. ITS ARGUMENTS' FACTS STAND ON ONE STACK, the analysis's own, and not each in a slice of the heap: they are read while the statement is evaluated and not after, and those of the statements inside it stand above. They
// were an eighth of all that a compile with its proofs known allocated (argstack-2026-12-31). What is kept of a statement is copied. PlantArgsOverwritten.
func (a *intervals) stmt(s *Stmt) {
	at := len(a.args)
	for _, v := range s.Args {
		a.args = append(a.args, a.fs[v])
	}
	if PlantArgsWrittenEarly {
		overwritten(a.args[at:])
	}
	a.stmtOf(s, a.args[at:len(a.args):len(a.args)])
	if PlantArgsOverwritten {
		overwritten(a.args[at:])
	}
	a.args = a.args[:at]
}

// PlantArgsOverwritten writes over them once the statement is evaluated: no fault, and every program's code is the same with it on (TestAStatementsArgumentsAreNotKept).
var PlantArgsOverwritten bool

// PlantArgsWrittenEarly writes over them before it is, a fault, by which the test is known to see one (TestAStatementsArgumentsAreNotKept).
var PlantArgsWrittenEarly bool

func overwritten(args []fact) {
	for i := range args {
		args[i] = fact{v: ivTop}
	}
}

func (a *intervals) stmtOf(s *Stmt, args []fact) {
	one := func(f fact) {
		// A STATEMENT'S LEMMA IS A FACT OF ITS VALUE: a power's product's (pow.go), what the prover says of an operation's fit, and what a library's step was proven with (fit.go)
		if s.Lemma && s.Type != "" {
			f.v = meetIV(f.v, a.rangeOf(s.Type))
		}
		if w, ok := a.earlier[s.Res[0]]; ok { // the same operation of the same values (onevalue.go)
			if m := meetIV(f.v, a.fs[w].v); !m.bot {
				f.v = m
			}
		}
		a.fs[s.Res[0]] = f
	}
	if s.Mode == MWrapPair && len(s.Res) == 1 {
		one(fact{v: rangeE(ep{}, u64Max)}) // the unsigned residue mod 2⁶⁴ (Fuse, pairs.go)
		return
	}
	if s.Mode == MWrap && len(s.Res) == 1 {
		// A FUSED OPERATION holds the signed residue of ℤ's result at the
		// target's wrap width (Fuse): S_W, whatever its operands.
		one(fact{v: wrapIV(a.tg.WrapWidth)})
		return
	}
	switch s.Op {
	case OConst:
		// an integer literal first: the analysis's fixed point meets every
		// constant at every iteration, and this is its one cheap path
		if s.Lit.Kind == core.KInt && !strings.HasPrefix(a.f.Types[s.Res[0]], "array ") { // a small one may be held as its numeral too
			one(fact{v: exactIV(s.Lit.Int)})
			break
		}
		// A NUMERAL IN READ-ONLY DATA (ADR 0157): its length and its digits,
		// every entry in [0, B), as any numeral's
		if c, ok := ConstValue(s.Lit); ok && ElemOf(a.tg, a.f.Types[s.Res[0]]) != "" {
			bits := 64
			if b, err := a.tg.DigitBits(); err == nil {
				bits = b
			}
			t := NumeralOf(c, bits)
			hi := ep{}
			for _, d := range t {
				if e, ok := fromBig(new(big.Int).SetUint64(d)); ok && e.cmp(hi) > 0 {
					hi = e
				}
			}
			one(fact{v: topFact.v, ln: exactIV(int64(len(t))), hasLn: true, el: rangeE(ep{}, hi), hasEl: true})
		} else if s.Lit.Kind == core.KInt {
			one(fact{v: exactIV(s.Lit.Int)})
		} else if c, ok := ConstValue(s.Lit); ok {
			if e, ok := fromBig(c); ok {
				one(fact{v: rangeE(e, e)})
			} else {
				one(topFact)
			}
		} else {
			one(topFact)
		}
	case OGlobal:
		// A TABLE OF CONSTANTS AS STATIC DATA carries its literal (consttables-research): its facts are the literal's, as the
		// `array` of those constants it replaces has them
		if xs, ok := a.globalInts(s); ok && !PlantGlobalFactsDeclared {
			out := fact{v: ivTop, hasLn: true, ln: exactIV(int64(len(xs))), hasEl: true, el: ivBot}
			for _, x := range xs {
				out.el = joinIV(out.el, pointIV(x))
			}
			one(out)
			break
		}
		one(a.declared(a.f.Types[s.Res[0]]))
	case OAdd:
		one(fact{v: a.relate(s, addIV(args[0].v, args[1].v))})
	case OSub:
		one(fact{v: a.relate(s, a.relSub(s.Args[0], s.Args[1], subIV(args[0].v, args[1].v)))})
	case OMul:
		var v iv
		if a.pl(s.Args[0]) == a.pl(s.Args[1]) && !PlantSquareBox {
			v = a.relate(s, sqIV(args[0].v)) // one operand twice: its square
		} else {
			v = a.relate(s, mulIV(args[0].v, args[1].v))
		}
		one(fact{v: v})
	case OPow:
		one(fact{v: powIV(args[0].v, args[1].v)})
	case ONeg:
		one(fact{v: negIV(args[0].v)})
	case ODiv:
		q := divIV(args[0].v, args[1].v)
		if top, ok := a.numeralQuotient(s.Args[0], s.Args[1]); ok {
			q = meetIV(q, rangeE(ei(0), top))
		}
		one(fact{v: a.relate(s, q)})
	case ORem:
		one(fact{v: remIV(args[0].v, args[1].v)})
	case OAnd:
		one(fact{v: andZ(args[0].v, args[1].v)})
	case OOr:
		one(fact{v: orZ(args[0].v, args[1].v)})
	case OXor:
		one(fact{v: xorZ(args[0].v, args[1].v)})
	case ONot:
		one(fact{v: notZ(args[0].v)})
	case OShl:
		one(fact{v: shlZ(args[0].v, args[1].v)})
	case OShr:
		one(fact{v: shrZ(args[0].v, args[1].v)})
	case OMod:
		one(fact{v: modZ(args[0].v, args[1].v)})
	case OEq, ONe, OLt, OLe, OGt, OGe:
		one(fact{v: rangeIV(0, 1)})
	case OCall:
		defer func() {
			for _, v := range s.Res {
				a.hostFilled(v)
			}
		}()
		p := a.tg.Prims.At(s.Name)
		// A LENT STATEMENT'S VALUE comes after the buffers it is lent, whose versions the λ's fixpoint gives (below); taken as its first result, a buffer
		// lent to JavaScript's forEach had the length of the table it walks (dups-2026-12-20). PlantLentStatementFirst.
		if k := p.Lends(); k > 0 && p.Kind == "stmt" && len(s.Args) > p.Value && len(s.Res) > k && !PlantLentStatementFirst {
			out := args[p.Value]
			if out.hasEl {
				out.el = ivTop
				if len(p.Args) > p.Value {
					if lo, hi, ok := core.IntRange(ElemOf(a.tg, unbuffer(flatOf(a.tg, p.Args[p.Value])))); ok {
						out.el = rangeIV(lo, hi)
					}
				}
				out.cols = columns{}
			}
			for i := 0; i < k; i++ {
				a.fs[s.Res[i]] = topFact
				for _, x := range s.Args {
					if outs, ok := a.lentOut[x]; ok && i < len(outs) {
						a.fs[s.Res[i]] = outs[i]
					}
				}
			}
			a.fs[s.Res[k]] = out
			return
		}
		if p.Kind == "stmt" && len(s.Args) > p.Value {
			// A statement's value is its argument, and the host may have written
			// into it: what it holds is what its declaration allows.
			out := args[p.Value]
			if out.hasEl {
				out.el = ivTop
				if len(p.Args) > p.Value {
					if lo, hi, ok := core.IntRange(ElemOf(a.tg, unbuffer(flatOf(a.tg, p.Args[p.Value])))); ok {
						out.el = rangeIV(lo, hi)
					}
				}
				out.cols = columns{}
			}
			one(out)
			return
		}
		if d := a.def[slices.Concat(s.Args, []V{-1})[0]]; s.Name == "utf8-encode" && d != nil && d.Op == OConst && d.Lit != nil && d.Lit.Kind == core.KStr && len(d.Lit.Str) > 0 && !PlantConstantTextsBytesAny {
			b := []byte(d.Lit.Str) // a text written out is its bytes, which staging reads where it is given the text and here is read where a body opened is
			one(fact{v: ivTop, hasLn: true, ln: exactIV(int64(len(b))), hasEl: true, el: rangeIV(int64(slices.Min(b)), int64(slices.Max(b)))})
			return
		}
		// THE UNSIGNED WORD'S OPERATIONS ARE ℤ'S on the integers they hold:
		// wordsel selected each one only where the ring homomorphism ℤ → ℤ/2⁶⁴
		// agrees with ℤ (ADR 0026), so its transfer is ℤ's, on non-negative
		// operands. The conversions are the identity. A big value's remainder
		// by a word is bounded by the word (`big%-small`, |r| < |b|).
		if len(s.Res) == 1 {
			// THE MASK AND THE SHIFT, which SelectShifts writes for a division
			// and a remainder by 2ᵏ (shiftdiv-2026-09-03): their laws, or every
			// value computed from a split carry is ⊤ (irstep4c).
			if len(args) == 2 {
				switch emit.ArithOp(s.Name, 2) {
				case "and":
					one(fact{v: andIV(args[0].v, args[1].v)})
					return
				case "shr":
					one(fact{v: shrIV(args[0].v, args[1].v)})
					return
				}
			}
			switch s.Name {
			case "big-of", "big-word", "big-unsigned", "big-of-u64":
				// the inclusion ι : S ↪ ℤ and its retraction r on S: each the
				// identity on the integer, so the result's fact is the
				// argument's (ADR 0079 item 4; r is placed only where that
				// fact is inside S)
				if len(args) == 1 {
					one(fact{v: args[0].v})
					return
				}
			case "u64-of", "int-of-u64":
				if len(args) == 1 {
					if s.Name == "u64-of" {
						one(fact{v: u64Of(args[0].v)})
					} else {
						one(fact{v: intOfU64(args[0].v)})
					}
					return
				}
			case "u64>>":
				if len(args) == 2 {
					one(fact{v: shrZ(args[0].v, args[1].v)})
					return
				}
			case "u64&", "u64|", "u64^", "u64<<":
				// selected only where the result is proven in U, on operands there:
				// ℤ's operation on non-negative integers
				if len(args) == 2 {
					f := map[string]func(iv, iv) iv{"u64&": andZ, "u64|": orZ, "u64^": xorZ, "u64<<": shlZ}[s.Name]
					one(fact{v: f(args[0].v, args[1].v)})
					return
				}
			case "u64+", "u64-", "u64*", "u64/", "u64%":
				if len(args) == 2 {
					v := u64Arith(s.Name, args[0].v, args[1].v)
					// AND THE TWO-DIGIT LEMMA ON THE UNSIGNED WORD (ADR 0124): at
					// B = 2³² a numeral's step is the word's, u64/ of u64+ of a
					// u64* by B, the same integers as ODiv's
					if s.Name == "u64/" {
						if top, ok := a.numeralQuotient(s.Args[0], s.Args[1]); ok {
							v = meetIV(v, rangeE(ei(0), top))
						}
					}
					one(fact{v: v})
					return
				}
			case "big-mod", "big%", "big/", "big&", "big|", "big⊕":
				// the rung's operation is ℤ's on the same integers, and its result
				// no longer than its operands, so nothing bounds it but ℤ's rule
				// (rational-2026-11-29: `a mod v` read back into the word)
				if len(args) == 2 && !PlantRungOpaque {
					f := map[string]func(iv, iv) iv{"big-mod": modZ, "big%": remIV, "big/": divIV,
						"big&": andZ, "big|": orZ, "big⊕": xorZ}[s.Name]
					one(fact{v: f(args[0].v, args[1].v)})
					return
				}
			case "big%-small":
				if len(args) == 2 {
					one(fact{v: remIV(ivTop, args[1].v)})
					return
				}
			}
		}
		for j, v := range s.Res {
			ty := p.Result
			if len(p.Results) >= 2 && j < len(p.Results) {
				ty = p.Results[j]
			}
			// A KEPT DEFINITION'S NUMERAL is ℤ at the call and, once held,
			// its carrier: the value's own type, its digits in [0, B)
			// (keep.go's keptNumerals, LowerLimbs)
			if (ty == core.BigType || p.Kind == emit.ProcessKind && a.tg.ValueType(ty) == core.BigType) && ElemOf(a.tg, a.f.Types[v]) != "" { // and a message's number (heldInMessages)
				ty = a.f.Types[v]
			}
			if p.Kind == emit.ProcessKind && numeralTableType(a.tg, a.f.Types[v]) { // and a message's table of them
				ty = a.f.Types[v]
			}
			if p.Program && ty == "any" { // a body not finished, whose answer is told where it is called (bodies.go)
				ty = a.f.Types[v]
			}
			a.fs[v] = a.declared(ty)
			// A MESSAGE'S INTEGER IS IN THE WORD: `send` owes it, being refused what is past it (W5), whatever set it was said to be of
			if op, _ := opOf(s); op == core.ReceiveName && a.tg.ValueType(ty) == "int" {
				a.fs[v].v = meetIV(a.fs[v].v, iv{lo: ei(a.tg.Word.Lo), hi: ei(a.tg.Word.Hi)})
			}
		}
		// A LENT BUFFER'S LAST VERSION, b′, the call's first result: the
		// fixpoint of its region (fn), never the operand's fact
		if k := p.Lends(); k > 0 && len(s.Res) >= k {
			for _, x := range s.Args {
				for i, out := range a.lentOut[x] {
					if i < k {
						a.fs[s.Res[i]] = out
					}
				}
			}
			// the fault: b′ read as the buffer before the call, its zero fill
			if PlantLentSuccessorStale && p.LendArg+k <= len(s.Args) {
				for i := 0; i < k; i++ {
					a.fs[s.Res[i]] = a.fs[s.Args[p.LendArg+i]]
				}
			}
		}
		// A PRIMITIVE'S `ensures` holds at every call the IR sees: it is assumed
		// where the primitive's `where` was discharged (ADR 0028), and every one
		// was, or the program was refused. `hex.EncodedLen`'s (= result (* 2 n))
		// is what bounds a buffer sized by it.
		if p.Ensures != nil && len(s.Res) == 1 {
			env := map[string]iv{}
			for j, nm := range p.Names {
				if j < len(args) {
					env[nm] = args[j].v
				}
			}
			a.fs[s.Res[0]].v = meetIV(a.fs[s.Res[0]].v, ensuresBound(p.Ensures, env))
		}
		// AND A PRODUCT'S COMPONENTS (a borrow's buffer handed back first):
		// `result#j <= len(result#k)` and `len(result#k) = len(a)`, ReadAt's
		// count bounded by the buffer it fills, which is as long as the one
		// lent (cmp on JavaScript, probes-2026-11-19)
		if !PlantComponentEnsuresIgnored {
			switch raw, ok := a.tg.Prims.Get(strings.TrimPrefix(s.Name, "#host:")); {
			case p.Ensures != nil && (len(s.Res) > 1 || len(s.Res) == 1 && len(p.Results) <= 1 && !PlantResultsLengthNoFact):
				a.componentEnsures(p, s.Args, args, s.Res, nil)
			case strings.HasPrefix(s.Name, "#host:") && ok && raw.Ensures != nil && len(raw.InPlace) > 0:
				// the host's call of a borrow (threadedCall): the core's
				// declaration states the ensure over its results, the
				// handed-back buffer first, which here is its argument's
				// storage, in place
				a.componentEnsures(raw, s.Args, args, s.Res, raw.InPlace)
			}
		}
	case OIndex:
		t := args[0]
		switch {
		case t.hasEl && holdsTables(a.tg, a.f, s.Args[0]) && !PlantInnerRangeUnread:
			one(fact{v: ivTop, hasLn: true, ln: rangeIV(0, a.maxLen), hasEl: true, el: t.el}) // the inner table, its integers the whole's
		case t.hasEl:
			one(fact{v: meetIV(a.column(t, s.Args[1]), a.entries(s.Args[0], args[1].v))})
		default:
			one(topFact)
		}
	case OLen:
		out := fact{v: rangeIV(0, a.maxLen)}
		if args[0].hasLn {
			out.v = meetIV(args[0].ln, out.v)
		}
		if a.onlyZeros(s.Args[0]) {
			out.v = exactIV(0)
		}
		one(out)
	case OArray:
		out := fact{v: ivTop, hasLn: true, ln: exactIV(int64(len(args))), hasEl: true, el: ivBot}
		for j, x := range args {
			out.el = joinIV(out.el, a.cells(s.Res[0], s.Args[j], x))
		}
		one(out)
	case OMap, OKeys:
		out := a.declared(a.f.Types[s.Res[0]])
		// A LITERAL'S VALUES ARE THE HULL OF ITS ENTRIES, as a table literal's (OArray): its type's range is the word where the
		// map's value class has not yet been chosen, and a literal past it (10³⁰ + n) read [−2⁶³, 2⁶³) (mapvalues-2026-12-17).
		// PlantMapLiteralDeclared.
		if _, v, ok := core.MapTypes(unbuffer(a.f.Types[s.Res[0]])); s.Op == OMap && ok && !core.IsProd(v) && out.hasEl && !PlantMapLiteralDeclared {
			out.el = ivBot
			for j := 1; j < len(args); j += 2 {
				out.el = joinIV(out.el, args[j].v)
			}
		}
		one(out)
	case ORead:
		// A MAP'S CELLS are its inserted values: `build-map` is the only
		// allocator and starts empty, `insert` the only store, and the buffer is
		// linear (ADR 0018), so every value a read can return was inserted. An
		// absent key's payload is a value the program cannot observe (spec §5.3),
		// so the hull bounds every payload that is read.
		// A PRODUCT'S SLOTS each have their own hull (columns.go).
		a.fs[s.Res[0]] = fact{v: rangeIV(0, 1)}
		for k, x := range args[0].read(len(s.Res) - 1) {
			a.fs[s.Res[1+k]] = fact{v: x}
		}
	case OSet:
		out := args[0]
		if out.hasEl {
			x := a.cells(s.Args[0], s.Args[2], args[2])
			out.cols = a.stored(out, s.Args[1], x)
			out.el = joinIV(out.el, x) // a weak update: smashing
		}
		one(out)
	case OInsert:
		out := args[0]
		if out.hasEl && !s.Removes() { // a removal puts nothing in
			xs := out.columns(len(args) - 2)
			for k, x := range args[2:] {
				xs[k] = joinIV(xs[k], x.v) // a weak update, as a store's
				out.el = joinIV(out.el, x.v)
			}
			out.cols = toColumns(xs)
		}
		one(out)
	case OCellRef, OCellFresh:
		one(topFact) // an address: no integer
		// A REFERENCE ONLY THE PROGRAM WRITES holds its initial value, joined
		// with what is stored through it (OCellSet)
		if _, own := a.held[s.Res[0]]; own {
			x := exactIV(0) // a fresh cell's zero
			if s.Op == OCellRef && len(s.Args) == 1 {
				x = args[0].v
			}
			a.held[s.Res[0]] = joinIV(a.held[s.Res[0]], x)
		}
	case OCellSet:
		if _, own := a.held[s.Args[0]]; own && !PlantCellReadUnjoined {
			a.held[s.Args[0]] = joinIV(a.held[s.Args[0]], args[1].v)
		}
	case OCellGet:
		if h, own := a.held[s.Args[0]]; own && s.Lit == nil {
			out := topFact
			out.v = h
			one(out)
			return
		}
		// A STRUCT CELL'S LEAF: its set (llvm.md §6b).
		if s.Lit != nil {
			if lt := a.partOf(s); lt != "" {
				one(a.declared(lt))
				return
			}
		}
		// WHAT THE HOST WROTE (spec/local.md §5): a value of the cell's type,
		// and nothing more is known of it. The cell's element set is that type
		// (a C type's full range on LLVM, ADR 0112), where the read's own type
		// may be the bare word.
		if e := core.CellElem(a.f.Types[s.Args[0]]); e != "" {
			d := a.declared(e)
			// AND A CELL OF AN INTEGER IS A PLACE OF THE HOST'S, its word: an `Int` is ℤ
			// and a place holds what fits it, as a table's element does (declared)
			if e == "int" && !PlantCellTop {
				d.v = rangeIV(a.tg.Word.Lo, a.tg.Word.Hi)
			}
			one(d)
		} else {
			one(a.declared(a.f.Types[s.Res[0]]))
		}
	case OThe:
		// ABOVE THE WORD an ascription tells only the one set the program
		// enforces (ADR 0029), which this domain does not know: its own type
		// would be a false premise (h declared 2¹⁰⁰ in a program enforcing
		// 2²⁰¹ may return 2¹⁵⁰). Within the word it is the type. Either way
		// the value is its operand's, and its representation the fact's
		// (ADR 0079). A range with an infinite end is enforced nowhere (ADR
		// 0029 item 2: α of it is ℤ), so it tells nothing either: read as its
		// type, an export's own `Nat` result proved its own claim
		// (resultclaim-2026-11-02).
		if len(s.Args) == 3 { // a claimed binder with a computed end (eval's endsOf): between what its ends are known to be
			ends := iv{lo: args[1].v.lo, hi: args[2].v.hi, nlo: args[1].v.nlo, phi: args[2].v.phi, bot: args[1].v.bot || args[2].v.bot}
			if PlantUnboundedEndZero {
				ends.nlo, ends.phi = false, false
			}
			one(meetF(args[0], fact{v: ends}))
		} else if s.Name == AfterName || a.tg.Word.Exceeds(s.Type) || core.UnboundedRange(s.Type) {
			one(args[0])
		} else {
			one(meetF(args[0], a.declared(s.Type)))
		}
	case ORequire:
		if s.Claim != nil {
			break
		}
	case OAssume:
		a.assume(s.Args[0])
	case ORestrict:
		out := args[0]
		if out.hasLn {
			out.ln = meetIV(out.ln, args[1].v)
		}
		one(out)
	case OIf:
		a.evalIf(s)
	case OZero:
		// a slot no constructor selected, which nothing reads (Theorem R): a table of no elements, the join's unit
		if core.ArrayElem(a.f.Types[s.Res[0]]) != "" {
			one(fact{v: ivTop, hasLn: true, ln: ivBot, hasEl: true, el: ivBot})
		} else if KindOf(a.f.Types[s.Res[0]]) == "int" || a.f.Types[s.Res[0]] == "any" { // written as 0 on every target
			one(fact{v: exactIV(0)})
		} else {
			one(topFact)
		}
	case ONew:
		el := exactIV(0) // zero-filled (tables.md §14.3)
		if w, ok := a.hostWritesTo(s.Res[0]); ok {
			el = joinIV(el, w)
		}
		one(fact{v: ivTop, hasLn: true, ln: meetIV(args[0].v, rangeIV(0, a.maxLen)), hasEl: true, el: el})
	case ONewMap:
		one(fact{v: ivTop, el: ivBot, hasEl: true}) // empty: no cells
	case OFreeze, OCopyMap: // a copy holds what its source holds
		one(args[0])
	case OTabulate:
		body := s.Sub[0]
		n := meetIV(args[0].v, rangeIV(0, a.maxLen))
		i := ivBot
		if !n.bot {
			i = ivBot
			if n.phi || n.hi.sign() > 0 {
				h, _ := n.hi.sub(ei(1))
				i = iv{hi: h, phi: n.phi}.norm() // [0, n − 1]
			}
		}
		a.fs[body.Params[0]] = fact{v: i}
		y, ok := a.region(body)
		out := fact{v: ivTop, hasLn: true, ln: n, hasEl: true, el: ivTop}
		switch {
		case !ok || len(y) != 1:
		case !holdsTables(a.tg, a.f, s.Res[0]) || PlantInnerRangeUnread:
			out.el = y[0].v
		case y[0].hasEl: // each element a table, its integers the whole's
			out.el = a.signedOr(y[0].el, a.f.Types[s.Res[0]])
		}
		one(out)
	case OLoop:
		a.loop(s)
	case OFn:
		a.fn(s)
	case ORound, OQuo:
		// before SelectNumbers: a rounding is in its set, which it owes, and a
		// quotient is a number, of which the intervals know nothing
		one(topFact)
		if lo, hi, ok := core.IntRangeBig(s.Type); ok && s.Op == ORound {
			l, ok1 := fromBig(lo)
			h, ok2 := fromBig(hi)
			if ok1 && ok2 {
				one(fact{v: rangeE(l, h)})
			}
		}
		if PlantRoundingUnset {
			one(fact{})
		}
	default:
		// AN OPERATION WITH NO RULE SAYS NOTHING, ⊤: a fact left unset is [0, 0],
		// a proof from no premise (numberclaim-2026-11-29)
		for _, v := range s.Res {
			a.fs[v] = topFact
		}
	}
	// A PROMOTED HOST OPERATION IS ℤ'S ONLY INSIDE THE WORD (lowering's
	// promote): JavaScript's `+` is exact within ±(2⁵³ − 1) and rounds past it,
	// where `x + 1` can be x. Where ℤ's result lies in the word the two agree
	// and the transfer is exact; elsewhere the value is the host's, of which
	// nothing is known.
	if s.Name != "" && s.Op.IsArith() && len(s.Res) == 1 && !a.inWord(a.fs[s.Res[0]].v) {
		a.fs[s.Res[0]] = topFact
	}
}

// PlantLentStatementFirst takes a lent statement's value for its first result, as before (TestAFunctionGivenToAHostWritesSeveralBuffers).
var PlantLentStatementFirst bool

// PlantRungOpaque gives an operation computed on the rung no fact: a word read
// back from `a mod v` is ⊤, and a − a mod v refused (TestTheRungsRemainderIsKnown).
var PlantRungOpaque bool

// PlantRoundingUnset leaves a rounding's fact unset before SelectNumbers,
// [0, 0], a proof from no premise: round(Int, x) + 1 is then a divisor known to
// be 1 (TestADivisorIsProvenInItsSet).
var PlantRoundingUnset bool

// fn is a λ the host applies during a call (ADR 0143): its parameters are
// what the claim's sets say, the host's promise, assumed as an export's are
// (ADR 0028), and its body is evaluated once under them. Its body reads no
// state of the caller's that a call writes (stage A: the λ is pure), so one
// evaluation is every activation's. Its value, a function, has no interval.
//
// A REFERENCE THE λ WRITES (ADR 0143, Theorem T₁) makes the activations a
// loop whose trip count is the host's: what the reference holds after any
// number of them is the least fixed point of h ↦ h ⊔ stores(body under h),
// reached by ascending with widening after three rounds, as a loop's
// parameters are (research §3.5). Every activation's facts are then the last
// round's, under the fixed point.
//
// THE FUNCTIONS OF ONE CALL ARE ONE LOOP: the host may run any of them at each activation, so a buffer or a cell that one writes the others read as any number of
// activations of them all left it. They are analysed together, at the last of them, where what each is lent and refers to is known. Each was judged by its own stores
// alone, and a `Less` that read `small[age[i]]` was proven inside small whatever `Swap` stored in age (objects-2026-12-24).
func (a *intervals) fn(s *Stmt) {
	all := a.ofOneCall(s)
	if len(all) > 1 {
		if s != all[len(all)-1] {
			for _, v := range s.Res {
				a.fs[v] = topFact
			}
			return
		}
		s = all[0]
		for _, x := range all {
			if len(x.Args) > 0 {
				s = x // one that is lent the buffers, which each is
			}
		}
	}
	body := s.Sub[0]
	// A LENT BUFFER (emit/lend.go) is the region's last parameter and the
	// first value of each exit: the loop variable of the host's activations,
	// its fact the operand's joined with every exit's, widened as the held
	// references are, and the call's b′ its fixpoint (lentOut)
	// SEVERAL LENT BUFFERS are the region's last parameters, each its own loop variable (ADR 0171, several)
	lentAt := -1
	var lent []fact
	if k := len(s.Args); k > 0 && len(body.Params) >= k && !PlantLentFactFromOperand {
		lentAt = len(body.Params) - k
		for _, x := range s.Args {
			lent = append(lent, a.fs[x])
		}
	}
	// A CALLBACK OVER TABLES (emit's Prim.Over, `f ∈ Q over a`): the host's
	// j-th call is on a(j), j in a prefix of 0..len(a)−1, so each claim
	// parameter is an element of its table, and the activations are at most
	// B = len(a), the least over the tables
	over, trips := a.overOf(s)
	if len(all) > 1 { // the count is of one function's calls, and what they share the others write too
		trips = nil
	}
	seed := func() {
		for _, x := range all {
			if x == s {
				continue
			}
			o, _ := a.overOf(x)
			for i, q := range x.Sub[0].Params {
				if at := len(x.Sub[0].Params) - len(x.Args); len(x.Args) > 0 && i >= at && i-at < len(lent) {
					a.fs[q] = lent[i-at]
					continue
				}
				a.fs[q] = a.declared(a.f.Types[q])
				if i < len(o) && o[i] >= 0 {
					if t := a.fs[o[i]]; t.hasEl && !holdsTables(a.tg, a.f, o[i]) {
						a.fs[q].v = meetIV(a.fs[q].v, t.el)
					}
				}
			}
		}
		for i, q := range body.Params {
			if lentAt >= 0 && i >= lentAt {
				a.fs[q] = lent[i-lentAt]
				continue
			}
			if !PlantCallbackParamUndeclared {
				a.fs[q] = a.declared(a.f.Types[q])
			}
			if i < len(over) && over[i] >= 0 {
				if t := a.fs[over[i]]; t.hasEl && !holdsTables(a.tg, a.f, over[i]) {
					a.fs[q].v = meetIV(a.fs[q].v, t.el)
				}
			}
		}
	}
	init := append([]fact(nil), lent...)
	// each cell's value at the call, for the trip bound below
	entry := make(map[V]iv, len(a.held))
	for r, h := range a.held {
		entry[r] = h
	}
	// THE λ IS A LOOP OF THE HOST'S COUNT (ADR 0143), so it widens as a loop
	// does (Blanchet et al. 2003): up to its own thresholds, its constants and
	// its guards' images, for thresholdRounds rounds, then plainly. Widened
	// plainly from the start, a cell the λ writes under `n < 100` was held
	// as [0, +inf] after the call.
	var lt []ep
	for _, x := range all {
		lt = append(lt, a.loopThresholds(x)...)
	}
	if len(all) > 1 {
		slices.SortFunc(lt, func(x, y ep) int {
			if x.lt(y) {
				return -1
			} else if y.lt(x) {
				return 1
			}
			return 0
		})
		lt = slices.Compact(lt)
	}
	if PlantCallbackWidenedPlainly {
		lt = nil
	}
	for it := 0; it < loopBudget; it++ {
		before := make(map[V]iv, len(a.held))
		for r, h := range a.held {
			before[r] = h
		}
		seed()
		y, ok := a.region(body)
		others := a.regionsOf(all, s)
		same := true
		for i := range lent {
			next := lent[i]
			if ok && len(y) > i {
				next = joinF(next, y[i])
			}
			for _, z := range others {
				if len(z) > i {
					next = joinF(next, z[i])
				}
			}
			if next.hasEl && lent[i].hasEl && next.el != lent[i].el {
				same = false
				switch {
				case it >= 3+thresholdRounds || it >= 3 && lt == nil:
					next.el = widenIV(lent[i].el, next.el)
				case it >= 3:
					next.el = widenIVT(lent[i].el, next.el, lt)
				}
			}
			if next.cols != lent[i].cols {
				same = false
				switch {
				case it >= 3+thresholdRounds || it >= 3 && lt == nil:
					next.cols = colsBy(lent[i], next, widenIV)
				case it >= 3:
					next.cols = colsBy(lent[i], next, func(x, y iv) iv { return widenIVT(x, y, lt) })
				}
			}
			lent[i] = next
		}
		for r, h := range a.held {
			if h != before[r] {
				same = false
				switch {
				case it >= 3+thresholdRounds || it >= 3 && lt == nil:
					a.held[r] = widenIV(before[r], h)
				case it >= 3:
					a.held[r] = widenIVT(before[r], h, lt)
				}
			}
		}
		if same {
			break
		}
		if it == loopBudget-1 {
			for r := range a.held {
				a.held[r] = ivTop // not a post-fixpoint: nothing is known
			}
			for i := range lent {
				lent[i] = topOf(lent[i])
			}
			seed()
			a.region(body)
			a.regionsOf(all, s)
		}
	}
	for _, v := range s.Res {
		a.fs[v] = topFact
	}
	// THEOREM 1 OVER THE ACTIVATIONS (trip.go): activation k reads the state
	// after k − 1 activations, so the region's buffer is within B − 1 steps of
	// the operand, and b′, after all B, within B: a count incremented once per
	// call is at most B − 1 when read, B after. A cell the λ writes is a
	// buffer of one element, bounded alike (cellBound). The region is analysed
	// again under the bounds, so its reads have them.
	if trips != nil && trips.Sign() > 0 && !PlantRegionTripsIgnored {
		exits := exitsOf(body, TYield)
		before := new(big.Int).Sub(trips, big.NewInt(1))
		if PlantRegionTripsLoose {
			before = trips
		}
		rerun := false
		narrowed := map[int]bool{}
		for i := range lent {
			if lent[i].hasEl && init[i].hasEl {
				lp := body.Params[lentAt+i]
				if m := meetIV(lent[i].el, a.elemInterval(exits, i, lp, init[i].el, before)); m != lent[i].el {
					lent[i].el = m
					rerun, narrowed[i] = true, true
				}
			}
		}
		cells := map[V]iv{}
		for r, z := range entry {
			if c, ok := a.cellBound(body, r, z, before); ok && !PlantCellTripsIgnored {
				if m := meetIV(a.held[r], c); m != a.held[r] {
					a.held[r] = m
					cells[r] = z
					rerun = true
				}
			}
		}
		if rerun {
			seed()
			y, ok := a.region(body)
			for i := range lent {
				if narrowed[i] && ok && len(y) > i {
					after := joinF(init[i], y[i])
					if after.hasEl {
						after.el = meetIV(after.el, a.elemInterval(exits, i, body.Params[lentAt+i], init[i].el, trips))
					}
					lent[i] = after
				}
			}
			for r, z := range cells {
				if c, ok := a.cellBound(body, r, z, trips); ok {
					a.held[r] = meetIV(a.held[r], c)
				}
			}
		}
	}
	if lentAt >= 0 {
		if a.lentOut == nil {
			a.lentOut = map[V][]fact{}
		}
		a.lentOut[s.Res[0]] = lent
	}
}

// PlantFunctionsJudgedApart judges each function of a call by its own stores alone (TestTheFunctionsOfAnObjectAreOneLoop).
var PlantFunctionsJudgedApart bool

// ofOneCall is the functions given to the call s is given to, in the order they are made, s among them.
func (a *intervals) ofOneCall(s *Stmt) []*Stmt {
	if a.together == nil {
		a.together = map[*Stmt][]*Stmt{}
		made, order := map[V]*Stmt{}, map[*Stmt]int{}
		a.f.Walk(func(r *Region) {
			for i := range r.Stmts {
				st := &r.Stmts[i]
				if st.Op == OFn && len(st.Res) == 1 {
					made[st.Res[0]], order[st] = st, len(order)
					a.together[st] = []*Stmt{st}
				}
				if st.Op != OCall || PlantFunctionsJudgedApart {
					continue
				}
				var fs []*Stmt
				for _, x := range st.Args {
					if f := made[x]; f != nil && !slices.Contains(fs, f) {
						fs = append(fs, f)
					}
				}
				if len(fs) > 1 {
					slices.SortFunc(fs, func(x, y *Stmt) int { return order[x] - order[y] })
					for _, f := range fs {
						a.together[f] = fs
					}
				}
			}
		})
	}
	if fs := a.together[s]; len(fs) > 0 {
		return fs
	}
	return []*Stmt{s}
}

// regionsOf analyses the bodies of the functions beside s, and gives what each leaves.
func (a *intervals) regionsOf(all []*Stmt, s *Stmt) [][]fact {
	var out [][]fact
	for _, x := range all {
		if x != s {
			if y, ok := a.region(x.Sub[0]); ok {
				out = append(out, y)
			}
		}
	}
	return out
}

// cellBound is Theorem 3 for a cell r the λ writes, a buffer of one element:
// its value after at most b activations, from z at the call, when the body
// stores into r at most once on every path and never inside a loop of its
// own (each activation one store: the state translation threads a cell's value
// through an activation and stores it once, so no program has met the other
// shape, and it is refused here unbounded), and each stored value is FRESH (bounded
// on its side) or an INCREMENT of a read of r, w − e ∈ Δ. Every read in an
// activation precedes that activation's one store, since the stored value is
// computed before it, so a read is the activation's starting value, and the
// cell after k activations is within z + k·Δ. False where nothing is stored
// or the shape is not this one.
func (a *intervals) cellBound(body *Region, r V, z iv, b *big.Int) (iv, bool) {
	var ws []V
	n, ok := a.cellStores(body, r, &ws)
	if !ok || n != 1 || z.bot {
		return iv{}, false
	}
	readOfR := func(x V) bool {
		d := a.def[x]
		return d != nil && d.Op == OCellGet && d.Lit == nil && len(d.Args) == 1 && d.Args[0] == r
	}
	lo, hi := z, z
	step := exactIV(0)
	for _, w := range ws {
		f, d := a.fs[w].v, a.deltaFrom(w, readOfR, 4)
		if f.bot {
			continue
		}
		switch {
		case !f.phi:
			hi = joinIV(hi, iv{lo: f.hi, hi: f.hi})
		case !d.phi && !d.bot:
			step.hi = maxE(step.hi, d.hi)
		default:
			return iv{}, false
		}
		switch {
		case !f.nlo:
			lo = joinIV(lo, iv{lo: f.lo, hi: f.lo})
		case !d.nlo && !d.bot:
			step.lo = minE(step.lo, d.lo)
		default:
			return iv{}, false
		}
	}
	if PlantCellStepUnit && !step.phi && step.hi.cmp(ei(1)) > 0 {
		step.hi = ei(1)
	}
	return tripInterval(iv{lo: lo.lo, nlo: lo.nlo, hi: hi.hi, phi: hi.phi}, step, b), true
}

// cellStores is the most stores into cell r on any path through region g,
// each stored value appended to ws; false where one lies under a loop, a
// tabulation or a λ of g's own, which may run it more than once.
func (a *intervals) cellStores(g *Region, r V, ws *[]V) (int, bool) {
	n := 0
	for i := range g.Stmts {
		s := &g.Stmts[i]
		switch {
		case s.Op == OCellSet && len(s.Args) >= 2 && s.Args[0] == r:
			if s.Lit != nil {
				return 0, false
			}
			*ws = append(*ws, s.Args[1])
			n++
		case s.Op == OIf:
			most := 0
			for _, arm := range s.Sub {
				k, ok := a.cellStores(arm, r, ws)
				if !ok {
					return 0, false
				}
				if k > most {
					most = k
				}
			}
			n += most
		default:
			for _, sub := range s.Sub {
				var none []V
				if k, ok := a.cellStores(sub, r, &none); !ok || k > 0 {
					return 0, false
				}
			}
		}
	}
	if g.T == TBranch {
		k1, ok1 := a.cellStores(g.Then, r, ws)
		k2, ok2 := a.cellStores(g.Else, r, ws)
		if !ok1 || !ok2 {
			return 0, false
		}
		n += max(k1, k2)
	}
	return n, true
}

// PlantCellStepUnit takes each activation's increment of a cell for at most
// 1: a count raised by 2 a call is bounded by B, half of it, and a product of
// the count proven inside the word wraps (TestACallbackOverATable).
var PlantCellStepUnit bool

// PlantCellTripsIgnored bounds no cell a λ writes by its host's activations:
// the count in EqualFunc's λ is unbounded again, and its + 1 refused without
// its guard (TestACallbackOverATable).
var PlantCellTripsIgnored bool

// overOf is, for a callback region s, each claim parameter's table (−1 for
// none) and the bound on its activations, the least length of its tables,
// read off the one call s is given to (W16) when its declaration says the
// callback is over them (emit's Prim.Over). Both empty where it says nothing.
func (a *intervals) overOf(s *Stmt) ([]V, *big.Int) {
	if PlantOverIgnored || len(s.Res) == 0 {
		return nil, nil
	}
	if a.fnCall == nil {
		a.fnCall = map[V]*Stmt{}
		a.f.Walk(func(r *Region) {
			for i := range r.Stmts {
				c := &r.Stmts[i]
				if c.Op == OCall {
					for _, x := range c.Args {
						a.fnCall[x] = c
					}
				}
			}
		})
	}
	call := a.fnCall[s.Res[0]]
	if call == nil {
		return nil, nil
	}
	p := a.tg.Prims.At(call.Name)
	at := -1
	for j, x := range call.Args {
		if x == s.Res[0] {
			at = j
		}
	}
	var over []V
	if ks, ok := p.Over[at]; ok {
		over = make([]V, len(ks))
		for j, k := range ks {
			over[j] = -1
			if k >= 0 && k < len(call.Args) {
				over[j] = call.Args[k]
			}
		}
	}
	var trips *big.Int
	for _, k := range p.CallsLen[at] {
		if k < 0 || k >= len(call.Args) {
			continue
		}
		if f := a.fs[call.Args[k]]; f.hasLn && !f.ln.bot && !f.ln.phi {
			if n := f.ln.hi.big(); trips == nil || n.Cmp(trips) < 0 {
				trips = n
			}
		}
	}
	// A COUNT THE CLAIM STATES, `calls 1` or `calls 0..3`, bounds the activations as a table's length does: its top is B. A cell
	// the λ of subtle.WithDataIndependentTiming writes once, c := c + 7, had been widened as if called without end
	// (surveywalls-2026-12-21). PlantCallsCountIgnored.
	if _, cs, ok := a.tg.CallbackDecl(strings.TrimPrefix(s.Type, core.CallbackPrefix)); ok && !PlantCallsCountIgnored {
		if _, hi, ok := core.RangeEnds(cs.Calls); ok && hi != nil && (trips == nil || hi.Cmp(trips) < 0) {
			trips = hi
		}
	}
	return over, trips
}

// PlantCallsCountIgnored reads no count a callback's claim states (TestACountOfOneBoundsWhatItsFunctionWrites).
var PlantCallsCountIgnored bool

// PlantOverIgnored reads no callback's `over`: its parameters are the claim's
// sets and its activations unbounded, so the histogram through forEach, its
// guards gone, is refused again (TestACallbackOverATable).
var PlantOverIgnored bool

// PlantRegionTripsIgnored applies no trip bound to a lent region: its count
// is unbounded, so h[x] + 1 is refused again (TestACallbackOverATable).
var PlantRegionTripsIgnored bool

// PlantRegionTripsLoose bounds a lent region's reads by B, not B − 1: a count
// read is then 2⁵³ − 1 at most on JavaScript, and its + 1 leaves the word
// (TestACallbackOverATable).
var PlantRegionTripsLoose bool

// PlantLentSuccessorStale gives b′ the lent buffer's fact from before the
// call, the first attempt's stale "all zero" (callbacks-written-2026-11-20):
// a product of a count after the call is then proven inside the word, and Go
// wraps it (TestABufferWrittenInAnOrderedHost sees the wrong answer).
var PlantLentSuccessorStale bool

// PlantLentFactFromOperand gives a lent region's buffer no fixpoint: its
// parameter and the call's b′ are the claim's ⊤, so the histogram's h[x] + 1
// is refused again (TestABufferWrittenInAnOrderedHost).
var PlantLentFactFromOperand bool

// OwnReferences are the references a function makes that no host call
// receives: only read and written through, by the function and the λs its
// calls are given (ADR 0143). A printer whose host has no pointers holds one
// as a variable the λ closes over.
func OwnReferences(f *Func) map[V]bool {
	out := map[V]bool{}
	for v := range ownReferences(f) {
		out[v] = true
	}
	return out
}

// ownReferences are f's references that only the program writes: made by a
// cell-ref or cell-fresh, and used only by cell-get and as cell-set's
// reference, never handed to a host call, which could write anything of its
// type into it (spec/local.md §5). Each starts at ⊥, the join's identity.
func ownReferences(f *Func) map[V]iv {
	made := map[V]bool{}
	escaped := map[V]bool{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			switch s.Op {
			case OCellRef, OCellFresh:
				if s.Type == "" {
					made[s.Res[0]] = true
				}
			case OCellGet:
			case OCellSet:
				for _, x := range s.Args[1:] {
					escaped[x] = true
				}
			default:
				for _, x := range s.Args {
					escaped[x] = true
				}
			}
		}
		for _, x := range r.Args {
			escaped[x] = true
		}
	})
	out := map[V]iv{}
	for v := range made {
		if !escaped[v] {
			out[v] = ivBot
		}
	}
	return out
}

// PlantCallbackWidenedPlainly widens a λ's held references with no
// thresholds, as before: a cell written under a guard is then unbounded after
// the call (TestACellWrittenInACallbackOnEveryTarget, once on windows).
var PlantCallbackWidenedPlainly bool

// PlantCellReadUnjoined drops the stores from the join, so a read of a
// reference the λ writes is its initial value alone: the program after the
// call then believes the cell unchanged (TestACellWrittenInACallbackIsThreadedInTheHostsOrder).
var PlantCellReadUnjoined bool

// inWord reports x ⊆ the target's signed word (⊥ included).
func (a *intervals) inWord(x iv) bool { return x.within(ei(a.tg.Word.Lo), ei(a.tg.Word.Hi)) }

// loop is the Elgot iterate's abstraction: ascend with widening after three
// rounds to a post-fixpoint, descend twice from it, then evaluate once more at
// the result, which is what the facts of the body's values record.
func (a *intervals) loop(s *Stmt) {
	body := s.Sub[0]
	delete(a.trips, s)
	init := a.facts(s.Args)
	lt := a.loopThresholds(s)
	cur := append([]fact(nil), init...)
	lc := &exitFacts{}
	a.loops = append(a.loops, lc)
	var at []fact // what the body was last evaluated under, and the held cells before that, while a loop climbs, when no body with loops inside is tabulated
	var heldAt map[V]iv
	eval := func() {
		if a.climbing && slices.Equal(at, cur) && sameMap(a.held, heldAt) {
			return
		}
		for i, q := range body.Params {
			a.fs[q] = cur[i]
		}
		if a.climbing {
			at, heldAt = slices.Clone(cur), copyMap(a.held)
		}
		a.evalBody(s, body, lc)
	}
	round := func() []fact {
		eval()
		if !lc.hasCont {
			return append([]fact(nil), init...)
		}
		return joinAll(append([]fact(nil), init...), true, lc.cont)
	}
	// THE INVARIANT THE LAST DECISION FOUND, ASKED FIRST (heads.go): held where the round gives it back, when the body stands evaluated under it
	converged, held := false, false
	if h := a.heads(s, init); h != nil && !a.climbing {
		cur = h
		next := round()
		held = true
		for i := range next {
			held = held && next[i] == cur[i]
		}
		if HeadsAsked != nil {
			HeadsAsked(held)
		}
		held = held || PlantHeadsBelieved
		if converged = held; !held {
			cur = append([]fact(nil), init...)
		}
	}
	outer := a.climb(converged)
	hull := hulls{a: a, s: s, init: init}           // claimhull.go
	if from := a.goesOnFrom(s, init); from != nil { // where it was in the outer loop's last round (goeson.go)
		cur, converged = from, PlantGoesOnBelieved
	}
	var last []ep // the guards' thresholds, where a parameter's own rounds are over
	moved := make([]int, len(cur))
	for it := 0; it < loopBudget && !converged; it++ {
		next := round()
		same := true
		for i := range next {
			next[i] = joinF(cur[i], next[i])
			if next[i] == cur[i] {
				continue
			}
			same = false
			k := max(moved[i], it-lateRounds)
			if PlantRoundsOfTheLoop {
				k = it
			}
			moved[i]++
			if k >= 3+thresholdRounds && k < 3+thresholdRounds+guardRounds && last == nil {
				last = a.guardThresholds(s)
			}
			given := next[i]
			switch {
			case k >= 3+thresholdRounds && k < 3+thresholdRounds+guardRounds && last != nil:
				next[i] = widenFT(cur[i], next[i], last)
			case k >= 3+thresholdRounds:
				next[i] = widenF(cur[i], next[i])
			case k >= 3:
				next[i] = widenFT(cur[i], next[i], lt)
			}
			next[i] = hull.within(i, given, next[i])
		}
		cur = next
		if same {
			converged = true
			break
		}
	}
	a.climbing = outer
	if !converged {
		// NOT A POST-FIXPOINT: nothing is known. ⊤ is sound; a truncated
		// ascending chain is not.
		for i := range cur {
			cur[i] = topOf(cur[i])
		}
	} else if !held && !(a.climbing && PlantClimbsRoughly) {
		for k := 0; k < 2; k++ { // descending: cur ⊓ F(cur) ⊒ lfp from a post-fixpoint
			next := round()
			for i := range next {
				cur[i] = meetF(cur[i], next[i])
			}
		}
	}
	a.standsAt(s, cur)
	if converged && !a.climbing {
		a.keepHeads(s, init, cur)
	}
	if !held {
		eval()
	}
	// Trip-bounded parameters (trip.go): met into the post-fixpoint, and the
	// body evaluated once more under the tighter facts.
	// A narrowed cell narrows a step read from it (Theorem 3 feeds Theorem 1),
	// so it is repeated while it tightens: each round meets sound facts into
	// sound facts, and the body re-evaluated under them is sound.
	for k := 0; converged && !(a.climbing && PlantClimbsRoughly) && k < 4 && a.tripRefine(s, init, cur, lc); k++ {
		eval()
	}
	// A VALUE PASSED TO A RECEIVER IS THE RECEIVER'S VALUE: narrowed top-down
	// from the parameters' post-fixpoint facts (exitsNarrow).
	contRecv := make([]iv, len(cur))
	for i := range cur {
		contRecv[i] = cur[i].v
	}
	a.exitsNarrow(body, contRecv, nil)
	// WHETHER A LOOP ENDS IS THE DECISION'S QUESTION, and its answer is noted on the loop: an analysis for the facts alone, which a pass makes, takes it. A loop proven to end ends whatever the
	// passes made of it, and one that is not was asked of as much. One compile of a grammar analysed its parser eight times, and more than half of each was this proof, which
	// fails (pegplace-2026-12-19). PlantHaltsAskedAgain.
	delete(a.haltsLater, s)
	if (a.halting || !s.HaltsAsked) && a.climbing && !PlantHaltsAskedEachRound {
		// WHILE THE LOOP OUTSIDE IS STILL CLIMBING it is asked by who reads it (halted): the proof is a fifth of a loop's analysis, it was made in each of the outer's rounds, and the last alone is the decision's
		// (decidedonce-2026-12-26). PlantHaltsAskedEachRound.
		if a.haltsLater == nil {
			a.haltsLater = map[*Stmt]func() bool{}
		}
		a.haltsLater[s] = func() bool { return a.terminates(s, cur, lc) }
		delete(a.halts, s)
	} else if a.halting || !s.HaltsAsked || PlantHaltsAskedAgain {
		EndsAsked.Inc()
		a.halts[s] = a.terminates(s, cur, lc)
	} else {
		a.halts[s] = s.Halts
	}
	a.loops = a.loops[:len(a.loops)-1]
	if lc.hasBrk {
		a.writtenWhole(s, lc.brk)
		a.set(s.Res, lc.brk)
	} else {
		a.never(s.Res) // no exit is reached: the loop never yields
	}
}

// assume is the abstract semantics of `assume c` (Theorem E's reasoning):
// every execution past it satisfies c, so each conjunct comparing a value, or
// a table's length, with another value narrows that value's fact. An `assume`
// sits at the function's entry, in an arm or at a loop's head, and what it
// narrows holds past it there: elsewhere only as learn says (holds.go).
func (a *intervals) assume(c V) { a.assumeAs(c, true) }

// assumeAs is `assume` of c having the value holds. A conjunction's shape is
// whatever case-of-case left: (if x y false) is x ∧ y, (if x false y) is
// ¬x ∧ y, and y may be a region that YIELDS or one that BRANCHES again, so a
// nested `where` reaches every conjunct (assumeRegion). A comparison assumed
// false is its negation.
func (a *intervals) assumeAs(c V, holds bool) {
	d := a.def[c]
	if d == nil {
		return
	}
	switch {
	case d.Op == OIf && holds && len(d.Sub) == 2:
		switch {
		case a.yieldsConst(d.Sub[1], false):
			a.assumeAs(d.Args[0], true)
			a.assumeRegion(d.Sub[0])
		case a.yieldsConst(d.Sub[0], false):
			a.assumeAs(d.Args[0], false)
			a.assumeRegion(d.Sub[1])
		}
	case d.Op.IsCmp():
		rel := relOf(d.Op)
		if !holds {
			rel = negate(rel)
		}
		a.narrowAssumed(d.Args[0], rel, a.fs[d.Args[1]].v)
		a.narrowAssumed(d.Args[1], flip(rel), a.fs[d.Args[0]].v)
		a.propagateAssumed(assumedCmp{d.Args[0], d.Args[1], rel})
		if PlantAssumedDiffUnnegated {
			rel = relOf(d.Op)
		}
		a.assumeDiff(d.Args[0], d.Args[1], rel)
	}
}

// assumeDiff records x rel y as x − y ∈ diffOf(rel), met with what is known.
// As narrowAssumed's, the difference holds where the assumption does (holds.go).
// Bloch's midpoint, `lo + (hi - lo) / 2` under `where lo <= hi`, is
// hi − lo ∈ [0, 2⁶⁴ − 1] this way, inside the unsigned word, where the
// intervals alone give [−2⁶⁴ + 1, 2⁶⁴ − 1], inside no word.
func (a *intervals) assumeDiff(x, y V, rel string) {
	if PlantComputedAgainApart && (a.def[x] != nil && a.def[x].Op == OLen || a.def[y] != nil && a.def[y].Op == OLen) {
		return // a length's comparison was narrowAssumed's alone, on the table, each read of a length having its own place
	}
	k := [2]V{a.itself(x), a.itself(y)}
	if old, ok := a.assumed[k]; ok {
		a.learnDiff(k, meetIV(old, diffOf(rel)))
	} else {
		a.learnDiff(k, diffOf(rel))
	}
}

// PlantAssumedDiffUnnegated records a comparison assumed FALSE as if it held:
// under `where !(lo <= hi)`, hi − lo ≥ 0, so a result `(Nat)` of hi − lo is
// accepted where every execution makes it negative
// (TestAWhereBoundsItsDifference).
var PlantAssumedDiffUnnegated bool

// assumeRegion assumes that region r's one boolean result is true: every
// execution past the assumption took the path through r that yields true.
func (a *intervals) assumeRegion(r *Region) {
	switch r.T {
	case TYield:
		if len(r.Args) == 1 {
			a.assumeAs(r.Args[0], true)
		}
	case TBranch:
		switch {
		case a.yieldsConst(r.Else, false):
			a.assumeAs(r.Cond, true)
			a.assumeRegion(r.Then)
		case a.yieldsConst(r.Then, false):
			a.assumeAs(r.Cond, false)
			a.assumeRegion(r.Else)
		}
	}
}

// yieldsConst reports whether r only yields the boolean literal b.
func (a *intervals) yieldsConst(r *Region, b bool) bool {
	return r != nil && r.T == TYield && len(r.Args) == 1 && isConst(a.def, r.Args[0], b)
}

// narrowAssumed narrows x, or the table whose length x is, by `x rel o`.
func (a *intervals) narrowAssumed(x V, rel string, o iv) {
	if d := a.def[x]; d != nil && d.Op == OLen {
		// The table's length, and its source's: a π of a table is the table
		// renamed on an arm, of one length (below), so a `where` on len(t)
		// bounds the length every later use of the table reads.
		for t, seen := d.Args[0], 0; seen < 64; seen++ {
			if f := a.fs[t]; f.hasLn {
				f.ln = narrowIV(f.ln, rel, o)
				a.learn(t, f)
			}
			src, ok := a.piOf[t]
			if !ok {
				break
			}
			t = src
		}
		a.learnV(x, narrowIV(a.fs[x].v, rel, o))
		return
	}
	a.learnV(x, narrowIV(a.fs[x].v, rel, o))
	// A QUOTIENT'S OPERAND, by the preimage. y >> k = ⌊y / 2^k⌋ is monotone on ℤ, so y >> k ∈ [l, h] iff
	// y ∈ [l·2^k, h·2^k + 2^k − 1]; and y / c, c ≥ 1, truncates toward 0, monotone too, its preimage of [l, h] the same
	// but at a negative h, whose top is h·c, and at a non-positive l, whose bottom is l·c − (c − 1). An end at infinity
	// stays there. What bounds len(t) / 2, a table of pairs' length over its flat table (finding 311), bounds len(t)
	// itself, and with it every later read of it.
	if d := a.def[x]; d != nil && (d.Op == OShr || d.Op == ODiv) && len(d.Args) == 2 {
		k, ok := a.constOf(d.Args[1])
		c, floor := k, d.Op == OShr
		if floor {
			ok = ok && k >= 0 && k <= 62
			c = int64(1) << k
		}
		if n := a.fs[x].v; ok && c >= 1 && c <= 1<<62 && !n.bot {
			scale, top := ei(c), ei(c-1)
			if PlantQuotientPreimageNarrow {
				top = ei(0)
			}
			pre := iv{nlo: n.nlo, phi: n.phi}
			ok := true
			if !n.nlo {
				pre.lo, ok = n.lo.mul(scale)
				if ok && !floor && n.lo.sign() <= 0 {
					pre.lo, ok = pre.lo.sub(top)
				}
			}
			if ok && !n.phi {
				pre.hi, ok = n.hi.mul(scale)
				if ok && (floor || n.hi.sign() >= 0) {
					pre.hi, ok = pre.hi.add(top)
				}
			}
			if ok {
				a.narrowAssumed(d.Args[0], "eq", pre)
			}
		}
	}
	// A π-PARAMETER IS ITS SOURCE, renamed on an arm, so what an assumption
	// says of it, it says of the source: `assume c` holds at its point on every
	// execution, and the two names denote one value. A conjunction's second
	// conjunct reads its operands through the first's π, so without this the
	// fact never reached the parameter: `(where (and (<= 0 n) (< n 1048576)))`
	// left n at [0, +∞] and every operation on it unproven.
	if src, ok := a.piOf[x]; ok {
		a.narrowAssumed(src, rel, o)
	}
}

func topOf(f fact) fact {
	out := topFact
	if f.hasLn {
		out.hasLn, out.ln = true, ivTop
	}
	if f.hasEl {
		out.hasEl, out.el = true, ivTop
	}
	return out
}

// show spells an interval: [lo, hi], with -∞ and +∞ for an open end, and ⊥.
func show(a iv) string {
	if a.bot {
		return "⊥"
	}
	lo, hi := a.lo.String(), a.hi.String()
	if a.nlo {
		lo = "-∞"
	}
	if a.phi {
		hi = "+∞"
	}
	return "[" + lo + ", " + hi + "]"
}

// specOnly is the set of values read only by assumptions, directly or through
// other such values: the greatest fixpoint of "every reader is an `assume`, or
// a statement whose results are all in the set". A value a terminator, a
// branch, a π or any other statement reads is not in it.
//
// Found from its complement, the least set closed under "read by something else, or by a statement one of whose results is in it": each value enters it once.
func specOnly(f *Func) []bool {
	in, read := make([]bool, f.NV()), make([]bool, f.NV())
	for v := range in {
		in[v] = true
	}
	var work []V
	drop := func(vs ...V) {
		for _, v := range vs {
			if v >= 0 && in[v] {
				in[v] = false
				work = append(work, v)
			}
		}
	}
	reads := func(vs ...V) {
		for _, v := range vs {
			if v >= 0 {
				read[v] = true
			}
		}
	}
	by := make([]*Stmt, f.NV()) // the statement whose readings are its results' matter
	yields := func(s *Stmt, do func(...V)) {
		if s.Op == OIf {
			for _, sub := range s.Sub {
				if sub.T == TYield {
					do(sub.Args...)
				}
			}
		}
	}
	arms := map[*Region]bool{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			reads(s.Args...)
			if s.Op == OIf {
				for _, sub := range s.Sub {
					arms[sub] = sub.T == TYield
				}
			}
			switch {
			case s.Op == OAssume:
			case (len(s.Sub) == 0 || s.Op == OIf) && len(s.Res) > 0:
				for _, v := range s.Res {
					by[v] = s
				}
			default:
				drop(s.Args...)
				yields(s, drop)
			}
		}
		reads(r.Args...)
		if !arms[r] {
			drop(r.Args...)
		}
		if r.T == TBranch {
			reads(r.Cond)
			drop(r.Cond)
		}
		for _, pi := range r.Pis {
			reads(pi.Of, pi.Other)
			drop(pi.Of, pi.Other)
		}
	})
	for v := range in {
		if !read[v] {
			drop(V(v))
		}
	}
	for len(work) > 0 {
		s := by[work[len(work)-1]]
		if work = work[:len(work)-1]; s != nil {
			drop(s.Args...)
			yields(s, drop)
		}
	}
	return in
}

// WIDENING WITH THRESHOLDS (Blanchet et al., PLDI 2003; Halbwachs's "widening
// up to", 1993). A bound that grows jumps to the nearest THRESHOLD beyond it,
// and past the last one to ∞, instead of straight to ∞. The thresholds are the
// integer constants the function mentions and their neighbours k−1 and k+1:
// `(< sp 32)` makes sp ≤ 31 and sp + 1 ≤ 32 the points an invariant stops at.
//
// It is a widening. (1) The result contains both arguments: each end moves
// only outward, to a threshold at least as far as the new end, or to ∞.
// (2) Every ascending chain is finite: an end takes a threshold value or ∞,
// and moves monotonically, so it changes at most |T| + 1 times.
//
// It is what keeps a maximum an interval: `mx := if (> (+ sp 1) mx) (+ sp 1)
// mx` under `sp < 32` is in [0, 32] on every iteration, and the plain widening
// sent it to +∞ on the third round, where the descending iterations cannot
// recover it because one arm yields mx itself.
func widenIVT(old, nw iv, t []ep) iv {
	if old.bot {
		return nw
	}
	if nw.bot {
		return old
	}
	out := old
	if nw.nlo {
		out.nlo = true
	} else if nw.lo.lt(old.lo) {
		// the greatest threshold at or below the new low end
		i := sort.Search(len(t), func(k int) bool { return nw.lo.lt(t[k]) })
		if i == 0 {
			out.nlo = true
		} else {
			out.lo = t[i-1]
		}
	}
	if nw.phi {
		out.phi = true
	} else if old.hi.lt(nw.hi) {
		// the least threshold at or above the new high end
		i := sort.Search(len(t), func(k int) bool { return nw.hi.le(t[k]) })
		if i == len(t) {
			out.phi = true
		} else {
			out.hi = t[i]
		}
	}
	return out.norm()
}

func widenFT(old, nw fact, t []ep) fact {
	out := fact{v: widenIVT(old.v, nw.v, t)}
	if old.hasLn && nw.hasLn {
		out.ln, out.hasLn = widenIVT(old.ln, nw.ln, t), true
	}
	if old.hasEl && nw.hasEl {
		out.el, out.hasEl = widenIVT(old.el, nw.el, t), true
		out.cols = colsBy(old, nw, func(x, y iv) iv { return widenIVT(x, y, t) })
	}
	return out
}

// thresholds is the sorted set of a function's integer constants and their
// neighbours, 0, the ends of the target's word, and U's top where the target
// realizes U. A realization's term is not the program (FromTerm): its constants
// and scalings would move where the program's own loops widen to, and ι must
// not change what the program proves (ADR 0090, ADR 0092). Any set is sound.
func thresholds(tg *emit.Target, f *Func) []ep {
	set := map[ep]bool{ei(tg.Word.Lo): true, ei(tg.Word.Hi): true, {}: true}
	if tg.Word.Unsigned {
		set[u64Max] = true
	}
	consts := map[V]int64{}
	mulSet := map[int64]bool{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.FromTerm {
				continue
			}
			if s.Op == OConst && s.Lit.Kind == core.KInt {
				consts[s.Res[0]] = s.Lit.Int
				k := ei(s.Lit.Int)
				set[k] = true
				if d, ok := k.sub(ei(1)); ok {
					set[d] = true
				}
				if u, ok := k.add(ei(1)); ok {
					set[u] = true
				}
			} else if c, ok := ConstValue(s.Lit); ok && s.Op == OConst {
				// a literal past int64 (ADR 0252), a constant of the program as any
				for _, d := range []int64{-1, 0, 1} {
					if k, ok := fromBig(new(big.Int).Add(c, big.NewInt(d))); ok {
						set[k] = true
					}
				}
			}
		}
	})
	// WIDENING UP TO THE GUARDS' IMAGES (Halbwachs, Proy and Roumanoff 1997):
	// a guard x < c bounds a step x·m + d to about c·m, which is no constant
	// of the program, so a chain growing by ×m (x ← 10x + digit while x < 10⁶)
	// was widened past it to the word. The guards' constants are closed under
	// the body's constant scalings, once: each c·m. Any threshold set is sound, a
	// post-fixpoint being checked; this one only lets a guarded geometric step
	// stop where its guard's image is.
	guards := map[int64]bool{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.FromTerm {
				continue
			}
			if s.Op == OMul && len(s.Args) == 2 {
				for _, a := range s.Args {
					if m, ok := consts[a]; ok && (m >= 2 || m <= -2) {
						mulSet[m] = true
					}
				}
			}
			if s.Op.IsCmp() {
				for _, a := range s.Args {
					if c, ok := consts[a]; ok {
						guards[c] = true
					}
				}
			}
		}
	})
	muls := make([]int64, 0, len(mulSet))
	for m := range mulSet {
		muls = append(muls, m)
	}
	if len(muls) > 0 && len(muls) <= 16 {
		base := make([]ep, 0, len(guards))
		for c := range guards {
			base = append(base, ei(c))
		}
		for _, t := range base {
			for _, m := range muls {
				if p, ok := t.mul(ei(m)); ok {
					set[p] = true
				}
			}
		}
	}
	out := make([]ep, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].lt(out[j]) })
	return out
}

// BACKWARD PROPAGATION on an arm (HC4-revise: Benhamou, Goualard, Granvilliers
// and Puget 1999). A guard narrows the value it compares; the values that one
// was computed from are narrowed too, by the inverse of each operation, and
// only for the arm, whose every execution satisfies the guard. The facts are
// overwritten and restored when the arm is left (restore), so a value defined
// outside keeps its own fact there. Each rule is an interval inverse:
//
//	z = x + y   ⇒  x ∈ Z − Y,  y ∈ Z − X
//	z = x − y   ⇒  x ∈ Z + Y,  y ∈ X − Z
//	z = −x      ⇒  x ∈ −Z
//	z = x · c   ⇒  x ∈ [⌈Zlo/c⌉, ⌊Zhi/c⌋]   (c ≠ 0 constant; ends swapped for c < 0)
//	z = x · x   ⇒  |x| ≤ ⌊√Zhi⌋
//
// and a π-parameter is its source, so what is learnt of it is learnt of that.
// It is what bounds the sieve's `i` from `(< (* i i) n)`: without it the
// guard narrowed the product and nothing it was computed from.
//
// A saved entry is a value's interval before (old), or its whole fact (full) where more than its interval changed, or a
// difference of the zone (diff: dk's old entry, dhad whether it had one), or the mark bot: the arm's condition is
// unsatisfiable, every disjunct of it refined to ⊥. THE ENTRY IS A SUM, each variant what its change needs: a refinement
// moves a value's interval alone, and saving its whole fact, three intervals, made the trail 390 bytes an entry and
// 8.5 GB of the prover's heaviest tests' allocation (linforms-2026-12-16); an entry is a third of that, a whole fact by
// pointer where an assumption is learnt (holds.go). Entries are restored in reverse order, so each restores its state.
type savedFact struct {
	v    V
	old  iv    // a value's interval before (full nil), or a difference's entry (diff)
	full *fact // a value's whole fact before, where more than its interval changed (learn)
	diff bool
	dk   [2]V
	dhad bool
	bot  bool
}

func (a *intervals) restore(saved []savedFact) {
	for i := len(saved) - 1; i >= 0; i-- {
		x := saved[i]
		switch {
		case x.bot:
		case x.diff:
			if _, had := a.assumed[x.dk]; x.dhad {
				a.putZone(x.dk, x.old, had)
			} else if had {
				a.dropZone(x.dk)
			}
		default:
			if x.full != nil {
				a.fs[x.v] = *x.full
			} else {
				a.fs[x.v].v = x.old
			}
		}
	}
}

// emptied is whether a refinement's entries show the condition unsatisfiable:
// the mark, or a value narrowed to ⊥.
func (a *intervals) emptied(saved []savedFact) bool {
	for _, x := range saved {
		if x.bot || (!x.diff && a.fs[x.v].v.bot) {
			return true
		}
	}
	return false
}

// noteDiff meets the zone's entry for x − y with d on this arm, and y − x's
// with −d, keyed by the values' places as an assumption's are (assumeDiff).
// An empty meet is the arm unsatisfiable.
func (a *intervals) noteDiff(x, y V, d iv, saved []savedFact) []savedFact {
	if PlantGuardZoneUnrecorded || d == ivTop {
		return saved
	}
	px, py := a.itself(x), a.itself(y)
	if px == py || !a.subPairs[[2]V{px, py}] {
		return saved
	}
	saved = a.noteEntry([2]V{px, py}, d, saved)
	return a.noteEntry([2]V{py, px}, negIV(d), saved)
}

func (a *intervals) noteEntry(k [2]V, d iv, saved []savedFact) []savedFact {
	old, had := a.assumed[k]
	m := d
	if had {
		if m = meetIV(old, d); m == old {
			return saved
		}
	}
	saved = append(saved, savedFact{diff: true, dk: k, old: old, dhad: had})
	a.putZone(k, m, had)
	if m.bot {
		saved = append(saved, savedFact{v: -1, bot: true})
	}
	return saved
}

// PlantGuardZoneUnrecorded records no difference for a guard, as before: wc's
// tail t = n − k, under n − k < 4 or k ≥ n, is unbounded above
// (TestAFailedConjunctionIsTheJoinOfItsDisjuncts).
var PlantGuardZoneUnrecorded bool

// condDiff records what a comparison x rel y says of a difference: of x − y
// itself, or, where one side is p − q and the other a constant c, of p − q
// (n − k < 4 bounds n − k, which `t = n − k` reads by relSub).
func (a *intervals) condDiff(x, y V, rel string, saved []savedFact) []savedFact {
	sub := func(v V) (V, V, bool) {
		if d := a.def[a.pl(v)]; d != nil && d.Op == OSub && len(d.Args) == 2 && len(d.Res) == 1 {
			return d.Args[0], d.Args[1], true
		}
		return 0, 0, false
	}
	isLen := func(v V) bool { d := a.def[v]; return d != nil && d.Op == OLen }
	cx, kx := a.constOf(x)
	cy, ky := a.constOf(y)
	switch {
	case kx && ky:
	case ky:
		if p, q, ok := sub(x); ok {
			saved = a.noteDiff(p, q, narrowIV(ivTop, rel, exactIV(cy)), saved)
		}
	case kx:
		if p, q, ok := sub(y); ok {
			saved = a.noteDiff(p, q, narrowIV(ivTop, flip(rel), exactIV(cx)), saved)
		}
	case !isLen(x) && !isLen(y):
		saved = a.noteDiff(x, y, diffOf(rel), saved)
	}
	return saved
}

// THE FAILURE OF A CONJUNCTION IS A DISJUNCTION (De Morgan), and so is a branch
// c ? A : B holding, (c ∧ A) ∨ (¬c ∧ B). An interval box is no disjunction, but
// the abstraction α of a Galois connection preserves joins, α(X ∪ Y) = α(X) ⊔
// α(Y) (Cousot and Cousot 1979), so the best box of the disjunction is the
// hull of its disjuncts' boxes: each disjunct is refined alone, one refined
// to ⊥ dropped (it is no execution), the one left applied exactly, and of
// several, a value's fact or a difference is narrowed to the join of what each
// says of it, where each says something. joinDisjuncts takes the disjuncts as
// refinements and returns the arm's.
func (a *intervals) joinDisjuncts(saved []savedFact, ds ...func([]savedFact) []savedFact) []savedFact {
	// a disjunct's outcome: each value it narrowed and its fact there, each
	// difference and its entry there (diff), in the order refined
	type entry struct {
		v    V
		k    [2]V
		x    iv
		diff bool
	}
	var live []int
	var outs [][]entry
	for i, f := range ds {
		s := f(nil)
		if a.emptied(s) {
			a.restore(s)
			continue
		}
		o := make([]entry, 0, len(s))
		for _, x := range s {
			switch {
			case x.diff:
				o = append(o, entry{k: x.dk, x: a.assumed[x.dk], diff: true})
			case !x.bot:
				o = append(o, entry{v: x.v, x: a.fs[x.v].v})
			}
		}
		a.restore(s)
		live, outs = append(live, i), append(outs, o)
	}
	switch len(live) {
	case 0:
		return append(saved, savedFact{v: -1, bot: true})
	case 1:
		return ds[live[0]](saved)
	}
	a.lossy = true
	for _, o := range outs {
		for _, e := range o {
			if !e.diff {
				a.support = append(a.support, a.pl(e.v))
			}
		}
	}
	// what a disjunct says of e's value or difference: its fact at the end
	find := func(o []entry, e entry) (iv, bool) {
		for i := len(o) - 1; i >= 0; i-- {
			if o[i].diff == e.diff && (e.diff && o[i].k == e.k || !e.diff && o[i].v == e.v) {
				return o[i].x, true
			}
		}
		return iv{}, false
	}
	first := outs[0]
	for i := len(first) - 1; i >= 0; i-- {
		e := first[i]
		if _, dup := find(first[i+1:], e); dup {
			continue // each entry of a value reads its final fact: one is enough
		}
		j, all := e.x, true
		for _, o := range outs[1:] {
			y, ok := find(o, e)
			if !ok {
				all = false
				break
			}
			j = joinIV(j, y)
		}
		if !all {
			continue
		}
		if e.diff {
			saved = a.noteDiff(e.k[0], e.k[1], j, saved)
		} else if cur := a.fs[e.v].v; meetIV(cur, j) != cur {
			saved = append(saved, savedFact{v: e.v, old: a.fs[e.v].v})
			a.fs[e.v].v = meetIV(cur, j)
		}
	}
	return saved
}

// back meets v's fact with z on this arm, and propagates to what v was computed
// from, to the given depth.
func (a *intervals) back(v V, z iv, saved []savedFact, depth int) []savedFact {
	if depth < 0 || v < 0 || int(v) >= len(a.fs) {
		return saved
	}
	cur := a.fs[v].v
	m := meetIV(cur, z)
	if m == cur {
		return saved
	}
	saved = append(saved, savedFact{v: v, old: a.fs[v].v})
	a.fs[v].v = m
	if src, ok := a.piOf[v]; ok {
		saved = a.back(src, m, saved, depth)
	}
	d := a.def[v]
	if d == nil || len(d.Res) != 1 {
		return saved
	}
	arg := func(i int) iv { return a.fs[d.Args[i]].v }
	switch d.Op {
	case OAdd:
		saved = a.back(d.Args[0], subIV(m, arg(1)), saved, depth-1)
		saved = a.back(d.Args[1], subIV(m, arg(0)), saved, depth-1)
	case OSub:
		saved = a.back(d.Args[0], addIV(m, arg(1)), saved, depth-1)
		saved = a.back(d.Args[1], subIV(arg(0), m), saved, depth-1)
	case ONeg:
		saved = a.back(d.Args[0], negIV(m), saved, depth-1)
	case OMul:
		x, y := d.Args[0], d.Args[1]
		if a.pl(x) == a.pl(y) {
			if r, ok := invSquare(m); ok {
				saved = a.back(x, r, saved, depth-1)
			}
			break
		}
		for _, pair := range [][2]V{{x, y}, {y, x}} {
			if c, ok := a.constOf(pair[1]); ok {
				if r, ok := invMulConst(m, c); ok {
					saved = a.back(pair[0], r, saved, depth-1)
				}
			}
		}
	}
	return saved
}

// arm evaluates one arm of a branch or an `if` under its guard's value. When
// the guard, applied, empties a value's fact (cond's narrowing reached ⊥), no
// execution takes the arm: it is dead, as it is when a π of it is empty.
//
// THE ARM'S CONDITION IS EVERY ENCLOSING ARM'S AND ITS OWN: a case's arm i
// holds Dᵢ = Pᵢ ∧ ¬P₁ ∧ … ∧ ¬Pᵢ₋₁ (ADR 0162), on immutable values, so each
// enclosing condition holds wherever this arm runs. Refining by a conjunction
// one conjunct at a time is not the box of the conjunction: a disjunction
// ¬P₁ refined before Pᵢ is known keeps its dead disjunct. So the enclosing
// conditions are applied again under this one, Granger's local decreasing
// iteration (1992), each step sound and the sequence decreasing; one step is
// taken. wc's tail arm `how == 0` under ¬P₁ is so n − k ≤ 3, its disjunct
// ¬(how ∈ {0, 1}) dead there.
//
// A condition whose refinement took no join is not applied again: its
// refinement was its conjuncts' own, and the join is what a later condition
// can make exact by emptying a disjunct.
func (a *intervals) arm(c V, holds bool, r *Region) (y []fact, ok bool, end *armEnd) {
	end = &armEnd{r: r}
	outer, outerSup := a.lossy, a.support
	a.lossy, a.support = false, nil
	sv := a.cond(c, holds, nil, 3)
	lossy, sup := a.lossy, a.support
	if !PlantArmConditionOnce && len(sv) > 0 {
		// only where this arm narrowed a value a lossy condition's disjuncts
		// read can applying it again empty one of them
		mine := map[V]bool{}
		for _, x := range sv {
			if !x.diff && !x.bot {
				mine[a.pl(x.v)] = true
			}
		}
		for i := len(a.pending) - 1; i >= 0; i-- {
			if p := a.pending[i]; p.lossy && meets(p.support, mine) {
				sv = a.cond(p.c, p.holds, sv, 3)
			}
		}
	}
	a.lossy, a.support = outer, outerSup
	defer a.restore(sv)
	if a.emptied(sv) {
		a.dead(r)
		return nil, false, end
	}
	a.pending = append(a.pending, pendingCond{c, holds, lossy, sup})
	around := a.ending
	end.sv, a.ending = sv, end
	defer func() { a.pending, a.ending = a.pending[:len(a.pending)-1], around }()
	y, ok = a.region(r)
	return y, ok, end
}

type pendingCond struct {
	c       V
	holds   bool
	lossy   bool // its refinement joined two live disjuncts
	support []V  // the places those disjuncts narrowed
}

func meets(vs []V, m map[V]bool) bool {
	for _, v := range vs {
		if m[v] {
			return true
		}
	}
	return false
}

// PlantArmConditionOnce applies an enclosing arm's condition only where it is
// met, as before: wc's tail arm is refined by ¬P₁ before `how == 0`, and
// n − k is unbounded there (TestAFailedConjunctionIsTheJoinOfItsDisjuncts).
var PlantArmConditionOnce bool

// dead gives every value an unreachable region defines the fact ⊥, which is
// exact: no execution defines one. Its exits contribute nothing, since the
// region is not evaluated; and an operation in it is proven (⊥ is inside
// every set), as the term analysis counts one.
func (a *intervals) dead(r *Region) {
	// ⊥ in every component, a table's length and elements included: a dead
	// table holds nothing, so it adds nothing to its class's hull (a missing
	// component would read as ⊤, and did: read-loop's bytes, irstep4c).
	bot := fact{v: ivBot, ln: ivBot, el: ivBot, hasLn: true, hasEl: true}
	var walk func(r *Region)
	walk = func(r *Region) {
		for _, p := range r.Params {
			a.fs[p] = bot
		}
		for _, pi := range r.Pis {
			a.fs[pi.V] = bot
		}
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				a.fs[v] = bot
			}
			if r.Stmts[i].Op == OLoop {
				a.halts[&r.Stmts[i]] = true // never entered: it halts vacuously
			}
			for _, sub := range r.Stmts[i].Sub {
				walk(sub)
			}
		}
		if r.T == TBranch {
			walk(r.Then)
			walk(r.Else)
		}
	}
	walk(r)
}

// THE QUOTIENT OF A TWO-DIGIT NUMERAL (Knuth, TAOCP 2 §4.3.1): for
// t = u·C + w with C a positive constant, w ∈ [0, C) and 0 ≤ u < d, the guard
// u < d a π of the divisor d itself,
//
//	t ≤ (d − 1)·C + (C − 1) = d·C − 1 < d·C,   so   0 ≤ ⌊t/d⌋ ≤ C − 1.
//
// It is relational, the ratio of t's end to d's being no bound at all, and it
// is what Algorithm D's estimate needs: a window whose top digit is below the
// divisor's has a one-digit quotient. numeralQuotient answers C − 1, the
// largest digit, where it applies; C is a product of constants, as a power
// past the word is written, at most 2⁶⁴ (base 2⁶⁴'s digit is the unsigned
// word's, ADR 0105).
//
// THE UNSIGNED WORD'S u64+ AND u64* ARE ℤ'S + AND · on the integers they hold
// (wordsel chose each where the residue map agrees with ℤ), so the lemma reads
// them as it reads OAdd and OMul: at B = 2³² a numeral's window is the word's
// (ADR 0124).
func (a *intervals) numeralQuotient(t, d V) (ep, bool) {
	dt := a.def[a.pl(a.unconv(t))]
	// u·C + w, or the digits' composition (u << k) | w, which is u·2^k + w where w < 2^k: the bits are disjoint
	// (eshapes-research §2), and w's bound is asked below as the sum's is
	if dt == nil || !(a.isAdd(dt) || dt.Op == OOr && !PlantQuotientNoCompose && !PlantQuotientWordOnly) || len(dt.Args) != 2 {
		return ep{}, false
	}
	for k := 0; k < 2; k++ {
		m, w := dt.Args[k], dt.Args[1-k]
		u, c, ok := a.scaled(m)
		if !ok || c.Sign() <= 0 {
			continue
		}
		top, ok := fromBig(new(big.Int).Sub(c, big.NewInt(1)))
		if !ok || u64Max.lt(top) {
			continue
		}
		fw, fu, fd := a.fs[w].v, a.fs[u].v, a.fs[d].v
		if !fw.within(ei(0), top) || !fu.within(ei(0), u64Max) || !fd.within(ei(1), u64Max) {
			continue
		}
		// the guard u < d is on the integers: through the unsigned word's
		// conversions, each the identity on the integer it holds
		// the guard's π is on u as written, a conversion's result where the digit crossed rows (the double word's kernel
		// inlined at a site, eshapes-research §2), or on the integer beneath
		u0 := u
		u, dd := a.unconv(u), a.unconv(d)
		pi, isPi := a.piRel[u0]
		if !isPi {
			pi, isPi = a.piRel[u]
		}
		below := isPi && a.pl(a.unconv(pi.Other)) == a.pl(dd) && pi.Rel == "lt"
		// or u IS A REMAINDER BY d, below it by Euclid's theorem: the long division's step, (r·C + w) / d at r = x % d, with no test to say so (u128lang-2026-12-13)
		if r := a.def[a.pl(u)]; r != nil && len(r.Args) == 2 && !PlantQuotientRemainderUnread && !PlantQuotientWordOnly {
			rem := r.Op == ORem || r.Op == OMod || r.Op == OCall && r.Name == "u64%"
			below = below || rem && a.pl(a.unconv(r.Args[1])) == a.pl(dd)
		}
		if below || PlantQuotientUnasked {
			return top, true
		}
	}
	return ep{}, false
}

// isAdd and isMul are ℤ's + and ·, and the unsigned word's, which are ℤ's on
// the integers it holds; PlantQuotientWordOnly reads ℤ's alone, as before ADR
// 0124, and TestTheLibraryIsDecidedOnEveryTargetItServes must see windows32's
// Algorithm D undecided.
func (a *intervals) isAdd(d *Stmt) bool {
	return d.Op == OAdd || !PlantQuotientWordOnly && d.Op == OCall && d.Name == "u64+"
}
func (a *intervals) isMul(d *Stmt) bool {
	return d.Op == OMul || !PlantQuotientWordOnly && d.Op == OCall && d.Name == "u64*"
}

// PlantQuotientRemainderUnread asks a test of a top digit that is a remainder by the divisor (TestALongDivisionsStepIsADigit).
var PlantQuotientRemainderUnread bool

// PlantQuotientNoCompose reads the lemma on a product and a sum alone, as before: the double word's 2-by-1 division by a
// run-time word, ((h << 64) | l) / w under h < w, is undecided (TestTheDoubleWordsTheoryIsTheIntegers).
var PlantQuotientNoCompose bool

// PlantQuotientWordOnly is the lemma on ℤ's operations alone, as before ADR 0124 (and before its reading of the digits'
// composition, which also decides windows32's division).
var PlantQuotientWordOnly bool

// PlantQuotientUnasked applies the two-digit lemma without its premise
// u < d: TestATwoDigitQuotientNeedsItsTopDigitBelowTheDivisor must see a
// window whose top digit equals the divisor proven to a one-digit quotient.
var PlantQuotientUnasked bool

// wordTop is S₆₄'s top, a digit's and a divisor's bound here.
var wordTop = ei(1<<63 - 1)

// scaled reads m as u·C, C a product of positive constants, as a power past
// the word is written (2^63 is 2^62 · 2): (u, C).
func (a *intervals) scaled(m V) (V, *big.Int, bool) {
	d := a.def[a.pl(a.unconv(m))]
	// u << k is u·2^k
	if d != nil && d.Op == OShl && len(d.Args) == 2 && !PlantQuotientNoCompose && !PlantQuotientWordOnly {
		if k, ok := a.constOf(d.Args[1]); ok && k >= 0 && k <= 64 {
			return d.Args[0], new(big.Int).Lsh(big.NewInt(1), uint(k)), true
		}
	}
	if d == nil || !a.isMul(d) || len(d.Args) != 2 {
		return 0, nil, false
	}
	for k := 0; k < 2; k++ {
		if c, ok := a.constOf(d.Args[1-k]); ok && c > 0 {
			if u, c2, ok := a.scaled(d.Args[k]); ok {
				return u, new(big.Int).Mul(big.NewInt(c), c2), true
			}
			return d.Args[k], big.NewInt(c), true
		}
		// a constant past the word, `2^64`, is a sum of its digits on the IR: one integer, by its fact
		if x := a.fs[d.Args[1-k]].v; x.finite() && !x.bot && x.lo == x.hi && x.lo.sign() > 0 && !PlantQuotientRemainderUnread {
			return d.Args[k], x.lo.big(), true
		}
	}
	return 0, nil, false
}

// pl is a value's π-source, so x·x through two π-renamings is still a square.
// unconv is v without the unsigned word's conversions (`u64-of`,
// `int-of-u64`), which wordsel places only where the integer is in both words,
// so each is the identity on it; PlantQuotientWordOnly keeps them.
func (a *intervals) unconv(v V) V {
	for !PlantQuotientWordOnly {
		d := a.def[a.pl(v)]
		if d == nil || d.Op != OCall || (d.Name != "u64-of" && d.Name != "int-of-u64") || len(d.Args) != 1 {
			return v
		}
		v = d.Args[0]
	}
	return v
}

func (a *intervals) pl(v V) V { return a.piOf.root(v) }

// itself is the value v is, whatever name it has: a π's source, and what `the` is given, which is its answer. WHAT IS SAID OF A DIFFERENCE IS SAID OF THE VALUES AND NOT OF THEIR NAMES, so the zone is keyed by it: `a <= b` was lost
// where b had gone through a definition's set, and `b - a` was below 0 to a host that takes none (ascribed-2026-12-26). Only the zone: the set `the` claims is of its answer until it is proven, and a claim read of its own operand would prove itself.
func (a *intervals) itself(v V) V {
	for {
		v = a.pl(v)
		d := a.def[v]
		if d == nil || d.Op != OThe || PlantAscribedApart {
			return v
		}
		v = d.Args[0]
	}
}

// PlantAscribedApart keys it by the name (TestADifferenceIsOfTheValuesThemselves).
var PlantAscribedApart bool

func (a *intervals) constOf(v V) (int64, bool) {
	d := a.def[v]
	switch {
	case d == nil:
	case d.Op == OConst && d.Lit.Kind == core.KInt:
		return d.Lit.Int, true
	case d.Op == OCall && (d.Name == "u64-of" || d.Name == "int-of-u64") && len(d.Args) == 1:
		// The residue map is the identity on S ∩ U = [0, 2⁶³): a literal
		// there converts to itself, as `(u64-of 10)` does.
		if k, ok := a.constOf(d.Args[0]); ok && k >= 0 {
			return k, true
		}
	}
	return 0, false
}

// invSquare is what x·x ∈ z says of x: |x| ≤ ⌊√z.hi⌋, and nothing when z has
// no finite, non-negative upper end.
func invSquare(z iv) (iv, bool) {
	if z.bot || z.phi || z.hi.sign() < 0 {
		return iv{}, false
	}
	r := isqrtE(z.hi)
	return rangeE(r.neg(), r), true
}

// invMulConst is what x·c ∈ z says of x, for a constant c ≠ 0: x = z/c exactly,
// so x ∈ [⌈z.lo/c⌉, ⌊z.hi/c⌋], the ends swapped for c < 0. A finite end of z
// gives an end of x; an infinite one gives the matching infinity.
func invMulConst(z iv, c int64) (iv, bool) {
	if z.bot || c == 0 || (z.nlo && z.phi) {
		return iv{}, false
	}
	out := iv{nlo: true, phi: true}
	lo, hi, k := z.lo, z.hi, ei(c)
	if c > 0 {
		if !z.nlo {
			out.lo, out.nlo = ceilDivE(lo, k), false
		}
		if !z.phi {
			out.hi, out.phi = floorDivE(hi, k), false
		}
	} else {
		if !z.phi {
			out.lo, out.nlo = ceilDivE(hi, k), false
		}
		if !z.nlo {
			out.hi, out.phi = floorDivE(lo, k), false
		}
	}
	if !out.nlo && !out.phi && out.hi.lt(out.lo) {
		return iv{bot: true}, true // no x times c lies in z: the arm is unreachable
	}
	return out.norm(), true
}

// isqrt is ⌊√n⌋ for n ≥ 0, exact: the float estimate is corrected in integers,
// and the comparison r+1 ≤ n/(r+1) cannot overflow.
func isqrt(n int64) int64 {
	r := int64(math.Sqrt(float64(n)))
	for r > 0 && r > n/r {
		r--
	}
	for r+1 <= n/(r+1) {
		r++
	}
	return r
}

// cond applies what an arm's guard says to the arm: on the true arm the
// condition holds, on the false arm its negation does, on every execution of
// the arm. A comparison `x rel y` narrows both operands and propagates backward
// (back); `(if a b false)`, which is a ∧ b (L10), gives both on its true arm,
// and `(if a true b)`, a ∨ b, gives both negations on its false arm. What it
// narrows is restored when the arm is left.
//
// A π-parameter carries the same fact for a value the arm READS; this is for
// the rest. Lowering makes no π for a compared value the arm never reads, so
// the sieve's arm under `(>= (* i i) 20000)` knew nothing of i without it.
func (a *intervals) cond(c V, holds bool, saved []savedFact, depth int) []savedFact {
	d := a.def[c]
	if d == nil || depth < 0 {
		return saved
	}
	switch {
	case d.Op.IsCmp() && len(d.Args) == 2:
		rel := relOf(d.Op)
		if !holds {
			rel = negate(rel)
		}
		x, y := d.Args[0], d.Args[1]
		saved = a.back(x, narrowIV(a.fs[x].v, rel, a.fs[y].v), saved, 3)
		saved = a.back(y, narrowIV(a.fs[y].v, flip(rel), a.fs[x].v), saved, 3)
		saved = a.condDiff(x, y, rel, saved)
	case d.Op == OCall && u64Rel[d.Name] != "" && len(d.Args) == 2:
		// THE UNSIGNED WORD'S ORDER IS ℤ'S ON U (targets/go/u64.oro): wordsel
		// emits these only where both operands are in U, and a u64 value is in
		// U, so each operand is met with U and the comparison read as ℤ's.
		rel := u64Rel[d.Name]
		if !holds {
			rel = negate(rel)
		}
		x, y := d.Args[0], d.Args[1]
		fx, fy := meetIV(a.fs[x].v, ivU), meetIV(a.fs[y].v, ivU)
		saved = a.back(x, narrowIV(fx, rel, fy), saved, 3)
		saved = a.back(y, narrowIV(fy, flip(rel), fx), saved, 3)
	case d.Op == OIf && len(d.Sub) == 2 && PlantYieldThroughBranch:
		// the old reading: an arm's value its first yield, through a branch
		y0, y1 := oldFirstYield(d.Sub[0]), oldFirstYield(d.Sub[1])
		if len(y0) != 1 || len(y1) != 1 {
			return saved
		}
		switch {
		case holds && isConst(a.def, y1[0], false):
			saved = a.cond(d.Args[0], true, saved, depth-1)
			saved = a.cond(y0[0], true, saved, depth-1)
		case !holds && isConst(a.def, y0[0], true):
			saved = a.cond(d.Args[0], false, saved, depth-1)
			saved = a.cond(y1[0], false, saved, depth-1)
		}
	case d.Op == OIf && len(d.Sub) == 2:
		// (c ? A : B) = v is (c ∧ A = v) ∨ (¬c ∧ B = v), the join of the two;
		// a ∧ b is c ? b : false, so its holding has one live disjunct
		saved = a.branchCond(saved, d.Args[0], d.Sub[0], d.Sub[1], holds, depth)
	}
	return saved
}

// armCond refines by an arm's value holding (or failing): an arm that yields
// b is b's condition, one that yields the constant ¬holds or never completes
// (a crash into ∅, ADR 0090) is no execution of it, and an arm ending in a
// branch c ? Y₁ : Y₂ is (c ∧ Y₁) ∨ (¬c ∧ Y₂), the join of the two
// (joinDisjuncts). The first yield of a branch is no arm's value: read so, a
// value of a region proven dead refined the live arm to ⊥
// (templates-2026-11-26).
func (a *intervals) armCond(r *Region, holds bool, saved []savedFact, depth int) []savedFact {
	if depth < 0 {
		return saved
	}
	if PlantYieldThroughBranch {
		if y := oldFirstYield(r); len(y) == 1 {
			return a.cond(y[0], holds, saved, depth)
		}
		return saved
	}
	switch r.T {
	case TYield:
		if len(r.Args) != 1 {
			return saved
		}
		if isConst(a.def, r.Args[0], !holds) {
			return append(saved, savedFact{v: -1, bot: true})
		}
		return a.cond(r.Args[0], holds, saved, depth)
	case TUnreachable:
		return append(saved, savedFact{v: -1, bot: true})
	case TBranch:
		return a.branchCond(saved, r.Cond, r.Then, r.Else, holds, depth)
	}
	return saved
}

// oldFirstYield is the reading PlantYieldThroughBranch restores: an arm's
// value its yield, or its branch's then arm's, or else arm's.
func oldFirstYield(r *Region) []V {
	switch r.T {
	case TYield:
		return r.Args
	case TBranch:
		if y := oldFirstYield(r.Then); y != nil {
			return y
		}
		return oldFirstYield(r.Else)
	}
	return nil
}

// branchCond refines by c ? t : e having the value holds, (c ∧ t) ∨ (¬c ∧ e).
// A disjunct whose arm never yields holds, by its form (the constant ¬holds
// wherever it completes, or no completion), is empty and costs nothing: a ∧ b
// holding is c ∧ b alone, as the conjunction's own rule had it. Only two live
// disjuncts are refined each and joined.
func (a *intervals) branchCond(saved []savedFact, c V, t, e *Region, holds bool, depth int) []savedFact {
	d1 := func(s []savedFact) []savedFact {
		s = a.cond(c, true, s, depth-1)
		return a.armCond(t, holds, s, depth-1)
	}
	d2 := func(s []savedFact) []savedFact {
		s = a.cond(c, false, s, depth-1)
		return a.armCond(e, holds, s, depth-1)
	}
	never1, never2 := armConstOK(a.def, t, !holds) >= 0, armConstOK(a.def, e, !holds) >= 0
	switch {
	case never1 && never2:
		return append(saved, savedFact{v: -1, bot: true})
	case never1:
		return d2(saved)
	case never2:
		return d1(saved)
	}
	return a.joinDisjuncts(saved, d1, d2)
}

// u64Rel is the relation each unsigned comparison is, on U.
var u64Rel = map[string]string{"u64<": "lt", "u64<=": "le", "u64>": "gt", "u64>=": "ge", "u64=": "eq"}

// THE UNSIGNED WORD'S TRANSFERS (targets/go/u64.oro). U = [0, 2⁶⁴) and the
// signed word S = [−2⁶³, 2⁶³) are two sets of representatives of ℤ/2⁶⁴, and
// the primitives are the residue map r between them: `u64-of` is r_U, the
// representative in U; `int-of-u64` is r_S; `u64+ − ·` are r_U of ℤ's result;
// `u64/` and `u64%` are ℤ's on U, where neither wraps. Each transfer is the
// exact image under r of an interval inside one period, and U otherwise, so it
// is sound for every argument and not only for the ones wordsel produces (on
// S ∩ U, which is all it produces, r is the identity and nothing is lost).

// shiftIV is x + k for an end k, x finite.
func shiftIV(x iv, k ep) iv {
	if x.bot {
		return x
	}
	return addIV(x, rangeE(k, k))
}

func u64Of(x iv) iv {
	if x.bot {
		return x
	}
	// r_U(x) = x on [0, 2⁶⁴), and x + 2⁶⁴ on [−2⁶⁴, 0): each piece is an exact
	// image; x reaching outside [−2⁶⁴, 2⁶⁴) wraps more than once, and is U.
	if !x.within(two64.neg(), u64Max) {
		return ivU
	}
	out := meetIV(x, ivU)
	if neg := meetIV(x, iv{hi: ei(-1), nlo: true}); !neg.bot {
		out = joinIV(out, shiftIV(neg, two64))
	}
	return out
}

func intOfU64(x iv) iv {
	x = meetIV(x, ivU) // a u64 is in U
	if x.bot {
		return x
	}
	// r_S(x) = x on [0, 2⁶³), and x − 2⁶⁴ on [2⁶³, 2⁶⁴)
	top, _ := two63.sub(ei(1))
	out := meetIV(x, rangeE(ep{}, top))
	if hi := meetIV(x, rangeE(two63, u64Max)); !hi.bot {
		out = joinIV(out, shiftIV(hi, two64.neg()))
	}
	return out
}

func u64Arith(op string, x, y iv) iv {
	x, y = meetIV(x, ivU), meetIV(y, ivU)
	var r iv
	switch op {
	case "u64+":
		r = addIV(x, y)
	case "u64-":
		r = subIV(x, y)
	case "u64*":
		r = mulIV(x, y)
	case "u64/":
		return divIV(x, y)
	default:
		return remIV(x, y)
	}
	// r_U is the identity where ℤ's result is in U; elsewhere only U is known.
	if r.within(ep{}, u64Max) {
		return r
	}
	return ivU
}

// andIV is the mask's law, in two's complement: a NON-NEGATIVE operand m
// bounds x & m to [0, m] whatever x is (every bit of the result is a bit of m,
// and its sign bit is m's, 0), so with both non-negative the result is in
// [0, min]. With neither non-negative nothing is said. These are `and-left`
// and `and-right` (emit/lang-facts.oro, F9), each applied where its premise
// holds on the whole interval.
func andIV(a, b iv) iv {
	if a.bot || b.bot {
		return ivBot
	}
	nonNeg := func(x iv) bool { return !x.nlo && x.lo.sign() >= 0 }
	switch {
	case nonNeg(a) && nonNeg(b):
		if a.phi && b.phi {
			return iv{phi: true}
		}
		if a.phi {
			return rangeE(ep{}, b.hi)
		}
		if b.phi {
			return rangeE(ep{}, a.hi)
		}
		return rangeE(ep{}, minE(a.hi, b.hi))
	case nonNeg(a):
		return iv{hi: a.hi, phi: a.phi}.norm()
	case nonNeg(b):
		return iv{hi: b.hi, phi: b.phi}.norm()
	}
	return ivTop
}

// shrIV is the right shift on a NON-NEGATIVE x, where the logical and the
// arithmetic shift agree: x >> k = ⌊x / 2ᵏ⌋, increasing in x and decreasing in
// k, so for k ∈ [kl, kh] ⊆ [0, 62] it lies in [⌊x.lo / 2^kh⌋, ⌊x.hi / 2^kl⌋].
// Anything else is ⊤, as the term analysis's rule is.
func shrIV(a, k iv) iv {
	if a.bot || k.bot {
		return ivBot
	}
	kl, okl := k.lo.i64()
	kh, okh := k.hi.i64()
	if a.nlo || a.lo.sign() < 0 || !k.finite() || !okl || !okh || kl < 0 || kh > 62 {
		return ivTop
	}
	out := iv{lo: floorDivE(a.lo, ei(1<<kh)), phi: a.phi}
	if !a.phi {
		out.hi = floorDivE(a.hi, ei(1<<kl))
	}
	return out.norm()
}

// relOf is the relation a comparison operation is.
func relOf(o Op) string {
	switch o {
	case OEq:
		return "eq"
	case ONe:
		return "ne"
	case OLt:
		return "lt"
	case OLe:
		return "le"
	case OGt:
		return "gt"
	case OGe:
		return "ge"
	}
	return ""
}

// relSub is the difference x − y, met with what x's step against y says of it
// (and the mirror): if x − y ∈ Δ(x, base y) then so is the value of `(- x y)`.
// The interval difference fact(x) − fact(y) forgets that x was computed from
// y; the step keeps it. jsonfmt's `(- ni i)` for a scanner ni = tok-end(src, i)
// started at i is ≥ 0 this way, and not by intervals.
func (a *intervals) relSub(x, y V, r iv) iv {
	if r.bot || (r.finite() && r.lo == r.hi) {
		return r // nothing to tighten
	}
	px, py := a.itself(x), a.itself(y)
	if d := a.deltaFrom(x, func(v V) bool { return a.itself(v) == py }, 4); !d.bot && d != ivTop {
		r = meetIV(r, d)
	}
	if d := a.deltaFrom(y, func(v V) bool { return a.itself(v) == px }, 4); !d.bot && d != ivTop {
		r = meetIV(r, negIV(d))
	}
	r = meetIV(r, a.guardDiff(x, y))
	r = meetIV(r, negIV(a.guardDiff(y, x)))
	return r
}

// guardDiff is what an arm's guard says of x − y: a π-parameter carries the
// guard it was renamed under, x rel o, and where o is y's value (the same
// place), x − y lies in rel's half-line, [1, +∞) for x > y. It is the one
// entry of a difference-bound matrix (Miné 2001, the zone domain) that a
// guard states, kept by the π and not by the intervals, which forget that
// two values were compared. Euclid's subtraction, `p > q -> again(p - q, q)`,
// is p − q ≥ 1 this way, and ⊤ by intervals. ⊤ when no π on x's chain names y.
func (a *intervals) guardDiff(x, y V) iv {
	out, py := ivTop, a.itself(y)
	if d, ok := a.assumed[[2]V{a.itself(x), py}]; ok {
		out = meetIV(out, d)
	}
	for v, n := x, 0; n < 8; n++ {
		if pi, ok := a.piRel[v]; ok && !pi.Len && (PlantGuardDiffAnyOther || a.itself(pi.Other) == py) {
			out = meetIV(out, diffOf(pi.Rel))
		}
		src, ok := a.piOf[v]
		if !ok {
			d := a.def[v]
			if d == nil || d.Op != OThe || PlantAscribedApart {
				break
			}
			src = d.Args[0]
		}
		v = src
	}
	return out
}

// diffOf is the half-line x − o lies in when x rel o holds.
func diffOf(rel string) iv {
	switch rel {
	case "gt":
		return iv{lo: ei(1), phi: true}
	case "ge":
		return iv{phi: true}
	case "lt":
		return iv{hi: ei(-1), nlo: true}
	case "le":
		return iv{nlo: true}
	case "eq":
		return exactIV(0)
	}
	return ivTop
}

// PlantGuardDiffAnyOther reads a π's guard as a difference against any value,
// not only the one it compared: under p > q, p − r ≥ 1 for every r.
// TestAGuardBoundsItsOwnDifference must see a wrong claim accepted.
var PlantGuardDiffAnyOther bool

// ensuresBound is the set a postcondition allows its result, from the facts of
// the parameters it names: `(= result E)` is ⟦E⟧, `(<= result E)` and the
// other orders are half-lines, a conjunction is the meet, and anything else is
// ⊤, which only weakens. ⟦E⟧ is interval arithmetic over + − · / % and
// negation of names and literals.
func ensuresBound(q *core.Term, env map[string]iv) iv {
	if q.Kind != core.KApp || q.Op().Kind != core.KName {
		return ivTop
	}
	args := q.Args()
	// (if a b false): a conjunction, as the reader spells it
	if q.Op().Name == "if" && len(args) == 3 && args[2].Kind == core.KBool && !args[2].IsTrue() {
		return meetIV(ensuresBound(args[0], env), ensuresBound(args[1], env))
	}
	if len(args) != 2 {
		return ivTop
	}
	rel := emit.CmpOp(q.Op().Name)
	isResult := func(t *core.Term) bool { return t.Kind == core.KName && t.Name == core.ResultName }
	var other *core.Term
	switch {
	case isResult(args[0]):
		other = args[1]
	case isResult(args[1]):
		other, rel = args[0], flip(rel)
	default:
		return ivTop
	}
	e := evalTerm(other, env)
	switch rel {
	case "eq":
		return e
	case "le":
		return iv{hi: e.hi, nlo: true, phi: e.phi}.norm()
	case "lt":
		return narrowIV(ivTop, "lt", e)
	case "ge":
		return iv{lo: e.lo, nlo: e.nlo, phi: true}.norm()
	case "gt":
		return narrowIV(ivTop, "gt", e)
	}
	return ivTop
}

// evalTerm is an integer term's interval over the names' facts.
func evalTerm(t *core.Term, env map[string]iv) iv {
	switch t.Kind {
	case core.KInt:
		return exactIV(t.Int)
	case core.KName:
		if v, ok := env[t.Name]; ok {
			return v
		}
		return ivTop
	case core.KApp:
		if t.Op().Kind != core.KName {
			return ivTop
		}
		xs := t.Args()
		switch emit.ArithOp(t.Op().Name, len(xs)) {
		case "add":
			return addIV(evalTerm(xs[0], env), evalTerm(xs[1], env))
		case "sub":
			return subIV(evalTerm(xs[0], env), evalTerm(xs[1], env))
		case "mul":
			return mulIV(evalTerm(xs[0], env), evalTerm(xs[1], env))
		case "div":
			return divIV(evalTerm(xs[0], env), evalTerm(xs[1], env))
		case "rem":
			return remIV(evalTerm(xs[0], env), evalTerm(xs[1], env))
		case "neg":
			return negIV(evalTerm(xs[0], env))
		case "shr":
			// ℤ's own (ADR 0082), so a host shift can state its law
			return shrZ(evalTerm(xs[0], env), evalTerm(xs[1], env))
		case "and":
			return andZ(evalTerm(xs[0], env), evalTerm(xs[1], env))
		}
	}
	return ivTop
}

// exitsNarrow meets each value a region passes to a receiver with the
// receiver's fact, when the value is DEFINED in that region. A region is
// straight-line up to its terminator, so every execution that defines such a
// value reaches the terminator and hands it over: on that execution it IS the
// receiver's value. A continue's receiver is the loop's parameter, whose
// post-fixpoint fact holds at every head (the trip theorems' too, since a
// continue's argument is a head value after one more back edge); a yield's is
// the `if`'s result. The narrowing then descends into an `if` whose result it
// narrowed. A value defined elsewhere may reach other receivers, and is left.
// contRecv is for continues, yieldRecv for yields and breaks (nil: none).
func (a *intervals) exitsNarrow(r *Region, contRecv, yieldRecv []iv) {
	defined := map[V]bool{}
	for i := range r.Stmts {
		for _, v := range r.Stmts[i].Res {
			defined[v] = true
		}
	}
	var recv []iv
	switch r.T {
	case TContinue:
		recv = contRecv
	case TYield, TBreak:
		recv = yieldRecv
	case TBranch:
		a.exitsNarrow(r.Then, contRecv, yieldRecv)
		a.exitsNarrow(r.Else, contRecv, yieldRecv)
	}
	for j, x := range r.Args {
		if j < len(recv) && defined[x] && a.comesTo(r, a.made[x].at+1, len(r.Stmts)) {
			a.fs[x].v = meetIV(a.fs[x].v, recv[j])
		}
	}
	// then into each `if` of this region, with its (possibly narrowed) results
	for i := range r.Stmts {
		st := &r.Stmts[i]
		if st.Op != OIf {
			continue
		}
		res := make([]iv, len(st.Res))
		for j, v := range st.Res {
			res[j] = a.fs[v].v
		}
		for _, sub := range st.Sub {
			a.exitsNarrow(sub, nil, res)
		}
	}
}

// PlantLoopThresholdFault widens every loop up to the function's thresholds,
// as before per-loop thresholds: the length of a table without its trailing zeros is
// then held past the word (TestATrimmedLengthNeedsItsLoopsThresholds).
var PlantLoopThresholdFault = false

// PER-LOOP THRESHOLDS (Blanchet et al. 2003, §7.1.2; Lakhdar-Chaouch, Jeannet
// and Girault 2011). A loop's fixed point can stop only where its own
// transfer can: at a constant the loop uses, at an end of a fact it reads from
// outside, a neighbour of either, or a guard's image under its own scalings.
// A constant used only elsewhere in the function bounds nothing here, and
// stopping at it costs a round: an end descends one threshold per round, so a
// function that inlines render three times ran out of rounds before `top`
// reached 0 (llvm-render-2026-11-07), as codecs had (llvm64-2026-11-06).
//
//	T(L) = B ∪ N(C_L) ∪ N(E_L) ∪ G_L,   N(x) = {x − 1, x, x + 1}
//
// B is 0, the word's ends and U's top; C_L the integer constants L uses; E_L
// the finite ends, at entry, of the facts of the values L uses and does not
// define (its initial values among them); G_L L's guards' constants scaled by
// L's constant multipliers, once. Any threshold set is sound, the result being
// a post-fixpoint; this one only decides where the widening stops. A
// realization's statements (FromTerm) count as the function's do not.
func (a *intervals) loopThresholds(s *Stmt) []ep {
	if PlantLoopThresholdFault {
		return a.thresh
	}
	if a.consts == nil {
		a.consts = map[V]int64{}
		a.f.Walk(func(r *Region) {
			for i := range r.Stmts {
				t := &r.Stmts[i]
				if t.Op == OConst && t.Lit.Kind == core.KInt && !t.FromTerm {
					a.consts[t.Res[0]] = t.Lit.Int
				}
			}
		})
	}
	if a.loopT == nil {
		a.loopT = map[*Stmt][]ep{}
	}
	near := func(set map[ep]bool, k ep) {
		set[k] = true
		if d, ok := k.sub(ei(1)); ok {
			set[d] = true
		}
		if u, ok := k.add(ei(1)); ok {
			set[u] = true
		}
	}
	lr := a.loopReads[s]
	if lr == nil {
		lr = a.outerReads(s)
		if a.loopReads == nil {
			a.loopReads = map[*Stmt]*loopReads{}
		}
		a.loopReads[s] = lr
	}
	used, lemmaEnds, readsLen, readsEl := lr.used, lr.ends, lr.len, lr.el
	base, ok := a.loopT[s]
	if !ok {
		set := map[ep]bool{ei(a.tg.Word.Lo): true, ei(a.tg.Word.Hi): true, {}: true}
		if a.tg.Word.Unsigned {
			set[u64Max] = true
		}
		for _, e := range lemmaEnds {
			set[e] = true
		}
		guards, muls := map[int64]bool{}, map[int64]bool{}
		var scan func(r *Region)
		scan = func(r *Region) {
			for i := range r.Stmts {
				t := &r.Stmts[i]
				if t.FromTerm {
					continue
				}
				for _, x := range t.Args {
					c, isC := a.consts[x]
					if !isC {
						continue
					}
					near(set, ei(c))
					if t.Op.IsCmp() {
						guards[c] = true
					}
					if t.Op == OMul && (c >= 2 || c <= -2) {
						muls[c] = true
					}
				}
				for _, sb := range t.Sub {
					scan(sb)
				}
			}
			if r.T == TBranch {
				scan(r.Then)
				scan(r.Else)
			}
		}
		scan(s.Sub[0])
		for _, x := range s.Args {
			if c, isC := a.consts[x]; isC {
				near(set, ei(c))
			}
		}
		if len(muls) <= 16 {
			for g := range guards {
				for m := range muls {
					if p, ok := ei(g).mul(ei(m)); ok {
						set[p] = true
					}
				}
			}
		}
		base = make([]ep, 0, len(set))
		for k := range set {
			base = append(base, k)
		}
		a.loopT[s] = base
	}
	set := map[ep]bool{}
	for _, k := range base {
		set[k] = true
	}
	for _, v := range used {
		if int(v) >= len(a.fs) {
			continue
		}
		if _, isC := a.consts[v]; isC {
			continue
		}
		// A TABLE'S FACT IS A PRODUCT, its value's interval, its length's and
		// its elements', and the loop reads a component by an operation:
		// `i < len(x)` compares with the length's, `x[i]` yields the
		// elements'. So the finite ends of each component the loop reads are
		// ends of a fact read from outside (E_L), and of one it does not read
		// none, each threshold costing a round where an end stops; the length's
		// alone missing, a merge's i, passed through by the arm that advances
		// j, widened past len(x) to the word's end (preorder-2026-11-26)
		fa := a.fs[v]
		comps := []iv{fa.v}
		if fa.hasLn && readsLen[v] && !PlantTableEndsUnread {
			comps = append(comps, fa.ln)
		}
		if fa.hasEl && readsEl[v] && !PlantTableEndsUnread {
			comps = append(comps, fa.el)
		}
		for _, x := range comps {
			if x.bot {
				continue
			}
			if !x.nlo {
				near(set, x.lo)
			}
			if !x.phi {
				near(set, x.hi)
			}
		}
	}
	out := make([]ep, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].lt(out[j]) })
	return out
}

// PlantTableEndsUnread takes a table's value interval alone into a loop's
// thresholds, as before: the merge's index i + j is then past the word
// (TestALoopsThresholdsReadATablesLength).
var PlantTableEndsUnread bool

// PlantComponentEnsuresIgnored reads no ensure of a product's components, as
// before: ReadAt's count is then its declared set's on JavaScript, and cmp's
// offset plus it leaves the word (TestCmpComparesOnEveryHost).
var PlantComponentEnsuresIgnored bool

// componentEnsures meets each result component's fact with what p's ensure
// states of it: lengths first, `len(result#k) = len(a)` for an argument a,
// then each `result#j ≤ E`, `<`, `=` or `≥` over the arguments' values and
// the components' and arguments' lengths.
//
// A CONJUNCT UNDER A PREMISE, φ ⇒ ψ, states ψ where the arguments' facts prove φ:
// DecodeRune's 1 <= size of a table that is not empty, which of a segment is hi − lo > 0,
// the guard's own difference (relSub).
func (a *intervals) componentEnsures(p emit.Prim, vs []V, args []fact, res []V, inPlace []emit.InPlace) {
	fs := a.fs
	// p's result k is argument a's storage where inPlace says (k, a), and
	// otherwise the call's next result
	type slot struct {
		arg int
		v   V
	}
	slots := make([]slot, len(p.Results))
	if len(slots) == 0 {
		slots = make([]slot, len(res))
	}
	next := 0
	for k := range slots {
		slots[k] = slot{arg: -1, v: -1}
		for _, ip := range inPlace {
			if ip.Result == k {
				slots[k].arg = ip.Arg
			}
		}
		if slots[k].arg < 0 && next < len(res) {
			slots[k].v = res[next]
			next++
		}
	}
	var conj []*core.Term
	var flat func(t *core.Term)
	flat = func(t *core.Term) {
		if t.Kind == core.KApp && t.Op().Kind == core.KName && t.Op().Name == "if" && len(t.Args()) == 3 &&
			t.Args()[2].Kind == core.KBool && !t.Args()[2].IsTrue() {
			flat(t.Args()[0])
			flat(t.Args()[1])
			return
		}
		conj = append(conj, t)
	}
	flat(p.Ensures)
	component := func(t *core.Term) (int, bool) {
		if t.Kind == core.KName && t.Name == core.ResultName && len(slots) == 1 {
			return 0, true // one result is the product of one
		}
		if t.Kind != core.KName || !strings.HasPrefix(t.Name, core.ResultName+"#") {
			return 0, false
		}
		j, err := strconv.Atoi(strings.TrimPrefix(t.Name, core.ResultName+"#"))
		return j, err == nil && j >= 0 && j < len(slots)
	}
	// a component's fact, read or written: a result's, or an argument's in place
	get := func(j int) (fact, bool) {
		switch {
		case slots[j].arg >= 0 && slots[j].arg < len(args):
			return args[slots[j].arg], true
		case slots[j].v >= 0:
			return fs[slots[j].v], true
		}
		return fact{}, false
	}
	put := func(j int, f fact) {
		if slots[j].v >= 0 {
			fs[slots[j].v] = f
		}
	}
	argAt := func(t *core.Term) (int, bool) {
		if t.Kind != core.KName {
			return 0, false
		}
		for i, n := range p.Names {
			if n == t.Name && i < len(args) {
				return i, true
			}
		}
		return 0, false
	}
	lenOf := func(t *core.Term) (*core.Term, bool) {
		if t.Kind == core.KApp && t.Op().Kind == core.KName && t.Op().Name == "len" && len(t.Args()) == 1 {
			return t.Args()[0], true
		}
		return nil, false
	}
	// the lengths: a component as long as an argument
	for _, c := range conj {
		if c.Kind != core.KApp || c.Op().Kind != core.KName || emit.CmpOp(c.Op().Name) != "eq" || len(c.Args()) != 2 {
			continue
		}
		l, r := c.Args()[0], c.Args()[1]
		lx, ok1 := lenOf(l)
		rx, ok2 := lenOf(r)
		if !ok1 || !ok2 {
			continue
		}
		if _, ok := component(rx); ok {
			lx, rx = rx, lx
		}
		j, ok := component(lx)
		i, ok3 := argAt(rx)
		if f, ok4 := get(j); ok && ok3 && ok4 && args[i].hasLn && slots[j].v >= 0 {
			if f.hasLn {
				f.ln = meetIV(f.ln, args[i].ln)
			} else {
				f.ln, f.hasLn = args[i].ln, true
			}
			put(j, f)
		}
	}
	// a term's interval: an argument's value, an argument's or a component's
	// length, a constant
	var eval func(t *core.Term) iv
	eval = func(t *core.Term) iv {
		if x, ok := lenOf(t); ok {
			if j, ok := component(x); ok {
				if f, ok := get(j); ok && f.hasLn {
					return f.ln
				}
			}
			if i, ok := argAt(x); ok && args[i].hasLn {
				return args[i].ln
			}
			return ivTop
		}
		if i, ok := argAt(t); ok {
			return args[i].v
		}
		if t.Kind == core.KInt {
			return exactIV(t.Int)
		}
		// AN AFFINE TERM is its interval image, + and − being ℤ's: Read's
		// count n ≤ len(p′) − lo bounds n by the buffer's length less the
		// offset's least value, which wc's tail arm needs (templates-2026-11-26)
		if t.Kind == core.KApp && t.Op().Kind == core.KName && len(t.Args()) == 2 && !PlantEnsureAffineUnread {
			switch emit.ArithOp(t.Op().Name, 2) {
			case "add":
				return addIV(eval(t.Args()[0]), eval(t.Args()[1]))
			case "sub":
				d := subIV(eval(t.Args()[0]), eval(t.Args()[1]))
				i, ok1 := argAt(t.Args()[0])
				j, ok2 := argAt(t.Args()[1])
				if ok1 && ok2 && i < len(vs) && j < len(vs) && !PlantEnsureDifferenceUnread {
					d = a.relSub(vs[i], vs[j], d)
				}
				return d
			}
		}
		return ivTop
	}
	holds := func(c *core.Term) bool {
		if c.Kind != core.KApp || c.Op().Kind != core.KName || len(c.Args()) != 2 {
			return false
		}
		l, r := eval(c.Args()[0]), eval(c.Args()[1])
		d := subIV(l, r)
		switch emit.CmpOp(c.Op().Name) {
		case "gt":
			return !d.bot && !d.nlo && d.lo.sign() > 0
		case "ge":
			return !d.bot && !d.nlo && d.lo.sign() >= 0
		case "lt":
			return !d.bot && !d.phi && d.hi.sign() < 0
		case "le":
			return !d.bot && !d.phi && d.hi.sign() <= 0
		}
		return false
	}
	for n := 0; n < len(conj); n++ {
		if c := conj[n]; c.Kind == core.KApp && c.Op().Kind == core.KName && c.Op().Name == core.ImpliesName && len(c.Args()) == 2 &&
			!PlantEnsurePremiseUnread && holds(c.Args()[0]) {
			flat(c.Args()[1])
		}
	}
	for _, c := range conj {
		if c.Kind != core.KApp || c.Op().Kind != core.KName || len(c.Args()) != 2 {
			continue
		}
		rel := emit.CmpOp(c.Op().Name)
		l, r := c.Args()[0], c.Args()[1]
		// A COMPONENT'S LENGTH IS BOUNDED AS ITS VALUE IS: `len(c) ⋈ E` is of the set Array(V) what `c ⋈ E` is of ℤ. Only a length
		// equal to an argument's was read, so a digest's `len(r) == 32` bounded nothing, and a size made of it, len(r) + 32, was refused
		// as past the word (golibmlkem-2026-12-12). PlantResultsLengthNoFact.
		ofLen := false
		side := func(t *core.Term) (int, bool) {
			ofLen = false
			if x, is := lenOf(t); is && !PlantResultsLengthNoFact {
				ofLen = true
				return component(x)
			}
			return component(t)
		}
		j, ok := side(l)
		if !ok {
			if j, ok = side(r); !ok {
				continue
			}
			l, r, rel = r, l, flip(rel)
		}
		e := eval(r)
		var b iv
		switch rel {
		case "eq":
			b = e
		case "le":
			b = iv{hi: e.hi, nlo: true, phi: e.phi}.norm()
		case "lt":
			b = narrowIV(ivTop, "lt", e)
		case "ge":
			b = iv{lo: e.lo, nlo: e.nlo, phi: true}.norm()
		case "gt":
			b = narrowIV(ivTop, "gt", e)
		default:
			continue
		}
		if f, ok := get(j); ok && slots[j].v >= 0 {
			switch {
			case !ofLen:
				f.v = meetIV(f.v, b)
			case b.nlo && b.phi: // nothing is known of E
			case f.hasLn:
				f.ln = meetIV(f.ln, b)
			default:
				f.ln, f.hasLn = meetIV(b, rangeIV(0, a.maxLen)), true
			}
			put(j, f)
		}
	}
}

// PlantResultsLengthNoFact reads no bound on a result's length but an argument's length, as before
// (TestAResultsLengthBoundsItsSize).
var PlantResultsLengthNoFact bool

// PlantCellTop reads what a host wrote in a cell of an `Int` as ⊤: a sum of it with a word
// is then refused as an operand of no range (TestATableEntersABoxByItsHostType).
var PlantCellTop bool

// PlantEnsurePremiseUnread reads nothing of an ensure under a premise, and
// PlantEnsureDifferenceUnread a premise's difference by its ends alone: a loop that moves
// by what it decoded is then not proven to stop (TestAClaimUnderAPremiseHoldsWhereItDoes).
var PlantEnsurePremiseUnread, PlantEnsureDifferenceUnread bool

// PlantAscriptionNoThreshold leaves an ascription's ends out of its loop's thresholds, as before: a variable that is a remainder in one
// arm and itself in the other is proven before `mod` is defined and not after (TestARemainderPassedThroughIsBounded).
var PlantAscriptionNoThreshold bool

// PlantLemmaNoThreshold leaves a lemma's bound out of its loop's thresholds,
// as before: x^41's square-and-multiply widens r to ∞, and an export's claim
// above the word on it is refused (TestAPowersClaimAboveTheWordIsDecided).
var PlantLemmaNoThreshold bool

// PlantEnsureAffineUnread reads a component ensure's affine term as ⊤ (and the evaluator, eval/logic.go's withoutAffine,
// assumes none of a host's ensure's conjuncts over one), as
// before: Read's count n ≤ len(p′) − lo bounds nothing, and wc's window end on
// Go is held in the unsigned word (TestAnEnsuresAffineTermBoundsItsResult).
var PlantEnsureAffineUnread bool

// PlantParamlessLoopHalts records no back edge of a loop with no variables, as before: its continue read as a dead arm and
// the loop as halting (TestADivergentLoopIsNotProven).
var PlantParamlessLoopHalts bool

// PlantQuotientPreimageNarrow takes the preimage of y / c ∈ [l, h] (or y >> k, c = 2^k) as [l·c, h·c], losing the c − 1 values whose
// quotient is h: a table of pairs' flat length assumed one shorter than its `where` allows (ir/interval.go, narrowAssumed;
// cmd/gen's TestAQuotientsBoundIsItsOperands).
var PlantQuotientPreimageNarrow bool

// PlantConstantTextsBytesAny knows nothing of the bytes of a text written out (TestAConstantTextsBytesAreKnown).
var PlantConstantTextsBytesAny bool
