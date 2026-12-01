package emit

// THE ARRAY PROPERTY FRAGMENT (ADR 0145 stage 3; logic-research §4.2): a
// universal over a table's indices in Γ, `∀ i ∈ 0..n-1 : a[i] <= a[i]`'s kind,
// decided by instantiation over the sequent's index set.
//
// A SEQUENT IS PREPARED ON THE PROGRAM'S OWN TERMS, where a read is still a
// read and a quantifier's binder still a λ, before anything is a formula of
// integers:
//   - the goal's polarity first: a premise P ⇒ Q moves into Γ; a ∀ of the goal
//     is a fresh name with its set's bounds in Γ (Theorem S); a conjunction is
//     one sequent per conjunct;
//   - a ∀ in Γ is a SCHEMA, instantiated at every term of the INDEX SET I: the
//     index of every read a[e] in the sequent, every bound of a quantifier's
//     set, and 0 (Bradley, Manna and Sipma, "What's decidable about arrays?",
//     VMCAI 2006, Theorem 1: for a formula in the fragment, its instances over
//     I are equisatisfiable with it). A schema of k variables gives |I|ᵏ
//     instances, each ground;
//   - a READ IS A FUNCTION'S APPLICATION, so for two reads of one table,
//     e₁ = e₂ ⇒ a[e₁] = a[e₂] joins Γ: Ackermann's reduction (1954) of
//     equality with uninterpreted functions, quadratic in the reads;
//   - a literal table read at an unknown index is the choice among its
//     elements, its graph (finding 101's derivation), so a sorted literal is
//     sorted by the case split.
// What is left is ground, read by the translation (formula.go) with each read
// an unknown, and decided by presburger.Valid.

import (
	"fmt"
	"sort"
	"strings"

	"oroboros/core"
	"oroboros/presburger"
)

// PlantIndexSetShort leaves the reads' indices out of the index set, so a
// schema is instantiated only at its sets' bounds: binary search's claim and
// the least of a sorted table are then refused (TestATablesPropertyIsDecided).
var PlantIndexSetShort bool

// PlantReadsNotCongruent omits Ackermann's e₁ = e₂ ⇒ a[e₁] = a[e₂]: two reads
// at one index proven equal are then two unknowns, and the least of a sorted
// table is refused.
var PlantReadsNotCongruent bool

// sequent is Γ ⊢ φ on the program's terms: hyps the formulas assumed, goal the
// one to prove.
type sequent struct {
	hyps []*core.Term
	goal *core.Term
}

// arrayHolds decides Γ ⊢ cond, Γ the facts f and the formulas assumed in
// scope, by the array property fragment and presburger.Valid.
func (r *refiner) arrayHolds(cond *core.Term, f *facts) bool {
	pr := &prepare{r: r}
	hyps := append(append([]*core.Term(nil), f.formulas...), f.guards...)
	if !PlantHypExistsKept {
		for i, h := range hyps {
			hyps[i] = pr.skolem(h)
		}
	}
	seqs := pr.split(sequent{hyps: hyps, goal: cond})
	for _, s := range seqs {
		// THREE TIERS, each a weaker Γ than the next, so each answer "proven"
		// is sound, and the last is Theorem A's: the schemas at the reads'
		// indices alone, then at the full index set (its sets' bounds too);
		// a literal's reads as a function's, then by its elements (a sorted
		// literal). A sequent proven by fewer instances costs fewer.
		if !r.groundHolds(pr, s, f, false, false) && !r.groundHolds(pr, s, f, false, true) &&
			!r.groundHolds(pr, s, f, true, true) && !r.conditionalLetsHold(pr, s, f) {
			return false
		}
	}
	return true
}

type prepare struct {
	r *refiner
	n int
}

func (pr *prepare) fresh() string {
	pr.n++
	return fmt.Sprintf("#sk%d", pr.n)
}

// skolem takes the ∃s of a hypothesis that stand in positive position under no
// ∀ to fresh constants: ∃ x ∈ S : φ is x ∈ S ∧ φ(c), through a conjunction
// and an implication's consequent, A ⇒ ∃ x : φ being A ⇒ φ(c). Γ, A ⇒ ∃x φ ⊢ ψ
// iff Γ, A ⇒ φ(c) ⊢ ψ for c fresh (Skolem's normal form; c occurs nowhere
// else). GetOpenFileNameA's promise names the NUL's index so (ADR 0168).
func (pr *prepare) skolem(h *core.Term) *core.Term {
	g := stripMarks(h)
	if g.Kind != core.KApp || len(g.Kids) == 0 || g.Kids[0].Kind != core.KName {
		return h
	}
	switch {
	case g.Kids[0].Name == core.ExistsName && len(g.Kids) == 3 && g.Kids[2].Kind == core.KFn && len(g.Kids[2].Params) == 1:
		c := core.Name(pr.fresh())
		if PlantSkolemShared {
			c = core.Name("#sk0")
		}
		return core.App(core.Name("if"), memberTerm(g.Kids[1], c), pr.skolem(g.Kids[2].OpenWith([]*core.Term{c})), core.Bool(false))
	case g.Kids[0].Name == core.ImpliesName && len(g.Kids) == 3:
		if b := pr.skolem(g.Kids[2]); b != g.Kids[2] {
			return core.App(core.Name(core.ImpliesName), g.Kids[1], b)
		}
	}
	if a, b, ok := conjunction(g); ok {
		a2, b2 := pr.skolem(a), pr.skolem(b)
		if a2 != a || b2 != b {
			return core.App(core.Name("if"), a2, b2, core.Bool(false))
		}
	}
	return h
}

// PlantSkolemShared names every Skolem constant alike: two ∃s in Γ then share
// a witness, and ∃ i : b[i] = 0 ∧ d[i] = 0 follows from one for each table
// (TestAnExistentialIsDecidedByAWitness).
var PlantSkolemShared bool

// PlantWitnessUnbounded takes an ∃ goal's witness without its membership: a
// 0 past the set's end then proves the claim (TestAnExistentialIsDecidedByAWitness).
var PlantWitnessUnbounded bool

// PlantHypExistsKept leaves a hypothesis's ∃ whole: the dialog's promise then
// proves no NUL, and CreateFileA refuses its path (TestABufferHoldingACStringIsOne).
var PlantHypExistsKept bool

// PlantGoalExistsUninstantiated decides an ∃ goal without witnesses: the
// dialog's path is then refused at CreateFileA (TestABufferHoldingACStringIsOne).
var PlantGoalExistsUninstantiated bool

// split takes a sequent's goal apart by its polarity: a premise into Γ, a ∀
// to a fresh name, a conjunction into one sequent each.
func (pr *prepare) split(s sequent) []sequent {
	g := stripMarks(s.goal)
	if g.Kind == core.KApp && len(g.Kids) == 3 && g.Kids[0].Kind == core.KName && g.Kids[0].Name == core.ImpliesName {
		return pr.split(sequent{hyps: append(append([]*core.Term(nil), s.hyps...), g.Kids[1]), goal: g.Kids[2]})
	}
	if g.Kind == core.KApp && len(g.Kids) == 3 && g.Kids[0].Kind == core.KName && g.Kids[0].Name == core.ForallName &&
		g.Kids[2].Kind == core.KFn && len(g.Kids[2].Params) == 1 {
		c := core.Name(pr.fresh())
		hyps := append(append([]*core.Term(nil), s.hyps...), memberTerm(g.Kids[1], c))
		return pr.split(sequent{hyps: hyps, goal: g.Kids[2].OpenWith([]*core.Term{c})})
	}
	if a, b, ok := conjunction(g); ok {
		return append(pr.split(sequent{hyps: s.hyps, goal: a}), pr.split(sequent{hyps: s.hyps, goal: b})...)
	}
	return []sequent{{hyps: s.hyps, goal: g}}
}

// stripMarks is t under its marks, a claim's value.
func stripMarks(t *core.Term) *core.Term {
	for t.Kind == core.KApp && len(t.Kids) == 4 && t.Kids[0].Kind == core.KName && t.Kids[0].Name == core.RequireWhereName {
		t = t.Kids[3]
	}
	return t
}

// memberTerm is c ∈ S as a Boolean term: a range's ends, or true for ℤ.
func memberTerm(s, c *core.Term) *core.Term {
	var lo, hi *core.Term
	switch {
	case s.Kind == core.KApp && s.Op().Kind == core.KName && s.Op().Name == ".." && len(s.Args()) == 2:
		lo, hi = s.Args()[0], s.Args()[1]
		if lo.Kind == core.KName && lo.Name == "-inf" {
			lo = nil
		}
		if hi.Kind == core.KName && hi.Name == "+inf" {
			hi = nil
		}
	case s.Kind == core.KStr || s.Kind == core.KName:
		ty := s.Str
		if s.Kind == core.KName {
			ty = core.TypeName(s)
		}
		l, h, ok := core.RangeEnds(ty)
		if !ok {
			return core.Bool(true)
		}
		if l != nil && l.IsInt64() {
			lo = core.Int(l.Int64())
		}
		if h != nil && h.IsInt64() {
			hi = core.Int(h.Int64())
		}
	default:
		return core.Bool(true)
	}
	var out *core.Term = core.Bool(true)
	if hi != nil {
		out = core.App(core.Name("<="), c, hi)
	}
	if lo != nil {
		if hi != nil {
			out = core.App(core.Name("if"), core.App(core.Name("<="), lo, c), out, core.Bool(false))
		} else {
			out = core.App(core.Name("<="), lo, c)
		}
	}
	return out
}

// schema is a ∀ assumed in Γ: its binders' sets and its body, opened at terms.
type schema struct {
	sets []*core.Term
	body func(ts []*core.Term) *core.Term
}

// asSchema reads a hypothesis ∀ x₁ ∈ S₁ : … ∀ xₖ ∈ Sₖ : φ, k ≥ 1.
func asSchema(h *core.Term) (schema, bool) {
	h = stripMarks(h)
	var sets []*core.Term
	var lams []*core.Term
	t := h
	for t.Kind == core.KApp && len(t.Kids) == 3 && t.Kids[0].Kind == core.KName && t.Kids[0].Name == core.ForallName &&
		t.Kids[2].Kind == core.KFn && len(t.Kids[2].Params) == 1 && len(sets) < 3 {
		sets = append(sets, t.Kids[1])
		lams = append(lams, t.Kids[2])
		// the inner quantifier's set may name the outer binder; opened at a
		// placeholder, it is re-opened at the instance below
		t = t.Kids[2].Closed()
	}
	if len(sets) == 0 {
		return schema{}, false
	}
	k := len(sets)
	return schema{sets: sets, body: func(ts []*core.Term) *core.Term {
		// open the binders one by one, outermost first, each set under the
		// terms already chosen
		var conds []*core.Term
		cur := h
		for i := 0; i < k; i++ {
			conds = append(conds, memberTerm(cur.Kids[1], ts[i]))
			cur = stripMarks(cur.Kids[2].OpenWith([]*core.Term{ts[i]}))
		}
		prem := conds[0]
		for _, c := range conds[1:] {
			prem = core.App(core.Name("if"), prem, c, core.Bool(false))
		}
		return core.App(core.Name(core.ImpliesName), prem, cur)
	}}, true
}

// groundHolds instantiates a sequent's schemas over its index set, adds the
// reads' congruence and decides the ground sequent.
func (r *refiner) groundHolds(pr *prepare, s sequent, f *facts, expand, full bool) bool {
	lit := func(t *core.Term) *core.Term {
		if expand {
			return r.literalReads(t)
		}
		return t
	}
	var ground []*core.Term
	var schemas []schema
	for _, h := range s.hyps {
		for _, c := range conjunctsOf(stripMarks(h)) {
			if sc, ok := asSchema(c); ok && mentionsRead(r, c) {
				schemas = append(schemas, sc)
				continue
			}
			ground = append(ground, c)
		}
	}
	// A LET'S DEFINITION OVER A FUNCTION SYMBOL IS A GROUND EQUATION, x = v
	// (𝒪's let clause): the translation unfolds a let-bound name only where v
	// is linear, and max3's m = (c(x, y) >= 0 ? x : y) is not, so its
	// equation joins Γ, its c-terms the index set and the congruence
	if len(r.syms) > 0 && !PlantSymbolLetsUnread {
		ground = append(ground, r.symbolLets(append(append([]*core.Term(nil), ground...), s.goal))...)
	}
	goal := readOverWrite(lit(s.goal), f.zero, r.storeDefs)
	for i := range ground {
		ground[i] = readOverWrite(lit(ground[i]), f.zero, r.storeDefs)
	}
	// THE RANK READING (ADR 0180): a comparator licensed a total preorder,
	// read through its rank where the goal uses it only against 0
	ranked := false
	for _, c := range sortedRankable(r.rankable) {
		if g, gr, sc, ok := r.rankReading(c, r.rankable[c], goal, ground, schemas, f); ok {
			goal, ground, schemas, ranked = g, gr, sc, true
		}
	}
	// ρ's arguments purified before the index set is taken: ρ is a read, and
	// a read's index enters the index set, where McCarthy's conditional would
	// be instantiated at
	if ranked && !PlantSymbolArgsImpure {
		memo := map[string]*core.Term{}
		var defs []*core.Term
		goal = r.purify(goal, memo, &defs)
		for i := range ground {
			ground[i] = r.purify(ground[i], memo, &defs)
		}
		ground = append(ground, defs...)
	}
	// THE INDEX SET: every read's index in the ground part and the goal, every
	// bound of a schema's sets, and 0
	idx := map[string]*core.Term{"0": core.Int(0)}
	add := func(t *core.Term) {
		if t != nil {
			idx[core.ShowTerm(t)] = t
		}
	}
	if !PlantIndexSetShort {
		for _, t := range append(append([]*core.Term(nil), ground...), goal) {
			for _, rd := range r.reads(t) {
				if len(rd.Kids) == 2 || PlantOneSort {
					for _, a := range rd.Kids[1:] {
						add(a)
					}
				}
			}
		}
	}
	for _, sc := range schemas {
		if !full {
			break // the reads' indices alone
		}
		for _, set := range sc.sets {
			if set.Kind == core.KApp && set.Op().Kind == core.KName && set.Op().Name == ".." && len(set.Args()) == 2 {
				for _, e := range set.Args() {
					if !(e.Kind == core.KName && (e.Name == "-inf" || e.Name == "+inf")) && !hasBoundIndex(e) {
						add(e)
					}
				}
			}
		}
	}
	I := sortedTerms(idx)
	// TWO SORTS, INSTANTIATED IN THE HIERARCHY'S ORDER (Bradley, Manna and
	// Sipma's index and element sorts; Sofronie-Stokkermans' hierarchic
	// reasoning): a schema's binder used as a function symbol's argument
	// (ADR 0178), a comparator's law's u, ranges over the symbol's ground
	// arguments; every other binder, a read's index, over the index set. The
	// index schemas are instantiated first, and the reads they make, x[p],
	// become the symbol's arguments the element schemas are then instantiated
	// at: the Ψ-local extension (sorted-research §3.1) over the ground set the
	// arrays give. A schema past the budget is not assumed, which is sound: a
	// hypothesis dropped makes the sequent weaker, and a vacuous goal or one
	// the other hypotheses prove is still proven.
	sorts := make([][]bool, len(schemas))
	for n, sc := range schemas {
		sorts[n] = r.valueBinders(sc)
	}
	var instances []*core.Term
	instantiate := func(sc schema, value []bool, V []*core.Term) {
		k := len(sc.sets)
		n := 1
		for i := 0; i < k; i++ {
			if value[i] {
				n *= len(V)
			} else {
				n *= len(I)
			}
		}
		if n > 4096 || n == 0 {
			return // past the budget, or no term of a sort: not assumed
		}
		ts := make([]*core.Term, k)
		var each func(i int)
		each = func(i int) {
			if i == k {
				instances = append(instances, readOverWrite(lit(sc.body(append([]*core.Term(nil), ts...))), f.zero, r.storeDefs))
				return
			}
			dom := I
			if value[i] {
				dom = V
			}
			for _, t := range dom {
				ts[i] = t
				each(i + 1)
			}
		}
		each(0)
	}
	hasValue := func(v []bool) bool {
		for _, x := range v {
			if x {
				return true
			}
		}
		return false
	}
	for n, sc := range schemas {
		if !hasValue(sorts[n]) {
			instantiate(sc, sorts[n], nil)
		}
	}
	// PURIFICATION (Nelson and Oppen 1979; congruence closure's flattening):
	// each argument of a symbol's application that is no name or constant is
	// a fresh constant a with its equation a = e in Γ, so c(b(p), b(q)) over a
	// zero-filled b, whose reads McCarthy's base case made conditionals, is
	// c(a₁, a₂), the conditionals lifted where the translation lifts them,
	// and congruence and the element sort read c over constants
	var defs []*core.Term
	if len(r.syms) > 0 && !PlantSymbolArgsImpure {
		memo := map[string]*core.Term{}
		goal = r.purify(goal, memo, &defs)
		for i := range ground {
			ground[i] = r.purify(ground[i], memo, &defs)
		}
		for i := range instances {
			instances[i] = r.purify(instances[i], memo, &defs)
		}
		ground = append(ground, defs...)
	}
	if len(r.syms) > 0 {
		vals := map[string]*core.Term{}
		for _, t := range append(append(append([]*core.Term(nil), ground...), goal), instances...) {
			for _, rd := range r.reads(t) {
				if len(rd.Kids) > 2 {
					for _, a := range rd.Kids[1:] {
						vals[core.ShowTerm(a)] = a
					}
				}
			}
		}
		V := sortedTerms(vals)
		for n, sc := range schemas {
			if hasValue(sorts[n]) {
				instantiate(sc, sorts[n], V)
			}
		}
	}
	all := append(append([]*core.Term(nil), ground...), instances...)
	// AN ∃ GOAL BY A WITNESS (Herbrand): Γ ⊢ ∃ x ∈ S : ψ where Γ ⊢ t ∈ S ∧ ψ(t)
	// for a t of the index set, the reads' indices and a Skolem constant
	// among them, and the ends of S (a NUL known to be last). Each witness is
	// its own ground sequent, decided as below; none proving it, the goal is
	// the procedure's whole, as before.
	if g := stripMarks(goal); !PlantGoalExistsUninstantiated && g.Kind == core.KApp && len(g.Kids) == 3 &&
		g.Kids[0].Kind == core.KName && g.Kids[0].Name == core.ExistsName && g.Kids[2].Kind == core.KFn && len(g.Kids[2].Params) == 1 {
		cands := map[string]*core.Term{}
		for k, t := range idx {
			cands[k] = t
		}
		// where a table the claim reads was stored
		fv := map[string]bool{}
		freeNames(g.Kids[2], fv)
		starts := []*core.Term{}
		for n := range fv {
			if PlantStoreNoWitness {
				break
			}
			starts = append(starts, r.storeDefs[n])
		}
		// and a store the claim reads as it is written, set(b, k, v)(i)
		var reads func(t *core.Term)
		reads = func(t *core.Term) {
			if t == nil {
				return
			}
			if t.Kind == core.KApp && len(t.Kids) == 2 && isApp(t.Kids[0], "set", 3) && !PlantStoreNoWitness {
				starts = append(starts, t.Kids[0])
			}
			for _, k := range t.Kids {
				reads(k)
			}
		}
		reads(g.Kids[2])
		for _, start := range starts {
			for d, depth := start, 0; d != nil && depth < 16; depth++ {
				switch {
				case isApp(d, "set", 3):
					if !hasBoundIndex(d.Kids[2]) {
						cands[core.ShowTerm(d.Kids[2])] = d.Kids[2]
					}
					d = d.Kids[1]
				case d.Kind == core.KName:
					d = r.storeDefs[d.Name]
				default:
					d = nil
				}
			}
		}
		if set := g.Kids[1]; set.Kind == core.KApp && set.Op().Kind == core.KName && set.Op().Name == ".." && len(set.Args()) == 2 {
			for _, e := range set.Args() {
				if !(e.Kind == core.KName && (e.Name == "-inf" || e.Name == "+inf")) && !hasBoundIndex(e) {
					cands[core.ShowTerm(e)] = e
				}
			}
		}
		for _, t := range sortedTerms(cands) {
			w := core.App(core.Name("if"), memberTerm(g.Kids[1], t), lit(g.Kids[2].OpenWith([]*core.Term{t})), core.Bool(false))
			if PlantWitnessUnbounded {
				w = lit(g.Kids[2].OpenWith([]*core.Term{t}))
			}
			if r.groundHolds(pr, sequent{hyps: s.hyps, goal: w}, f, expand, full) {
				return true
			}
		}
	}
	// ACKERMANN FOR A PRODUCT OF VARIABLES: x·y is a term the procedures do not
	// interpret, so two of them are one value where their factors are equal,
	// in either order since ℤ's product commutes: (x₁ = x₂ ∧ y₁ = y₂) ∨
	// (x₁ = y₂ ∧ y₁ = x₂) ⇒ x₁·y₁ = x₂·y₂, congruence closure's one law for an
	// uninterpreted symbol (the logic's stage 4, sorted-research §3). A loop
	// whose invariant reads b(j) = j·j owes i·i = j·j where j = i
	if !PlantProductsNotCongruent {
		var ps []*core.Term
		seen := map[string]bool{}
		for _, t := range append(append([]*core.Term(nil), all...), goal) {
			for _, p := range products(t) {
				if k := core.ShowTerm(p); !seen[k] {
					seen[k] = true
					ps = append(ps, p)
				}
			}
		}
		eq := func(a, b *core.Term) *core.Term { return core.App(core.Name("="), a, b) }
		and := func(a, b *core.Term) *core.Term { return core.App(core.Name("if"), a, b, core.Bool(false)) }
		for i := 0; i < len(ps); i++ {
			for j := i + 1; j < len(ps); j++ {
				x1, y1, x2, y2 := ps[i].Kids[1], ps[i].Kids[2], ps[j].Kids[1], ps[j].Kids[2]
				same := core.App(core.Name("if"), and(eq(x1, x2), eq(y1, y2)), core.Bool(true), and(eq(x1, y2), eq(y1, x2)))
				all = append(all, core.App(core.Name(core.ImpliesName), same, eq(ps[i], ps[j])))
			}
		}
	}
	// ACKERMANN: two reads of one table at equal indices are one value
	if !PlantReadsNotCongruent {
		var rds []*core.Term
		seen := map[string]bool{}
		for _, t := range append(append([]*core.Term(nil), all...), goal) {
			for _, rd := range r.reads(t) {
				if k := core.ShowTerm(rd); !seen[k] {
					seen[k] = true
					rds = append(rds, rd)
				}
			}
		}
		for i := 0; i < len(rds); i++ {
			for j := i + 1; j < len(rds); j++ {
				if core.ShowTerm(rds[i].Kids[0]) != core.ShowTerm(rds[j].Kids[0]) || len(rds[i].Kids) != len(rds[j].Kids) {
					continue
				}
				// x̄ = ȳ ⇒ f(x̄) = f(ȳ), the conjunction of the arguments' equalities
				var same *core.Term
				for k := len(rds[i].Kids) - 1; k >= 1; k-- {
					e := core.App(core.Name("="), rds[i].Kids[k], rds[j].Kids[k])
					if same == nil {
						same = e
					} else {
						same = core.App(core.Name("if"), e, same, core.Bool(false))
					}
				}
				all = append(all, core.App(core.Name(core.ImpliesName), same, core.App(core.Name("="), rds[i], rds[j])))
			}
		}
	}
	return r.decideGround(all, goal, f)
}

// decideGround translates a ground sequent and decides it with the facts.
func (r *refiner) decideGround(hyps []*core.Term, goal *core.Term, f *facts) (proven bool) {
	// a coefficient past the word in the translation (a fact at ±2⁶³ on a kept
	// definition's word) is "not proven", as the decision's own overflow is
	defer func() {
		if e := recover(); e != nil {
			if !presburger.Overflowed(e) {
				panic(e)
			}
			proven = false
		}
	}()
	tr := &formulaTr{r: r, bound: map[string]bool{}, memo: map[string][2]string{}}
	g, ok := tr.formula(goal)
	if !ok {
		return false
	}
	var fs []*presburger.Formula
	for _, h := range hyps {
		hf, ok := tr.hypothesis(h)
		if !ok {
			continue // a hypothesis not read is one not assumed: sound
		}
		fs = append(fs, hf)
	}
	fs = append(fs, tr.global...)
	if !PlantFormulaHypsDropped {
		for _, l := range f.le {
			if small(l) {
				fs = append(fs, presburger.Ge(toLin(l).Scale(-1)))
			}
		}
		for name, l := range f.eq {
			if small(l) {
				fs = append(fs, presburger.EqF(presburger.Var(name).Add(toLin(l), -1)))
			}
		}
	}
	return presburger.Valid(fs, g) == presburger.Unsat
}

// conjunctsOf is a conjunction's conjuncts under their marks.
func conjunctsOf(t *core.Term) []*core.Term {
	if a, b, ok := conjunction(t); ok {
		return append(conjunctsOf(stripMarks(a)), conjunctsOf(stripMarks(b))...)
	}
	return []*core.Term{t}
}

// hypothesis is h translated, or not read when a coefficient passes the word
// (a guard against a parameter's bound ±2⁶³ on a kept definition): a
// hypothesis dropped is one not assumed, so the sequent is weaker and its
// answer "proven" still sound. The translator's scope is restored; the global
// definitions it made stay, each of a fresh name, a conservative extension.
func (tr *formulaTr) hypothesis(h *core.Term) (out *presburger.Formula, ok bool) {
	defs, vars, depth := tr.defs, tr.vars, tr.depth
	bound := map[string]bool{}
	for x, b := range tr.bound {
		bound[x] = b
	}
	defer func() {
		if e := recover(); e != nil {
			if !presburger.Overflowed(e) {
				panic(e)
			}
			tr.defs, tr.vars, tr.depth, tr.bound = defs, vars, depth, bound
			out, ok = nil, false
		}
	}()
	return tr.formula(h)
}

// isRead reports a table's read, (t e): t a name no primitive, mark or former
// is, applied to one index; or AN UNINTERPRETED SYMBOL'S APPLICATION, (c x̄),
// c a parameter whose set is a `pure` arrow (ArrowSymbols, ADR 0178) applied
// to two or more arguments, the comparator of sorted-research §3. A table is a
// function symbol of arity one and c one of arity two, so both are one
// algebra, congruence and the schemas' instances over their arguments. Any
// other application is no symbol's: an impure one is two evaluations where it
// is written twice.
func (r *refiner) isRead(t *core.Term) bool {
	if t.Kind != core.KApp || len(t.Kids) < 2 || t.Kids[0].Kind != core.KName {
		return false
	}
	if len(t.Kids) > 2 && (PlantUninterpretedOpaque || !r.syms[t.Kids[0].Name]) {
		return false
	}
	n := t.Kids[0].Name
	if core.IsFormulaHead(n) || n == core.RequireWhereName || n == core.RequireName || n == core.AscribeName || n == "if" || n == ".." {
		return false
	}
	if r.tgt != nil {
		if _, prim := r.tgt.Prims[n]; prim {
			return false
		}
	}
	return true
}

// reads are t's table reads, not under a binder.
func (r *refiner) reads(t *core.Term) []*core.Term {
	var out []*core.Term
	var walk func(u *core.Term)
	walk = func(u *core.Term) {
		if u == nil || u.Kind != core.KApp {
			return
		}
		if r.isRead(u) {
			free := true
			for _, a := range u.Kids[1:] {
				free = free && !hasBoundIndex(a)
			}
			if free {
				out = append(out, u)
			}
		}
		for _, k := range u.Kids {
			walk(k)
		}
	}
	walk(t)
	return out
}

// storeChain says t is a store, or stores over one another, into a named table, each
// index and value a term.
func (r *refiner) storeChain(t *core.Term) bool {
	return isApp(t, "set", 3) && r.pureTerm(t.Kids[2]) && r.pureTerm(t.Kids[3]) &&
		(t.Kids[1].Kind == core.KName || r.storeChain(t.Kids[1]))
}

// PlantStoreLetUnread leaves a buffer's version a let names an unknown table: what a
// definition writes outside a loop is then no part of what it can claim
// (TestALentBuffersEnsure).
var PlantStoreLetUnread bool

// readOverWrite is t with each read of a store read by McCarthy's axiom (1962):
// set(b, k, v)(e) = (e = k ? v : b(e)), a store chain read down to the table it
// began from; the array property fragment takes updates by exactly this
// reduction (Bradley, Manna and Sipma 2006, §5). So an invariant over a buffer
// the loop writes is owed at an `again` whose argument is the buffer's next
// version, a store.
func readOverWrite(t *core.Term, zero map[string]bool, defs map[string]*core.Term) *core.Term {
	if t == nil || t.Kind != core.KApp || PlantStoreReadOpaque {
		return t
	}
	kids := make([]*core.Term, len(t.Kids))
	changed := false
	for i, k := range t.Kids {
		kids[i] = readOverWrite(k, zero, defs)
		changed = changed || kids[i] != k
	}
	if len(kids) == 2 {
		// a version a let names is its store, #v ≐ set(b, k, v): 𝒪's let clause, at the
		// array sort
		if st := kids[0]; st.Kind == core.KName && defs[st.Name] != nil && !PlantStoreLetUnread {
			return readOverWrite(core.App(defs[st.Name], kids[1]), zero, defs)
		}
		if st := kids[0]; st.Kind == core.KApp && len(st.Kids) == 4 && st.Kids[0].Kind == core.KName && st.Kids[0].Name == "set" {
			e := kids[1]
			older := readOverWrite(core.App(st.Kids[1], e), zero, defs)
			return core.App(core.Name("if"), core.App(core.Name("="), e, st.Kids[2]), st.Kids[3], older)
		}
		// THE CHAIN'S BASE, THEOREM S: a `build`'s binder still at its zero
		// fill is the constant function 0 on [0, len b), so a read inside the
		// domain is 0 and one outside it stays the read, whose own obligation
		// (ADR 0119) refuses it elsewhere: b(e) = (0 <= e < len b ? 0 : b(e)).
		if bt := kids[0]; bt.Kind == core.KName && zero[bt.Name] && !PlantZeroFillUnread {
			e, read := kids[1], core.App(bt, kids[1])
			inside := core.App(core.Name("if"), core.App(core.Name("<"), e, core.App(core.Name("len"), bt)), core.Int(0), read)
			return core.App(core.Name("if"), core.App(core.Name("<"), e, core.Int(0)), read, inside)
		}
	}
	if !changed {
		return t
	}
	out := *t
	out.Kids = kids
	return &out
}

// purify is t with each argument of a function symbol's application that is
// no name or integer replaced by a constant naming it, its equation appended
// to defs once per distinct argument (memo).
func (r *refiner) purify(t *core.Term, memo map[string]*core.Term, defs *[]*core.Term) *core.Term {
	if t == nil || t.Kind != core.KApp {
		return t
	}
	kids := make([]*core.Term, len(t.Kids))
	changed := false
	for i, k := range t.Kids {
		kids[i] = r.purify(k, memo, defs)
		changed = changed || kids[i] != k
	}
	isRank := len(kids) == 2 && kids[0].Kind == core.KName && strings.HasPrefix(kids[0].Name, "#rank·")
	if isRank || len(kids) > 2 && r.isRead(&core.Term{Kind: core.KApp, Kids: kids}) {
		for i := 1; i < len(kids); i++ {
			a := kids[i]
			if a.Kind == core.KName || a.Kind == core.KInt || hasBoundIndex(a) {
				continue
			}
			key := core.ShowTerm(a)
			c, ok := memo[key]
			if !ok {
				c = core.Name(fmt.Sprintf("#arg%d", len(memo)))
				memo[key] = c
				*defs = append(*defs, core.App(core.Name("="), c, a))
			}
			kids[i], changed = c, true
		}
	}
	if !changed {
		return t
	}
	out := *t
	out.Kids = kids
	return &out
}

// PlantSymbolArgsImpure leaves a symbol's arguments as they are: c over a
// zero-filled buffer's reads is then a conditional inside an application, and
// the sorted copy is refused (TestASortedCopyNeedsItsArgumentsPurified).
var PlantSymbolArgsImpure bool

// rankReading is the sequent with the comparator c read through a rank
// (preorder-research §1, ADR 0180). A total preorder is the pullback of ℤ's
// order along a rank ρ: on the finitely many values a ground sequent holds,
// sgn c(s, t) = sgn(ρ(s) − ρ(t)) (sorted-research §3.1's lemma). So where the
// goal uses c only as c(s, t) ⋈ 0, each such atom is ρ(s) ⋈ ρ(t) (and
// 0 ⋈ c(s, t) is ρ(t) ⋈ ρ(s)), a hypothesis using c otherwise is dropped, a
// weaker Γ, and a schema over c's arguments is dropped, its laws being T≲'s,
// true of every ρ. Sound and complete for the sign-form goal: a model of the
// laws gives ρ by the lemma, and a ρ gives c(u, v) = ρ(u) − ρ(v). ρ is a unary
// symbol, a read, so congruence and the Omega test decide what is left, and
// transitivity is ℤ's own: no law is instantiated. The reading is licensed
// only where c's claims are proven to imply the preorder's laws (rankLicensed).
//
// ON A DOMAIN S ⊊ ℤ (ADR 0181) the lemma holds of the values in S, so each
// reading is guarded by membership, by the atom's polarity: where the atom is
// assumed (a hypothesis's positive place, the goal's negative) c(s, t) ⋈ 0 is
// read (s ∈ S ∧ t ∈ S) ⇒ ρ(s) ⋈ ρ(t), weaker; where it is owed (the goal's
// positive place, a hypothesis's negative) s ∈ S ∧ t ∈ S ∧ ρ(s) ⋈ ρ(t),
// stronger. Each replacement weakens Γ or strengthens the goal, so a sequent
// proven after it was valid before; an atom in both places (under ⇔, an
// `if`'s condition) has no reading on S. dom nil is ℤ, the guards true.
func (r *refiner) rankReading(c string, dom *core.Term, goal *core.Term, ground []*core.Term, schemas []schema, f *facts) (*core.Term, []*core.Term, []schema, bool) {
	if PlantRankUnread || !mentionsSym(goal, c) {
		return nil, nil, nil, false
	}
	g, ok := rankTerm(goal, c, dom, true)
	if !ok || !r.rankLicensed(c, dom, f) {
		return nil, nil, nil, false
	}
	var gr []*core.Term
	for _, h := range ground {
		if t, ok := rankTerm(h, c, dom, false); ok {
			gr = append(gr, t)
		}
	}
	var sc []schema
	for _, s := range schemas {
		if hasValue(r.valueBinders(s)) {
			continue // a law over c's arguments: T≲'s, true of every ρ
		}
		body := s.body
		sc = append(sc, schema{sets: s.sets, body: func(ts []*core.Term) *core.Term {
			if t, ok := rankTerm(body(ts), c, dom, false); ok {
				return t
			}
			return core.Bool(true) // an instance using c otherwise: not assumed
		}})
	}
	return g, gr, sc, true
}

// rankLicensed is whether c's claims are proven to imply a total preorder's
// laws, (A′) ∀ u, v : c(u, v) <= 0 ⇔ c(v, u) >= 0 and (T) ∀ u, v, w :
// c(u, v) <= 0 && c(v, w) <= 0 ⇒ c(u, w) <= 0, with c a symbol and the facts
// at the definition's root, its `where` among them: φ ⊨ T≲ (ADR 0180). From
// them u ≲ v ⇔ c(u, v) <= 0 is total and transitive, and c(u, v) = 0 iff
// u ≲ v and v ≲ u, so c's sign is a rank's. Proven once per refiner, by the
// instances, the license being unknown while it is proven.
func (r *refiner) rankLicensed(c string, dom *core.Term, f *facts) bool {
	if PlantRankUnlicensed {
		return true
	}
	if ok, known := r.rankOK[c]; known {
		return ok
	}
	if r.rankOK == nil {
		r.rankOK = map[string]bool{}
	}
	r.rankOK[c] = false
	le := func(a, b *core.Term) *core.Term { return core.App(core.Name("<="), a, b) }
	ge := func(a, b *core.Term) *core.Term { return core.App(core.Name(">="), a, b) }
	app := func(x, y string) *core.Term { return core.App(core.Name(c), core.Name(x), core.Name(y)) }
	zero := core.Int(0)
	// the laws over c's domain, ℤ or S (ADR 0181)
	set := core.Name("Int")
	if dom != nil {
		set = dom
	}
	all := func(x string, body *core.Term) *core.Term {
		return core.App(core.Name(core.ForallName), set, core.Fn([]string{x}, body))
	}
	anti := all("#ru", all("#rv", core.App(core.Name(core.IffName), le(app("#ru", "#rv"), zero), ge(app("#rv", "#ru"), zero))))
	trans := all("#ru", all("#rv", all("#rw", core.App(core.Name(core.ImpliesName),
		core.App(core.Name("if"), le(app("#ru", "#rv"), zero), le(app("#rv", "#rw"), zero), core.Bool(false)),
		le(app("#ru", "#rw"), zero)))))
	// φ is c's laws: the quantified hypotheses alone, a ground fact about
	// particular arguments saying nothing of whether c is a preorder. Fewer
	// hypotheses, so a license proven is sound; and V is then the license's
	// own Skolem constants, where every fact in scope put a chain's sixteen
	// arguments in it and (T)'s instances past the budget
	laws := f.clone()
	laws.formulas = nil
	for _, h := range f.formulas {
		for _, c := range conjunctsOf(stripMarks(h)) {
			if _, ok := asSchema(c); ok {
				laws.formulas = append(laws.formulas, c)
			}
		}
	}
	laws.guards = nil
	ok := r.arrayHolds(anti, laws.clone()) && r.arrayHolds(trans, laws.clone())
	r.rankOK[c] = ok
	return ok
}

// rankTerm is t with each c(s, t) ⋈ 0 read as ρ(s) ⋈ ρ(t), and 0 ⋈ c(s, t) as
// ρ(t) ⋈ ρ(s), guarded by membership in dom where dom is not ℤ (nil), by
// polarity: goal says whether t is the sequent's goal (its positive places
// owed) or a hypothesis (its positive places assumed). ok is false where c
// occurs otherwise, or on dom at a place of both polarities.
func rankTerm(t *core.Term, c string, dom *core.Term, goal bool) (*core.Term, bool) {
	rho := func(x *core.Term) *core.Term { return core.App(core.Name("#rank·"+c), x) }
	isC := func(x *core.Term) bool {
		return x != nil && x.Kind == core.KApp && len(x.Kids) == 3 && x.Kids[0].Kind == core.KName && x.Kids[0].Name == c
	}
	isZero := func(x *core.Term) bool { return x != nil && x.Kind == core.KInt && x.Int == 0 }
	and := func(a, b *core.Term) *core.Term { return core.App(core.Name("if"), a, b, core.Bool(false)) }
	// read is the atom op(ρ(a), ρ(b)) at a place of polarity pol: +1 owed,
	// −1 assumed, 0 both
	read := func(op, a, b *core.Term, pol int) (*core.Term, bool) {
		at := core.App(op, rho(a), rho(b))
		if dom == nil || PlantRankUnguarded {
			return at, true
		}
		in := and(memberTerm(dom, a), memberTerm(dom, b))
		switch pol {
		case 1:
			return and(in, at), true
		case -1:
			return core.App(core.Name(core.ImpliesName), in, at), true
		}
		return nil, false
	}
	isName := func(u *core.Term, n string) bool { return u.Kind == core.KName && u.Name == n }
	var walk func(u *core.Term, pol int) (*core.Term, bool)
	walk = func(u *core.Term, pol int) (*core.Term, bool) {
		if u == nil || len(u.Kids) == 0 {
			return u, true
		}
		if isC(u) {
			return nil, false
		}
		if u.Kind == core.KApp && len(u.Kids) == 3 && u.Kids[0].Kind == core.KName && cmpOp(u.Kids[0].Name) != "" {
			l, rt := u.Kids[1], u.Kids[2]
			switch {
			case isC(l) && isZero(rt):
				return read(u.Kids[0], l.Kids[1], l.Kids[2], pol)
			case isZero(l) && isC(rt):
				return read(u.Kids[0], rt.Kids[2], rt.Kids[1], pol)
			}
		}
		// each kid's polarity: a connective's own, every other place both
		kidPol := func(i int) int {
			if u.Kind != core.KApp || u.Kids[0].Kind != core.KName {
				return 0
			}
			op, n := u.Kids[0], len(u.Kids)
			switch {
			case isName(op, "if") && n == 4:
				// if a b false is a ∧ b, if a true b is a ∨ b: every part keeps
				// it; otherwise the condition is read both ways, the arms keep it
				if i == 1 {
					if (u.Kids[3].Kind == core.KBool && !u.Kids[3].IsTrue()) || (u.Kids[2].Kind == core.KBool && u.Kids[2].IsTrue()) {
						return pol
					}
					return 0
				}
				return pol
			case (isName(op, "not") || isName(op, "!")) && n == 2:
				return -pol
			case isName(op, core.ImpliesName) && n == 3:
				if i == 1 {
					return -pol
				}
				return pol
			case (isName(op, core.ForallName) || isName(op, core.ExistsName)) && n == 3:
				return pol
			}
			return 0
		}
		kids := make([]*core.Term, len(u.Kids))
		changed := false
		for i, k := range u.Kids {
			p := 0
			if i > 0 {
				p = kidPol(i)
			}
			nk, ok := walk(k, p)
			if !ok {
				return nil, false
			}
			kids[i] = nk
			changed = changed || nk != k
		}
		if !changed {
			return u, true
		}
		out := *u
		out.Kids = kids
		return &out, true
	}
	pol := -1
	if goal {
		pol = 1
	}
	return walk(t, pol)
}

// sortedRankable is the rankable comparators' names in order, so the reading is
// a function of the program.
func sortedRankable(m map[string]*core.Term) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// PlantRankUnguarded reads a comparator over S ⊊ ℤ through its rank with no
// membership guard: a chain through a value outside S, where the laws promise
// nothing, is then believed transitive (TestARankOverARangeIsGuarded).
var PlantRankUnguarded bool

// mentionsSym is whether t applies c.
func mentionsSym(t *core.Term, c string) bool {
	if t == nil {
		return false
	}
	if t.Kind == core.KApp && len(t.Kids) > 0 && t.Kids[0].Kind == core.KName && t.Kids[0].Name == c {
		return true
	}
	for _, k := range t.Kids {
		if mentionsSym(k, c) {
			return true
		}
	}
	return false
}

func hasValue(v []bool) bool {
	for _, x := range v {
		if x {
			return true
		}
	}
	return false
}

// PlantRankUnread reads no comparator through a rank, as before ADR 0180: the
// merge's steps need (T)'s instances past the budget, and are refused
// (TestAPreorderIsReadThroughItsRank).
var PlantRankUnread bool

// PlantRankUnlicensed reads every pure comparator over ℤ through a rank, its
// laws unproven: a comparator claiming only antisymmetry then has transitivity
// it was never promised (TestAPreorderIsReadThroughItsRank).
var PlantRankUnlicensed bool

// valueBinders is, for each of a schema's binders, whether it is of the element
// sort: the binder itself an argument of a function symbol's application in
// the schema's body (ADR 0178). With no symbols, or under PlantOneSort, every
// binder is the index sort, as before.
func (r *refiner) valueBinders(sc schema) []bool {
	out := make([]bool, len(sc.sets))
	if len(r.syms) == 0 || PlantOneSort {
		return out
	}
	marks := make([]*core.Term, len(sc.sets))
	for i := range marks {
		marks[i] = core.Name(fmt.Sprintf("#σ%d", i))
	}
	var walk func(t *core.Term)
	walk = func(t *core.Term) {
		if t == nil || t.Kind != core.KApp {
			return
		}
		if len(t.Kids) > 2 && r.isRead(t) {
			for _, a := range t.Kids[1:] {
				for i, m := range marks {
					if a.Kind == core.KName && a.Name == m.Name {
						out[i] = true
					}
				}
			}
		}
		for _, k := range t.Kids {
			walk(k)
		}
	}
	walk(sc.body(marks))
	return out
}

// PlantOneSort instantiates every schema over one set, every read's index and
// every symbol's argument, as the first build did: the sorted copy is then
// refused (TestASortedCopysFaults).
var PlantOneSort bool

// conditionalLetsHold decides a sequent with the definitions of the names it mentions
// that are conditionals, x ≐ (c ? a : b), among its hypotheses: 𝒪's let clause, whose
// equation the translation unfolds only where the definition is linear. A name a
// clamp, a minimum or a maximum defines was else a constant of no value under ⇒.
func (r *refiner) conditionalLetsHold(pr *prepare, s sequent, f *facts) bool {
	if PlantConditionalLetsUnread || PlantSymbolLetsUnread { // a conditional over a symbol is both
		return false
	}
	eqs := r.letEquations(append(append([]*core.Term(nil), s.hyps...), s.goal), func(d *core.Term) bool {
		for core.IsRequireWhere(d) {
			d = d.Kids[3]
		}
		if d.Kind != core.KApp || d.Op().Kind != core.KName {
			return false
		}
		p, known := r.tgt.Prims[d.Op().Name]
		return known && p.Kind == "cond" && len(d.Args()) == 3
	})
	if len(eqs) == 0 {
		return false
	}
	return r.groundHolds(pr, sequent{hyps: append(append([]*core.Term(nil), s.hyps...), eqs...), goal: s.goal}, f, false, false)
}

// PlantConditionalLetsUnread leaves a name a conditional defines unconstrained in a
// formula (TestAClaimReadsAConditionalsName).
var PlantConditionalLetsUnread bool

// symbolLets are the equations x = v of the let-bound names the terms mention,
// transitively, whose definition applies a function symbol (ADR 0178).
func (r *refiner) symbolLets(ts []*core.Term) []*core.Term {
	return r.letEquations(ts, r.appliesSymbol)
}

// letEquations are the equations x = v of the let-bound names the terms mention,
// transitively, whose definition is one of those read.
func (r *refiner) letEquations(ts []*core.Term, read func(*core.Term) bool) []*core.Term {
	var out []*core.Term
	seen := map[string]bool{}
	var visit func(t *core.Term)
	visit = func(t *core.Term) {
		if t == nil || len(out) > 64 {
			return
		}
		if t.Kind == core.KName {
			if d, ok := r.letDefs[t.Name]; ok && !seen[t.Name] {
				seen[t.Name] = true
				if read(d) {
					out = append(out, core.App(core.Name("="), t, d))
				}
				visit(d)
			}
			return
		}
		for _, k := range t.Kids {
			visit(k)
		}
	}
	for _, t := range ts {
		visit(t)
	}
	return out
}

// appliesSymbol is whether t applies a function symbol, a pure arrow's
// parameter, outside any binder.
func (r *refiner) appliesSymbol(t *core.Term) bool {
	if t == nil || t.Kind != core.KApp {
		return false
	}
	if len(t.Kids) > 2 && r.isRead(t) {
		return true
	}
	for _, k := range t.Kids {
		if r.appliesSymbol(k) {
			return true
		}
	}
	return false
}

// PlantSymbolLetsUnread leaves a let over a function symbol's application
// unfolded only where linear, as before: max3's m is then unconstrained and
// its `ensure` refused (TestAComparatorIsAPureArrow).
var PlantSymbolLetsUnread bool

// PlantUninterpretedOpaque reads an application of a function parameter to two
// or more arguments as an atom of its text, as before: no congruence over it
// and no schema instantiated at its arguments, so a comparator's laws prove
// nothing (TestAComparatorsLawsAreInstantiated).
var PlantUninterpretedOpaque bool

// PlantZeroFillUnread leaves a zero-filled buffer's read an unknown, the store
// chain's base case dropped: `invariant b[0] == 0` over `array { 0 : _ ∈ 0..3 }`
// is refused on entry (TestALoopsInvariantIsHoaresRule).
var PlantZeroFillUnread bool

// PlantStoreReadOpaque reads a store's read as an unknown, as before: the
// squares' invariant is not kept at its `again` (TestABuffersInvariantIsItsVersionAtTheHead).
var PlantStoreReadOpaque bool

// PlantProductsNotCongruent omits the congruence of a product of variables: the
// squares' invariant is not kept where j = i (TestABuffersInvariantIsItsVersionAtTheHead).
var PlantProductsNotCongruent bool

// products are t's products of two non-constant factors, not under a binder.
func products(t *core.Term) []*core.Term {
	var out []*core.Term
	var walk func(u *core.Term)
	walk = func(u *core.Term) {
		if u == nil || u.Kind != core.KApp {
			return
		}
		if len(u.Kids) == 3 && u.Kids[0].Kind == core.KName && u.Kids[0].Name == "*" &&
			u.Kids[1].Kind != core.KInt && u.Kids[2].Kind != core.KInt && !hasBoundIndex(u) {
			out = append(out, u)
		}
		for _, k := range u.Kids {
			walk(k)
		}
	}
	walk(t)
	return out
}

// hasBoundIndex reports a de Bruijn index in t: a term under a binder not yet
// opened, which no instance is.
func hasBoundIndex(t *core.Term) bool {
	if t.Kind == core.KBound {
		return true
	}
	for _, k := range t.Kids {
		if hasBoundIndex(k) {
			return true
		}
	}
	return false
}

func mentionsRead(r *refiner, t *core.Term) bool {
	found := false
	var walk func(u *core.Term)
	walk = func(u *core.Term) {
		if u == nil || found {
			return
		}
		if u.Kind == core.KApp && u.Kids[0].Kind == core.KName && r.isRead(u) {
			found = true
			return
		}
		for _, k := range u.Kids {
			walk(k)
		}
	}
	walk(t)
	return found
}

// literalReads rewrites a literal table read at an unknown index into the
// choice among its elements: ((array v₀ … vₙ₋₁) e) is if e = 0 then v₀ … else
// vₙ₋₁, the index's domain an obligation elsewhere (the read's own).
func (r *refiner) literalReads(t *core.Term) *core.Term {
	if t == nil || t.Kind != core.KApp {
		return t
	}
	kids := make([]*core.Term, len(t.Kids))
	for i, k := range t.Kids {
		kids[i] = r.literalReads(k)
	}
	out := &core.Term{Kind: t.Kind, Kids: kids}
	// a name bound to a literal table is that literal, x ≐ e (refine's letDefs)
	if len(kids) == 2 && kids[0].Kind == core.KName {
		if d, ok := r.letDefs[kids[0].Name]; ok && d.Kind == core.KApp && len(d.Kids) >= 2 && d.Kids[0].Kind == core.KName &&
			isOp(d.Kids[0].Name, "array") {
			kids = []*core.Term{d, kids[1]}
		}
	}
	// at a constant index inside it, the element itself (β-tab)
	if len(kids) == 2 && kids[0].Kind == core.KApp && len(kids[0].Kids) >= 2 && kids[0].Kids[0].Kind == core.KName &&
		isOp(kids[0].Kids[0].Name, "array") && kids[1].Kind == core.KInt && kids[1].Int >= 0 && kids[1].Int < int64(len(kids[0].Kids)-1) {
		return kids[0].Kids[1+kids[1].Int]
	}
	if len(kids) == 2 && kids[0].Kind == core.KApp && len(kids[0].Kids) >= 2 && kids[0].Kids[0].Kind == core.KName &&
		isOp(kids[0].Kids[0].Name, "array") && kids[1].Kind != core.KInt {
		elems := kids[0].Kids[1:]
		chain := elems[len(elems)-1]
		for j := len(elems) - 2; j >= 0; j-- {
			chain = core.App(core.Name("if"), core.App(core.Name("="), kids[1], core.Int(int64(j))), elems[j], chain)
		}
		return chain
	}
	return out
}

// small reports a fact whose constants are within ±2⁴⁰. A fact past that is a
// word's bound on a value (an element of Array(Int), ±2⁶³), which these
// sequents never need, and whose products overflow the Omega test's int64
// arithmetic, so the answer was Unknown: left out of Γ, which only weakens it,
// soundly.
func small(l *linear) bool {
	const lim = 1 << 40
	if l.konst > lim || l.konst < -lim {
		return false
	}
	for _, c := range l.coef {
		if c > lim || c < -lim {
			return false
		}
	}
	return true
}

// sortedTerms are a set of terms by their printed forms, so the witnesses are
// tried in an order that is a function of the program.
func sortedTerms(m map[string]*core.Term) []*core.Term {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]*core.Term, len(keys))
	for i, k := range keys {
		out[i] = m[k]
	}
	return out
}

// PlantStoreNoWitness looks for an ∃ goal's witness nowhere a table was stored (TestTinyRetroPadsTitle).
var PlantStoreNoWitness bool
