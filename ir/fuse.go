package ir

import (
	"math/big"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// inTheWord says the integer c is an element of target tg's signed word.
func inTheWord(tg *emit.Target, c *big.Int) bool {
	return c.IsInt64() && c.Int64() >= tg.Word.Lo && c.Int64() <= tg.Word.Hi
}

// PlantShiftCountComputedOnly reads a shift's count as no constant only where a statement computes it, as before: a parameter's was never asked (TestARotationIsAWords).
var PlantShiftCountComputedOnly bool

// PlantShiftByAConstantOnly fuses no shift by a count that is proven below the width and is no constant (TestARotationIsAWords).
var PlantShiftByAConstantOnly bool

// PlantFusedKeepsItsLemma leaves on an operation computed modulo the word what was proven of it over ℤ (TestWhatIsAskedIsAnswered).
var PlantFusedKeepsItsLemma bool

// PlantMod64Kept leaves `mod 2^64` of what is no fused term a remainder, as before (TestAModOfTheUnsignedWordIsItsRemainder).
var PlantMod64Kept bool

// PlantMaskRerooted takes a mask a Fuse wrote of a `mod` as a root again (TestAMaskIsAResidue).
var PlantMaskRerooted bool

// PlantMaskNoRoot reads no mask by 2ⁿ − 1 as π_n, as before: `(x << s) & (2^64 − 1)` is held exactly (TestAMaskIsAResidue).
var PlantMaskNoRoot bool

// PlantMask64Rerooted leaves the mask a `mod 2^64` became on an unsigned word unmarked, a root again for a later Fuse
// (TestAMaskIsAResidue).
var PlantMask64Rerooted bool

// PlantWideLiteralKept leaves a fused term's literal outside the word as it is (TestAFusedLiteralIsItsResidue).
var PlantWideLiteralKept bool

// FUSION (ADR 0082 item 3, bits-research.md §1.5).
//
// π_n(x) = x mod 2ⁿ is at once a ring homomorphism ℤ → ℤ/2ⁿ and a Boolean
// homomorphism ℤ → 𝔽₂ⁿ, so for a term t built from +, −, ·, neg, &, |, ⊕, ~ and
// << by a constant,
//
//	π_n(t(x₁, …, x_k)) = π_n(t_W(x₁, …, x_k))   for any W ≥ n,
//
// where t_W computes each operation's W-bit residue (by induction on t, each
// step one of the two homomorphisms and π_n ∘ π_W = π_n). So the operations of
// such a term, each read only by the term, are computed in the target's
// wrapping operators (mode `wrap`, at its declared W), and their intermediates
// are exempt from the word: nothing observes them but the `mod`. Division,
// remainder, comparison, `>>`, `mod` and any call stop the term: none descends
// to ℤ/2ⁿ, and computing one wrapped is a wrong answer (TestFusionStopsAt…).
//
// The `mod 2ⁿ` itself becomes `& (2ⁿ − 1)`, the same function on every
// integer, while the mask fits the word (n ≤ 63); at n = 64, on a target that
// realizes the unsigned word, the residue map `u64-of`. Elsewhere it stays.
// Fuse reports how many operations it fused.
func Fuse(tg *emit.Target, f *Func) int {
	w := tg.WrapWidth
	if w == 0 {
		return 0
	}
	uses := map[V]int{}
	def := map[V]*Stmt{}
	f.Walk(func(r *Region) {
		for _, a := range r.Args {
			uses[a]++
		}
		if r.T == TBranch {
			uses[r.Cond]++
		}
		for _, pi := range r.Pis {
			uses[pi.Of]++
			uses[pi.Other]++
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, a := range s.Args {
				uses[a]++
			}
			for _, v := range s.Res {
				def[v] = s
			}
		}
	})
	// counts are the facts of the function, where a shift's count under a `mod` is no constant
	var counts []fact
	shifts, mods := false, false
	for _, d := range def {
		// NO CONSTANT, which a parameter is too (the book's finding 322): read as a statement's value alone, `(x << k) mod 2^64` of a parameter k ∈ 0..63 was held exactly where its count was proven
		// below the width. PlantShiftCountComputedOnly
		shifts = shifts || d.Op == OShl && d.Name == "" && len(d.Args) == 2 && (def[d.Args[1]] == nil && !PlantShiftCountComputedOnly || def[d.Args[1]] != nil && def[d.Args[1]].Op != OConst)
		mods = mods || d.Op == OMod && d.Name == "" || d.Op == OAnd && d.Name == "" && len(d.Args) == 2
	}
	if shifts && mods && !PlantShiftByAConstantOnly {
		counts = analyse(tg, f)
	}
	// constant is the value of a closed term of integer constants, which is how
	// the core holds a literal past int64 (`2^64` is 18446·10¹⁵ + 744…).
	var constant func(v V) (*big.Int, bool)
	constant = func(v V) (*big.Int, bool) {
		d := def[v]
		if d == nil {
			return nil, false
		}
		switch {
		case d.Op == OConst:
			return ConstValue(d.Lit)
		case (d.Op == OAdd || d.Op == OSub || d.Op == OMul || d.Op == OAnd || d.Op == OOr || d.Op == OXor ||
			d.Op == OShl) && len(d.Args) == 2 && d.Name == "":
			a, ok1 := constant(d.Args[0])
			b, ok2 := constant(d.Args[1])
			if !ok1 || !ok2 {
				return nil, false
			}
			switch d.Op {
			case OAdd:
				return new(big.Int).Add(a, b), true
			case OSub:
				return new(big.Int).Sub(a, b), true
			case OAnd:
				return new(big.Int).And(a, b), true // math/big's are 2-adic
			case OOr:
				return new(big.Int).Or(a, b), true
			case OXor:
				return new(big.Int).Xor(a, b), true
			case OShl:
				if !b.IsInt64() || b.Int64() < 0 || b.Int64() > 128 {
					return nil, false
				}
				return new(big.Int).Lsh(a, uint(b.Int64())), true
			}
			return new(big.Int).Mul(a, b), true
		case (d.Op == OMod || d.Op == ODiv || d.Op == ORem || d.Op == OShr) && len(d.Args) == 2 && d.Name == "":
			a, ok1 := constant(d.Args[0])
			b, ok2 := constant(d.Args[1])
			if !ok1 || !ok2 || b.Sign() == 0 || d.Op == OMod && b.Sign() < 0 {
				return nil, false
			}
			switch d.Op {
			case OMod:
				return new(big.Int).Mod(a, b), true // Euclidean, as `mod` is
			case ODiv:
				return new(big.Int).Quo(a, b), true // truncating, as `/` is
			case ORem:
				return new(big.Int).Rem(a, b), true
			}
			if !b.IsInt64() || b.Int64() < 0 || b.Int64() > 128 {
				return nil, false
			}
			return new(big.Int).Rsh(a, uint(b.Int64())), true // a floor, as `>>` is
		case (d.Op == ONot || d.Op == ONeg) && len(d.Args) == 1 && d.Name == "":
			a, ok := constant(d.Args[0])
			if !ok {
				return nil, false
			}
			if d.Op == ONot {
				return new(big.Int).Not(a), true
			}
			return new(big.Int).Neg(a), true
		}
		return nil, false
	}
	var dead []*Stmt
	var deadChain func(v V)
	deadChain = func(v V) {
		d := def[v]
		uses[v]--
		if d == nil || uses[v] > 0 {
			return
		}
		dead = append(dead, d)
		if d.Op != OConst {
			for _, a := range d.Args {
				deadChain(a)
			}
		}
	}
	// before holds the statements a rewrite inserts ahead of one, placed in one
	// rebuild per region at the end (an insertion moves a region's array).
	before := map[*Stmt][]Stmt{}
	// residue folds a closed constant subterm of a fused term to its residue at
	// the term's width: what the term reads of it (π_n ∘ π_W = π_n). Go refuses
	// a constant expression that overflows, so a wrapped operation of constants
	// is never printed. Signed at a wrap width, as the wrapping operators hold
	// their values; unsigned at the pair's 64 bits, a spine past int64.
	residue := func(d *Stmt, c *big.Int, width int64, signed bool) {
		m := new(big.Int).Lsh(big.NewInt(1), uint(width))
		r := new(big.Int).Mod(c, m)
		if signed && r.Cmp(new(big.Int).Rsh(m, 1)) >= 0 {
			r.Sub(r, m)
		}
		for _, a := range d.Args {
			deadChain(a) // the subterm's own operands, now unread
		}
		if r.IsInt64() {
			d.Op, d.Mode, d.Name, d.Args, d.Lit = OConst, MNone, "", nil, core.Int(r.Int64())
			return
		}
		e15 := big.NewInt(1_000_000_000_000_000)
		hi, lo := new(big.Int).QuoRem(r, e15, new(big.Int))
		k := func(c int64) V {
			v := V(len(f.Types))
			f.Types = append(f.Types, "int")
			before[d] = append(before[d], Stmt{Op: OConst, Lit: core.Int(c), Res: []V{v}})
			return v
		}
		prod := V(len(f.Types))
		f.Types = append(f.Types, "int")
		before[d] = append(before[d], Stmt{Op: OMul, Mode: MExact, Args: []V{k(hi.Int64()), k(e15.Int64())}, Res: []V{prod}})
		d.Op, d.Mode, d.Name, d.Args, d.Lit = OAdd, MExact, "", []V{prod, k(lo.Int64())}, nil
	}
	fused := 0
	// width and mode are the current `mod`'s: the target's W and mode wrap, or,
	// for 32 < n ≤ 64 on a target holding U as a pair, 64 and wrap64.
	width, mode := w, MWrap
	var mark func(v V) bool
	mark = func(v V) bool {
		d := def[v]
		if d == nil || uses[v] != 1 || d.Name != "" || d.Mode == MTrap || len(d.Res) != 1 {
			return false
		}
		if c, isConst := constant(v); isConst {
			// a literal of the word is its own residue's source; a closed term of literals, and A LITERAL THE WORD DOES NOT
			// HOLD, is folded to its residue, read by the term as it is. Staging folds exactly (ADR 0156), so a pair's digit
			// shifted up is such a literal, (2^32 − 1)·2^24 under `mod 2^32`: left so, JavaScript refused `(a | c) << 24` under
			// `mod 2^40`, an operand outside its word (randombits-2026-12-12)
			if d.Op != OConst || !inTheWord(tg, c) && !PlantWideLiteralKept {
				residue(d, c, width, mode == MWrap)
			}
			return false
		}
		switch d.Op {
		case OAdd, OSub, OMul, ONeg, OAnd, OOr, OXor, ONot:
		case OShl:
			// by a constant count below W: a wrapping shift by W or more is the
			// host's own business (JavaScript masks by 31, x86 by 63)
			k, ok := constant(d.Args[1])
			if !ok { // or one that is known to lie there: a rotation's, x << ((64 - r) mod 64)
				if c := d.Args[1]; int(c) >= len(counts) || counts[c].v.bot || !counts[c].v.within(ep{}, ei(width-1)) ||
					counts[v].v.within(ei(tg.Word.Lo), ei(tg.Word.Hi)) { // one that fits is exact, and more is known of it so
					return false
				}
			} else if k.Sign() < 0 || k.Cmp(big.NewInt(width)) >= 0 {
				return false
			}
		default:
			return false
		}
		d.Mode = mode
		// WHAT WAS PROVEN OF THE INTEGER IS NOT OF ITS RESIDUE: kept, a sum of b | 2^40 under `mod 2^32` was said to be at least 2^40 and in 32 bits, which nothing is, and the live value taken for dead
		// was a 0 (demand-2026-12-20). PlantFusedKeepsItsLemma.
		if !PlantFusedKeepsItsLemma {
			d.Lemma, d.Type, d.Held = false, "", false
		}
		fused++
		for j, a := range d.Args {
			if d.Op == OShl && j == 1 {
				continue
			}
			mark(a)
		}
		return true
	}
	type rewrite struct {
		s    *Stmt
		n    int64
		root bool
		kon  *big.Int // the residue, where the operand is a closed constant
	}
	var rws []rewrite
	// A MASK BY 2ⁿ − 1 IS π_n: x & (2ⁿ − 1) = x mod 2ⁿ on every integer (two's complement on ℤ, the 2-adic reading math/big has),
	// so it is a root as the `mod` is, its operand's term fused under it. At n ≤ 63 the statement is already the mask; at 64 it is
	// the residue map, as `mod 2^64` becomes; at the target's wrap width, and where the operand leaves the word. Not a root, `((x << s) & (2^64 − 1)) | (y >> (64 − s))` held x << s exactly, a
	// numeral of any size on windows, where `((x << s) | …) mod 2^64` was a word's shift (shifts-2026-12-17). PlantMaskNoRoot.
	var masks []*Stmt
	// leaves says v's fact lies outside the signed word, the facts computed once, where a mask asks
	var facts []fact
	leaves := func(v V) bool {
		if facts == nil {
			if counts != nil {
				facts = counts
			} else {
				facts = analyse(tg, f)
			}
		}
		return int(v) < len(facts) && !facts[v].v.bot && !facts[v].v.within(ei(tg.Word.Lo), ei(tg.Word.Hi))
	}
	maskOf := func(s *Stmt) (other, mask V, n int64, ok bool) {
		// A MASK THIS PASS WROTE OF A `mod` IS NO NEW ROOT: its term was fused when it was the `mod`. Taken again by a later Fuse
		// (after the double word's ring, decideFits), `((c * 1) mod 2^127) mod 2^31`'s mask wrapped an `or` of the double word's,
		// which Go's printer refuses as no kernel's (random seed 473822900142). PlantMaskRerooted.
		if s.Op != OAnd || len(s.Args) != 2 || s.Name != "" || len(s.Res) != 1 || PlantMaskNoRoot || f.fusedMasks[s.Res[0]] && !PlantMaskRerooted {
			return 0, 0, 0, false
		}
		for j := 0; j < 2; j++ {
			c, isC := constant(s.Args[j])
			if !isC || c.Sign() <= 0 {
				continue
			}
			if c1 := new(big.Int).Add(c, big.NewInt(1)); new(big.Int).And(c1, c).Sign() != 0 {
				continue // not 2ⁿ − 1
			}
			if _, both := constant(s.Args[1-j]); both {
				return 0, 0, 0, false
			}
			return s.Args[1-j], s.Args[j], int64(c.BitLen()), true
		}
		return 0, 0, 0, false
	}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if other, _, n, ok := maskOf(s); ok {
				// at the target's own width alone, and only where the operand leaves the word: a term the word holds gains nothing
				// by being wrapped, and marked it was printed apart and left the proof count (crc32's `(c ^ b) & 255`)
				if n > w || !leaves(other) {
					continue
				}
				width, mode = w, MWrap
				if mark(other) && n == 64 && tg.Word.Unsigned {
					masks = append(masks, s)
				}
				continue
			}
			if s.Op != OMod || len(s.Args) != 2 || s.Name != "" {
				continue
			}
			m, ok := constant(s.Args[1])
			if !ok || m.Sign() <= 0 || m.BitLen() < 2 || new(big.Int).And(m, new(big.Int).Sub(m, big.NewInt(1))).Sign() != 0 {
				continue // not a power of two above 1
			}
			n := int64(m.BitLen() - 1)
			// A CLOSED CONSTANT'S RESIDUE is known when compiling (inlining puts
			// one under a `mod`: `(C * (0 + 1)) mod 2^64`), at any n.
			if c, ok := constant(s.Args[0]); ok {
				rws = append(rws, rewrite{s: s, n: n, kon: new(big.Int).Mod(c, m)})
				continue
			}
			width, mode = w, MWrap
			if n > w {
				if !tg.Word.Pair || n > 64 {
					continue // wider than the host wraps: computed exactly
				}
				width, mode = 64, MWrapPair // the pair's 64 bits (ir/pairs.go)
			}
			rws = append(rws, rewrite{s: s, n: n, root: mark(s.Args[0])})
		}
	})
	if len(rws) == 0 && len(masks) == 0 {
		return fused
	}
	// THE MOD ITSELF, and the divisor's constant term when nothing else reads it.
	// Statements are changed in place, and the masks' constants inserted and
	// the dead divisors removed in one rebuild per region, after: an insertion
	// moves a region's array, and every pointer above is into it.
	changed := false
	for _, rw := range rws {
		s := rw.s
		if s.Op != OMod { // a closed one, folded to its residue as a part of the term that reads it
			continue
		}
		divisor, operand := s.Args[1], s.Args[0]
		switch {
		case rw.kon != nil:
			// the residue as a literal, or past int64 as the core holds one, a
			// spine hi·10¹⁵ + lo of words
			konst := func(c int64) V {
				v := V(len(f.Types))
				f.Types = append(f.Types, "int")
				before[s] = append(before[s], Stmt{Op: OConst, Lit: core.Int(c), Res: []V{v}})
				return v
			}
			if rw.kon.IsInt64() {
				s.Op, s.Mode, s.Name, s.Args, s.Lit = OConst, MNone, "", nil, core.Int(rw.kon.Int64())
			} else {
				e15 := big.NewInt(1_000_000_000_000_000)
				hi, lo := new(big.Int).QuoRem(rw.kon, e15, new(big.Int))
				prod := V(len(f.Types))
				f.Types = append(f.Types, "int")
				before[s] = append(before[s], Stmt{Op: OMul, Mode: s.Mode, Args: []V{konst(hi.Int64()), konst(e15.Int64())}, Res: []V{prod}})
				s.Op, s.Name, s.Args = OAdd, "", []V{prod, konst(lo.Int64())}
			}
			deadChain(operand) // the constant's own spine, now unread
		case rw.n <= 63:
			mask := V(len(f.Types))
			f.Types = append(f.Types, "int")
			lit := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(rw.n)), big.NewInt(1))
			before[s] = append(before[s], Stmt{Op: OConst, Lit: core.Int(lit.Int64()), Res: []V{mask}})
			s.Op, s.Name, s.Args = OAnd, "", []V{s.Args[0], mask}
		case rw.root && (tg.Word.Unsigned || tg.Word.Pair):
			s.Op, s.Mode, s.Name, s.Args = OCall, MNone, "u64-of", []V{s.Args[0]}
		case rw.n == 64 && tg.Word.Unsigned && !PlantMod64Kept:
			// THE SAME FUNCTION ONE BIT ON: 2⁶⁴ − 1 is a constant of U, U's own literal (ADR 0211), held as the core holds one past
			// int64, a spine. Left a `mod`, `(a * b / 3) mod 2^64` was refused with the advice to reduce it with `mod 2^64` (the
			// book's finding 34, specj-2026-12-12)
			e15 := big.NewInt(1_000_000_000_000_000)
			hi, lo := new(big.Int).QuoRem(new(big.Int).SetUint64(1<<64-1), e15, new(big.Int))
			konst := func(c int64) V {
				v := V(len(f.Types))
				f.Types = append(f.Types, "int")
				before[s] = append(before[s], Stmt{Op: OConst, Lit: core.Int(c), Res: []V{v}})
				return v
			}
			prod, mask := V(len(f.Types)), V(len(f.Types)+1)
			f.Types = append(f.Types, "int", "int")
			args := []V{konst(hi.Int64()), konst(e15.Int64())}
			before[s] = append(before[s], Stmt{Op: OMul, Mode: MExact, Args: args, Res: []V{prod}})
			l := konst(lo.Int64())
			before[s] = append(before[s], Stmt{Op: OAdd, Mode: MExact, Args: []V{prod, l}, Res: []V{mask}})
			s.Op, s.Name, s.Args = OAnd, "", []V{s.Args[0], mask}
		default:
			continue
		}
		// EVERY MASK THIS PASS WRITES OF A `mod` IS MARKED, here and once, whichever branch wrote it: no new root for a later Fuse.
		// Marked in the n <= 63 branch alone, the mask a `mod 2^64` becomes on an unsigned word was re-rooted over the double word's
		// shift and its `or` (random seed 806426924117). PlantMask64Rerooted leaves that one unmarked.
		if s.Op == OAnd && !(PlantMask64Rerooted && rw.n == 64) {
			if f.fusedMasks == nil {
				f.fusedMasks = map[V]bool{}
			}
			f.fusedMasks[s.Res[0]] = true
		}
		changed = true
		deadChain(divisor)
	}
	for _, s := range masks {
		other, mask, _, _ := maskOf(s)
		s.Op, s.Mode, s.Name, s.Args = OCall, MNone, "u64-of", []V{other}
		changed = true
		deadChain(mask)
	}
	if !changed && len(before) == 0 && len(dead) == 0 {
		return fused
	}
	gone := map[*Stmt]bool{}
	for _, d := range dead {
		gone[d] = true
	}
	f.Walk(func(r *Region) {
		out := make([]Stmt, 0, len(r.Stmts)+1)
		for i := range r.Stmts {
			s := &r.Stmts[i]
			out = append(out, before[s]...)
			if !gone[s] {
				out = append(out, *s)
			}
		}
		r.Stmts = out
	})
	Canonicalize(f)
	f.facts = nil
	return fused
}

// A SHIFT BY NOTHING IS ITS OPERAND, x · 2⁰ = ⌊x / 2⁰⌋ = x, and no operation of any representation: the double word's theory on Go has shifts of 1 to 127, and (a * b) >> 0 was refused in the compiler's words (ringdouble-2026-12-14). PlantShiftByNothingKept.
func shiftsByNothing(f *Func) {
	if PlantShiftByNothingKept {
		return
	}
	zero, is := map[V]bool{}, names{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OConst && s.Lit != nil && s.Lit.Kind == core.KInt && s.Lit.Int == 0 {
				zero[s.Res[0]] = true
			}
		}
	})
	f.Walk(func(r *Region) {
		out := r.Stmts[:0:0]
		for _, s := range r.Stmts {
			if (s.Op == OShl || s.Op == OShr) && s.Name == "" && len(s.Args) == 2 && len(s.Res) == 1 && zero[s.Args[1]] {
				is[s.Res[0]] = s.Args[0]
				continue
			}
			out = append(out, s)
		}
		r.Stmts = out
	})
	if len(is) > 0 {
		f.rename(is)
	}
}

// PlantShiftByNothingKept leaves x >> 0 a shift (TestTheDoubleWordsRing).
var PlantShiftByNothingKept bool
