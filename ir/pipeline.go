package ir

import (
	"fmt"
	"math/big"
	"regexp"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// THE PIPELINE EVERY DRIVER RUNS, from an entry point's residual to its decided
// IR: `oro gen`, `build`, `check` and the tests take a program through the
// same steps in the same order, so what one of them proves or refuses is what
// the others do.
//
//  0. the contract marks decided (DecideMarks, ADR 0037): a driver has done it
//     already, to report, and a caller that has not has it done here;
//  1. products flattened (emit/product.go);
//  2. the plan for the rung above the word (ADR 0034, 0035); the term keeps
//     only the ascriptions above the word, which are its demands;
//  3. the checks on terms: types, linearity, the refinement layer;
//  4. lowering, and the decision (spec §7);
//  5. the rung above the word, and the decision again;
//  6. the unsigned word (ADR 0033), and the decision again;
//  7. a postcondition, an obligation on an export (postconditions.md §2).
//
// The refusal of an unproven operation, the size refusal and the shift
// selection follow in the driver, which knows whether `-checked` was asked for
// and how it reports.

// NoteKind is which step a note comes from, so a driver can phrase it.
type NoteKind int

const (
	NoteFlattened NoteKind = iota // N product accesses flattened
	NoteRefine                    // a refinement-layer note, Text
	NoteBig                       // N operations in arbitrary precision
	NoteWord                      // N operations or conversions in the unsigned word
)

// Note is one note, in the order the steps make them.
type Note struct {
	Kind NoteKind
	N    int
	Text string
}

// Say is the note as a driver prints it, of the unit name: each kind as cmd/gen's old path phrased it, so a driver that prints
// only what has a text loses none (the evaluator printed no "in arbitrary precision", ADR 0150's report, 5(d)(iii)).
func (n Note) Say(name string) string {
	switch n.Kind {
	case NoteFlattened:
		return fmt.Sprintf("%s: %d product access(es) flattened", name, n.N)
	case NoteBig:
		return fmt.Sprintf("%s: %d operation(s) in arbitrary precision", name, n.N)
	case NoteWord:
		return fmt.Sprintf("%s: %d operation(s) or conversion(s) in the unsigned word", name, n.N)
	}
	return n.Text
}

// PlantNamedRangeAnyInteger takes a range an entry's header writes by the target's name for it, `n ∈ basetsd.SIZE_T`, for ℤ where the target has no integer of any size (TestASetsNameIsAValueToo).
var PlantNamedRangeAnyInteger bool

// EntryHeader is an entry point's header as the target holds it.
func EntryHeader(tg *emit.Target, name string, sig *core.Sig) (*core.Sig, error) {
	if sig != nil && sig.Entry && !PlantNamedRangeAnyInteger { // a range by a name of the target's is that range, here as below
		sig = emit.RangesByName(tg, sig)
	}
	if err := entryIntegersAreC(tg, sig); err != nil {
		return nil, named(name, err)
	}
	// AN ENTRY POINT'S HEADER IS THE HOST'S INTERFACE (integers-boundary §2):
	// an `Int` its header does not bound inside the word is the host's integer
	// of any size, and a target with none (windows: K(ℕ*) is the program's own
	// numeral, no C type a caller passes) cannot take it, a true answer
	if es := emit.EntrySig(tg, sig); es != sig {
		for i, p := range es.Params {
			if p.Type != sig.Params[i].Type && !tg.HasBig() && strings.HasPrefix(p.Type, "array ") {
				return nil, fmt.Errorf("%s: its parameter %s ∈ Array(Int) is a table of any integers, and an entry point "+
					"of target %s takes none above its word: its callers are C's, and C has none. Give its elements a range "+
					"inside the word, `%s ∈ Array(-2^63..2^63-1)`", name, core.ShowName(p.Name), tg.Name, core.ShowName(p.Name))
			}
			if p.Type != sig.Params[i].Type && !tg.HasBig() {
				return nil, fmt.Errorf("%s: its parameter %s ∈ Int is any integer, and an entry point of target %s "+
					"takes no integer above its word: its callers are C's, and C has none (K(ℕ*) is this "+
					"program's own). Bound it, `where %s <= …`, or give it a range inside the word",
					name, core.ShowName(p.Name), tg.Name, core.ShowName(p.Name))
			}
		}
		sig = es
	}
	return sig, nil
}

// entryIntegersAreC: AN ENTRY POINT'S INTEGERS ARE ITS CALLERS' (finding 113, ADR 0147 item 4). On a target with no integer of
// any size at its boundary (windows: K(ℕ*) is the program's own numeral) the callers are C's, whose integers are the two words,
// S = int64_t and U = uint64_t where the target reads its word unsigned. A parameter's set, its range met with its `where`'s
// constant bounds, is passed only if it lies inside one of them; any other set (past both, or straddling them as −1..2⁶⁴ − 1
// does) has no C type, so it is refused here, by that reason, before a pass meets it. An unbounded `Int` is EntrySig's case,
// refused with its own advice below.
func entryIntegersAreC(tg *emit.Target, sig *core.Sig) error {
	if sig == nil || !sig.Entry || tg.HasBig() || PlantEntryIntegersUnchecked {
		return nil
	}
	wlo, whi := big.NewInt(tg.Word.Lo), big.NewInt(tg.Word.Hi)
	umax := new(big.Int).Add(new(big.Int).Lsh(whi, 1), big.NewInt(1))
	in := func(lo, hi, a, b *big.Int) bool { return lo != nil && hi != nil && lo.Cmp(a) >= 0 && hi.Cmp(b) <= 0 }
	blo, bhi := emit.EntryBounds(tg, sig)
	for i, p := range sig.Params {
		ty, table := p.Type, false
		if t, ok := strings.CutPrefix(ty, "array "); ok {
			ty, table = t, true
		}
		lo, hi, ok := core.RangeEnds(ty)
		if !ok {
			continue
		}
		if !table {
			if blo[i] != nil && (lo == nil || blo[i].Cmp(lo) > 0) {
				lo = blo[i]
			}
			if bhi[i] != nil && (hi == nil || bhi[i].Cmp(hi) < 0) {
				hi = bhi[i]
			}
		}
		if in(lo, hi, wlo, whi) || tg.Word.Unsigned && in(lo, hi, big.NewInt(0), umax) {
			continue
		}
		unsigned := ""
		if tg.Word.Unsigned {
			unsigned = " and uint64_t, 0..2^64-1"
		}
		what := fmt.Sprintf("its parameter %s ∈ %s lies", core.ShowName(p.Name), core.ShowSet(ty))
		if table {
			what = fmt.Sprintf("the elements of its parameter %s ∈ Array(%s) lie", core.ShowName(p.Name), core.ShowSet(ty))
		}
		return fmt.Errorf("%s in no integer type of C, and an entry point of target %s is called from C, whose integers "+
			"here are int64_t, -2^63..2^63-1%s (finding 113): give it a range inside one of them, or bound it by its `where`",
			what, tg.Name, unsigned)
	}
	return nil
}

// PlantEntryIntegersUnchecked lets an entry point's parameter past both words reach the passes, as before
// (TestAWindowsExportsIntegersAreCs: the refusals were the passes' internals).
var PlantEntryIntegersUnchecked bool

// PlantAddressInferred lets an unclaimed parameter be an address by its use.
var PlantAddressInferred bool

// AddressInferred refuses a parameter no header claims whose use makes it an address: an
// entry point's set is the host's interface, and a program has none of that one (ADR 0084,
// core/address.go). A target's own term declares it. A parameter nothing types (`any`) may
// be one where a call is given it, so what no set was found for is no address either.
func AddressInferred(tg *emit.Target, name string, sig *core.Sig, f *Func) error {
	if f == nil || PlantAddressInferred {
		return nil
	}
	used := func(what string) error {
		return fmt.Errorf("%s: %s is used as an address (ptr), and a program has none (ADR 0084): a caller would "+
			"give one, and nothing states what it is the address of", name, what)
	}
	for i, x := range f.Params {
		if f.Types[x] != "ptr" || sig != nil && i < len(sig.Params) && sig.Params[i].Type != "" && sig.Params[i].Type != "any" {
			continue
		}
		if sig != nil && i < len(sig.Params) {
			return used("its parameter " + core.ShowName(sig.Params[i].Name))
		}
		return used(fmt.Sprintf("its parameter %d", i+1))
	}
	var bad error
	f.Walk(func(r *Region) {
		for _, s := range r.Stmts {
			p, ok := tg.Prims.Get(s.Name)
			if s.Op != OCall || !ok {
				continue
			}
			for i, a := range s.Args {
				if i < len(p.Args) && p.Args[i] == "ptr" && f.Types[a] == "any" && bad == nil {
					bad = used("what it gives " + core.ShowName(s.Name) + ", a value of no set,")
				}
			}
		}
	})
	return bad
}

// PlantNoWordsOnImage leaves the unsigned word unchosen on ι's image, as
// before ADR 0126: TestTheWordsAreChosenOnTheRealizationsImage must see W5.
var PlantNoWordsOnImage bool

// afterRung is the pipeline after the rung above the word, shared by an entry
// and a program function (ADR 0101): the unsigned word, its pair, storage,
// release, reuse and the target's interpretation, each decided again.
// holdProven marks Held each counted operation of f whose fact the decision proved in the signed word.
func holdProven(tg *emit.Target, f *Func) {
	if PlantRepresentationRedecided {
		return
	}
	fs := f.facts
	if len(fs) != len(f.Types) {
		fs = analyse(tg, f)
	}
	wLo, wHi := ei(tg.Word.Lo), ei(tg.Word.Hi)
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			arith := (s.Op == OAdd || s.Op == OSub || s.Op == OMul || s.Op == OPow || s.Op == ONeg || s.Op == ODiv || s.Op.IsBit()) &&
				s.Name == ""
			if arith && len(s.Res) == 1 && s.Mode != MWrap && s.Mode != MWrapPair && s.Mode != MDouble && !s.FromTerm &&
				int(s.Res[0]) < len(fs) && fs[s.Res[0]].v.within(wLo, wHi) {
				s.Held = true
			}
		}
	})
}

// PlantRepresentationRedecided decides the program's operations again after ρ chooses, as before: u − 2^63 + v into ℤ is
// refused (TestTheSignedReadingOfAnUnsignedWordCompiles).
var PlantRepresentationRedecided bool

// PlantGhostsAfterStorage looks for the logic's tables once each has its storage, where a release reads it (TestASortIsTwoBuffers).
var PlantGhostsAfterStorage bool

// PlantReleasesUnchecked leaves W11 unasked, so that what the run with storage finds is its own (TestTheRunWithStorageFindsTheFaultsOfOwnership).
var PlantReleasesUnchecked bool

// OwnedHook, when a test sets it, is given a function whose values' storage is decided: who owns it, where it is given back and what takes it (heaprun_test.go).
var OwnedHook func(tg *emit.Target, f *Func)

func afterRung(tg *emit.Target, f *Func, name string, sig *core.Sig, checked bool, leg *Legality, note func(Note)) (*Legality, error) {
	// THE DOUBLE WORD (ADR 0103, 0105, ir/double.go), FIRST: an intermediate
	// outside both words that its term reads back into one, computed in i128
	// where the decision proves it in one of i128's readings; decided again.
	// The unsigned word then holds what lies in U, the double word's naturals
	// among them, and leaves the double word's operations alone.
	//
	// ONE DECISION FOR BOTH (rhotrace-2026-12-02): a value moved into a row whose domain holds it keeps its integer, so its fact
	// is unchanged, measured on 131,845 values; the double word renumbers nothing, so the words read the facts it was given,
	// and the decision is taken once after both.
	// LEGALITY IS DECIDED BEFORE ρ CHOOSES (ADR 0089's rule for ι, residue-2026-12-02): a representation changes no value, so an
	// operation the decision proved in the word stays proven, whatever relation the passes below take from the decision taken
	// again (u − 2^63 + v proven by relating u − 2^63 to v, then a `wrap` difference over residues, related to nothing)
	holdProven(tg, f)
	rhoTrace("double", f)
	doubled := SelectDouble(tg, f) > 0
	rhoTrace("words", f)
	resultsInU(tg, f, sig)
	// THE UNSIGNED WORD: each integer value's realization is ρ of its fact;
	// the decision is taken again on the selected function.
	if changed, err := SelectWords(tg, f); err != nil {
		return nil, refusedWords(tg, name, leg, checked, err)
	} else if changed {
		note(Note{Kind: NoteWord, N: WordOps(f)})
		leg = Decide(tg, f, checked)
	} else if doubled {
		leg = Decide(tg, f, checked)
	}
	// A CONSTANT IS ITS ROW'S LITERAL (ADR 0252), the rows now chosen; what it was made of stays counted, as an expansion's is
	if first := leg; LiteralConstants(tg, f) > 0 {
		leg = Decide(tg, f, checked)
		f.taken += first.Ops - leg.Ops
		leg.Ops, leg.Proven = first.Ops, leg.Proven+first.Ops-leg.Ops
	}
	// THE UNSIGNED WORD AS A PAIR (ADR 0083, ir/pairs.go), on a target whose word
	// is narrower: every value held there, and every operation on one, expanded
	// into the halves' operations, which the decision then proves.
	rhoTrace("pairs", f)
	if changed, err := SelectPairs(tg, f, sig); err != nil {
		return nil, named(name, err)
	} else if changed {
		leg = Decide(tg, f, checked)
	}
	rhoTrace("end", f)
	// THE DOUBLE WORD AS ITS THEORY (iota-research §3.1) where the printer is Go's: its values digits, its operations the
	// theory's instances inlined; decided again, which proves the digits' operations
	if expanded, err := ExpandDouble(tg, f, leg); err != nil {
		return nil, named(name, err)
	} else if expanded {
		// the program's legality is the decision's before the expansion (Held, and the operations it took out); what is
		// decided again is the theory's statements, each the term's (FromTerm), counted only if unproven
		first := leg
		leg = Decide(tg, f, checked)
		if leg.TermCounted > 0 {
			return nil, fmt.Errorf("%s: the double word's theory is not proven where it is inlined: %v", name, leg.Refusal(name, tg))
		}
		took := first.Ops - leg.Ops
		f.taken += took
		leg.Ops += took
		leg.Proven += took
	}
	// THE MAP, REALIZED AFTER THE DECISION (ADR 0120): on a target with no host
	// map, each map operation becomes its term over the table of its cells, the
	// decision having seen the map; before storage, so a build-map's table is
	// allocated and released as every table is.
	if n, err := RealizeMaps(tg, f); err != nil {
		return nil, named(name, err)
	} else if n > 0 {
		leg = Decide(tg, f, checked)
	}
	// A WORD READ THROUGH ITS TEXT, COPIED WHERE IT IS KEPT (copysink.go), and A TABLE OF WORDS OF ONE TEXT THE TABLE OF
	// THEIR SEGMENTS (segtab.go), wherever a function makes a word: their reads are new operations, so the rewrite is tried on
	// a copy and kept only where the decision proves everything it proved before
	if makesWord(f) {
		if g := f.Copy(); SegmentTables(tg, g)+SinkWordCopies(tg, g) > 0 {
			if l2 := Decide(tg, g, checked); noWorse(l2, leg) {
				*f, leg = *g, l2
			}
		}
	}

	// `mod` BY ITS DEFINITION OVER `%` (ADR 0182), once the analyses have read
	// it as the residue map: per instance, the remainder alone where the
	// dividend is proven non-negative, else the term
	if ExpandMod(tg, f) > 0 {
		leg = Decide(tg, f, checked)
	}
	// THE TARGET'S INTERPRETATION OF THE LANGUAGE (ADR 0089), on the decided
	// function: each operation by the narrowest stated realization its facts
	// prove, a term's instance inlined; the decision taken again decides the
	// instances' word arithmetic under the site's facts.
	//
	// THE LOGIC'S OWN TABLES GO FIRST, with the assumptions that alone read them (ADR 0177 item 4), every verdict taken: once a table has storage, its
	// release reads it, and sort.by's run tables stayed in windows' program, filled and merged beside the two buffers, so long as
	// they were looked for after (preorderlaw-2026-12-12). PlantGhostsAfterStorage.
	// And so does a loop that ends and whose results nothing reads, whether or not the logic had a table here: a table filled and then
	// replaced whole left its filling's loop, empty (valuestore-2026-12-23).
	if !PlantGhostsAfterStorage && EraseGhosts(tg, f) || !PlantIdleLoopLeft && idleLoop(tg, f.Body) {
		PruneDecided(tg, f.Body)
		leg = Decide(tg, f, checked)
	}
	// THE OPERATIONS THAT MAKE A TEXT ARE THEIR TERMS FIRST (stringbirths-2026-12-13): a ++ b, the numeral of a word, a scalar's text, ι's copy and a table's are each a table made and
	// handed on as its String, with what they made on the way, so as terms each is a table of the function's, born here and released where it dies. Left to ι's turn, after the release
	// pass, the buffer a numeral was written in and the text itself were no one's, and a program that printed kept both for every line.
	// A text that grows in a loop is written at its end (growtext.go), while `++` is still a word, and where nothing proven is lost by it
	if Textual(tg) && !PlantTextsAfterRelease {
		if g := f.Copy(); textsInPlace(tg, g) {
			if l2 := Decide(tg, g, checked); noWorse(l2, leg) {
				*f, leg = *g, l2
			}
		}
	}
	for n := 1; n > 0 && Textual(tg) && !PlantTextsAfterRelease; {
		var err error
		if n, err = realizeOnly(tg, f, textMakers); err != nil {
			return nil, named(name, err)
		}
		if n > 0 {
			leg = Decide(tg, f, checked)
		}
	}
	// A copy of the whole of a table of its own is that table, before either has storage (wholecopy.go)
	if Textual(tg) && WholeCopies(tg, f) > 0 {
		leg = Decide(tg, f, checked)
	}
	// A TABLE'S STORAGE AS AN OPERATION (ADR 0092), before ι substitutes the
	// allocator's term into it; and again for the tables a substituted term
	// makes (a crash's newline), until none is left: the allocator's own term
	// makes no table, so this ends.
	for round := 0; ; round++ {
		tables := Storage(tg, f)
		// A TOKEN VARIANT'S RESULT IS STORED IN ITS TOKEN, by fit (ADR 0125),
		// placed once the storage is and before ι substitutes the allocator
		if round == 0 && len(f.ResultTok) == 2 {
			if err := TakeResultToken(tg, f); err != nil {
				return nil, named(name, err)
			}
			if err := CheckReuse(tg, f); err != nil {
				return nil, named(name, err)
			}
		}
		// A TABLE'S RELEASE AT ITS DEATH (ADR 0096), placed once the program's
		// tables have their storage and before ι substitutes the terms, and
		// checked there by W11, independently of the pass.
		if round == 0 {
			if _, err := OwnNumerals(tg, f); err != nil {
				return nil, named(name, err)
			}
			Share(tg, f) // each word a table does not have alone, before the copies are weighed (share.go)
			// and the one rule of copying, so that each value has one owner (contract.go)
			if _, err := Contract(tg, f); err != nil {
				return nil, named(name, err)
			}
		}
		if round == 0 {
			if err := CheckSent(tg, f); err != nil {
				return nil, named(name, err)
			}
			if err := CheckAnswers(tg, f); err != nil {
				return nil, named(name, err)
			}
		}
		// WHAT IT ANSWERS IS ITS OWN TO GIVE is asked here, as what it gives back itself is: written out with the allocator's own calls a text begun in a region of the heap is no birth to be seen
		if round == 0 && !PlantMadeAskedLate {
			f.made, f.words = answersMade(tg, f), answersWords(tg, f)
			f.holds = make([]bool, len(f.Params))
			copy(f.holds, holdsOf(tg, f))
		}
		if round == 0 && Release(tg, f) > 0 {
			if err := CheckReleases(tg, f); err != nil && !PlantReleasesUnchecked {
				return nil, named(name, err)
			}
			// AND A DEAD TABLE'S STORAGE TAKEN BY THE NEXT TABLE OF ITS SIZE
			// (R1b), checked by W12.
			if Reuse(tg, f) > 0 {
				if err := CheckReuse(tg, f); err != nil {
					return nil, named(name, err)
				}
			}
		}
		if round == 0 && OwnedHook != nil {
			OwnedHook(tg, f)
		}
		n, err := RealizeOps(tg, f)
		if err != nil {
			return nil, named(name, err)
		}
		if n > 0 {
			leg = Decide(tg, f, checked)
			// ι's IMAGE IS AN IR LIKE ANY OTHER: a substituted term's host call
			// may take the unsigned word (a 64-bit unsigned C type, ADR 0126:
			// region's HeapAlloc and VirtualAlloc, whose SIZE_T is 0..2^64-1 on
			// LLP64), so the realization of each value is chosen on it too.
			if !PlantNoWordsOnImage {
				if changed, err := SelectWordsOnImage(tg, f); err != nil {
					return nil, refusedWords(tg, name, leg, checked, err)
				} else if changed {
					leg = Decide(tg, f, checked)
				}
			}
		}
		if tables == 0 && round > 0 || n == 0 {
			break
		}
		if round == 8 {
			return nil, fmt.Errorf("%s: a table's storage and ι reach no fixed point in 8 rounds (ADR 0092)", name)
		}
	}
	// THE OBLIGATION AT EACH CALL OF A PROGRAM FUNCTION (ADR 0101): its
	// arguments in its parameters' sets, on the function's final facts.
	if err := CheckCallSets(tg, f); err != nil {
		return nil, named(name, err)
	}
	return leg, nil
}

// A RESULT THAT CLAIMS NOTHING IS HELD AS ITS YIELDS ARE (ADR 0062 item 8; the rung's rule, big.go, one row down): where every
// yield is proven in U and one is outside S, the result is the unsigned word's, on a target whose U is its own (a pair's is
// the rung's, ADR 0151). A program's main, whose value was then io.print_int's n, yielded 1.6·10¹⁹ into an `int` result once a
// constant of U was U's literal (ADR 0211), refused where its value is no one's. PlantUnclaimedResultInS types it S again.
func resultsInU(tg *emit.Target, f *Func, sig *core.Sig) {
	if !tg.Word.Unsigned || tg.Word.Pair || PlantUnclaimedResultInS {
		return
	}
	fs := f.facts
	if len(fs) != f.NV() {
		fs = analyse(tg, f)
	}
	s := iv{lo: ei(tg.Word.Lo), hi: ei(tg.Word.Hi)}
	for j, ty := range f.Results {
		if tg.ValueType(ty) != "int" || !resultUnclaimed(sig, j) {
			continue
		}
		inU, past := true, false
		for _, args := range ownExits(f.Body, TYield) {
			if j >= len(args) || int(args[j]) >= len(fs) {
				inU = false
				break
			}
			x := fs[args[j]].v
			inU = inU && x.within(ep{}, u64Max)
			past = past || !x.bot && !x.within(s.lo, s.hi)
		}
		if inU && past {
			f.Results[j] = core.U64Type
		}
	}
}

// PlantUnclaimedResultInS keeps a result that claims nothing in the signed word whatever its yields
// (TestAnUnclaimedResultIsHeldAsItsYields).
var PlantUnclaimedResultInS bool

// theRung is the rung above the word (ADR 0034, 0079), one step for both pipelines, Entry's and the evaluator's Complete: the
// least set of values held exactly, on the decided function's facts, then decided again, with what it proves of a numeral
// result. Written twice, the evaluator's copy had lost the numeral result's claim and the traces of the rung's input.
func theRung(tg *emit.Target, f *Func, name string, sig *core.Sig, plan emit.BigPlan, checked bool, note func(Note)) (*Legality, error) {
	rhoTrace("rung", f)
	if RhoTrace != nil && RhoPredictedE != nil {
		RhoPredictedE[f] = predictedDoubles(tg, f)
	}
	n, err := SelectRung(tg, f, sig, plan)
	f.exactDemand, f.predictedE = nil, nil
	if err != nil {
		return nil, named(name, err)
	}
	if n > 0 {
		note(Note{Kind: NoteBig, N: n})
	}
	// decided again even where nothing is held exactly: the rung erases the ascriptions and renames what they named, and every
	// pass after reads the facts (a results-only plan skipping this gave SelectShifts stale facts, TestTheLoopRulesAreSound's
	// case 6)
	leg := Decide(tg, f, checked)
	// A NUMERAL'S RESULT IS A CLAIM ITS BODY PROVES (ADR 0072, on a table): every returned table's digits in [0, B), by its
	// stores
	for _, r := range f.Results {
		if r == NumeralType(tg) {
			if err := proveResultElems(tg, f, ei(0), digitMax(tg)); err != nil {
				return nil, fmt.Errorf("%s: a result held as a numeral: %v", name, err)
			}
			break
		}
	}
	return leg, nil
}

// makesWord says f makes a word, an `ascii` call.
func makesWord(f *Func) bool {
	found := false
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if r.Stmts[i].Op == OCall && r.Stmts[i].Name == "ascii" {
				found = true
			}
		}
	})
	return found
}

// noWorse says a decision b proves everything a proved: no more unproven, trapped or untrapped operations, no more sizes
// unproven, and as many loops proven to stop.
func noWorse(b, a *Legality) bool {
	return len(b.Unproven) <= len(a.Unproven) && b.Trapped <= a.Trapped && len(b.Untrapped) <= len(a.Untrapped) &&
		len(b.SizeUnproven) <= len(a.SizeUnproven) && b.Loops-b.Halts <= a.Loops-a.Halts && b.Unheld <= a.Unheld
}

// named is err said of the function name, once: a pass that refuses a statement has said it, with the statement's line.
func named(name string, err error) error {
	if s := err.Error(); strings.HasPrefix(s, name+", ") || strings.HasPrefix(s, name+": ") || opensAtALine.MatchString(s) && !PlantLineNamedTwice {
		return err
	}
	return fmt.Errorf("%s: %w", name, err)
}

// opensAtALine is a refusal that opens with the definition its line is in, which may be another than the function it was met in (Func.at).
var opensAtALine = regexp.MustCompile(`^[^ :]+, line \d+`)

// PlantLineNamedTwice names the function a refusal was met in before the definition its line is in, `main: report, line 26` (TestARefusalNamesTheFunctionItsLineIsIn).
var PlantLineNamedTwice bool
