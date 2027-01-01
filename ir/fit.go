package ir

import (
	"math/big"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A FIT IS A CLAIM (ADR 0239, carried-research §2.1). The decision places an operation in its word by its interval, and an interval knows no relation. The claims' prover does, and was never asked: `assert a - c + b <= 1000
// && a - c + b >= 0` was proven, and `a - c + b` on the next line refused. So an operation whose interval is in no word is asked of the prover as any claim is, `lo ≤ v ≤ hi` at its place, and what is proven is kept on the
// operation, its Lemma, where every decision after reads it as a fact of the value.
//
// Asked where an interval has failed, so nothing that was accepted pays.

// PlantFitUnasked asks the prover of no operation's fit (TestAFitIsAClaim).
var PlantFitUnasked bool

// PlantSizeUnasked asks nothing of what a table is allocated by, as before (TestASizeIsAClaim).
var PlantSizeUnasked bool

// PlantFitOfOneWord asks whether a value fits one word and never whether it fits two (TestTheDoubleWordsRing).
var PlantFitOfOneWord bool

// PlantQuestionBelieved has a question taken as known by what is asked after it, as a program's claims are, one of which unproven refuses the program: 10^30 was then in a word (TestAFitIsAClaim).
var PlantQuestionBelieved bool

// fitsAsked is how many operations of one function are asked at a time. A ROUND THAT PROVED ALL IT ASKED IS FOLLOWED BY ANOTHER, so an operation is left in no word where it, or one before it, is not proven, and never for the program's length: twelve operations of a body
// called twice were proven, and called three times twelve of the thirty-six were asked nothing and the program refused (sharedproof-2026-12-23). One that proves less is the last of the operations': what is left is an integer of any size, or refused, whatever the others are, and
// asking them all the same took 1.1 to 1.5 times as long with an empty store and gave `big/stein` a longer text. A SIZE IS ASKED WHATEVER THE OPERATIONS ARE, since a table has no other: two sums past every word, and nine tables behind them were allocated by what nobody had asked of (`text/expenses`, refused on Go;
// modular-2026-12-26). PlantOneRound, PlantUnprovenRoundIsTheLast.
const fitsAsked = 24

// PlantOneRound asks one round and no other (TestALongerProgramIsAskedAsAShorterOne), and PlantUnprovenRoundIsTheLast asks no size after one that left an operation unproven (TestASizeBehindASumIsAsked).
var PlantOneRound, PlantUnprovenRoundIsTheLast bool

// AskFits asks of each counted operation of f that its interval leaves in no word whether it is in one, and says how many are. f's claims are decided before.
func AskFits(tg *emit.Target, f *Func, sig *core.Sig) (proven int) { return askAll(tg, f, sig, false) }

// askAll is AskFits, or asks of what f's tables are allocated by and of nothing else.
func askAll(tg *emit.Target, f *Func, sig *core.Sig, onlySizes bool) (proven int) {
	var held map[V]bool // what two words hold, on the facts of the first round: it says how a value is asked, and no answer rests on it
	asked := map[tried]bool{}
	for {
		n, of := askFits(tg, f, sig, &held, onlySizes, asked)
		if proven += n; of < fitsAsked || PlantOneRound {
			return proven
		}
		if n < of {
			if PlantUnprovenRoundIsTheLast {
				return proven
			}
			onlySizes = true
		}
	}
}

// tried is a question that was asked: of a value, or of the quotient of the remainder it is.
type tried struct {
	v     V
	digit bool
}

// askFits is one round, of what was not tried before: how many it proved, of how many; of what a table is allocated by and nothing else, where only sizes are asked.
func askFits(tg *emit.Target, f *Func, sig *core.Sig, held *map[V]bool, onlySizes bool, was map[tried]bool) (n, asked int) {
	if PlantFitUnasked || len(f.facts) != f.NV() || f.nameless && !PlantNamesGoneBeforeFits {
		return 0, 0
	}
	s64 := iv{lo: ei(tg.Word.Lo), hi: ei(tg.Word.Hi)}
	in := func(v iv, w iv) bool { return v.within(w.lo, w.hi) }
	natural := iv{hi: u64Max}
	type ask struct {
		r  *Region
		i  int
		ws []iv
		cs []*Claim
		// digit says the question is of the quotient of a remainder
		digit bool
	}
	var asks []ask
	handed := handedAsInt(tg, f, sig)
	joined := joinedInNoWord(tg, f)
	sizes := map[V]bool{} // what a table is allocated by: wanted in [0, max-len], where any other is wanted in a word
	if !PlantSizeUnasked {
		f.Walk(func(r *Region) {
			for i := range r.Stmts {
				if s := &r.Stmts[i]; (s.Op == OTabulate || s.Op == ONew) && len(s.Args) > 0 {
					sizes[s.Args[0]] = true
				}
			}
		})
	}
	length := iv{hi: ei(tg.MaxLenOf())}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if !onlySizes && s.Op == ORem && len(s.Args) == 2 && len(asks) < fitsAsked && !s.Digit && !was[tried{s.Res[0], true}] && HasTwoByOne(tg) && digitAsked(tg, f, s) {
				// its quotient is a digit: 0 ≤ x < d·2⁶⁴ (a quotient's law)
				asks = append(asks, ask{r: r, i: i, digit: true, cs: []*Claim{{Of: "a fit", What: "a digit", Asked: true, P: All(Cmp("ge", &Expr{K: EArg}, Const(0)),
					Cmp("lt", &Expr{K: EArg}, Binary(EMul, &Expr{K: EArg, I: 1}, ConstBig(new(big.Int).Add(u64Max.big(), big.NewInt(1))))))}}})
			}
			size := len(s.Res) == 1 && sizes[s.Res[0]] && (s.Op == OSub || s.Op == OAdd || s.Op == OMul)
			if !countedOp(s) && s.Op != ORem && s.Op != OMod && !size || len(s.Res) != 1 || s.Lemma || len(asks) >= fitsAsked || was[tried{s.Res[0], false}] || !isZ(f.Types[s.Res[0]]) {
				continue
			}
			v := f.facts[s.Res[0]].v
			if size = size && !v.bot && !in(v, length); size {
				asks = append(asks, ask{r: r, i: i, ws: []iv{length}, cs: []*Claim{{Of: "a fit", What: "a size", Asked: true,
					P: All(Cmp("ge", &Expr{K: EArg}, Const(0)), Cmp("le", &Expr{K: EArg}, ConstBig(length.hi.big())))}}})
				continue
			}
			if !onlySizes && !v.bot && in(v, s64) && !in(v, natural) && joined[s.Res[0]] { // the choice's other arm is in the unsigned word: is this one?
				asks = append(asks, ask{r: r, i: i, ws: []iv{natural}, cs: []*Claim{{Of: "a fit", What: "a fit", Asked: true, Unsought: true,
					P: Cmp("ge", &Expr{K: EArg}, Const(0))}}})
				continue
			}
			if onlySizes || v.bot || in(v, s64) {
				continue
			}
			if tg.Word.Unsigned && in(v, natural) {
				if handed[s.Res[0]] || joined[s.Res[0]] { // in a word, and handed out as an integer of any size all the same: the signed one's?
					asks = append(asks, ask{r: r, i: i, ws: []iv{{hi: s64.hi}}, cs: []*Claim{{Of: "a fit", What: "a fit", Asked: true, Unsought: true,
						P: Cmp("le", &Expr{K: EArg}, ConstBig(s64.hi.big()))}}})
				}
				continue
			}
			// for both words, the signed one first: a natural of it is in the unsigned word too, and any use reads it
			a := ask{r: r, i: i, ws: []iv{s64}}
			if !v.nlo && v.lo.sign() >= 0 {
				a.ws[0].lo = ep{}
			}
			if tg.Word.Unsigned { // whatever the interval says of its sign: c − b + (b + c) is 2c
				a.ws = append(a.ws, natural)
			}
			if tg.DoubleWidth == 128 && !inDouble(v) && !PlantFitOfOneWord { // and the two words', a signed one's high digit times 2⁶⁴ too (RingDouble's)
				low, _ := fromBig(new(big.Int).Add(s128.neg().big(), u64Max.big()))
				a.ws = append(a.ws, iv{hi: u128}, iv{lo: low, hi: s128})
			}
			// WHAT TWO WORDS HOLD IS ASKED OF WHAT IS KNOWN, and no invariant is searched for it: the answer would save a word, and a loop's search is the most a question costs. Which
			// two words hold is the double word's selection, the greatest set of values whose every use reads them there; what it leaves is searched for, since without a proof it is an
			// integer of any size, or refused (fitcost-2026-12-15).
			if *held == nil && tg.DoubleWidth == 128 {
				*held = heldInTwoWords(tg, f)
			}
			unsought := (*held)[s.Res[0]]
			for _, w := range a.ws {
				a.cs = append(a.cs, &Claim{Of: "a fit", What: "a fit", Asked: true, Unsought: unsought, P: All(
					Cmp("ge", &Expr{K: EArg}, ConstBig(w.lo.big())), Cmp("le", &Expr{K: EArg}, ConstBig(w.hi.big())))})
			}
			asks = append(asks, a)
		}
	})
	if len(asks) == 0 {
		return 0, 0
	}
	// each a statement after its operation, and out again: the facts are the decision's, by the values, which a claim defines none of
	at := map[*Region]map[int][]*Claim{}
	of := map[*Claim][]V{}
	for _, a := range asks {
		was[tried{a.r.Stmts[a.i].Res[0], a.digit}] = true
		if at[a.r] == nil {
			at[a.r] = map[int][]*Claim{}
		}
		at[a.r][a.i] = append(at[a.r][a.i], a.cs...)
		for _, c := range a.cs {
			s := &a.r.Stmts[a.i]
			if of[c] = []V{s.Res[0]}; a.digit {
				of[c] = []V{s.Args[0], s.Args[1]}
			}
		}
	}
	stood := map[*Region][]Stmt{}
	for r, cs := range at {
		stood[r] = r.Stmts
		var out []Stmt
		for i, s := range r.Stmts {
			out = append(out, s)
			for _, c := range cs[i] {
				out = append(out, Stmt{Op: ORequire, Claim: c, Args: of[c], Src: s.Src})
			}
		}
		r.Stmts = out
	}
	left := fitsOpen(tg, f)
	for r, ss := range stood {
		r.Stmts = ss
	}
	if FitsAsked != nil {
		defer func() { FitsAsked(tg, f) }()
	}
	for _, a := range asks {
		for k, c := range a.cs {
			if !left[c] {
				s := &a.r.Stmts[a.i]
				n++
				if a.digit {
					s.Digit = true
					break
				}
				s.Lemma, s.Type = true, rangeText(meetIV(f.facts[s.Res[0]].v, a.ws[k]))
				break
			}
		}
	}
	return n, len(asks)
}

// handedAsInt are the values f answers at a result declared `Int`, where one of the unsigned word past the signed is an integer of any size
// (ADR 0147), made of the word's at the end, or with all it is computed from. So there, and nowhere else, it is asked whether a value whose
// interval is the unsigned word's is in the signed one: x / 2^62 of an x = (7 − c)·(1000 + b) written so that its interval is 2,000 wider than
// it, in the word unguarded and, under `if x > 1000`, in [0, 2^63 + 2000], which is a word's too and was asked nothing. The one test made x,
// its quotient and the result integers of any size (the law of a value read where a test has named it, seed 175042622890; lawint-2026-12-19).
// PlantHandedUnasked.
func handedAsInt(tg *emit.Target, f *Func, sig *core.Sig) map[V]bool {
	out := map[V]bool{}
	if sig == nil || PlantHandedUnasked {
		return out
	}
	from := map[V]V{}
	f.Walk(func(r *Region) {
		for _, pi := range r.Pis {
			from[pi.V] = pi.Of
		}
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OThe && len(s.Args) == 1 && len(s.Res) == 1 {
				from[s.Res[0]] = s.Args[0]
			}
		}
	})
	for _, args := range ownExits(f.Body, TYield) {
		for j, v := range args {
			if resultIsZ(sig, j) {
				for of, ok := from[v]; ok; of, ok = from[v] {
					v = of
				}
				out[v] = true
			}
		}
	}
	return out
}

// joinedInNoWord are what the arms of a choice answer, where each may be in a word and what the choice is of is in none: one arm's interval goes below 0 and the other's past the signed word. Neither was asked whether it is in the other's, and
// `x = if a < b { e } else { e }` of one natural e was held in two words, its quotient a shift of them, where e alone is one division (the law of a choice of one value twice, seed 1019939340691; the night check of 2026-12-30). An arm that is
// itself a choice is asked of its own arms. PlantJoinsArmsUnasked.
func joinedInNoWord(tg *emit.Target, f *Func) map[V]bool {
	out := map[V]bool{}
	if PlantJoinsArmsUnasked || !tg.Word.Unsigned {
		return out
	}
	arms, over := map[V][]V{}, []V{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OIf {
				continue
			}
			for _, sub := range s.Sub {
				for _, args := range ownExits(sub, TYield) {
					for j, v := range args {
						if j < len(s.Res) && isZ(f.Types[s.Res[j]]) {
							arms[s.Res[j]] = append(arms[s.Res[j]], v)
						}
					}
				}
			}
			for _, x := range s.Res {
				if v := f.facts[x].v; isZ(f.Types[x]) && !v.bot && !v.within(ei(tg.Word.Lo), ei(tg.Word.Hi)) && !v.within(ep{}, u64Max) {
					over = append(over, x)
				}
			}
		}
	})
	for len(over) > 0 {
		x := over[len(over)-1]
		over = over[:len(over)-1]
		for _, v := range arms[x] {
			if !out[v] {
				out[v] = true
				over = append(over, v)
			}
		}
	}
	return out
}

// PlantJoinsArmsUnasked asks nothing of an arm that is in a word, as before (TestTheArmsOfAChoiceAreAskedOfOneWord).
var PlantJoinsArmsUnasked bool

// PlantHandedUnasked asks nothing of a value the unsigned word holds, as before (TestAGuardedValueHandedOutIsAskedOfTheSignedWord).
var PlantHandedUnasked bool

// heldInTwoWords is the double word's selection on the facts before any question is answered: not the prediction the rung and D_A read (predictedDoubles), which is of the facts the answers make, and is one solution for both.
func heldInTwoWords(tg *emit.Target, f *Func) map[V]bool {
	c := f.Clone()
	c.facts = f.facts
	SelectDouble(tg, c)
	return Doubles(c)
}

// digitAsked says a remainder is of what no word holds by a positive word, and no lemma says its quotient is a digit.
func digitAsked(tg *emit.Target, f *Func, s *Stmt) bool {
	x, d := f.facts[s.Args[0]].v, f.facts[s.Args[1]].v
	return x.finite() && !x.lo.lt(ep{}) && !x.within(ep{}, u64Max) && d.within(ei(1), u64Max) && !digitQuotient(tg, f, f.facts, s)
}

// PlantSizeWithoutClaims asks a size of what is left when the claims are gone (TestASizeIsAClaim), and PlantSizeByItsNumber finds the answer by the value's number, which the passes between change (TestASizeIsFoundWhereItWasAsked).
var PlantSizeWithoutClaims, PlantSizeByItsNumber bool

// sized is a mark two copies of a statement share. was is the value's number when it was made, which only the fault reads.
type sized struct{ was V }

// withClaims is f as it is before its claims are decided and taken out, for the sizes they say something of; nil where f allocates by no size it computes, or claims nothing.
//
// A PROVEN CLAIM IS KNOWN AFTER ITS POINT, and out of the function it is known nowhere: b[a:h]'s own claim says a ≤ h, and a copy's size h − a was asked once it was gone, so a file
// that owed a ≤ h by its `where` was refused (`next/csv.part`, whose helper for it was taken away on the strength of the question). It is asked only where the intervals and what is
// left of the text have both failed. AN ANSWER IS BROUGHT BACK BY THE STATEMENT AND NOT BY THE VALUE'S NUMBER: the passes between number a function again, and six answers of twelve
// were left behind (`text/expenses`), where one may as well have been given to another difference, which nobody had proven.
func (f *Func) withClaims() *Func {
	if PlantSizeWithoutClaims || PlantSizeUnasked {
		return nil
	}
	claims, by, marked := false, map[V]bool{}, false
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			switch s := &r.Stmts[i]; s.Op {
			case ORequire:
				claims = claims || s.Claim != nil
			case OLoop: // whether it ends may rest on them too (ends.go)
				s.sized, marked = &sized{}, true
			case OTabulate, ONew:
				if len(s.Args) > 0 {
					by[s.Args[0]] = true
				}
			}
		}
	})
	if !claims || len(by) == 0 && !marked {
		return nil
	}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; (s.Op == OSub || s.Op == OAdd || s.Op == OMul) && len(s.Res) == 1 && by[s.Res[0]] {
				s.sized, marked = &sized{was: s.Res[0]}, true
			}
		}
	})
	if !marked {
		return nil
	}
	return f.Clone()
}

// claimsProven makes the claims of f, a function as it was with its claims, facts, each at its point: they were proven after it was made, or the program was refused.
func (f *Func) claimsProven() {
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == ORequire && s.Claim != nil && !s.Claim.Assumed && s.Claim.Memory == 0 {
				c := *s.Claim
				c.Assumed, c.Theorem = true, true
				s.Claim = &c
			}
		}
	})
}

// sizesOfClaims asks of g, f with its claims, what f's tables are allocated by, and says in f what is proven.
func sizesOfClaims(tg *emit.Target, f, g *Func, sig *core.Sig, checked bool) int {
	if !checked && !PlantProvenClaimsAskedAgain {
		g.claimsProven()
	}
	claimTables(tg, g)
	Decide(tg, g, checked)
	askAll(tg, g, sig, true)
	said, open, byNumber := map[*sized]string{}, map[*sized]bool{}, map[V]string{}
	g.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.sized != nil {
				if s.Lemma {
					said[s.sized], byNumber[s.sized.was] = s.Type, s.Type
				} else { // of a statement copied, each copy
					open[s.sized] = true
				}
			}
		}
	})
	n := 0
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if len(s.Res) != 1 || s.Lemma || s.Mode == MWrap || s.Mode == MWrapPair || s.Op != OSub && s.Op != OAdd && s.Op != OMul { // one computed modulo the word is another number (Fuse)
				continue
			}
			ty, ok := "", false
			if PlantSizeByItsNumber {
				ty, ok = byNumber[s.Res[0]]
			} else if s.sized != nil && !open[s.sized] {
				ty, ok = said[s.sized]
			}
			if ok {
				s.Lemma, s.Type = true, ty
				n++
			}
		}
	})
	return n
}

// PlantProvenClaimsAskedAgain proves the claims a second time to ask a size beside them, as before (TestAQuestionIsAskedOfWhatItRestsOn).
var PlantProvenClaimsAskedAgain bool

// decideFits is the first decision of a function, and where it leaves an operation in no word, what the prover says of it.
func decideFits(tg *emit.Target, f, claimed *Func, sig *core.Sig, checked bool) *Legality {
	leg := DecideExpanded(tg, f, checked)
	if chooseBodies(tg, f) {
		leg = Decide(tg, f, checked)
	}
	if f.tellMade(tg) > 0 {
		leg = Decide(tg, f, checked)
	}
	if (leg.Proven < leg.Ops || len(leg.SizeUnproven) > 0) && askAll(tg, f, sig, leg.Proven == leg.Ops) > 0 { // every operation in a word: one whose interval is not was proven at each of its calls
		leg = Decide(tg, f, checked)
	}
	if len(leg.SizeUnproven) > 0 && claimed != nil && sizesOfClaims(tg, f, claimed, sig, checked) > 0 {
		leg = Decide(tg, f, checked)
	}
	if len(leg.Endless) > 0 && claimed != nil && endsOfClaims(tg, f, claimed, checked) > 0 {
		leg = Decide(tg, f, checked)
	}
	if leg.Proven < leg.Ops && HoldResidues(tg, f) > 0 {
		if tg.Word.Pair { // its residues are written, and fusion's
			Fuse(tg, f)
		}
		leg = Decide(tg, f, checked)
	}
	// and of two words: its digits' residues are fusion's
	if leg.Proven < leg.Ops && RingDouble(tg, f) > 0 {
		Fuse(tg, f)
		leg = Decide(tg, f, checked)
	}
	return leg
}

// FitsAsked, when a test sets it, is given a function whose fits are asked, each proven one on its operation (factrun_test.go).
var FitsAsked func(tg *emit.Target, f *Func)

// rangeText is a finite interval as a set of the IR's types.
func rangeText(v iv) string { return "int " + v.lo.big().String() + " " + v.hi.big().String() }

// A LIBRARY'S FACTS GO WITH ITS COPY (ADR 0239 item 2). An instance is decided once, under its parameters' sets, and what is proven of it there holds of every copy whose arguments are in those sets, since the proof used nothing
// else. Decided again at its place it knew less: the intervals of its loop begin again, among the program's. So each operation of it carries its fact.

// carry gives c its parameters' sets, proves what it can of its operations' fits, and leaves on each its fact.
func (c *Func) carry(tg *emit.Target, sets []string) {
	if PlantLibraryFactsLeft {
		return
	}
	was := append([]string(nil), c.Types...)
	for i, p := range c.Params {
		c.Types[p] = sets[i]
	}
	c.facts = nil
	Decide(tg, c, false)
	AskFits(tg, c, nil)
	fs := analyse(tg, c)
	c.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if len(s.Res) != 1 || !countedOp(s) && s.Op != ORem && s.Op != OMod || s.Type != "" && !s.Lemma {
				continue
			}
			if v := fs[s.Res[0]].v; !v.bot && v.finite() && v.hi.big().BitLen() <= factBits && v.lo.big().BitLen() <= factBits {
				s.Lemma, s.Type = true, rangeText(v)
			}
		}
	})
	copy(c.Types, was)
	c.assumes = sets
	c.facts = nil
}

// factBits is the largest end of a fact worth carrying, past the double word's.
const factBits = 256

// PlantLibraryFactsLeft copies a library's instance without what was proven of it (TestALibrarysFactsGoWithItsCopy).
var PlantLibraryFactsLeft bool

// holdsAt says args are in the sets c's facts were proven under, by the facts fs of the function it is copied into.
func (c *Func) holdsAt(tg *emit.Target, f *Func, args []V, fs []fact) bool {
	a := &intervals{tg: tg}
	for i, set := range c.assumes {
		if i >= len(args) {
			return false
		}
		if isTable(set) { // a numeral's, by its type: every digit the library writes is one
			if f.Types[args[i]] != set && f.Types[args[i]] != "array int" {
				return false
			}
			continue
		}
		w := a.rangeOf(set)
		if v := args[i]; int(v) >= len(fs) || w.nlo || w.phi || !fs[v].v.within(w.lo, w.hi) {
			return false
		}
	}
	return true
}

// uncarried is c with no fact carried, for a place that is not in its sets.
func (c *Func) uncarried() *Func {
	g := c.Clone()
	g.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Lemma {
				s.Lemma, s.Type = false, ""
			}
		}
	})
	return g
}
