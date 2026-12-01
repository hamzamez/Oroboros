package ir

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"oroboros/core"
	"oroboros/emit"
)

// RANGE OBLIGATIONS, DISCHARGED BY THE IR'S FACTS (ADR 0028, refinements.md
// §6b, the interval route of emit.DischargeRequires).
//
// A range mark `(#req d p τ a)` is the value ⟦a⟧, with the obligation
// ⟦a⟧ ∈ ⟦τ⟧: an argument inlined into d's parameter p, declared τ. Lowering is
// transparent to the mark and records the values a became. The interval
// domain's facts are sound over-approximations of those values, so
//
//	fact(v) ⊆ [lo, hi] for every v the argument became   ⇒   ⟦a⟧ ∈ ⟦τ⟧
//
// Checking against [lo, hi] is sound above the word too: ADR 0029's ⟦τ⟧ there
// is the least set a sign and a bit length decide, which contains [lo, hi].
// A mark with no recorded value, or one numbering dropped, decides nothing.
//
// DischargeRanges returns t with every discharged range mark replaced by its
// argument, and every other by what the refinement route still has to show:
// an obligation on [lo, hi] is the two half-lines lo ≤ a and a ≤ hi, and an end
// the facts establish is dropped from the residual `where`, so the two routes
// prove it together (0 ≤ Rem64(…) from the facts, Rem64(…) ≤ 10¹⁸ − 1 from
// Rem64's `ensures`). The sets are emit.DecideRange's, one definition for
// every route. A residual that cannot
// be lowered yet (a table of products, before FlattenProducts) has nothing
// decided: that is sound, the refinement route still sees every mark.
//
// AND ITS REASON IS RETURNED, NOT SWALLOWED (the harness, plan item 7): the
// route is a partial function, T → T ⊎ E, and when it is undefined the
// refinement layer is asked alone. If that layer then refuses, the refusal
// names an obligation the IR might have proven, and the cause, the residual
// that did not lower, was lost: it misled oswin-2026-11-15's diagnosis twice.
// So the error comes back with the residual, for a refusal to carry.
func DischargeRanges(tg *emit.Target, sig *core.Sig, t *core.Term) (*core.Term, error) {
	out, _, err := decideMarks(tg, sig, t)
	if PlantRangeRouteSilent {
		err = nil
	}
	if len(out) == 0 {
		return t, err
	}
	return replaceMarks(t, out), err
}

// PlantRangeRouteSilent swallows the route's lowering error again: the
// refusal that follows names the obligation alone.
var PlantRangeRouteSilent bool

// RangeVerdict is one range mark's verdict, for gen's -report-requires.
type RangeVerdict struct {
	Def, Param, Type, Arg, Got string
	Proven                     bool
}

// MeasureRanges reports the verdict DischargeRanges reaches on each range mark,
// and changes nothing.
func MeasureRanges(tg *emit.Target, sig *core.Sig, t *core.Term) []RangeVerdict {
	_, vs, _ := decideMarks(tg, sig, t)
	return vs
}

// decideMarks is the decision of DischargeRanges: each decided mark's
// replacement, and each mark's verdict.
func decideMarks(tg *emit.Target, sig *core.Sig, t *core.Term) (map[*core.Term]*core.Term, []RangeVerdict, error) {
	// A BORROWING BODY yields its lent buffers' versions, then the declared
	// result (lentSig): lowered against the result alone it failed, and every
	// range mark of such a definition fell to the refinement layer, which knew
	// none of the IR's facts (ADR 0113).
	if sig != nil {
		sig, _ = lentSig(sig)
	}
	f, err := Lower(tg, "require", sig, t, Options{Elements: true})
	if err != nil {
		// THE ELEMENT CLAIMS ON THE FLATTENED RESIDUAL: a store of a product
		// lowers only after FlattenProducts, which ir.Entry runs after the
		// marks are decided. A mark is logic, carried through flattening as
		// it is, so its claim is decided there and handed back to the mark it
		// came from; the other marks fall to the logic, as before.
		return marksFlattened(tg, sig, t), nil, fmt.Errorf("the residual does not lower: %v", err)
	}
	return decideLowered(tg, f)
}

// decideLowered decides the marks of a residual that lowered.
func decideLowered(tg *emit.Target, f *Func) (map[*core.Term]*core.Term, []RangeVerdict, error) {
	if len(f.marks) == 0 && len(f.elemMarks) == 0 {
		return nil, nil, nil
	}
	// A mark's argument computed from numbers of N is decided on their
	// numerators' facts, as the pipeline will hold them (numbers.go).
	// The pass's own obligations are not decided here: Entry decides them, and
	// one unproven must not take every other mark's decision with it.
	nums, dbl, _, err := selectBoth(tg, f, false)
	if err != nil {
		return nil, nil, fmt.Errorf("its numbers' representations: %v", err)
	}
	fs := analyse(tg, f)
	var reals *dfacts
	out := map[*core.Term]*core.Term{}
	var verdicts []RangeVerdict
	// AN ELEMENT CLAIM (emit.ElementsOf, the book's finding 135): ∀ k ∈
	// 0..len(a) − 1 : lo <= a(k) <= hi holds when every value a became has an
	// element interval inside [lo, hi], since each element lies in its table's
	// (array smashing: el over-approximates every element). Proven, the mark
	// is its body; unproven, it stays for the logic.
	for m := range provenElements(f, fs) {
		out[m] = m.Kids[3]
	}
	for m, vs := range f.marks {
		if len(vs) == 0 || m.Kids[3].Kind != core.KStr {
			continue
		}
		// x ∈ F64 ∩ [lo, hi] (ADR 0086): each value it became inside [lo, hi],
		// on the doubles' intervals. Unproven, the mark stays.
		if b, isF64 := f64Bounds(m.Kids[3].Str); isF64 {
			if reals == nil {
				reals = dbl.facts()
			}
			proven := reals != nil
			got := rvBot
			for _, v := range vs {
				if reals != nil {
					got = got.join(reals.get(v))
				}
				if reals == nil || !reals.get(v).within(b) {
					proven = false
				}
			}
			if proven {
				out[m] = m.Kids[4]
			}
			verdicts = append(verdicts, RangeVerdict{Def: m.Kids[1].Str, Param: m.Kids[2].Str, Type: m.Kids[3].Str,
				Arg: m.Kids[4].String(), Got: got.String(), Proven: proven})
			continue
		}
		x, known := argumentFact(fs, vs)
		if !known {
			continue
		}
		// x ∈ fixed(d, lo..hi) (ADR 0188): each value it became has a denominator
		// that divides d, so x·d is an integer, and a numerator inside the grid's
		// ends at its own. Unproven, the mark stays, and nothing else decides one.
		if d, lo, hi, isDec := core.GridRange(m.Kids[3].Str); isDec {
			proven := true
			for _, v := range vs {
				p := bigOne
				if nums != nil && nums.den[v] != nil {
					p = nums.den[v]
				}
				l, okl := fromBig(new(big.Int).Mul(lo, p))
				h, okh := fromBig(new(big.Int).Mul(hi, p))
				if !divides(p, d) || !okl || !okh || !fs[v].v.within(l, h) {
					proven = false
				}
			}
			if proven {
				out[m] = m.Kids[4]
			}
			verdicts = append(verdicts, RangeVerdict{Def: m.Kids[1].Str, Param: m.Kids[2].Str, Type: m.Kids[3].Str,
				Arg: m.Kids[4].String(), Got: termShow(x), Proven: proven})
			continue
		}
		proven, residual := decideMark(tg, m, x)
		if proven {
			out[m] = m.Kids[4]
		} else {
			out[m] = residual
		}
		verdicts = append(verdicts, RangeVerdict{Def: m.Kids[1].Str, Param: m.Kids[2].Str, Type: m.Kids[3].Str,
			Arg: m.Kids[4].String(), Got: termShow(x), Proven: proven})
	}
	return out, verdicts, nil
}

// replaceMarks replaces each decided mark: a proven one by its argument, and
// one proven only in part by the residual the refinement route must show.
// Marks inside a replacement are decided too.
func replaceMarks(t *core.Term, out map[*core.Term]*core.Term) *core.Term {
	if t == nil {
		return nil
	}
	if r, ok := out[t]; ok {
		if core.IsRequireWhere(t) {
			return replaceMarks(r, out) // an element claim, decided: its body
		}
		if r == t.Kids[4] {
			return replaceMarks(r, out)
		}
		// the residual carries the argument as its last kid: decide inside it
		c := *r
		c.Kids = append([]*core.Term(nil), r.Kids...)
		c.Kids[len(c.Kids)-1] = replaceMarks(r.Kids[len(r.Kids)-1], out)
		return &c
	}
	if len(t.Kids) == 0 {
		return t
	}
	var kids []*core.Term
	for i, k := range t.Kids {
		nk := replaceMarks(k, out)
		if nk != k && kids == nil {
			kids = append([]*core.Term(nil), t.Kids...)
		}
		if kids != nil {
			kids[i] = nk
		}
	}
	if kids == nil {
		return t
	}
	c := *t
	c.Kids = kids
	return &c
}

// argumentFact is what the facts say of a mark's argument: the join over every
// value it became, since the obligation is on each. A value numbering dropped
// makes it unknown.
func argumentFact(fs []fact, vs []V) (iv, bool) {
	x := ivBot
	for _, v := range vs {
		if v < 0 || int(v) >= len(fs) {
			return iv{}, false
		}
		x = joinIV(x, fs[v].v)
	}
	return x, true
}

// provenElements are f's element claims every value of whose table has an
// element interval inside the claim's ends.
func provenElements(f *Func, fs []fact) map[*core.Term]bool {
	out := map[*core.Term]bool{}
	for m, vs := range f.elemMarks {
		_, lo, hi, ok := emit.ElementsOf(m.Kids[2])
		if _, l, h, hoisted := core.HoistedRange(m); !ok && hoisted && len(vs) > 0 {
			if x, known := argumentFact(fs, vs); known && withinEnds(x, l, h) {
				out[m] = true
			}
			continue
		}
		if !ok {
			_, lo, hi, ok = emit.ElementsRead(m.Kids[2])
		}
		if !ok || len(vs) == 0 {
			continue
		}
		proven := true
		for _, v := range vs {
			if v < 0 || int(v) >= len(fs) || !fs[v].hasEl || !elemWithin(fs[v].el, lo, hi) {
				proven = false
				break
			}
		}
		if proven {
			out[m] = true
		}
	}
	return out
}

// marksFlattened decides t's marks on FlattenProducts(t), an isomorphic term: each mark of t is given its number in its label, the
// flattened term carries it wherever flattening puts it, once or more, and the mark is proven where every one of its copies is. nil
// where flattening changes nothing, fails, or does not lower. An element claim and a range alike: a range proven is its argument, and
// one proven in part stays whole.
func marksFlattened(tg *emit.Target, sig *core.Sig, t *core.Term) map[*core.Term]*core.Term {
	if PlantElementsUnflattened {
		return nil
	}
	var orig []*core.Term
	// a rule at a host's argument is its extension here as it is emitted (ADR 0176)
	numbered := numberMarks(t, &orig)
	whole := numbered
	if !PlantClaimRuleLeft {
		whole = emit.MaterializeHostArgs(tg, numbered)
	}
	fl, fsig, k, err := emit.FlattenProducts(tg, sig, whole)
	if err != nil || k == 0 && whole == numbered {
		return nil
	}
	if fsig != nil {
		fsig, _ = lentSig(fsig)
	}
	f, err := Lower(tg, "require", fsig, fl, Options{Elements: true})
	if err != nil {
		return nil
	}
	decided, _, err := decideLowered(tg, f)
	if err != nil {
		return nil
	}
	copies, proven := make([]int, len(orig)), make([]int, len(orig))
	var count func(m *core.Term)
	count = func(m *core.Term) {
		if m == nil {
			return
		}
		if n, where := markNumber(m); n >= 0 && n < len(orig) {
			copies[n]++
			if d := decided[m]; d != nil && (where || d == m.Kids[4]) {
				proven[n]++
			}
		}
		for _, k := range m.Kids {
			count(k)
		}
	}
	count(fl)
	out := map[*core.Term]*core.Term{}
	for i, m := range orig {
		if copies[i] > 0 && copies[i] == proven[i] {
			out[m] = m.Kids[len(m.Kids)-1]
		}
	}
	return out
}

// numberMarks is t with each mark the IR may decide numbered, in its where-mark's label or its range's parameter, and the marks.
func numberMarks(t *core.Term, out *[]*core.Term) *core.Term {
	if t == nil || len(t.Kids) == 0 {
		return t
	}
	c := *t
	c.Kids = append([]*core.Term(nil), t.Kids...)
	at := 0
	switch {
	case core.IsRequire(t) && !PlantRangesUnflattened:
		at = 2
	case core.IsRequireWhere(t) && !core.IsProvenFact(t) && t.Kids[1].Kind == core.KStr:
		_, _, _, elems := emit.ElementsOf(t.Kids[2])
		if _, _, _, hoisted := core.HoistedRange(t); elems || readsElements(t) || hoisted && !PlantRangesUnflattened {
			at = 1
		}
	}
	if at > 0 && c.Kids[at].Kind == core.KStr {
		c.Kids[at] = core.Str(fmt.Sprintf("%s%d\x00%s", markTag, len(*out), c.Kids[at].Str))
		*out = append(*out, t)
	}
	for i, k := range c.Kids {
		if i != at || at == 0 {
			c.Kids[i] = numberMarks(k, out)
		}
	}
	return &c
}

// markTag begins a numbered mark's label, a byte no program writes.
const markTag = "\x00mark "

// markNumber is the number numberMarks gave m, and whether m is a where-mark; -1 none.
func markNumber(m *core.Term) (int, bool) {
	at := 0
	switch {
	case core.IsRequire(m):
		at = 2
	case core.IsRequireWhere(m):
		at = 1
	}
	if at == 0 || m.Kids[at].Kind != core.KStr {
		return -1, false
	}
	s, ok := strings.CutPrefix(m.Kids[at].Str, markTag)
	if !ok {
		return -1, false
	}
	num, _, _ := strings.Cut(s, "\x00")
	n, err := strconv.Atoi(num)
	if err != nil {
		return -1, false
	}
	return n, at == 1
}

// PlantRangesUnflattened decides no range on a flattened residual: an entry of a literal table of tuples, read at a host's parameter, is
// refused (TestTinyRetroPadsMenus).
var PlantRangesUnflattened bool

// PlantElementsUnflattened decides no element claim on a flattened residual:
// TestATablesSetIsOwedAtACall must see a table of pairs' program refuse a
// host-filled buffer's claim again.
var PlantElementsUnflattened bool

// elemWithin says an element interval lies in [lo, hi], each nil end open.
func elemWithin(x iv, lo, hi *big.Int) bool {
	if x.bot {
		return true // a table with no element: the universal is vacuous
	}
	if lo != nil && (x.nlo || x.lo.big().Cmp(lo) < 0) {
		return false
	}
	if hi != nil && (x.phi || x.hi.big().Cmp(hi) > 0) {
		return false
	}
	return true
}

// PlantElementsByIROff decides no element claim on the IR: the logic alone
// then refuses a correct program whose table only the IR's facts bound
// (TestATablesSetIsOwedAtACall).
var PlantElementsByIROff bool

// decideMark is the obligation ⟦a⟧ ∈ ⟦τ⟧ on the argument's fact x, by the
// shared definition of the sets (emit.DecideRange). An infinite end of x is
// passed as open, never as the number canonical form leaves under it.
func decideMark(tg *emit.Target, m *core.Term, x iv) (bool, *core.Term) {
	var lo, hi *big.Int
	if !x.bot && !x.nlo {
		lo = x.lo.big()
	}
	if !x.bot && !x.phi {
		hi = x.hi.big()
	}
	return emit.DecideRange(tg, m.Kids[3].Str, lo, hi, x.bot, m.Kids[1].Str, m.Kids[2].Str, m.Kids[4])
}

// readsElements says a where-mark's condition is one a table's element interval proves.
func readsElements(m *core.Term) bool {
	_, _, _, ok := emit.ElementsRead(m.Kids[2])
	return ok
}
