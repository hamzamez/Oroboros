package ir

import (
	"fmt"
	"math/big"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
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
	InU bool
	// Unheld counts the unproven operations whose interval neither the unsigned word nor the double word holds: where it is 0,
	// those words, selected after the decision, may prove them all
	Unheld  int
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
	// Endless are where the loops not proven to end are, `line 3`: what `oro check` says of them.
	Endless []string
	// Sizes and SizeUnproven: the tables a function allocates (`build`,
	// `tabulate`), and those whose size is not proven in [0, max-len_T], the
	// domain of allocation (tables.md §2.3.1): below 0 on either end's side.
	Sizes        int
	SizeUnproven []string
	near         []string // and of those what it reads with no other between
	behind       []string // whose answers what is not proven is made of, of a function whose refusal is told to nobody (NotFollows)
	// Wide says the rung runs over the function (ADR 0034): a term asks for an integer above the word, read off its text, a dead
	// arm's `decimal` included; Exact that legality holds an operation in ℤ (D_A, ADR 0150), what a function factored at a hull
	// may not do where its instances did not (factor-research §2)
	Wide, Exact bool
	// THE PROGRAM'S COUNT (5(c), hamza 2026-12-06: "I agree to the recommendation"): an operation or a loop of the program's text
	// is the quotient of its staged instances by their syntax node, proven iff every instance is. Nodes and LoopNodes say, of
	// each node met, whether every instance met so far was proven; NodeOps, NodeProven, NodeLoops and NodeHalts are the
	// instances they stand for among Ops, Proven, Loops and Halts, which stay per instance for every verdict.
	Nodes, LoopNodes                          map[int]bool
	NodeOps, NodeProven, NodeLoops, NodeHalts int
}

// node records an instance of node n, proven or not.
func (l *Legality) node(n int, proven bool) {
	if l.Nodes == nil {
		l.Nodes = map[int]bool{}
	}
	was, met := l.Nodes[n]
	l.Nodes[n] = proven && (was || !met)
	l.NodeOps++
	if proven {
		l.NodeProven++
	}
}

// loopNode records an instance of the loop node n, proven to end or not.
func (l *Legality) loopNode(n int, halts bool) {
	if l.LoopNodes == nil {
		l.LoopNodes = map[int]bool{}
	}
	was, met := l.LoopNodes[n]
	l.LoopNodes[n] = halts && (was || !met)
	l.NodeLoops++
	if halts {
		l.NodeHalts++
	}
}

// Ran counts a loop of the node n that staging ran from a static state to an exit (ADR 0217): proven to end, its run the proof.
func (l *Legality) Ran(n int) {
	l.Loops++
	l.Halts++
	l.loopNode(n, true)
}

// Counted is l's count of the program's text: each node once, proven iff every instance of it is, the rest per instance.
func (l *Legality) Counted() (proven, ops, halts, loops int) {
	proven, ops = l.Proven-l.NodeProven, l.Ops-l.NodeOps
	if PlantCountedPerInstance {
		return l.Proven, l.Ops, l.Halts, l.Loops
	}
	for _, p := range l.Nodes {
		ops++
		if p {
			proven++
		}
	}
	halts, loops = l.Halts-l.NodeHalts, l.Loops-l.NodeLoops
	for _, h := range l.LoopNodes {
		loops++
		if h {
			halts++
		}
	}
	return
}

// PlantCountedPerInstance counts every staged instance, as before 5(c): an operation proven at four calls and not at a fifth
// counts four of five (eval's TestAProofIsCountedOnceADefinition).
var PlantCountedPerInstance bool

// PlantLoopUnplaced says nothing of where a loop not proven to end is, as before (TestALoopNotProvenToEndIsPlaced).
var PlantLoopUnplaced bool

// PlantEndForgotten has each decision prove a loop ends afresh, as before (TestALoopOfLargeNumbersEnds).
var PlantEndForgotten bool

// Decide analyses f, writes each counted operation's mode, and reports. With
// checked false an unproven operation keeps `exact`, and the program is to be
// refused (Refusal).
func Decide(tg *emit.Target, f *Func, checked bool) *Legality {
	rep := &Legality{}
	a := runAnalysis(tg, f, true)
	fs := a.fs
	f.facts = fs
	settleEnds(tg, f)
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OLoop {
				rep.Loops++
				h, seen := a.halts[s]
				// PROVEN ONCE IS PROVEN: a loop ends by what it means, on ℤ, and a later decision reads it with its numbers held as a target holds them, whose operations
				// say less (bigends-2026-12-19). PlantEndForgotten.
				h = h || s.HaltsAsked && s.Halts && !PlantEndForgotten
				if !seen || h {
					rep.Halts++ // an unevaluated loop is never entered
				} else if at := core.Where(s.Line, f.Name); !PlantLoopUnplaced && !slices.Contains(rep.Endless, at) {
					rep.Endless = append(rep.Endless, at)
				}
				s.Halts, s.HaltsAsked = seen && h, true
				if s.Node != 0 && !s.FromTerm {
					rep.loopNode(s.Node, !seen || h)
				}
			}
		}
	})
	// THE SIZE OF AN ALLOCATION is in [0, max-len_T]: a table's length is
	// exactly its size, and a target realizes lengths up to max-len (Java's
	// `new T[n]` takes an int, so 2³¹ − 1). Measured here, per end.
	var open []*Stmt
	maxLen := ei(tg.MaxLenOf())
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if (s.Op != OTabulate && s.Op != ONew) || len(s.Args) == 0 {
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
				open = append(open, s)
			}
		}
	})
	spec := specOnly(f)
	wLo, wHi := ei(tg.Word.Lo), ei(tg.Word.Hi)
	dbl := Doubles(f)
	count := func(s *Stmt) {
		// A CLAIM'S ARITHMETIC IS NO OPERATION OF THE PROGRAM'S (eraseCounters), and is not counted; but where it stays, what an
		// assumption reads, it is IR_P's text, whose every operation has a mode: the one its fact proves. One no word holds is
		// taken out with its assumption (eraseCounters). Left with none, a loop's invariant over N's numbers, computed in the
		// scaled word, did not verify (W9; the book's finding 339, logicrat-2026-12-21). PlantClaimArithmeticUnmoded.
		if len(s.Res) == 1 && spec[s.Res[0]] && s.Mode == MNone && s.Name == "" && !PlantClaimArithmeticUnmoded &&
			(s.Op == OAdd || s.Op == OSub || s.Op == OMul || s.Op == OPow || s.Op == ONeg || s.Op == ODiv || s.Op.IsBit()) &&
			fs[s.Res[0]].v.within(ei(tg.Word.Lo), ei(tg.Word.Hi)) {
			s.Mode = MExact
		}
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
			rep.Unproven = append(rep.Unproven, unprovenLine(f, s, v))
			open = append(open, s)
			rep.Untrapped = append(rep.Untrapped, unprovenLine(f, s, v))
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
		rep.Unproven = append(rep.Unproven, unprovenLine(f, s, v))
		open = append(open, s)
		if v.finite() {
			rep.Outside = true
		}
		if tg.Word.Unsigned && v.within(ep{}, u64Max) {
			rep.InU = true
		} else if !inDouble(v) {
			rep.Unheld++
		}
		if arith && checked {
			// a term's operation has no source of its own: its checked form is
			// the language's operation's (a power's products, pow.go)
			name := srcName(s)
			if _, ok := tg.Prims.Get(name); !ok && s.FromTerm {
				if ln := opLanguageName(s.Op); ln != "" {
					name = ln
				}
			}
			if prim, ok := tg.Prims.Get(name); ok && prim.Checked != "" && !PlantNoCheckedForm {
				s.Mode = MTrap
				rep.Trapped++
				return
			}
		}
		rep.Untrapped = append(rep.Untrapped, unprovenLine(f, s, v))
	}
	// each operation counted, and its instance recorded under its node (5(c))
	inOrder(f, func(s *Stmt) {
		ops, proven := rep.Ops, rep.Proven
		count(s)
		if s.Node != 0 && !s.FromTerm && rep.Ops == ops+1 {
			rep.node(s.Node, rep.Proven == proven+1)
		}
	})
	// and those an expansion took out, counted where they stood
	rep.Ops += f.taken
	rep.Proven += f.taken
	if f.Unsaid && len(open) > 0 && !PlantOverflowOfAllCalls {
		rep.behind, rep.near = behind(tg, f, open)
	}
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

// frozenTwice is whether one version of a buffer is frozen twice in one region, `(b, b)`, where a version kept past a store is another.
func frozenTwice(f *Func) bool {
	twice := false
	f.Walk(func(r *Region) {
		seen := map[V]bool{}
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OFreeze {
				twice = twice || seen[s.Args[0]]
				seen[s.Args[0]] = true
			}
		}
	})
	return twice
}

// PlantOldVersionUnsaid leaves a version kept past a store to the verifier's words (TestAnOldVersionKeptIsSaid).
var PlantOldVersionUnsaid bool

// PlantQuotientFault restores the bug as it shipped: `/` not counted, so
// −2⁶³ / −1 is decided by nothing (TestAQuotientOutsideTheWordIsRefused).
var PlantQuotientFault bool

// Refusal is the error that refuses the program, naming it `what`, or nil
// when every counted operation is proven (ADR 0019).
func (l *Legality) Refusal(what string, tg *emit.Target) error {
	if l.Proven == l.Ops {
		return nil
	}
	n := &NotBounded{text: emit.UnboundedText(what, l.Ops, l.Proven, tg, l.Outside, l.Unproven)}
	if len(l.Unproven) > 0 {
		n.First = l.Unproven[0]
	}
	return n
}

// NotBounded refuses a program for integer operations not proven inside their word, First the first of them: what it is, its ends and its line.
type NotBounded struct{ First, text string }

func (n *NotBounded) Error() string { return n.text }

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
func unprovenLine(f *Func, s *Stmt, v iv) string {
	src := s.Op.String()
	if t := provenance(s); t != nil {
		src = core.ShowTerm(t) // the program's term, as J writes it (spec/j.md §6.1)
	}
	if len(src) > 64 {
		src = strings.ToValidUTF8(src[:61], "") + "..."
	}
	said := fmt.Sprintf("%s %s in %s", srcName(s), termShow(v), src)
	if s.Line > 0 && !PlantStatementLineUnsaid {
		said += ", " + core.Where(s.Line, strings.TrimPrefix(f.Name, "claim-"))
	}
	return said
}

// PlantEndInFull writes an end of any length digit by digit, as before: a power of 100 rounds had one of nine hundred (TestABoundOfManyDigits).
var PlantEndInFull bool

// endSaid is an interval's end: its digits, and of one no reader counts the power of two about it.
func endSaid(n *big.Int) string {
	if s := n.String(); len(s) <= 60 || PlantEndInFull {
		return s
	}
	sign := ""
	if n.Sign() < 0 {
		sign = "-"
	}
	return fmt.Sprintf("about %s2^%d", sign, n.BitLen()-1)
}

// termShow spells an interval as the term analysis does: [lo, hi], -inf and
// +inf.
func termShow(a iv) string {
	if a.bot {
		return "[1, 0]"
	}
	lo, hi := endSaid(a.lo.big()), endSaid(a.hi.big())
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
	oneZero(tg, f)
	if !Textual(tg) {
		textsInPlace(tg, f)
		textsShared(tg, f)
	}
	if err := CheckStorageLayout(tg, f); err != nil {
		return fmt.Errorf("%s: %v", f.Name, err)
	}
	err := Verify(tg, p)
	if err != nil && typeNever(f) && Verify(tg, p) == nil {
		err = nil
	}
	if err != nil {
		// A VERSION KEPT PAST A STORE, returned or the value of a choice, is P3's as a read of it is, and is met here because what was
		// written over is known only once what nothing reads is gone: `c = b; b[0] := 8; c` keeps b as it was, the store read by
		// nothing. Said in the program's words (specj-2026-12-12); PlantOldVersionUnsaid leaves the verifier's, "W7: buffer %4 is
		// used after it was consumed".
		// Two names of one version, both kept past the store, are frozen twice and it is the same thing: with no store after it, one version is one table however often it is named (oncefrozen.go).
		said := strings.Contains(err.Error(), "used after it was consumed") || strings.Contains(err.Error(), "is consumed twice on one path") && frozenTwice(f)
		if strings.Contains(err.Error(), "W7: buffer") && said && !PlantOldVersionUnsaid {
			return fmt.Errorf("%s: a buffer is kept here as it was before a later store into it, and that store wrote over it: copy it "+
				"before the store, `c = alloc(b)` (ADR 0205, P3; the IR's W7)", f.Name)
		}
		return notVerified(tg, f.Name, "IR_P", err)
	}
	return CheckHeld(tg, f)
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

// PlantCloneSharesStorage leaves a statement's storage the clone's and the original's, as before: a name changed in one was changed in the other, so a rule in two parts, each making a table, had one part's
// storage named by the other's (TestACloneSharesNothing, TestARuleInTwoPartsMakesItsTables).
var PlantCloneSharesStorage bool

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
		if !PlantCloneSharesStorage {
			s.Store = append([]V(nil), s.Store...)
		}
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

// PlantClaimAtRunTime leaves a bounded claim above the word that the facts do
// not establish to the run time, as before ADR 0179: `(0..2^80)` over n · n,
// n ∈ Nat, compiles again (TestAClaimAboveTheWordIsDecided).
var PlantClaimAtRunTime bool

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

// settleEnds gives a claimed binder with computed ends (eval's endsOf) the range its ends were found to make, an ascription of constants as any other: what reads one after reads this, and
// the ends, read by nothing else, are no code's.
func settleEnds(tg *emit.Target, f *Func) {
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OThe && len(s.Args) == 3 {
				s.Type, s.Args = factType(tg, f.facts[s.Res[0]].v), s.Args[:1:1]
			}
		}
	})
}

// endsLeft is whether f has a binder whose ends are still to be settled.
func endsLeft(f *Func) (left bool) {
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			left = left || r.Stmts[i].Op == OThe && len(r.Stmts[i].Args) == 3
		}
	})
	return left && !PlantEndsLeft
}

// PlantEndsLeft computes a claimed binder's ends where every claim is taken, and counts them (TestADefinitionProvenIsTakenAtItsCalls).
var PlantEndsLeft bool

// PlantClaimArithmeticUnmoded leaves an operation only an assumption reads with no mode, as before (TestAClaimFoldsItsNumerals).
var PlantClaimArithmeticUnmoded bool

// countedOp says s is an operation the decision counts, as Decide reads one.
func countedOp(s *Stmt) bool {
	return len(s.Res) == 1 && s.Name == "" && (s.Op == OAdd || s.Op == OSub || s.Op == OMul || s.Op == OPow || s.Op == ONeg ||
		s.Op == ODiv || s.Op.IsBit())
}
