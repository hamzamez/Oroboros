package ir

import (
	"fmt"
	"github.com/hamzamez/oroboros/tally"
	"math/big"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// ARBITRARY PRECISION, CHOSEN ON THE IR (ADR 0033 extended to the rung above
// the word, ADR 0019's third escape, ADR 0029's one set).
//
// The representation lattice of an integer value is S ⊑ big, with big
// absorbing: a value is held in the signed word or exactly. Which one is a
// representation, not a type (ADR 0033): the checker's integer sort is ℤ, and
// this pass chooses, on facts, the least set B ⊆ V of values held exactly.
//
// ═══ THE SYSTEM
//
// B is the least set closed under two rules.
//
//	(S) SUPPLY. v ∈ B if v is
//	    - a parameter of the function compiled declared above the word, where
//	      the claim is the fact: an entry point's, whose value the host
//	      passes, or a definition's checked alone at its claim (ADR 0072). A
//	      definition inlined has no parameter left, only its argument's fact,
//	      and its declared sets are claims (ADR 0079);
//	    - a primitive's result declared `big`;
//	    - a language operation + − · / with an operand in B, or a remainder
//	      a % b with b ∈ B (a % b with a ∈ B and b a word is under |b|, a
//	      word: `big%-small`);
//	    - a Boolean operation, a shift or `mod` (ADR 0082) with an operand in
//	      B (a shift's count is a word), unless its fact lies in S: `y & 1`
//	      with y exact is in [0, 1], `x mod m` with m a word in [0, m), each a
//	      word computed exactly and brought back by r (`big-word`), as
//	      `big%-small` is for `%`;
//	    - a join (an `if`'s or a loop's result, a loop parameter) with an
//	      incoming value in B;
//	    - a closed constant term whose value lies outside S (a literal past the
//	      word is a Horner spine of words, core/read.go).
//	(D) DEMAND. A position that requires an exact integer demands its value:
//	    the function's result declared above the word, a primitive's `big`
//	    argument, an ascription above the word where no double word holds its
//	    operand (a claim inlined, whose value is its operand's: ADR 0079; a value
//	    E holds is E's or D_A's, ADR 0208), every incoming value of a join
//	    in B, and every operand of an operation in B (both operands of a
//	    comparison with one in B). A demanded v is in B iff fact(v) ⊄ S;
//	    otherwise it stays in the word and is widened where it is used, by the
//	    inclusion S ↪ ℤ that `big-of` realizes.
//
// Both rules are monotone in B over a finite lattice, so B is the least fixed
// point, reached by iteration (Tarski; Kleene iteration terminates on a finite
// height).
//
// The term pass (emit/bigrep.go) had a third rule, PRESSURE: a name a big
// operation reads is promoted when its interval leaves the word. On SSA that
// rule is (D) at an operand position, so it is not a third rule. And its
// syntactic distinction between a NAME, which demand promotes, and an
// EXPRESSION, which demand widens, is replaced by the fact that decides it: a
// value proven inside S is computed in the word and widened, and one that is
// not is computed exactly. The second is the only way it has a value at all.
// The first costs one allocation, where an exact computation costs one per
// operation.
//
// ═══ WHY IT IS SOUND
//
// Each operation of B computes the language's operation in ℤ, exactly. Each
// value outside B is either proven inside S, where the word computes the same
// integer, or is refused by the decision taken again on the selected function.
// A widening is the inclusion, the identity on integers. So the selected
// function computes the integer the unselected one denotes, and the
// interpreter test checks exactly that (big_test.go).
//
// A value of B that reaches a position declared in the word is REFUSED, as the
// term checker refused it: a range above the word is a widening, not a
// refinement, so it is never narrowed silently (unbounded-rung.md §3).
//
// ═══ THE ONE SET (ADR 0029)
//
// When the program declares a finite bound, every operation of B that can grow
// a value is wrapped in `big-fit` or `big-fit-signed` with the bound's bit
// length, so the host's exact integer enforces the set the limb rung enforces.
// A widening is not wrapped: a word lies inside any bound above the word.

// PlantHostBigUnwidened leaves a word at a host's parameter in the rung where nothing is held exactly, as before: math/big's
// Sign(-5) reached the verifier with an int at a `big` parameter (TestAHostsBigParameterWidensAWord).
var PlantHostBigUnwidened bool

// SelectBig chooses which of f's integer values are held exactly and rewrites
// f to match. bits and signed are the program's one set (emit.BigHull): bits
// 0 means no finite bound, which enforces nothing. It reports the number of
// operations computed exactly, or the first obligation that fails.
func SelectBig(tg *emit.Target, f *Func, sig *core.Sig, bits int, signed bool) (int, error) {
	return selectBig(tg, f, sig, bits, signed, true)
}

// selectBig is SelectBig, closed saying whether a closed term held exactly is
// its constant (ADR 0157): where the representation gives a constant a form
// of its own, the host's bignum and K(ℕ*); fixed limbs, whose layout is the
// instance's width, compute a closed term by its own structure, which shares
// its operands, where one constant per term is one spine per term.
func selectBig(tg *emit.Target, f *Func, sig *core.Sig, bits int, signed, closed bool) (int, error) {
	return selectBigSeen(tg, f, sig, bits, signed, closed, nil)
}

// selectBigSeen is selectBig, telling seen each value it holds exactly and what was proven of it: after it no analysis knows, an exact
// operation being a call.
func selectBigSeen(tg *emit.Target, f *Func, sig *core.Sig, bits int, signed, closed bool, seen func(v V, x iv)) (int, error) {
	fs := f.facts
	if len(fs) != f.NV() {
		fs = analyse(tg, f)
	}
	g := &bigs{tg: tg, f: f, lists: listsOfAny(tg, f), fs: fs, sLo: ei(tg.Word.Lo), sHi: ei(tg.Word.Hi),
		root: names{}, b: map[V]bool{}, dem: map[V]bool{}, spared: map[V]bool{}, bits: bits, closed: closed}
	if bits > 0 {
		g.fit = "big-fit"
		if signed {
			g.fit = "big-fit-signed"
		}
	}
	g.collect(sig)
	g.solve()
	if inlined, err := g.exactDiagonals(); err != nil {
		return 0, fmt.Errorf("Δ at a table of integers past the word: %w", err)
	} else if inlined {
		f.facts, f.predictedE = nil, nil
		return selectBigSeen(tg, f, sig, bits, signed, closed, seen)
	}
	// Nothing held exactly and nothing demanded: no widening either. A result declared `Int` demands what its own fact does not keep in the word (collect), and is widened where it is yielded: read as met by the word, a
	// loop's result between the two words was refused (`(Int) { loop … again(i + 1, (s + a) mod 2^64) }`, ring-2026-12-14). PlantResultDemandDropped.
	if len(g.b) == 0 && (len(g.dem) == 0 || g.onlyResultDemands() && !g.resultBetween()) && !g.widenAtCall {
		eraseTheIf(f, g.erasable, true) // a claim inside the word stays (below)
		return 0, nil
	}
	g.takeDown()
	f.onRung = len(g.b) > 0
	g.uses = useCounts(f)
	g.rewrite(sig)
	if g.err != nil {
		return 0, g.err
	}
	if seen != nil {
		for v := range f.Types {
			if f.Types[v] == core.BigType && v < len(g.fs) {
				seen(V(v), g.fs[v].v)
			}
		}
	}
	g.stripPis()
	if len(g.spared) > 0 {
		dropPieces(f, g.spared) // a spared constant each use of which spelled itself in ℤ, the πs of ℤ that named it gone
	}
	// A CLAIM ABOVE THE WORD IS DECIDED AT ITS DEFINITION OR REFUSED (ADR
	// 0179), so a fit at it is the identity on its proven domain, a dead test;
	// the fits at operations with no finite fact stay (item 2 of ADR 0152,
	// the program's consented room), and under PlantClaimAtRunTime the claims'
	// fits come back with the old rule
	if PlantClaimAtRunTime {
		g.fitClaims()
	}
	// THE FACTS ARE THE RUNG'S INPUT'S, in its numbering: the ascriptions are written before anything renumbers (eraseTheKeeping
	// would), or a loop's counter is ascribed another value's fact, `popcount`'s 0..1000 the constant 1000's, and the decision
	// after makes the loop ⊥ (rhotrace, 2026-12-02)
	if PlantAscribeRenumbered {
		eraseTheKeeping(f)
	} else {
		// A CLAIM INSIDE THE WORD IS A FACT BESIDE ℤ (the book's finding 152, emit's claimInWord): proven or refused where it is
		// written, every pass may read it; erased here, a program printing an integer through ℤ's renderer lost every claim it
		// had proven, tail's n ∈ 0..cap among them. PlantClaimErasedAtTheRung erases it.
		eraseTheIf(f, g.erasable, false)
	}
	if len(f.exactDemand) > 0 && tg.BigRepr == "host" && !PlantRungFactsForgotten {
		g.ascribe()
	}
	// Destinations are the host's bignum's: on the fixed-limb rung a value is a
	// table the instances build, and `big*!` has no instance.
	if tg.HasBigDest() && tg.BigRepr != "limbs" {
		reuseBig(tg, f)
	}
	Canonicalize(f)
	f.facts = nil
	return g.ops, nil
}

type bigs struct {
	lists    map[V]bool // the lists of variadic calls at any (exact.go)
	tg       *emit.Target
	f        *Func
	closed   bool // a closed term held exactly is its constant (selectBig)
	fs       []fact
	sLo, sHi ep
	// root identifies a value with the one it renames: a π with its source,
	// a `the` with its operand. They are one object, so one representation.
	root   names
	b, dem map[V]bool // B, and the demanded values; keyed by root
	spared map[V]bool // the closed constants left to E (eLiteral)
	// widenAtCall: a host's parameter in the rung takes an argument here, a widening the rewrite makes whatever is held exactly
	widenAtCall bool
	// below are the names a guard gave a value inside the word, each with the value (narrows)
	below map[V]V
	// resDem are the yields a result declared `Int` demanded, and nothing else
	resDem []V
	// exact are the values that can be held exactly (anyExactable), once
	exact map[V]bool
	twos  map[V]bool // the joins of two words (ofTwoWords)
	bits  int
	fit   string
	// the constraints, collected once
	ariths   []*Stmt
	bitops   []*Stmt // ADR 0082's operations
	residues []*Stmt // the residues mod 2⁶⁴ of a target with no unsigned word
	cmps     []*Stmt
	joins    []bigJoin
	tables   *tclassOf  // the classes of tables (ztable.go), and
	hull     map[V]fact // each class's element, the join of what is stored there
	err      error
	ops      int
	// the rewrite
	stmts      []Stmt
	loopParams [][]V
	uses       map[V]int
}

// ascribe states, after the rung, the facts its representation hides from the
// decision taken again (ADR 0151). A representation is an abstraction function
// (ADR 0083), so what the first decision proved of a value on ℤ holds of it in
// any representation, as a realization's site keeps its fact (realize.go). A
// value held exactly is a host's, ⊤ to the decision, and a word computed from
// one loses the bound it had: a digit sum's accumulator, bounded by the trip
// count of the loop dividing v by 10, is unbounded once v is a BigInt. So each
// word variable of a loop with a variable held exactly is ascribed its decided
// fact, each retraction r : ℤ ⇀ S its operand's (word's g.fs), and each
// remainder of an exact value by a word its own (v % 10 ∈ [0, 9]). Placed only
// where A held values exactly (f.exactDemand), so no program accepted before
// changes, and only on the host's integer (`repr big host`), where a value
// held exactly is ⊤ to the decision. On K(ℕ*) the rung's values are numerals
// whose library instances the decision reads under their parameters' sets, and
// there the ascriptions are not placed: stein's gcd over Nat on windows, its
// D_A non-empty, compiled in 40 s without them and did not end in an hour with
// them (pairsel-2026-11-21). Everywhere else the rung runs, they are owed.
// PlantStmtValueApart gives a statement's value a row of its own, apart from its argument's, as before finding 241: a JVM
// `main` ending in `out_println` of a value in ℤ then returns a BigInteger as a long (TestAStatementsValueIsItsArgumentsRow).
var PlantStmtValueApart bool

// PlantAscriptionDemands makes an ascription above the word demand ℤ of a value the double word holds, as ADR 0079's
// consent did: `square(n) / 2^40` is then held in ℤ on Go and refused on windows (TestAnAscriptionKeepsTheDoubleWord).
var PlantAscriptionDemands bool

// PlantAscribeRenumbered renumbers the function before the rung's ascriptions read their facts, as before 2026-12-02:
// TestTheRungAscribesItsInputsFacts must see a loop made ⊥.
var PlantAscribeRenumbered bool

func (g *bigs) ascribe() {
	the := func(v V) (Stmt, bool) {
		x := g.fs[v].v
		if !x.finite() || x.bot {
			return Stmt{}, false
		}
		return Stmt{Op: OThe, Type: factType(g.tg, x), Res: []V{v}}, true
	}
	g.f.Walk(func(r *Region) {
		for i := 0; i < len(r.Stmts); i++ { // a statement inserted is passed over
			s := &r.Stmts[i]
			switch {
			case s.Op == OLoop && len(s.Sub) == 1:
				body := s.Sub[0]
				exact := false
				for _, p := range body.Params {
					exact = exact || g.f.Types[p] == core.BigType && g.leftPair(p)
				}
				if !exact {
					continue
				}
				var pre []Stmt
				for j, p := range body.Params {
					if int(p) >= len(g.fs) || g.f.Types[p] == core.BigType || !g.integer(p) {
						continue
					}
					a, ok := the(p)
					if !ok {
						continue
					}
					q := g.fresh(g.f.Types[p])
					body.Params[j] = q
					a.Args = []V{q}
					pre = append(pre, a)
					for k := range body.Pis {
						if body.Pis[k].Of == p {
							body.Pis[k].Of = q
						}
						if body.Pis[k].Other == p {
							body.Pis[k].Other = q
						}
					}
				}
				body.Stmts = append(pre, body.Stmts...)
			case s.Op == OCall && (s.Name == "big-word" || s.Name == "big%-small") && len(s.Res) == 1 &&
				int(s.Res[0]) < len(g.fs) && len(s.Args) > 0 && g.leftPair(s.Args[0]):
				a, ok := the(s.Res[0])
				if !ok {
					continue
				}
				w := g.fresh(g.f.Types[s.Res[0]])
				a.Args = []V{w}
				s.Res = []V{w}
				r.Stmts = append(r.Stmts[:i+1], append([]Stmt{a}, r.Stmts[i+1:]...)...)
				i++
			}
		}
	})
}

// leftPair is a value of U held exactly on a target whose U is a pair: one
// the selection sent from its two digits to ℤ (ADR 0151), whose bound the
// rung hides from the decision taken again. Only its loops and remainders are
// ascribed: a program's `Nat`, unbounded, was ℤ's before, and ascribed its
// loops' variables renamed lost three loops' termination on popcount and
// render (pairsel-2026-11-21).
func (g *bigs) leftPair(v V) bool {
	return g.tg.Word.Pair && v >= 0 && int(v) < len(g.fs) && g.fs[v].v.within(ep{}, u64Max)
}

// PlantRungFactsForgotten places no ascription after the rung: a digit sum over
// a value of U held exactly on JavaScript is then refused, its accumulator
// unbounded (TestAPairLeavesForTheIntegers).
var PlantRungFactsForgotten bool

// bigJoin is a value that receives several: an `if`'s or a loop's result, a
// loop parameter.
type bigJoin struct {
	v  V
	in []V
}

func (g *bigs) r(v V) V { return g.root.root(v) }

func (g *bigs) isB(v V) bool { return v >= 0 && g.b[g.r(v)] }

// fact is v's, an element's its class's hull.
func (g *bigs) fact(v V) fact {
	if v >= epsilonBase {
		return g.hull[v]
	}
	return g.fs[v]
}

// heldInMessages is a process's operation as its message holds what it is given: a set past the signed word, on a target whose unsigned word is no type of the host's but a pair of digits, is held in the host's integer of any
// size, as what the host passes to an entry point is (collect). Any other operation is as declared.
func heldInMessages(tg *emit.Target, p emit.Prim) emit.Prim {
	if p.Kind != emit.ProcessKind || PlantWideInTheWords {
		return p
	}
	p.Args, p.Results, p.Result = slices.Clone(p.Args), slices.Clone(p.Results), heldAs(tg, p.Result)
	for _, tys := range [][]string{p.Args, p.Results} {
		for i := range tys {
			tys[i] = heldAs(tg, tys[i])
		}
	}
	return p
}

// heldAs is the representation a message holds a value of set ty in, which its set alone chooses since its sender and its receiver are compiled apart; and of a table of numbers its entries' (ADR 0189: ρ([0, n) → S) = [0, n) → ρ(S)).
func heldAs(tg *emit.Target, ty string) string {
	if t := tg.ValueType(ty); t == core.BigType || t == core.U64Type && tg.Word.Pair {
		return core.BigType
	}
	if e, ok := strings.CutPrefix(ty, "array "); ok && !strings.HasPrefix(e, "array ") && !PlantWideTableInTheWords && heldAs(tg, e) == core.BigType {
		return "array " + core.BigType
	}
	return ty
}

// PlantWideTableInTheWords leaves a message's table of numbers past the word to be held as each side would, as before: refused on every target (TestAMessageHoldsATableOfNumbersPastTheWord).
var PlantWideTableInTheWords bool

// lowered is heldInMessages once the rung is lowered: where the target has no integer of any size of its own, one is K(ℕ*)'s numeral, which says its own length, since two processes may each hold their own in limbs of another width (LowerLimbs).
func loweredInMessages(tg *emit.Target, p emit.Prim) emit.Prim {
	p = heldInMessages(tg, p)
	if p.Kind != emit.ProcessKind || PlantWideInTheWords || tg.HasBig() {
		return p
	}
	numeral := func(ty string) string {
		switch ty {
		case core.BigType:
			return NumeralType(tg)
		case "array " + core.BigType:
			return "array " + NumeralType(tg)
		}
		return ty
	}
	p.Result = numeral(p.Result)
	for _, tys := range [][]string{p.Args, p.Results} { // copies already
		for i := range tys {
			tys[i] = numeral(tys[i])
		}
	}
	return p
}

// wideMessage says a statement is a process's operation one of whose numbers is held in the integers of any size.
func wideMessage(tg *emit.Target, s *Stmt) bool {
	p := heldInMessages(tg, tg.Prims.At(s.Name))
	wide := func(ty string) bool { return ty == core.BigType || ty == "array "+core.BigType }
	return p.Kind == emit.ProcessKind && (wide(p.Result) || slices.ContainsFunc(p.Args, wide) || slices.ContainsFunc(p.Results, wide))
}

func hasWideMessage(tg *emit.Target, f *Func) bool {
	has := false
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			has = has || r.Stmts[i].Op == OCall && wideMessage(tg, &r.Stmts[i])
		}
	})
	return has
}

func (g *bigs) bigType(ty string) bool {
	return ty == core.BigType || g.tg.ValueType(ty) == core.BigType
}

// integer reports a value of the integer sort.
func (g *bigs) integer(v V) bool { return holdsAnInteger(g.tg, g.f, v) }

func holdsAnInteger(tg *emit.Target, f *Func, v V) bool {
	if v < 0 || int(v) >= len(f.Types) {
		return false
	}
	ty := f.Types[v]
	switch tg.ValueType(ty) {
	case "int", core.U64Type, core.BigType:
		return true
	}
	return ty == "u64"
}

func (g *bigs) fits(v V) bool { return g.fact(v).v.within(g.sLo, g.sHi) }

// uLiteral says the closed constant c is a point of U on a target that realizes U (its own unsigned word or a pair of digits):
// U's literal, no supply to the rung (ADR 0211).
func (g *bigs) uLiteral(c *big.Int) bool {
	return !PlantUConstantSupply && (g.tg.Word.Unsigned || g.tg.Word.Pair) && c.Sign() >= 0 && c.BitLen() <= 64
}

// eLiteral says the closed constant c, the value v, is E's literal, no supply to the rung: E holds it and E's selection takes each
// of its uses (ADR 0252, ADR 0211 one row up). A use the rung then holds in ℤ spells c there itself (bigConst), and v's pieces,
// read by nothing, go.
func (g *bigs) eLiteral(v V, c *big.Int) bool {
	if PlantEConstantSupply || !g.tg.Word.Unsigned || !g.heldInE(v) {
		return false
	}
	g.spared[v] = true
	return true
}

// PlantEConstantSupply supplies ℤ with every closed constant past U again, as before: the value compared with 2^125 is then an
// integer of any size (TestAConstantIsItsRowsLiteral).
var PlantEConstantSupply bool

// erasable is an ascription the rung erases: one that only kept a fact, unless the fact is a claim inside the word (finding 152).
func (g *bigs) erasable(s *Stmt) bool { return erasableOn(g.tg, s) }

func erasableOn(tg *emit.Target, s *Stmt) bool {
	return keeping(s) && (!claimInWordIR(tg, s.Type) || PlantClaimErasedAtTheRung)
}

// PlantPredictedWithoutClaims predicts the double word's selection with every claim inside the word erased, which the rung keeps: a product by a value a claim alone bounds was held in ℤ, where two
// words hold it (TestADoublesProductsAreTwoWords).
var PlantPredictedWithoutClaims bool

// claimInWordIR says an ascription's set is a range inside the word, a fact every pass may read.
func claimInWordIR(tg *emit.Target, ty string) bool {
	lo, hi, ok := core.IntRangeBig(ty)
	return ok && lo.IsInt64() && hi.IsInt64() && tg.Word.Contains(lo, hi)
}

// PlantClaimErasedAtTheRung erases a claim inside the word at the rung, as before (TestAClaimInsideTheWordIsKeptByTheRung).
var PlantClaimErasedAtTheRung bool

// PlantUNoInclusion widens no value of U into ℤ, as before ι_U was built (TestTheUnsignedWordIsIncludedInZ).
var PlantUNoInclusion bool

// PlantUConstantSupply supplies ℤ with every closed constant outside S again, U's among them (ADR 0211's fault): σ printed by
// io.print_int is refused (TestTheSignedReadingOfAnUnsignedWordCompiles).
var PlantUConstantSupply bool

// langOp reports whether an integer operation is the LANGUAGE's. A target's own
// name (`go.+`) is the host's operator with the host's semantics and no
// portability claim, and turning it into a bignum would change what the
// target's name means (emit/bigrep.go, langArith).
func langOp(s *Stmt) bool {
	if s.Src == nil || s.Src.Kind != core.KApp {
		return true
	}
	op := s.Src.Op()
	if op.Kind != core.KName {
		return true
	}
	switch op.Name {
	case "+", "-", "*", "/", "%", "<", "<=", ">", ">=", "=":
		return true
	case "&", "|", "⊕", "~", "<<", ">>", "mod", emit.PowerName:
		// ADR 0082's and 0185's, on ℤ as the others are: left out until 2026-12-12, so `(a << 20) mod 1000` past the word was
		// refused where `(a * 2^20) % 1000` is held exactly (randombits-2026-12-12)
		return !PlantBitsNotTheLanguages
	}
	return false
}

// PlantBitsNotTheLanguages takes ADR 0082's operations for a host's at the rung, as before
// (TestAShiftPastTheWordIsTheIntegersOwn).
var PlantBitsNotTheLanguages bool

// collect reads the constraints off f once: the operations, the joins, the
// fixed demands and the seeds.
// heldInE says the double word's selection takes v (doublesAfterTheRung).
func (g *bigs) heldInE(v V) bool {
	if g.tg.DoubleWidth != 128 || !inDouble(g.fs[v].v) {
		return false
	}
	return predictedDoubles(g.tg, g.f)[v]
}

// doublesAfterTheRung is the double word's selection as the pipeline takes it after the rung, read at the rung's input: on a
// copy of f with what the rung erases erased (erasable, here without renumbering, so a value is the copy's too).
// The rung's demand (heldInE) and D_A (exact.go) both read it, so a value the double word holds is demanded by neither.
// predictedDoubles is doublesAfterTheRung taken once per function at the rung's input, so D_A and the rung read one solution.
func predictedDoubles(tg *emit.Target, f *Func) map[V]bool {
	if f.predictedE == nil || PlantPredictedTwice {
		f.predictedE = doublesAfterTheRung(tg, f)
	}
	return f.predictedE
}

// PlantPredictedTwice predicts the double word's selection again at each reader, as before move 5d; the emission is the same,
// which is what makes the prediction one solution (TestTheDoubleWordIsPredictedOnce counts).
var PlantPredictedTwice bool

// RhoPredictions counts doublesAfterTheRung's runs, for TestTheDoubleWordIsPredictedOnce.
var RhoPredictions tally.N

func doublesAfterTheRung(tg *emit.Target, f *Func) map[V]bool {
	RhoPredictions.Inc()
	c := f.Clone()
	c.facts = f.facts
	if !PlantAscriptionDemands {
		eraseTheIf(c, func(s *Stmt) bool { return erasableOn(tg, s) || PlantPredictedWithoutClaims && keeping(s) }, false)
		c.facts = nil
	}
	SelectDouble(tg, c)
	return Doubles(c)
}

func (g *bigs) collect(sig *core.Sig) {
	f := g.f

	// D_A (exact.go): an operation the machine's readings do not hold is held
	// exactly, demanded like `decimal`'s argument
	for v := range f.exactDemand {
		g.dem[v] = true
	}
	for i, p := range f.Params {
		if g.bigType(f.Types[p]) || (sig != nil && i < len(sig.Params) && g.bigType(sig.Params[i].Type)) {
			g.b[p] = true
		}
		// AN ENTRY POINT'S PARAMETER IS WHAT THE HOST PASSES (integers-boundary
		// §2, §4): outside the signed word, on a target whose unsigned word is
		// no host type but a pair of its digits (JavaScript's), the host hands
		// over its own integer of any size, a BigInt. `wide(n ∈ 0..2^63-1)`
		// was refused there for want of this case.
		if g.tg.Word.Pair && !PlantBoundedAboveTheWordIsTheWord && g.tg.ValueType(f.Types[p]) == core.U64Type {
			g.b[p] = true
		}
	}
	g.tables = tableClasses(g.tg, f, sig)
	g.below = map[V]V{}
	g.hull = map[V]fact{}
	consts := map[V]*big.Int{}
	constB := map[V]*Stmt{} // the closed constant terms the rule below holds exactly
	def := map[V]*Stmt{}
	f.Walk(func(r *Region) {
		for _, pi := range r.Pis {
			if narrows(g.tg, f, g.fs, pi) {
				g.below[pi.V] = pi.Of
				continue
			}
			g.root[pi.V] = pi.Of
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, v := range s.Res {
				def[v] = s
			}
			if e, put, read := g.tables.elements(s); e >= 0 {
				h, ok := g.hull[e]
				if !ok {
					h = fact{v: exactIV(0)} // a build's zero
				}
				for _, v := range put {
					h.v = joinIV(h.v, g.fs[v].v)
				}
				g.hull[e] = h
				if len(put) > 0 {
					g.joins = append(g.joins, bigJoin{e, put})
				}
				if read >= 0 {
					g.joins = append(g.joins, bigJoin{read, []V{e}})
				}
			}
			switch {
			case s.Op == OConst && s.Lit != nil && s.Lit.Kind == core.KInt && len(s.Res) == 1:
				consts[s.Res[0]] = big.NewInt(s.Lit.Int)
				// A CONSTANT OUTSIDE S IS SUPPLY (integers.md §1a, ADR 0156): a
				// point is held as ρ of itself, exactly where S does not hold it.
				// Only a word narrower than int64 meets one (JavaScript's ±(2⁵³−1));
				// left a word there, 2⁶² reached `console.log` and `String` as a
				// Number and printed 4611686018427388000.
				if !g.fits(s.Res[0]) && f.exactDemand[s.Res[0]] && !PlantConstantInTheWord {
					g.b[s.Res[0]] = true
				}
			case ringOfTheWord(s): // the word's, whatever holds its operands
			case s.Op.IsArith() && !s.Op.IsBit() && s.Name == "" && len(s.Res) == 1:
				g.ariths = append(g.ariths, s)
				// A CLOSED CONSTANT TERM outside S can only denote an exact
				// value: bounded-by-default refuses it as a word.
				if len(s.Args) == 2 && (s.Op == OAdd || s.Op == OSub || s.Op == OMul) {
					a, aok := consts[s.Args[0]]
					b, bok := consts[s.Args[1]]
					if aok && bok {
						v := new(big.Int)
						switch s.Op {
						case OAdd:
							v.Add(a, b)
						case OSub:
							v.Sub(a, b)
						case OMul:
							v.Mul(a, b)
						}
						consts[s.Res[0]] = v
						// A CLOSED CONSTANT IN U IS THE UNSIGNED WORD'S LITERAL (ADR 0211) where the target realizes U: ρ of
						// a point is the least row holding it, and widened where an exact value demands it, a point is
						// spelled exactly (bigConst), never through U ↪ ℤ
						if e, ok := fromBig(v); (!ok || !(iv{lo: e, hi: e}).within(g.sLo, g.sHi)) && langOp(s) && !g.uLiteral(v) && !g.eLiteral(s.Res[0], v) {
							g.b[s.Res[0]] = true
							constB[s.Res[0]] = s
						}
					}
				}
			case s.Op.IsBit() && s.Name == "" && len(s.Res) == 1:
				g.bitops = append(g.bitops, s)
			case s.Op.IsCmp() && s.Name == "" && len(s.Args) == 2:
				g.cmps = append(g.cmps, s)
			case s.Op == OCall:
				p := heldInMessages(g.tg, g.tg.Prims.At(s.Name))
				if s.Name == "u64-of" && !g.tg.Word.Unsigned && !PlantResidueRetracted {
					g.residues = append(g.residues, s)
				}
				// a value of the unsigned word, where the target renders one, is asked for in ℤ by nothing (ADR 0234)
				atU := s.Name == "decimal" && len(s.Args) == 1 && !g.fits(s.Args[0]) && g.fs[s.Args[0]].v.within(ep{}, u64Max) && g.tg.DecimalAtU() != "" && !PlantDecimalOneWord
				for j, a := range s.Args {
					if j < len(p.Args) && p.Kind != "stmt" && g.bigType(p.Args[j]) && !atU {
						g.dem[a] = true
						// A HOST'S PARAMETER IN THE RUNG WIDENS ITS ARGUMENT, whatever the argument's fact: a word that fits is
						// widened at the call (ADR 0219 item 5), so the rewrite runs though nothing is held exactly. math/big's
						// Sign(-5) answers a word and took the early return, its -5 an int at a `big` parameter (W5).
						// `decimal` renders a word as a word (decimal-word, below). PlantHostBigUnwidened returns early again.
						if s.Name != "decimal" && !PlantHostBigUnwidened {
							g.widenAtCall = true
						}
					}
				}
				// RENDER IS ℤ's, render : ℤ → Σ*, so its argument is demanded on
				// every target, whatever a target declares its parameter to be
				// (ADR 0099): in B iff its fact leaves S. Only the widening of a
				// word value is the target's question, and on a target with no
				// bignum the word renders itself (below, ADR 0095).
				// keyed by root, so an argument whose own fact keeps it in S,
				// a π under its arm's guard, is no demand: a dead arm's
				// `decimal(n)` would take an unsigned hash with it
				// (a dead arm's π is ⊥, inside S: windows' print_int sends a
				// value of U to its field, its `decimal` arms dead for it, and
				// the dead arm asks for no rung, holdsWide)
				// and a value of U is rendered by the target's rendering of one, where it has one (ADR 0234)
				if s.Name == "decimal" && len(s.Args) == 1 && !g.fits(s.Args[0]) && !atU {
					g.dem[s.Args[0]] = true
				}
				for j, v := range s.Res {
					ty := p.Result
					if len(p.Results) >= 2 && j < len(p.Results) {
						ty = p.Results[j]
					}
					if g.bigType(ty) {
						g.b[v] = true
					}
				}
				// A STATEMENT'S VALUE IS ITS ARGUMENT (ir.md), the identity, so one value to the rung, as an ascription is: a
				// `main` ending in `out_println(x)` with x in ℤ returned it as the word, which javac refused (finding 241)
				if p.Kind == "stmt" && len(s.Res) == 1 && len(s.Args) > p.Value && !PlantStmtValueApart {
					g.root[s.Res[0]] = s.Args[p.Value]
				}
			case s.Op == OThe && len(s.Res) == 1 && len(s.Args) == 1:
				g.root[s.Res[0]] = s.Args[0]
				// AN ASCRIPTION CHOOSES NOTHING (ADR 0208; ADR 0150: no declared set consents): a value the double word holds
				// is E's, so the ascription demands ℤ only of a value the double word's selection does not take
				// and one the unsigned word holds is U's: `x ∈ Int = 1000 + c` past 2^63 was an integer of any size, and `1000 + c` a word (the law of a set said of a subterm)
				inU := g.tg.Word.Unsigned && !g.fact(s.Args[0]).v.bot && g.fact(s.Args[0]).v.within(ep{}, u64Max)
				if g.bigType(s.Type) && (!g.heldInE(s.Args[0]) && !inU || PlantAscriptionDemands) {
					g.dem[s.Args[0]] = true
				}
			case s.Op == OIf && len(s.Sub) == 2:
				for j, v := range s.Res {
					var in []V
					for _, sub := range s.Sub {
						for _, args := range ownExits(sub, TYield) {
							if j < len(args) {
								in = append(in, args[j])
							}
						}
					}
					g.joins = append(g.joins, bigJoin{v, in})
				}
			case s.Op == OLoop && len(s.Sub) == 1:
				body := s.Sub[0]
				conts := ownExits(body, TContinue)
				for j, p := range body.Params {
					in := []V{}
					if j < len(s.Args) {
						in = append(in, s.Args[j])
					}
					for _, args := range conts {
						if j < len(args) {
							in = append(in, args[j])
						}
					}
					g.joins = append(g.joins, bigJoin{p, in})
				}
				breaks := ownExits(body, TBreak)
				for j, v := range s.Res {
					var in []V
					for _, args := range breaks {
						if j < len(args) {
							in = append(in, args[j])
						}
					}
					g.joins = append(g.joins, bigJoin{v, in})
				}
			}
		}
	})
	for j, ty := range f.Results {
		big := g.bigType(ty)
		if sig != nil {
			switch {
			case len(sig.Results) > j:
				big = big || g.bigType(sig.Results[j])
			case j == 0 && len(sig.Results) == 0:
				big = big || g.bigType(sig.Result)
			}
		}
		// A RESULT DECLARED `Int` IS ℤ (ADR 0147 item 3): its yields are demanded
		// as `decimal`'s argument is, in B exactly where a fact leaves S, so a
		// yield proven only in the unsigned word is the host's integer of any
		// size and not a word the claim never named (the book's finding 27:
		// `medium(n ∈ 0..2^31) (Int) { n * n }` was refused on JavaScript, its
		// product a pair of digits at a declared `Int`)
		if big || resultIsZ(sig, j) && !PlantResultIntIsTheWord {
			for _, args := range ownExits(f.Body, TYield) {
				if j < len(args) {
					if !big {
						// A YIELD ITS OWN FACT KEEPS IN S is a word, whatever
						// its root's: demand is keyed by root, and a π-narrowed
						// loop variable (binary search's m, under its guard)
						// would take the loop's widened join with it
						if g.fits(args[j]) {
							continue
						}
						if !g.dem[args[j]] {
							g.resDem = append(g.resDem, args[j])
						}
					}
					g.dem[args[j]] = true
				}
			}
		}
	}
	for _, e := range g.tables.heldInZ() {
		g.b[e] = true
	}
	// keyed by root from here on
	for _, m := range []map[V]bool{g.b, g.dem} {
		for v := range m {
			if r := g.r(v); r != v {
				m[r] = true
				delete(m, v)
			}
		}
	}
}

// between says a value is known to lie past the signed word and in the unsigned one: a word to the word's operations, and an integer of any size where ℤ is asked for. Of a value of unknown size, a host's, nothing is known and the word it is in is kept.
func (g *bigs) between(v V) bool {
	return !PlantResultDemandDropped && isInt(g.f.Types[v]) && !g.fits(v) && !g.fact(v).v.bot && g.fact(v).v.within(ep{}, u64Max)
}

// resultBetween says a result declared `Int` is given such a value.
func (g *bigs) resultBetween() bool {
	for _, v := range g.resDem {
		if g.between(v) {
			return true
		}
	}
	return false
}

// PlantResultDemandDropped takes a result's demand for an integer of any size as met by the word, where nothing else is held exactly (TestAnIntResultBetweenTheWords).
var PlantResultDemandDropped bool

// onlyResultDemands reports every demand to be one a result declared `Int`
// made (collect's resDem), and none an operation's or a host's.
func (g *bigs) onlyResultDemands() bool {
	mine := map[V]bool{}
	for _, v := range g.resDem {
		mine[g.r(v)] = true
	}
	for v := range g.dem {
		if !mine[v] {
			return false
		}
	}
	return true
}

// OwnExits is ownExits, for the printers' plan (ir/plan).
func OwnExits(r *Region, t Term) [][]V { return ownExits(r, t) }

// ownExits is the argument lists of a region tree's exits of kind t that
// belong to it: yields stop at every operation owning regions (their yields
// are theirs), and breaks and continues stop at a nested loop.
func ownExits(r *Region, t Term) [][]V {
	var out [][]V
	var walk func(r *Region)
	walk = func(r *Region) {
		if r.T == t {
			out = append(out, r.Args)
		}
		if r.T == TBranch {
			walk(r.Then)
			walk(r.Else)
		}
		if t == TYield {
			return
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op == OLoop {
				continue
			}
			for _, sub := range s.Sub {
				walk(sub)
			}
		}
	}
	walk(r)
	return out
}

// promotable is a value that CAN be computed exactly: a language operation or
// a join. Any other integer value is a word by its definition (a word-typed
// parameter or primitive result, a constant, a length) and is widened.
// PlantRungNeedsNothing drops the need of an exact operation for its operands, the premise of E′ = P ∖ Z
// (TestTheDoubleWordAfterTheRungIsThePredictionLessZ).
var PlantRungNeedsNothing bool

// PlantResultStaysExact holds in ℤ every result of an operand held there, a quotient proven below 2^60 and all that is computed of it (TestAResultProvenAWordsIsAWord).
var PlantResultStaysExact bool

func (g *bigs) solve() {
	promotable := map[V]bool{}
	for _, s := range g.ariths {
		if langOp(s) {
			promotable[g.r(s.Res[0])] = true
		}
	}
	for _, s := range g.bitops {
		promotable[g.r(s.Res[0])] = true
	}
	for _, j := range g.joins {
		promotable[g.r(j.v)] = true
	}
	demanded := func(v V) func() bool {
		return func() bool { v := g.r(v); return g.dem[v] && promotable[v] && !g.fits(v) }
	}
	// THE RUNG'S RULES (rho-research §8), each statement's in the order it states them; the solver is the one system's
	sys := &rhoSystem{root: g.r, b: g.b, d: g.dem}
	for _, s := range g.ariths {
		if !langOp(s) {
			continue
		}
		v := s.Res[0]
		if s.Op == ORem && len(s.Args) == 2 {
			sys.flow(v, s.Args[1:2], nil) // a remainder is exact where its divisor is
		} else {
			// A RESULT PROVEN A WORD'S IS HELD IN ONE (ADR 0079), whatever its operands are held in, unless what is held exactly reads it (lowerRing)
			sys.flow(v, s.Args, func() bool { return PlantResultStaysExact || g.dem[g.r(v)] || !g.fits(v) })
		}
		sys.take(v, demanded(v))
		if !PlantRungNeedsNothing {
			sys.need(v, s.Args)
			if s.Op != ORem && len(s.Args) == 2 { // and one computed there and brought to a word needs both of its operands so
				sys.pair(s.Args[0], s.Args[1])
			}
		}
	}
	// THE BIT OPERATIONS (ADR 0082): exact when an operand is, and held exactly unless the fact of the result lies in S, where r
	// brings it back (rewrite's bit). A shift's count is a word, never demanded.
	for _, s := range g.bitops {
		v := s.Res[0]
		sys.flow(v, bitOperands(s), func() bool { return !g.fits(v) })
		sys.take(v, demanded(v))
		sys.need(v, bitOperands(s))
	}
	for _, s := range g.residues { // and the residue of an exact value, where no word of the target holds it
		sys.flow(s.Res[0], s.Args, nil)
	}
	for _, s := range g.cmps {
		if langOp(s) {
			sys.pair(s.Args[0], s.Args[1])
		}
	}
	for _, j := range g.joins {
		j := j
		sys.flow(j.v, j.in, nil)
		// A JOIN IS EXACT BY DEMAND only where some input can be: a language operation, another join, or a value already exact.
		// One of host results alone (JavaScript's `js.+` on `Any`, sieve-js's count) holds what the host computed, in its word,
		// and taking it exact refused the host's own operator
		d := demanded(j.v)
		sys.take(j.v, func() bool {
			return d() && (g.anyExactable(j.in, promotable) || g.ofTwoWords(j) || PlantJoinOfHostsExact)
		})
		sys.need(j.v, j.in)
	}
	sys.solve()
}

// A TEST NARROWS HOW A VALUE IS HELD (ADR 0234). ρ of a value is its proven fact's, and a guard's arm proves another: where x is past the word and the arm's own fact of it is
// inside, the name the arm has for it (its π) is ρ of that fact, a word, and the retraction r : ℤ ⇀ S that takes it down stands at the arm's head, its premise the guard. So
// an operation on it is the word's, where one operand held exactly had made each operation after it exact: windows' print_int tested that a number fits a word and then made its
// twenty digits by numerals, 6,800 lines of them for each kind of number it was given. What is wanted exactly there is the value itself, nothing converted back.
//
// So a narrowed name is also where exactness stops going backward (tainted): a table's index is a word, and the index is the name, whatever holds the value it was tested of.
func narrows(tg *emit.Target, f *Func, fs []fact, pi Pi) bool {
	if PlantGuardKeepsRow || pi.Len || pi.V < 0 || pi.Of < 0 || int(pi.V) >= len(fs) || int(pi.Of) >= len(fs) || !holdsAnInteger(tg, f, pi.V) || !holdsAnInteger(tg, f, pi.Of) {
		return false
	}
	_, ok := tg.Prims.Get("big-word")
	in := func(v V) bool { return fs[v].v.within(ei(tg.Word.Lo), ei(tg.Word.Hi)) }
	return (ok || !tg.HasBig()) && !fs[pi.V].v.bot && in(pi.V) && !in(pi.Of)
}

// PlantGuardKeepsRow keeps a value's row in an arm that has proven it a word's (TestATestNarrowsHowAValueIsHeld).
var PlantGuardKeepsRow bool

// takeDown writes each narrowed name's retraction at its arm's head, where the value is held exactly.
func (g *bigs) takeDown() {
	// a name nothing but a fact reads is the value's: taken down, it was a statement in the middle of `a && b`
	read := map[V]bool{}
	chain := map[V]V{}
	g.f.Walk(func(r *Region) {
		for _, pi := range r.Pis {
			chain[pi.V] = pi.Of
		}
		for i := range r.Stmts {
			for _, a := range r.Stmts[i].Args {
				read[a] = true
			}
			for _, a := range r.Stmts[i].Store {
				read[a] = true
			}
		}
		for _, a := range r.Args {
			read[a] = true
		}
	})
	for v := range chain {
		for w := v; read[v]; {
			of, ok := chain[w]
			if !ok {
				break
			}
			read[of] = true
			w = of
		}
	}
	for v, of := range g.below {
		if !read[v] && g.isB(of) {
			g.root[v] = of
			delete(g.below, v)
		}
	}
	g.f.Walk(func(r *Region) {
		var pre []Stmt
		here := map[V]V{} // the names this arm takes down, each with its value
		out := r.Pis[:0]
		for _, pi := range r.Pis {
			of, ok := g.below[pi.V]
			if !ok || !g.isB(of) {
				if ok {
					delete(g.below, pi.V) // a word already
				}
				// a name of the same arm is of the value, where what it is of or compared with stands now below the arm's names
				if w, down := here[pi.Other]; down {
					pi.Other = w
				}
				if _, down := g.below[g.r(pi.V)]; down && g.bigType(g.f.Types[pi.V]) {
					g.f.Types[pi.V] = "int" // a further name of one taken down, whose set was its source's
				}
				if w, down := here[pi.Of]; down {
					if !PlantFurtherNameIsStillAPi {
						here[pi.V] = w // of `q >= 0 && q <= b`, q's second name stands below the arm's names as its first does, and b's is compared with it (TestAFurtherNameTakenDownIsNamedByNoOther)
					}
					pre = append(pre, Stmt{Op: OThe, Name: backName, Type: wordType(g.fs[pi.V].v), Args: []V{pi.Of}, Res: []V{pi.V}})
					continue
				}
				out = append(out, pi)
				continue
			}
			here[pi.V] = of
			g.f.Types[pi.V] = "int"
			g.stmts = nil
			g.back(of, pi.V, g.fs[pi.V].v) // the arm's own fact of it
			pre = append(pre, g.stmts...)
			g.stmts = nil
		}
		r.Pis = out
		if len(pre) > 0 {
			r.Stmts = append(pre, r.Stmts...)
		}
	})
}

// PlantFurtherNameIsStillAPi forgets that a further name of a value taken down stands below the arm's names.
var PlantFurtherNameIsStillAPi bool

// anyExactable reports some input that can be held exactly: one already in B,
// a language operation's result, or a join one of whose inputs is, the least
// fixed point over the joins.
func (g *bigs) anyExactable(in []V, promotable map[V]bool) bool {
	if g.exact == nil {
		g.exact = map[V]bool{}
		for _, s := range g.ariths {
			if langOp(s) {
				g.exact[g.r(s.Res[0])] = true
			}
		}
		for _, s := range g.bitops {
			g.exact[g.r(s.Res[0])] = true
		}
		for grew := true; grew; {
			grew = false
			for _, j := range g.joins {
				if g.exact[g.r(j.v)] {
					continue
				}
				for _, u := range j.in {
					if g.exact[g.r(u)] || g.isB(u) {
						g.exact[g.r(j.v)], grew = true, true
						break
					}
				}
			}
		}
	}
	for _, u := range in {
		if g.isB(u) || g.exact[g.r(u)] {
			return true
		}
	}
	return false
}

// ofTwoWords is a join in neither word whose every input is in one: −2^63 ≤ m − 1 in the signed and n − 1 < 2^64 in the unsigned, the choice between them in ℤ alone, by S ↪ ℤ and U ↪ ℤ (widen). Each arm there is a word's residue with its set said (exact.go), no operation held
// exactly, and it was taken for a join of a host's results and refused as an unsigned word at an `Int` (tworows-2026-12-22). A host's value of unknown size is in neither, and keeps the join its host's. PlantTwoWordsUnjoined.
// Such a choice may stand in another, or go round a loop: the greatest set of joins each of whose inputs is in a word or is of the set, so one value of unknown size takes out every join it reaches (pastrung-2026-12-28 §5). PlantTwoWordsOneDeep.
func (g *bigs) ofTwoWords(j bigJoin) bool {
	if PlantTwoWordsUnjoined {
		return false
	}
	inU := func(v V) bool { return g.fact(v).v.within(ep{}, u64Max) }
	if g.twos == nil {
		g.twos = map[V]bool{}
		for _, j := range g.joins {
			g.twos[g.r(j.v)] = !g.fits(j.v) && !inU(j.v)
		}
		for fell := true; fell; {
			fell = false
			for _, j := range g.joins {
				if g.twos[g.r(j.v)] && slices.ContainsFunc(j.in, func(u V) bool {
					return !g.fits(u) && !inU(u) && (!g.twos[g.r(u)] || PlantTwoWordsOneDeep)
				}) {
					g.twos[g.r(j.v)], fell = false, true
				}
			}
		}
	}
	return g.twos[g.r(j.v)]
}

// PlantTwoWordsOneDeep has a choice in another be of neither (TestAChoiceOfTwoWordsInAnother).
var PlantTwoWordsOneDeep bool

// PlantTwoWordsUnjoined leaves a choice between a signed word and an unsigned one a word (TestAChoiceOfTwoWordsInAnother).
var PlantTwoWordsUnjoined bool

// PlantJoinOfHostsExact takes a demanded join of host results exact, as
// before: examples/native/sieve-js is then refused on JavaScript
// (TestAJoinOfHostResultsIsNotExact).
var PlantJoinOfHostsExact bool

// bitExact reports a bit operation computed exactly: its result or an
// operand that may be is held so, or the unsigned word's pair has not the operation.
func (g *bigs) bitExact(s *Stmt) bool {
	if g.isB(s.Res[0]) || g.offPair(s) {
		return true
	}
	for _, a := range bitOperands(s) {
		if g.isB(a) {
			return true
		}
	}
	return false
}

// bit is a bit operation on the rung (ADR 0082 item 1: the host operator
// where the host computes the function natively, here its bignum's): the
// operands widened, a shift's count a word, and a result outside B, whose
// fact lies in S, brought back by r, the identity on S.
func (g *bigs) bit(s *Stmt) {
	v := s.Res[0]
	ops := bitOperands(s)
	args := make([]V, 0, len(s.Args))
	for _, a := range ops {
		args = append(args, g.widen(a, "an operand of "+s.Op.String()))
	}
	for _, a := range s.Args[len(ops):] {
		args = append(args, g.word(a, "the count of "+s.Op.String()))
	}
	g.ops++
	op := Stmt{Op: OCall, Name: intRows[rowZ].bits[s.Op], Args: args, Src: s.Src}
	if !g.isB(v) {
		t := g.fresh(core.BigType)
		g.fs[t] = g.fs[v]
		op.Res = []V{t}
		g.stmts = append(g.stmts, op)
		g.back(t, v, g.fs[t].v)
		return
	}
	g.f.Types[v] = core.BigType
	// only the left shift and not leave a bounded set's bit length (ADR
	// 0029): the others' results are no longer than their operands
	if g.fit == "" || g.proven(v) || (s.Op != OShl && s.Op != ONot) {
		op.Res = []V{v}
		g.stmts = append(g.stmts, op)
		return
	}
	t := g.fresh(core.BigType)
	op.Res = []V{t}
	k := g.fresh("int")
	g.stmts = append(g.stmts, op,
		Stmt{Op: OConst, Lit: core.Int(int64(g.bits)), Res: []V{k}},
		Stmt{Op: OCall, Name: g.fit, Args: []V{t, k}, Res: []V{v}})
}

// THE ONE SET IS CHECKED WHERE IT CLAIMS (ADR 0152, amending ADR 0029). A
// declared set above the word is the program's one set, by sign and bit
// length, and it was checked at every operation of the rung; under ADR 0150
// an intermediate no set claims is ℤ's, and checked so it stopped the program
// with its value proven (`x * 3` under a declared S₆₄ on JavaScript). So the
// fit is placed where a value is claimed, and where nothing but the declared
// set bounds one:
//
//  1. at a claim, a value ascribed a declared set above the word (`the`, which
//     a definition's result keeps through inlining, core/reduce.go's
//     ascribeResult): fitClaims;
//  2. at an operation whose result the decision does not bound, its fact not
//     finite, the declared set the only consent to its room: proven is false.
//
// An operation whose result has a finite fact is not fitted: the fact is a
// theorem, it is ℤ's where no set claims it, and where one does the claim's
// fit checks it. The width stays the program's one set (g.bits): ADR 0029's
// set, its places changed.
func (g *bigs) proven(v V) bool {
	if PlantFitEveryOp || int(v) >= len(g.fs) {
		return false
	}
	x := g.fs[v].v
	return !x.bot && x.finite()
}

// fitClaims turns each claim above the word on a value held exactly into its
// fit, before the ascriptions are erased: the(x) with x on the rung, its set
// past the word, becomes g.fit(x, bits).
func (g *bigs) fitClaims() {
	if g.fit == "" {
		return
	}
	g.f.Walk(func(r *Region) {
		var out []Stmt
		for _, s := range r.Stmts {
			if s.Op != OThe || len(s.Args) != 1 || len(s.Res) != 1 || g.f.Types[s.Args[0]] != core.BigType {
				out = append(out, s)
				continue
			}
			lo, hi, ok := core.IntRangeBig(s.Type)
			if !ok || lo.Cmp(big.NewInt(g.tg.Word.Lo)) >= 0 && hi.Cmp(big.NewInt(g.tg.Word.Hi)) <= 0 {
				out = append(out, s)
				continue
			}
			k := g.fresh("int")
			g.f.Types[s.Res[0]] = core.BigType
			out = append(out, Stmt{Op: OConst, Lit: core.Int(int64(g.bits)), Res: []V{k}},
				Stmt{Op: OCall, Name: g.fit, Args: []V{s.Args[0], k}, Res: s.Res, Src: s.Src})
		}
		r.Stmts = out
	})
}

// PlantFitEveryOp fits every operation of the rung again, as before ADR 0152:
// `x * 3 / 4` under a declared S₆₄ then stops on JavaScript
// (TestTheOneSetIsCheckedWhereItClaims).
var PlantFitEveryOp bool

// fresh is a new value of the given type.
func (g *bigs) fresh(ty string) V {
	v := V(len(g.f.Types))
	g.f.Types = append(g.f.Types, ty)
	g.fs = append(g.fs, fact{v: ivTop})
	return v
}

// THE RUNG AS AN INSTANCE OF THE RULES (rows.go): the chain S < ℤ, its choice of ρ already made (solve), a value going up by
// the inclusion (`big-of`, a constant past the word its spine or the host's constant) and down by the retraction (`big-word`,
// its fact stated). The word admits what is held there; ℤ admits every integer, for the language's own operations.

func (g *bigs) held(v V) int {
	if g.isB(v) {
		return upper
	}
	return lower
}

func (g *bigs) setHeld(v V, r int) {} // a value the rung makes is typed by what it is (fresh)

func (g *bigs) admits(v V, r int, s *Stmt) bool {
	if r == lower {
		return !g.isB(v) && !g.offPair(s)
	}
	return langOp(s)
}

// offPair reports s an operation of the lower row's kind that row has not: one over the digits of the unsigned word's pair (PairsLeaving), its
// value a word's or a truth value, where one past the word is held in ℤ itself. A guard's name of such a value may be a word, and where every
// operand is one the operation is the word's (hailstone's keys).
func (g *bigs) offPair(s *Stmt) bool {
	return g.tg.Word.Pair && len(s.Res) == 1 && g.f.exactDemand[s.Res[0]] && langOp(s) && (s.Op.IsCmp() || g.fits(s.Res[0])) &&
		slices.ContainsFunc(s.Args, func(a V) bool { return !g.fits(a) })
}

func (g *bigs) up(v V, where string) V   { return g.widen(v, where) }
func (g *bigs) down(v V, where string) V { return g.word(v, where) }
func (g *bigs) downInto(q, res V)        { g.back(q, res, g.fs[q].v) }
func (g *bigs) upperRow() intRow         { return intRows[rowZ] }

func (g *bigs) call(s *Stmt, name string, args []V) {
	g.ops++
	if s.Op.IsCmp() {
		g.stmts = append(g.stmts, Stmt{Op: OCall, Name: name, Args: args, Res: s.Res, Src: s.Src})
		return
	}
	// AN ARITHMETIC RESULT HELD EXACTLY, fitted to the program's one set where the decision did not bound it (ADR 0152)
	v := s.Res[0]
	g.f.Types[v] = core.BigType
	op := Stmt{Op: OCall, Name: name, Args: args, Res: []V{v}, Src: s.Src}
	if g.fit == "" || g.proven(v) {
		g.stmts = append(g.stmts, op)
		return
	}
	t := g.fresh(core.BigType)
	op.Res = []V{t}
	k := g.fresh("int")
	g.stmts = append(g.stmts, op,
		Stmt{Op: OConst, Lit: core.Int(int64(g.bits)), Res: []V{k}},
		Stmt{Op: OCall, Name: g.fit, Args: []V{t, k}, Res: []V{v}})
}

// PlantOnePassByAnyWord takes the one-pass remainder whatever its divisor is (TestARemainderByAWordOfAnySign).
var PlantOnePassByAnyWord bool

// PlantRemainderUnsaid says nothing of an exact value's remainder by a word (TestGuardsOverTheIntegers).
var PlantRemainderUnsaid bool

// asConstant: A CLOSED TERM HELD EXACTLY IS ITS CONSTANT (ADR 0157): an operation whose fact is one integer is that integer,
// the host's own constant, not an operation computed where it is read (a point of U on a target with an unsigned word or a
// pair is a word's constant, held as the unsigned word or the pair hold it)
func (g *bigs) asConstant(s *Stmt) bool {
	v := s.Res[0]
	if c, ok := pointOf(g.fs[v].v); ok && g.closed && g.isB(v) && langOp(s) && !PlantConstantSpined &&
		!((g.tg.Word.Unsigned || g.tg.Word.Pair) && g.fs[v].v.within(ep{}, u64Max)) {
		g.f.Types[v] = core.BigType
		g.stmts = append(g.stmts, Stmt{Op: OConst, Lit: intLit(c), Res: []V{v}})
		return true
	}
	return false
}

// lowerRing: an arithmetic result in the word, its operands taken down by the retraction; a remainder by a word is a word,
// |a mod b| < |b|, computed on a dividend held exactly
func (g *bigs) lowerRing(s *Stmt) {
	if s.Op == ORem && len(s.Args) == 2 && g.isB(s.Args[0]) && langOp(s) {
		g.ops++
		// a word computed of a value held exactly, with what was proven of it said beside it, as the retraction says it (back): (m - m) % 2^32 is 0 by a relation of m to itself, and
		// after the rung any remainder
		x := g.fs[s.Res[0]].v
		ty := wordType(x)
		// THE ONE-PASS STEP IS OF ITS SET (fit.go): on K(ℕ*) the remainder by a word is proven of a divisor in 1..2²⁸−1, and by any other, (i − k)·(i − k) + 3 whose interval begins below 0, it is the library's
		// remainder of two numerals, back in the word. PlantOnePassByAnyWord.
		if d := g.fs[s.Args[1]].v; !g.tg.HasBig() && g.tg.HoldsZ() && ty != "" && !d.within(ei(1), smallWord) && !PlantOnePassByAnyWord {
			k := g.widen(s.Args[1], "a divisor")
			t := g.fresh(core.BigType)
			g.fs[t] = fact{v: x}
			w := g.fresh("int")
			g.fs[w] = fact{v: x}
			g.stmts = append(g.stmts, Stmt{Op: OCall, Name: "big%", Args: []V{s.Args[0], k}, Res: []V{t}, Src: s.Src})
			g.back(t, w, x)
			g.stmts = append(g.stmts, Stmt{Op: OThe, Name: backName, Type: ty, Args: []V{w}, Res: s.Res})
			return
		}
		if ty == "" || PlantRemainderUnsaid {
			g.stmts = append(g.stmts, Stmt{Op: OCall, Name: "big%-small", Args: s.Args, Res: s.Res, Src: s.Src})
			return
		}
		w := g.fresh("int")
		g.fs[w] = fact{v: x}
		g.stmts = append(g.stmts, Stmt{Op: OCall, Name: "big%-small", Args: s.Args, Res: []V{w}, Src: s.Src}, Stmt{Op: OThe, Name: backName, Type: ty, Args: []V{w}, Res: s.Res})
		return
	}
	if name, ok := g.upperRow().ops[s.Op]; ok && (g.offPair(s) && len(s.Args) == 2 || langOp(s) && g.fits(s.Res[0]) && slices.ContainsFunc(s.Args, g.isB)) {
		g.ops++
		x, t := g.fs[s.Res[0]].v, g.fresh(core.BigType)
		g.fs[t] = fact{v: x}
		var args []V
		for _, a := range s.Args {
			args = append(args, g.widen(a, "an operand"))
		}
		g.stmts = append(g.stmts, Stmt{Op: OCall, Name: name, Args: args, Res: []V{t}, Src: s.Src})
		g.back(t, s.Res[0], x)
		return
	}
	for k, a := range s.Args {
		s.Args[k] = g.word(a, "an operand of a target's own operator")
	}
	g.stmts = append(g.stmts, *s)
	g.carried(&g.stmts[len(g.stmts)-1])
}

// PlantDeadPastTheRung computes a dead operation of what is held exactly, as before (TestADeadOperationThatReadsPastTheWord).
var PlantDeadPastTheRung bool

// never is whether s computes, of a number held exactly, what the facts give no value: an operation no execution comes to.
//
// THAT IT IS NEVER COMPUTED IS KNOWN OF IT TOO, and is carried as what it answers is (carried). The empty set lies in every word, so what such an operation answers was read back into one, and the test that rules its arm out is the host's after the rung:
// 0·n was then any number and what was computed of it refused. It is 0 (pastrung-2026-12-28 §2).
func (g *bigs) never(s *Stmt) bool {
	return len(s.Res) == 1 && s.Name == "" && (s.Op.IsArith() || s.Op.IsBit()) && g.fs[s.Res[0]].v.bot && slices.ContainsFunc(s.Args, g.isB) && !PlantDeadPastTheRung
}

// nothing writes s as 0, held as s's result is.
func (g *bigs) nothing(s *Stmt) {
	v := s.Res[0]
	if !g.isB(v) {
		g.stmts = append(g.stmts, Stmt{Op: OConst, Lit: core.Int(0), Res: []V{v}, Src: s.Src})
		return
	}
	zero := g.fresh("int")
	g.fs[zero] = fact{v: exactIV(0)}
	g.stmts = append(g.stmts, Stmt{Op: OConst, Lit: core.Int(0), Res: []V{zero}})
	if w, last := g.widen(zero, "nothing"), &g.stmts[len(g.stmts)-1]; len(last.Res) == 1 && last.Res[0] == w {
		last.Res = []V{v}
		g.f.Types[v] = core.BigType
		return
	}
	g.err = fmt.Errorf("nothing defines the 0 a dead operation is (ir/big.go)")
}

// PlantRungForgets leaves an operation of the word beside the rung to be proven again of its operands alone (TestWhatIsProvenIsCarriedPastTheRung).
var PlantRungForgets bool

// carried states on an operation that stays in the word what was proven of it, where its operands' own sets do not say it.
//
// WHAT IS KNOWN IS CARRIED, as the ring's demand carries it (demand.go). A fit had by a relation, that v = (m + n) − (c + n) is m − c and so −(v / 5) a word's, is of a term the rung takes apart: v / 5 is then a call answering
// some word, whose least has no negation, and a right program was refused by the decision after the rung, which decides no verdict (ADR 0210; pastrung-2026-12-28).
func (g *bigs) carried(s *Stmt) {
	if PlantRungForgets || !countedOp(s) || s.Lemma || s.Type != "" || s.Held || s.Mode == MTrap || s.Mode == MWrap || s.Mode == MWrapPair {
		return
	}
	in := func(v iv) bool { return v.within(g.sLo, g.sHi) || g.tg.Word.Unsigned && v.within(ep{}, u64Max) }
	x := g.fs[s.Res[0]].v
	if x.bot || !x.finite() || !in(x) {
		return
	}
	of := func(k int) iv { return g.fs[s.Args[k]].v }
	var box iv
	switch s.Op {
	case OAdd:
		box = addIV(of(0), of(1))
	case OSub:
		box = subIV(of(0), of(1))
	case OMul:
		box = mulIV(of(0), of(1))
	case ONeg:
		box = negIV(of(0))
	case ODiv: // of a value two words hold, which the rung leaves to them
		box = divIV(of(0), of(1))
	default:
		return
	}
	if !in(box) || !PlantSquareForgotten && !box.within(x.lo, x.hi) {
		s.Lemma, s.Type = true, rangeText(x)
	}
}

// PlantSquareForgotten carries what was proven of an operation past the rung only where its operands' own sets take it out of the word, as before (TestADivisorsSquareIsKnownPastTheRung).
var PlantSquareForgotten bool

// flows states, of each value that leaves r for a join held in the word, the set proven of the join, where the value's own does not say it.
//
// WHAT FLOWS INTO A JOIN LIES IN ITS SET, by what that set is: it holds every value that comes. So a value handed on is of it where it is handed on, whatever is known of the value elsewhere. In `if n - m >= -1 { n } else { n + m }` of an m from 2^63 up,
// n is at least m - 1 there, by a relation, and the choice a natural; the rung takes m out of the relation, and n, of [-8, 2^63 - 1], was then refused in it (pastrung-2026-12-28 §4).
func (g *bigs) flows(r *Region, t Term, joins []V) {
	if PlantFlowForgotten {
		return
	}
	if r.T == TBranch {
		g.flows(r.Then, t, joins)
		g.flows(r.Else, t, joins)
	}
	if r.T != t {
		return
	}
	for j, a := range r.Args {
		if j >= len(joins) || g.isB(joins[j]) || a < 0 || !holdsAnInteger(g.tg, g.f, a) || !holdsAnInteger(g.tg, g.f, joins[j]) {
			continue
		}
		is, x := g.fs[a].v, g.fs[joins[j]].v
		if is.bot || x.bot || !x.finite() || is.within(x.lo, x.hi) || !x.within(g.sLo, g.sHi) && !(g.tg.Word.Unsigned && x.within(ep{}, u64Max)) {
			continue
		}
		v := g.fresh(g.f.Types[a])
		g.fs[v] = fact{v: x}
		if g.isB(a) {
			g.b[v] = true
		}
		r.Stmts = append(r.Stmts, Stmt{Op: OThe, Name: backName, Type: rangeText(x), Args: []V{a}, Res: []V{v}})
		r.Args[j] = v
	}
}

// PlantFlowForgotten leaves a value handed on what it is known to be alone (TestAnUnseenArmHandsOnTheChoice).
var PlantFlowForgotten bool

func (g *bigs) put(s Stmt) {
	g.carried(&s)
	g.stmts = append(g.stmts, s)
}

func (g *bigs) into(v V, r int, where string) V {
	if r == upper {
		return g.widen(v, where)
	}
	return g.word(v, where)
}

// declares: ℤ the host's big integer type's; the word a word's or the unsigned word's (held as a word by the rung)
func (g *bigs) declares(ty string) (int, bool) {
	switch {
	case g.bigType(ty):
		return upper, true
	case ty == "int" || g.tg.ValueType(ty) == "int" || g.tg.ValueType(ty) == core.U64Type:
		return lower, true
	}
	return 0, false
}

// widen returns v held exactly: v itself when it is in B, otherwise
// `big-of v`, the inclusion S ↪ ℤ, whose premise is that v lies in S.
func (g *bigs) widen(v V, where string) V {
	// the 0 of a slot no constructor of the message has, a constant of a set past the word: small as it is, it is held as the set is
	if v >= 0 && !g.isB(v) && g.f.Types[v] != core.BigType && !PlantWideInTheWords {
		if t := g.tg.ValueType(g.f.Types[v]); t == core.BigType || t == core.U64Type && g.tg.Word.Pair {
			if c := g.fs[v].v; c.finite() && c.lo == c.hi {
				return g.bigConst(c.lo.big())
			}
		}
	}
	// a value whose type is already the host's big integer (a host result
	// declared `big`) needs no inclusion
	if v < 0 || g.isB(v) || !g.integer(v) || g.bigType(g.f.Types[v]) {
		return v
	}
	if of, ok := g.below[g.r(v)]; ok && !PlantGuardKeepsRow { // a guard's name of a value held exactly: that value
		return of
	}
	if !g.fits(v) && g.err == nil && !PlantConstantNotSpined {
		// A CONSTANT PAST THE WORD is a value, not an operation: c, exact in
		// every execution (its fact the point [c, c]), is Horner's form over
		// 10¹⁵ held exactly, (hi·10¹⁵ + lo) with each digit in the word, the
		// spelling the reader gives a literal past int64 (core/read.go,
		// bigLiteral). JavaScript's word is ±(2⁵³ − 1), so S₆₄'s own ends,
		// claimed `∈ Int`, reach here
		if c := g.fs[v].v; c.finite() && c.lo == c.hi {
			if !PlantConstantSpined {
				return g.bigConst(c.lo.big())
			}
			return g.spine(c.lo.big())
		}
	}
	// A VALUE OF U ON A TARGET WHOSE U IS A PAIR (ADR 0151) is widened by the
	// same name, which the pairs pass, running after, reads on the value's
	// digits as ι : U ↪ ℤ, d(h, l) = h·B + l (`pair-bigint`); a closed constant
	// is not one, a value its spine spells above
	if c := g.fs[v].v; !g.fits(v) && g.tg.Word.Pair && c.within(ep{}, u64Max) && !(c.finite() && c.lo == c.hi) &&
		!PlantPairsKeepAll {
		out := g.fresh(core.BigType)
		g.stmts = append(g.stmts, Stmt{Op: OCall, Name: rowConv[[2]int{rowS, rowZ}], Args: []V{v}, Res: []V{out}})
		return out
	}
	// A VALUE OF U IS WIDENED BY ι_U : U ↪ ℤ, the inclusion (assessment-2026-12-04's item 2): the host's bignum from the
	// unsigned word (Go's SetUint64, the JVM's unsigned BigInteger), or K(ℕ*)'s numeral, whose `of` is total on S ∪ U. Only
	// S ↪ ℤ was built, so io.print_int of a hash on Go, and windows' checked squares, were refused here.
	// PlantUNoInclusion refuses it again.
	if c := g.fs[v].v; !g.fits(v) && c.within(ep{}, u64Max) && g.err == nil && !PlantUNoInclusion {
		if _, ok := g.tg.Prims.Get("big-of-u64"); ok || !g.tg.HasBig() || g.tg.BigRepr == "limbs" {
			out := g.fresh(core.BigType)
			g.stmts = append(g.stmts, Stmt{Op: OCall, Name: rowConv[[2]int{rowU, rowZ}], Args: []V{v}, Res: []V{out}})
			return out
		}
	}
	// A VALUE HELD IN A WORD UNDER -checked IS IN THE WORD (Lemma C, checked-2026-11-18): every operation the rung leaves a word
	// is proven, trapped or closed on it, so the premise of S ↪ ℤ holds of what is held, whatever the decision's fact, which
	// it took before ρ chose (a trapped square ⊤). Met with W there it would be the arm's: print_int's arm above the word,
	// reached through a word table's read, is then empty, and widening its value is dead code. Met at the decision instead,
	// before ρ, it took ℤ's choice away (3¹²⁸ printed then trapped, stepfive §(d)(i)). PlantTrapWordUnmet refuses it again.
	if !g.fits(v) && g.err == nil && !(g.trapped() && !PlantTrapWordUnmet) {
		g.err = fmt.Errorf("%s is %s, which is not inside target %s's signed word [%d, %d], and only a "+
			"value in the signed word widens into arbitrary precision (`big-of`); compute it exactly, "+
			"or prove it inside the word", where, termShow(g.fs[v].v), g.tg.Name, g.tg.Word.Lo, g.tg.Word.Hi)
	}
	out := g.fresh(core.BigType)
	w := Stmt{Op: OCall, Name: rowConv[[2]int{rowS, rowZ}], Args: []V{v}, Res: []V{out}}
	// A WIDENING OF A VALUE'S ONLY USE sits immediately after the value, where
	// the term's `(big-of e)` put it. It is pure, so any point between the
	// definition and the use is the same program; this one keeps the emitted
	// order the term pass had.
	if g.uses[v] == 1 {
		for k := len(g.stmts) - 1; k >= 0; k-- {
			if len(g.stmts[k].Res) == 1 && g.stmts[k].Res[0] == v && len(g.stmts[k].Sub) == 0 {
				g.stmts = append(g.stmts[:k+1], append([]Stmt{w}, g.stmts[k+1:]...)...)
				return out
			}
		}
	}
	g.stmts = append(g.stmts, w)
	return out
}

// useCounts is how many times each value is read: as an operand, an exit's
// argument, a branch's condition, or a π's source or bound.
func useCounts(f *Func) map[V]int {
	n := map[V]int{}
	f.Walk(func(r *Region) {
		for _, pi := range r.Pis {
			n[pi.Of]++
			if pi.Other >= 0 {
				n[pi.Other]++
			}
		}
		for _, s := range r.Stmts {
			for _, a := range s.Args {
				n[a]++
			}
		}
		for _, a := range r.Args {
			n[a]++
		}
		if r.T == TBranch {
			n[r.Cond]++
		}
	})
	return n
}

// backName marks the ascription back writes, which the rung's erasure keeps.
const backName = "back"

// wordType is a proven interval inside int64 as a range's type, "" where it is not.
func wordType(x iv) string {
	if x.bot || !x.finite() || !x.lo.big().IsInt64() || !x.hi.big().IsInt64() {
		return ""
	}
	return "int " + x.lo.big().String() + " " + x.hi.big().String()
}

// back is r : ℤ ⇀ S at v, the identity on S, with the FACT that placed it stated
// on the word: proven before the rung was chosen, and lost by an analysis of the
// call after it (the numeral's remainder is a library's function on windows).
func (g *bigs) back(v, out V, x iv) {
	ty := wordType(x)
	if ty == "" || PlantRungOpaque {
		g.stmts = append(g.stmts, Stmt{Op: OCall, Name: rowConv[[2]int{rowZ, rowS}], Args: []V{v}, Res: []V{out}})
		return
	}
	w := g.fresh("int")
	g.fs[w] = fact{v: x}
	g.stmts = append(g.stmts, Stmt{Op: OCall, Name: rowConv[[2]int{rowZ, rowS}], Args: []V{v}, Res: []V{w}},
		Stmt{Op: OThe, Name: backName, Type: ty, Args: []V{w}, Res: []V{out}})
}

// word is the obligation at a position declared in the word, answering the
// value the position receives. A value of B reaches it only where its fact is
// inside the signed word S (ADR 0079 item 4): there it is r(v), the retraction
// ℤ ⇀ S the target realizes as `big-word`, the identity on S, so nothing is
// lost. A value whose fact may leave S is refused: a range above the word is a
// widening, not a refinement (unbounded-rung.md §3), and no narrowing may lose
// an integer. Before the fact was read, `square(n) / 2^40`, proven in
// [0, 2^40], was refused (book finding 28).
func (g *bigs) word(v V, where string) V {
	if v < 0 || !g.isB(v) || g.err != nil {
		return v
	}
	if g.fits(v) && !PlantNarrowRefused {
		if _, ok := g.tg.Prims.Get("big-word"); ok || !g.tg.HasBig() {
			out := g.fresh("int")
			g.fs[out] = fact{v: g.fs[v].v} // r is the identity on S
			g.back(v, out, g.fs[v].v)
			return out
		}
	}
	// AND INTO THE UNSIGNED WORD, ℤ ⇀ U, where the fact is inside it and the target has one: what reads the word asks whether it may be that one (the words pass, by its facts)
	if g.fs[v].v.within(ep{}, u64Max) && g.tg.Word.Unsigned && !PlantNoRetractionOntoU && !PlantNarrowRefused {
		n := rowConv[[2]int{rowZ, rowU}]
		if _, ok := g.tg.Prims.Get(n); ok || !g.tg.HasBig() {
			out := g.fresh("u64")
			g.fs[out] = fact{v: g.fs[v].v}
			w := g.fresh("u64")
			g.fs[w] = fact{v: g.fs[v].v}
			g.stmts = append(g.stmts, Stmt{Op: OCall, Name: n, Args: []V{v}, Res: []V{w}},
				Stmt{Op: OThe, Name: backName, Type: "int " + g.fs[v].v.lo.big().String() + " " + g.fs[v].v.hi.big().String(), Args: []V{w}, Res: []V{out}})
			return out
		}
	}
	g.refuseWord(v, where)
	return v
}

// ringOfTheWord says s is computed modulo the target's word (Fuse, HoldResidues).
//
// AN OPERATION OF THE WORD'S RING STAYS IN THE WORD, and takes the residue of what it reads: the homomorphism is ℤ's onto ℤ/2ⁿ, whatever holds the operand. It was made exact where an operand was held
// exactly, as an operation over ℤ is, and then its result was any integer, its fact still its residue's: `(x | a) mod 2^30` of an x of 98 bits was Number(x | a) & (2^30 - 1) on JavaScript, rounded past
// 2^53, its low bits gone, a wrong answer since ADR 0082 was built there (demand-2026-12-20). PlantWrapMadeExact.
func ringOfTheWord(s *Stmt) bool {
	return s.Mode == MWrap && s.Name == "" && len(s.Res) == 1 && (s.Op.IsArith() || s.Op.IsBit()) && !PlantWrapMadeExact
}

// PlantWrapMadeExact computes an operation of the word's ring exactly where an operand is held so, as before (TestWhatIsAskedIsAnswered).
var PlantWrapMadeExact bool

// residue is a's low bits, as many as the target's word wraps at, a held exactly: a natural of that many, in the word where it holds them and in the unsigned one otherwise.
func (g *bigs) residue(a V) V {
	if !g.isB(a) {
		return a
	}
	top, _ := fromBig(new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(g.tg.WrapWidth)), big.NewInt(1)))
	c, t := g.fresh(core.BigType), g.fresh(core.BigType)
	g.fs[c], g.fs[t] = fact{v: iv{lo: top, hi: top}}, fact{v: iv{hi: top}}
	g.b[c], g.b[t] = true, true
	g.stmts = append(g.stmts, Stmt{Op: OConst, Lit: intLit(top.big()), Res: []V{c}}, Stmt{Op: OCall, Name: intRows[rowZ].bits[OAnd], Args: []V{a, c}, Res: []V{t}})
	g.ops++
	return g.word(t, "an operand")
}

// PlantResidueRetracted takes the residue of a value held exactly for its retraction onto the word, as before (TestTheResidueOfAnIntegerHeldExactly).
var PlantResidueRetracted bool

// PlantNoRetractionOntoU refuses a value of ℤ proven in the unsigned word where one is wanted (TestAnExactValueComesBackIntoTheUnsignedWord).
var PlantNoRetractionOntoU bool

// PlantNarrowRefused refuses every value of B at a word position, its fact
// unread, as before (TestAValueProvenInTheWordComesBackIntoIt).
var PlantNarrowRefused bool

// refuseWord is word's refusal: a value of B at a word position, its fact
// not inside the word.
func (g *bigs) refuseWord(v V, where string) {
	if v < 0 || !g.isB(v) || g.err != nil {
		return
	}
	g.err = fmt.Errorf("%s is held in arbitrary precision, which is WIDER than the word of target %s, %s, "+
		"so on this target it is not an `int` — it is a rung above the host's word (ADR 0026, "+
		"docs/unbounded-rung.md).\n"+
		"  A range above the word is a WIDENING, not a refinement: a value that may leave the machine "+
		"word cannot silently be used where an `int` is required, and this refusal is where that is "+
		"said. Widen the destination, or take the value to a string with `decimal`.",
		where, g.tg.Name, g.tg.Word)
}

// resultUnclaimed reports the j-th result declaring no set: no signature, or
// one whose result is unstated.
func resultUnclaimed(sig *core.Sig, j int) bool {
	if sig == nil {
		return true
	}
	if len(sig.Results) > 0 {
		return j < len(sig.Results) && (sig.Results[j] == "" || sig.Results[j] == "any")
	}
	return j == 0 && (sig.Result == "" || sig.Result == "any")
}

// bitOperands is a bit operation's operands that may be held exactly: a
// shift's count is a word.
func bitOperands(s *Stmt) []V {
	if (s.Op == OShl || s.Op == OShr) && len(s.Args) == 2 {
		return s.Args[:1]
	}
	return s.Args
}

func (g *bigs) rewrite(sig *core.Sig) {
	f := g.f
	for _, p := range f.Params {
		if g.isB(p) && !g.bigType(f.Types[p]) {
			f.Types[p] = core.BigType
		}
	}
	recv := make([]int, len(f.Results))
	for j := range f.Results {
		big := g.bigType(f.Results[j])
		if sig != nil {
			switch {
			case len(sig.Results) > j:
				big = big || g.bigType(sig.Results[j])
			case j == 0 && len(sig.Results) == 0:
				big = big || g.bigType(sig.Result)
			}
		}
		// A RESULT THAT CLAIMS NOTHING (ADR 0062 item 8) is held as its yields
		// are, their join in S ⊑ big (ADR 0079 item 2): exactly when a yield is
		// in B, which a claim above the word upstream consented to. Until then
		// it was a position in the word, and a definition whose result was never
		// claimed was refused for a representation nobody had asked for.
		// A RESULT DECLARED IN U ON A TARGET WHOSE U IS A PAIR is the host's
		// BigInt whatever holds it inside (`pair-bigint`, ADR 0083): a yield
		// held exactly leaves as itself (ADR 0151)
		inU := g.tg.Word.Pair && g.tg.ValueType(f.Results[j]) == core.U64Type && !PlantPairSinks
		if !big && (resultUnclaimed(sig, j) || resultIsZ(sig, j) || inU) {
			for _, args := range ownExits(f.Body, TYield) {
				if j < len(args) && (g.isB(args[j]) || resultIsZ(sig, j) && g.between(args[j])) {
					big = true
				}
			}
		}
		if big {
			f.Results[j] = core.BigType
		}
		for _, args := range ownExits(f.Body, TYield) {
			if j < len(args) && g.exactEps(args[j]) {
				f.Results[j] = "array " + core.BigType
			}
		}
		if big {
			recv[j] = rowZ
		}
	}
	g.region(f.Body, recv)
	g.typeTables()
}

// region rebuilds a region; recv is, for each value its yields or breaks
// hand over, whether the receiver holds it exactly (nil: a word receiver).
func (g *bigs) region(r *Region, recv []int) {
	walk := &rowWalk{stmts: &g.stmts, loops: &g.loopParams, stmt: g.stmt,
		pi: func(v V) {
			if g.isB(v) {
				g.f.Types[v] = core.BigType
			}
		},
		// a value leaving is widened where its receiver is exact, taken back into the word where not (a refusal if it cannot be)
		exit: func(a V, recv []int, j int, what string) V {
			if j < len(recv) && recv[j] == rowZ {
				return g.widen(a, what)
			}
			return g.word(a, what)
		},
		held: g.rowAt,
	}
	walk.region(r, recv)
}

// rowAt is v's row as the rung has it: ℤ's, or the word's.
func (g *bigs) rowAt(v V) int {
	if g.isB(v) {
		return rowZ
	}
	return rowS
}

// PlantWordKeepsStagedRow leaves a join held in a word the type it was staged with (TestALoopThatAnswersAWord).
var PlantWordKeepsStagedRow bool

func (g *bigs) recvOf(res []V) []int {
	out := make([]int, len(res))
	for j, v := range res {
		out[j] = g.rowAt(v)
		switch {
		case out[j] == rowZ:
			g.f.Types[v] = core.BigType
		case g.bigType(g.f.Types[v]) && g.integer(v) && !PlantWordKeepsStagedRow:
			// staged exact, and a word by its facts: `loop x = v { x <= 0 -> x; … }` of naturals answers 0, whose exit was a word and whose own type
			// was not, refused by W5 (goeson-2026-12-20)
			g.f.Types[v] = "int"
		}
	}
	return out
}

// PlantWordOfAWideSet leaves an operation computed in a word the type of a set past it, as before (TestAWordInAWideSet).
var PlantWordOfAWideSet bool

func (g *bigs) stmt(s *Stmt) {
	// WHAT IS COMPUTED IN A WORD IS A WORD, whatever set it was staged in: `if x > 3 { x } else { 2 * k }` of a natural x and a digit k has its arm in ℕ, held exactly, and the product, a word's, was taken for one that is held so already. It was given to the
	// join as it was, and what was printed no host took (naturals-2026-12-26).
	if (s.Op.IsArith() || s.Op.IsBit()) && len(s.Res) == 1 && !g.isB(s.Res[0]) && g.bigType(g.f.Types[s.Res[0]]) && g.integer(s.Res[0]) && !PlantWordOfAWideSet {
		g.f.Types[s.Res[0]] = "int"
	}
	switch {
	case s.Op == OConst && s.Lit != nil && s.Lit.Kind == core.KInt && len(s.Res) == 1 && g.isB(s.Res[0]) && !g.fits(s.Res[0]) && !PlantConstantSpined:
		// the constant held exactly is the host's own constant (ADR 0157)
		g.f.Types[s.Res[0]] = core.BigType
		g.stmts = append(g.stmts, *s)
	case s.Op == OConst && s.Lit != nil && s.Lit.Kind == core.KInt && len(s.Res) == 1 && g.isB(s.Res[0]) && !g.fits(s.Res[0]):
		// the constant held exactly is its spine, defining its own value
		v := s.Res[0]
		sp := g.spine(big.NewInt(s.Lit.Int))
		last := &g.stmts[len(g.stmts)-1]
		if len(last.Res) == 1 && last.Res[0] == sp {
			last.Res = []V{v}
			g.f.Types[v] = core.BigType
			g.fs[v] = g.fs[sp]
			return
		}
		g.err = fmt.Errorf("a constant held exactly, %d, has no spine defining it (ir/big.go)", s.Lit.Int)
	case g.never(s):
		g.nothing(s)
	case ringOfTheWord(s):
		for j, a := range s.Args {
			if s.Op == OShl && j == 1 {
				s.Args[j] = g.word(a, "a shift count")
				continue
			}
			s.Args[j] = g.residue(a)
		}
		g.stmts = append(g.stmts, *s)
	case s.Op.IsBit() && s.Name == "" && len(s.Res) == 1 && g.bitExact(s):
		g.bit(s)
	case s.Op.IsBit():
		for k, a := range s.Args {
			s.Args[k] = g.word(a, "an operand of "+s.Op.String())
		}
		for _, v := range s.Res {
			if g.isB(v) {
				g.refuseWord(v, "the result of "+s.Op.String())
			}
		}
		g.stmts = append(g.stmts, *s)
	case s.Op.IsArith() && s.Name == "" && len(s.Res) == 1:
		// §6's RING RULE, once (rows.go): in ℤ the row's operation, in the word the retraction (lowerRing); a closed term its
		// constant (asConstant)
		ring(g, s)
	case s.Op.IsCmp() && s.Name == "" && len(s.Args) == 2:
		// §6's ORDER RULE, once (rows.go): the word where neither is held in ℤ, else ℤ
		if order(g, s) {
			return
		}
		s.Args[0] = g.word(s.Args[0], "an operand of "+s.Op.String())
		s.Args[1] = g.word(s.Args[1], "an operand of "+s.Op.String())
		g.stmts = append(g.stmts, *s)
	case s.Op == OCall && s.Name == "u64-of" && len(s.Args) == 1 && len(s.Res) == 1 && g.isB(s.Args[0]) && !PlantResidueRetracted:
		// THE RESIDUE OF A VALUE HELD EXACTLY IS ITS LOW 64 BITS, x & (2⁶⁴ − 1), and not its retraction: r is of the word alone, and a sum fused under `mod 2^64` whose operand is
		// held exactly is computed exactly, so it is any integer, whatever its mode says of its window. Retracted, (v + q) mod 2^64 lost its top bit on windows, and on Go was what
		// math/big calls undefined (wrapbig-2026-12-14).
		c, t := g.fresh(core.BigType), s.Res[0]
		g.fs[c] = fact{v: iv{lo: u64Max, hi: u64Max}}
		if !g.isB(t) {
			t = g.fresh(core.BigType)
			g.fs[t] = fact{v: iv{hi: u64Max}}
		} else {
			g.f.Types[t] = core.BigType
		}
		g.stmts = append(g.stmts, Stmt{Op: OConst, Lit: intLit(u64Max.big()), Res: []V{c}},
			Stmt{Op: OCall, Name: "big&", Args: []V{s.Args[0], c}, Res: []V{t}, Src: s.Src})
		if t != s.Res[0] {
			g.stmts = append(g.stmts, Stmt{Op: OCall, Name: rowConv[[2]int{rowZ, rowU}], Args: []V{t}, Res: s.Res, Src: s.Src})
		}
		g.ops++
	case s.Op == OCall:
		p := heldInMessages(g.tg, g.tg.Prims.At(s.Name))
		for j, a := range s.Args {
			// A STATEMENT'S TEMPLATE READS ITS ARGUMENTS as an expression's
			// does, so its word parameter demands the word too: skipped, a big
			// value reached Go's `fmt.Println(${n})` and was refused by W5 in
			// the verifier's words (book finding 3)
			if j >= len(p.Args) || (p.Kind == "stmt" && PlantStmtArgsUnasked) {
				continue
			}
			// RENDERING IS ℤ's AT EVERY SORT (ADR 0095): on a target with no
			// bignum, `decimal` is realized per representation, the limb
			// library's render on a value held exactly (LowerLimbs) and the
			// word's digit loop elsewhere (its stated term), so its argument
			// keeps the representation its facts gave it.
			if s.Name == "decimal" && !g.tg.HasBig() {
				continue
			}
			// AND ON A HOST WITH ONE, a value its facts keep in the word is
			// rendered by the host's own integer formatting, `decimal-word`
			// (integers-boundary §3): no widening paid to print a word
			if s.Name == "decimal" && !g.isB(a) && g.integer(a) && !PlantDecimalAlwaysBig && !PlantDecimalOneWord && !g.fits(a) && g.fs[a].v.within(ep{}, u64Max) && g.tg.DecimalAtU() != "" {
				s.Name = g.tg.DecimalAtU() // the unsigned word's, the words pass holding its argument there
				continue
			}
			if s.Name == "decimal" && !g.isB(a) && g.integer(a) && g.tg.ValueType(g.f.Types[a]) == "int" && !PlantDecimalAlwaysBig {
				if n, ok := decimalWord(g.tg); ok {
					s.Name = n
					s.Args[j] = g.word(a, "the argument of decimal")
					continue
				}
			}
			what := fmt.Sprintf("argument %d of %s", j+1, core.ShowName(s.Name))
			switch ty := p.Args[j]; {
			// A VALUE OF U AT A HOST'S PARAMETER OF ANY TYPE, on a target whose U
			// is a pair, is its decimal string, `pair-box` on the digits (ADR
			// 0083): held exactly it is the same string, `big-box`, since a
			// representation changes no value (ADR 0083's L1; ADR 0151)
			case g.boxedAtAny(a) && atAny(p, j):
				s.Args[j] = g.box(a)
			default:
				// §6's DECLARED POSITION, once (rows.go)
				s.Args[j] = declared(g, a, ty, what)
			}
		}
		for _, v := range s.Res {
			if g.isB(v) {
				g.f.Types[v] = core.BigType
			}
		}
		g.stmts = append(g.stmts, *s)
	case s.Op == OThe:
		if len(s.Res) == 1 && g.isB(s.Res[0]) {
			g.f.Types[s.Res[0]] = core.BigType
		}
		g.stmts = append(g.stmts, *s)
	case s.Op == OIf:
		recv := g.recvOf(s.Res)
		for _, sub := range s.Sub {
			g.flows(sub, TYield, s.Res)
		}
		g.stmts = append(g.stmts, *s)
		for _, sub := range s.Sub {
			g.region(sub, recv)
		}
	case s.Op == OLoop:
		body := s.Sub[0]
		for j, a := range s.Args {
			if j < len(body.Params) {
				s.Args[j] = received(g, a, body.Params[j], "a loop's initial value")
			}
		}
		for _, p := range body.Params {
			if g.isB(p) {
				g.f.Types[p] = core.BigType
			}
		}
		recv := g.recvOf(s.Res)
		g.flows(body, TBreak, s.Res)
		g.flows(body, TContinue, body.Params)
		g.stmts = append(g.stmts, *s)
		g.loopParams = append(g.loopParams, body.Params)
		g.region(body, recv)
		g.loopParams = g.loopParams[:len(g.loopParams)-1]
	case (s.Op == OSet || s.Op == OIndex || s.Op == OArray || s.Op == OTabulate || s.Op == OInsert || s.Op == ORead || s.Op == OMap) && g.exactTable(s):
		g.tableStmt(s)
	case s.Op == OGlobal && len(s.Res) == 1 && g.exactEps(s.Res[0]):
		g.globalInZ(s)
	default:
		// Every other position is the word's: an index, a stored value, a size,
		// a key, a table's element.
		for k, a := range s.Args {
			switch {
			case s.Op == OArray && len(s.Res) == 1 && g.lists[s.Res[0]]:
				s.Args[k] = g.entryOfList(a, k)
			case g.integer(a):
				s.Args[k] = g.word(a, "an operand of "+s.Op.String())
			}
		}
		g.stmts = append(g.stmts, *s)
		for _, sub := range s.Sub {
			g.region(sub, nil)
		}
	}
}

// exactEps says t is a table whose elements are held exactly.
func (g *bigs) exactEps(t V) bool {
	e := g.tables.eps(t)
	return e >= 0 && g.isB(e)
}

// exactTable says s puts into, or reads, a table whose elements are held exactly.
func (g *bigs) exactTable(s *Stmt) bool {
	e, _, _ := g.tables.elements(s)
	return e >= 0 && g.isB(e)
}

// tableStmt is a statement of such a table: the index and the size the word's, what is put
// there widened, and what is read held exactly.
func (g *bigs) tableStmt(s *Stmt) {
	switch s.Op {
	case OSet:
		s.Args[1] = g.word(s.Args[1], "an index")
		s.Args[2] = g.widen(s.Args[2], "a stored value")
	case OIndex:
		s.Args[1] = g.word(s.Args[1], "an index")
		g.f.Types[s.Res[0]] = core.BigType
	case OInsert:
		s.Args[1] = g.word(s.Args[1], "a key")
		s.Args[2] = g.widen(s.Args[2], "an inserted value")
	case ORead:
		s.Args[1] = g.word(s.Args[1], "a key")
		g.f.Types[s.Res[1]] = core.BigType
	case OMap:
		for k := 0; k+1 < len(s.Args); k += 2 {
			s.Args[k] = g.word(s.Args[k], "a key")
			s.Args[k+1] = g.widen(s.Args[k+1], "a map's value")
		}
	case OArray:
		for k, a := range s.Args {
			if g.lists[s.Res[0]] {
				s.Args[k] = g.entryOfList(a, k)
				continue
			}
			s.Args[k] = g.widen(a, "a table's element")
		}
	case OTabulate:
		for k, a := range s.Args {
			s.Args[k] = g.word(a, "a table's size")
		}
		g.stmts = append(g.stmts, *s)
		g.region(s.Sub[0], []int{rowZ})
		return
	}
	g.stmts = append(g.stmts, *s)
}

// boxedAtAny says a value held exactly is one of U on a target whose U is a pair, which at a host's any is its decimal string.
func (g *bigs) boxedAtAny(a V) bool {
	return g.isB(a) && g.tg.Word.Pair && !PlantPairSinks && g.fs[a].v.within(ep{}, u64Max)
}

// entryOfList is entry k of a variadic call's list at any.
func (g *bigs) entryOfList(a V, k int) V {
	if g.boxedAtAny(a) {
		return g.box(a)
	}
	return declared(g, a, "any", fmt.Sprintf("entry %d of a list", k+1))
}

func (g *bigs) box(a V) V {
	box := g.fresh(g.tg.Prims.At("big-box").Result)
	g.stmts = append(g.stmts, Stmt{Op: OCall, Name: "big-box", Args: []V{a}, Res: []V{box}})
	return box
}

// globalInZ is a table of constants whose class is held exactly: the same integers, each widened into ℤ, in a table made where it is read (ztable.go,
// classesOf). Static data is the word class's layout, made never and released never; a table of ℤ is owned, so it is made, as a literal past the word is.
func (g *bigs) globalInZ(s *Stmt) {
	xs, _ := GlobalInts(s)
	args := make([]V, len(xs))
	for k, x := range xs {
		c := g.fresh("int")
		g.fs[c] = fact{v: pointIV(x)}
		g.stmts = append(g.stmts, Stmt{Op: OConst, Lit: intLit(x), Res: []V{c}})
		args[k] = g.widen(c, "a table's element") // a word's constant into ℤ, as a literal's element is: big-of, or a numeral in read-only data
	}
	g.stmts = append(g.stmts, Stmt{Op: OArray, Args: args, Res: s.Res})
}

// typeTables gives each table of a class held exactly its type, ρ position by position.
func (g *bigs) typeTables() {
	if g.tables == nil {
		return
	}
	for v := range g.tables.parent {
		if e := g.tables.eps(V(v)); e >= 0 && g.isB(e) {
			if k, _, ok := core.MapTypes(g.f.Types[v]); ok {
				g.f.Types[v] = "map " + k + " " + core.BigType
			} else if strings.HasPrefix(g.f.Types[v], "buffer ") {
				g.f.Types[v] = "buffer " + core.BigType
			} else {
				g.f.Types[v] = "array " + core.BigType
			}
		}
	}
	// a table of tables whose rows are held exactly is a table of them (ztable.go, rowsOf)
	for v := range g.tables.parent {
		if r := g.tables.rowsOf(V(v)); r >= 0 && g.exactEps(r) {
			if strings.HasPrefix(g.f.Types[v], "buffer ") {
				g.f.Types[v] = "buffer array " + core.BigType
			} else {
				g.f.Types[v] = "array array " + core.BigType
			}
		}
	}
}

// stripPis removes the π-parameters of a comparison computed exactly. A π
// names an operand of an IR comparison on one arm (spec §6), and a comparison
// that became a call to `big<` is not one. Each is renamed to its source,
// which is the same integer.
func (g *bigs) stripPis() {
	ren := map[V]V{}
	g.f.Walk(func(r *Region) {
		out := r.Pis[:0]
		for _, pi := range r.Pis {
			if g.isB(pi.Of) || g.isB(pi.Other) {
				ren[pi.V] = pi.Of
				continue
			}
			out = append(out, pi)
		}
		r.Pis = out
	})
	g.f.rename(ren)
}

// BigOps counts the operations f computes exactly, as the note reports them.
func BigOps(f *Func) int {
	n := 0
	f.Walk(func(r *Region) {
		for _, s := range r.Stmts {
			if s.Op != OCall {
				continue
			}
			for _, name := range intRows[rowZ].ops {
				if s.Name == name || s.Name == name+"!" {
					n++
					goto next
				}
			}
			if s.Name == "big%-small" {
				n++
			}
		next:
		}
	})
	return n
}

// PlantStmtArgsUnasked skips a statement primitive's arguments, as before: a
// big value then reaches a word parameter, refused only by W5
// (TestABigValueAtAWordParameterIsRefusedInTheProgramsTerms).
var PlantStmtArgsUnasked bool

// PlantBoundedAboveTheWordIsTheWord holds an entry point's parameter in the
// unsigned word's pair on JavaScript, as before: `wide(n ∈ 0..2^63-1)` is then
// refused there again (TestIntIsTheIntegersAtTheBoundary).
var PlantBoundedAboveTheWordIsTheWord bool

// resultIsZ reports the j-th result declared `Int`, ℤ: no bound, so held as
// its yields are, in the word where they are (integers-boundary §2), as an
// unclaimed result is.
func resultIsZ(sig *core.Sig, j int) bool {
	if sig == nil || emit.PlantEntryIntIsTheWord {
		return false
	}
	if len(sig.Results) > 0 {
		return j < len(sig.Results) && sig.Results[j] == "int"
	}
	return j == 0 && sig.Result == "int"
}

// PlantResultIntIsTheWord leaves a result declared `Int` undemanded, as before
// ADR 0147: finding 27's product, in the unsigned word, is then refused at its
// declared `Int` on JavaScript (TestIntIsTheIntegersAtTheBoundary).
var PlantResultIntIsTheWord bool

// PlantDecimalAlwaysBig renders every value through the host's big integer, a
// word widened first, as before integers-boundary: correct, and a widening per
// print (TestIntIsTheIntegersAtTheBoundary's emitted text).
var PlantDecimalAlwaysBig bool

// decimalWord is the target's rendering of a word: the later realization it states for `decimal` whose parameter is the word
// (`realize decimal = go.decimal, go.decimal_word`, ADR 0226), or, on one that states none, `decimal-word` by its spelling.
func decimalWord(tg *emit.Target) (string, bool) {
	if names, _, ok := tg.RealizedNames("decimal"); ok {
		for _, n := range names[1:] {
			if q := tg.Prims.At(n); len(q.Args) == 1 && tg.ValueType(q.Args[0]) == "int" {
				return n, true
			}
		}
		return "", false
	}
	if _, ok := tg.Prims.Get("decimal-word"); ok {
		return "decimal-word", true
	}
	for n := range tg.Prims.All() {
		if strings.HasSuffix(n, ".decimal-word") {
			return n, true
		}
	}
	return "", false
}

// PlantDecimalOneWord renders a value of the unsigned word as any past the signed one is (TestAnUnsignedWordIsRendered).
var PlantDecimalOneWord bool

// spine is the constant c held exactly, Horner's form over 10¹⁵: c's digits
// d_k … d_0 in that base (truncated, so each has c's sign), each a word
// constant widened by big-of, folded as ((d_k·B + d_{k−1})·B + …) + d_0.
func (g *bigs) spine(c *big.Int) V {
	base := big.NewInt(1000000000000000)
	var digits []int64
	for v := new(big.Int).Set(c); v.Sign() != 0; {
		q, r := new(big.Int).QuoRem(v, base, new(big.Int))
		digits = append(digits, r.Int64())
		v = q
	}
	if len(digits) == 0 {
		digits = []int64{0}
	}
	konst := func(k int64) V {
		w := g.fresh(fmt.Sprintf("int %d %d", k, k))
		g.fs[w] = fact{v: exactIV(k)}
		g.stmts = append(g.stmts, Stmt{Op: OConst, Lit: core.Int(k), Res: []V{w}})
		out := g.fresh(core.BigType)
		g.fs[out] = fact{v: exactIV(k)}
		g.stmts = append(g.stmts, Stmt{Op: OCall, Name: rowConv[[2]int{rowS, rowZ}], Args: []V{w}, Res: []V{out}})
		return out
	}
	acc := konst(digits[len(digits)-1])
	for i := len(digits) - 2; i >= 0; i-- {
		b := konst(base.Int64())
		p := g.fresh(core.BigType)
		g.stmts = append(g.stmts, Stmt{Op: OCall, Name: "big*", Args: []V{acc, b}, Res: []V{p}})
		d := konst(digits[i])
		s := g.fresh(core.BigType)
		g.stmts = append(g.stmts, Stmt{Op: OCall, Name: "big+", Args: []V{p, d}, Res: []V{s}})
		acc = s
	}
	if e, ok := fromBig(c); ok {
		g.fs[acc] = fact{v: rangeE(e, e)}
	}
	return acc
}

// PlantConstantInTheWord leaves a constant outside S a word, as before ADR
// 0156: on JavaScript `console.log(4611686018427387904)` prints
// 4611686018427388000 (TestAConstantOutsideTheWordIsHeldExactly).
var PlantConstantInTheWord bool

// PlantConstantNotSpined refuses a constant past the word where it is widened,
// as before: S₆₄'s ends claimed `∈ Int` are then refused on JavaScript
// (TestAConstantPastTheWordIsHeldExactly).
var PlantConstantNotSpined bool

// trapped says f holds a trap: it was decided under -checked, so Lemma C holds of what stays a word.
func (g *bigs) trapped() bool {
	found := false
	g.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			found = found || r.Stmts[i].Mode == MTrap
		}
	})
	return found
}

// PlantTrapWordUnmet refuses to widen a word-held value whose decided fact leaves the word under -checked, as before
// (TestCheckedStopsOnEveryTarget's windows cases).
var PlantTrapWordUnmet bool
