package ir

import (
	"fmt"
	"math/big"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A NUMBER IS HELD BY WHAT ITS READERS ASK (ADR 0257, demand-research).
//
// d(x) is how many low bits of x its readers need. For k bits of its result an operation needs ω(k) of each operand, its modulus of continuity on the 2-adic integers: k for + − · and the bit
// operations (Klimov and Shamir's T-functions), k − c for << c, k + c for >> c, min(k, m) for mod 2ᵐ. A name, an arm's value and a loop's variable need what is needed where they go. Every other
// reader reads the whole of x, which of a value proven in a word is 64 bits and in two 128. d is the least solution, the rules being monotone.
//
// THEOREM. Where every x is held mod 2^d(x) or finer, and read whole by the one element of its fact with its residue, no reader can tell: by induction on a run's steps, each held value is
// congruent to its own mod 2^d(x). It is an invariant of runs, so a loop needs no more (TestNoReaderCanTell runs it).
//
// What is past every word and is asked no more than one is then its residue, read signed: computed in the word's ring, whatever made it and however many read it. `s = s * a + c` in a loop, read
// mod 2³² at its end, was an integer of any size.
//
// OF WHAT IS PAST TWO WORDS AND ASKED TWO, its residue mod 2¹²⁸ is written, as a programmer writes it: `s * a + c` of a generator of 128 bits, `(s * a + c) mod 2^128`, which the double word's ring computes by its
// digits (ringdouble.go). What two words hold whole is not asked here: whether a target has each operation there is the double word's own question (double.go).
//
// JAVASCRIPT'S NUMBER IS NO RING, its sums round, and it has two others: its operators' 32 bits, and the unsigned word's pair of digits. There each is written as the residue it is, `mod 2^32` or `mod 2^64`,
// the same way, and a value of its word, ±(2⁵³ − 1), is whole.
//
// A VALUE IS WHOLE, AND ITS FACTS TRUE, OR IT IS A RESIDUE, AND NOTHING IS SAID OF IT. So a value proven in a word is always asked all of it, and one that names a part of a residue, by a guard or an
// ascription, is made whole where it is named.

// PlantRingUnread holds no value as its residue (TestAFitIsOwedWhereAValueIsRead), and PlantRingReadByAny takes an operation whatever reads it.
// PlantRingForgets leaves behind what was known of the operations around them.
// PlantRingNoJoins has a loop's variable and an arm's value need the whole of what flows in.
// PlantDemandShiftFree has x >> c need of x no more bits than are needed of it (TestNoReaderCanTell).
// PlantCutBeforeTheShift cuts a value held whole to a word before it is shifted down (TestNoReaderCanTell).
var PlantCutBeforeTheShift bool

var PlantRingUnread, PlantRingReadByAny, PlantRingForgets, PlantRingNoJoins, PlantDemandShiftFree bool

// allBits is what a reader asks that asks for the whole of a value no two words hold.
const allBits = 1 << 10

// demand is a function's d.
type demand struct {
	tg   *emit.Target
	f    *Func
	fs   []fact
	need []int
	def  []*Stmt
	rose bool
}

// demandOf solves d on f's facts.
func demandOf(tg *emit.Target, f *Func) *demand {
	d := &demand{tg: tg, f: f, fs: f.facts, need: make([]int, f.NV()), def: make([]*Stmt, f.NV())}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				d.def[v] = &r.Stmts[i]
			}
		}
	})
	for d.rose = true; d.rose; {
		d.rose = false
		for _, args := range ownExits(f.Body, TYield) {
			d.whole(args)
		}
		f.Walk(d.region)
	}
	return d
}

// integer says d is said of v.
func (d *demand) integer(v V) bool {
	return v >= 0 && int(v) < len(d.fs) && (isZ(d.f.Types[v]) || d.tg.ValueType(d.f.Types[v]) == core.U64Type)
}

// width is the bits the whole of v is: a word's, two words', or all of them.
func (d *demand) width(v V) int {
	x := d.fs[v].v
	switch {
	case x.bot, d.word(v), d.tg.Word.Pair && x.within(ep{}, u64Max):
		return 64
	case inDouble(x) && d.tg.DoubleWidth == 128:
		return 128
	}
	return allBits
}

func (d *demand) signed(v V) bool { return d.fs[v].v.within(ei(d.tg.Word.Lo), ei(d.tg.Word.Hi)) }

func (d *demand) word(v V) bool {
	return d.signed(v) || d.tg.Word.Unsigned && d.fs[v].v.within(ep{}, u64Max)
}

// point is v's one value, where its fact is one.
func (d *demand) point(v V) (*big.Int, bool) {
	if !d.integer(v) {
		return nil, false
	}
	return pointOf(d.fs[v].v)
}

// power is n where v is 2ⁿ, or 2ⁿ − 1 where less is 1.
func (d *demand) power(v V, less int64) (int, bool) {
	c, ok := d.point(v)
	if !ok {
		return 0, false
	}
	c = new(big.Int).Add(c, big.NewInt(less))
	if c.Sign() <= 0 || c.TrailingZeroBits() != uint(c.BitLen()-1) {
		return 0, false
	}
	return c.BitLen() - 1, true
}

func (d *demand) natural(v V) bool { x := d.fs[v].v; return !x.bot && !x.nlo && x.lo.sign() >= 0 }

// counts are the least and the most a shift by v shifts, and false where it may be the host's own business.
func (d *demand) counts(v V) (int, int, bool) {
	x := d.fs[v].v
	if x.bot || !x.within(ep{}, ei(allBits)) {
		return 0, 0, false
	}
	return int(x.lo.big().Int64()), int(x.hi.big().Int64()), true
}

// ask has v's reader need k low bits of it: no more than there are, and of what a word holds all or none.
func (d *demand) ask(v V, k int) {
	if !d.integer(v) || k <= 0 {
		return
	}
	w := d.width(v)
	if k = min(k, w); w == 64 && !d.tg.Word.Pair || d.word(v) || d.fs[v].v.bot {
		k = 64
	}
	if k > 128 || k > 64 && d.tg.Word.Pair {
		k = allBits
	}
	if k > d.need[v] {
		d.need[v], d.rose = k, true
	}
}

func (d *demand) whole(vs []V) {
	for _, v := range vs {
		d.ask(v, allBits)
	}
}

// flow has each of args needed as what it flows into is.
func (d *demand) flow(args, into []V) {
	for j, a := range args {
		if j >= len(into) || PlantRingNoJoins {
			d.ask(a, allBits)
			continue
		}
		d.ask(a, d.need[into[j]])
	}
}

// past says s's value is proven narrower than what it reads of a: made of a residue, it is to be read whole, as one word's is here and two words' by the double word's ring (RingDouble), which takes
// its operands itself.
func (d *demand) past(s *Stmt, a V) bool {
	if d.tg.Word.Pair { // its word is no ring to read a value back from, and a whole pair is read of whole ones
		return d.integer(a) && d.width(s.Res[0]) == 64 && !d.word(a) && (d.word(s.Res[0]) || d.width(a) == allBits)
	}
	return d.integer(a) && d.width(s.Res[0]) == 128 && d.width(a) == allBits
}

// lowBits says s is an operation whose low bits are its operands' low bits' alone.
func lowBits(s *Stmt) bool {
	switch s.Op {
	case OAdd, OSub, OMul, ONeg, OAnd, OOr, OXor, ONot:
		return s.Name == "" && s.Via == "" && len(s.Res) == 1 && s.Mode != MWrap && s.Mode != MWrapPair && s.Mode != MDouble
	}
	return false
}

// wrapped says s is one computed modulo the word already (Fuse), whose operands are asked a word whatever reads it.
func wrapped(s *Stmt) bool {
	t := *s
	t.Mode = MNone
	return s.Mode == MWrap && (lowBits(&t) || s.Op == OShl && s.Name == "")
}

// region is each rule, the statements read last to first.
func (d *demand) region(r *Region) {
	for i := len(r.Stmts) - 1; i >= 0; i-- {
		s := &r.Stmts[i]
		k := 0
		if len(s.Res) == 1 && d.integer(s.Res[0]) {
			k = d.need[s.Res[0]]
		}
		switch {
		case s.Op == OConst:
		case s.Op == OLoop && len(s.Sub) == 1:
			body := s.Sub[0]
			d.flow(s.Args, body.Params)
			for _, args := range ownExits(body, TContinue) {
				d.flow(args, body.Params)
			}
			for _, args := range ownExits(body, TBreak) {
				d.flow(args, s.Res)
			}
		case s.Op == OIf && len(s.Sub) == 2:
			for _, sub := range s.Sub {
				for _, args := range ownExits(sub, TYield) {
					d.flow(args, s.Res)
				}
			}
		case s.Op == OCall && s.Name == "u64-of":
			d.ask(s.Args[0], 64)
		case wrapped(s):
			d.ask(s.Args[0], 64)
			if len(s.Args) > 1 {
				d.ask(s.Args[1], map[bool]int{true: allBits, false: 64}[s.Op == OShl])
			}
		case s.Op == OThe && len(s.Args) == 1 && s.Name == "":
			if len(s.Res) == 1 && k > 0 && d.past(s, s.Args[0]) {
				k = allBits
			}
			d.ask(s.Args[0], k)
		case lowBits(s) && s.Op == OAnd:
			for j, a := range s.Args {
				n := k
				// of x & m, m a natural of a word or a constant, the bits m may have: its zeros are kept, being whole. Of two values neither of which is, each would count on the other's
				if o := s.Args[1-j]; d.integer(o) && d.natural(o) {
					if m, ok := d.point(o); ok {
						n = min(n, m.BitLen())
					} else if x := d.fs[o].v; d.word(o) {
						n = min(n, x.hi.big().BitLen())
					}
				}
				if (k > 64 || d.tg.Word.Pair) && k > 0 && d.past(s, a) && !(d.tg.Word.Pair && n < k) {
					n = allBits
				}
				d.ask(a, n)
			}
		case lowBits(s):
			for _, a := range s.Args {
				if (k > 64 || k > 0 && d.tg.Word.Pair) && d.past(s, a) {
					d.ask(a, allBits)
					continue
				}
				d.ask(a, k)
			}
		case k == 0 && (s.Op == OShl || s.Op == OShr) && s.Name == "":
			d.ask(s.Args[1], allBits)
		case s.Op == OShl && s.Name == "":
			if lo, hi, ok := d.counts(s.Args[1]); ok && hi < 64 {
				d.ask(s.Args[0], k-lo)
			} else {
				d.ask(s.Args[0], allBits)
			}
			d.ask(s.Args[1], allBits)
		case s.Op == OShr && s.Name == "":
			if _, hi, ok := d.counts(s.Args[1]); ok && PlantDemandShiftFree {
				d.ask(s.Args[0], k)
			} else if ok {
				d.ask(s.Args[0], k+hi)
			} else {
				d.ask(s.Args[0], allBits)
			}
			d.ask(s.Args[1], allBits)
		case s.Op == ODiv && s.Name == "" && d.natural(s.Args[0]) && k > 0:
			if m, ok := d.power(s.Args[1], 0); ok {
				d.ask(s.Args[0], k+m)
			} else {
				d.whole(s.Args)
			}
		case (s.Op == OMod || s.Op == ORem && d.natural(s.Args[0])) && s.Name == "":
			if m, ok := d.power(s.Args[1], 0); ok {
				d.ask(s.Args[0], min(k, m))
			} else {
				d.whole(s.Args)
			}
		default:
			d.whole(s.Args)
			for _, sub := range s.Sub {
				for _, t := range []Term{TYield, TBreak, TContinue} {
					for _, args := range ownExits(sub, t) {
						d.whole(args)
					}
				}
			}
		}
	}
	for _, p := range r.Pis {
		if d.integer(p.V) && d.width(p.V) < d.width(p.Of) { // the guard names a part of it
			d.ask(p.Of, allBits)
			continue
		}
		d.ask(p.Of, d.need[p.V])
	}
}

// residue says v is held as its residue: past every word, asked no more than one, and made by what the word's ring can make.
func (d *demand) residue(v V) bool {
	if !d.integer(v) || d.word(v) || d.fs[v].v.bot || d.need[v] > 64 && !PlantRingReadByAny {
		return false
	}
	if _, known := d.point(v); known { // a constant, 2⁶⁴ as the sum it is written by among them
		return false
	}
	s := d.def[v]
	if s == nil {
		return true // a join's or a name's
	}
	switch {
	case lowBits(s), s.Op == OThe && s.Name == "", s.Op == OLoop, s.Op == OIf:
		return true
	case s.Op == OShl && s.Name == "":
		_, hi, ok := d.counts(s.Args[1])
		return ok && hi < 64
	// WHAT A SHIFT BRINGS DOWN FROM PAST THE WORD is of a whole value, and so is the shift: cut to a word before it, those bits were gone, and cut after, its readers cut it anyway
	case s.Op == OShr && s.Name == "":
		_, hi, ok := d.counts(s.Args[1])
		return ok && hi < 64 && (d.need[s.Args[0]] <= 64 || PlantCutBeforeTheShift)
	case s.Op == ODiv && s.Name == "":
		m, ok := d.power(s.Args[1], 0)
		return ok && m < 64 && d.natural(s.Args[0]) && (d.need[s.Args[0]] <= 64 || PlantCutBeforeTheShift)
	case (s.Op == OMod || s.Op == ORem && d.natural(s.Args[0])) && s.Name == "":
		_, ok := d.power(s.Args[1], 0)
		return ok
	}
	return false
}

// cut is n where v is written as its residue mod 2ⁿ, 0 where it is not: past what the target holds whole, asked no more bits than a ring of the target's has that is no word here, and made by that ring or by what is neither. Two words', 128,
// where the word is a ring and more than it is asked; on JavaScript 32 and the pair's 64.
func (d *demand) cut(v V) int {
	if !d.integer(v) || d.word(v) || d.fs[v].v.bot || d.need[v] == 0 || d.need[v] > 128 { // and what nothing reads is left as it is
		return 0
	}
	if _, known := d.point(v); known {
		return 0
	}
	n := 0
	switch pair := d.tg.Word.Pair; {
	case pair && d.need[v] <= 32 && !PlantCutsOfTheWordOnly:
		n = 32
	case !pair && d.tg.DoubleWidth == 128 && d.need[v] > 64 && d.width(v) == allBits && !PlantTwoWordsUnwritten:
		n = 128
	}
	if n == 0 || !d.cuts(v, n) {
		return 0
	}
	return n
}

// cuts says what makes v is had mod 2ⁿ of its operands' residues.
func (d *demand) cuts(v V, n int) bool {
	s := d.def[v]
	if s == nil {
		return true
	}
	switch s.Op {
	case OAdd, OSub, OMul, ONeg:
		return lowBits(s)
	case OAnd, OOr, OXor, ONot:
		return lowBits(s) && n < 128 // written for no two words
	case OThe:
		return s.Name == ""
	case OLoop, OIf:
		return true
	case OShl:
		_, ok := d.point(s.Args[1])
		return ok && s.Name == "" // a product by 2ᶜ
	}
	return false
}

// PlantCutsOfTheWordOnly writes no residue on JavaScript (TestABrowsersWordIsAskedToo).
var PlantCutsOfTheWordOnly bool

// PlantPastReadAsAWord reads what is past every word as a word, by a fact that bounds nothing (TestNoReaderCanTell).
var PlantPastReadAsAWord bool

// PlantTwoWordsUnwritten holds nothing as its residue mod 2¹²⁸ (TestTwoWordsAreAskedOfAGenerator).
var PlantTwoWordsUnwritten bool

// demandSeen, when a test sets it, is given a function as it was, what is asked of its values, and as it is held (demand_test.go).
var demandSeen func(before *Func, d *demand, after *Func)

// HoldResidues holds f's values that no word holds and of which a word is asked as their residues, f decided, and says how many.
func HoldResidues(tg *emit.Target, f *Func) int {
	ring := tg.WrapWidth == 64 && tg.Word.Lo == -1<<63
	if PlantRingUnread || !ring && !tg.Word.Pair || len(f.facts) != f.NV() {
		return 0
	}
	d := demandOf(tg, f)
	w := &residues{d: d, is: make([]bool, f.NV()), both: make([]int, f.NV()), name: names{}}
	n := 0
	params := map[V]bool{}
	for _, p := range f.Params {
		params[p] = true
	}
	for v := range w.is {
		if params[V(v)] {
			continue
		}
		if w.is[v] = ring && d.residue(V(v)); !w.is[v] {
			w.both[v] = d.cut(V(v))
		}
		if w.is[v] || w.both[v] > 0 {
			n++
		}
	}
	if n == 0 {
		return 0
	}
	w.inner = w.inside()
	if demandSeen != nil {
		before := f.Copy()
		defer func() { demandSeen(before, d, f) }()
	}
	for v, is := range w.is {
		if is = is || w.both[v] > 0; is && f.Types[v] != core.BigType {
			f.Types[v] = "int" // its set was the value's
		}
	}
	w.region(f.Body, nil)
	f.rename(w.name)
	f.facts = nil
	return n
}

// residues is the rewrite.
type residues struct {
	d     *demand
	is    []bool // a word's
	both  []int  // n where it is written as its residue mod 2ⁿ (cut)
	inner map[V]bool
	name  names // a residue's other names, read as it is
	out   []Stmt
	loops [][]V
}

func (w *residues) held(v V) bool { return int(v) < len(w.is) && v >= 0 && w.is[v] }

func (w *residues) pair(v V) bool { return int(v) < len(w.both) && v >= 0 && w.both[v] > 0 }

// inside are the ring's operations held as residues mod 2¹²⁸ that are read once, by another or by a `mod 2ⁿ`: what reads them takes the residue, so none is written of them.
func (w *residues) inside() map[V]bool {
	reads, by := map[V]int{}, map[V]*Stmt{}
	w.d.f.Walk(func(r *Region) {
		for _, a := range r.Args {
			reads[a] += 2
		}
		if r.T == TBranch {
			reads[r.Cond] += 2
		}
		for _, p := range r.Pis {
			reads[p.Of] += 2
		}
		for i := range r.Stmts {
			for _, a := range r.Stmts[i].Args {
				reads[a]++
				by[a] = &r.Stmts[i]
			}
		}
	})
	out := map[V]bool{}
	for v := range w.both {
		v := V(v)
		s, u := w.d.def[v], by[v]
		if w.both[v] == 0 || s == nil || !lowBits(s) || reads[v] != 1 || u == nil || len(u.Res) != 1 {
			continue
		}
		if u.Op == OMod && u.Name == "" {
			m, ok := w.d.power(u.Args[1], 0)
			out[v] = ok && m <= w.both[v]
		} else {
			out[v] = lowBits(u) && w.pair(u.Res[0]) && w.both[u.Res[0]] <= w.both[v]
		}
	}
	return out
}

// natural is a's residue mod 2ⁿ, a natural.
func (w *residues) natural(a V, n int) V {
	if int(a) >= len(w.d.fs) || !w.d.integer(a) || w.pair(a) && w.both[a] <= n {
		return a
	}
	if w.pair(a) { // held to more bits than are asked here
		return w.mod(a, n)
	}
	// a whole natural of n bits is its own, and one of JavaScript's word is a number past them all the same, whose low bits are read of it
	if top, _ := fromBig(new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(n)), big.NewInt(1))); w.d.natural(a) && (w.d.fs[a].v.within(ep{}, top) || w.d.tg.Word.Pair && w.d.word(a)) {
		return a
	}
	return w.mod(a, n)
}

func (w *residues) mod(a V, n int) V {
	if w.d.tg.Word.Pair { // a sum's, which fusion computes in digits whatever a is: the residue of a number itself has no operation there
		s := w.fresh("int")
		w.out = append(w.out, Stmt{Op: OAdd, Args: []V{a, w.constant(0)}, Res: []V{s}})
		a = s
	}
	t := w.fresh("int")
	w.out = append(w.out, Stmt{Op: OMod, Args: []V{a, w.power2(uint(n))}, Res: []V{t}})
	return t
}

func (w *residues) fresh(ty string) V {
	f := w.d.f
	f.Types = append(f.Types, ty)
	return V(len(f.Types) - 1)
}

func (w *residues) constant(c int64) V {
	v := w.fresh("int")
	w.out = append(w.out, Stmt{Op: OConst, Lit: core.Int(c), Res: []V{v}})
	return v
}

// low is a's residue as a value of the signed word. An operand of the ring may be the unsigned word's as it is.
func (w *residues) low(a V, operand bool) V {
	if int(a) >= len(w.d.fs) || w.held(a) || !w.d.integer(a) || w.d.signed(a) {
		return a
	}
	if c, ok := w.d.point(a); ok {
		return w.constant(signedResidue(c))
	}
	if !w.d.word(a) { // held whole, for another reader or by what made it
		return w.cut(a)
	}
	if operand {
		return a
	}
	return w.read(a)
}

// cut is the residue of a value held whole, past the word.
func (w *residues) cut(a V) V {
	t := w.fresh("int")
	w.out = append(w.out, Stmt{Op: OMod, Args: []V{a, w.power2(64)}, Res: []V{t}})
	return w.read(t)
}

// read is the unsigned word's a read signed.
func (w *residues) read(a V) V {
	t := w.fresh("int")
	w.out = append(w.out, Stmt{Op: OAdd, Mode: MWrap, Args: []V{a, w.constant(0)}, Res: []V{t}})
	return t
}

// power2 is 2ⁿ, as the core holds a number past int64: by its digits in base 10¹⁵.
func (w *residues) power2(n uint) V {
	e15 := big.NewInt(1_000_000_000_000_000)
	var spine func(c *big.Int) V
	spine = func(c *big.Int) V {
		if c.IsInt64() {
			return w.constant(c.Int64())
		}
		hi, lo := new(big.Int).QuoRem(c, e15, new(big.Int))
		a, b := spine(hi), w.constant(e15.Int64())
		p, s := w.fresh("int"), w.fresh("int")
		w.out = append(w.out, Stmt{Op: OMul, Mode: MExact, Args: []V{a, b}, Res: []V{p}})
		l := w.constant(lo.Int64())
		w.out = append(w.out, Stmt{Op: OAdd, Mode: MExact, Args: []V{p, l}, Res: []V{s}})
		return s
	}
	return spine(new(big.Int).Lsh(big.NewInt(1), n))
}

func signedResidue(c *big.Int) int64 {
	return int64(new(big.Int).And(c, new(big.Int).SetUint64(1<<64-1)).Uint64()) // math/big's & is 2-adic
}

// whole makes v of its residue t: its fact's one element.
func (w *residues) whole(v, t V, s *Stmt) {
	x := w.d.fs[v].v
	if !w.d.signed(v) { // the unsigned word's
		u := w.fresh("u64")
		w.out = append(w.out, Stmt{Op: OCall, Name: "u64-of", Args: []V{t}, Res: []V{u}, Src: s.Src, Of: s.Of})
		t = u
	}
	w.out = append(w.out, Stmt{Op: OThe, Type: fmt.Sprintf("int %d %d", x.lo.big(), x.hi.big()), Args: []V{t}, Res: []V{v}, Src: s.Src, Of: s.Of, Mode: MExact, Realized: true})
}

// region rewrites one, into being what its yield or its loop's break flows into.
func (w *residues) region(r *Region, into []V) {
	outer := w.out
	w.out = nil
	for i := range r.Stmts {
		w.stmt(r.Stmts[i])
	}
	exit := func(into []V) {
		for j, a := range r.Args {
			if j < len(into) && w.held(into[j]) {
				r.Args[j] = w.low(a, false)
			} else if j < len(into) && w.pair(into[j]) {
				r.Args[j] = w.natural(a, w.both[into[j]])
			} else if w.held(a) && j < len(into) && w.d.word(into[j]) && !w.d.signed(into[j]) {
				u := w.fresh("u64")
				w.out = append(w.out, Stmt{Op: OCall, Name: "u64-of", Args: []V{a}, Res: []V{u}})
				r.Args[j] = u
			}
		}
	}
	switch {
	case r.T == TYield || r.T == TBreak:
		exit(into)
	case r.T == TContinue && len(w.loops) > 0:
		exit(w.loops[len(w.loops)-1])
	}
	r.Stmts = w.out
	w.out = outer
	if r.T == TBranch {
		w.region(r.Then, into)
		w.region(r.Else, into)
	}
}

func (w *residues) stmt(s Stmt) {
	one := len(s.Res) == 1
	reads := false
	for _, a := range s.Args {
		reads = reads || w.held(a) || w.pair(a) && !w.d.tg.Word.Pair // there it is a natural, and what reads it asks no more
	}
	held := one && w.held(s.Res[0])
	keep := func() { w.out = append(w.out, s) }
	switch {
	case s.Op == OLoop && len(s.Sub) == 1:
		body := s.Sub[0]
		s.Args = append([]V(nil), s.Args...)
		for j, a := range s.Args {
			if j < len(body.Params) && w.held(body.Params[j]) {
				s.Args[j] = w.low(a, false)
			} else if j < len(body.Params) && w.pair(body.Params[j]) {
				s.Args[j] = w.natural(a, w.both[body.Params[j]])
			}
		}
		w.loops = append(w.loops, body.Params)
		w.region(body, s.Res)
		w.loops = w.loops[:len(w.loops)-1]
		keep()
	case len(s.Sub) > 0:
		for _, sub := range s.Sub {
			if s.Op == OIf {
				w.region(sub, s.Res)
			} else {
				w.region(sub, nil)
			}
		}
		keep()
	case one && w.pair(s.Res[0]) && s.Op == OThe:
		w.name[s.Res[0]] = w.natural(s.Args[0], w.both[s.Res[0]])
	case one && w.pair(s.Res[0]):
		v := s.Res[0]
		s.Args = append([]V(nil), s.Args...)
		if s.Op == OShl { // a product by 2ᶜ
			c, _ := w.d.point(s.Args[1])
			s.Op, s.Args[1] = OMul, w.power2(uint(c.Int64()))
		}
		for j, a := range s.Args {
			if int(a) < len(w.d.fs) && w.d.integer(a) && !w.pair(a) && (w.d.width(a) == allBits || w.d.tg.Word.Pair && !w.d.word(a)) {
				s.Args[j] = w.natural(a, w.both[v]) // held whole, for another reader or by what made it
			}
		}
		s.Held, s.Lemma, s.Type = false, false, ""
		if w.inner[v] {
			keep()
			return
		}
		s.Res = []V{w.fresh("int")}
		keep()
		w.out = append(w.out, Stmt{Op: OMod, Args: []V{s.Res[0], w.power2(uint(w.both[v]))}, Res: []V{v}, Src: s.Src, Of: s.Of})
	case !held && !reads:
		// WHAT IS KNOWN IS CARRIED: a fact had by unfolding a term through what is now its residue is had no more, so each operation keeps its own
		if one && countedOp(&s) && !s.Lemma && s.Type == "" && w.d.integer(s.Res[0]) && w.d.word(s.Res[0]) && !PlantRingForgets {
			if x := w.d.fs[s.Res[0]].v; !x.bot && x.finite() {
				s.Lemma, s.Type = true, rangeText(x)
			}
		}
		keep()
	case s.Op == OThe && s.Name == "" && held: // what it claims is proven, and is of the value and not of its residue
		w.name[s.Res[0]] = w.low(s.Args[0], false)
	case s.Op == OThe && s.Name == "":
		w.whole(s.Res[0], w.low(s.Args[0], false), &s)
	case s.Op == OCall: // u64-of, the one call that asks for a residue
		s.Args = []V{w.low(s.Args[0], true)}
		keep()
	case w.pair(s.Args[0]) && (s.Op == OShr || s.Op == ODiv || s.Op == OMod || s.Op == ORem): // its residue is a natural, and each of these is one's
		keep()
	case wrapped(&s):
		s.Args = append([]V(nil), s.Args...)
		for j := range s.Args {
			if s.Op != OShl || j == 0 {
				s.Args[j] = w.low(s.Args[j], true)
			}
		}
		keep()
	case (lowBits(&s) || s.Op == OShl) && !held && !w.d.word(s.Res[0]) && !PlantPastReadAsAWord:
		// of two words' residues by an operation that is written for no two words (a bit operation): its low bits are right, and it is no word's
		keep()
	case lowBits(&s), s.Op == OShl:
		m, other := -1, V(-1)
		if s.Op == OAnd && !held {
			for j := range s.Args {
				if n, ok := w.d.power(s.Args[j], 1); ok {
					m, other = n, s.Args[1-j]
				}
			}
		}
		v := s.Res[0]
		switch {
		case m == 64:
			w.out = append(w.out, Stmt{Op: OCall, Name: "u64-of", Args: []V{w.low(other, true)}, Res: []V{v}, Src: s.Src, Of: s.Of})
			return
		case m >= 0 && m < 64: // a mask of a residue is the value's
			s.Args = append([]V(nil), s.Args...)
			for j := range s.Args {
				s.Args[j] = w.low(s.Args[j], false)
			}
			keep()
			return
		}
		s.Args = append([]V(nil), s.Args...)
		for j := range s.Args {
			if s.Op != OShl || j == 0 {
				s.Args[j] = w.low(s.Args[j], true)
			}
		}
		s.Mode, s.Held, s.Lemma, s.Type = MWrap, false, false, ""
		if held {
			keep()
			return
		}
		s.Res = []V{w.fresh("int")} // the value itself, by its residue
		keep()
		w.whole(v, s.Res[0], &s)
	case s.Op == OShr, s.Op == ODiv:
		if s.Op == ODiv { // of a natural: its residue may be read negative, and a shift is the floor of either
			m, _ := w.d.power(s.Args[1], 0)
			s.Op, s.Args = OShr, []V{s.Args[0], w.constant(int64(m))}
		}
		s.Args, s.Held, s.Lemma, s.Type = []V{w.low(s.Args[0], false), s.Args[1]}, false, false, ""
		keep()
	case s.Op == OMod, s.Op == ORem:
		m, _ := w.d.power(s.Args[1], 0)
		switch {
		case held: // m is past the word, and cuts nothing that is asked
			w.name[s.Res[0]] = w.low(s.Args[0], false)
		case m == 64:
			w.out = append(w.out, Stmt{Op: OCall, Name: "u64-of", Args: []V{w.low(s.Args[0], true)}, Res: []V{s.Res[0]}, Src: s.Src, Of: s.Of})
		default:
			s.Op, s.Args = OMod, []V{w.low(s.Args[0], false), s.Args[1]}
			keep()
		}
	default:
		keep()
	}
}
