package emit

import (
	"fmt"
	"sort"
	"strings"

	"oroboros/core"
)

// FACTS ABOUT A TABLE'S CONTENTS — F-D₁, spec/theories.md §7.11, array-facts.md.
//
// An F-D₁ fact about a table t is `∀s. 0 ≤ s < len t → φ(t[s], x̄)`, with φ a
// conjunction of linear inequalities over the element and frame terms. It is
// represented as φ itself, a term over the placeholder `#e` standing for the
// element, and kept in facts.content under the table's name.
//
// CONSUMING ONE IS INSTANTIATION (Theorem D): at a read `(t i)` whose domain
// obligation is PROVEN, φ[#e := (t i)] holds. A read whose bound is only
// propagated gives nothing — an undefined read has no value to state a fact of.
//
// ESTABLISHING ONE IS INDUCTION ON A LINEAR BUFFER'S STORE CHAIN (Theorems S and
// S′). ADR 0018 makes every write a `set` on the buffer's current version, so a
// table is the zero fill acted on by a word of stores, and a property the zero
// fill satisfies and every store preserves holds of every slot: the invariant of a
// monoid action. The one judgement below decides it structurally:
//
//	holds(t, F, C) — which φ ∈ C hold of every slot of the table-valued term t
//
// and a loop threading buffers runs Houdini over candidate φ exactly as
// loopInvariants does over scalar templates.

// elemVar is the placeholder an F-D₁ fact uses for the element.
const elemVar = "#e"

// instance is φ with the element replaced by a term.
func instance(phi, elem *core.Term) *core.Term {
	return core.Rename2(phi, map[string]*core.Term{elemVar: elem})
}

// readFacts is the φ that hold of the value a read `(t i)` produces: the facts
// about t whose component the index is proven to lie in (component.go), and only
// when the read is proven in range.
func (r *refiner) readFacts(read *core.Term, f *facts) []*core.Term {
	if read == nil || read.Kind != core.KApp || len(read.Args()) != 1 || read.Op().Kind != core.KName {
		return nil
	}
	tab := read.Op()
	phis := f.content[tab.Name]
	if len(phis) == 0 {
		return nil
	}
	idx := read.Args()[0]
	lo := core.App(core.Name("<="), &core.Term{Kind: core.KInt}, idx)
	hi := core.App(core.Name("<"), idx, core.App(core.Name("len"), tab))
	for _, want := range []*core.Term{lo, hi} {
		if goals, ok := f.oblig(want); ok && allEntailed(f, goals) {
			continue
		}
		budget := splitBudget
		if !r.provedBySplit(want, f, &budget) {
			return nil
		}
	}
	res := r.residueOf(idx, f)
	var out []*core.Term
	for _, fact := range phis {
		if k, phi, isRec := splitRec(fact); isRec {
			if inst, sibs := r.recInstance(tab, idx, res, k, phi, f); inst != nil {
				out = append(out, inst)
				// EACH SIBLING'S OWN FACTS: component j's, at the read of component
				// j, proven in range by recInstance. They mention no #e.
				for j, sib := range sibs {
					if sib == nil {
						continue
					}
					for _, other := range phis {
						if _, _, isRec := splitRec(other); isRec {
							continue
						}
						if kk, cc, phi := splitFact(other); kk == 1 || (kk == k && cc == int64(j)) {
							out = append(out, instance(phi, sib))
						}
					}
				}
			}
			continue
		}
		k, c, phi := splitFact(fact)
		if decided, in := res.decides(k, c); decided && in {
			out = append(out, phi)
		}
	}
	return out
}

// RECORD FACTS (refinements.md §5e). A table read at stride k is a table of
// records, Π_{s < k·n} V ≅ Π_{j < n} Vᵏ (component.go), and a record fact is
//
//	∀j. 0 ≤ j < n → φ(t[k·j], t[k·j + 1], …, t[k·j + k − 1], x̄)
//
// one universal over the records, φ linear over a record's components jointly
// and frame terms: Bradley, Manna and Sipma's array property fragment over the
// curried table, at a plain index. It is written `(#rec k φ)`, the components
// `#e0 … #e(k−1)`. Smashing one cell per component holds no relation between
// components; freq's spans need one, beg ≤ end.

// recFact writes φ over the k components of one record.
func recFact(k int64, phi *core.Term) *core.Term {
	return core.App(core.Name("#rec"), core.Int(k), phi)
}

// splitRec reads `(#rec k φ)`.
func splitRec(t *core.Term) (int64, *core.Term, bool) {
	if t != nil && t.Kind == core.KApp && t.Op().Kind == core.KName && t.Op().Name == "#rec" {
		if a := t.Args(); len(a) == 2 && a[0].Kind == core.KInt {
			return a[0].Int, a[1], true
		}
	}
	return 0, nil, false
}

// compVar names component j of a record in a record fact.
func compVar(j int64) string { return fmt.Sprintf("#e%d", j) }

// recInstance is Theorem D for a record fact at the read t[i]: with i ≡ c (mod k)
// decided, the read is component c of the record at i − c, and φ holds with
// component c the read itself (`#e`, which the caller instantiates) and every
// other component j the read t[i − c + j], an atom (refinements.md §5e). Each of
// those reads must be proven in range too: an undefined read has no value.
func (r *refiner) recInstance(tab, idx *core.Term, res residue, k int64, phi *core.Term, f *facts) (*core.Term, []*core.Term) {
	if k < 2 || (res.m != 0 && res.m%k != 0) {
		return nil, nil
	}
	c := mod64(res.r, k)
	sub := map[string]*core.Term{compVar(c): core.Name(elemVar)}
	sibs := make([]*core.Term, k)
	for j := int64(0); j < k; j++ {
		if j == c {
			continue
		}
		at := core.App(core.Name("+"), idx, core.Int(j-c))
		lo := core.App(core.Name("<="), &core.Term{Kind: core.KInt}, at)
		hi := core.App(core.Name("<"), at, core.App(core.Name("len"), tab))
		for _, want := range []*core.Term{lo, hi} {
			if goals, ok := f.oblig(want); ok && allEntailed(f, goals) {
				continue
			}
			budget := splitBudget
			if !plantSiblingFault && !r.provedBySplit(want, f, &budget) {
				return nil, nil
			}
		}
		sibs[j] = core.App(tab, at)
		sub[compVar(j)] = sibs[j]
	}
	return core.Rename2(phi, sub), sibs
}

// instantiateReads assumes, into f, the content facts of every proven read of
// a table with content facts in t, outside any λ, with the read itself for the
// element: a read is an atom (refinements.md §5e), so the instance is a fact
// about the very term the other facts name.
func (r *refiner) instantiateReads(f *facts, t *core.Term, depth int) {
	if t == nil || t.Kind != core.KApp || depth > 8 {
		return
	}
	if isContentRead(t, f) {
		for _, phi := range r.readFacts(t, f) {
			assume(f, instance(phi, t))
		}
	}
	for _, k := range t.Kids {
		r.instantiateReads(f, k, depth+1)
	}
}

// recStore is Theorem S for record facts: which `(#rec k φ)` among cands (all
// of the base's when cands is nil) hold of the store chain t. A run of k stores
// at k·j + 0 … k·j + k − 1, the same record j, writes that record whole, so φ
// holds of it iff φ holds of the k values stored, and every other record is the
// one below the run (McCarthy over the curried table). A store at one component
// c outside such a run leaves φ standing only if φ does not mention component c.
func (r *refiner) recStore(t *core.Term, f *facts, cands []*core.Term, depth int) []*core.Term {
	type store struct{ idx, val *core.Term }
	var run []store
	below := t
	for n := 0; n < 16; n++ {
		if below.Kind != core.KApp || below.Op().Kind != core.KName {
			break
		}
		p, known := r.tgt.Prims[below.Op().Name]
		if !known || p.Kind != "table-set" || len(below.Args()) != 3 {
			break
		}
		run = append(run, store{below.Args()[1], below.Args()[2]})
		below = below.Args()[0]
	}
	if len(run) == 0 {
		return nil
	}
	if cands == nil {
		for _, fact := range r.holds(below, f, nil, depth+1) {
			if _, _, isRec := splitRec(fact); isRec {
				cands = append(cands, fact)
			}
		}
	}
	var out []*core.Term
	for _, fact := range cands {
		k, phi, isRec := splitRec(fact)
		if !isRec || k < 2 {
			continue
		}
		// THE TOP k STORES AS ONE RECORD: residues 0 … k − 1, each index minus its
		// residue one linear form.
		if len(run) >= int(k) {
			var record *linear
			vals := make([]*core.Term, k)
			whole := true
			for _, st := range run[:k] {
				res := r.residueOf(st.idx, f)
				l, ok := f.lin(st.idx)
				if !ok || (res.m != 0 && res.m%k != 0) {
					whole = false
					break
				}
				c := mod64(res.r, k)
				if vals[c] != nil {
					whole = false
					break
				}
				vals[c] = st.val
				b := l.clone().addScaled(constant(c), -1)
				if record == nil {
					record = b
				} else if d := record.clone().addScaled(b, -1); d.bad || len(d.coef) != 0 || d.konst != 0 {
					whole = false
					break
				}
			}
			if whole {
				sub := map[string]*core.Term{}
				for j, v := range vals {
					sub[compVar(int64(j))] = v
				}
				budget := splitBudget
				if (plantRecStoreFault || r.provedBySplit(core.Rename2(phi, sub), f, &budget)) &&
					len(r.holds(dropStores(t, int(k)), f, []*core.Term{fact}, depth+1)) > 0 {
					out = append(out, fact)
				}
				continue
			}
		}
		// ONE COMPONENT STORED: φ stands if it does not read that component.
		res := r.residueOf(run[0].idx, f)
		if res.m != 0 && res.m%k != 0 {
			continue
		}
		if (plantRecComponentFault || !mentionsName(phi, compVar(mod64(res.r, k)))) &&
			len(r.holds(t.Args()[0], f, []*core.Term{fact}, depth+1)) > 0 {
			out = append(out, fact)
		}
	}
	return out
}

// Planted faults for TestRecordFacts (recfact_test.go), each a rule of
// refinements.md §5e disabled: the sibling reads' range, the record's values
// at a whole-record store, and a one-component store's effect on φ.
var plantSiblingFault, plantRecStoreFault, plantRecComponentFault = false, false, false

// storesWholeRecords reports whether body, outside any nested loop's own body,
// holds a run of k stores that writes one record of stride k whole.
func (r *refiner) storesWholeRecords(body *core.Term, k int64, f *facts) bool {
	found := false
	var walk func(t *core.Term, depth int)
	walk = func(t *core.Term, depth int) {
		if found || t == nil || depth > 64 {
			return
		}
		if t.Kind == core.KFn {
			walk(t.Body(), depth+1)
			return
		}
		if t.Kind != core.KApp {
			return
		}
		if r.isRecordRun(t, k, f) {
			found = true
			return
		}
		for _, c := range t.Kids {
			walk(c, depth+1)
		}
	}
	walk(body, 0)
	return found
}

// isRecordRun reports whether t's top k stores write one record whole: residues
// 0 … k − 1, each index minus its residue one linear form.
func (r *refiner) isRecordRun(t *core.Term, k int64, f *facts) bool {
	var record *linear
	seen := make([]bool, k)
	for n := int64(0); n < k; n++ {
		if t.Kind != core.KApp || t.Op().Kind != core.KName {
			return false
		}
		p, known := r.tgt.Prims[t.Op().Name]
		if !known || p.Kind != "table-set" || len(t.Args()) != 3 {
			return false
		}
		idx := t.Args()[1]
		res := r.residueOf(idx, f)
		l, ok := f.lin(idx)
		if !ok || (res.m != 0 && res.m%k != 0) {
			return false
		}
		c := mod64(res.r, k)
		if seen[c] {
			return false
		}
		seen[c] = true
		b := l.clone().addScaled(constant(c), -1)
		if record == nil {
			record = b
		} else if d := record.clone().addScaled(b, -1); d.bad || len(d.coef) != 0 || d.konst != 0 {
			return false
		}
		t = t.Args()[0]
	}
	return true
}

// dropStores is the store chain t with its top n stores removed.
func dropStores(t *core.Term, n int) *core.Term {
	for ; n > 0; n-- {
		t = t.Args()[0]
	}
	return t
}

// isContentRead reports whether t is a read of a table with content facts, which
// makes it an alien a goal or a guard names (provedBySplit, guard).
func isContentRead(t *core.Term, f *facts) bool {
	return f != nil && t != nil && t.Kind == core.KApp && len(t.Args()) == 1 &&
		t.Op().Kind == core.KName && len(f.content[t.Op().Name]) > 0
}

// holds is the judgement: which φ ∈ cands hold of every slot of table term t
// under facts f. Each case is a theorem of array-facts.md §4.
//
// A NIL cands means DISCOVER: every φ the term's own loops prove, with no
// candidate set imposed from outside. A table whose contents come entirely from
// the loop that builds it — a sort's output, bound by `let` before any content is
// in scope — has no candidates to be checked against, and its loop's invariants
// are exactly what is known of it.
func (r *refiner) holds(t *core.Term, f *facts, cands []*core.Term, depth int) []*core.Term {
	if t == nil || (cands != nil && len(cands) == 0) || depth > 12 {
		return nil
	}
	switch t.Kind {
	case core.KName:
		// A NAME: its proven content, or — for a buffer still being filled from
		// its zero fill — every candidate the zero satisfies when a slot exists.
		if have := f.content[t.Name]; len(have) > 0 {
			return intersectPhis(cands, have)
		}
		if f.zero[t.Name] && cands != nil {
			return r.zeroFill(t.Name, f, cands)
		}
		return nil
	case core.KApp:
	default:
		return nil
	}
	if t.Op().Kind != core.KName {
		return nil
	}
	args := t.Args()
	p, known := r.tgt.Prims[t.Op().Name]
	switch {
	case known && p.Kind == "table-set" && len(args) == 3:
		// McCARTHY'S AXIOMS: slot i now holds v, and every other slot is b's.
		// A store at an index whose residue proves it outside a fact's component
		// leaves that component untouched (component.go), so the fact survives
		// without being checked against the stored value. A RECORD fact is
		// decided by recStore, over the run of stores that writes a record whole.
		recC, plainC := splitRecCands(cands)
		var out []*core.Term
		if cands == nil || len(recC) > 0 {
			out = append(out, r.recStore(t, f, recC, depth)...)
		}
		if cands != nil && len(plainC) == 0 {
			return out
		}
		base := r.holds(args[0], f, plainC, depth+1)
		res := r.residueOf(args[1], f)
		for _, fact := range base {
			if _, _, isRec := splitRec(fact); isRec {
				continue
			}
			k, c, phi := splitFact(fact)
			if decided, in := res.decides(k, c); decided && !in {
				out = append(out, fact)
				continue
			}
			budget := splitBudget
			if r.provedBySplit(instance(phi, args[2]), f, &budget) {
				out = append(out, fact)
			}
		}
		return out
	case known && p.Kind == "table-build" && len(args) == 2 && args[1].Kind == core.KFn && len(args[1].Params) == 1:
		// THEOREM S: the binder starts as the zero fill of length n.
		name := args[1].Params[0]
		inner := f.clone()
		if e, ok := f.lin(args[0]); ok {
			r.assumeLengthEq(inner, name, e)
		}
		inner.zero[name] = true
		return r.holds(args[1].Body(), inner, cands, depth+1)
	case known && p.Kind == "cond" && len(args) == 3:
		taken := f.clone()
		r.guard(taken, args[0], true)
		missed := f.clone()
		r.guard(missed, args[0], false)
		return intersectPhis(r.holds(args[1], taken, cands, depth+1), r.holds(args[2], missed, cands, depth+1))
	}
	if v, lam, isLet := asLet(r.tgt, t); isLet {
		inner := r.letInner(v, lam.Params[0], f)
		return r.holds(lam.Body(), inner, cands, depth+1)
	}
	if loopKinds[t.Op().Name] {
		return intersectPhis(cands, r.loopContent(t, f))
	}
	return nil
}

// zeroFill is Theorem S's base case: φ(0) under `len b ≥ 1`. An empty table
// satisfies every φ vacuously, and a non-empty one holds zeros until written.
func (r *refiner) zeroFill(name string, f *facts, cands []*core.Term) []*core.Term {
	g := f.clone()
	one := core.App(core.Name("<="), &core.Term{Kind: core.KInt, Int: 1}, core.App(core.Name("len"), core.Name(name)))
	assume(g, one)
	var out []*core.Term
	for _, fact := range cands {
		if k, phi, isRec := splitRec(fact); isRec {
			// Every component of every record is 0.
			sub := map[string]*core.Term{}
			for j := int64(0); j < k; j++ {
				sub[compVar(j)] = &core.Term{Kind: core.KInt}
			}
			budget := splitBudget
			if r.provedBySplit(core.Rename2(phi, sub), g, &budget) {
				out = append(out, fact)
			}
			continue
		}
		_, _, phi := splitFact(fact)
		budget := splitBudget
		if r.provedBySplit(instance(phi, &core.Term{Kind: core.KInt}), g, &budget) {
			out = append(out, fact)
		}
	}
	return out
}

// letInner is the facts inside `(let v (fn (x) …))`: what the refinement walk's
// own `let` rule would assume, plus x's content when v is a table.
func (r *refiner) letInner(v *core.Term, x string, f *facts) *facts {
	return r.letInnerAt(v, x, f, nil)
}

// letInnerAt is letInner where v was walked under at, facts f only adds to: what was
// proven of a loop in v under at holds under f.
func (r *refiner) letInnerAt(v *core.Term, x string, f, at *facts) *facts {
	inner := f.clone()
	if e, ok := f.lin(v); ok {
		inner.assumeEQ(x, e)
	} else {
		assumeBigOffset(inner, x, v)
	}
	r.assumeLength(inner, x, v)
	r.assumeMapSize(inner, x, v)
	r.assumeCellValue(inner, x, v)
	r.joinConditional(inner, x, v, f)
	r.summarizeLoopAt(inner, x, v, at)
	r.bindContent(inner, x, v, f)
	return inner
}

// assumeCellValue gives a cell's value its cell's set. A name bound to
// (#fresh "τ") is a reference to a cell of τ, and a host writes through it a
// value of τ, so (#deref r) is in τ (ADR 0048; a set is its C type's full
// range, ADR 0094): ReadFile's count, written through its DWORD*, is in
// 0..2^32-1. Only a fresh cell's set is read, the one `out τ` names; a
// reference to a copy, (#ref v), holds what the host wrote, typed by the
// parameter's set, which this does not assume.
func (r *refiner) assumeCellValue(inner *facts, x string, v *core.Term) {
	r.noteStructCall(x, v)
	r.assumeCResult(inner, x, v)
	r.assumeTableField(inner, x, v)
	if v == nil || v.Kind != core.KApp || len(v.Kids) != 2 || v.Op().Kind != core.KName {
		return
	}
	a := v.Kids[1]
	switch {
	case v.Op().Name == core.FreshName && a.Kind == core.KStr:
		if r.cellSets == nil {
			r.cellSets = map[string]string{}
		}
		r.cellSets[x] = r.tgt.UnfoldType("", a.Str)
	case v.Op().Name == core.DerefName && a.Kind == core.KName && !PlantCellValueUnbounded:
		// AN _Out_ RESULT IS ITS CELL'S VALUE (ADR 0131): the host's `ensure`
		// names the result, which the call's continuation binds to the fresh
		// cell, and the cell's only writer is the host, so its read is that
		// value: x ≐ c, ReadFile's got ≤ len(s) reaching the program's count
		// (handle-2026-11-20)
		if _, fresh := r.cellSets[a.Name]; fresh && !PlantOutEnsureUnread {
			inner.assumeEQ(x, variable(a.Name))
		}
		if r.cellNats[a.Name] {
			inner.assumeLE(constant(0).addScaled(variable(x), -1), fmt.Sprintf("0 <= %s (its cell's values are naturals)", x))
		}
		lo, hi, haveLo, haveHi := core.RangeBounds(r.cellSets[a.Name])
		if haveLo {
			inner.assumeLE(constant(lo).addScaled(variable(x), -1), fmt.Sprintf("%d <= %s (its cell's set)", lo, x))
		}
		if haveHi {
			inner.assumeLE(variable(x).addScaled(constant(hi), -1), fmt.Sprintf("%s <= %d (its cell's set)", x, hi))
		}
	}
}

// A TABLE FIELD COMES BACK WITH ITS LENGTH (ADR 0136 item 1). A struct's
// reference holds a table leaf as its copy, (alloc (table n f)) (core/outcell.go),
// and the host writes the bytes the field points to and no length: the length
// is the table's header, outside the struct, and the layout reads it back
// from there. So a leaf read after the call, (#deref r j), has the copy's
// length, len(x) = n, or len(x) = len(c) where the copy is let-bound to c.
func (r *refiner) assumeTableField(inner *facts, x string, v *core.Term) {
	if v == nil || v.Kind != core.KApp || len(v.Kids) < 2 || v.Op().Kind != core.KName {
		return
	}
	switch {
	case v.Op().Name == core.RefName && v.Kids[1].Kind == core.KStr && len(v.Kids) > 2:
		// only a struct's table leaves, each as written into the reference
		_, rec, ok := r.tgt.CStruct(v.Kids[1].Str)
		if !ok {
			return
		}
		ts := core.RecordLeafTypes(rec)
		leaves := make([]*core.Term, len(v.Kids)-2)
		for j, c := range v.Kids[2:] {
			if j < len(ts) && core.ArrayElem(ts[j]) != "" && !core.IsCStringList(ts[j]) {
				leaves[j] = c
			}
		}
		if r.structRefs == nil {
			r.structRefs, r.refTerms = map[string][]*core.Term{}, map[string]*core.Term{}
		}
		r.structRefs[x] = leaves
		r.refTerms[x] = v
	case v.Op().Name == core.FreshName && v.Kids[1].Kind == core.KStr && !PlantFreshStructEnsureUnread:
		// AN _Out_ STRUCT'S PROMISE is read at its leaves as an _Inout_'s is (ADR
		// 0200): what the call says of the code it writes into an NMHDR is what
		// the program reads there
		_, rec, ok := r.tgt.CStruct(v.Kids[1].Str)
		if !ok {
			return
		}
		if r.structRefs == nil {
			r.structRefs, r.refTerms = map[string][]*core.Term{}, map[string]*core.Term{}
		}
		r.structRefs[x] = make([]*core.Term, len(core.RecordLeafTypes(rec)))
		r.refTerms[x] = v
	case v.Op().Name == core.DerefName && len(v.Kids) == 3 && v.Kids[1].Kind == core.KName && v.Kids[2].Kind == core.KInt && !PlantTableFieldLengthLost:
		leaves := r.structRefs[v.Kids[1].Name]
		j := int(v.Kids[2].Int)
		if j < 0 || j >= len(leaves) {
			return
		}
		r.assumeStructEnsure(inner, x, v.Kids[1].Name, j)
		c := leaves[j]
		if c == nil {
			return // no table leaf
		}
		if c.Kind == core.KName {
			// the copy let-bound before the reference: its length is its name's
			if e, ok := inner.lin(core.App(core.Name("len"), c)); ok {
				inner.assumeEQ(lengthVar("len", core.Name(x)), e)
			}
			return
		}
		if c.Kind != core.KApp || len(c.Kids) != 2 || c.Op().Kind != core.KName || c.Op().Name != "alloc" {
			return
		}
		rule := c.Kids[1]
		if rule.Kind != core.KApp || len(rule.Kids) != 3 || rule.Op().Kind != core.KName || rule.Op().Name != "table" {
			return
		}
		n := rule.Kids[1]
		for n.Kind == core.KApp && len(n.Kids) == 5 && n.Op().Kind == core.KName && n.Op().Name == core.RequireName {
			n = n.Kids[4]
		}
		if e, ok := inner.lin(n); ok {
			inner.assumeEQ(lengthVar("len", core.Name(x)), e)
		}
	}
}

// assumeCResult gives x = F(…), F a C function whose result is a C integer,
// its type's whole value set (ADR 0126): a theorem of the prototype, checked
// against the SDK's (TestWin32DeclarationsAreTheirPrototypes), as a cell's set
// is the host's write. GetFileSize's low DWORD is so 0..2^32−1, which a
// segment of that length owes (examples/trp/file.oro). A pure operation's
// result is seeded where it is applied (seedResultSets).
func (r *refiner) assumeCResult(inner *facts, x string, v *core.Term) {
	if PlantCResultUnbounded || v == nil || v.Kind != core.KApp || v.Op().Kind != core.KName {
		return
	}
	p, ok := r.tgt.Prims[v.Op().Name]
	if !ok || p.CSym == "" || p.Pure || len(p.Results) != 0 {
		return
	}
	lo, hi, haveLo, haveHi := core.RangeBounds(r.tgt.UnfoldType("", p.Result))
	if haveLo {
		inner.assumeLE(constant(lo).addScaled(variable(x), -1), fmt.Sprintf("%d <= %s (its C result's set)", lo, x))
	}
	if haveHi {
		inner.assumeLE(variable(x).addScaled(constant(hi), -1), fmt.Sprintf("%s <= %d (its C result's set)", x, hi))
	}
}

// PlantCResultUnbounded gives a C function's result no set: GetFileSize's
// count is then not known to be a natural, and the load's segment is refused
// (TestTinyRetroPadLoadsAFile).
var PlantCResultUnbounded bool

// structCall is a host call a struct's reference was lent to: the primitive,
// the parameter the reference is, and the name its result is bound to.
type structCall struct {
	prim   Prim
	param  int
	result string
	args   []*core.Term
	// leaves are the names the program's reads of the struct after the call are
	// bound to, by path: a promise over several is assumed at the last of them
	leaves map[string]string
}

// PlantOneLeafPromise assumes a promise over one leaf alone, as before: GetMessageA's, of three, is then
// never assumed (TestAMessageIsDispatchedWhereItCameFrom).
var PlantOneLeafPromise bool

// PlantFreshStructEnsureUnread reads no host promise about a struct the call answers
// (TestAWindowProcedureReadsWhatItIsLent).
var PlantFreshStructEnsureUnread bool

// noteStructCall records x = F(…, ref, …), a host call with an `ensure` lent
// a struct's reference (ADR 0168): its promise is about the struct after the
// call, whose leaves are read later, each by its own binder.
func (r *refiner) noteStructCall(x string, v *core.Term) {
	if v == nil || v.Kind != core.KApp || v.Op().Kind != core.KName || r.structRefs == nil {
		return
	}
	p, ok := r.tgt.Prims[v.Op().Name]
	if !ok || p.Ensures == nil {
		return
	}
	for i, a := range v.Args() {
		if _, isRef := r.structRefs[a.Name]; a.Kind == core.KName && isRef && i < len(p.Names) && p.Names[i] != "" {
			if r.structCalls == nil {
				r.structCalls = map[string]structCall{}
			}
			r.structCalls[a.Name] = structCall{prim: p, param: i, result: x, args: v.Args(), leaves: map[string]string{}}
		}
	}
}

// assumeStructEnsure assumes, at x = (#deref ref j), the `ensure` of the host
// call ref was lent to, its projection of leaf j the binder x and its result
// the call's (ADR 0168): GetOpenFileNameA's r ≠ 0 ⇒ ∃ i : o.lpstrFile[i] = 0
// is then of the path the program reads. A promise naming a leaf not read
// here is not assumed: each projection must be a binder.
func (r *refiner) assumeStructEnsure(inner *facts, x, ref string, j int) {
	sc, ok := r.structCalls[ref]
	if !ok || PlantStructEnsureUnread {
		return
	}
	v := r.refTerms[ref]
	if v == nil || len(v.Kids) < 2 || v.Kids[1].Kind != core.KStr {
		return
	}
	_, rec, ok := r.tgt.CStruct(v.Kids[1].Str)
	if !ok {
		return
	}
	paths := core.RecordLeafPaths(rec)
	if j < 0 || j >= len(paths) {
		return
	}
	o := sc.prim.Names[sc.param]
	sub := map[string]*core.Term{core.ResultName: core.Name(sc.result)}
	sc.leaves[paths[j]] = x
	if PlantOneLeafPromise {
		sc.leaves = map[string]string{paths[j]: x}
	}
	for p, n := range sc.leaves {
		sub[o+"."+p] = core.Name(n)
	}
	for i, n := range sc.prim.Names {
		if n != "" && i != sc.param && i < len(sc.args) {
			sub[n] = sc.args[i]
		}
	}
	q := core.Rename2(sc.prim.Ensures, sub)
	unread := false
	var scan func(t *core.Term)
	scan = func(t *core.Term) {
		if t == nil {
			return
		}
		if t.Kind == core.KName && strings.HasPrefix(t.Name, o+".") {
			unread = true
		}
		for _, k := range t.Kids {
			scan(k)
		}
	}
	scan(q)
	if !unread {
		assume(inner, q)
	}
}

// PlantStructEnsureUnread assumes no host promise about a struct's leaf: the
// dialog's path is then not known to hold its NUL, and CreateFileA refuses it
// (TestABufferHoldingACStringIsOne).
var PlantStructEnsureUnread bool

// PlantTableFieldLengthLost forgets a table field's length at its read: the
// table read back from GetMenuItemInfoA is then of no known length, and its
// first byte is refused as an indexing that may leave it.
var PlantTableFieldLengthLost bool

// PlantCellValueUnbounded forgets a cell's set at its read, so readinto's
// count from ReadFile is unbounded below and its invariant 0 <= lo is lost.
var PlantCellValueUnbounded bool

// bindContent gives a let-bound name what is known of its value: the instances of
// a proven read of a table with content (Theorem D, stated about the binder, the
// name the fragment reads), or the contents of a table-valued term.
func (r *refiner) bindContent(inner *facts, x string, v *core.Term, f *facts) {
	// A READ UNDER `let`s is the read: `(let w (fn (y) (t i)))` has the value of
	// `(t i)` with y = w, so the binder's instances are taken there, with y renamed
	// fresh so no frame term of φ can be captured by it.
	at, read := f, v
	for n := 0; n < 4; n++ {
		w, lam, isLet := asLet(r.tgt, read)
		if !isLet {
			break
		}
		r.splitFresh++
		y := fmt.Sprintf("#b%d", r.splitFresh)
		at = r.letInner(w, y, at)
		read = lam.OpenWith([]*core.Term{core.Name(y)})
	}
	if isContentRead(read, at) {
		for _, phi := range r.readFacts(read, at) {
			assume(inner, instance(phi, core.Name(x)))
		}
		return
	}
	if !r.mayBeTable(v, f) {
		return
	}
	if got := r.holds(v, f, nil, 0); len(got) > 0 {
		inner.content[x] = got
	}
}

// mayBeTable is a cheap syntactic filter: whether t could be a table value at
// all, so a loop over scalars pays nothing for content analysis.
func (r *refiner) mayBeTable(t *core.Term, f *facts) bool {
	for n := 0; t != nil && n < 16; n++ {
		switch t.Kind {
		case core.KName:
			return len(f.content[t.Name]) > 0 || f.zero[t.Name]
		case core.KApp:
		default:
			return false
		}
		if t.Op().Kind != core.KName {
			return false
		}
		if p, known := r.tgt.Prims[t.Op().Name]; known {
			switch p.Kind {
			case "table-set", "table-build":
				return true
			case "cond":
				return r.mayBeTable(t.Args()[1], f) || r.mayBeTable(t.Args()[2], f)
			}
		}
		if _, lam, isLet := asLet(r.tgt, t); isLet {
			t = lam.Body()
			continue
		}
		if loopKinds[t.Op().Name] && len(t.Args()) > 1 {
			for _, z := range t.Args()[1:] {
				if r.mayBeTable(z, f) {
					return true
				}
			}
		}
		return false
	}
	return false
}

// loopContent is what the loop term's EXIT values hold, under its content
// invariants — the result summary (loopsum-2026-09-16) one index set over.
func (r *refiner) loopContent(loop *core.Term, f *facts) []*core.Term {
	args := loop.Args()
	if len(args) < 2 || args[0].Kind != core.KFn {
		return nil
	}
	lam := args[0]
	// ONLY A LOOP THIS REFINER HAS WALKED: its body facts, content invariants
	// included, are cached by `iterate`. Re-walking a loop to summarise it made the
	// whole emission sweep three times slower, and every caller either walks the
	// loop first (`let`) or checks after its walk has reached it (a back edge).
	body, ok := r.bodyFacts[bodyKey(r.tgt, lam, args[1:], f)]
	if !ok {
		return nil
	}
	cands := allContent(body)
	if len(cands) == 0 {
		return nil
	}
	var result []*core.Term
	first := true
	var walk func(t *core.Term, at *facts)
	walk = func(t *core.Term, at *facts) {
		if t.Kind == core.KApp && t.Op().Kind == core.KName {
			if p, known := r.tgt.Prims[t.Op().Name]; known && p.Kind == "cond" && len(t.Args()) == 3 {
				taken := at.clone()
				r.guard(taken, t.Args()[0], true)
				walk(t.Args()[1], taken)
				missed := at.clone()
				r.guard(missed, t.Args()[0], false)
				walk(t.Args()[2], missed)
				return
			}
		}
		if hasAgain(t) {
			return
		}
		got := r.holds(t, at, cands, 0)
		if first {
			result, first = got, false
		} else {
			result = intersectPhis(result, got)
		}
	}
	walk(lam.Body(), body)
	return result
}

// contentInvariants is Theorem S′ with Houdini: the content facts that are
// jointly inductive for the loop's table-valued variables.
//
// Candidates for a variable are φ over `#e`:
//
//	0 ≤ #e      #e < s,  #e ≤ s   for s a guard side naming no loop variable
//
// together with every content fact already in scope — a store copying a value out
// of another table carries that table's facts. Entry is `holds(init)`; a back edge
// keeps φ for variable k when `holds(again argument k)` does, under the facts at
// the edge with every surviving candidate assumed for every variable at once.
func (r *refiner) contentInvariants(lam *core.Term, inits []*core.Term, f, g *facts) {
	if r.probeDepth >= 3 || len(inits) < len(lam.Params) {
		return
	}
	params := lam.Params
	var templates []*core.Term
	seen := map[string]bool{}
	addT := func(phi *core.Term) {
		if k := phi.String(); !seen[k] {
			seen[k] = true
			templates = append(templates, phi)
		}
	}
	e := core.Name(elemVar)
	addT(core.App(core.Name("<="), &core.Term{Kind: core.KInt}, e))
	for _, sd := range r.guardSides(lam.Body()) {
		if mentionsAny(sd, params) {
			continue
		}
		addT(core.App(core.Name("<"), e, sd))
		addT(core.App(core.Name("<="), e, sd))
	}
	// COMPONENT CANDIDATES (component.go): each base template restricted to each
	// component of each stride the loop's stores use.
	base := append([]*core.Term(nil), templates...)
	for _, k := range r.strides(lam.Body(), f) {
		for c := int64(0); c < k; c++ {
			for _, phi := range base {
				addT(atFact(k, c, phi))
			}
		}
		// RECORD CANDIDATES (refinements.md §5e): an order between two components
		// of one record, offered only where the body writes a record whole, the
		// one store recStore can establish a record fact at; a loop that stores
		// one component at a time (tree's nodes) would only spend Houdini rounds
		// killing them.
		if r.storesWholeRecords(lam.Body(), k, f) {
			for a := int64(0); a < k; a++ {
				for b := int64(0); b < k; b++ {
					if a != b {
						addT(recFact(k, core.App(core.Name("<="), core.Name(compVar(a)), core.Name(compVar(b)))))
					}
				}
			}
		}
	}
	for _, phi := range allContent(f) {
		if !mentionsAny(phi, params) {
			addT(phi)
		}
	}
	cands := map[string][]*core.Term{}
	for i, n := range params {
		if !r.mayBeTable(inits[i], f) {
			continue
		}
		if got := r.holds(inits[i], f, templates, 0); len(got) > 0 {
			cands[n] = got
		}
	}
	if len(cands) == 0 {
		return
	}
	for round := 0; round <= len(templates)*len(params)+1; round++ {
		h := g.clone()
		for n, phis := range cands {
			h.content[n] = phis
		}
		bound := map[string]bool{}
		for k, v := range r.bound {
			bound[k] = v
		}
		dry := &refiner{tgt: r.tgt, bound: bound, pure: r.pure, probe: true, probeDepth: r.probeDepth + 1, memo: r.memo}
		changed := false
		next := map[string][]*core.Term{}
		for n, phis := range cands {
			next[n] = phis
		}
		// THE BACK EDGES ARE CHECKED AFTER THE WALK, not as it reaches them: an
		// argument that is a nested loop — the sort's pass, threading the same
		// buffer — has not been walked yet when its `again` is met, and its
		// contents are known only once it has.
		type edge struct {
			args []*core.Term
			at   *facts
		}
		var edges []edge
		dry.onAgain = func(args []*core.Term, at *facts) {
			edges = append(edges, edge{args, at})
		}
		if err := dry.clauses(lam.Body(), h); err != nil {
			return
		}
		for _, ed := range edges {
			for i, n := range params {
				phis := next[n]
				if len(phis) == 0 {
					continue
				}
				if i >= len(ed.args) {
					next[n], changed = nil, true
					continue
				}
				kept := dry.holds(ed.args[i], ed.at, phis, 0)
				if len(kept) != len(phis) {
					next[n], changed = kept, true
				}
			}
		}
		if !changed {
			for n, phis := range cands {
				g.content[n] = phis
			}
			return
		}
		cands = map[string][]*core.Term{}
		for n, phis := range next {
			if len(phis) > 0 {
				cands[n] = phis
			}
		}
		if len(cands) == 0 {
			return
		}
	}
}

// loopKey identifies a loop WALKED UNDER GIVEN FACTS, for the body-facts cache.
//
// Structural, not by pointer: `Body()` opens a lambda into fresh terms on every
// call, so the loop a summary looks for is never the pointer `iterate` walked.
// And the facts are part of the key, because a loop's invariants depend on what
// held on entry — the same text reached under different assumptions is a
// different loop for this purpose, and reusing its facts would be unsound.
// bodyKey keys a loop's HEAD facts, `bodyFacts`, by its back-edge skeleton: the
// loop with every exit's value erased (prodresult.go). The facts at a loop's head
// are invariants of the states it reaches there, and those come from its entry
// and its back edges; what an exit hands out plays no part. So loops that differ
// only in their exits reach the same states and may share them. That is what a
// tuple's projections are (ADR 0031 §3): the producer is walked once, and Pⱼ's
// loop, which is the same loop with its exits projected, finds its facts.
//
// Only head facts. A loop's SUMMARY is a fact about its value, which is exactly
// what differs between the projections, and keeps loopKey.
func bodyKey(tg *Target, lam *core.Term, inits []*core.Term, f *facts) string {
	if lam != nil && lam.Kind == core.KFn {
		lam = core.FnClosed(lam.Params, eraseExits(tg, lam.Closed()))
	}
	return loopKey(lam, inits, f)
}

func loopKey(lam *core.Term, inits []*core.Term, f *facts) string {
	// Each part length-prefixed, so the encoding is injective whatever the parts
	// contain — a string literal may hold any separator.
	part := func(s string) string { return fmt.Sprintf("%d:%s", len(s), s) }
	k := part(lam.String())
	for _, z := range inits {
		k += part(z.String())
	}
	return k + part(f.fingerprint())
}

// allContent is every content fact in scope, deduplicated, in a stable order.
func allContent(f *facts) []*core.Term {
	if f == nil {
		return nil
	}
	names := make([]string, 0, len(f.content))
	for n := range f.content {
		names = append(names, n)
	}
	sort.Strings(names)
	seen := map[string]bool{}
	var out []*core.Term
	for _, n := range names {
		for _, phi := range f.content[n] {
			if k := phi.String(); !seen[k] {
				seen[k] = true
				out = append(out, phi)
			}
		}
	}
	return out
}

// splitRecCands separates record facts from the rest; nil stays nil for both,
// which is holds' DISCOVER.
func splitRecCands(cands []*core.Term) (rec, plain []*core.Term) {
	if cands == nil {
		return nil, nil
	}
	rec, plain = []*core.Term{}, []*core.Term{}
	for _, c := range cands {
		if _, _, isRec := splitRec(c); isRec {
			rec = append(rec, c)
		} else {
			plain = append(plain, c)
		}
	}
	return rec, plain
}

// intersectPhis keeps the φ of a that also occur in b, compared by printed form.
// A nil a is the unrestricted set, so the result is b.
func intersectPhis(a, b []*core.Term) []*core.Term {
	if a == nil {
		return b
	}
	in := map[string]bool{}
	for _, phi := range b {
		in[phi.String()] = true
	}
	var out []*core.Term
	for _, phi := range a {
		if in[phi.String()] {
			out = append(out, phi)
		}
	}
	return out
}

func (f *facts) contentString() string {
	names := make([]string, 0, len(f.content))
	for n := range f.content {
		names = append(names, n)
	}
	sort.Strings(names)
	s := ""
	for _, n := range names {
		s += fmt.Sprintf("%s:%v ", n, f.content[n])
	}
	return s
}

// PlantOutEnsureUnread does not relate an _Out_ result's read to its cell, as
// first built: ReadFile's got ≤ len(s) then reaches no count, and the save
// program's b[0:got] is refused (TestAHandleIsAHostTypeAndItsFailureANiche).
var PlantOutEnsureUnread bool
