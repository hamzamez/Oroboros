package ir

import (
	"math/big"

	"github.com/hamzamez/Oroboros/core"
	"github.com/hamzamez/Oroboros/emit"
)

// THE DOUBLE WORD'S RING (ADR 0239 item 3, carried-research §5 step 7; ringdouble-2026-12-14). What SelectRing says of one word holds of two: r : ℤ → ℤ/2¹²⁸ is a homomorphism of rings, so whatever a term of +, −, · comes to on the way, its last operation's residue is its value's. And a residue of 2¹²⁸ is two digits of the unsigned word, x ≡ h·2⁶⁴ + l,
// so the ring is computed in words, with one product of two words held in two:
//
//	a ± b = (aₕ ± bₕ + ⌊(aₗ ± bₗ) / 2⁶⁴⌋) · 2⁶⁴ + (aₗ ± bₗ) mod 2⁶⁴
//	a · b = (aₕ·bₗ + aₗ·bₕ + ⌊aₗ·bₗ / 2⁶⁴⌋) · 2⁶⁴ + aₗ·bₗ mod 2⁶⁴
//
// the high digits modulo 2⁶⁴, where they wrap. No operation is added for it: each of these the double word or fusion already has.
//
// It is read in two ways. Under `mod 2ⁿ`, 64 < n ≤ 128, which is the residue, its high digit masked. And by a proof: an operation whose value is proven in the double word has for it the one element of its residue there, its high digit read as a natural's or as a signed number's. Lehmer's generator, s := s·m mod 2¹²⁸, was refused on every target with the double word, its
// product being in no two words.

// PlantRingOfOneWordOnly computes no term in the double word's ring (TestTheDoubleWordsRing).
// PlantRingDoubleCarryLost forgets what the low digits carry.
// PlantRingDoubleNatural reads a value that may be negative as a natural.
var PlantRingOfOneWordOnly, PlantRingDoubleCarryLost, PlantRingDoubleNatural bool

// PlantRingDoubleUseUnrewritten keeps a value taken where a use reads it that the rewrite leaves as written (TestAKnownProductKeepsItsOperands).
var PlantRingDoubleUseUnrewritten bool

// RingDouble rewrites f's terms that are computed in the double word's ring, f decided, and says how many operations it took.
func RingDouble(tg *emit.Target, f *Func) int {
	if PlantRingOfOneWordOnly || tg.DoubleWidth != 128 || !tg.Word.Unsigned || tg.WrapWidth != 64 || len(f.facts) != f.NV() {
		return 0
	}
	fs := f.facts
	isInt := func(v V) bool { return isZ(f.Types[v]) && !fs[v].v.bot }
	held := func(v V) bool { return isInt(v) && inDouble(fs[v].v) }
	inWords := func(v V) bool {
		return fs[v].v.within(ei(tg.Word.Lo), ei(tg.Word.Hi)) || fs[v].v.within(ep{}, u64Max)
	}
	ring := func(s *Stmt) bool {
		return (s.Op == OAdd || s.Op == OSub || s.Op == OMul || s.Op == ONeg) && s.Name == "" && s.Via == "" && len(s.Res) == 1 &&
			(s.Mode == MNone || s.Mode == MExact) && isInt(s.Res[0])
	}
	def, uses := map[V]*Stmt{}, map[V][]*Stmt{} // a use that is no statement's is nil
	f.Walk(func(r *Region) {
		for _, a := range r.Args {
			uses[a] = append(uses[a], nil)
		}
		if r.T == TBranch {
			uses[r.Cond] = append(uses[r.Cond], nil)
		}
		for _, p := range r.Pis {
			uses[p.Of] = append(uses[p.Of], nil)
			if p.Other >= 0 {
				uses[p.Other] = append(uses[p.Other], nil)
			}
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, a := range s.Args {
				uses[a] = append(uses[a], s)
			}
			for _, v := range s.Res {
				def[v] = s
			}
		}
	})
	// modulus is n where s is a reading `x mod 2ⁿ` of two digits
	modulus := func(s *Stmt) int {
		if s.Op != OMod || s.Name != "" || len(s.Args) != 2 {
			return 0
		}
		m, ok := pointOf(fs[s.Args[1]].v)
		if !ok {
			return 0
		}
		b := m
		if n := b.BitLen() - 1; b.Sign() > 0 && n > 64 && n <= 128 && b.TrailingZeroBits() == uint(n) {
			return n
		}
		return 0
	}
	// shifted is k where s is a quotient of a natural of two words by 2ᵏ, past what a division by a word reads: ⌊x / 2ᵏ⌋, its digits' shift
	shifted := func(s *Stmt) int {
		if s.Op != ODiv || s.Name != "" || len(s.Args) != 2 || !held(s.Args[0]) || inWords(s.Args[0]) || fs[s.Args[0]].v.lo.lt(ep{}) {
			return 0
		}
		m, ok := pointOf(fs[s.Args[1]].v)
		if !ok || m.Sign() <= 0 || m.BitLen() <= 63 || m.BitLen() > 128 || m.TrailingZeroBits() != uint(m.BitLen()-1) {
			return 0
		}
		return m.BitLen() - 1
	}
	// taken are the operations whose residue alone is read: in no double word, every use a taken one's, a reading's, or an operation's whose value is in the double word. Dropped until none is
	taken := map[V]bool{}
	for v, s := range def {
		if _, known := pointOf(fs[v].v); ring(s) && !held(v) && !known {
			taken[v] = true
		}
	}
	reads := func(s *Stmt) bool { // s's value is had by its residue: every operand a digit pair
		if modulus(s) > 0 {
			return taken[s.Args[0]] || held(s.Args[0])
		}
		if !ring(s) || !held(s.Res[0]) && !taken[s.Res[0]] {
			return false
		}
		for _, a := range s.Args {
			if !taken[a] && !held(a) {
				return false
			}
		}
		return true
	}
	// A TAKEN VALUE'S STATEMENT GOES, so every use of it must be one the rewrite replaces (rewritten, below), not merely one that
	// could read digits: a use whose own value is proven in a word and is no residue reads its operands as it is written, and
	// kept so it named a value nothing defines. (a − a)·(s·i), a known 0, read s·i taken: W2 at the second of two copies whose
	// a was a constant (TestRandomResiduesAnswer's seed 545806102319; joinrow-2026-12-16). PlantRingDoubleUseUnrewritten.
	rewritten := func(u *Stmt) bool {
		return reads(u) && (modulus(u) > 0 || taken[u.Res[0]] || !inWords(u.Res[0]) || PlantRingDoubleUseUnrewritten)
	}
	for dropped := true; dropped; {
		dropped = false
		for v := range taken {
			ok := len(uses[v]) > 0 && reads(def[v])
			for _, u := range uses[v] {
				ok = ok && u != nil && rewritten(u)
			}
			if !ok {
				delete(taken, v)
				dropped = true
			}
		}
	}
	// a value in two words is computed there as it is where nothing it is made of is out of them
	rewrites := func(s *Stmt) bool {
		if !reads(s) {
			return false
		}
		if modulus(s) > 0 || taken[s.Res[0]] {
			return true
		}
		for _, a := range s.Args {
			if taken[a] {
				return !inWords(s.Res[0]) // one in a word is the word's ring's (HoldResidues), or the integers'
			}
		}
		return false
	}
	any := false
	for _, s := range def {
		any = any || rewrites(s) || shifted(s) > 0
	}
	if !any {
		return 0
	}
	n := 0
	var freed []V // what the rewritten read
	type pair struct{ h, l V }
	digits := map[V]pair{} // of the taken
	f.Walk(func(r *Region) {
		var out []Stmt
		for i := range r.Stmts {
			s := r.Stmts[i]
			k := shifted(&s)
			if k == 0 && !rewrites(&s) {
				out = append(out, s)
				continue
			}
			n++
			freed = append(freed, s.Args...)
			put := func(op Op, ty string, args ...V) V {
				v := V(len(f.Types))
				f.Types = append(f.Types, ty)
				out = append(out, Stmt{Op: op, Args: args, Res: []V{v}, Src: s.Src, Of: s.Of})
				return v
			}
			konst := func(c *big.Int) V {
				lit := func(c *big.Int) V {
					v := V(len(f.Types))
					f.Types = append(f.Types, "int")
					out = append(out, Stmt{Op: OConst, Lit: core.Int(c.Int64()), Res: []V{v}})
					return v
				}
				if c.IsInt64() {
					return lit(c)
				}
				// past the signed word, as the core holds one: a spine of words
				e15 := big.NewInt(1_000_000_000_000_000)
				q, r := new(big.Int).QuoRem(c, e15, new(big.Int))
				return put(OAdd, "int", put(OMul, "int", lit(q), lit(e15)), lit(r))
			}
			b64 := new(big.Int).Lsh(big.NewInt(1), 64)
			low := func(v V) V { return put(OMod, "int", v, konst(b64)) }
			high := func(v V) V { return put(OShr, "int", v, konst(big.NewInt(64))) }
			of := func(v V) pair {
				if p, ok := digits[v]; ok {
					return p
				}
				if c, ok := pointOf(fs[v].v); ok { // a number's digits are numbers
					h, l := new(big.Int).DivMod(c, b64, new(big.Int))
					return pair{konst(new(big.Int).Mod(h, b64)), konst(l)}
				}
				x := fs[v].v
				switch {
				case x.within(ep{}, u64Max):
					return pair{-1, v}
				case !x.lo.lt(ep{}):
					return pair{high(v), low(v)}
				}
				return pair{low(high(v)), low(v)}
			}
			// sum adds what there is of high digits, modulo 2⁶⁴
			sum := func(vs ...V) V {
				at := V(-1)
				for _, v := range vs {
					if v < 0 {
						continue
					}
					if at < 0 {
						at = v
					} else {
						at = put(OAdd, "int", at, v)
					}
				}
				if at < 0 {
					return konst(new(big.Int))
				}
				return low(at)
			}
			times := func(a, b V) V {
				if a < 0 || b < 0 {
					return -1
				}
				return put(OMul, "int", a, b)
			}
			if k > 0 {
				s.Op, s.Args = OShr, []V{s.Args[0], konst(big.NewInt(int64(k)))}
				out = append(out, s)
				continue
			}
			var p pair
			m := modulus(&s)
			switch {
			case m > 0:
				p = of(s.Args[0])
				if p.h >= 0 && m < 128 {
					p.h = put(OMod, "int", p.h, konst(new(big.Int).Lsh(big.NewInt(1), uint(m-64))))
				}
			case s.Op == OMul:
				a, b := of(s.Args[0]), of(s.Args[1])
				w := put(OMul, "int", a.l, b.l)
				c := high(w)
				if PlantRingDoubleCarryLost {
					c = -1
				}
				p = pair{sum(c, times(a.h, b.l), times(a.l, b.h)), low(w)}
			default:
				var a, b pair
				op := s.Op
				if op == ONeg {
					a, b, op = pair{-1, konst(new(big.Int))}, of(s.Args[0]), OSub
				} else {
					a, b = of(s.Args[0]), of(s.Args[1])
				}
				w := put(op, "int", a.l, b.l)
				c := high(w)
				if PlantRingDoubleCarryLost {
					c = -1
				}
				if op == OSub && b.h >= 0 {
					p = pair{low(put(OSub, "int", sum(a.h, c), b.h)), low(w)}
				} else if op == OSub {
					p = pair{sum(a.h, c), low(w)}
				} else {
					p = pair{sum(a.h, b.h, c), low(w)}
				}
			}
			v := s.Res[0]
			if taken[v] {
				digits[v] = p
				continue
			}
			x := fs[v].v
			at := func(op Op, args ...V) { // the value, by its proof the one its digits say
				out = append(out, Stmt{Op: op, Args: args, Res: []V{v}, Src: s.Src, Of: s.Of, Lemma: true, Type: rangeText(x)})
			}
			switch {
			case p.h < 0 || x.within(ep{}, u64Max): // one word's is its low digit
				at(OAdd, p.l, konst(new(big.Int)))
			case !x.lo.lt(ep{}) || PlantRingDoubleNatural:
				at(OOr, put(OShl, "int", p.h, konst(big.NewInt(64))), p.l)
			default: // the high digit read signed: h − 2⁶⁴ where it is 2⁶³ or more
				u := V(len(f.Types))
				f.Types = append(f.Types, "int")
				// ⌊x / 2⁶⁴⌋, whose ends are x's: at −2⁶³, which no x has, its digits' sum would be in no reading of two words
				lo, hi := new(big.Int).Rsh(x.lo.big(), 64).Int64(), new(big.Int).Rsh(x.hi.big(), 64).Int64()
				out = append(out, Stmt{Op: OCall, Name: "int-of-u64", Args: []V{p.h}, Res: []V{u}, Src: s.Src, Of: s.Of, Lemma: true, Type: rangeText(rangeIV(lo, hi))})
				at(OAdd, put(OShl, "int", u, konst(big.NewInt(64))), p.l)
			}
		}
		r.Stmts = out
	})
	f.dropUnread(freed)
	f.facts = nil
	return n
}

// dropUnread takes out what makes each of vs, if nothing reads it, and so on of what that read: constants and integers' operations, which do nothing else.
func (f *Func) dropUnread(vs []V) {
	uses, def := map[V]int{}, map[V]*Stmt{}
	f.Walk(func(r *Region) {
		for _, a := range r.Args {
			uses[a]++
		}
		if r.T == TBranch {
			uses[r.Cond]++
		}
		for _, p := range r.Pis {
			uses[p.Of]++
			uses[p.Other]++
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
	gone := map[V]bool{}
	for len(vs) > 0 {
		v := vs[len(vs)-1]
		vs = vs[:len(vs)-1]
		s := def[v]
		if s == nil || gone[v] || uses[v] > 0 || len(s.Res) != 1 || s.Name != "" || s.Op != OConst && !s.Op.IsArith() && !s.Op.IsBit() {
			continue
		}
		gone[v] = true
		for _, a := range s.Args {
			uses[a]--
			vs = append(vs, a)
		}
	}
	f.Walk(func(r *Region) {
		var out []Stmt
		for _, s := range r.Stmts {
			if len(s.Res) != 1 || !gone[s.Res[0]] {
				out = append(out, s)
			}
		}
		r.Stmts = out
	})
}
