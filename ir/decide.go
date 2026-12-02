package ir

import (
	"fmt"
	"math/big"

	"oroboros/core"
	"oroboros/emit"
)

// THE DECISION (spec §7, item 2 of the step from IR_A to IR_P): every counted
// integer operation is proven inside its representation, or it is not, and
// that decides both whether the program is legal and each operation's mode.
//
// The population is the term analysis's (`record` in emit/interval.go),
// measured equal on every function of the corpus (irstep4b-2026-09-26):
//   - `add`, `sub`, `mul` and `neg` in the language, proven inside the
//     target's signed word W;
//   - `u64+`, `u64-` and `u64*`, proven inside U = [0, 2⁶⁴);
//   - not a host operation lowering promoted, which is the host's where it is
//     not ℤ's, and legal either way; not a value only an `assume` reads.
//
// The rule (ADR 0019, ADR 0026): an operation proven inside its set is exact.
// One that is not is REFUSED, unless the build asked for the trap
// (`-checked`), when it is `trap` where the primitive declares a checked form.
// An unproven operation whose primitive declares none stays exact under
// `-checked`: that is what the term selection did (it renamed only to a
// declared `Checked`), and the IR keeps it rather than change which programs
// compile in the same step that moves the decision.

// Legality is the decision's report.
type Legality struct {
	Ops, Proven int
	// TermCounted: a term's statements (FromTerm) counted, each unproven, trapped or closed rather than proven: after the double
	// word's expansion, a theory not proven where it is inlined (ExpandDouble)
	TermCounted int
	Unproven    []string // "prim [lo, hi] in source", the refusal's lines
	// Outside: an unproven operation IS bounded, only not by this target's
	// word, so declaring the range is the answer (ADR 0026).
	Outside bool
	// InU: an unproven operation's interval lies in U, which the unsigned word
	// would hold (wordsel.go): the pipeline selects words and decides again.
	InU     bool
	Trapped int // operations given `trap`
	// Untrapped: under -checked, an unproven operation the target has no
	// checked form for, the refusal's lines (CheckedRefusal).
	Untrapped []string
	// Closed: under -checked, an unproven operation closed on the word
	// (Lemma C), in W because every operation before it is proven or
	// trapped: no proof of its own, and no trap needed.
	Closed int
	// Loops and Halts: the loops, and those size-change termination proves
	// (sct.go). A count, not a refusal: termination is reported, as the term
	// analysis reported it.
	Loops, Halts int
	// Sizes and SizeUnproven: the tables a function allocates (`build`,
	// `tabulate`), and those whose size is not proven in [0, max-len_T], the
	// domain of allocation (tables.md §2.3.1): below 0 on either end's side.
	Sizes        int
	SizeUnproven []string
}

// Decide analyses f, writes each counted operation's mode, and reports. With
// checked false an unproven operation keeps `exact`, and the program is to be
// refused (Refusal).
func Decide(tg *emit.Target, f *Func, checked bool) *Legality {
	rep := &Legality{}
	a := runAnalysis(tg, f) // analysismemo.go
	fs := a.fs
	f.facts = fs
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OLoop {
				rep.Loops++
				if h, seen := a.halts[s]; !seen || h {
					rep.Halts++ // an unevaluated loop is never entered
				}
			}
		}
	})
	// THE SIZE OF AN ALLOCATION is in [0, max-len_T]: a table's length is
	// exactly its size, and a target realizes lengths up to max-len (Java's
	// `new T[n]` takes an int, so 2³¹ − 1). Measured here, per end.
	maxLen := ei(tg.MaxLenOf())
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if (s.Op != OBuild && s.Op != OTabulate && s.Op != ONew) || len(s.Args) == 0 {
				continue
			}
			rep.Sizes++
			n := fs[s.Args[0]].v
			switch {
			case n.bot || n.within(ep{}, maxLen):
			default:
				ends := ""
				if n.nlo || n.lo.sign() < 0 {
					ends += " below 0"
				}
				if n.phi || maxLen.lt(n.hi) {
					ends += " above max-len"
				}
				rep.SizeUnproven = append(rep.SizeUnproven, fmt.Sprintf("%s size %s:%s", s.Op, termShow(n), ends))
			}
		}
	})
	spec := specOnly(f)
	wLo, wHi := ei(tg.Word.Lo), ei(tg.Word.Hi)
	dbl := Doubles(f)
	inOrder(f, func(s *Stmt) {
		if len(s.Res) != 1 || spec[s.Res[0]] || s.Mode == MWrap || s.Mode == MWrapPair {
			return // a fused operation is read only through its `mod` (Fuse)
		}
		// ADR 0082'S OPERATIONS ARE COUNTED LIKE `+`: each result proven in the
		// word. On a word [−2ᵏ, 2ᵏ) the Boolean ones cannot leave it, and are
		// proven at no cost; JavaScript's word is symmetric, ±(2⁵³−1), and
		// `~(2⁵³−1)` is −2⁵³ (integers.md §0b).
		// A REALIZED OPERATION (ADR 0089) is counted where it stood, as the
		// program's, with the mode its first decision gave it: legality is a
		// statement about the program, decided before ι is applied.
		if s.Op == OThe && s.Realized {
			rep.Ops++
			switch s.Mode {
			case MExact:
				rep.Proven++
			case MTrap:
				rep.Trapped++
			}
			return
		}
		// `/` IS COUNTED LIKE `+` (plan item 8): |a / b| ≤ |a| for b ≠ 0, with
		// equality iff |b| = 1, so its quotient leaves the word exactly at
		// −2⁶³ / −1, which nothing decided: Go and the JVM answered −2⁶³ and x86
		// trapped. `%` cannot leave it (|a rem b| < |b|), and is not counted.
		arith := (s.Op == OAdd || s.Op == OSub || s.Op == OMul || s.Op == OPow || s.Op == ONeg || s.Op == ODiv && !PlantQuotientFault || s.Op.IsBit()) && s.Name == ""
		word := s.Op == OCall && (s.Name == "u64+" || s.Name == "u64-" || s.Name == "u64*")
		if !arith && !word {
			return
		}
		// THE PROGRAM'S OPERATION AS PROVEN BEFORE AN EXPANSION (Held): the theory's digits have no relation to the
		// program's term (lo + (hi − lo) / 2 is proven by relating its quotient to hi − lo, which no digit is)
		if s.Held && !PlantExpansionRedecided {
			rep.Ops++
			// ITS VERDICT, a proof or, under -checked, a trap (ADR 0210): a trapped operation keeps its trap
			if s.Mode == MTrap && !PlantHeldTrapProven {
				rep.Trapped++
				return
			}
			rep.Proven++
			if arith {
				s.Mode = MExact
			}
			return
		}
		v := fs[s.Res[0]].v
		proven := v.within(wLo, wHi)
		if word {
			proven = tg.Word.Unsigned && v.within(ep{}, u64Max)
		}
		// A READING-BACK OF THE DOUBLE WORD into the unsigned word (ADR 0105):
		// its result is held in U where the target realizes U, and is ℤ's there
		if !proven && tg.Word.Unsigned && v.within(ep{}, u64Max) && s.Mode != MDouble {
			for _, a := range s.Args {
				if dbl[a] {
					proven = true
				}
			}
		}
		// AN INTERMEDIATE IN THE DOUBLE WORD (ADR 0103, 0105) is proven where its
		// fact lies in one of i128's readings, (−2¹²⁷, 2¹²⁷) or [0, 2¹²⁸); it
		// keeps its mode, which says where it is computed.
		if s.Mode == MDouble {
			rep.Ops++
			if inDouble(v) || PlantDoubleUnbounded {
				rep.Proven++
				return
			}
			rep.Unproven = append(rep.Unproven, unprovenLine(s, v))
			rep.Untrapped = append(rep.Untrapped, unprovenLine(s, v))
			return
		}
		// A TERM'S OWN OPERATION is the target's, counted only where it is not
		// proven: then it is an obligation of the program at the site, as `/`'s
		// `0 − a` at −2⁶³ is.
		if proven && s.FromTerm {
			if arith {
				s.Mode = MExact
			}
			return
		}
		// AND A TERM'S CLOSED OPERATION, by Lemma C below: in W given the traps,
		// so no obligation of the program either (the terms of Go's checked
		// forms take a trapped result's ⊕, templates-2026-11-26)
		if s.FromTerm && arith && checked && closedOnWord(tg.Word, s.Op) && !PlantTermClosedCounted {
			inW := true
			for _, a := range s.Args {
				if av := fs[a].v; !av.within(wLo, wHi) && tg.Word.Unsigned && av.within(ep{}, u64Max) {
					inW = false
				}
			}
			if inW {
				s.Mode = MExact
				return
			}
		}
		rep.Ops++
		if s.FromTerm {
			rep.TermCounted++
		}
		if proven {
			rep.Proven++
			if arith {
				s.Mode = MExact
			}
			return
		}
		// LEMMA C, UNDER -checked: an operation closed on the word W needs no
		// trap. By induction on the program, when every counted operation is
		// proven, trapped or closed, every value held in the word is in W at
		// run time, whatever its interval says (the interval does not narrow a
		// trap's result to W). So a closed operation of word operands is in W.
		// An operand held in U, a fact inside U beyond W, is no W operand.
		if arith && checked && closedOnWord(tg.Word, s.Op) {
			inW := true
			for _, a := range s.Args {
				if av := fs[a].v; !av.within(wLo, wHi) && tg.Word.Unsigned && av.within(ep{}, u64Max) {
					inW = false
				}
			}
			if inW {
				rep.Closed++ // not a proof: in W given the traps
				s.Mode = MExact
				return
			}
		}
		rep.Unproven = append(rep.Unproven, unprovenLine(s, v))
		if v.finite() {
			rep.Outside = true
		}
		if tg.Word.Unsigned && v.within(ep{}, u64Max) {
			rep.InU = true
		}
		if arith && checked {
			// a term's operation has no source of its own: its checked form is
			// the language's operation's (a power's products, pow.go)
			name := srcName(s)
			if _, ok := tg.Prims[name]; !ok && s.FromTerm {
				if ln := opLanguageName(s.Op); ln != "" {
					name = ln
				}
			}
			if prim, ok := tg.Prims[name]; ok && prim.Checked != "" && !PlantNoCheckedForm {
				s.Mode = MTrap
				rep.Trapped++
				return
			}
		}
		rep.Untrapped = append(rep.Untrapped, unprovenLine(s, v))
	})
	// and those an expansion took out, counted where they stood
	rep.Ops += f.taken
	rep.Proven += f.taken
	return rep
}

// PlantHeldTrapProven reads a Held operation's trap as a proof, so its mode becomes exact: a -checked sum beside the double word
// loses its trap once the function is expanded (TestBlochsMidpointIsProven).
var PlantHeldTrapProven bool

// PlantExpansionRedecided decides the program's operations again after the double word's expansion, as before: Bloch's
// midpoint without lo <= hi is refused on Go (TestBlochsMidpointIsProven).
var PlantExpansionRedecided bool

// inOrder visits f's statements in PROGRAM ORDER, depth first: a statement's
// nested regions before the statement after it, a branch's two arms after its
// region's statements. A refusal lists its first lines, so they are the first
// in the source, as the term analysis listed them.
func inOrder(f *Func, visit func(s *Stmt)) {
	var walk func(r *Region)
	walk = func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, sub := range s.Sub {
				walk(sub)
			}
			visit(s)
		}
		if r.T == TBranch {
			walk(r.Then)
			walk(r.Else)
		}
	}
	walk(f.Body)
}

// PlantQuotientFault restores the bug as it shipped: `/` not counted, so
// −2⁶³ / −1 is decided by nothing (TestAQuotientOutsideTheWordIsRefused).
var PlantQuotientFault bool

// Refusal is the error that refuses the program, naming it `what`, or nil
// when every counted operation is proven (ADR 0019).
func (l *Legality) Refusal(what string, tg *emit.Target) error {
	if l.Proven == l.Ops {
		return nil
	}
	return fmt.Errorf("%s", emit.UnboundedText(what, l.Ops, l.Proven, tg, l.Outside, l.Unproven))
}

// CheckedRefusal is the error that refuses a program built with -checked, or
// nil when every counted operation is proven or trapped. An operation neither
// is printed as it would be if proven, so it can leave the word unnoticed: the
// flag that promises a stop answered 3 << 69 as 0 on Go and 3 · 2⁶⁹ on
// JavaScript, and 3^128 as 1.18 · 10⁶¹ there (the book's finding 93). Not
// refused is not proven, and not trapped either.
func (l *Legality) CheckedRefusal(what string, tg *emit.Target) error {
	if PlantUntrappedAccepted || l.Proven+l.Trapped+l.Closed == l.Ops {
		return nil
	}
	n := l.Ops - l.Proven - l.Trapped - l.Closed
	msg := fmt.Sprintf("%s: under -checked, %d of %d integer operation(s) are neither proven nor trapped: "+
		"target %s has no checked form for them", what, n, l.Ops, tg.Name)
	for i, u := range l.Untrapped {
		if i == 3 {
			msg += fmt.Sprintf("\n  … and %d more", len(l.Untrapped)-3)
			break
		}
		msg += "\n  * " + u
	}
	return fmt.Errorf("%s", msg)
}

// RefusalUnder is the decision's verdict for a build: Refusal, or under
// -checked CheckedRefusal.
func (l *Legality) RefusalUnder(what string, tg *emit.Target, checked bool) error {
	if checked {
		return l.CheckedRefusal(what, tg)
	}
	return l.Refusal(what, tg)
}

// PlantUntrappedAccepted restores finding 93 as it shipped: under -checked an
// operation neither proven nor trapped is accepted and printed unchecked
// (TestAnUntrappedOperationIsRefused).
var PlantUntrappedAccepted bool

// closedOnWord is Lemma C's premise: o maps Wⁿ into W, for W the target's
// word. On a two's-complement word [−2ᵏ, 2ᵏ), the Boolean operations act
// bitwise on k+1 bits with the sign copied above, a count ≥ 0 floors toward
// −∞, and a mod m with m ∈ W, m > 0, is in [0, m). On a symmetric word
// [−M, M] (JavaScript's), −a, a / b (|a / b| ≤ |a|), a floor by 2ᵏ and a mod
// m are in it, and the Boolean operations are not: −(2⁵³−1) & −2 is −2⁵³.
func closedOnWord(w core.Word, o Op) bool {
	switch {
	case w.Lo == -w.Hi-1 && w.Hi&(w.Hi+1) == 0: // two's complement
		if PlantNegClosed && o == ONeg {
			return true
		}
		return o == ONot || o == OAnd || o == OOr || o == OXor || o == OShr || o == OMod
	case w.Lo == -w.Hi:
		return o == ONeg || o == ODiv || o == OShr || o == OMod
	}
	return false
}

// PlantTermClosedCounted counts a term's operation closed on the word as the
// program's, as before: limb-subdiv's -checked count reads 14 of 17 for its
// 14 of 15 (TestACheckedFormIsATerm).
var PlantTermClosedCounted bool

// PlantNegClosed claims −a closed on S₆₄, which it is not at −2⁶³: the JVM's
// −(−2⁶³) must then answer −2⁶³ where it should stop
// (TestCheckedStopsOnEveryTarget).
var PlantNegClosed bool

// PlantNoCheckedForm reads every target as declaring no checked form, the
// state JavaScript shipped in: with it every unproven operation is untrapped,
// and CheckedRefusal must refuse.
var PlantNoCheckedForm bool

// srcName is the primitive a statement lowers, from its provenance.
func srcName(s *Stmt) string {
	if s.Name != "" {
		return s.Name
	}
	if s.Src != nil && len(s.Src.Kids) > 0 {
		return s.Src.Kids[0].Name
	}
	return s.Op.String()
}

// unprovenLine is a refusal's line: the primitive, its interval, and the
// source application, as the term analysis wrote it.
func unprovenLine(s *Stmt, v iv) string {
	src := s.Op.String()
	if t := provenance(s); t != nil {
		src = core.ShowTerm(t) // the program's term, as J writes it (spec/j.md §6.1)
	}
	if len(src) > 64 {
		src = src[:61] + "..."
	}
	return fmt.Sprintf("%s %s in %s", srcName(s), termShow(v), src)
}

// termShow spells an interval as the term analysis does: [lo, hi], -inf and
// +inf.
func termShow(a iv) string {
	if a.bot {
		return "[1, 0]"
	}
	lo, hi := a.lo.String(), a.hi.String()
	if a.nlo {
		lo = "-inf"
	}
	if a.phi {
		hi = "+inf"
	}
	return "[" + lo + ", " + hi + "]"
}

// ToP is the step from IR_A to IR_P for one decided function: Finalize, then
// the verifier (W1–W10).
func ToP(tg *emit.Target, f *Func) error {
	if f.final { // IR_P already, its facts its caller's (Outline)
		return nil
	}
	// NOTHING IS PRINTED FROM A RESIDUAL THAT STILL CARRIES AN OBLIGATION. Every
	// printer comes through here, so this is where "decided" is required and
	// not assumed (hazard-2026-10-02).
	if f.undecided > 0 {
		return fmt.Errorf("%s: %d contract obligation(s) reached the printer undecided: the residual was "+
			"lowered with its marks, so nothing proved them. Decide them first (ir.DecideMarks, which "+
			"ir.Entry and every FromResidual call)", f.Name, f.undecided)
	}
	p := &Program{Target: tg.Name, Funcs: []*Func{f}}
	if err := Finalize(tg, p); err != nil {
		return err
	}
	if err := CheckStorageLayout(tg, f); err != nil {
		return fmt.Errorf("%s: %v", f.Name, err)
	}
	if err := Verify(tg, p); err != nil {
		return fmt.Errorf("%s: IR_P does not verify:\n%v", f.Name, err)
	}
	return nil
}

// Clone is a deep copy of f: its regions, statements and types. Provenance is
// shared, since nothing writes a term.
func (f *Func) Clone() *Func {
	out := *f
	out.Params = append([]V(nil), f.Params...)
	out.Results = append([]string(nil), f.Results...)
	out.Types = append([]string(nil), f.Types...)
	out.Body = cloneRegion(f.Body)
	return &out
}

func cloneRegion(r *Region) *Region {
	if r == nil {
		return nil
	}
	out := *r
	out.Params = append([]V(nil), r.Params...)
	out.Pis = append([]Pi(nil), r.Pis...)
	out.Args = append([]V(nil), r.Args...)
	out.Stmts = append([]Stmt(nil), r.Stmts...)
	for i, s := range out.Stmts {
		s.Args = append([]V(nil), s.Args...)
		s.Res = append([]V(nil), s.Res...)
		if s.Sub != nil {
			sub := make([]*Region, len(s.Sub))
			for k, x := range s.Sub {
				sub[k] = cloneRegion(x)
			}
			s.Sub = sub
		}
		out.Stmts[i] = s
	}
	out.Then, out.Else = cloneRegion(r.Then), cloneRegion(r.Else)
	return &out
}

// CheckEnsures decides an exported definition's POSTCONDITION against its body
// (postconditions.md §2): the caller is outside the program, so the body is
// the only evidence. The postcondition's constant bounds denote a set S
// (emit.EnsuresBounds); the body's result fact R is the join of the values the
// function yields, from the decision's facts (Decide runs first). The
// obligation is discharged iff R ⊆ S.
//
// A postcondition outside that fragment is REFUSED, not noted: an obligation
// is discharged or the program is refused (refinements.md §3a). The term
// analysis passed such a claim with "propagated and not proven", which is the
// shape that rule removed everywhere else.
func CheckEnsures(tg *emit.Target, f *Func, sig *core.Sig) error {
	return checkEnsuresAt(tg, f, sig, 0)
}

// checkEnsuresAt is CheckEnsures of the result that is component j of what f gives: a
// definition lent buffers gives them first.
func checkEnsuresAt(tg *emit.Target, f *Func, sig *core.Sig, j int) error {
	if sig == nil || sig.Ensures == nil {
		return nil
	}
	// EVERY CONJUNCT IS DECIDED HERE, a result above the word included: the
	// reader made only the range's ends inside the word conjuncts (read.go),
	// and an end past it is ADR 0029's, enforced at run time through α. Above
	// the word this decided only what the author wrote, and α of a range with
	// an infinite end is ℤ, so `Nat` was decided by nothing
	// (resultclaim-2026-11-02). It names no representation (ADR 0079).
	ens := sig.Ensures
	if plantOpenClaimFault && tg.ValueType(sig.Result) == core.BigType {
		if ens = sig.Stated(); ens == nil { // the planted fault: the old skip
			return nil
		}
	}
	lo, hi, decided := emit.EnsuresBounds(tg, ens)
	if !decided {
		return fmt.Errorf("the postcondition %s is outside what the compiler decides "+
			"(constant bounds on the result, and their conjunctions); an obligation is "+
			"discharged or the program is refused (refinements.md §3a)", core.ShowTerm(ens))
	}
	if r, ok := resultWithin(tg, f, j, lo, hi); !ok {
		// A CLAIM IS DECIDED HERE OR REFUSED, past the word as inside it (ADR
		// 0179): the run-time check this left to ADR 0029 tested the program's
		// one set by sign and bit length, not the claim, and where the result
		// was inlined it tested nothing (`(0..2^80)` returned 2⁸²)
		if !PlantClaimAtRunTime || !signAtRunTime(tg, sig, r) {
			return fmt.Errorf("the body does not establish %s; its result is %s", core.ShowTerm(ens), termShow(r))
		}
		// The range's sign end is ADR 0029's at run time; what the author
		// stated is still decided here.
		if st := sig.Stated(); st != nil {
			slo, shi, ok := emit.EnsuresBounds(tg, st)
			if !ok {
				return fmt.Errorf("the postcondition %s is outside what the compiler decides", core.ShowTerm(st))
			}
			if r, ok := resultWithin(tg, f, j, slo, shi); !ok {
				return fmt.Errorf("the body does not establish %s; its result is %s", core.ShowTerm(st), termShow(r))
			}
		}
	}
	return nil
}

// signAtRunTime reports a result whose set's one end inside the word, its sign
// 0, ADR 0029 enforces at run time, exactly, where the facts did not decide it
// here: a bounded range above the word, [0, b] with b past it, whose α is
// N_bitlen(b), a sign check and a bit-length check on every operation that can
// grow the value; and a value whose fact leaves the word, so that it is held
// above it, where the check runs. A value the facts keep in the word is held
// in the word and checked by nothing, and a range with an infinite end has
// α = ℤ, enforced nowhere (ADR 0029 item 2), so both are decided here or
// refused (resultclaim-2026-11-02).
func signAtRunTime(tg *emit.Target, sig *core.Sig, r iv) bool {
	lo, hi, ok := core.RangeEnds(sig.Result)
	if !ok || lo == nil || lo.Sign() != 0 || hi == nil || !tg.Word.Exceeds(sig.Result) {
		return false
	}
	return plantSignFault || !r.within(ei(tg.Word.Lo), ei(tg.Word.Hi))
}

// PlantClaimAtRunTime leaves a bounded claim above the word that the facts do
// not establish to the run time, as before ADR 0179: `(0..2^80)` over n · n,
// n ∈ Nat, compiles again (TestAClaimAboveTheWordIsDecided).
var PlantClaimAtRunTime bool

// plantSignFault: the run time taken to check a value the facts keep in the
// word, where no check runs, so `(0..2^100)` returned −5.
var plantSignFault = false

// plantOpenClaimFault, for TestAnOpenRangeOnAResultIsAClaim: the rule that
// shipped, a result above the word decided only by what the author stated.
var plantOpenClaimFault = false

// resultWithin reports whether the join of the j-th value every exit of f
// yields lies in [lo, hi] (a nil end is open), with that join: the decision of
// a result's set, R ⊆ S, from the decision's facts (Decide runs first).
func resultWithin(tg *emit.Target, f *Func, j int, lo, hi *big.Int) (iv, bool) {
	fs := f.facts
	if len(fs) != f.NV() {
		fs = analyse(tg, f)
	}
	r := ivBot
	for _, y := range exitsOf(f.Body, TYield) {
		if len(y) > j {
			r = joinIV(r, fs[y[j]].v)
		}
	}
	return r, withinEnds(r, lo, hi)
}

// withinEnds is r ⊆ [lo, hi], a nil end infinite.
func withinEnds(r iv, lo, hi *big.Int) bool {
	// S's ends, exactly. A bound K past E on its own side is met by every
	// finite end, so it is E's edge (which still asks R's end to be finite);
	// one past E on the far side admits no end at all, only R = ⊥.
	s, empty := ivTop, false
	if lo != nil {
		if e, ok := fromBig(lo); ok {
			s.lo, s.nlo = e, false
		} else if lo.Sign() < 0 {
			s.lo, s.nlo = eMax.neg(), false
		} else {
			empty = true
		}
	}
	if hi != nil {
		if e, ok := fromBig(hi); ok {
			s.hi, s.phi = e, false
		} else if hi.Sign() > 0 {
			s.hi, s.phi = eMax, false
		} else {
			empty = true
		}
	}
	return r.bot || (!empty && meetIV(r, s) == r)
}

// SizeRefusal refuses an allocation whose size is not proven in
// [0, max-len_T]: `build` and `tabulate` make a table whose length is exactly
// the size, and a target realizes lengths up to max-len (tables.md §2.3.1).
// It is the allocation's domain condition, so `-checked` does not clear it,
// as it does not clear an index (refinements.md §3a). Java realized a size
// past 2³¹ − 1 as `new T[(int) n]`, of length n mod 2³² (irstep3java §3).
func (l *Legality) SizeRefusal(what string, tg *emit.Target) error {
	if len(l.SizeUnproven) == 0 {
		return nil
	}
	return fmt.Errorf("%s: %d table allocation(s) cannot be proven to have a size in [0, %d], the lengths target %s holds\n  %s\n"+
		"  A table's length is exactly its size (tables.md §2.3.1), and outside that range the host allocates\n"+
		"  a different length or traps. Narrow the size, or declare the range it is computed from.",
		what, len(l.SizeUnproven), tg.MaxLenOf(), tg.Name, l.SizeUnproven[0])
}
