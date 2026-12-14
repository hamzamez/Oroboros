package ir

import (
	"fmt"

	"oroboros/emit"
)

// A FIT IS OWED WHERE A VALUE IS READ (ADR 0239 item 3, carried-research §2.2; ring-2026-12-14). On a target whose word wraps at its own width, +, − and · are the ring ℤ/2⁶⁴'s, and r : ℤ → ℤ/2⁶⁴ is a homomorphism: whatever a
// term's intermediates are, its last operation's word is its value's residue. A residue has one element in the word, so where the value itself is proven to lie in the word, the word is the value. Fusion reads a term
// through `mod 2ⁿ` by the same homomorphism (ADR 0082), and asks nothing in between; here the reader is a proof. `x * y - x * y + 1` is 1, in one word, its products anywhere.
//
// SelectRing is the greatest fixed point of: an operation of the ring whose fact is in no word is taken where each of its operands is a word's or taken, and each of its uses is an operation of the ring, a name or a join that is taken, or an operation of the ring whose
// own value is proven in a word. Read by anything else, a quotient, a comparison, an index, a call, a join, it is not its residue that is asked for, and the double word or an integer of any size holds it as before.

// PlantRingUnread computes no term in the ring but under a `mod` (TestAFitIsOwedWhereAValueIsRead), and PlantRingReadByAny takes an operation whatever reads it.
// PlantRingForgets leaves behind what was known of the operations around them.
// PlantRingOperandUnasked asks nothing of the other operand of what reads a term.
var PlantRingUnread, PlantRingReadByAny, PlantRingForgets, PlantRingOperandUnasked, PlantRingNoJoins bool

// SelectRing marks f's operations computed in the ring, f decided, and says how many.
func SelectRing(tg *emit.Target, f *Func) int {
	if PlantRingUnread || tg.WrapWidth != 64 || tg.Word.Lo != -1<<63 || len(f.facts) != f.NV() {
		return 0
	}
	s64 := func(v V) bool { return f.facts[v].v.within(ei(tg.Word.Lo), ei(tg.Word.Hi)) }
	word := func(v V) bool {
		return s64(v) || tg.Word.Unsigned && f.facts[v].v.within(ep{}, u64Max)
	}
	ring := func(s *Stmt) bool {
		return (s.Op == OAdd || s.Op == OSub || s.Op == OMul || s.Op == ONeg) && s.Name == "" && s.Via == "" && len(s.Res) == 1 && s.Mode != MWrap && s.Mode != MWrapPair && s.Mode != MDouble
	}
	// what each value in no word is made by: an operation; a name (an ascription, which is the identity); or a join, an `if`'s result or a loop's variable or result, whose inputs each choose one of. r commutes with a choice, r(if c then a
	// else b) = if c then r(a) else r(b), so a join of residues is its value's (ADR 0153, for the double word). PlantRingNoJoins
	in, name := map[V]*Stmt{}, map[V]V{}
	join := map[V][]V{}
	type reader struct {
		s    *Stmt // an operation or a name
		join V     // or the join it flows into, −1
	}
	readers := map[V][]reader{}
	other := func(v V) { readers[v] = append(readers[v], reader{nil, -1}) }
	past := func(v V) bool {
		x := f.facts[v].v
		if !isZ(f.Types[v]) || word(v) || x.bot {
			return false
		}
		_, known := pointOf(x) // a term whose value is known is a constant, 2⁶⁴ as the sum it is written by among them, and no arithmetic
		return !known
	}
	cand := map[V]bool{}
	flow := func(args, into []V) {
		for k, a := range args {
			if k >= len(into) || PlantRingNoJoins {
				other(a)
				continue
			}
			readers[a] = append(readers[a], reader{nil, into[k]})
			join[into[k]] = append(join[into[k]], a)
			cand[into[k]] = past(into[k])
		}
	}
	for _, args := range ownExits(f.Body, TYield) {
		for _, a := range args {
			other(a)
		}
	}
	f.Walk(func(r *Region) {
		for _, p := range r.Pis {
			other(p.Of)
			if p.Other >= 0 {
				other(p.Other)
			}
		}
		if r.T == TBranch {
			other(r.Cond)
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			switch {
			case s.Op == OLoop && len(s.Sub) == 1:
				body := s.Sub[0]
				flow(s.Args, body.Params)
				for _, args := range ownExits(body, TContinue) {
					flow(args, body.Params)
				}
				for _, args := range ownExits(body, TBreak) {
					flow(args, s.Res)
				}
				continue
			case s.Op == OIf && len(s.Sub) == 2:
				other(s.Args[0])
				for _, sub := range s.Sub {
					for _, args := range ownExits(sub, TYield) {
						flow(args, s.Res)
					}
				}
				continue
			default:
				for _, sub := range s.Sub {
					for _, args := range append(ownExits(sub, TYield), append(ownExits(sub, TBreak), ownExits(sub, TContinue)...)...) {
						for _, a := range args {
							other(a)
						}
					}
				}
			}
			for _, a := range s.Args {
				readers[a] = append(readers[a], reader{s, -1})
			}
			switch {
			case len(s.Res) != 1 || !past(s.Res[0]):
			case ring(s):
				in[s.Res[0]], cand[s.Res[0]] = s, true
			case s.Op == OThe && len(s.Args) == 1 && s.Name == "" && !PlantRingNoJoins:
				name[s.Res[0]], cand[s.Res[0]] = s.Args[0], true
			}
		}
	})
	for v, is := range cand {
		if !is {
			delete(cand, v)
		}
	}
	// residues says every operand of s is its residue: a word's, or what is taken. Asked of what reads a term as of what is in it: p − q·2⁶⁴ is a word, and p, held in two, is no residue (u128-fact, -checked on windows). PlantRingOperandUnasked
	residues := func(s *Stmt) bool {
		for _, a := range s.Args {
			if !cand[a] && !word(a) {
				return false
			}
		}
		return true
	}
	takes := func(u reader) bool {
		switch {
		case PlantRingReadByAny:
			return true
		case u.join >= 0:
			return cand[u.join]
		case u.s == nil:
			return false
		case ring(u.s):
			return cand[u.s.Res[0]] || word(u.s.Res[0]) && (residues(u.s) || PlantRingOperandUnasked)
		}
		return len(u.s.Res) == 1 && cand[u.s.Res[0]] && name[u.s.Res[0]] == u.s.Args[0]
	}
	for dropped := true; dropped; {
		dropped = false
		for v := range cand {
			ok := len(readers[v]) > 0
			if s := in[v]; s != nil {
				ok = ok && residues(s)
			} else if of, is := name[v]; is {
				ok = ok && cand[of]
			} else {
				for _, a := range join[v] { // a word joined with residues is the signed word's, as they are
					ok = ok && (cand[a] || s64(a))
				}
			}
			for _, u := range readers[v] {
				ok = ok && takes(u)
			}
			if !ok {
				delete(cand, v)
				dropped = true
			}
		}
	}
	for v := range in {
		if !cand[v] {
			delete(in, v)
		}
	}
	if len(in) == 0 {
		return 0
	}
	is := names{}
	f.Walk(func(r *Region) {
		var out []Stmt
		for i := range r.Stmts {
			s := r.Stmts[i]
			reads := false
			for _, a := range s.Args {
				reads = reads || cand[a]
			}
			switch {
			case len(s.Res) == 1 && s.Op == OThe && cand[s.Res[0]]: // what it claims is proven, and is of the value and not of its residue: its name is the value's
				is[s.Res[0]] = s.Args[0]
			case len(s.Res) == 1 && in[s.Res[0]] != nil:
				s.Mode, s.Held, s.Lemma = MWrap, false, false
				if s.Type != "" {
					s.Type = ""
				}
				out = append(out, s)
			case reads && ring(&s): // the value itself, by its residue
				v, x := s.Res[0], f.facts[s.Res[0]].v
				t := V(len(f.Types))
				f.Types = append(f.Types, "int")
				w := s
				w.Mode, w.Held, w.Lemma, w.Type, w.Res = MWrap, false, false, "", []V{t}
				out = append(out, w)
				if !s64(v) { // the unsigned word's element of the residue
					u := V(len(f.Types))
					f.Types = append(f.Types, "u64")
					out = append(out, Stmt{Op: OCall, Name: "u64-of", Args: []V{t}, Res: []V{u}, Src: s.Src, Of: s.Of})
					t = u
				}
				out = append(out, Stmt{Op: OThe, Type: fmt.Sprintf("int %d %d", x.lo.big(), x.hi.big()), Args: []V{t}, Res: []V{v}, Src: s.Src, Of: s.Of, Mode: MExact, Realized: true})
			default:
				// WHAT IS KNOWN IS CARRIED: a fact had by unfolding a term through what is now its residue is had no more, so each operation keeps its own
				if len(s.Res) == 1 && countedOp(&s) && !s.Lemma && s.Type == "" && word(s.Res[0]) && !PlantRingForgets {
					if x := f.facts[s.Res[0]].v; !x.bot && x.finite() {
						s.Lemma, s.Type = true, rangeText(x)
					}
				}
				out = append(out, s)
			}
		}
		r.Stmts = out
	})
	f.rename(is)
	f.facts = nil
	return len(in)
}
