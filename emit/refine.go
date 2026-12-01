package emit

import (
	"fmt"
	"math/big"
	"strings"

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

func (r *refiner) lin(t *core.Term) (*linear, bool) { return asLinearIn(r.pure, t) }

// pureAtoms is Σ for a target: an application of a declared PURE host primitive
// — an `expr` — that is not an operator the fragment already interprets or keeps
// opaque on purpose. Arithmetic, masks and shifts stay out, so `(* x y)` and a
// non-literal `%` are exactly as opaque as they were; so do comparisons and
// connectives, which are propositions rather than terms.
// pureAtomsFor is pureAtoms answering numQuery for t's names of sort N.
func pureAtomsFor(tgt *Target, sig *core.Sig, t *core.Term) atoms {
	base := pureAtoms(tgt)
	if tgt == nil || base == nil {
		return base
	}
	nums := NumNames(tgt, sig, t)
	syms := ArrowSymbols(sig)
	return func(op string) bool {
		if name, ok := strings.CutPrefix(op, numQuery); ok {
			return nums[name]
		}
		if syms[op] {
			return true
		}
		return base(op)
	}
}

// ArrowSymbols are a definition's parameters whose set is a `pure` arrow (ADR
// 0178): each a function symbol of the logic, uninterpreted, so its two
// applications at equal arguments are one value (congruence), a ∀ over its
// arguments is instantiated at them (sorted-research §3.1), and a let of its
// application is its name's meaning. An arrow that does not claim purity
// gives none of this: two of its applications are two evaluations, which a
// λ writing a cell (ADR 0144) tells apart.
func ArrowSymbols(sig *core.Sig) map[string]bool {
	if sig == nil || PlantArrowPurityIgnored {
		return nil
	}
	var out map[string]bool
	for _, p := range sig.Params {
		if p.Arrow == nil {
			continue
		}
		if _, _, pure := core.ArrowParts(p.Arrow); pure {
			if out == nil {
				out = map[string]bool{}
			}
			out[p.Name] = true
		}
	}
	return out
}

// ArrowRankable are the pure arrows' parameters of two arguments over one
// domain S, each mapped to S, or to nil where S is all of ℤ: those the rank
// reading may read (ADR 0180, 0181). On S ⊊ ℤ the reading is guarded by
// membership, so S must be a set the guard states exactly, a range; a domain
// it cannot state is not read.
func ArrowRankable(sig *core.Sig) map[string]*core.Term {
	if sig == nil || PlantArrowPurityIgnored {
		return nil
	}
	var out map[string]*core.Term
	for _, p := range sig.Params {
		if p.Arrow == nil {
			continue
		}
		sets, _, pure := core.ArrowParts(p.Arrow)
		if !pure || len(sets) != 2 || core.ShowTerm(sets[0]) != core.ShowTerm(sets[1]) {
			continue
		}
		s := sets[0]
		ty := core.TypeName(s)
		lo, hi, ok := core.RangeEnds(ty)
		var dom *core.Term
		switch {
		case ty == "int" || ty == "any" || ty == "Int" || (ok && lo == nil && hi == nil && strings.HasPrefix(ty, "int ")):
			dom = nil // ℤ
		case ok && strings.HasPrefix(ty, "int ") && (lo == nil || lo.IsInt64()) && (hi == nil || hi.IsInt64()):
			if PlantRankOverZOnly {
				continue
			}
			// a range, as the logic's sets and memberTerm read it: lo..hi,
			// an omitted end ∓inf
			end := func(e *big.Int, inf string) *core.Term {
				if e == nil {
					return core.Name(inf)
				}
				return core.Int(e.Int64())
			}
			dom = core.App(core.Name(".."), end(lo, "-inf"), end(hi, "+inf"))
		default:
			continue
		}
		if out == nil {
			out = map[string]*core.Term{}
		}
		out[p.Name] = dom
	}
	return out
}

// PlantRankOverZOnly reads a comparator through a rank only over ℤ, as before
// ADR 0181: a chain over 0..9 is then past the budget and refused
// (TestARankOverARangeIsGuarded).
var PlantRankOverZOnly bool

// PlantArrowPurityIgnored reads no parameter as a function symbol: a pure
// comparator's laws then prove nothing at its definition, and max2's `ensure`
// is refused (TestAComparatorIsAPureArrow).
var PlantArrowPurityIgnored bool

func pureAtoms(tgt *Target) atoms {
	if tgt == nil {
		return nil
	}
	return func(op string) bool {
		// A TABLE'S NAME (readQuery): any name in operator position that is not a
		// primitive. A residual is first-order, so `(x i)` with x no primitive is
		// a read of the table x (or a map's) — never a function call.
		if name, isRead := strings.CutPrefix(op, readQuery); isRead {
			if _, prim := tgt.Prims[name]; prim || name == "" || name[0] == '#' || structuralName[name] {
				return false
			}
			return true
		}
		p, ok := tgt.Prims[op]
		if !ok || !p.Pure || p.Kind != "expr" || isLenOp(op) ||
			arithOp(op, 1) != "" || arithOp(op, 2) != "" {
			return false
		}
		for _, w := range []string{"lt", "le", "gt", "ge", "eq", "ne", "and", "or", "not", "if"} {
			if isOp(op, w) {
				return false
			}
		}
		return true
	}
}

// Refine discharges every refinement obligation in a residual.
//
// `sig` supplies the assumptions: a definition may assume its own `where`, and
// that is how a precondition moves to the caller.
func Refine(tgt *Target, what string, sig *core.Sig, t *core.Term) ([]string, error) {
	if err := Undecided(what, t); err != nil {
		return nil, err
	}
	t = Unscope(tgt, sig, t)
	r := &refiner{tgt: tgt, pure: pureAtomsFor(tgt, sig, t), memo: &refineMemo{
		houdini: map[string][]*core.Term{}, summary: map[string]summaryMemo{}}}
	f := newFacts()
	f.pure = r.pure
	if t.Kind == core.KFn {
		r.undeclared = map[string]bool{}
		for i, name := range t.Params {
			if sig == nil || i >= len(sig.Params) || sig.Params[i].Type == "" || sig.Params[i].Type == "any" {
				r.undeclared[name] = true
			}
		}
	}

	if t.Kind == core.KFn && sig != nil {
		// The signature names parameters independently of the definition, so
		// the `where` is RENAMED into the definition's names before it is
		// assumed — not merely accompanied by an equality between them.
		//
		// The equality is not enough, and the reason is worth stating: a length
		// is an OPAQUE VARIABLE in the linear fragment, spelled `go.len(p)`,
		// and substituting `p → a` cannot reach inside that string. So
		// `(where (== (len p) (len q)))` on a definition written `(fn (a b) …)`
		// discharged nothing. It never showed up while the gauntlet's `dot`
		// used the same names in both places, and appeared the moment one
		// program did not.
		sub := map[string]*core.Term{}
		for i, name := range t.Params {
			if i < len(sig.Params) && sig.Params[i].Name != "" && sig.Params[i].Name != name {
				sub[sig.Params[i].Name] = core.Name(name)
				f.assumeEQ(sig.Params[i].Name, variable(name))
			}
		}
		if sig.Where != nil {
			assume(f, core.Rename2(sig.Where, sub))
		}
		// A TABLE'S SET IS A FORMULA (callbacks-buffer-research §2): a
		// parameter t ∈ Array(lo..hi) is ∀ k ∈ 0..len(t) − 1 : lo <= t(k) <=
		// hi, the array property fragment's universal (Bradley, Manna and
		// Sipma 2006), assumed where a `where` is, since an entry point's sets
		// are assumed and a kept definition's are each call's obligation (ADR
		// 0028). The IR's intervals read the same set off the parameter's type,
		// so the two routes decide on one premise, as seedResultSets makes them
		// for a host's result: `h[t[i]]` was refused here while `s + t[i]` was
		// proven there.
		for i, name := range t.Params {
			if i < len(sig.Params) {
				if phi := tableSetFormula(tgt, sig.Params[i].Type, name); phi != nil {
					assume(f, phi)
				}
			}
		}
	}
	// `lang`'S FACTS, INSTANTIATED ONCE AT THE ROOT on every term of the program
	// (emit/fact.go, lang-facts.oro). A DECLARED SOUND AXIOM, NEVER A SEARCH —
	// decidability-map.md's rule for the nonlinear fragment: an operation outside
	// the fragment ENTAILS something inside it, and a local extension instantiated
	// on present terms is complete for it.
	//
	// At the root because a quotient in a loop's GUARD never reaches `walk` —
	// `loopLike` turns a guard into a fact directly — so an axiom added where the
	// term is met is an axiom the one program that needs it never sees.
	//
	// It is what a flattened product needs. `((sp w) 1)` becomes
	// `(sp (+ (* 2 w) 1))` guarded by `w < (len sp)/2`, and without `div-floor`
	// the two facts share no variable: the quotient is an unknown, and nothing
	// says it has anything to do with the length it came from.
	seedFacts(f, t, langFacts)
	seedInsertSizes(r.tgt, f, t)
	seedResultSets(r.tgt, f, t)

	if err := r.walk(t, f); err != nil {
		return r.notes, fmt.Errorf("%s: %w", what, err)
	}
	return r.notes, nil
}

// lendCall walks a call of a lending variant (lend.go): its arguments, the λ
// at its callback parameter with its last parameter, the lent buffer, of the
// lent operand's length, since every store is len-preserving (len ∘ set = len
// ∘ π₁, the store law), so a store into it owes the operand's domain. done is
// false for any other term.
func (r *refiner) lendCall(t *core.Term, f *facts) (bool, error) {
	if t.Kind != core.KApp || len(t.Kids) == 0 || t.Kids[0].Kind != core.KName {
		return false, nil
	}
	p, ok := r.tgt.Prims[t.Kids[0].Name]
	if !ok || p.LendOf == "" && len(p.Over) == 0 && !r.tgt.givesClaim(p) || p.LendOf != "" && p.LendArg+1 >= len(t.Kids) {
		return false, nil
	}
	var lent *core.Term
	if p.LendOf != "" {
		lent = t.Kids[p.LendArg+1]
	}
	for i, a := range t.Kids[1:] {
		if a.Kind != core.KFn || i >= len(p.Args) || !strings.HasPrefix(p.Args[i], CallbackPrefix) || len(a.Params) == 0 {
			if err := r.walk(a, f); err != nil {
				return true, err
			}
			continue
		}
		g := f.clone()
		if lent != nil && !PlantLentLengthDropped {
			r.assumeLength(g, a.Params[len(a.Params)-1], lent)
		}
		if lent != nil && lent.Kind == core.KName {
			if r.lentAs == nil {
				r.lentAs = map[string]*core.Term{}
			}
			r.lentAs[a.Params[len(a.Params)-1]] = lent
		}
		// A CALLBACK OVER TABLES (Prim.Over): its j-th parameter is an element
		// of its table, a(j) at some index, so the table's set, a formula in Γ
		// (a parameter's, a literal's hull, a host's declared result), holds of
		// it: the universal instantiated at the element the host passes
		if ks, over := p.Over[i]; over && !PlantOverIgnored {
			for j, k := range ks {
				if j >= len(a.Params) || k < 0 || k+1 >= len(t.Kids) {
					continue
				}
				x := core.Name(a.Params[j])
				for _, phi := range f.formulas {
					tab, lo, hi, ok := ElementsOf(phi)
					if !ok || !tab.Equal(t.Kids[k+1]) {
						continue
					}
					if lo != nil {
						assume(g, core.App(core.Name("<="), core.Int(lo.Int64()), x))
					}
					if hi != nil {
						assume(g, core.App(core.Name("<="), x, core.Int(hi.Int64())))
					}
				}
			}
		}
		// what the host promises of what it gives the λ (ADR 0200)
		if given := r.tgt.Callbacks[strings.TrimPrefix(p.Args[i], CallbackPrefix)].Given(a.Params); given != nil {
			assume(g, given)
		}
		for _, n := range a.Params {
			r.markName(n)
		}
		if err := r.walk(a.Body(), g); err != nil {
			return true, err
		}
	}
	return true, nil
}

// PlantOverIgnored reads no callback's `over` in the refinement layer: its
// parameters bound by nothing of their tables (TestACallbackOverATable).
var PlantOverIgnored bool

// PlantLentLengthDropped gives the lent buffer no length, in the λ and after
// the call: TestABufferWrittenInAnOrderedHost must see the histogram's store
// refused again, its domain unknown.
var PlantLentLengthDropped bool

// tableSetFormula is the formula of t ∈ Array(S), S an integer range with at
// least one end: ∀ k ∈ 0..len(t) − 1 : lo <= t(k) && t(k) <= hi, each
// unbounded end's conjunct left out. Nil for any other set, a table of tables
// included, whose element is no integer.
func tableSetFormula(tg *Target, ty, t string) *core.Term {
	if PlantTableSetUnassumed {
		return nil
	}
	elem, ok := tg.tableElem(ty)
	if !ok {
		return nil
	}
	lo, hi, ok := core.RangeEnds(elem)
	if !ok {
		return nil
	}
	if PlantTableSetNarrowed && hi != nil && hi.Sign() > 0 {
		hi = new(big.Int).Sub(hi, big.NewInt(1))
	}
	return elementsIn(core.Name(t), lo, hi)
}

// elementsIn is ∀ k ∈ 0..len(t) − 1 : lo <= t(k) && t(k) <= hi, the formula of
// t ∈ Array(lo..hi), each nil end's conjunct left out; nil where both are nil
// or an end is past int64.
func elementsIn(t *core.Term, lo, hi *big.Int) *core.Term {
	if lo == nil && hi == nil || lo != nil && !lo.IsInt64() || hi != nil && !hi.IsInt64() {
		return nil
	}
	return readsIn(t, func(k *core.Term) *core.Term { return core.App(t, k) }, lo, hi)
}

// readsIn is elementsIn of what `of` reads at each index of t, its ends of any size: what a call owes
// is owed whatever the word is (the book's finding 224), where what a body assumes is a fact the logic holds.
func readsIn(t *core.Term, of func(k *core.Term) *core.Term, lo, hi *big.Int) *core.Term {
	if lo == nil && hi == nil || core.PlantHoistedPastWord && (lo != nil && !lo.IsInt64() || hi != nil && !hi.IsInt64()) {
		return nil
	}
	const k = "#tk"
	read := of(core.Name(k))
	var parts []*core.Term
	if lo != nil {
		parts = append(parts, core.App(core.Name("<="), core.IntLiteral(lo.String()), read))
	}
	if hi != nil {
		parts = append(parts, core.App(core.Name("<="), read, core.IntLiteral(hi.String())))
	}
	body := parts[0]
	if len(parts) == 2 {
		body = core.App(core.Name("if"), parts[0], parts[1], core.Bool(false))
	}
	set := core.App(core.Name(".."), core.Int(0), core.App(core.Name("-"), core.App(core.Name("len"), t), core.Int(1)))
	return core.App(core.Name(core.ForallName), set, core.Fn([]string{k}, body))
}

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

func assume(f *facts, where *core.Term) {
	// A FORMULA OF THE LOGIC IS KEPT WHOLE (ADR 0145): the linear fragment
	// reads none of it, and the array property fragment's procedure reads it,
	// a ∀ a schema instantiated over the index set. It is read whole, its
	// conjuncts without a quantifier included (cstrlen's b[r] = 0, a read the
	// linear fragment holds no atom for), and each conjunct without one is a
	// linear fact too: a primitive's `where` is decided on the linear facts
	// alone, as a segment's formation 0 ≤ r after GetWindowTextA's promise is
	// (the save program, handle-2026-11-20).
	if core.HasFormula(where) {
		f.formulas = append(f.formulas, where)
		if !PlantFormulaConjunctionWhole {
			for _, c := range conjuncts(where) {
				if !core.HasFormula(c) {
					assume(f, c)
				}
			}
		}
		return
	}
	// A CONJUNCTION IS ASSUMED CONJUNCT BY CONJUNCT, and it has to be matched in
	// its ERASED form.
	//
	// `and` does not survive the reader (ADR 0017): `(and a b)` is `(if a b
	// false)` by the time anything here sees it, so the named match below never
	// fires and this branch was doing the work alone — except it was not there.
	//
	// What that cost was NON-MONOTONIC and is the worst shape a prover can
	// have: `(where (!= b 0))` discharged a division and
	// `(where (and (!= b 0) (<= 0 a)))` did NOT. Adding a TRUE fact lost the
	// proof. The reason is that a conjunction only reached the solver through
	// `obligation`, which is all-or-nothing — a disequality is outside the
	// linear fragment, so one `!=` conjunct threw away every conjunct including
	// itself.
	//
	// Assuming each side separately lets each be taken by whichever mechanism
	// fits it: `!=` as an opaque atom, a linear bound as a linear bound.
	if a, b, ok := erasedAnd(where); ok {
		assume(f, a)
		assume(f, b)
		return
	}
	// The NAMED form, for a target that declares its own `and`. None of the
	// four does — declaring a boolean name is an error (ADR 0017) — so this is
	// unreachable today and is kept only so that the rule reads completely.
	if where.Kind == core.KApp && where.Op().Kind == core.KName &&
		isOp(where.Op().Name, "and") && len(where.Args()) == 2 {
		assume(f, where.Args()[0])
		assume(f, where.Args()[1])
		return
	}
	if where.Kind == core.KApp && where.Op().Kind == core.KName &&
		isOp(where.Op().Name, "eq") && len(where.Args()) == 2 {
		a, ok1 := f.lin(where.Args()[0])
		b, ok2 := f.lin(where.Args()[1])
		if ok1 && ok2 {
			if name, ok := isVar(b); ok {
				f.assumeEQ(name, a)
				return
			}
			if name, ok := isVar(a); ok {
				f.assumeEQ(name, b)
				return
			}
		}
	}
	if k, ok := neKey(where); ok {
		f.assumeOpaque(k)
		strictFromDisequality(f, where)
		return
	}
	if goals, ok := f.oblig(where); ok {
		for _, g := range goals {
			f.assumeLE(g, "assumed "+g.String()+" <= 0")
		}
		return
	}
	// A SQUARE is outside the linear fragment, but it entails a linear fact,
	// and over the integers it entails one unconditionally: `x <= x*x` for
	// every x. For x >= 1 the square dominates; for x <= 0 the square is
	// non-negative and x is not; and 0 <= 0. So from `x*x < e` we get
	// `x <= x*x <= e-1`, hence `x < e`.
	//
	// This is `narrowSquare`'s insight (emit/interval.go) arriving in the
	// decision procedure, and it is what a sieve needs: the outer loop is
	// bounded by `i*i < n` and indexes an array of length n, so `i < n` is the
	// bounds proof and there is no other route to it.
	if e, ok := squareBound(where); ok {
		f.assumeLE(e, "assumed "+e.String()+" <= 0 (x <= x*x)")
	}
	// Outside the fragment. Kept, not dropped: refinements.md §3 says an opaque
	// term is propagated and matched by name, and dropping it also made the
	// diagnostic claim nothing was known when the program had declared a
	// `where`.
	f.assumeOpaque(opaqueKey(where))
}

// strictFromDisequality is a disequality beside an order (claimsdemand-2026-10-13).
// Over ℤ, a ≠ b is the disjunction a < b ∨ a > b, and the fragment keeps no
// disjunction as a fact (§3b); but when the facts refute one side the other is
// a conjunct: a ≤ b ∧ a ≠ b ⟺ a < b ⟺ a − b + 1 ≤ 0, and symmetrically. So
// `k ≥ 0` and the guard ¬(k = 0) give `k ≥ 1`, which Fourier–Motzkin over ℚ,
// reading no ≠, could not. It needs the order known when the disequality is
// assumed: an order assumed after it strengthens nothing, which loses a proof
// and never makes a false one.
func strictFromDisequality(f *facts, ne *core.Term) {
	lo, hi, ok := disequality(ne) // a − b + 1 ≤ 0 is a < b; b − a + 1 ≤ 0 is a > b
	if !ok {
		return
	}
	// NOT ON A READ, directly or through the name a `let` gave it: a parser's
	// every byte test is a disequality on a read, an atom since §5e, and two
	// entailments each cost the sweep more than any proof they gave; this rule
	// was measured, and kept, before reads were atoms.
	for v := range f.substitute(lo).coef {
		if strings.HasPrefix(v, "read(") {
			return
		}
	}
	weak := func(strict *linear) *linear { return strict.clone().addScaled(constant(1), -1) }
	switch {
	case plantDisequalityFault || f.entails(weak(lo)):
		f.assumeLE(lo, "assumed "+lo.String()+" <= 0 (a disequality beside an order)")
	case f.entails(weak(hi)):
		f.assumeLE(hi, "assumed "+hi.String()+" <= 0 (a disequality beside an order)")
	}
}

// plantDisequalityFault is a planted fault for TestADisequalityBesideAnOrderIsStrict:
// it takes a < b from a ≠ b alone, which the test must catch.
var plantDisequalityFault = false

// squareBound reads `(< (* x x) e)` or `(<= (* x x) e)` and returns the linear
// goal for `x < e` (respectively `x <= e`), using `x <= x*x`. The comparison
// may be written either way round.
func squareBound(t *core.Term) (*linear, bool) {
	if t.Kind != core.KApp || t.Op().Kind != core.KName || len(t.Args()) != 2 {
		return nil, false
	}
	op := t.Op().Name
	sq, other, strict := t.Args()[0], t.Args()[1], false
	switch {
	case isOp(op, "lt"):
		strict = true
	case isOp(op, "le"):
	case isOp(op, "gt"):
		sq, other, strict = other, sq, true
	case isOp(op, "ge"):
		sq, other = other, sq
	default:
		return nil, false
	}
	x, ok := isSquare(sq)
	if !ok {
		return nil, false
	}
	e, ok := asLinear(other)
	if !ok {
		return nil, false
	}
	// x - e (+ 1 when strict) <= 0
	g := variable(x).addScaled(e, -1)
	if strict {
		g = g.addScaled(constant(1), 1)
	}
	return g, true
}

// isSquare recognises `(* x x)` for a plain variable x.
func isSquare(t *core.Term) (string, bool) {
	if t.Kind != core.KApp || t.Op().Kind != core.KName || !isOp(t.Op().Name, "mul") ||
		len(t.Args()) != 2 {
		return "", false
	}
	a, b := t.Args()[0], t.Args()[1]
	if a.Kind == core.KName && b.Kind == core.KName && a.Name == b.Name {
		return a.Name, true
	}
	return "", false
}

func (r *refiner) walk(t *core.Term, f *facts) error {
	switch t.Kind {
	case core.KInt, core.KDec, core.KStr, core.KBool, core.KName:
		return nil
	case core.KFn:
		for _, n := range t.Params {
			r.markName(n)
		}
		return r.walk(t.Body(), f)
	}

	if core.IsRequire(t) || core.IsRequireWhere(t) {
		return r.requireMark(t, f)
	}
	if done, err := r.lendCall(t, f); done {
		return err
	}
	op := t.Op()
	// A TABLE WRITTEN AS ITS GRAPH, INDEXED: ((array e…) i) is an indexing,
	// whatever the table's spelling, so its domain condition 0 ≤ i < len is
	// owed as a name's is. δ and β put a literal where a name stood (a
	// constant table unfolded at its use); lowering refused that shape until
	// local-2026-10-08, and the refusal hid that no obligation was ever made
	// for it.
	if op.Kind == core.KApp && op.Op().Kind == core.KName && len(t.Args()) == 1 {
		if p, isPrim := r.tgt.Prims[op.Op().Name]; isPrim && p.Kind == "array" {
			if err := r.indexObligation(op, t.Args()[0], f); err != nil {
				return err
			}
			if err := r.walk(op, f); err != nil {
				return err
			}
			return r.walk(t.Args()[0], f)
		}
	}
	if op.Kind != core.KName {
		// AN OPERATOR THAT IS NOT A NAME IS STILL A TERM WITH OBLIGATIONS IN IT.
		// A host call with several results is eliminated by applying it to its
		// continuation, `((p a…) (fn (x y) body))` (values.go, multiPrimCall),
		// and returning here skipped p's own `where`, its arguments and the
		// whole continuation — every file-reading program's body. Walking the
		// operator discharges the call; walking the argument walks the body.
		// More walking can only find more obligations, so this is sound in the
		// direction that matters (hex-2026-09-14 §3).
		//
		// ONE OPERATOR IS NOT AN INDEXING, and it is the MAP READ being
		// eliminated: `((m k) (fn (tag v) …))` (maps.md F2). A table's domain
		// condition is a proof and a map's is a VALUE, the option the
		// continuation takes apart, so `(m k)` carries no bounds obligation. It
		// is recognised without types: the read is not a primitive, and it is
		// applied to a function — which an ARRAY element never can be, because a
		// closure does not survive staging and a table's elements are data.
		if op.Kind == core.KApp && op.Op().Kind == core.KName && len(t.Args()) == 1 &&
			t.Args()[0].Kind == core.KFn {
			if _, isPrim := r.tgt.Prims[op.Op().Name]; !isPrim {
				for _, a := range op.Args() {
					if err := r.walk(a, f); err != nil {
						return err
					}
				}
				r.forget(t.Args()[0].Params...)
				r.readChoices(op, t.Args()[0])
				return r.walk(t.Args()[0], f)
			}
		}
		// A HOST CALL WITH SEVERAL RESULTS BINDS EACH ONE WITH ITS RANGE. A range in
		// a result position IS an `ensures` (scalarrange-2026-08-31), and a single
		// result's already reaches this layer as one; a tuple's components did not,
		// so `(b.Add64 x y c)`'s carry, declared (int 0 1), was "known: nothing" at
		// the next Add64's `carry ≤ 1` — a carry chain refused (mathbits-2026-09-23).
		// Each endpoint a term can state is assumed of its binder.
		if pr, args, k, ok := multiPrimCall(r.tgt, t); ok && k.Kind == core.KFn {
			if err := r.walk(op, f); err != nil {
				return err
			}
			r.forget(k.Params...)
			g := r.hostCallFacts(pr, args, k, f)
			// A LENT BUFFER'S VERSION AFTER THE CALL has its length (lend.go):
			// every store the λ made is len-preserving, len ∘ set = len ∘ π₁
			if pr.LendOf != "" && pr.LendArg < len(args) && len(k.Params) > 0 && !PlantLentLengthDropped {
				r.assumeLength(g, k.Params[0], args[pr.LendArg])
			}
			for _, n := range k.Params {
				r.markName(n)
			}
			return r.walk(k.Body(), g)
		}
		// A TUPLE FROM A LOOP OR A SCOPE: each name is bound as a `let` binds
		// the value of its projection Pⱼ, whose value is πⱼ of the producer's
		// (prodresult.go). So a frozen table component carries its length and
		// its content facts, and a count its linear facts, exactly as when the
		// producer returned one value (ADR 0031 §3, the component law).
		if prod, k, ok := tupleElim(r.tgt, t); ok {
			if err := r.walk(prod, f); err != nil {
				return err
			}
			g := f
			// THE PRODUCER'S TAIL, where it runs straight to it: its facts, and
			// each component equal to its binder (producerTail); a table's
			// formulas and guards renamed to the binder, a scalar by an equation
			if tg, comps, spine, ok := r.producerTail(prod, f); ok && len(comps) == len(k.Params) && !PlantProducerTailUnread {
				g = tg.clone()
				if !PlantSpineNamesShared {
					k = core.ApartFrom(k, spineApart(spine, k.Params, comps))
				}
				nf, ng := len(f.formulas), len(f.guards)
				ren := map[string]*core.Term{}
				for j, c := range comps {
					if c.Kind != core.KName {
						continue
					}
					ren[c.Name] = core.Name(k.Params[j])
					if e, ok := g.lin(c); ok {
						g.assumeEQ(k.Params[j], e)
					}
				}
				// the spine's own, past f's (clone's slices end at their length, so
				// f's are never written)
				fs := append(append([]*core.Term(nil), g.formulas[:nf]...), renameAll(g.formulas[nf:], ren)...)
				gs := append(append([]*core.Term(nil), g.guards[:ng]...), renameAll(g.guards[ng:], ren)...)
				g.formulas, g.guards = fs, gs
			}
			r.forget(k.Params...)
			for j, pj := range projections(r.tgt, prod, len(k.Params)) {
				// Pⱼ's loop is the producer's, walked under f: its head facts are
				// found by f, and hold under what the components before it added
				at := f
				if PlantSecondComponentForgotten {
					at = nil
				}
				g = r.letInnerAt(pj, k.Params[j], g, at)
				// a join's component is a conditional of its arms' values, for the logic
				if d, ok := r.armsValue(pj, 0); ok && isApp(d, "if", 3) && !PlantJoinsValueUnread {
					if r.letDefs == nil {
						r.letDefs = map[string]*core.Term{}
					}
					r.letDefs[k.Params[j]] = d
				}
			}
			for _, n := range k.Params {
				r.markName(n)
			}
			return r.walk(k.Body(), g)
		}
		if err := r.walk(op, f); err != nil {
			return err
		}
		for _, a := range t.Args() {
			if err := r.walk(a, f); err != nil {
				return err
			}
		}
		return nil
	}
	r.markBound(t)
	args := t.Args()
	if op.Name == "again" && r.onAgain != nil && r.loopDepth == 0 {
		r.onAgain(args, f)
	}
	// A FORMULA INVARIANT IS OWED AT ITS LOOP'S BACK EDGE: I(args), under the
	// facts here, which include I(params) (Hoare's rule's induction step)
	if op.Name == "again" && len(r.fInvs) > 0 && !PlantFormulaInvUnchecked {
		// a PROVEN invariant (an instance of a definition proven once) owes
		// nothing: its `kept` is read by no verdict, so deciding it here was
		// work thrown away, the merge's invariant once per call and per λ
		// (preorder-2026-11-26)
		if c := r.fInvs[len(r.fInvs)-1]; c.depth == r.loopDepth && len(args) >= len(c.at) && !c.proven {
			zs := make([]*core.Term, len(c.at))
			for i, j := range c.at {
				zs[i] = args[j]
			}
			if !r.formulaHolds(c.inv.OpenWith(zs), f.clone()) {
				c.kept = false
			}
		}
	}
	p, known := r.tgt.Prims[op.Name]

	// A length is never negative on any target — free, and worth having.
	if known && (isOp(op.Name, "alen") || isOp(op.Name, "slen")) && len(args) == 1 {
		f = f.clone()
		v := variable(lengthVar(op.Name, args[0]))
		f.assumeLE(constant(0).addScaled(v, -1), "0 <= "+v.String())
	}

	if known {
		switch p.Kind {
		case "loop":
			return r.loopLike(args, 1, 2, 2, f)
		case "build":
			return r.loopLike(args, 0, 1, 1, f)
		case "loop2":
			// Two steps and a finisher sharing one index. Written out rather
			// than reusing loopLike, because that walks every non-step
			// argument — which for loop2 means walking the OTHER step with no
			// loop facts in scope, and losing them.
			if len(args) == 6 {
				for _, i := range []int{0, 1, 2} {
					if err := r.walk(args[i], f); err != nil {
						return err
					}
				}
				for _, at := range []int{3, 4} {
					step := args[at]
					if step.Kind != core.KFn || len(step.Params) == 0 {
						continue
					}
					if err := r.walk(step.Body(), r.bind(f, step, args[2])); err != nil {
						return err
					}
				}
				return r.walk(args[5], f)
			}
		case "let":
			return r.let(args, f)
		case "table":
			// A RULE'S PARAMETER IS ITS DOMAIN. `(table n (fn (j) …))` says
			// element j is a function of j for j in [0, n), so the body may
			// assume exactly that — and without it a rule that indexes the
			// array it is built from cannot prove its own index, which is what
			// the stencil does on every element.
			//
			// This is tables.md §6 once more: bounds are the domain. `build`
			// needed the same fact from the other side, as `len(b) = n`.
			if len(args) == 2 && args[1].Kind == core.KFn && len(args[1].Params) == 1 {
				inner := f.clone()
				j := args[1].Params[0]
				r.markName(j)
				inner.assumeLE(constant(0).addScaled(variable(j), -1), "0 <= "+j)
				if e, ok := f.lin(args[0]); ok {
					// j < n, i.e. j - n + 1 <= 0.
					// j - n + 1 <= 0
					inner.assumeLE(variable(j).addScaled(e, -1).addScaled(constant(1), 1),
						j+" < "+args[0].String())
				}
				if err := r.walk(args[0], f); err != nil {
					return err
				}
				r.forget(j)
				return r.walk(args[1].Body(), inner)
			}
		case "table-build":
			// `(build n (fn (b) …))` binds a buffer whose length IS n, and
			// nothing else says so — the buffer is introduced by this form and
			// has no other definition. Without the equation a program cannot
			// prove its own index: the sieve knows `i < n` from its guard and
			// needs `len(c) = n` to connect that to `(c i)`.
			//
			// It is the same job `let` does for `(let (make-bool n) …)`, one
			// constructor over, and it is why `build` carries `(length 1)`.
			if len(args) == 2 && args[1].Kind == core.KFn && len(args[1].Params) == 1 {
				inner := f.clone()
				name := args[1].Params[0]
				// AND A PURE CALL IN THE SIZE BRINGS ITS GUARANTEE. `len b = n` with
				// n = (hex.EncodedLen (len src)) relates len b to an atom, and only the
				// atom's `ensures` — result = 2n — says what that is. Without it the
				// buffer Go's documentation allocates could not satisfy `Encode`'s
				// 2·len src ≤ len dst (postconditions.md §5).
				r.collectEnsures(args[0], inner)
				if e, ok := f.lin(args[0]); ok {
					r.assumeLengthEq(inner, name, e)
				}
				inner.zero[name] = true
				r.markName(name)
				if err := r.walk(args[0], inner); err != nil {
					return err
				}
				r.forget(name)
				return r.walk(args[1].Body(), inner)
			}
		case "map-build":
			// `(build-map c (fn (m) …))` binds the EMPTY map: |dom m| = 0, the
			// first fact of a map's capacity (maps.md §6, hamza's B′). Each insert
			// adds at most one key (lang-facts.oro's insert_size), and S marks
			// each insert with its binder's claim len(m) < c (core/cell.go).
			if len(args) == 2 && args[1].Kind == core.KFn && len(args[1].Params) == 1 && !PlantMapNotEmpty {
				inner := f.clone()
				name := args[1].Params[0]
				r.assumeLengthEq(inner, name, constant(0))
				r.markName(name)
				if err := r.walk(args[0], f); err != nil {
					return err
				}
				r.forget(name)
				r.markMap(name)
				return r.walk(args[1].Body(), inner)
			}
		case "iterate":
			return r.iterate(args, f)
		case "cond":
			// A PLAIN `if` assumes its guard too. There was no case for this at
			// all: the other half of Hoare logic ran only inside a loop's
			// clause chain, so `(if (== b 0) 0 (/ a b))` could not discharge
			// the divisor's precondition even though the else-branch says
			// exactly what is needed (integers.md §5).
			return r.clauses(t, f)
		}
	}

	// INDEXING IS APPLICATION, so its obligation cannot come from a
	// declaration — there is no primitive to carry one.
	//
	// This was found by building it: `(a i)` with an unconstrained `i` was
	// ACCEPTED, while `(go.at-float64 a i)` was correctly refused. The bounds
	// check had lived in the primitive's `(where …)`, and making indexing
	// application deleted the primitive and the obligation with it — a refactor
	// that looks clean and silently removes a safety property.
	//
	// tables.md §6 already said the right thing and it reads differently now:
	// **bounds are the domain**. A table is a function with a finite domain, so
	// `0 <= i < len(a)` is not a check bolted onto an operation, it is the
	// condition for the application to be defined at all. It is generated from
	// the FORM, which means it cannot be forgotten by a target author and
	// applies on all four targets at once.
	//
	// AN INDEX IS AN INTEGER, so an application whose argument is a λ is no
	// indexing: a table's domain is [0, len) ⊂ ℤ. It is a value of unknown set
	// applied to a continuation, a sum's elimination, and reading it as an
	// indexing demanded `0 <= λ` (jmsg-2026-10-20 §5, lib/result.oro's err_map
	// compiled alone). What it is, is the checker's and the printers' to say.
	if !known && len(args) == 1 && args[0].Kind != core.KFn && r.isTable(op.Name) {
		if err := r.indexObligation(op, args[0], f); err != nil {
			return err
		}
		return r.walk(args[0], f)
	}

	// Discharge this primitive's own refinement before descending.
	// A CALL'S ARGUMENTS ARE EVALUATED BEFORE IT, so their guarantees are in
	// scope when its own obligation is discharged. Collecting them first is not
	// an optimisation: in `(need (size v))` the only fact that can discharge
	// `need`'s precondition is `size`'s postcondition, and discharging before
	// collecting would refuse a correct program.
	if known {
		for _, a := range args {
			r.collectEnsures(a, f)
		}
	}
	if known && p.Where != nil {
		if _, err := r.discharge(op.Name, p, args, f); err != nil {
			return err
		}
	}
	// A STORE IS DEFINED ON ITS TABLE'S DOMAIN (the book's finding 70).
	// set(f, i, x) = f[i ↦ x], the function f updated at one point of its
	// domain [0, len f): outside it there is no such function of that length,
	// so 0 <= i < len(c) is the condition for the store to be defined, exactly
	// as for the application f(i) above (tables.md §6). Unowed, `b[n] := 1`
	// compiled on every target: Go panicked, JavaScript's array grew, and
	// windows wrote past the region.
	if known && p.Kind == "table-set" && len(args) == 3 && !PlantStoreUnchecked {
		r.storing = true
		err := r.indexObligation(args[0], args[1], f)
		r.storing = false
		if err != nil {
			return err
		}
	}
	for _, a := range args {
		if err := r.walk(a, f); err != nil {
			return err
		}
	}
	return nil
}

// PlantMapNotEmpty forgets that a fresh map is empty, |dom m| = 0:
// TestAMapsCapacityIsAClaimOnLen must catch it.
var PlantMapNotEmpty bool

// PlantStoreUnchecked owes nothing at a store, finding 70's hole:
// TestAStoreIsDefinedOnItsTablesDomain must catch it.
var PlantStoreUnchecked bool

// loopLike collects `0 <= i` and `i < count` for a bound index, which is where
// almost every fact in a real program comes from.
func (r *refiner) loopLike(args []*core.Term, countAt, stepAt, idxAt int, f *facts) error {
	for i, a := range args {
		if i == stepAt {
			continue
		}
		if err := r.walk(a, f); err != nil {
			return err
		}
	}
	step := args[stepAt]
	if step.Kind != core.KFn || len(step.Params) < 1 {
		return nil
	}
	return r.walk(step.Body(), r.bind(f, step, args[countAt]))
}

// bind adds `0 <= i` and `i < count` for a step function's index, which is
// where almost every fact in a real program comes from.
func (r *refiner) bind(f *facts, step *core.Term, count *core.Term) *facts {
	idx := step.Params[len(step.Params)-1]
	inner := f.clone()
	i := variable(idx)
	inner.assumeLE(constant(0).addScaled(i, -1), "0 <= "+idx)
	if n, ok := f.lin(count); ok {
		// i < n  ⟶  i - n + 1 <= 0
		inner.assumeLE(i.addScaled(n, -1).addScaled(constant(1), 1), idx+" < "+n.String())
	}
	return inner
}

// ensuresOf is the postcondition of a call, ready to assume about `result`.
// It re-discharges the precondition against the same facts the call site had,
// which is what Lemma 1 requires and is cheap: the fragment is tiny.
func (r *refiner) ensuresOf(call *core.Term, result *core.Term, f *facts) *core.Term {
	// A MARK'S VALUE IS ITS BODY'S (#reqw def cond body): the capacity's mark
	// on an insert (maps.md §6) leaves the insert's postcondition the binder's.
	for call != nil && core.IsRequireWhere(call) {
		call = call.Kids[3]
	}
	if call == nil || call.Kind != core.KApp || call.Op().Kind != core.KName {
		return nil
	}
	p, known := r.tgt.Prims[call.Op().Name]
	if !known || p.Ensures == nil {
		return nil
	}
	proven := true
	if p.Where != nil {
		// Probing must not report: the real walk discharges this call too, and
		// a diagnostic printed twice reads as two problems.
		n := len(r.notes)
		var err error
		proven, err = r.discharge(call.Op().Name, p, call.Args(), f)
		r.notes = r.notes[:n]
		if err != nil || !proven {
			return nil
		}
	}
	// AND THE BOUNDS MOVED OUT OF IT (whereBounds, ADR 0075): a constant bound
	// is a range obligation now, no conjunct of `where`, and Lemma 1 holds of it
	// as of the rest. Unread, EncodedLen's `ensure r == 2 * n` with its result
	// in the word proved its own n <= 2^62 - 1 (TestAGuaranteeNeedsItsPrecondition,
	// once the result was declared go.Word, ADR 0147)
	if !PlantBoundsUnproven {
		for i, b := range p.Bounds {
			if b == "" || i >= len(call.Args()) {
				continue
			}
			lo, hi, haveLo, haveHi := core.RangeBounds(b)
			e, ok := f.lin(core.StripRequires(call.Args()[i]))
			if strings.Contains(b, "|") || !ok ||
				haveLo && !f.entails(constant(lo).addScaled(e, -1)) ||
				haveHi && !f.entails(e.addScaled(constant(hi), -1)) {
				return nil
			}
		}
	}
	q := r.ensured(p, call.Args(), result, proven)
	return q
}

// PlantHostFormulaUnread leaves a host's quantified `where` to the opaque
// route: a buffer holding a NUL is then refused at CreateFileA
// (TestABufferHoldingACStringIsOne).
var PlantHostFormulaUnread bool

// PlantBoundsUnproven assumes a host call's postcondition without its moved
// bounds, as before: EncodedLen's ensure then proves its own precondition
// (TestAGuaranteeNeedsItsPrecondition).
var PlantBoundsUnproven bool

// componentEnsures is the postcondition of a call with several results, its
// components named by the continuation's binders, or nil: ensuresOf for a tuple.
func (r *refiner) componentEnsures(p Prim, args []*core.Term, binders []string, f *facts) *core.Term {
	if p.Ensures == nil {
		return nil
	}
	if p.Where != nil {
		n := len(r.notes)
		proven, err := r.discharge(p.Name, p, args, f)
		r.notes = r.notes[:n]
		if err != nil || !proven {
			return nil
		}
	}
	sub := map[string]*core.Term{}
	for i, n := range p.Names {
		if n != "" && i < len(args) {
			sub[n] = args[i]
		}
	}
	for j, b := range binders {
		sub[core.ResultComponent(j)] = core.Name(b)
	}
	// A BUFFER WRITTEN IN PLACE IS ITS STATE AFTER THE CALL in the `ensure`:
	// the write-borrow is B ⊸ B ⊗ R, the B handed back the argument's own
	// storage (ADR 0070), and a postcondition speaks of the state after, as
	// Hoare's does. GetWindowTextA's ∀ i < r : b[i] ≠ 0 is of the text it
	// wrote, the version the continuation binds (logic3-2026-11-20).
	if !PlantInPlaceEnsureOld {
		for _, ip := range p.InPlace {
			if ip.Arg < len(p.Names) && p.Names[ip.Arg] != "" && ip.Result < len(binders) {
				sub[p.Names[ip.Arg]] = core.Name(binders[ip.Result])
			}
		}
	}
	return core.Rename2(p.Ensures, sub)
}

// PlantInPlaceEnsureOld reads a written buffer in a host's `ensure` as the
// argument before the call, as first built: GetWindowTextA's promise is then
// of a buffer no read sees, and windowtext's cstrlen is refused
// (TestATablesPropertyIsDecided).
var PlantInPlaceEnsureOld bool

// collectEnsures assumes the postcondition of every PURE call inside a term,
// about the call term itself.
//
// A pure call is a sound key by referential transparency: the same printed term
// in a closed residual denotes the same value, which is exactly what Lemma 2
// says an impure one does not. An impure call never reaches here as a bare
// application — ADR 0010 let-binds it at the application site, and `let` is
// where its guarantee attaches instead.
func (r *refiner) collectEnsures(t *core.Term, f *facts) {
	if t == nil || t.Kind != core.KApp || t.Op().Kind != core.KName {
		return
	}
	for _, a := range t.Args() {
		r.collectEnsures(a, f)
	}
	// A CALL THAT LENDS A BUFFER IS ONE TOO, at its place: the state translation
	// substitutes a version used once, first (let-β for a linear use), and its term
	// names the version it consumes, which is linear, so no other evaluation of the
	// run has the same term, and the term is a sound key for the value it gave
	lends := func(p Prim) bool {
		return p.Kind == "stmt" && len(t.Args()) > p.Value && core.IsBuffer(p.Args[p.Value]) && !PlantNestedVersionUnread
	}
	if p, known := r.tgt.Prims[t.Op().Name]; known && p.Ensures != nil && (p.Pure || lends(p)) {
		if q := r.ensuresOf(t, t, f); q != nil {
			assume(f, q)
			// AN INSTANCE MAKES ITS TERMS PRESENT, and a fact's trigger is a
			// present term (facts.md §7). DecodedLen's result = x/2 names a
			// quotient no program term contains, so the floor facts that give
			// it meaning — 2q ≤ x < 2q + 2 for x ≥ 0 — are instantiated here.
			seedFacts(f, q, langFacts)
		}
	}
}

// PlantInvariantHidesLoop reads a loop under its stated invariant as no loop, so a
// name bound to it has no summary (TestAStatedInvariantTakesNothingAway).
var PlantInvariantHidesLoop bool

// PlantNestedVersionUnread reads no postcondition of a lending statement standing
// as another call's argument: a second move over one buffer then has no length to
// be inside (TestAStatementOverABuffer).
var PlantNestedVersionUnread bool

func (r *refiner) let(args []*core.Term, f *facts) error {
	if len(args) != 2 {
		return nil
	}
	if err := r.walk(args[0], f); err != nil {
		return err
	}
	k := args[1]
	if k.Kind != core.KFn || len(k.Params) != 1 {
		return nil
	}
	r.forget(k.Params...) // the value may have bound a name of the same spelling
	inner := f.clone()
	// A BLOCK THAT ENDS IN A STORE is its strongest postcondition, as a tuple pattern over one is (producerTail): the name is the
	// store, over the block's own names, from which the name's scope is named apart. A table whose NUL the block stores
	// holds one (ADR 0168).
	var tail *core.Term
	if g, t, spine, ok := r.straightStore(args[0], f); ok && !PlantBlocksStoreUnread {
		k = core.ApartFrom(k, spine)
		r.forget(k.Params...)
		inner, tail = g.clone(), t
	}
	// A VALUE UNDER PROVEN FACTS (core.ProvenFactDef) is the value: a decided
	// element claim kept on a call's result is logic, assumed in its body by
	// the walk above, and every shape this binding reads (a length, a loop's
	// summary, a literal's entries) is the value's beneath it. The facts are
	// of names in scope here, so they are the binding's too.
	val := args[0]
	for core.IsProvenFact(val) && !core.IsProvenInvariant(val) {
		assume(inner, val.Kids[2])
		val = val.Kids[3]
	}
	// AND A FACT OF THE NAME IT IS BOUND TO INSIDE is one of this name: x = (let y = v in y under φ) is v under φ[x/y]
	for _, c := range r.identityFacts(val, k.Params[0]) {
		assume(inner, c)
	}
	// A MARK IS THE IDENTITY ON ITS VALUE: a loop under its stated invariant, or
	// under a call's obligation, is the loop, and the walk above decided the mark and
	// left the loop's facts, under what the mark's body was walked with (requireMark).
	// Read as no loop, a true invariant took its result's summary away (finding 151),
	// and so did a definition's true claim on a parameter (152).
	walked := f
	for core.IsRequireWhere(val) && !PlantInvariantHidesLoop {
		if _, _, _, isElems := core.ElementsOf(val.Kids[2]); core.IsAssertion(val.Kids[1].Str) || isElems && !core.PlantElementFactErased {
			walked = walked.clone()
			assume(walked, val.Kids[2])
		}
		val = val.Kids[3]
	}
	// alloc(t) IS t, EXTENSIONALLY (ADR 0115): its storage is the program's and its value its
	// argument's, so a literal's length and entries are its name's. A store into it is another
	// version, bound to another name
	if isApp(val, "alloc", 1) && r.literalEntries(val.Kids[1]) != nil && !PlantAllocOpaque {
		val = val.Kids[1]
	}
	if e, ok := f.lin(val); ok {
		inner.assumeEQ(k.Params[0], e)
	} else {
		assumeBigOffset(inner, k.Params[0], val)
	}
	// A PURE DEFINITION IS ITS NAME'S MEANING for the logic, x ≐ e (𝒪's let
	// clause, spec/abstract.md §7): kept by name, the binders named apart
	// (ADR 0036), and unfolded where a formula reads x (emit/formula.go)
	if r.pureTerm(val) {
		if r.letDefs == nil {
			r.letDefs = map[string]*core.Term{}
		}
		r.letDefs[k.Params[0]] = val
	}
	// A BUFFER'S VERSION is its store (readOverWrite), whose index and value are terms
	if r.storeChain(val) {
		if r.storeDefs == nil {
			r.storeDefs = map[string]*core.Term{}
		}
		r.storeDefs[k.Params[0]] = val
	}
	if tail != nil {
		if r.storeDefs == nil {
			r.storeDefs = map[string]*core.Term{}
		}
		r.storeDefs[k.Params[0]] = tail
	}
	// A TABLE STORED FROM A RULE is the rule's extension (ADR 0115), its storage
	// the program's and its value a function of the index: read where a claim is
	// evaluated (hostlaw.go), and by the closed rule alone
	if isApp(val, "alloc", 1) && isApp(val.Kids[1], "table", 2) && val.Kids[1].Kids[2].Kind == core.KFn && r.pureTerm(val.Kids[1].Kids[2].Body()) {
		if r.ruleDefs == nil {
			r.ruleDefs = map[string]*core.Term{}
		}
		r.ruleDefs[k.Params[0]] = val
	}
	r.assumeLength(inner, k.Params[0], val)
	r.assumeMapSize(inner, k.Params[0], val)
	r.assumeCellValue(inner, k.Params[0], val)
	// A CELL A λ WRITES, whose values are naturals (cellNat): its reads are
	// assumed so by assumeCellValue
	r.noteCellNat(k.Params[0], val, k.OpenWith(paramNames(k)))
	// A READ OF A LITERAL TABLE, let-bound: one of its entries (readChoices)
	if val.Kind == core.KApp && len(val.Kids) == 2 && val.Kids[1].Kind != core.KFn {
		if es := r.literalEntries(val.Kids[0]); es != nil {
			if r.strChoices == nil {
				r.strChoices = map[string][]*core.Term{}
			}
			r.strChoices[k.Params[0]] = es
		}
	}
	// A LITERAL TABLE IS ITS NAME'S VALUE, its entries known (readChoices),
	// AND ITS SET THEIR HULL: a graph's image is the finite set of its
	// entries, inside [min, max], so t ∈ Array(min..max), assumed as the
	// parameter's set is (tableSetFormula): a store at t(i), which only this
	// layer decides, was refused where a read at it, decided by the IR's
	// intervals, was proven
	if es := r.literalEntries(val); es != nil && !PlantTableSetUnassumed {
		var lo, hi *big.Int
		for _, e := range es {
			if e.Kind != core.KInt {
				lo, hi = nil, nil
				break
			}
			v := big.NewInt(e.Int)
			if lo == nil || v.Cmp(lo) < 0 {
				lo = v
			}
			if hi == nil || v.Cmp(hi) > 0 {
				hi = new(big.Int).Set(v)
			}
		}
		if lo != nil && PlantTableSetNarrowed && hi.Sign() > 0 {
			hi.Sub(hi, big.NewInt(1))
		}
		if phi := elementsIn(core.Name(k.Params[0]), lo, hi); phi != nil {
			assume(inner, phi)
		}
	}
	// A HOST'S TABLE RESULT IS IN ITS DECLARED SET (ADR 0022), as an integer
	// result is (seedResultSets): `u = str.utf8(s)`, declared (r ∈
	// Array(0..255)), is ∀ k : 0 <= u(k) <= 255, so a table claim on u is
	// decided by the logic too, where the IR's route cannot lower the residual
	// (a program refused for its type, whose refusal the claim then preempted)
	if a := val; a.Kind == core.KApp && a.Kids[0].Kind == core.KName && !PlantTableSetUnassumed {
		if p, ok := r.tgt.Prims[a.Kids[0].Name]; ok && len(p.Results) == 0 {
			if phi := tableSetFormula(r.tgt, p.Result, k.Params[0]); phi != nil {
				assume(inner, phi)
			}
		}
	}
	// A NAME BOUND TO A READ OF A TABLE WHOSE SET IS KNOWN is in that set: x =
	// t(i) with ∀ k ∈ 0..len(t) − 1 : lo <= t(k) <= hi in Γ is the universal
	// instantiated at the read the program made (Theorem A, logic3), as a goal
	// naming t(i) instantiates it. β leaves the read let-bound where a λ's
	// parameter took it, `each(t, fn(x) { h[x] := … })` expanded (ADR 0144)
	if a := val; a.Kind == core.KApp && len(a.Kids) == 2 && !PlantTableSetUnassumed {
		for _, phi := range f.formulas {
			if t, lo, hi, ok := ElementsOf(phi); ok && t.Equal(a.Kids[0]) {
				x := core.Name(k.Params[0])
				if lo != nil {
					assume(inner, core.App(core.Name("<="), core.Int(lo.Int64()), x))
				}
				if hi != nil {
					assume(inner, core.App(core.Name("<="), x, core.Int(hi.Int64())))
				}
			}
		}
	}
	if r.literalEntries(val) != nil {
		if r.litTables == nil {
			r.litTables = map[string]*core.Term{}
		}
		r.litTables[k.Params[0]] = val
	}
	r.joinConditional(inner, k.Params[0], val, f)
	r.summarizeLoopAt(inner, k.Params[0], val, walked)
	r.bindContent(inner, k.Params[0], val, f)
	// A NAME BOUND TO A TERM IN V IS IN V (strings-2026-11-16): the structural
	// decision, made once on the bound term, is the name's from here on.
	if !PlantCatValid && r.utf8Valid(val, f) {
		assume(inner, core.App(core.Name("utf8-valid"), core.Name(k.Params[0])))
	}
	// A POSTCONDITION ATTACHES TO THE NAME, not to the call (Lemma 2). Two
	// occurrences of an impure call denote different values and the fact layer
	// is keyed by printed term, so the only sound anchor is the binder — which
	// ADR 0010 guarantees exists, because an impure argument is never
	// substituted and is let-bound at the application site.
	if q := r.ensuresOf(val, core.Name(k.Params[0]), f); q != nil {
		r.markName(k.Params[0])
		assume(inner, q)
	}
	// A CLAIM IS A FACT ONCE PROVEN: x = (the S e) with S a range, under its
	// marks. Every claim is an obligation of its own, decided or the program
	// refused (ADR 0049), so in a program that is accepted each holds and may be
	// assumed of the others, as a proven assertion is. A codec's decode claims
	// its set (lib/bytes), which the IR proves of an | of bytes and this layer
	// could not.
	// Each end in the word is a fact by itself: Nat's claim, `the "int 0
	// +inf"`, is the half-line 0 <= x, which a definition over Nat requires
	// of x at its call.
	if lo, hi, ok := ascribedRange(val); ok {
		x := core.Name(k.Params[0])
		var ends []*core.Term
		if lo != nil && lo.IsInt64() {
			ends = append(ends, core.App(core.Name("<="), core.Int(lo.Int64()), x))
		}
		if hi != nil && hi.IsInt64() {
			ends = append(ends, core.App(core.Name("<="), x, core.Int(hi.Int64())))
		}
		if PlantClaimBothEnds && len(ends) < 2 {
			ends = nil
		}
		if len(ends) == 2 {
			assume(inner, conjTerm(ends[0], ends[1]))
		} else if len(ends) == 1 {
			assume(inner, ends[0])
		}
	}
	// A NAME BOUND TO A CLOSED INTEGER TERM IS THAT INTEGER, decided in ℤ as
	// closedIntComparison decides a closed goal: its value where it is a word,
	// and past the word its sign, a ≥ 1 for `a = 3^100`, which `mod a` owes.
	// Not the word's end it lies beyond: a ≥ 2^63 − 1 overflows the linear
	// layer's own arithmetic, which then concludes nothing.
	if v, ok := closedZ(val); ok && !PlantClosedLetOpaque {
		x := core.Name(k.Params[0])
		switch {
		case v.IsInt64():
			assume(inner, conjTerm(core.App(core.Name("<="), core.Int(v.Int64()), x), core.App(core.Name("<="), x, core.Int(v.Int64()))))
		case v.Sign() > 0:
			assume(inner, core.App(core.Name("<="), core.Int(1), x))
		default:
			assume(inner, core.App(core.Name("<="), x, core.Int(-1)))
		}
	}
	return r.walk(k.Body(), inner)
}

// PlantClosedLetOpaque reads nothing of a name bound to a closed integer:
// TestAClosedConstantAboveTheWordIsPositive must see `mod 3^100` refused.
var PlantClosedLetOpaque bool

// PlantClaimBothEnds reads a let's claim only when both its ends are words,
// as before: TestAHalfLineClaimIsAFact must see Stein's odd(x) refused.
var PlantClaimBothEnds bool

// ascribedRange is the range a value is claimed in, (the "int lo hi" e) under
// its marks, each end nil where it is unbounded.
func ascribedRange(t *core.Term) (*big.Int, *big.Int, bool) {
	for t != nil && t.Kind == core.KApp && t.Op().Kind == core.KName {
		a := t.Args()
		switch {
		case t.Op().Name == core.AscribeName && len(a) == 2 && a[0].Kind == core.KStr:
			lo, hi, ok := core.RangeEnds(a[0].Str)
			return lo, hi, ok
		case t.Op().Name == core.RequireName && len(a) == 4:
			t = a[3]
		case t.Op().Name == core.RequireWhereName && len(a) == 3:
			t = a[2]
		case isOp(t.Op().Name, "let") && len(a) == 2 && a[1].Kind == core.KFn:
			// A LET'S VALUE IS ITS BODY'S, and a claim's range is constant, so
			// it is read under the binder as it is.
			t = a[1].Closed()
		default:
			return nil, nil, false
		}
	}
	return nil, nil, false
}

// joinConditional gives a name bound to a CONDITIONAL the facts that hold on
// every branch — which is what a clamp is for, and what was lost the moment a
// clamped value was used twice and call-by-need let-bound it.
//
// THE RULE. Let x = (if c₁ … ℓ₁ … ℓₘ) be a chain whose leaves ℓⱼ are linear,
// each reached under path facts Pⱼ = F ∧ (the guards, or their negations, on
// the way to it). For an inequality φ(x),
//
//	if  Pⱼ ⊢ φ(ℓⱼ)  for every j,  then  F ⊢ φ(x).
//
// Proof: exactly one leaf is evaluated, on a path whose facts hold, and x is
// its value. ∎
//
// The set of φ tried is FINITE and TEMPLATE-shaped: x compared by <, <=, >, >=
// with each linear side of each guard in the chain, and with 0. That is the
// join of template constraint domains (Sankaranarayanan, Sipma & Manna, VMCAI
// 2005) — exact over the templates, and it never needs a convex hull, which a
// conjunction of inequalities cannot represent in general.
//
// For the clamp `(if (< i 0) 0 (if (>= i n) 0 i))` it gives 0 <= x, and x < n
// whenever the facts in scope already give 0 < n — which a caller indexing a
// table it is iterating over always has (hex-2026-09-14 §4).
//
// THE LEAVES ARE THE VALUE'S TAILS, through all four forms of a clause chain
// and the loop they sit in (bufio-2026-10-01):
//
//	tails(if c a b)             = tails(a) ∪ tails(b), under c and under ¬c
//	tails(let v (fn (y) b))     = tails(b)
//	tails((p a…) (fn (ys) b))   = tails(b)    a host call's continuation runs
//	                                          once, now (ADR 0027)
//	tails(loop (fn (vs) b) z…)  = tails(b) without `again`
//	tails(again …)              = ∅           a jump has no value
//	tails(t)                    = {t}         otherwise
//
// The proof is unchanged. A loop has a value only at an exit, in some
// iteration, where the guards on the path hold of that iteration's variables;
// the loop's variables are binders, about which the path says nothing but
// those guards (partial correctness, as summarizeLoop). So an exit status that
// is 0 or 1 on every path of a loop and its error arms is in [0, 1].
//
// The leaves themselves are templates too, when they name no binder: over
// constant leaves that is the interval hull [min ℓⱼ, max ℓⱼ].
func (r *refiner) joinConditional(inner *facts, x string, value *core.Term, f *facts) {
	type leaf struct {
		e    *linear
		path *facts
	}
	var leaves []leaf
	var sides []*linear
	// Names bound INSIDE the value. A clamp of a table read is let-bound before it
	// is compared — `(cli n (t j))` reaches here as `(let (t j) (fn (i) (if …)))`
	// — so the walk goes through the `let`; a side mentioning `i` is then not a
	// template, since outside the value `i` may be a different variable.
	binders := map[string]bool{}
	ok := true
	var walk func(t *core.Term, path *facts, depth int)
	walk = func(t *core.Term, path *facts, depth int) {
		if !ok {
			return
		}
		if depth > 8 {
			ok = false
			return
		}
		// A HOST CALL'S CONTINUATION: its body's tails are the call's; and a tuple
		// pattern over a loop whose body jumps out (ADR 0139).
		if k, isCall := continuation(r.tgt, t); isCall {
			for _, y := range k.Params {
				binders[y] = true
			}
			walk(k.Body(), path, depth)
			return
		}
		if x, isWrap := transparent(t); isWrap {
			walk(x, path, depth)
			return
		}
		if t.Kind == core.KApp && t.Op().Kind == core.KName {
			// A JUMP HAS NO VALUE.
			if t.Op().Name == "again" {
				return
			}
			// A SCOPE'S TAILS are its body's, its buffer a binder (tailsLinear).
			if a := t.Args(); r.isScope(t.Op().Name) && len(a) == 2 && a[1].Kind == core.KFn {
				for _, y := range a[1].Params {
					binders[y] = true
				}
				walk(a[1].Body(), path, depth)
				return
			}
			// A LOOP'S TAILS are its exits. Its variables are binders, and a
			// tail naming one never reaches here (tailsLinear).
			if a := t.Args(); loopKinds[t.Op().Name] && len(a) >= 1 && a[0].Kind == core.KFn {
				for _, y := range a[0].Params {
					binders[y] = true
				}
				walk(a[0].Body(), path, depth)
				return
			}
		}
		if v, lam, isLet := asLet(r.tgt, t); isLet {
			binders[lam.Params[0]] = true
			// A NAME BOUND TO A LINEAR VALUE IS THAT VALUE, so the equation holds on
			// every path below it. Without it a clamp written through a helper —
			// `(let (+ lo w) (fn (b) (if (< n b) n b)))`, `min` inlined — had a leaf
			// `b` about which nothing was known.
			if e, ok := path.lin(v); ok {
				path = path.clone()
				path.assumeEQ(lam.Params[0], e)
				// THE READS IN IT carry their tables' content facts, so a branch
				// those facts rule out (a span's negative length) is dead here.
				// Only where a guard below compares the name, a clamp's shape,
				// and only on the walk that decides obligations: a probe for
				// invariants runs every join once per Houdini round, and these
				// facts made freq's compile 2.7 times slower there.
				if !r.probe && r.guardMentions(lam.Body(), lam.Params[0], 0) {
					r.instantiateReads(path, v, 0)
				}
			}
			walk(lam.Body(), path, depth) // a binding does not branch
			return
		}
		if t.Kind == core.KApp && t.Op().Kind == core.KName {
			if p, known := r.tgt.Prims[t.Op().Name]; known && p.Kind == "cond" && len(t.Args()) == 3 {
				c := t.Args()[0]
				if c.Kind == core.KApp && len(c.Args()) == 2 {
					for _, s := range c.Args() {
						// Read through the equations of the names bound on the way,
						// so a side `d` with d = end − beg is a template over the
						// reads and not over a binder the value hides.
						if l, isLin := path.lin(s); isLin {
							if !r.probe && mentionsAnyKey(l, binders) {
								l = path.substitute(l)
							}
							sides = append(sides, l)
						}
					}
				}
				taken := path.clone()
				r.guard(taken, c, true)
				walk(t.Args()[1], taken, depth+1)
				missed := path.clone()
				r.guard(missed, c, false)
				walk(t.Args()[2], missed, depth+1)
				return
			}
		}
		e, isLin := path.lin(t)
		if !isLin || r.mentionsRead(t) {
			ok = false
			return
		}
		leaves = append(leaves, leaf{e, path})
	}
	// A CHEAP LOOK FIRST. The walk clones the facts at every conditional, and
	// it runs at every `let`; most values end in a table or a call, which no
	// template can bound. So the tails are collected without the facts, and
	// the walk is run only when every one of them is linear.
	if !r.tailsLinear(value, f) {
		return
	}
	walk(value, f.clone(), 0)
	if !ok || len(leaves) < 2 {
		return
	}
	// THE TAILS AND THE NAMES THEY MENTION ARE TEMPLATES (ownbuf-2026-10-21): a
	// value `if j >= 0 { k + j } else { n }` lies in [k, n] on both paths, and
	// with only the guard's sides (j, 0) as templates the join kept neither end,
	// though each holds on each leaf. A template is a candidate checked on every
	// leaf under that leaf's facts, so more of them refine the join and keep it
	// sound. A name bound inside the value is never one (below).
	seenT := map[string]bool{}
	for _, l := range leaves {
		if len(l.e.coef) == 0 {
			continue
		}
		if k := l.e.String(); !seenT[k] {
			seenT[k] = true
			sides = append(sides, l.e)
		}
		for name := range l.e.coef {
			if v := variable(name); !seenT[v.String()] {
				seenT[v.String()] = true
				sides = append(sides, v)
			}
		}
	}
	// The CONSTANT tails are templates too: over them the join is the
	// interval hull [min ℓⱼ, max ℓⱼ].
	seenK := map[string]bool{}
	var values []int64
	allK := true
	for _, l := range leaves {
		if len(l.e.coef) != 0 {
			allK = false
			continue
		}
		if !seenK[l.e.String()] {
			seenK[l.e.String()] = true
			sides = append(sides, l.e)
			values = append(values, l.e.konst)
		}
	}
	// AND WHEN EVERY TAIL IS A CONSTANT, the value set itself, which the hull
	// over-approximates: x ∈ {ℓ₁, …, ℓₘ} exactly. guard reads it.
	if allK {
		if inner.finite == nil {
			inner.finite = map[string][]int64{}
		}
		inner.finite[x] = values
	}
	sides = append(sides, constant(0))
	xv := variable(x)
	// Each template is `x - a + c <= 0` (below a: c = 0 for <=, 1 for <) or
	// `a - x + c <= 0` (above a).
	for _, a := range sides {
		inside := false
		for name := range a.coef {
			if binders[name] {
				inside = true
			}
		}
		if inside {
			continue
		}
		for _, t := range []struct {
			below bool
			c     int64
		}{{true, 0}, {true, 1}, {false, 0}, {false, 1}} {
			holds := true
			for _, l := range leaves {
				var g *linear
				if t.below {
					g = l.e.addScaled(a, -1).addScaled(constant(t.c), 1)
				} else {
					g = a.addScaled(l.e, -1).addScaled(constant(t.c), 1)
				}
				if !l.path.entails(g) {
					holds = false
					break
				}
			}
			if !holds {
				continue
			}
			var fact *linear
			if t.below {
				fact = xv.addScaled(a, -1).addScaled(constant(t.c), 1)
			} else {
				fact = a.addScaled(xv, -1).addScaled(constant(t.c), 1)
			}
			inner.assumeLE(fact, fmt.Sprintf("%s joined over its branches", x))
		}
	}
}

// tailsLinear reports whether a value has at least two tails and every one is a
// linear term: joinConditional's tails (its comment), walked without path
// facts. It is the same recursion, so the two agree on what a tail is.
func (r *refiner) tailsLinear(value *core.Term, f *facts) bool {
	n, ok := 0, true
	// A LOOP'S TAIL THAT NAMES ONE OF THE LOOP'S VARIABLES IS NOT USED. Its
	// value is that variable's at the exit, and what bounds it is the loop's
	// invariants, which summarizeLoop has and this walk has not. Stopping here
	// also keeps the walk off every scanner loop a program binds, whose exit
	// is its index (bufio-2026-10-01: 60 ms of a 450 ms compile otherwise).
	var loopVars []string
	var walk func(t *core.Term, depth int)
	walk = func(t *core.Term, depth int) {
		if !ok {
			return
		}
		if depth > 8 {
			ok = false
			return
		}
		if k, isCall := continuation(r.tgt, t); isCall {
			walk(k.Body(), depth)
			return
		}
		// A CLAIM OR A MARK IS THE IDENTITY ON ITS VALUE (core.AscribeName,
		// core.RequireName): its tails are its argument's.
		if x, isWrap := transparent(t); isWrap {
			walk(x, depth)
			return
		}
		if t.Kind == core.KApp && t.Op().Kind == core.KName {
			if t.Op().Name == "again" {
				return
			}
			// A SCOPE'S VALUE IS ITS BODY'S (tables.md §2.5, ADR 0031): a status a
			// loop inside `var b := …` returns is the scope's (ownbuf, defect 5).
			if a := t.Args(); r.isScope(t.Op().Name) && len(a) == 2 && a[1].Kind == core.KFn {
				walk(a[1].Body(), depth)
				return
			}
			if a := t.Args(); loopKinds[t.Op().Name] && len(a) >= 1 && a[0].Kind == core.KFn {
				held := len(loopVars)
				loopVars = append(loopVars, a[0].Params...)
				walk(a[0].Body(), depth)
				loopVars = loopVars[:held]
				return
			}
		}
		if _, lam, isLet := asLet(r.tgt, t); isLet {
			walk(lam.Body(), depth)
			return
		}
		if t.Kind == core.KApp && t.Op().Kind == core.KName {
			if p, known := r.tgt.Prims[t.Op().Name]; known && p.Kind == "cond" && len(t.Args()) == 3 {
				walk(t.Args()[1], depth+1)
				walk(t.Args()[2], depth+1)
				return
			}
		}
		// A TAIL THAT READS A TABLE stays opaque to the join, as it was before
		// reads became atoms (refinements.md §5e): joins over reads are the
		// sweep's cost, and none is needed; a let-bound value may read one.
		if _, isLin := f.lin(t); !isLin || mentionsAny(t, loopVars) || r.mentionsRead(t) {
			ok = false
			return
		}
		n++
	}
	walk(value, 0)
	return ok && n >= 2
}

// discharge proves a primitive's `where` at this call site, with the arguments
// substituted for its parameter names.
// discharge proves a primitive's `where` at this call site and reports whether
// it was PROVEN, as against merely not refused.
//
// The distinction exists for postconditions (Lemma 1, postconditions.md §4). A
// contract is an implication, so an unproven precondition licenses nothing —
// and this function has a path that reports "propagated, not proven" and
// returns success. Treating that as proof would assume a guarantee whose
// premise is unknown, and one false fact makes a conjunctive fragment derive
// anything.
func (r *refiner) discharge(name string, p Prim, args []*core.Term, f *facts) (bool, error) {
	sub := map[string]*core.Term{}
	for i, n := range p.Names {
		if n != "" && i < len(args) {
			sub[n] = args[i]
		}
	}
	// A PARAMETER'S PROJECTION, `wc.lpszClassName` in a host's `where` (ADR
	// 0128): the binder decides a.b, as Load's resolve does for a program.
	where := p.Where
	if !PlantWhereProjectionUnread {
		where = core.ProjectBound(where, sub)
	}
	// a reference bound to a name is what it was built of: it is the one call's
	if !PlantRefFieldOpaque && !PlantRefUnresolved {
		for n, a := range sub {
			if a.Kind == core.KName {
				if ref := r.refTerms[a.Name]; ref != nil && ref.Op().Name == core.RefName {
					sub[n] = ref
				}
			}
		}
	}
	want := r.tgt.refFields(core.Rename2(where, sub))
	// THE HOST'S OWN LAWS (hostlaw.go), a claim over a string's bytes being one
	// over a table, and A CLOSED FORMULA BY EVALUATION, its first false instance
	// the refusal's reason, in the declaration's words
	laws := func(t *core.Term) *core.Term { return r.lawful(moduleOf(spelled(name)), t, true) }
	if r.tgt.laws.claims[name] {
		want = r.lawful(moduleOf(spelled(name)), want, false)
	}
	if core.HasFormula(where) {
		if v, ok, failing := core.EvaluateFormula(where, sub, r.tgt.Word, laws); ok {
			if v || r.probe {
				return v, nil
			}
			return false, fmt.Errorf("%s requires %s, which is false at this call", core.ShowName(spelled(name)), core.ShowTerm(failing))
		}
	}
	// TWO SEGMENTS OF ONE BUFFER ARE APART, decided by itself and first, so its
	// refusal says which (segment.go)
	if p.Apart != nil {
		goal := core.Rename2(p.Apart, sub)
		if v, ok := core.Evaluate(goal, r.tgt.Word); ok {
			if !v && r.probe {
				return false, nil
			}
			if !v {
				return false, refuseOverlap(name, p, sub, true)
			}
		} else if !r.goalHolds(goal, f) {
			if r.probe {
				return false, nil
			}
			return false, refuseOverlap(name, p, sub, false)
		}
	}
	// EVALUATION FIRST, the third route (refinements.md §3a): a goal closed
	// over literals is decided by reducing it, `(= (% (len (array …)) 2) 0)`
	// included, which the linear fragment cannot express.
	if v, ok := core.Evaluate(want, r.tgt.Word); ok {
		if v {
			return true, nil
		}
		if r.probe {
			return false, nil
		}
		return false, fmt.Errorf("%s requires %s, which is false at this call", core.ShowName(name), core.ShowTerm(want))
	}
	// A C STRING (ADR 0091): ν on the argument's term, the one decision a
	// definition's `where` reads too (requires.go's proveCond).
	if s, ok := nulfreeArg(want); ok && r.nulFree(s, f) {
		return true, nil
	}
	if s, ok := nonemptyArg(want); ok && r.nonEmpty(s, f) {
		return true, nil
	}
	// A LITERAL IS DECIDED EXACTLY, alone or as a conjunct: "" is false for
	// λ, as a literal holding U+0000 is for ¬ν, said with why
	if !r.probe {
		for _, c := range conjuncts(want) {
			if s, ok := nonemptyArg(c); ok && s.Kind == core.KStr && s.Str == "" {
				return false, fmt.Errorf("%s requires %s, which is false at this call: %s is the empty string, "+
					"and a C string list ends at its first empty part (ADR 0163)", core.ShowName(name), core.ShowTerm(want), core.ShowTerm(c))
			}
		}
	}
	// A LITERAL IS DECIDED EXACTLY, by its scalars: one holding U+0000 is
	// false at this call, said with where, not "outside the fragment"
	// (book-2026-11-20)
	if s, ok := nulfreeArg(want); ok && s.Kind == core.KStr && !r.probe {
		if i := strings.IndexRune(s.Str, 0); i >= 0 {
			return false, fmt.Errorf("%s requires %s, which is false at this call: the string holds U+0000 after "+
				"%d byte(s), and a C string ends at its first NUL (ADR 0091)", core.ShowName(name), core.ShowTerm(want), i)
		}
	}
	// A CONJUNCTION WITH AN ATOM AMONG ITS CONJUNCTS: Γ ⊢ a ∧ b iff Γ ⊢ a and
	// Γ ⊢ b, each by its own route, so `nulfree(k) && n <= len(b)` is ν and the
	// linear fragment (ADR 0112). A conjunction of linear goals alone keeps the
	// fragment's own route below.
	if a, b, ok := conjunction(want); ok && (hasAtom(a) || hasAtom(b)) {
		if r.proveCond(a, f) && r.proveCond(b, f) {
			return true, nil
		}
	}
	if b, ok := utf8ValidArg(want); ok && r.utf8Valid(b, f) {
		return true, nil
	}
	// A COMPARISON OF CLOSED INTEGER TERMS IS DECIDED IN ℤ, exactly: `mod 2^64`'s
	// divisor reaches here as 18446·10¹⁵ + 744… (a literal past int64), which
	// the word's evaluation does not fold. Folding in a proof is no staging:
	// nothing is emitted from it (ADR 0009 governs code).
	if v, ok := closedIntComparison(want); ok {
		if v {
			return true, nil
		}
		if r.probe {
			return false, nil
		}
		return false, fmt.Errorf("%s requires %s, which is false at this call", core.ShowName(name), core.ShowTerm(want))
	}
	// A GOAL WITH A DISJUNCTION IN IT is decided by the sequent calculus's
	// right-hand rules (goalHolds). Scalar's precondition on `string-of` is the
	// first: 0 ≤ c ≤ 10FFFF and (c ≤ D7FF or c ≥ E000) (gotarget-2026-09-30).
	if hasDisjunction(want) {
		if r.goalHolds(want, f) {
			return true, nil
		}
		if r.probe {
			return false, nil
		}
		return false, fmt.Errorf("%s requires %s, which does not follow\n  known: %s\n"+
			"  A disjunction is proven by proving one side, or by an assumption that is the same "+
			"term; a case split over a disjunctive fact is not attempted (docs/spec/refinements.md §3b).",
			core.ShowName(name), core.ShowTerm(want), f.known())
	}
	// A DISEQUALITY is a disjunction, so the conjunctive fragment cannot hold
	// the goal — but it can hold each side. `d ≠ 0` is `d < 0 ∨ d > 0`, and
	// proving either proves it (integers.md §5).
	if lo, hi, isNe := disequality(want); isNe {
		if f.entailsEither(lo, hi) {
			return true, nil
		}
		if k, ok := neKey(want); ok && f.entailsOpaque(k) {
			return true, nil
		}
		if r.probe {
			return false, nil
		}
		return false, fmt.Errorf("%s requires %s, which does not follow\n  known: %s",
			core.ShowName(name), core.ShowTerm(want), f.known())
	}
	goals, ok := f.oblig(want)
	if !ok {
		// Outside the fragment: an opaque atom (refinements.md §3). It can be
		// discharged only by an assumption that is the SAME term; otherwise it
		// is propagated, never assumed, and the note says so.
		if f.entailsOpaque(opaqueKey(want)) {
			return true, nil
		}
		// A QUANTIFIED `where`, a buffer's C string ∃ i : b[i] == 0 (ADR 0168),
		// is the logic's, decided as an `assert` is (ADR 0145)
		if core.HasFormula(want) && !PlantHostFormulaUnread && r.formulaHolds(want, f.clone()) {
			return true, nil
		}
		// A CLOSED COMPARISON IS DECIDED BY EVALUATING IT: `(!= 3.0 0)` compares
		// two literals, which is exact on every host (refinements.md §3a, route 3).
		if v, closed := closedComparison(want); closed {
			if v {
				return true, nil
			}
			if r.probe {
				return false, nil
			}
			return false, fmt.Errorf("%s requires %s, which is false", core.ShowName(name), core.ShowTerm(want))
		}
		// NOT DISCHARGED, SO REFUSED (refinements.md §3a). This was a note —
		// "propagated, not proven" — and the program was emitted, relying on a
		// runtime check at a boundary that nothing emitted. A speculative walk
		// only reports that it did not prove.
		if r.probe {
			return false, nil
		}
		if base, i, ok := cstrVariantOf(name); ok && i < len(p.Names) {
			// A BUFFER AT A C-STRING PARAMETER (ADR 0168), said in the
			// declaration's terms: its parameter, not the residual's binder
			return false, fmt.Errorf("%s's argument %d is a table where a C string is wanted, and a table is one "+
				"only where it holds a 0, its first 0 ending the string: it requires %s (ADR 0168), which does not "+
				"follow at this call. A guard proves it, or the promise of the host that wrote the table.",
				core.ShowName(base), i+1, core.ShowTerm(holdsNul(p.Names[i])))
		}
		return false, fmt.Errorf("%s requires %s, which is outside the decided fragment and does "+
			"not follow\n  known: %s\n  An obligation is discharged by a proof, by an assumption that "+
			"is the same term, or by evaluating a comparison of literals; otherwise the call is not "+
			"known to be defined, and the program is refused (docs/spec/refinements.md §3a).",
			core.ShowName(name), core.ShowTerm(want), f.known())
	}
	if !allEntailed(f, goals) && r.firstAlien(want, f) != nil {
		budget := splitBudget
		if r.provedBySplit(want, f, &budget) {
			return true, nil
		}
	}
	for _, g := range goals {
		if !f.entails(g) {
			if r.probe {
				return false, nil
			}
			shown := g.String() + " <= 0"
			if r.tgt.hasSpec(want) {
				// a symbol of the logic has no linear term a program wrote: the conjunct
				// that does not follow, as it is written
				shown = r.tgt.ShowClaim(want)
				for _, c := range conjuncts(want) {
					if cg, ok := f.oblig(c); ok && !allEntailed(f, cg) {
						shown = r.tgt.ShowClaim(c)
						break
					}
				}
			}
			return false, fmt.Errorf("%s requires %s, which does not follow\n  known: %s",
				core.ShowName(name), shown, f.known())
		}
	}
	return true, nil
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

// conjParts and disjParts read the reader's erased spellings (booleans.md):
// `(and a b)` is `(if a b false)` and `(or a b)` is `(if a true b)`.
func conjParts(t *core.Term) (*core.Term, *core.Term, bool) {
	if t.Kind != core.KApp || t.Op().Kind != core.KName {
		return nil, nil, false
	}
	a := t.Args()
	switch {
	case isOp(t.Op().Name, "and") && len(a) == 2:
		return a[0], a[1], true
	case isOp(t.Op().Name, "if") && len(a) == 3 && a[2].Kind == core.KBool && !a[2].IsTrue():
		return a[0], a[1], true
	}
	return nil, nil, false
}

func disjParts(t *core.Term) (*core.Term, *core.Term, bool) {
	if t.Kind != core.KApp || t.Op().Kind != core.KName {
		return nil, nil, false
	}
	a := t.Args()
	switch {
	case isOp(t.Op().Name, "or") && len(a) == 2:
		return a[0], a[1], true
	case isOp(t.Op().Name, "if") && len(a) == 3 && a[1].Kind == core.KBool && a[1].IsTrue():
		return a[0], a[2], true
	}
	return nil, nil, false
}

// hasDisjunction reports a disjunction under the goal's conjunctions.
func hasDisjunction(t *core.Term) bool {
	if a, b, ok := conjParts(t); ok {
		return hasDisjunction(a) || hasDisjunction(b)
	}
	_, _, ok := disjParts(t)
	return ok
}

// goalHolds decides a goal by the rules above; an atom by the fragment, by an
// assumption that is the same term, or by evaluating a closed comparison.
func (r *refiner) goalHolds(t *core.Term, f *facts) bool {
	if a, b, ok := conjParts(t); ok {
		return r.goalHolds(a, f) && r.goalHolds(b, f)
	}
	if a, b, ok := disjParts(t); ok {
		return f.entailsOpaque(opaqueKey(t)) || r.goalHolds(a, f) || r.goalHolds(b, f)
	}
	if lo, hi, isNe := disequality(t); isNe {
		// A ≠ IS A DISJUNCTION the fragment cannot hold, so an assumed one is
		// an atom under neKey, its two sides ordered by ≠'s symmetry. A goal
		// ≠, a disjunct among them, is that atom too (strings-2026-11-16): a
		// realization's `b == -1` guard gives ne(b, −1), which sdiv's `where`
		// asks inside a disjunction, and only the two strict sides were tried.
		if k, ok := neKey(t); ok && f.entailsOpaque(k) && !PlantNeGoalUnmatched {
			return true
		}
		return f.entailsEither(lo, hi)
	}
	if goals, ok := f.oblig(t); ok {
		for _, g := range goals {
			if !f.entails(g) {
				return false
			}
		}
		return true
	}
	if f.entailsOpaque(opaqueKey(t)) {
		return true
	}
	v, closed := closedComparison(t)
	return closed && v
}

// ensured is the postcondition a call GUARANTEES, with the arguments
// substituted for the parameter names and `result` for the value, or nil.
//
// It returns nil unless the precondition was PROVEN -- Lemma 1 -- and treats
// a primitive that declares none as having P = true, which holds vacuously.
func (r *refiner) ensured(p Prim, args []*core.Term, result *core.Term,
	proven bool) *core.Term {
	if p.Ensures == nil || !proven {
		return nil
	}
	sub := map[string]*core.Term{core.ResultName: result}
	for i, n := range p.Names {
		if n != "" && i < len(args) {
			sub[n] = args[i]
		}
	}
	return core.Rename2(p.Ensures, sub)
}

// iterate collects facts from a loop's guards — docs/spec/iteration.md §6.
//
// This is the half of the design that GAINS over fold-range. A fold's bound is
// implied by the primitive, and the checker has to know the convention; a
// loop's is written down as a guard, so inside a clause the guard simply holds.
// Ordinary Hoare logic, and the loop variables are bound to their initial
// values on entry, which is what makes `(int.lt i (alen a))` usable at all.
func (r *refiner) iterate(args []*core.Term, f *facts) error {
	// THIS LOOP'S STATED INVARIANT, if its mark handed one on (invariantMark):
	// taken here so no inner loop sees it, and set only around this loop's own
	// Houdini calls.
	inv := r.nextInv
	r.nextInv = nil
	if len(args) < 2 || args[0].Kind != core.KFn {
		return nil
	}
	lam := args[0]
	inits := args[1:]
	for _, z := range inits {
		if err := r.walk(z, f); err != nil {
			return err
		}
	}
	r.forget(lam.Params...)
	g := f.clone()
	// On entry each variable equals its initial value. That is sound for the
	// FIRST iteration only, so it is deliberately not assumed: what is assumed
	// is only what every iteration guarantees — the guard of the clause being
	// entered, below — plus 0 <= i for any variable whose every `again`
	// argument is itself plus a non-negative literal.
	for i, n := range lam.Params {
		if i < len(inits) {
			if e, ok := f.lin(inits[i]); ok {
				// Non-decreasing by the SYNTACTIC rule — every `again` adds a
				// literal — or by loop monotonicity's relation `e ⊒ S`, which also
				// sees an index assigned a scanner's result (monotone.go, rule 6).
				//
				// And the start need not be a literal. The theorem gives v >= z for
				// the value z had on ENTRY, and every name z mentions is immutable,
				// so whatever the entry facts prove about z holds of it at every
				// iteration: `0 <= z` entailed there is `0 <= v` throughout. A
				// literal is the case with no names, decided by the same call.
				if f.entails(constant(0).addScaled(e, -1)) &&
					(nonDecreasing(lam.Body(), i, n) || monotoneStep(r.tgt, lam, i)) {
					g.assumeLE(constant(0).addScaled(variable(n), -1), "0 <= "+n)
				}
			}
		}
	}
	// A THREADED array is a loop variable, and the obligations that index it
	// are inside the loop. Establish its length the same way valueLength does —
	// from the initial value, verified against every back edge — and record the
	// equation so `i < len(c)` has something to resolve against.
	lens, _ := r.threadLengths(lam, inits, newLenEnv(), 0, f)
	for i, n := range lam.Params {
		if lens[i] != nil {
			r.assumeLengthEq(g, n, lens[i])
		}
	}
	r.loopInv = inv
	r.loopInvariants(lam, inits, f, g)
	r.loopInv = nil
	// THIS LOOP'S FORMULA INVARIANT, assumed of its variables in the body
	if fi := r.nextFInv; fi != nil {
		r.nextFInv = nil
		if len(lam.Params) >= len(fi.at) {
			zs := make([]*core.Term, len(fi.at))
			for i, j := range fi.at {
				zs[i] = core.Name(lam.Params[j])
			}
			// its quantifier-free conjuncts are facts like any (m = lo + (hi − lo)/2
			// bounds an index), the rest the logic's
			for _, c := range conjunctsOf(fi.inv.OpenWith(zs)) {
				if core.HasFormula(c) {
					g.formulas = append(g.formulas, c)
				} else {
					assume(g, c)
					g.formulas = append(g.formulas, c)
				}
			}
			fi.depth = r.loopDepth + 1
			r.fInvs = append(r.fInvs, fi)
			defer func() { r.fInvs = r.fInvs[:len(r.fInvs)-1] }()
		}
	}
	r.contentInvariants(lam, inits, f, g)
	if r.bodyFacts == nil {
		r.bodyFacts = map[string]*facts{}
	}
	r.bodyFacts[bodyKey(r.tgt, lam, inits, f)] = g
	r.loopDepth++
	defer func() { r.loopDepth-- }()
	notes := len(r.notes)
	err := r.clauses(lam.Body(), g)
	if err == nil || r.probe || r.probeDepth > 0 {
		return err
	}
	// THE FIRST ITERATION PEELED (refinements.md §5d), tried only where the
	// walk above refuses, so a program that compiles today pays nothing for it.
	refused := append([]string(nil), r.notes[notes:]...)
	r.notes = r.notes[:notes]
	r.peelInv = inv
	ok := r.peeled(lam, inits, f, g) == nil
	r.peelInv = nil
	if ok {
		return nil
	}
	r.notes = append(r.notes[:notes], refused...)
	return err
}

// peeled checks a loop's body as two cases that cover every iteration
// (refinements.md §5d): the FIRST, where each variable is its initial value, and
// every LATER one, whose states are reached from the first iteration's back
// edges. The later invariants are Houdini's, entered from those edges instead
// of from the initial values, so a relation that holds only once the loop has
// gone round once is convex there: freq's `dists` opens a group on its first
// word, so d ≥ 1 from the second iteration on, where k = 0 ∨ d ≥ 1 is all
// that holds of every iteration. Loop peeling; the iteration space partitioned
// as trace partitioning partitions it (Mauborgne and Rival, ESOP 2005).
func (r *refiner) peeled(lam *core.Term, inits []*core.Term, f, g *facts) error {
	params := lam.Params
	if len(inits) < len(params) {
		return fmt.Errorf("a loop with fewer initial values than variables")
	}
	first := g.clone()
	initSub := map[string]*core.Term{}
	for i, n := range params {
		initSub[n] = inits[i]
		if e, ok := f.lin(inits[i]); ok {
			first.assumeEQ(n, e)
		}
	}
	var entries []loopEntry
	var templ [][]*core.Term
	short := false
	lets := bodyLets(r.tgt, lam.Body())
	scope := map[string]bool{}
	freeNames(lam, scope)
	for _, z := range inits {
		freeNames(z, scope)
	}
	q := *r
	q.loopDepth = 0
	q.onAgain = func(args []*core.Term, at *facts) {
		if len(args) < len(params) {
			short = true
			return
		}
		sub := map[string]*core.Term{}
		row := make([]*core.Term, len(params))
		for i, n := range params {
			sub[n] = args[i]
			row[i] = core.Rename2(closeLets(args[i], lets, 0), initSub)
			// A CANDIDATE IS A FORMULA AT THE LOOP'S HEAD: its names are the loop's
			// variables and what is in scope outside the loop. An argument that reads a
			// name of the body is of the iteration that bound it, and the next one binds
			// the same name again: s <= t and t <= s, t the first iteration's s + 1, hold
			// at the back edge whatever t is, so s + 1 = t = s was an invariant, and every
			// later index was proven from it (peelscope-2026-11-30).
			if !PlantPeeledNameOfTheBody && !r.inScope(row[i], scope) {
				row[i] = core.Name(n) // no template
			}
		}
		entries = append(entries, loopEntry{sub, at})
		templ = append(templ, row)
	}
	if err := q.clauses(lam.Body(), first); err != nil && !plantPeelFault {
		return err
	}
	r.notes, r.splitFresh = q.notes, q.splitFresh
	if short {
		return fmt.Errorf("a back edge with fewer arguments than variables")
	}
	later := g.clone()
	if len(entries) > 0 {
		r.loopInv = r.peelInv
		r.houdini(lam, templ, entries, later)
		r.loopInv = nil
	}
	return r.clauses(lam.Body(), later)
}

// PlantPeeledNameOfTheBody lets a later iteration's candidate read a name the first iteration bound: a loop that runs its
// index below 0 is accepted (TestAPeeledCandidateIsInScope).
var PlantPeeledNameOfTheBody bool

// PlantPeeledLetKept leaves such a name as it is where its binding is linear, so there is no candidate
// (TestAPeeledCandidateIsInScope).
var PlantPeeledLetKept bool

// freeNames adds t's free names.
func freeNames(t *core.Term, out map[string]bool) {
	if t == nil {
		return
	}
	if t.Kind == core.KName {
		out[t.Name] = true
	}
	for _, k := range t.Kids {
		freeNames(k, out)
	}
}

// inScope is whether every name t reads is in scope or the target's.
func (r *refiner) inScope(t *core.Term, scope map[string]bool) bool {
	fv := map[string]bool{}
	freeNames(t, fv)
	for n := range fv {
		if _, prim := r.tgt.Prims[n]; !prim && !scope[n] {
			return false
		}
	}
	return true
}

// bodyLets is the linear value of each name a loop's body binds by a `let` once; nil for a name bound again.
func bodyLets(tgt *Target, body *core.Term) map[string]*core.Term {
	out := map[string]*core.Term{}
	var walk func(t *core.Term)
	walk = func(t *core.Term) {
		if t == nil {
			return
		}
		if t.Kind == core.KFn {
			for _, p := range t.Params {
				out[p] = nil
			}
			walk(t.Body())
			return
		}
		if v, lam, ok := asLet(tgt, t); ok {
			x := lam.Params[0]
			if _, again := out[x]; again {
				out[x] = nil
			} else if _, lin := asLinear(v); lin {
				out[x] = v
			} else {
				out[x] = nil
			}
			walk(v)
			walk(lam.Body())
			return
		}
		for _, k := range t.Kids {
			walk(k)
		}
	}
	walk(body)
	return out
}

// closeLets is t with each name of the body its value.
func closeLets(t *core.Term, lets map[string]*core.Term, depth int) *core.Term {
	if PlantPeeledLetKept || depth > 8 {
		return t
	}
	fv, sub := map[string]bool{}, map[string]*core.Term{}
	freeNames(t, fv)
	for n := range fv {
		if v := lets[n]; v != nil {
			sub[n] = v
		}
	}
	if len(sub) == 0 {
		return t
	}
	return closeLets(core.Rename2(t, sub), lets, depth+1)
}

// plantPeelFault is a planted fault for TestPeelingChecksTheFirstIteration: it
// skips the first iteration's check, so only the later ones are proven.
var plantPeelFault = false

// provedBySplit tries to PROVE a goal that is outside the fragment because a
// CONDITIONAL or a `let` sits somewhere inside it — at the top, as a clamped
// index, or nested under arithmetic, as a strided clamp `4·(clamp k) + 2`.
//
// THE ALGEBRA IS CASE-OF-CASE, the commuting conversion reduction already uses
// (sums.md): for any context C[·],
//
//	C[(if c a b)]            =  (if c C[a] C[b])
//	C[(let v (fn (x) e))]    =  (let v (fn (x) C[e]))        x fresh
//
// so, for a goal G,
//
//	G(C[(if c a b)])  ⟺  (c → G(C[a]))  ∧  (¬c → G(C[b]))
//
// and a `let` becomes an assumption `x = v` when v is linear (and x is otherwise
// opaque, which only weakens). That is Nelson & Oppen's purification made EXACT
// rather than approximated: the alien subterm is not replaced by a name carrying
// template facts — the goal is split on it, so no template has to foresee the
// bound (`4·k + 2 < 2048` is not a side of any guard in sight). Each split is
// sound because exactly one branch is evaluated, under the facts that hold on
// its path.
//
// IT IS A PROOF ATTEMPT, never a refusal (joinindex-2026-09-16): a goal it cannot
// prove is propagated exactly as before. The split is bounded — `splitBudget`
// leaves — because it is exponential in the number of aliens, and a goal with
// more is left to the note.
func (r *refiner) provedBySplit(goal *core.Term, f *facts, budget *int) bool {
	// Under the given facts first, and with the guarded facts instantiated on
	// the goal's terms only if that fails (instantiatedAt): most goals need
	// none, and the instances cost an entailment per guard.
	if r.provedBySplitIn(goal, f, budget) {
		return true
	}
	if g := instantiatedAt(f, goal); g != f {
		return r.provedBySplitIn(goal, g, budget)
	}
	return false
}

func (r *refiner) provedBySplitIn(goal *core.Term, f *facts, budget *int) bool {
	if *budget <= 0 {
		return false
	}
	alien := r.firstAlien(goal, f)
	if alien == nil {
		goals, ok := f.oblig(goal)
		if !ok {
			return false
		}
		for _, g := range goals {
			if !f.entails(g) {
				return false
			}
		}
		*budget--
		return true
	}
	// A LOOP is named too: C[loop] = let x = loop in C[x], and x carries the
	// loop's result summary. β substitutes a scanner used once straight into the
	// `again` that consumes it, so a back-edge argument is often the loop itself.
	if alien.Op().Kind == core.KName && (loopKinds[alien.Op().Name] || isContentRead(alien, f)) {
		r.splitFresh++
		x := fmt.Sprintf("#s%d", r.splitFresh)
		inner := f.clone()
		r.summarizeNamed(inner, x, alien, f)
		return r.provedBySplitIn(replaceTerm(goal, alien, core.Name(x)), inner, budget)
	}
	if v, lam, isLet := asLet(r.tgt, alien); isLet {
		r.splitFresh++
		x := fmt.Sprintf("#s%d", r.splitFresh)
		inner := f.clone()
		if e, ok := f.lin(v); ok {
			inner.assumeEQ(x, e)
		} else {
			r.joinConditional(inner, x, v, f)
		}
		body := lam.OpenWith([]*core.Term{core.Name(x)})
		return r.provedBySplitIn(replaceTerm(goal, alien, body), inner, budget)
	}
	args := alien.Args()
	c := args[0]
	taken := f.clone()
	r.guard(taken, c, true)
	if !r.provedBySplitIn(replaceTerm(goal, alien, args[1]), taken, budget) {
		return false
	}
	missed := f.clone()
	r.guard(missed, c, false)
	return r.provedBySplitIn(replaceTerm(goal, alien, args[2]), missed, budget)
}

// guard assumes a clause guard — or its negation — with every alien subterm of
// its comparison NAMED first.
//
// A hypothesis cannot be split the way a goal is: splitting `C[if c a b]` as a
// fact gives a DISJUNCTION, which a conjunction of inequalities cannot hold. It
// can be NAMED exactly: C[e] is `let x = e in C[x]`, so assuming C[x] together
// with what is known of x — a loop's result summary, a conditional's branch
// join — loses nothing that the opaque atom kept, and reads what it could not.
// β puts a scanner used once straight into the guard that tests it, so
// `(< u (loop …))` is a comparison the fragment could never read before.
func (r *refiner) guard(f *facts, c *core.Term, holds bool) {
	// A GUARD UNDER A MARK IS THAT GUARD: (#reqw "def" φ c) is c, its
	// obligation φ decided apart (requireMark). A segment's formation stands
	// around a comparison that measured it.
	for c != nil && core.IsRequireWhere(c) {
		c = c.Kids[3]
	}
	// THE PATH'S GUARD ON THE PROGRAM'S TERMS, for the logic (ADR 0145 stage
	// 3): its reads join the index set where a universal is instantiated, as
	// binary search's a[mid] < t must for sortedness at (k, mid), and a failed
	// conjunction, which the linear facts cannot hold, is read exactly, as
	// its exit's lo >= hi must be
	if c != nil && !PlantGuardsUnkept {
		g := c
		if !holds {
			g = core.App(core.Name("if"), c, core.Bool(false), core.Bool(true))
		}
		f.guards = append(f.guards, g)
	}
	// A DISJUNCTION THAT FAILED IS A CONJUNCTION (refinements.md §5d). `or` is
	// erased to `(if a true b)` (ADR 0017), and ¬(a ∨ b) = ¬a ∧ ¬b, each conjunct
	// a guard of its own; a disjunction that HOLDS stays out of the fragment
	// (§3b), as does a conjunction that fails.
	if a, b, ok := erasedOr(c); ok && !holds {
		r.guard(f, a, false)
		r.guard(f, b, false)
		return
	}
	// A CONJUNCTION THAT FAILED is the clause ¬a ∨ ¬b: kept, for unit resolution
	// below, and a GUARD THAT HOLDS resolves every such clause it is a literal
	// of. freq's `dists` exits on (and new? (>= d nd)) and then takes new?, so
	// d < nd there.
	if c != nil && !holds {
		if a, b, ok := erasedAnd(c); ok {
			f.failedAnd = append(f.failedAnd, [2]*core.Term{a, b})
		}
	}
	if c != nil && holds && len(f.failedAnd) > 0 {
		k := c.String()
		var resolved []*core.Term
		for _, cl := range f.failedAnd {
			switch k {
			case cl[0].String():
				resolved = append(resolved, cl[1])
			case cl[1].String():
				resolved = append(resolved, cl[0])
			}
		}
		for _, other := range resolved {
			r.guard(f, other, false)
		}
	}
	// A GUARD x = c WITH c OUTSIDE x's EXACT VALUE SET holds on no execution,
	// so the path it opens is infeasible: assume 1 ≤ 0, from which the
	// fragment entails anything, as it should on a path no run takes.
	if holds && c != nil && c.Kind == core.KApp && c.Op().Kind == core.KName && len(c.Args()) == 2 &&
		(c.Op().Name == "=" || isOp(c.Op().Name, "eq")) {
		a, b := c.Args()[0], c.Args()[1]
		if a.Kind == core.KInt {
			a, b = b, a
		}
		if a.Kind == core.KName && b.Kind == core.KInt {
			if set, ok := f.finite[a.Name]; ok {
				in := false
				for _, v := range set {
					in = in || v == b.Int
				}
				if !in {
					f.assumeLE(constant(1), fmt.Sprintf("%s = %d, outside %s's values %v", a.Name, b.Int, a.Name, set))
				}
			}
		}
	}
	if c != nil && c.Kind == core.KApp && c.Op().Kind == core.KName && len(c.Args()) == 2 {
		if _, _, isLet := asLet(r.tgt, c); !isLet {
			if p, known := r.tgt.Prims[c.Op().Name]; !known || p.Kind != "cond" {
				kids := append([]*core.Term(nil), c.Kids...)
				for i := 1; i < len(kids); i++ {
					for n := 0; n < 4; n++ {
						alien := r.firstAlien(kids[i], f)
						if alien == nil {
							break
						}
						r.splitFresh++
						x := fmt.Sprintf("#g%d", r.splitFresh)
						r.summarizeNamed(f, x, alien, f)
						kids[i] = replaceTerm(kids[i], alien, core.Name(x))
					}
				}
				named := *c
				named.Kids = kids
				// BOTH are true, and both are kept: the original is what an
				// opaque goal written the same way matches syntactically, and the
				// named comparison is what the fragment can read.
				if holds {
					assume(f, c)
				} else if n := negate(c); n != nil {
					assume(f, n)
				}
				c = &named
			}
		}
	}
	if holds {
		assume(f, c)
		return
	}
	if n := negate(c); n != nil {
		assume(f, n)
	}
}

// summarizeNamed gives the fresh name x what is known of the alien term e, under
// facts at: a loop's result summary, or a conditional's (or `let`'s) branch join.
func (r *refiner) summarizeNamed(into *facts, x string, e *core.Term, at *facts) {
	if isContentRead(e, at) {
		// THE NAME IS THE READ (refinements.md §5e): a read is an atom, and a fact
		// about it elsewhere in the facts is a fact about x.
		if l, ok := into.lin(e); ok {
			into.assumeEQ(x, l)
		}
		for _, phi := range r.readFacts(e, at) {
			assume(into, instance(phi, core.Name(x)))
		}
		return
	}
	if e.Op().Kind == core.KName && loopKinds[e.Op().Name] {
		if args := e.Args(); len(args) > 1 {
			if _, done := r.bodyFacts[bodyKey(r.tgt, args[0], args[1:], at)]; done {
				r.summarizeLoop(into, x, e)
				return
			}
		}
		// THE MEMO (refineMemo.summary): a dry walk of the whole loop, repeated in
		// every Houdini round around it, is the cost this avoids.
		key := ""
		if r.memo != nil {
			key = fmt.Sprintf("%d:%s|%d:%s|%d:%s|%d", len(e.String()), e.String(),
				len(at.fingerprint()), at.fingerprint(), len(into.fingerprint()), into.fingerprint(), r.probeDepth)
			if m, hit := r.memo.summary[key]; hit {
				for _, c := range m.kept {
					assume(into, core.Rename2(c, map[string]*core.Term{m.x: core.Name(x)}))
				}
				return
			}
		}
		bound := map[string]bool{}
		for k, v := range r.bound {
			bound[k] = v
		}
		d := &refiner{tgt: r.tgt, bound: bound, pure: r.pure, probe: true, probeDepth: r.probeDepth, memo: r.memo}
		_ = d.walk(e, at)
		kept := d.summarizeLoop(into, x, e)
		if r.memo != nil {
			r.memo.summary[key] = summaryMemo{x: x, kept: kept}
		}
		return
	}
	r.joinConditional(into, x, e, at)
}

// guardMentions reports whether a conditional's guard in t, outside any λ,
// mentions the name x.
func (r *refiner) guardMentions(t *core.Term, x string, depth int) bool {
	if t == nil || t.Kind != core.KApp || depth > 8 {
		return false
	}
	if op := t.Op(); op.Kind == core.KName {
		if p, known := r.tgt.Prims[op.Name]; known && p.Kind == "cond" && len(t.Args()) == 3 {
			if mentionsName(t.Args()[0], x) {
				return true
			}
		}
	}
	for _, k := range t.Kids {
		if r.guardMentions(k, x, depth+1) {
			return true
		}
	}
	return false
}

// mentionsAnyKey reports whether a linear form has a variable in names.
func mentionsAnyKey(l *linear, names map[string]bool) bool {
	for v := range l.coef {
		if names[v] {
			return true
		}
	}
	return false
}

// mentionsRead reports whether t reads a table outside any λ: an atom since
// refinements.md §5e, which the joins keep opaque.
func (r *refiner) mentionsRead(t *core.Term) bool {
	if t == nil || t.Kind != core.KApp {
		return false
	}
	if op := t.Op(); op.Kind == core.KName && len(t.Args()) == 1 && r.pure != nil && r.pure(readQuery+op.Name) {
		return true
	}
	for _, k := range t.Kids {
		if r.mentionsRead(k) {
			return true
		}
	}
	return false
}

// splitBudget bounds provedBySplit's leaves. The corpus's goals carry at most
// three aliens; 64 leaves is two more levels than that needs.
const splitBudget = 64

// firstAlien is the leftmost-outermost conditional or `let` in a goal, outside
// any lambda — the subterm the next split is on.
func (r *refiner) firstAlien(t *core.Term, f *facts) *core.Term {
	if t == nil || t.Kind != core.KApp {
		return nil
	}
	// A READ OF A TABLE WITH CONTENT FACTS is named too, so its instances reach
	// the goal (Theorem D, emit/content.go).
	if isContentRead(t, f) {
		return t
	}
	if _, _, isLet := asLet(r.tgt, t); isLet {
		return t
	}
	if op := t.Op(); op.Kind == core.KName {
		if p, known := r.tgt.Prims[op.Name]; known && p.Kind == "cond" && len(t.Args()) == 3 {
			return t
		}
		if loopKinds[op.Name] {
			return t
		}
		// A LENGTH IS AN ATOM OF ITS SUBJECT (lengthVar): what lies inside the
		// subject says nothing to the linear goal, and splitting on it rewrites
		// the subject, so no fact keyed by it matches (a map's insert under its
		// capacity's mark, whose value holds a conditional). Only a conditional
		// SUBJECT is split, len(if c a b) = if c len(a) len(b).
		if isLenOp(op.Name) && len(t.Args()) == 1 && !PlantSplitInsideLen {
			if s := lengthSubject(t.Args()[0]); s.Kind == core.KApp && s.Op().Kind == core.KName {
				if p, known := r.tgt.Prims[s.Op().Name]; known && p.Kind == "cond" && len(s.Args()) == 3 {
					return s
				}
			}
			return nil
		}
	}
	for _, a := range t.Args() {
		if found := r.firstAlien(a, f); found != nil {
			return found
		}
	}
	return nil
}

// replaceTerm rebuilds t with the one subterm `old` (by identity) replaced.
func replaceTerm(t, old, new *core.Term) *core.Term {
	if t == old {
		return new
	}
	if t == nil || t.Kind != core.KApp {
		return t
	}
	kids := make([]*core.Term, len(t.Kids))
	changed := false
	for i, k := range t.Kids {
		kids[i] = replaceTerm(k, old, new)
		changed = changed || kids[i] != k
	}
	if !changed {
		return t
	}
	out := *t
	out.Kids = kids
	return &out
}

// loopInvariants assumes every candidate linear inequality over a loop's
// variables that is an INDUCTIVE INVARIANT, decided by the fragment rather than by
// the shape of the step (inductive-2026-09-16, generalised).
//
// THEOREM (inductive invariant). Let C be a set of linear inequalities over the
// loop variables v̄ such that the entry facts F prove each φ ∈ C with v̄ := z̄, and
// at every back edge `(again ā)`, reached under facts P,
// P ∧ ⋀C ⊢ φ[ā/v̄] for every φ ∈ C. Then ⋀C holds at every iteration.
// Proof: induction on iterations, simultaneously over C. On entry by the first
// hypothesis; if ⋀C holds at an iteration, the back edge taken is reached under
// facts that hold there, so ⋀C holds of the next values. ∎
//
// P may be used because the facts `iterate` keeps in a body never include a
// variable's initial value — only what every iteration guarantees.
//
// FINDING C is Houdini (Flanagan & Leino, FME 2001) over a FINITE set of
// templates fixed before the fixpoint — Sankaranarayanan, Sipma & Manna's shape:
//
//	0 ≤ v          v ≤ s,  s ≤ v   for s a linear side of a guard in the clause chain
//	z ≤ v, v ≤ z   for z an initial value naming no loop variable (a frame term)
//	u ≤ v          for two loop variables — the difference template, count ≤ trips
//
// Discarding only weakens the hypotheses, so the iteration is monotone and stops
// within |C| + 1 rounds at the greatest jointly inductive subset. A candidate the
// templates do not generate is not searched for.
//
// Each round is a dry walk of the body (refiner.probe), which reads the facts at
// each of this loop's back edges — including the result summaries of loops inside
// it, to a fixed probe depth.
func (r *refiner) loopInvariants(lam *core.Term, inits []*core.Term, f, g *facts) {
	if r.probeDepth >= 3 {
		return
	}
	params := lam.Params
	if len(inits) < len(params) {
		return
	}
	// THE MEMO (refineMemo). Keyed before g is touched; every exit below records
	// what it assumed into g, which is the whole of the answer.
	var key string
	// A loop with a stated invariant is decided afresh: the memo's answer
	// records what was kept, not whether the invariant was (invKept).
	if r.memo != nil && r.loopInv == nil {
		key = fmt.Sprintf("%s%d:%s|%d", loopKey(lam, inits, f), len(g.fingerprint()), g.fingerprint(), r.probeDepth)
		if kept, hit := r.memo.houdini[key]; hit {
			for _, c := range kept {
				assume(g, c)
			}
			return
		}
	}
	entry := map[string]*core.Term{}
	for i, n := range params {
		entry[n] = inits[i]
	}
	kept := r.houdini(lam, [][]*core.Term{inits}, []loopEntry{{entry, f}}, g)
	if r.memo != nil && key != "" {
		r.memo.houdini[key] = kept
	}
}

// loopEntry is a state a loop is entered in: each variable's value, a term over
// names bound outside the loop, and the facts that hold there.
type loopEntry struct {
	sub map[string]*core.Term
	at  *facts
}

// houdini is the fixpoint of loopInvariants over any set of entry states: a
// candidate survives only if it holds in every entry and every back edge keeps
// it. templ are the values the `z ≤ v` templates draw on, one vector per entry.
// It assumes the survivors into g and returns them.
// PlantNoUpperFrame drops the v ≤ z frame template: TestAFallingCounterIsBoundedByItsStart
// must see a proof fail.
var PlantNoUpperFrame bool

func (r *refiner) houdini(lam *core.Term, templ [][]*core.Term, entries []loopEntry, g *facts) (kept []*core.Term) {
	params := lam.Params
	// A STATED INVARIANT'S CONJUNCTS ARE CANDIDATES THAT MUST SURVIVE (j.md
	// §2.8): Houdini keeps the greatest set inductive under itself, so a
	// conjunct kept is preserved by every back edge assuming the kept set, which
	// is Hoare's induction step; one dropped is no invariant. Kept, they are
	// assumed in the body with the rest. Its variables are the loop's of the
	// same name (invariantPositions).
	var required []*core.Term
	if inv := r.loopInv; inv != nil {
		r.loopInv = nil
		at := invariantPositions(inv, params)
		if at == nil {
			at = []int{}
		}
		names := make([]string, len(at))
		for i, j := range at {
			names[i] = params[j]
		}
		if len(names) == len(inv.Params) {
			required = append(required, conjuncts(inv.OpenWith(namesOf(names)))...)
		} else {
			required = append(required, core.Bool(false)) // unmatched: never kept
		}
		defer func() {
			all := true
			for _, c := range required {
				in := false
				for _, k := range kept {
					if k.String() == c.String() {
						in = true
					}
				}
				all = all && in
			}
			r.invKept = all || PlantInvariantUnchecked
		}()
	}
	// A LOOP VARIABLE THREADS A MAP when its initial value is one.
	for _, inits := range templ {
		for i, z := range inits {
			if i < len(params) && r.isMapTerm(z) {
				r.markMap(params[i])
			}
		}
	}
	var cands []*core.Term
	seen := map[string]bool{}
	add := func(a, b *core.Term) {
		c := core.App(core.Name("<="), a, b)
		k := c.String()
		if seen[k] || a.String() == b.String() {
			return
		}
		seen[k] = true
		// Already known — the syntactic rules gave it — or false on entry.
		if goals, ok := g.oblig(c); ok && allEntailed(g, goals) {
			return
		}
		for _, e := range entries {
			budget := splitBudget
			if !r.provedBySplit(core.Rename2(c, e.sub), e.at, &budget) {
				return
			}
		}
		cands = append(cands, c)
	}
	// The stated conjuncts first, checked on entry and every back edge as any
	// candidate is; a comparison is a candidate as written.
	for _, c := range required {
		k := c.String()
		if seen[k] {
			continue
		}
		seen[k] = true
		ok := true
		for _, e := range entries {
			budget := splitBudget
			if !r.provedBySplit(core.Rename2(c, e.sub), e.at, &budget) {
				ok = false
			}
		}
		if ok {
			cands = append(cands, c)
		}
	}
	zero := &core.Term{Kind: core.KInt}
	sides := r.guardSides(lam.Body())
	for i, n := range params {
		v := core.Name(n)
		add(zero, v)
		for _, sd := range sides {
			if mentionsName(sd, n) {
				continue
			}
			add(v, sd)
			add(sd, v)
		}
		// THE FRAME TEMPLATES, both directions: z ≤ v for a counter that only
		// rises from z, and v ≤ z for one that only falls from it (the first
		// under x ↦ −x). Houdini checks each, so a direction a loop does not
		// keep is discarded, never assumed (natnum-2026-11-10: render's scan
		// from n − 1 down).
		for _, inits := range templ {
			if i < len(inits) && !mentionsAny(inits[i], params) {
				add(inits[i], v)
				if !PlantNoUpperFrame {
					add(v, inits[i])
				}
			}
		}
		for _, u := range params {
			if u != n {
				add(core.Name(u), v)
			}
		}
		// v ≤ len t FOR t A LOOP VARIABLE WHOSE LENGTH IS ESTABLISHED (§5b): the
		// difference template with a length for the second variable, "index ≤
		// length". A count a read hands back is at most the length of the buffer
		// it fills (os.File.Read's law), and that bound has to cross the
		// iterations that consume the chunk (examples/lines/shape.oro).
		for _, t := range params {
			if t != n && g.hasLength(r.tgt, t) {
				add(v, core.App(core.Name("len"), core.Name(t)))
			}
		}
		// |dom t| ≤ v FOR t A LOOP VARIABLE THREADING A MAP (maps.md §6): the
		// map grows by at most one key a back edge (insert's postcondition) and
		// starts empty, so a loop that inserts once a step keeps its size below
		// its counter, the invariant each insert's capacity mark needs.
		for _, t := range params {
			if t != n && r.mapBinders[t] && !PlantNoMapTemplate {
				add(core.App(core.Name("len"), core.Name(t)), v)
			}
		}
	}
	// TRANSLATION INVARIANTS (translation.go): c·x̄ = c·z̄ for c orthogonal to every
	// back edge's step, as two inequalities Houdini checks like any candidate.
	for _, inits := range templ {
		for _, eq := range translationCandidates(lam, inits) {
			add(eq[0], eq[1])
			add(eq[1], eq[0])
		}
	}
	for round := 0; round <= len(cands) && len(cands) > 0; round++ {
		h := g.clone()
		for _, c := range cands {
			assume(h, c)
		}
		failed := map[int]bool{}
		bound := map[string]bool{}
		for k, v := range r.bound {
			bound[k] = v
		}
		dry := &refiner{tgt: r.tgt, bound: bound, pure: r.pure, probe: true, probeDepth: r.probeDepth + 1, memo: r.memo}
		dry.onAgain = func(args []*core.Term, at *facts) {
			sub := map[string]*core.Term{}
			for i, n := range params {
				if i < len(args) {
					sub[n] = args[i]
				}
			}
			// THE INSTANCES ONCE PER BACK EDGE: a candidate renamed by this edge
			// mentions the edge's arguments and the templates' constants, so lang's
			// guarded facts are instantiated on the arguments here, once, and every
			// candidate is checked against them with no retry (instantiatedAt). Per
			// candidate it doubled every failing check, which is most of them, and
			// windows' os programs compiled 1.7 times slower.
			if len(args) >= len(params) && len(args) > 0 {
				at = instantiatedAt(at, core.App(core.Name("again"), args...))
			}
			for i, c := range cands {
				if failed[i] {
					continue
				}
				budget := splitBudget
				if len(args) < len(params) || !dry.provedBySplitIn(core.Rename2(c, sub), at, &budget) {
					failed[i] = true
				}
			}
		}
		if err := dry.clauses(lam.Body(), h); err != nil {
			return // a probe that cannot walk the body licenses nothing
		}
		if len(failed) == 0 {
			for _, c := range cands {
				assume(g, c)
			}
			kept = cands
			return
		}
		var keep []*core.Term
		for i, c := range cands {
			if !failed[i] {
				keep = append(keep, c)
			}
		}
		cands = keep
	}
	return nil
}

// summarizeLoop gives a name bound to a LOOP'S RESULT what every exit satisfies.
//
// THEOREM (result summary). Let I be the invariants of the loop's body, and let
// each exit clause return r_j, reached under path facts P_j. If P_j ∧ I ⊢ φ(r_j)
// for every exit j, then φ(result). Proof: a loop has a value only at some exit
// on some iteration, where I and that exit's path facts hold. ∎ (Partial
// correctness: a loop that does not terminate has no value to be wrong about.)
//
// The candidate φ are `result ≤ s` and `s ≤ result` for s a guard side or an
// initial value naming no loop variable, and `0 ≤ result` — the same finite
// template set as the invariants, read at the exits. `nwords`' count is at most
// `len src` this way: the invariants say n ≤ i ≤ len src, and both exits return n.
func (r *refiner) summarizeLoop(inner *facts, x string, loop *core.Term) (kept []*core.Term) {
	return r.summarizeLoopAt(inner, x, loop, nil)
}

// PlantSecondComponentForgotten looks a tuple's later components' loop up under the
// facts the earlier ones added, where it is not found, so a loop's second result has
// no summary (TestEachComponentOfALoopsTupleHasItsFacts).
var PlantSecondComponentForgotten bool

func (r *refiner) summarizeLoopAt(inner *facts, x string, loop *core.Term, walked *facts) (kept []*core.Term) {
	for core.IsLoopInvariant(loop) && !PlantInvariantHidesLoop {
		loop = loop.Kids[3]
	}
	if loop.Kind != core.KApp || loop.Op().Kind != core.KName || !loopKinds[loop.Op().Name] {
		return nil
	}
	args := loop.Args()
	if len(args) < 2 || args[0].Kind != core.KFn {
		return nil
	}
	lam, inits := args[0], args[1:]
	body, ok := r.bodyFacts[bodyKey(r.tgt, lam, inits, inner)]
	if !ok && walked != nil {
		body, ok = r.bodyFacts[bodyKey(r.tgt, lam, inits, walked)]
	}
	if !ok {
		return nil
	}
	params := lam.Params
	type exit struct {
		value *core.Term
		at    *facts
	}
	var exits []exit
	var walk func(t *core.Term, at *facts)
	walk = func(t *core.Term, at *facts) {
		if t.Kind == core.KApp && t.Op().Kind == core.KName {
			if p, known := r.tgt.Prims[t.Op().Name]; known && p.Kind == "cond" && len(t.Args()) == 3 {
				c := t.Args()[0]
				taken := at.clone()
				r.guard(taken, c, true)
				walk(t.Args()[1], taken)
				missed := at.clone()
				r.guard(missed, c, false)
				walk(t.Args()[2], missed)
				return
			}
		}
		if hasAgain(t) {
			return // a back edge, not an exit
		}
		exits = append(exits, exit{t, at})
	}
	walk(lam.Body(), body)
	if len(exits) == 0 {
		return nil
	}
	res := core.Name(x)
	zero := &core.Term{Kind: core.KInt}
	var frames []*core.Term
	for _, sd := range r.guardSides(lam.Body()) {
		if !mentionsAny(sd, params) {
			frames = append(frames, sd)
		}
	}
	for _, z := range inits {
		if !mentionsAny(z, params) {
			frames = append(frames, z)
		}
	}
	try := func(c *core.Term) {
		for _, e := range exits {
			budget := splitBudget
			if !r.provedBySplit(core.Rename2(c, map[string]*core.Term{x: e.value}), e.at, &budget) {
				return
			}
		}
		assume(inner, c)
		kept = append(kept, c)
	}
	try(core.App(core.Name("<="), zero, res))
	for _, sd := range frames {
		try(core.App(core.Name("<="), res, sd))
		try(core.App(core.Name("<="), sd, res))
	}
	return kept
}

// guardSides is the linear-arithmetic sides of every comparison guarding a clause
// of a loop body's chain — the template vocabulary for its invariants.
func (r *refiner) guardSides(body *core.Term) []*core.Term {
	var out []*core.Term
	seen := map[string]bool{}
	var walk func(t *core.Term)
	walk = func(t *core.Term) {
		if t == nil || t.Kind != core.KApp || t.Op().Kind != core.KName {
			return
		}
		if p, known := r.tgt.Prims[t.Op().Name]; known && p.Kind == "cond" && len(t.Args()) == 3 {
			// A guard's comparisons, through the connectives it is built from:
			// `(and new? (>= d nd))` offers d and nd as an erased `if` (ADR 0017).
			// Sides only make candidates, each of which Houdini still checks.
			var sides func(c *core.Term, depth int)
			sides = func(c *core.Term, depth int) {
				if depth > 4 {
					return
				}
				if a, b, ok := erasedAnd(c); ok {
					sides(a, depth+1)
					sides(b, depth+1)
					return
				}
				if a, b, ok := erasedOr(c); ok {
					sides(a, depth+1)
					sides(b, depth+1)
					return
				}
				if c.Kind == core.KApp && len(c.Args()) == 2 {
					for _, sd := range c.Args() {
						if k := sd.String(); !seen[k] {
							seen[k] = true
							out = append(out, sd)
						}
					}
				}
			}
			sides(t.Args()[0], 0)
			walk(t.Args()[2])
		}
	}
	walk(body)
	return out
}

func mentionsAny(t *core.Term, names []string) bool {
	for _, n := range names {
		if mentionsName(t, n) {
			return true
		}
	}
	return false
}

func allEntailed(f *facts, goals []*linear) bool {
	for _, g := range goals {
		if !f.entails(g) {
			return false
		}
	}
	return true
}

// hasAgain reports whether t jumps back to the loop that owns it: an `again`
// outside any nested loop, whose own back edges are its own.
func hasAgain(t *core.Term) bool {
	if t == nil {
		return false
	}
	if t.Kind == core.KApp && t.Op().Kind == core.KName {
		if t.Op().Name == "again" {
			return true
		}
		if loopKinds[t.Op().Name] {
			return false
		}
	}
	if t.Kind == core.KFn {
		return hasAgain(t.Body())
	}
	for _, k := range t.Kids {
		if hasAgain(k) {
			return true
		}
	}
	return false
}

// clauses walks the if-chain, assuming each guard inside its own branch.
func (r *refiner) clauses(t *core.Term, f *facts) error {
	if t.Kind == core.KApp && t.Op().Kind == core.KName {
		if p, ok := r.tgt.Prims[t.Op().Name]; ok && p.Kind == "cond" && len(t.Args()) == 3 {
			args := t.Args()
			if err := r.walk(args[0], f); err != nil {
				return err
			}
			taken := f.clone()
			r.guard(taken, args[0], true)
			if err := r.clauses(args[1], taken); err != nil {
				return err
			}
			// The other half of Hoare logic, and the half that matters here:
			// reaching a later clause means every earlier guard was FALSE. That
			// is where `i < alen a` comes from in a search whose first clause is
			// `(int.ge i (alen a))`.
			missed := f.clone()
			r.guard(missed, args[0], false)
			return r.clauses(args[2], missed)
		}
	}
	return r.walk(t, f)
}

// loopKinds are the heads that OWN an `again`. `loop` is the only one the
// reader emits (core/read.go), and `fold-range` carries its index differently.
var loopKinds = map[string]bool{"loop": true}

// nonDecreasing reports whether loop variable i is only ever advanced by a
// non-negative amount — `(again … (int.add i k) …)` with k >= 0, or unchanged.
// That is what licenses `0 <= i` from a non-negative initial value.
func nonDecreasing(t *core.Term, i int, name string) bool {
	ok := true
	var walk func(*core.Term)
	walk = func(t *core.Term) {
		if t == nil || !ok {
			return
		}
		// A NESTED loop's `again` belongs to the nested loop. Descending into
		// one made the sieve's outer counter read `(again (+ j i))` — the
		// crossing loop's back edge, with the outer variable in the wrong
		// position — and conclude the counter might decrease. So `0 <= i` was
		// never derived, and the bounds obligation on `c[i]` sat silently
		// outside the fragment until `go.len` became recognisable and turned
		// the silence into a hard failure.
		if t.Kind == core.KApp && t.Op().Kind == core.KName {
			if p, known := loopKinds[t.Op().Name]; known && p {
				return
			}
		}
		if t.Kind == core.KApp && t.Op().Kind == core.KName && t.Op().Name == "again" {
			as := t.Args()
			if i >= len(as) {
				ok = false
				return
			}
			a := as[i]
			if a.Kind == core.KName && a.Name == name {
				return // unchanged
			}
			if a.Kind == core.KApp && a.Op().Kind == core.KName && isOp(a.Op().Name, "add") &&
				len(a.Args()) == 2 && a.Args()[0].Kind == core.KName && a.Args()[0].Name == name {
				if k, isLit := asLinear(a.Args()[1]); isLit {
					if c, isConst := k.constantValue(); isConst && c >= 0 {
						return
					}
				}
			}
			ok = false
			return
		}
		switch t.Kind {
		case core.KFn:
			walk(t.Body())
		case core.KApp:
			for _, k := range t.Kids {
				walk(k)
			}
		}
	}
	walk(t)
	return ok
}

// negate turns a comparison into its opposite, or reports that it cannot.
// Only the comparison atoms are negated: `not (and p q)` is a disjunction and
// the fragment has none, so it is dropped rather than approximated.
func negate(t *core.Term) *core.Term {
	if t.Kind != core.KApp || t.Op().Kind != core.KName || len(t.Args()) != 2 {
		return nil
	}
	name := t.Op().Name
	pre := ""
	if i := strings.LastIndex(name, "."); i >= 0 {
		pre, name = name[:i+1], name[i+1:]
	}
	// Resolve the target's own spelling first — `go.<` and `num/int.lt` are the
	// same relation, and without this negation worked on the portable layer and
	// silently did nothing on every native target.
	if a, ok := opAlias[name]; ok {
		name = a
	}
	opp := map[string]string{
		"lt": "ge", "ge": "lt", "le": "gt", "gt": "le", "eq": "ne", "ne": "eq",
	}[name]
	if opp == "" {
		return nil
	}
	// The CANONICAL spelling, not the target's. This term is only ever consumed
	// by the analysis — `assume` and `obligation` resolve it through the same
	// alias table — and it never reaches an emitter, so it does not matter that
	// no target declares a primitive called `go.ge`.
	return &core.Term{Kind: core.KApp, Kids: []*core.Term{
		core.Name(pre + opp), t.Args()[0], t.Args()[1]}}
}

// assumeLength records `len(name) = e` when the length of the bound value can
// be computed. The equation is recorded under EVERY spelling of length the
// target declares, because the goal will be written in whichever one the
// program used and `lengthVar` keys on that name.
func (r *refiner) assumeLength(f *facts, name string, value *core.Term) {
	if n, ok := r.valueLength(value, newLenEnv(), 0); ok {
		r.assumeLengthEq(f, name, n)
	}
}

// PlantMarkNoLength gives a value under an obligation's mark no length
// (TestTwoSegmentsOfOneBuffer's program is then refused).
var PlantMarkNoLength bool

// lenEnv is what valueLength knows of the names bound INSIDE the value it walks:
// each one's length, nil when unknown, and for a `let` binder whose value is
// linear, that value closed over the names outside. A name is inside iff it is
// a key of lens.
//
// THE INVARIANT (refinements.md §5b, "A length names no binder of its value"):
// a length valueLength returns is a linear form over quantities that exist where
// the value is USED, so it names no binder of the value. `(table (+ n 1) 7)`
// reads as `(let (+ n 1) (fn (#n) (build #n …)))`,
// and the count `#n` is n + 1 outside. Returned as `#n`, it named a variable no
// fact constrains, and when two fills were in scope, one variable for both: the
// first table's length was equated with the second's, and an index proven
// against the longer one read past the shorter (localtab-2026-10-14).
//
// A length is asked for where a name is measured, so a component's is found then (lazyLen): a join hands on what it wrote, most of it
// no table, and a projection walked for each component is mⁿ walks of n patterns one in another.
type lenEnv struct {
	lens map[string]*lazyLen
	vals map[string]*core.Term
}

func newLenEnv() lenEnv {
	return lenEnv{lens: map[string]*lazyLen{}, vals: map[string]*core.Term{}}
}

// with is env with x bound inside, of length e (nil if unknown) and value val
// (nil unless a closed linear term). A binder of the same spelling below
// shadows the one above, value and all.
func (env lenEnv) with(x string, e *linear, val *core.Term) lenEnv {
	out := lenEnv{lens: make(map[string]*lazyLen, len(env.lens)+1), vals: make(map[string]*core.Term, len(env.vals)+1)}
	for k, v := range env.lens {
		out.lens[k] = v
	}
	for k, v := range env.vals {
		if k != x {
			out.vals[k] = v
		}
	}
	out.lens[x] = &lazyLen{e: e}
	if val != nil {
		out.vals[x] = val
	}
	return out
}

// lazyLen is a length, found when it is first asked for.
type lazyLen struct {
	e    *linear
	find func() *linear
}

func (l *lazyLen) get() *linear {
	if l.find != nil {
		f := l.find
		l.find = nil
		l.e = f()
	}
	return l.e
}

// close is t with every name bound inside replaced by its value: β on the
// binders between the value's root and t, which is sound because each value
// replaced is linear, so pure, and was evaluated where it is bound. It fails
// when t names an inside binder with no linear value, or binds a name itself:
// t then denotes no quantity where the length is used.
func (env lenEnv) close(t *core.Term) (*core.Term, bool) {
	switch t.Kind {
	case core.KName:
		if _, inside := env.lens[t.Name]; !inside || plantLenEscapeFault {
			return t, true
		}
		v, ok := env.vals[t.Name]
		return v, ok
	case core.KApp:
		var kids []*core.Term
		for i, k := range t.Kids {
			c, ok := env.close(k)
			if !ok {
				return nil, false
			}
			if c != k && kids == nil {
				kids = append([]*core.Term(nil), t.Kids...)
			}
			if kids != nil {
				kids[i] = c
			}
		}
		if kids == nil {
			return t, true
		}
		return &core.Term{Kind: core.KApp, Kids: kids}, true
	case core.KFn, core.KBound:
		return nil, false
	}
	return t, true
}

// plantLenEscapeFault is a planted fault for TestALengthNamesNoBinderOfItsValue:
// a count read as written, so a binder of the value escapes into its length.
var plantLenEscapeFault = false

// bindLen is env past `(let v (fn (x) …))`: x has v's length, and v itself when
// v is linear over what is in scope outside.
func (r *refiner) bindLen(env lenEnv, x string, v *core.Term, depth int) lenEnv {
	e, ok := r.valueLength(v, env, depth)
	if !ok {
		e = nil
	}
	// Linear as written first: closing replaces names by linear terms, which
	// keeps a term linear, and most values are not.
	var val *core.Term
	if _, isLin := r.lin(v); isLin {
		if c, closed := env.close(v); closed {
			if _, isLin := r.lin(c); isLin {
				val = c
			}
		}
	}
	return env.with(x, e, val)
}

// assumeLengthEq records `len(name) = e` under every spelling of length the
// target declares, because the goal will be written in whichever one the
// program used and `lengthVar` keys on that name.
func (r *refiner) assumeLengthEq(f *facts, name string, e *linear) {
	for prim := range r.tgt.Prims {
		if isOp(prim, "alen") || isOp(prim, "slen") {
			f.assumeEQ(lengthVar(prim, core.Name(name)), e)
		}
	}
}

// lengthContract reads a primitive's LENGTH POSTCONDITION: the conjunct of its
// `ensures` that is `len(result) = n` (a COUNT, argument n) or
// `len(result) = len(c)` (a PASS-THROUGH, argument c), in either orientation.
// It is the inverse of the respelling of `(length N)` and `(length-of N)`
// (theories.md §8.4), which is what makes that respelling checkable: for every
// declaration, reading the new form back gives the old attribute.
func lengthContract(p Prim) (count bool, at int, ok bool) {
	var scan func(t *core.Term) bool
	scan = func(t *core.Term) bool {
		if t == nil || t.Kind != core.KApp || t.Op().Kind != core.KName {
			return false
		}
		if a, b, conj := erasedAnd(t); conj {
			return scan(a) || scan(b)
		}
		if isOp(t.Op().Name, "and") && len(t.Args()) == 2 {
			return scan(t.Args()[0]) || scan(t.Args()[1])
		}
		if !isOp(t.Op().Name, "eq") || len(t.Args()) != 2 {
			return false
		}
		isLenOf := func(x *core.Term, name string) (string, bool) {
			if x.Kind != core.KApp || x.Op().Kind != core.KName || !isLenOp(x.Op().Name) ||
				len(x.Args()) != 1 || x.Args()[0].Kind != core.KName {
				return "", false
			}
			return x.Args()[0].Name, name == "" || x.Args()[0].Name == name
		}
		for _, side := range [][2]*core.Term{{t.Args()[0], t.Args()[1]}, {t.Args()[1], t.Args()[0]}} {
			if _, isResult := isLenOf(side[0], core.ResultName); !isResult {
				continue
			}
			other, arg := side[1], ""
			if other.Kind == core.KName {
				arg, count = other.Name, true
			} else if name, isLen := isLenOf(other, ""); isLen {
				arg, count = name, false
			}
			for i, n := range p.Names {
				if arg != "" && n == arg {
					at = i
					return true
				}
			}
		}
		return false
	}
	ok = scan(p.Ensures)
	return count, at, ok
}

// valueLength is a length abstraction: it computes the length of an array
// expression, or reports that it cannot.
//
// One call to a `(length N)` primitive is not enough on its own. Reduction
// inlines a helper into its caller, so `(let (sieve n) (fn (c) …))` becomes
// `(let (let (make-bool n) (fn (c) (loop … c …))) (fn (c) …))` — the
// allocation is two binders and a loop away from the name that is indexed.
// The abstraction is the same one the interval analysis keeps under `envKey`;
// this is the decision procedure's copy of it, and it stops at `again`, which
// carries no value.
func (r *refiner) valueLength(t *core.Term, env lenEnv, depth int) (*linear, bool) {
	if t == nil || depth > 16 {
		return nil, false
	}
	switch t.Kind {
	case core.KName:
		// A NAME BOUND INSIDE THE VALUE has the length the walk found for it, or
		// none (nil): its own length variable would outlive its scope, and two
		// sibling loops' variables may share a name. A name bound OUTSIDE is in
		// scope where the result is used, and its length is the quantity
		// len(z), whatever that is. Until bufio-2026-10-01 such a name had no
		// length here, and a loop variable threading a buffer got the buffer's
		// only by being spelled like it.
		if e, inside := env.lens[t.Name]; inside {
			l := e.get()
			return l, l != nil
		}
		if r.bound[t.Name] {
			if _, isPrim := r.tgt.Prims[t.Name]; !isPrim {
				return variable(lengthVar("len", t)), true
			}
		}
		return nil, false
	case core.KApp:
	default:
		return nil, false
	}
	// a value under proven facts is the value (core.ProvenFactDef)
	if core.IsProvenFact(t) && !core.IsProvenInvariant(t) {
		return r.valueLength(t.Kids[3], env, depth+1)
	}
	// an obligation's mark, and a claim, is the value it is on: a buffer a definition
	// with a `where` wrote and handed back had no length at the loop's next iteration
	if v, ok := transparent(t); ok && !PlantMarkNoLength {
		return r.valueLength(v, env, depth+1)
	}
	if prod, k, isElim := tupleElim(r.tgt, t); isElim {
		return r.valueLength(k.Body(), r.bindComponents(env, prod, k, depth), depth+1)
	}
	if t.Op().Kind != core.KName {
		return nil, false
	}
	op, args := t.Op().Name, t.Args()
	if op == "again" {
		return nil, false // a jump, not a value
	}
	// A TABLE WRITTEN AS ITS GRAPH, `(array e₀ … eₙ₋₁)`, is a function on
	// [0, n) (tables.md §1), so its length is the number of its elements. It
	// reached a binding's length only through a `let` until a table literal
	// left a loop in a sum's slot (sumrep-2026-10-06).
	if op == "array" {
		if _, lang := r.tgt.Prims[op]; lang {
			return constant(int64(len(args))), true
		}
	}
	p, known := r.tgt.Prims[op]
	if !known {
		return nil, false
	}
	count, at, declared := lengthContract(p)
	switch {
	// len(result) = n: argument n is a COUNT. `make([]bool, n)` is n long.
	//
	// The count is read where the value is used, so a binder of the value in it
	// is replaced by its value, or the length is unknown (lenEnv).
	case declared && count && at < len(args):
		c, closed := env.close(args[at])
		if !closed {
			return nil, false
		}
		return r.lin(c)
	// len(result) = len(c): the result is AS LONG AS argument c. `c[i] = true`
	// returns something as long as c, which is what makes an in-place store
	// usable as a loop variable.
	case declared && !count && at < len(args):
		return r.valueLength(args[at], env, depth+1)
	// WRITTEN IN PLACE IS THE ARGUMENT'S OWN STORAGE (ADR 0070's theorem): a kept
	// definition that answers its lent buffer alone (ADR 0113)
	case len(p.InPlace) == 1 && len(p.Results) == 0 && p.InPlace[0].Arg < len(args) && !PlantInPlaceNoLength:
		return r.valueLength(args[p.InPlace[0].Arg], env, depth+1)
	// A RULE (table n λ) IS THE FUNCTION λ ON [0, n) (tables.md §2), so its
	// length is its count, read where the value is used as a count is. A rule
	// that fuses never needs it; one allocated, alloc(rule) (ADR 0115), is as
	// long as the rule by alloc's pass-through, and had no length at all.
	case p.Kind == "table" && len(args) == 2 && !PlantRuleNoLength:
		c, closed := env.close(args[0])
		if !closed {
			return nil, false
		}
		return r.lin(c)
	case p.Kind == "let" && len(args) == 2 && args[1].Kind == core.KFn && len(args[1].Params) == 1:
		inner := r.bindLen(env, args[1].Params[0], args[0], depth+1)
		return r.valueLength(args[1].Body(), inner, depth+1)
	case p.Kind == "cond" && len(args) == 3:
		// Both arms, and they must agree. An arm that YIELDS NOTHING, every tail
		// an `again`, is the empty join and the other arm decides — which is exactly
		// the shape of a loop that returns the array it filled. An arm whose length
		// is UNKNOWN is the top, and so is the join: read as the empty one, a host's
		// table in one arm had the other arm's length, and a read past its end
		// compiled (TestAnArmOfUnknownLengthDecidesNothing).
		a, aok := r.valueLength(args[1], env, depth+1)
		b, bok := r.valueLength(args[2], env, depth+1)
		switch {
		case aok && bok:
			if a.String() == b.String() {
				return a, true
			}
			return nil, false
		case aok && r.yieldsNothing(args[2]):
			return a, true
		case bok && r.yieldsNothing(args[1]):
			return b, true
		}
		return nil, false
	case p.Kind == "iterate" || p.Kind == "loop" || p.Kind == "loop2":
		// A threaded array is a LOOP VARIABLE, and its length is a loop
		// invariant that has to be established rather than assumed: bind each
		// variable to the length of its initial value, then check that every
		// `again` passes something of that same length. Assume-and-verify, the
		// standard shape — and if the check fails the binding is dropped and
		// the loop simply proves nothing.
		//
		// Without it the threaded sieve — the version that carries the array
		// through `again` instead of mutating a let-bound one — cannot show
		// that the array it indexes is as long as the bound it indexes under.
		if len(args) == 0 || args[0].Kind != core.KFn {
			return nil, false
		}
		lam, inits := args[0], args[1:]
		_, inner := r.threadLengths(lam, inits, env, depth+1, nil)
		return r.valueLength(lam.Body(), inner, depth+1)
	}
	return nil, false
}

// PlantUnknownArmEmpty reads an arm of unknown length as one that yields nothing
// (TestAnArmOfUnknownLengthDecidesNothing).
var PlantUnknownArmEmpty bool

// PlantTupleNoLength gives the components a nested loop answers no length
// (TestANestedLoopKeepsItsBuffersLength).
var PlantTupleNoLength bool

// yieldsNothing says t has no value: each of its tails is an `again`, a call into ∅, or a
// loop none of whose own tails leaves it.
func (r *refiner) yieldsNothing(t *core.Term) bool {
	if PlantUnknownArmEmpty {
		return true
	}
	// THE ZERO OF AN UNSELECTED SLOT (ADR 0042) is a variant's payload in an arm that chose
	// another tag, read by no program, so it decides nothing of the payload's length
	if t != nil && t.Kind == core.KName && t.Name == core.AnyName {
		return true
	}
	if t == nil || t.Kind != core.KApp {
		return false
	}
	if v, lam, isLet := asLet(r.tgt, t); isLet {
		return r.yieldsNothing(v) && v.Kind == core.KApp || r.yieldsNothing(lam.Body())
	}
	if _, _, k, isCall := multiPrimCall(r.tgt, t); isCall && k.Kind == core.KFn {
		return r.yieldsNothing(k.Body())
	}
	if _, k, isElim := tupleElim(r.tgt, t); isElim {
		return r.yieldsNothing(k.Body())
	}
	if t.Op().Kind != core.KName {
		return false
	}
	switch name := t.Op().Name; {
	case name == "again":
		return true
	case r.tgt.IsBottom(name):
		return true // into ∅, which holds no value (ADR 0090)
	case loopKinds[name]:
		// a loop no tail of which leaves it has no value either
		return len(t.Args()) > 0 && t.Args()[0].Kind == core.KFn && r.yieldsNothing(t.Args()[0].Body())
	case name == core.RequireName || name == core.RequireWhereName || name == core.AscribeName:
		return len(t.Kids) > 1 && r.yieldsNothing(t.Kids[len(t.Kids)-1])
	default:
		p, known := r.tgt.Prims[name]
		return known && p.Kind == "cond" && len(t.Args()) == 3 &&
			r.yieldsNothing(t.Args()[1]) && r.yieldsNothing(t.Args()[2])
	}
}

// bindComponents is env under `(prod (fn (y₁ … yₘ) …))`, each yⱼ as long as the j-th
// projection of the producer (projections, prodresult.go): a nested loop whose exits are
// tuples answers its buffer beside what it computes, and by the law of threadLengths read
// on that projection the buffer is as long as it was given. Without it a row of a table
// written by an inner loop had no length at the outer loop's next iteration, and Pascal's
// triangle in place was refused.
func (r *refiner) bindComponents(env lenEnv, prod, k *core.Term, depth int) lenEnv {
	out := env
	for j, y := range k.Params {
		out = out.with(y, nil, nil)
		if !PlantTupleNoLength {
			out.lens[y].find = func() *linear {
				pj, ok := projectTail(r.tgt, prod, j, len(k.Params))
				if !ok {
					return nil
				}
				l, _ := r.valueLength(pj, env, depth+1)
				return l
			}
		}
	}
	return out
}

// threadLengths gives each variable of a loop the length it has at EVERY
// iteration, where one can be established.
//
// THE LAW. `set` preserves length, len (set c i x) = len c (its declared
// postcondition), and so does passing a table on unchanged. So for a loop
// variable v with initial value z,
//
//	every back edge passes at v's position a term of length len v
//	  ⟹  len v = len z at every iteration,
//
// by induction on the iterations: v = z on entry, and each step keeps it.
//
// THE SET KEPT is the greatest one that is inductive. Every variable whose
// initial value has a length starts with the equation len v = len z; a
// position some back edge does not preserve is dropped, with the others
// re-checked under what remains, until nothing changes (Houdini; Flanagan &
// Leino, FME 2001). Each equation kept is preserved by every back edge
// ASSUMING only the kept ones, which is the induction step.
//
// It was all or nothing, and a loop counter breaks no buffer's equation, so
// that only bit once an initial value that is a plain NAME had a length: an
// integer variable starting at a name is then tried, and dropped.
//
// TWO LENGTHS ARE COMPARED UNDER THE FACTS AT THE LOOP'S ENTRY, when the caller
// has them (at). A merge sort swaps two buffers on its back edge, so the edge
// passes a table of length len b where len a is wanted; they are equal because
// both are the n of their `build`, which the entry facts say and their
// spellings do not. Every name in a length is bound outside the loop and
// immutable, so what the entry facts prove of it holds at every iteration.
//
// lens[i] is variable i's length or nil; inner is env with every variable bound,
// to its length or to nil.
func (r *refiner) threadLengths(lam *core.Term, inits []*core.Term, env lenEnv, depth int, at *facts) ([]*linear, lenEnv) {
	lens := make([]*linear, len(lam.Params))
	for i := range lam.Params {
		if i < len(inits) {
			if e, ok := r.valueLength(inits[i], env, depth+1); ok {
				lens[i] = e
			}
		}
	}
	for {
		inner := env
		for i, n := range lam.Params {
			inner = inner.with(n, lens[i], nil)
		}
		bad := r.againDisagrees(lam.Body(), lens, inner, depth+1, at)
		if bad < 0 {
			return lens, inner
		}
		lens[bad] = nil
	}
}

// againDisagrees finds a back edge of THIS loop that passes, at a position whose
// length was established from the initial value, something not of that length,
// and returns the position; -1 when every back edge agrees at every such
// position. A nested loop owns its own `again` and is skipped — the same rule
// `nonDecreasing` needs, and for the same reason.
func (r *refiner) againDisagrees(t *core.Term, lens []*linear, env lenEnv, depth int, at *facts) int {
	same := func(got, want *linear) bool {
		if got.String() == want.String() {
			return true
		}
		return at != nil && at.entails(got.addScaled(want, -1)) && at.entails(want.addScaled(got, -1))
	}
	bad := -1
	if t == nil || depth > 16 {
		// Too deep to check: nothing is established, so every position goes.
		for i, want := range lens {
			if want != nil {
				return i
			}
		}
		return -1
	}
	ok := true
	// THE WALK CARRIES THE LENGTHS OF THE NAMES BOUND ON ITS WAY DOWN. A back
	// edge often passes a name bound in the body, `(let (set w i x) (fn (w2)
	// (again w2 …)))`, and w2 has the length of what it is bound to. A binder
	// with no known length is bound to nil, so it cannot be read as the free
	// name it may share a spelling with.
	var walk func(*core.Term, lenEnv)
	walk = func(t *core.Term, env lenEnv) {
		if t == nil || !ok {
			return
		}
		if v, lam, isLet := asLet(r.tgt, t); isLet {
			walk(v, env)
			walk(lam.Body(), r.bindLen(env, lam.Params[0], v, depth+1))
			return
		}
		if t.Kind == core.KApp && t.Op().Kind == core.KName {
			op := t.Op().Name
			if op == "again" {
				for i, want := range lens {
					if want == nil || i >= len(t.Args()) {
						continue
					}
					got, have := r.valueLength(t.Args()[i], env, depth+1)
					if !have || !same(got, want) {
						ok, bad = false, i
						return
					}
				}
				return
			}
			if p, known := r.tgt.Prims[op]; known && (p.Kind == "iterate" || p.Kind == "loop" || p.Kind == "loop2") {
				return // a nested loop owns its own back edges
			}
		}
		// A HOST CALL WITH SEVERAL RESULTS BINDS EACH COMPONENT WITH THE LENGTH ITS
		// `ensures` STATES, len(result#j) == len(p): a write-borrow hands its buffer
		// back, of the length it was given (os.File.Read, ownbuf-2026-10-21). Read
		// as unknown, the buffer a read refills lost its length at every loop
		// that reads.
		if pr, args, k, isCall := multiPrimCall(r.tgt, t); isCall && k.Kind == core.KFn {
			walk(t.Op(), env)
			inner := env
			for j, y := range k.Params {
				var l *linear
				if a := componentLengthArg(pr, args, j); a != nil {
					if got, have := r.valueLength(a, env, depth+1); have {
						l = got
					}
				}
				inner = inner.with(y, l, nil)
			}
			walk(k.Body(), inner)
			return
		}
		if prod, k, isElim := tupleElim(r.tgt, t); isElim {
			walk(prod, env)
			walk(k.Body(), r.bindComponents(env, prod, k, depth))
			return
		}
		switch t.Kind {
		case core.KFn:
			inner := env
			for _, y := range t.Params {
				inner = inner.with(y, nil, nil)
			}
			walk(t.Body(), inner)
		case core.KApp:
			for _, k := range t.Kids {
				walk(k, env)
			}
		}
	}
	walk(t, env)
	return bad
}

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

// isScope reports a local-state scope, a buffer's or a map buffer's: `build`.
func (r *refiner) isScope(name string) bool {
	p, known := r.tgt.Prims[name]
	return known && (p.Kind == "table-build" || p.Kind == "map-build")
}

// componentLengthArg is the argument whose length component j of a call has,
// when the declaration's `ensures` states len(result#j) == len(p) for a
// parameter p, as one conjunct; or nil.
func componentLengthArg(p Prim, args []*core.Term, j int) *core.Term {
	var find func(t *core.Term) *core.Term
	find = func(t *core.Term) *core.Term {
		if a, b, ok := erasedAnd(t); ok {
			if x := find(a); x != nil {
				return x
			}
			return find(b)
		}
		if t == nil || t.Kind != core.KApp || t.Op().Kind != core.KName || !isOp(t.Op().Name, "eq") || len(t.Args()) != 2 {
			return nil
		}
		lenOf := func(x *core.Term) string {
			if x.Kind == core.KApp && x.Op().Kind == core.KName && isLenOp(x.Op().Name) &&
				len(x.Args()) == 1 && x.Args()[0].Kind == core.KName {
				return x.Args()[0].Name
			}
			return ""
		}
		l, rr := lenOf(t.Args()[0]), lenOf(t.Args()[1])
		if rr == core.ResultComponent(j) {
			l, rr = rr, l
		}
		if l != core.ResultComponent(j) || rr == "" {
			return nil
		}
		for i, n := range p.Names {
			if n == rr && i < len(args) {
				return args[i]
			}
		}
		return nil
	}
	// WRITTEN IN PLACE IS THE ARGUMENT'S OWN STORAGE, so as long (ADR 0070's theorem,
	// hostCallFacts'), whatever the `ensure` says: a buffer a loop refills by ReadFile
	// had its length at the call and at no iteration after it
	for _, ip := range p.InPlace {
		if ip.Result == j && ip.Arg < len(args) && !PlantInPlaceNoLength {
			return args[ip.Arg]
		}
	}
	return find(p.Ensures)
}

// isTable reports whether a name in operator position is a table rather than an
// unknown primitive. In a residual it can only be a table (tables.md §3.2), so
// the test is that it is not a declared primitive and not a definition.
func (r *refiner) isTable(name string) bool {
	if _, isPrim := r.tgt.Prims[name]; isPrim {
		return false
	}
	return r.bound[name]
}

// undeclaredNote is what an indexing's refusal adds when the table is a
// parameter no header gives a set. A table is a function on [0, len) (data.md),
// so a table's read and a function's call are one form, and only a set tells
// them apart: the reading as a table was the rule's, not the program's. A
// definition refined on its own is an entry point or a library's definition, a
// function there an argument no host can pass (closures-direction.md); one
// inlined where it is applied takes a function, so the refusal says which.
func (r *refiner) undeclaredNote(tab *core.Term) string {
	if tab.Kind != core.KName || !r.undeclared[tab.Name] {
		return ""
	}
	n := core.ShowName(tab.Name)
	return "\n  " + n + " is a parameter with no set, and applied to one argument it is read as a table\n" +
		"  (tables.md §3.2): a table is a function on [0, len), and only a set tells the two apart.\n" +
		"  If " + n + " is a table, declare it, " + n + " ∈ Array(…). If it is a function, this definition\n" +
		"  is compiled on its own and cannot take one: no function of the program's crosses an entry\n" +
		"  point (closures-direction.md). A definition that is not exported takes one, where it is\n" +
		"  applied and inlined."
}

// indexObligation demands `0 <= i` and `i < len(a)` at an indexing.
//
// The length term is built with the LANGUAGE's `len`, and then recorded under
// every spelling the target declares as well — because a program may state its
// precondition with either, and `lengthVar` keys on the name it finds.
func (r *refiner) indexObligation(tab, idx *core.Term, f *facts) error {
	f = instantiatedAt(f, idx)
	// A TABLE THAT IS A TERM, a loop that fills it read where it stands, has the length a name bound to it would
	named := tab
	if tab.Kind == core.KApp && !PlantTermsTableUnmeasured {
		if n, ok := r.valueLength(tab, newLenEnv(), 0); ok {
			r.splitFresh++
			named = core.Name(fmt.Sprintf("#tm%d", r.splitFresh))
			f = f.clone()
			r.assumeLengthEq(f, named.Name, n)
		}
	}
	lo := &core.Term{Kind: core.KApp, Kids: []*core.Term{
		core.Name("<="), &core.Term{Kind: core.KInt}, idx}}
	hi := &core.Term{Kind: core.KApp, Kids: []*core.Term{
		core.Name("<"), idx,
		&core.Term{Kind: core.KApp, Kids: []*core.Term{core.Name("len"), named}}}}
	// what the refusal says names the table as the program wrote it
	said := []*core.Term{lo, {Kind: core.KApp, Kids: []*core.Term{core.Name("<"), idx,
		{Kind: core.KApp, Kids: []*core.Term{core.Name("len"), tab}}}}}
	for i, want := range []*core.Term{lo, hi} {
		goals, ok := f.oblig(want)
		if !ok {
			budget := splitBudget
			if r.provedBySplit(want, f, &budget) {
				continue
			}
			// NOT PROVEN, SO REFUSED (refinements.md §3a, tables.md §6). This was
			// "index bound propagated, not proven", a note beside an emitted
			// program: out of range, JavaScript returns `undefined` and x86 reads
			// past the table. A speculative walk only reports that it did not
			// prove, as the fragment's own branch below does.
			if r.probe || len(f.formulas) > 0 && r.formulaHolds(want, f) {
				continue
			}
			return indexRefusal(want, "%s, and %s is not proven\n"+
				"  known: %s\n"+
				"  The index is outside the linear fragment, and neither a proof by cases nor a\n"+
				"  content fact about a table bounds it. A table is a function with a finite\n"+
				"  domain, so 0 <= i < len is the condition for the application to be DEFINED,\n"+
				"  and an application not known to be defined is refused (docs/spec/tables.md §6,\n"+
				"  refinements.md §3a). A guard that tests the index against len(%s) is a proof.%s",
				r.indexWhat(tab, idx), core.ShowTerm(said[i]), f.known(), core.ShowTerm(tab), r.undeclaredNote(tab))
		}
		// A READ IN THE GOAL is a linear atom (refinements.md §5e), and its
		// table's content facts reach the goal only by naming it: the split.
		if !allEntailed(f, goals) && r.firstAlien(want, f) != nil {
			budget := splitBudget
			if r.provedBySplit(want, f, &budget) {
				continue
			}
		}
		// THE LOGIC, where formulas are in scope (ADR 0145): an index the
		// linear facts do not bound, binary search's midpoint, bounded by the
		// invariant's m = lo + (hi − lo)/2 read exactly
		viaLogic := !allEntailed(f, goals) && len(f.formulas) > 0 && r.formulaHolds(want, f)
		for _, g := range goals {
			if f.entails(g) || r.probe || viaLogic {
				continue
			}
			return indexRefusal(want, "%s, and %s does not follow\n"+
				"  known: %s\n"+
				"  A table is a function with a finite domain, so 0 <= i < len is the\n"+
				"  condition for the application to be DEFINED — not a check bolted on\n"+
				"  (docs/spec/tables.md §6).%s", r.indexWhat(tab, idx), core.ShowTerm(said[i]), f.known(), r.undeclaredNote(tab))
		}
	}
	return nil
}

// instantiatedAt is f with lang's facts instantiated on t's terms where their
// guards hold in f. The root instantiates once, with the root's facts, so a
// guarded fact whose guard holds only inside a branch or a loop was never
// instantiated there: (hi − lo) / 2 under `lo < hi`, ns / 2 under an invariant
// 0 <= ns (the book's finding 67, argv's quote). σ(G → C) is valid
// everywhere, so assuming C where G is entailed is sound; the clone keeps the
// instances in the scope that entails their guards. PlantNoLocalInstances
// keeps only the root's.
//
// Only a GUARDED fact can be missing: the root's walk visits every subterm,
// under every λ, and instantiates each unguarded one there. So the facts are
// cloned only when a guarded fact's trigger occurs in t with its guards
// entailed in f, which a goal with no `/`, `%` or `&` never has.
func instantiatedAt(f *facts, t *core.Term) *facts {
	if PlantNoLocalInstances || t == nil || t.Kind != core.KApp {
		return f
	}
	var g *facts
	var walk func(x *core.Term)
	walk = func(x *core.Term) {
		if x == nil || x.Kind != core.KApp {
			return
		}
		for _, fact := range guardedFacts() {
			sigma := map[string]*core.Term{}
			if !matchFact(fact.Trigger, x, fact.Params, sigma) || !instanceHolds(f, fact, sigma) {
				continue
			}
			goals, ok := f.oblig(core.Rename2(fact.Concl, sigma))
			if !ok {
				continue
			}
			if g == nil {
				g = f.clone()
			}
			for _, e := range goals {
				g.assumeLE(e, fmt.Sprintf("assumed %s <= 0 (fact %s, here)", e, fact.Name))
			}
		}
		for _, k := range x.Kids {
			walk(k)
		}
	}
	walk(t)
	if g == nil {
		return f
	}
	return g
}

// guardedFacts are lang's facts with a guard.
func guardedFacts() []*Fact {
	var out []*Fact
	for _, fact := range langFacts {
		if len(fact.Guards) > 0 {
			out = append(out, fact)
		}
	}
	return out
}

// PlantNoLocalInstances instantiates lang's facts at the root alone:
// TestTheMidpointNeedsTheQuotientsSign must catch it.
var PlantNoLocalInstances bool

// indexWhat names the application whose domain is owed: a read t[i], or a
// store into it, f[i ↦ x], whose domain is the same.
func (r *refiner) indexWhat(tab, idx *core.Term) string {
	if tab.Kind == core.KName && r.lentAs[tab.Name] != nil {
		tab = r.lentAs[tab.Name]
	}
	if r.storing {
		return core.ShowIndex(tab, idx) + " := … is a store, defined only on its table's domain"
	}
	return core.ShowIndex(tab, idx) + " is an indexing"
}

// indexRefusal is an index's domain condition that does not follow, typed so
// that a kept definition's lifting reads the condition (Theorem 4, ADR 0113).
func indexRefusal(cond *core.Term, format string, args ...any) error {
	return &RequireError{msg: fmt.Sprintf(format, args...), Fails: []RequireFailure{{Cond: cond}}}
}

// markBound records the parameter names of any abstraction sitting directly
// under an application, which is where `loop`, `let` and the fold forms put
// their binders.
func (r *refiner) markBound(t *core.Term) {
	for _, k := range t.Kids {
		if k.Kind == core.KFn {
			r.forget(k.Params...)
			for _, n := range k.Params {
				r.markName(n)
			}
		}
	}
}

// isMapTerm reports a term whose value is a map: a name bound to one, or an
// insert, under its capacity's mark or not.
func (r *refiner) isMapTerm(t *core.Term) bool {
	for t != nil && core.IsRequireWhere(t) {
		t = t.Kids[3]
	}
	switch {
	case t == nil:
		return false
	case t.Kind == core.KName:
		return r.mapBinders[t.Name]
	case t.Kind == core.KApp && t.Op().Kind == core.KName:
		p, ok := r.tgt.Prims[t.Op().Name]
		return ok && p.Kind == "map-insert"
	}
	return false
}

// PlantSplitInsideLen splits on a term inside a length's subject, as before:
// TestAMapsCapacityIsAClaimOnLen must see a proof fail.
var PlantSplitInsideLen bool

// PlantNoMapTemplate drops Houdini's |dom t| ≤ v template: a loop's inserts are
// then bounded by nothing, and TestAMapsCapacityIsAClaimOnLen must see it.
var PlantNoMapTemplate bool

// markMap records n as bound to a map (mapBinders).
func (r *refiner) markMap(n string) {
	if r.mapBinders == nil {
		r.mapBinders = map[string]bool{}
	}
	r.mapBinders[n] = true
}

func (r *refiner) markName(n string) {
	if r.bound == nil {
		r.bound = map[string]bool{}
	}
	r.bound[n] = true
}

// closedComparison evaluates a comparison between two numeric LITERALS, and
// reports whether the term is one (refinements.md §3a, route 3). Comparing two
// literals is exact on every host and folds no arithmetic, so ADR 0009 has
// nothing to say about it; an integer against a float is compared as float64,
// which is exact for every integer literal a program can write below 2^53 and is
// what every host does with the two.
func closedComparison(t *core.Term) (value, closed bool) {
	if t == nil || t.Kind != core.KApp || t.Op().Kind != core.KName || len(t.Args()) != 2 {
		return false, false
	}
	a, b := t.Args()[0], t.Args()[1]
	num := func(x *core.Term) (float64, int64, bool, bool) {
		switch x.Kind {
		case core.KInt:
			return float64(x.Int), x.Int, true, true
		case core.KDec:
			return x.Dec.Double(), 0, false, true
		}
		return 0, 0, false, false
	}
	fa, ia, intA, okA := num(a)
	fb, ib, intB, okB := num(b)
	if !okA || !okB {
		return false, false
	}
	cmp := 0
	if intA && intB {
		switch {
		case ia < ib:
			cmp = -1
		case ia > ib:
			cmp = 1
		}
	} else {
		if fa != fa || fb != fb { // NaN compares false with everything, equal included
			return isOp(t.Op().Name, "ne"), isComparison(t.Op().Name)
		}
		switch {
		case fa < fb:
			cmp = -1
		case fa > fb:
			cmp = 1
		}
	}
	name := t.Op().Name
	switch {
	case isOp(name, "eq"):
		return cmp == 0, true
	case isOp(name, "ne"):
		return cmp != 0, true
	case isOp(name, "lt"):
		return cmp < 0, true
	case isOp(name, "le"):
		return cmp <= 0, true
	case isOp(name, "gt"):
		return cmp > 0, true
	case isOp(name, "ge"):
		return cmp >= 0, true
	}
	return false, false
}

func isComparison(name string) bool {
	for _, k := range []string{"eq", "ne", "lt", "le", "gt", "ge"} {
		if isOp(name, k) {
			return true
		}
	}
	return false
}

// PlantNeGoalUnmatched leaves a goal ≠ to its two strict sides, as before
// strings-2026-11-16: lang.div's sdiv is then refused, its ne(b, −1) unmatched
// by its guard's.
var PlantNeGoalUnmatched bool

// seedInsertSizes instantiates an insert's law on every insert present in t:
// dom(m[k ↦ v]) = dom(m) ∪ {k}, so len(m) <= len(X) <= len(m) + 1 for
// X = insert(m, k, v) (maps.md §6, hamza's B′). It holds of every insert's
// value, the insert being impure for sequencing and not for its value, so it is
// an unguarded instance on a present term, a local extension's instance as a
// fact's is; it is not a fact of lang's because insert inside len is not flat
// (F-B, condition 2). The state translation passes an insert straight to a back
// edge, which is no β-redex, so the postcondition at a binder never reaches it.
func seedInsertSizes(tg *Target, f *facts, t *core.Term) {
	var walk func(*core.Term)
	walk = func(x *core.Term) {
		if x == nil {
			return
		}
		if x.Kind == core.KFn {
			walk(x.Body())
			return
		}
		if x.Kind == core.KApp && len(x.Kids) == 4 && x.Kids[0].Kind == core.KName {
			if p, ok := tg.Prims[x.Kids[0].Name]; ok && p.Kind == "map-insert" {
				lm := core.App(core.Name("len"), x.Kids[1])
				lx := core.App(core.Name("len"), x)
				laws := []*core.Term{core.App(core.Name("<="), lm, lx)}
				if !PlantInsertUnbounded {
					laws = append(laws, core.App(core.Name("<="), lx, core.App(core.Name("+"), lm, core.Int(1))))
				}
				for _, law := range laws {
					if goals, ok := f.oblig(law); ok {
						for _, g := range goals {
							f.assumeLE(g, "assumed "+g.String()+" <= 0 (an insert adds at most one key)")
						}
					}
				}
			}
		}
		for _, k := range x.Kids {
			walk(k)
		}
	}
	walk(t)
}

// seedResultSets assumes, of every application of a pure host operation in t
// whose result is an integer range, that it lies in that range: lo <= f(x) <=
// hi. The declaration is written by hand and checked against the host (ADR
// 0022), and the IR's intervals read the same set at every call (ir/interval.go,
// `a.declared`), so the two routes decide on one premise: a `where` mark, which
// only this layer decides, could not use what a range mark's route assumed.
// A shift by `clz(y)`'s count was refused so (windows32's division, ADR 0122).
// An impure operation's value is let-bound, never an atom, and gets nothing.
func seedResultSets(tg *Target, f *facts, t *core.Term) {
	if PlantHostResultUnassumed {
		return
	}
	seen := map[string]bool{}
	var walk func(*core.Term)
	walk = func(x *core.Term) {
		if x == nil {
			return
		}
		if x.Kind == core.KFn {
			walk(x.Body())
			return
		}
		if x.Kind == core.KApp && x.Kids[0].Kind == core.KName {
			if p, ok := tg.Prims[x.Kids[0].Name]; ok && p.Pure && p.Kind == "expr" && len(p.Results) == 0 {
				if lo, hi, ok := core.IntRange(p.Result); ok && !seen[x.String()] {
					seen[x.String()] = true
					for _, law := range []*core.Term{core.App(core.Name("<="), core.Int(lo), x), core.App(core.Name("<="), x, core.Int(hi))} {
						if goals, ok := f.oblig(law); ok {
							for _, g := range goals {
								f.assumeLE(g, "assumed "+g.String()+" <= 0 (its declared result set)")
							}
						}
					}
				}
			}
		}
		for _, k := range x.Kids {
			walk(k)
		}
	}
	walk(t)
}

// PlantHostResultUnassumed seeds no host result's set: TestAHostResultBoundsAWhere
// must see the shift by a count of leading zeros refused again.
var PlantHostResultUnassumed bool

// conjuncts are a formula's conjuncts, `a && b` being D's (if a b false).
func conjuncts(t *core.Term) []*core.Term {
	if a, b, ok := conjunction(t); ok {
		return append(conjuncts(a), conjuncts(b)...)
	}
	return []*core.Term{t}
}

// namesOf is each name as a term.
func namesOf(ns []string) []*core.Term {
	out := make([]*core.Term, len(ns))
	for i, n := range ns {
		out[i] = core.Name(n)
	}
	return out
}

// PlantInvariantUnchecked reads a stated invariant as kept whatever Houdini
// found: TestALoopsInvariantIsHoaresRule must see a false one accepted.
var PlantInvariantUnchecked bool

// PlantRuleNoLength forgets that a rule (table n λ) is n long, so an
// allocated rule indexed below its count is refused again.
var PlantRuleNoLength bool

// PlantWhereProjectionUnread reads a host `where`'s `p.l` as a name, as
// before: RegisterClassA's nulfree(wc.lpszClassName) is then undecided.
var PlantWhereProjectionUnread bool

// fInv is a loop's formula invariant: the λ over its variables, their positions
// among the loop's, the loop's depth, and whether every `again` kept it.
type fInv struct {
	inv    *core.Term
	at     []int
	depth  int
	kept   bool
	proven bool // an instance's, proven at its definition: owed at no `again`
}

// PlantFormulaInvUnchecked owes a formula invariant nothing at its back
// edges: an invariant the body breaks is then believed, and a claim resting on
// it accepted (TestATablesPropertyIsDecided's broken maximum).
var PlantFormulaInvUnchecked bool

// PlantGuardsUnkept keeps no guard's term for the logic: binary search's step
// then lacks a[mid] < t's index, and its invariant is refused.
var PlantGuardsUnkept bool

// PlantInvariantLinearWithFormulas decides a quantifier-free invariant by
// Houdini's linear facts even where formulas are in scope, as first built:
// windowtext's cstrlen then cannot keep i ≤ r (TestATablesPropertyIsDecided).
var PlantInvariantLinearWithFormulas bool

// hostCallFacts are the facts in a host call's continuation k: its `ensures`
// over the arguments and each component (core.ResultComponent) where its
// `where` is proven (Lemma 1), a write-borrow's buffer its argument's length
// (ADR 0070), and each component's range.
func (r *refiner) hostCallFacts(pr Prim, args []*core.Term, k *core.Term, f *facts) *facts {
	g := f
	// AND ITS `ensures`, over the arguments and each component by its
	// position (core.ResultComponent), under Lemma 1: assumed only where
	// the call's precondition is proven at the call. io.Reader's law
	// n ≤ len p is File.Read's (ownbuf-2026-10-21, defect 2).
	if q := r.componentEnsures(pr, args, k.Params, f); q != nil {
		g = f.clone()
		assume(g, q)
	}
	// A WRITE-BORROW HANDS BACK ITS ARGUMENT'S OWN STORAGE (ADR 0070):
	// B ⊸ B ⊗ R's B is the identity on the argument, so its length is
	// the argument's, a theorem of the arrow and no declaration's
	// `ensure`, true whatever the precondition. Without it a buffer read
	// after os.ReadAt, or after a kept definition that lends it
	// (ADR 0113), had no length (roundtrip's buf[0], pe's bytes.get).
	for _, ip := range pr.InPlace {
		if !PlantInPlaceNoLength && ip.Result < len(k.Params) && ip.Arg < len(args) {
			if g == f {
				g = f.clone()
			}
			assume(g, core.App(core.Name("="), core.App(core.Name("len"), core.Name(k.Params[ip.Result])),
				core.App(core.Name("len"), args[ip.Arg])))
		}
	}
	for i, n := range k.Params {
		if i >= len(pr.Results) {
			break
		}
		lo, hi, haveLo, haveHi := core.RangeBounds(pr.Results[i])
		if g == f && (haveLo || haveHi) {
			g = f.clone()
		}
		if haveLo {
			g.assumeLE(constant(lo).addScaled(variable(n), -1), fmt.Sprintf("%d <= %s", lo, n))
		}
		if haveHi {
			g.assumeLE(variable(n).addScaled(constant(hi), -1), fmt.Sprintf("%s <= %d", n, hi))
		}
	}
	return g
}

// producerTail is the strongest postcondition of a producer that runs straight
// to its tail tuple, and the tuple's components:
//
//	sp(let ȳ = v in P, Γ) = sp(P, Γ ∧ ȳ ≐ v),
//
// through a `let`, a host call's continuation (its `ensure`, hostCallFacts), a
// region's `build` and a mark, to (fn (#k) (#k e₀ … eₘ₋₁)). A producer that
// branches is a join, a disjunction of its tails' postconditions, and is not
// read (ok false), as before. In the continuation the spine's binders, returned,
// stand for themselves, the existential closure ∃ȳ. sp(P, Γ) ∧ x̄ = ē with ȳ
// FRESH there, which the scope chain does not give: the continuation is the
// block's sibling, so it is named apart from them where they are read
// (core.ApartFrom). Left to the chain, a block's t and the continuation's own t
// were one variable, and what contradicts itself proves anything.
func (r *refiner) producerTail(t *core.Term, f *facts) (*facts, []*core.Term, []string, bool) {
	g := f
	var spine []string
	for n := 0; n < 64 && t != nil; n++ {
		if arity, ok := tupleArity(t); ok {
			return g, t.OpenWith([]*core.Term{core.Name("#k")}).Kids[1 : 1+arity], spine, true
		}
		if core.IsRequireWhere(t) {
			t = t.Kids[3]
			continue
		}
		if r.storeChain(t) {
			return g, []*core.Term{t}, spine, true
		}
		if pr, args, k, ok := multiPrimCall(r.tgt, t); ok {
			g = r.hostCallFacts(pr, args, k, g)
			spine = append(spine, k.Params...)
			t = k.Body()
			continue
		}
		if v, lam, ok := asLet(r.tgt, t); ok && len(lam.Params) == 1 {
			g = r.letInner(v, lam.Params[0], g)
			spine = append(spine, lam.Params[0])
			t = lam.Body()
			continue
		}
		if t.Kind == core.KApp && len(t.Kids) == 3 && t.Kids[0].Kind == core.KName && t.Kids[0].Name == "build" &&
			t.Kids[2].Kind == core.KFn && len(t.Kids[2].Params) == 1 {
			// the region's length is its count, `build`'s own `ensure`
			g = g.clone()
			assume(g, core.App(core.Name("="), core.App(core.Name("len"), core.Name(t.Kids[2].Params[0])), t.Kids[1]))
			spine = append(spine, t.Kids[2].Params[0])
			t = t.Kids[2].Body()
			continue
		}
		return nil, nil, nil, false
	}
	return nil, nil, nil, false
}

// PlantTermsTableUnmeasured reads the length of a table that is a term as an atom nothing is known of: a store after a loop that fills
// the buffer is refused (TestAStoreAfterALoopThatFills).
var PlantTermsTableUnmeasured bool

// PlantBlocksStoreUnread reads nothing of a block that ends in a store: TinyRetroPad's load is refused, its table not known to hold
// the NUL it stores (TestABlocksStoreIsItsName).
var PlantBlocksStoreUnread bool

// straightStore is the strongest postcondition of a region that runs straight to a store, the store and the region's names.
func (r *refiner) straightStore(v *core.Term, f *facts) (*facts, *core.Term, []string, bool) {
	// what it ends in, before its facts are taken
	end, region := v, false
	for n := 0; end != nil && n < 64; n++ {
		if end.Kind == core.KFn {
			end = end.Body()
		} else if isApp(end, "build", 2) {
			end, region = end.Kids[2], true
		} else if core.IsRequireWhere(end) {
			end = end.Kids[3]
		} else if _, _, k, ok := multiPrimCall(r.tgt, end); ok {
			end = k
		} else if _, lam, ok := asLet(r.tgt, end); ok {
			end = lam
		} else {
			break
		}
	}
	if end == nil || !region || !r.storeChain(end) {
		return nil, nil, nil, false
	}
	g, t, spine, ok := r.producerTail(v, f)
	if !ok || len(t) != 1 {
		return nil, nil, nil, false
	}
	return g, t[0], spine, true
}

// spineApart is the spine's names a continuation must be named apart from: each, but one that a parameter of the same
// spelling is, as (a, b) = { …; (a, b) } binds the block's own.
func spineApart(spine, params []string, comps []*core.Term) []string {
	var out []string
	for _, y := range spine {
		same := false
		for j, p := range params {
			same = same || p == y && comps[j].Kind == core.KName && comps[j].Name == y
		}
		if !same {
			out = append(out, y)
		}
	}
	return out
}

// PlantSpineNamesShared leaves a block's names and its continuation's one, as before: a read 200 past a table's end is
// accepted where both bind a t (TestAFactIsOfItsOwnVariable).
var PlantSpineNamesShared bool

// PlantNameKeptItsPast leaves a name bound again what it was known by, as before: an assertion about a process's id is
// proven of x + 1, which a block before it calls t (TestAFactIsOfItsOwnVariable).
var PlantNameKeptItsPast bool

// forget drops what is known of names from a binder of theirs that has ended: the maps the walk keeps by name say what a
// name is, and a sibling scope's binder of one spelling is another variable.
func (r *refiner) forget(names ...string) {
	if PlantNameKeptItsPast {
		return
	}
	for _, n := range names {
		delete(r.storeDefs, n)
		delete(r.letDefs, n)
		delete(r.ruleDefs, n)
		delete(r.cellSets, n)
		delete(r.cellNats, n)
		delete(r.structRefs, n)
		delete(r.strChoices, n)
		delete(r.litTables, n)
		delete(r.refTerms, n)
		delete(r.structCalls, n)
		delete(r.mapBinders, n)
	}
}

// PlantProducerTailUnread binds a block's components by their projections
// alone, as first built: a host call's `ensure` inside the block then reaches
// none of them, and the save program's WriteFile(h, b[0:r]) is refused
// (TestAHandleIsAHostTypeAndItsFailureANiche; the book's finding 105).
var PlantProducerTailUnread bool

func renameAll(ts []*core.Term, ren map[string]*core.Term) []*core.Term {
	out := make([]*core.Term, len(ts))
	for i, t := range ts {
		out[i] = core.Rename2(t, ren)
	}
	return out
}

// PlantFormulaConjunctionWhole keeps a conjunction holding a formula whole, its
// arithmetic conjuncts no linear facts: GetWindowTextA's 0 ≤ r then reaches no
// segment's formation, and the save program's WriteFile(h, b[0:r]) is refused
// (TestAHandleIsAHostTypeAndItsFailureANiche).
var PlantFormulaConjunctionWhole bool

// A READ OF A LITERAL TABLE IS ONE OF ITS ENTRIES (ADR 0163, the n-way choice
// of finding 101): ((t i) (fn (x₁ … xₘ) body)) with t a literal table of
// tuples, each entry (fn (#k) (#k c₁ … cₘ)), binds xⱼ to one of the entries'
// j-th components, whatever i is. A homomorphism of strings decided on xⱼ is
// then decided on each of them, their join (strHolds): ν over a filter's
// descriptions, every one a literal.
func (r *refiner) readChoices(read, k *core.Term) {
	if read.Kind != core.KApp || len(read.Kids) != 2 || k.Kind != core.KFn {
		return
	}
	entries := r.literalEntries(read.Kids[0])
	if entries == nil {
		return
	}
	choices := make([][]*core.Term, len(k.Params))
	for _, e := range entries {
		if e.Kind != core.KFn || len(e.Params) != 1 {
			return
		}
		body := e.Body()
		if body.Kind != core.KApp || len(body.Kids) != len(k.Params)+1 || body.Kids[0].Kind != core.KName || body.Kids[0].Name != e.Params[0] {
			return
		}
		for j := range k.Params {
			choices[j] = append(choices[j], body.Kids[j+1])
		}
	}
	if r.strChoices == nil {
		r.strChoices = map[string][]*core.Term{}
	}
	for j, x := range k.Params {
		r.strChoices[x] = choices[j]
	}
}

// literalEntries are a table's entries where it is a literal, written in place
// or bound to a name by a pure `let`, or nil.
func (r *refiner) literalEntries(t *core.Term) []*core.Term {
	for i := 0; i < 8 && t.Kind == core.KName; i++ {
		d, ok := r.litTables[t.Name]
		if !ok {
			d, ok = r.letDefs[t.Name]
		}
		if !ok {
			return nil
		}
		t = d
	}
	if t.Kind != core.KApp || len(t.Kids) < 2 || t.Kids[0].Kind != core.KName {
		return nil
	}
	if p, ok := r.tgt.Prims[t.Kids[0].Name]; !ok || p.Kind != "array" {
		return nil
	}
	return t.Kids[1:]
}

// PlantAllocOpaque reads nothing of a literal through `alloc`, as before: a C string's 0 in an allocated
// literal is unknown at a `where` (TestAllocIsItsArgument).
var PlantAllocOpaque bool
