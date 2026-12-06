package emit

import (
	"oroboros/core"
)

// Refinement checking, per docs/spec/refinements.md.
//
// This closes the first of the two holes shaped like a refinement: `aindex` is
// Tier 1 only WITHIN BOUNDS, and outside them Go panics, Java throws, and
// JavaScript silently returns `undefined` (primitives.md §2). Until now that
// obligation was documented and unchecked.
//
// It is a correctness deliverable, not a speed one. The bounds-check
// PERFORMANCE win was collected as an emitter pattern with no types at all
// (bce-2026-08-15.md), and types-direction §2.2 was explicit that a type system
// must not be justified by cases the emitter can already see.

type refiner struct {
	tgt   *Target
	notes []string // refinements propagated rather than proven

	// syms are the parameters whose set is a pure arrow, function symbols of
	// the logic (ArrowSymbols, ADR 0178)
	syms map[string]bool
	// rankable are those of two arguments over one domain, each mapped to it
	// (nil for ℤ), and rankOK each one's license, φ ⊨ T≲, once proven or
	// refused (ADR 0180, 0181)
	rankable map[string]*core.Term
	rankOK   map[string]bool

	// storeDefs are the buffers' versions a let names, each the store that made it.
	storeDefs map[string]*core.Term
	// letDefs are the pure definitions of let-bound names, x ≐ e, for the
	// logic's translation (ADR 0145)
	letDefs map[string]*core.Term
	// ruleDefs are the tables let-bound from a rule, alloc(table(n, f))
	ruleDefs map[string]*core.Term

	// storing is set while a store's domain is owed, so its refusal says
	// store and not indexing (indexWhat).
	storing bool

	// lentAs is, for a lent λ's buffer parameter (emit/lend.go), the buffer it
	// stands for at the call: a message names the program's h, not #lp1, a
	// binder no program wrote (the book's finding 129's rule)
	lentAs map[string]*core.Term

	// A FORMULA INVARIANT (ADR 0145 stage 3): handed from its mark to the loop
	// under it (nextFInv), assumed in the body, and owed at every `again` of
	// that loop, the innermost formula invariant first (fInvs, by depth)
	nextFInv *fInv
	fInvs    []*fInv

	// A STATED LOOP INVARIANT (j.md §2.8): nextInv is handed from its mark to
	// the loop under it, loopInv and peelInv set around that loop's Houdini
	// calls, and invKept says whether every conjunct survived them.
	nextInv, loopInv, peelInv *core.Term
	cellSets                  map[string]string       // a fresh cell's set, by its reference's name
	cellNats                  map[string]bool         // a cell whose every value is a natural, by its reference's name (cellnat.go)
	structRefs                map[string][]*core.Term // a struct reference's leaves, by its name (ADR 0136 item 1)
	strChoices                map[string][]*core.Term // a name's finitely many values, a literal table's entries (ADR 0163)
	litTables                 map[string]*core.Term   // a name bound to a literal table, by a let (ADR 0163)
	refTerms                  map[string]*core.Term   // a name bound to a struct's reference, the whole term (ADR 0164)
	structCalls               map[string]structCall   // a host call a struct's reference was lent to, by the reference's name (ADR 0168)
	invKept                   bool

	// mapBinders are the names bound to a map, a build-map's binder and the
	// loop variables it threads: Houdini's |dom m| ≤ v template is asked of
	// these (maps.md §6).
	mapBinders map[string]bool

	// bound is every name introduced by a binder. It is what tells a TABLE
	// from anything else in operator position: `(a i)` is an indexing when `a`
	// is a local, and `(again …)` is a jump. Without it `again` looked like a
	// table, because it is not a declared primitive either — found by the
	// existing refinement tests the moment indexing became application.
	bound map[string]bool

	// undeclared are the definition's parameters no header gives a set. Applied
	// to one argument, such a parameter is read as a table (tables.md §3.2), and
	// a refusal of that reading says so, since it may be a function: a table's
	// read and a function's call are one form, and only a set tells them apart.
	undeclared map[string]bool

	// pure is the atom signature Σ every linear reading here uses (linear.go,
	// atoms), so a contract assumed about a pure call and a goal mentioning it
	// name one variable.
	pure atoms

	// probe is set on a DRY walk, one that proves nothing and refuses nothing:
	// it exists to read the facts in scope at a loop's back edges, for the
	// invariant check in `iterate`. An undischarged obligation there is not an
	// error — the real walk will meet it — and `onAgain` is told the facts at
	// every `again` of the loop being probed (loopDepth 0), not of a nested one.
	probe     bool
	onAgain   func(args []*core.Term, f *facts)
	loopDepth int

	// requires collects the contract marks this walk cannot prove (ADR 0028,
	// requires.go). Set only on DischargeRequires' top-level walk, so the dry
	// walks a loop spawns decide nothing.
	requires *[]requireFail

	// splitFresh numbers the names provedBySplit gives a `let`'s binder, so a
	// split never captures a name in the goal around it.
	splitFresh int

	// probeDepth is how many dry walks enclose this one. A loop met inside a
	// probe still gets its invariants and its result summary — a step that reads
	// a scanner's result needs the scanner's summary — but only to a fixed depth,
	// so the rounds do not multiply without bound.
	probeDepth int

	// bodyFacts remembers the facts `iterate` established for a loop's body,
	// keyed by the loop's lambda, so a `let` summarising that loop's RESULT does
	// not run the invariant fixpoint a second time.
	bodyFacts map[string]*facts

	// memo is SHARED by a root refiner and every dry walk under it — see
	// refineMemo. bodyFacts is per refiner, and each Houdini round builds a
	// fresh dry one, so without this a nested loop's fixpoint restarted from
	// nothing in every round of the loop around it.
	memo *refineMemo
	// rangeDef is the definition a residual range mark belongs to, while its
	// where-mark form is decided (requireMark): its label is a sentence.
	rangeDef string
}

// refineMemo holds what one Refine computes more than once and may reuse.
//
// houdini is loopInvariants' answer — the invariants that survived — keyed by
// the loop, its initial values, BOTH fact sets and the probe depth. THEOREM:
// loopInvariants is a function of exactly those inputs, up to renaming of the
// dry walks' fresh binders. Its candidates are generated from lam, inits, f and
// g; each is kept or dropped by entailments under facts derived from the same;
// the depth decides where nested probes stop. The candidates mention only
// lam's own parameters, which the key contains, so the answer does not depend
// on the fresh names. So a hit returns exactly what recomputing would.
//
// Measured on the tokeniser (tokenize-compile-2026-09-23): 285 nested fixpoints
// were 60 distinct computations, and 20 top-level ones were 5.
type refineMemo struct {
	houdini map[string][]*core.Term
	// summary is summarizeNamed's answer for a loop it had to walk in a dry
	// refiner: the facts about the bound name that survived, and the name they
	// were computed for. THEOREM: summarizeLoop's candidates are 0 ≤ x, x ≤ s and
	// s ≤ x over frames s of the loop, and each is kept iff it is proven at every
	// exit with the exit's value SUBSTITUTED for x — so x occurs in the answer
	// only as a name, and the answer is a function of the loop, the facts at the
	// binding, the facts it is assumed into and the depth. A hit renames x.
	summary map[string]summaryMemo
}

type summaryMemo struct {
	x    string
	kept []*core.Term
}

// PlantOverIgnored reads no callback's `over` in the refinement layer: its
// parameters bound by nothing of their tables (TestACallbackOverATable).
var PlantOverIgnored bool

// PlantTableSetUnassumed assumes no table parameter's element set, as before:
// TestATablesSetIsAFormula must see `h[t[i]]` refused again.
var PlantTableSetUnassumed bool

// PlantTableSetNarrowed assumes each table parameter's elements one below
// their declared top: TestATablesSetIsAFormula must see a store past h's end,
// t ∈ Array(0..16) into 16 elements, accepted, which is false.
var PlantTableSetNarrowed bool

// assume records a `where` clause as facts. An EQUALITY becomes a
// substitution rather than two inequalities, which is what lets
// `(int.eq (alen p) (alen q))` discharge an obligation about q from a fact
// about p — the two-array case every real program has.
// erasedAnd matches a conjunction as the reader leaves it: `(if p q false)`.
//
// Target-free on purpose. The connectives are erased by the READER, which emits
// the language's own `if`, so a `where` written by a programmer always carries
// that name — there is no host spelling to look up and no target to thread in.
//
// `or` is deliberately NOT matched: a disjunction cannot be assumed as facts
// without a case split, and the fragment is conjunctive. Falling through
// assumes nothing, which is the conservative direction.
//
// `(if p false true)` — `not` — is not matched either, its third argument being
// `true`.
func erasedAnd(t *core.Term) (*core.Term, *core.Term, bool) {
	if t == nil || t.Kind != core.KApp || t.Op().Kind != core.KName {
		return nil, nil, false
	}
	if !isOp(t.Op().Name, "if") {
		return nil, nil, false
	}
	a := t.Args()
	if len(a) != 3 || a[2].Kind != core.KBool || a[2].IsTrue() {
		return nil, nil, false
	}
	return a[0], a[1], true
}

// erasedOr reads `(if a true b)`, the reader's `(or a b)`.
func erasedOr(t *core.Term) (*core.Term, *core.Term, bool) {
	if t == nil || t.Kind != core.KApp || t.Op().Kind != core.KName || !isOp(t.Op().Name, "if") {
		return nil, nil, false
	}
	a := t.Args()
	if len(a) != 3 || a[1].Kind != core.KBool || !a[1].IsTrue() {
		return nil, nil, false
	}
	return a[0], a[2], true
}

// A GOAL BUILT FROM LINEAR ATOMS BY ∧ AND ∨ is decided by the right-hand rules
// of Gentzen's sequent calculus (1935):
//
//	Γ ⊢ A ∧ B   iff  Γ ⊢ A  and  Γ ⊢ B
//	Γ ⊢ A ∨ B   if   Γ ⊢ A,  or  Γ ⊢ B,  or  A ∨ B ∈ Γ  (an assumption, the same term)
//
// Sound, and incomplete in one named way: a disjunctive FACT is never split, so
// Γ = {c ≤ 5 ∨ c ≥ 9} proves c ≠ 7 only if the goal is that same term. The
// fragment the layer decides is conjunctions of linear inequalities (§3), and
// a disjunction reaches it only as a goal: `d ≠ 0` was the one case, handled
// the same way (entailsEither), before Scalar needed the general rule.

// transparent reads through a term that is the identity on its value: a claim,
// (the S e), and an obligation's marks, (#req … e) and (#reqw "def" cond e),
// each decided apart. It returns the value and whether t was one.
func transparent(t *core.Term) (*core.Term, bool) {
	if t == nil || t.Kind != core.KApp || t.Op().Kind != core.KName {
		return nil, false
	}
	a := t.Args()
	switch {
	case t.Op().Name == core.AscribeName && len(a) == 2 && a[0].Kind == core.KStr:
		return a[1], true
	case t.Op().Name == core.RequireName && len(a) == 4:
		return a[3], true
	case t.Op().Name == core.RequireWhereName && len(a) == 3:
		return a[2], true
	}
	return nil, false
}

// conjuncts are a formula's conjuncts, `a && b` being D's (if a b false).
func conjuncts(t *core.Term) []*core.Term {
	if a, b, ok := conjunction(t); ok {
		return append(conjuncts(a), conjuncts(b)...)
	}
	return []*core.Term{t}
}

// fInv is a loop's formula invariant: the λ over its variables, their positions
// among the loop's, the loop's depth, and whether every `again` kept it.
type fInv struct {
	inv    *core.Term
	at     []int
	depth  int
	kept   bool
	proven bool // an instance's, proven at its definition: owed at no `again`
}
