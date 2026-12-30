package ir

import (
	"fmt"
	"math/big"
	"slices"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/presburger"
)

// WHAT IS KNOWN WHERE A CLAIM DOES NOT FOLLOW (the book's finding 312; hamza, 2026-12-08: "agree"): a refusal says the facts the
// decision set against the goal, in the program's names and notation, those connected to the goal's variables through the facts
// (the component a linear proof could combine: `i < len(t)` brings `0 <= i`, `i <= n`, `n <= len(t)`), the nearest first, at most
// eight, and how many it left out. A fact is a linear atom of the last attempt's hypotheses each of whose variables has a name in
// the program: a value's binder or the application it computes, a table's length `len(t)`; a fact of no such variables (a
// table's element, a symbol, an invariant's candidate) joins the component and is not said.

// knownMax is how many facts a refusal says.
const knownMax = 8

// PlantKnownUnsaid says no `known:` line, as the evaluator's refusals had none (TestARefusalSaysWhatIsKnown).
var PlantKnownUnsaid bool

// PlantNameOfTwo says what is known of either value that has a name, a loop's variable at this round and at the next, beside the values of one: `lo < hi` beside `lo = 3, hi = 3` (TestAFalseClaimIsRunFirst).
var PlantNameOfTwo bool

// PlantKnownUnfiltered says every fact of the last attempt, connected to the goal or not (TestARefusalSaysWhatIsKnown).
var PlantKnownUnfiltered bool

// known is the `known:` line for the hypotheses hs of an attempt that failed, hs[0] the negated goal: "" where nothing is said.
func (x *prover) known(hs []*presburger.Formula) string {
	x.saidVars = nil
	if len(hs) < 2 {
		return ""
	}
	// the facts by their distance from the goal's variables, breadth first over shared variables
	dist := map[int]int{}
	reached := map[string]bool{}
	for _, v := range x.symbols(hs[0]) {
		reached[v] = true
	}
	for d := 1; ; d++ {
		grew := false
		var add []string
		for i := 1; i < len(hs); i++ {
			if _, ok := dist[i]; ok {
				continue
			}
			touches := PlantKnownUnfiltered
			for _, v := range x.symbols(hs[i]) {
				touches = touches || reached[v]
			}
			if touches {
				dist[i] = d
				grew = true
				for _, v := range x.symbols(hs[i]) {
					add = append(add, v)
				}
			}
		}
		for _, v := range add {
			reached[v] = true
		}
		if !grew {
			break
		}
	}
	idx := make([]int, 0, len(dist))
	for i := range dist {
		idx = append(idx, i)
	}
	sort.Slice(idx, func(a, b int) bool {
		if dist[idx[a]] != dist[idx[b]] {
			return dist[idx[a]] < dist[idx[b]]
		}
		return idx[a] < idx[b]
	})
	type saying struct {
		s string
		f *presburger.Formula
	}
	var says []saying
	seen := map[string]bool{}
	for _, i := range idx {
		if s := x.sayFact(hs[i]); s != "" && !seen[s] {
			seen[s] = true
			says = append(says, saying{s, hs[i]})
		}
	}
	// A FACT ANOTHER FACT GIVES IS NOT SAID (the book's finding 316): `i <= 13` beside `i <= 11`, `9 < len(t)` beside `10 == len(t)`. The line has eight places, and a bound
	// the analysis widened on its way took three of them. PlantKnownImplied says each.
	var said []string
	var saidF []*presburger.Formula
	for i, a := range says {
		given := false
		for j, b := range says {
			given = given || i != j && !PlantKnownImplied && implied(b.f, a.f) && !(implied(a.f, b.f) && i < j)
		}
		if !given {
			said = append(said, a.s)
			saidF = append(saidF, a.f)
		}
	}
	if len(said) == 0 {
		return ""
	}
	// the variables of the facts it chose, those it counts in "(and N more)" among them, whose values the `false at:` line
	// may give (falseAt): a grid's height, in `len(grid) == height * width`, is the ninth fact and what the values mean
	x.saidVars = map[string]bool{}
	for _, a := range saidF {
		for _, v := range x.symbols(a) {
			x.saidVars[v] = true
		}
	}
	out := strings.Join(said[:min(len(said), knownMax)], ", ")
	if len(said) > knownMax {
		out += fmt.Sprintf(" (and %d more)", len(said)-knownMax)
	}
	return out
}

// VALUES WHERE IT IS FALSE (plan item 5; refusal-model-2026-12-17): where the quick decision finds a model of the last attempt's
// hypotheses, the negated goal first, its values satisfy every fact the `known:` line says and falsify the goal. They are said in
// the program's names, the goal's own first, at most eight, and only of what the refusal says: THE MODEL PROJECTED onto the
// goal's variables and those of the facts the `known:` line gives (the book's finding 328: `w = 2`, a run width inside the
// library's sort that neither line names, was said beside `len(t) = 2`). The others are quantified away: values of them exist,
// which is all the line claims. PlantFalseAtUnprojected says every named variable of the model. A model of the facts is a model of what the prover knows, which
// over-approximates the program (a loop's summary, a product's envelope), so the values are a counterexample to the argument,
// not always an execution; the line says so by its place, after what is known. PlantInstanceWithoutGoal models the facts
// alone, whose values need not falsify anything (TestARefusalSaysWhereItIsFalse).
func (x *prover) falseAt(hs []*presburger.Formula) string {
	if len(hs) < 2 || PlantInstanceUnsaid || x.ctx == nil {
		return ""
	}
	asked := hs
	if PlantInstanceWithoutGoal {
		asked = hs[1:]
	}
	// at what a question of the prover's costs (QuickChoices), and not of many hypotheses, as the prover asks those (proveWith):
	// unbounded, the sieve's planted refusals took its test from 40 s to 213 s
	if len(asked) > 300 {
		return ""
	}
	ints, _ := x.ctx.Model(asked, QuickChoices)
	for range productTries {
		cuts := x.productsAt(asked, ints)
		if len(cuts) == 0 {
			break
		}
		asked = append(asked[:len(asked):len(asked)], cuts...)
		ints, _ = x.ctx.Model(asked, QuickChoices)
	}
	if ints == nil || len(x.productsAt(asked, ints)) > 0 {
		return ""
	}
	type value struct {
		name string
		v    *big.Int
		goal bool
		text bool
	}
	goal := map[string]bool{}
	for _, v := range x.symbols(hs[0]) {
		goal[v] = true
	}
	// A NAME IS SAID ONCE, the goal's own variables first, the rest in a fixed order (a binder and its π-renaming on an arm are two
	// variables of one name, which the facts equate)
	names := make([]string, 0, len(ints))
	for v := range ints {
		names = append(names, v)
	}
	sort.Slice(names, func(a, b int) bool {
		if goal[names[a]] != goal[names[b]] {
			return goal[names[a]]
		}
		return names[a] < names[b]
	})
	seen := map[string]bool{}
	var vs []value
	for v := range goal { // a double's value here is at the grid's last place, and none a program writes
		if x.ofReal(presburger.Var(v)) {
			return ""
		}
	}
	for _, v := range names {
		if !goal[v] && !x.saidVars[v] && !PlantFalseAtUnprojected {
			continue
		}
		n := x.varName(v)
		if n == "" || seen[n] {
			continue
		}
		seen[n] = true
		vs = append(vs, value{n, ints[v], goal[v], x.textVar(v)})
	}
	sort.Slice(vs, func(a, b int) bool {
		if vs[a].goal != vs[b].goal {
			return vs[a].goal
		}
		return vs[a].name < vs[b].name
	})
	var out []string
	for i, v := range vs {
		if i == knownMax {
			break
		}
		say := v.v.String()
		if v.text {
			say = x.writtenAs(v.v)
		}
		out = append(out, fmt.Sprintf("%s = %s", v.name, say))
	}
	line := strings.Join(out, ", ")
	if of := x.anyValueOf(goal); line != "" && len(of) > 0 && !PlantFalseAtSymbolUnsaid {
		line += ", for all that is known of " + strings.Join(of, " and ")
	}
	return line
}

// productTries is how many times a model whose products are wrong is asked for again.
const productTries = 12

// productsAt is what a model has wrong of the products in hyps, each said right at the model's point. A product is a symbol to the procedures, known by its ends, so `h * (20 - h) <= 99` was refused with "false at: h = 11", where 11 · 9 is 99
// (found by writing the compiler's book, 2026-12-30). What is said is a · b at the a and the b the model has, and of a square its two tangents there too (curved), which leave one point where values alone go through them all. PlantModelsProductBelieved.
func (x *prover) productsAt(hyps []*presburger.Formula, ints map[string]*big.Int) (cuts []*presburger.Formula) {
	if ints == nil || PlantModelsProductBelieved {
		return nil
	}
	at := func(l presburger.Lin) *big.Int {
		n := new(big.Int).Set(presburger.KOf(l))
		for _, t := range l.Terms() {
			v := ints[t.X]
			if v == nil {
				return nil
			}
			n.Add(n, new(big.Int).Mul(t.C.Big(), v))
		}
		return n
	}
	var names []string
	seen := map[string]bool{}
	for _, h := range hyps {
		for n := range h.Free() {
			if p := x.vars[n]; !seen[n] && p != nil && p.of2 != nil {
				names = append(names, n)
			}
			seen[n] = true
		}
	}
	sort.Strings(names)
	for _, n := range names {
		p := x.vars[n]
		a, b, l := at(p.of2[0]), at(p.of2[1]), ints[n]
		if a == nil || b == nil || l == nil {
			continue
		}
		ab := new(big.Int).Mul(a, b)
		if l.Cmp(ab) == 0 {
			continue
		}
		is := func(l presburger.Lin, k *big.Int) *presburger.Formula {
			return presburger.EqF(l.Add(presburger.ConstBig(k), -1))
		}
		cuts = append(cuts, presburger.Implies(presburger.And(is(p.of2[0], a), is(p.of2[1], b)), is(presburger.Var(n), ab)))
		if p.root != nil {
			cuts = append(cuts, tangent(n, *p.root, a), tangent(n, *p.root, new(big.Int).Sub(a, big.NewInt(1))))
		}
	}
	return cuts
}

// tangent says of the square n of root that it is not below the line through its values at t and t + 1: n − (2t + 1)·root + t·(t + 1) ≥ 0.
func tangent(n string, root presburger.Lin, t *big.Int) *presburger.Formula {
	next := new(big.Int).Add(t, big.NewInt(1))
	return presburger.Ge(presburger.Var(n).Plus(root, presburger.ZBig(new(big.Int).Neg(new(big.Int).Add(t, next)))).Add(presburger.ConstBig(new(big.Int).Mul(t, next)), 1))
}

// itsVar is what is known of the variable l is, where it is one and nothing else.
func (x *prover) itsVar(l presburger.Lin) *pvar {
	if ts := l.Terms(); len(ts) == 1 && l.String() == presburger.Var(ts[0].X).String() {
		return x.vars[ts[0].X]
	}
	return nil
}

// PlantModelsProductBelieved says a model's values whatever it has for a product of them, as before (TestAFalseAtMultiplies).
var PlantModelsProductBelieved bool

// anyValueOf are the functions of the logic whose values the goal reads. The model gives each what nothing known forbids, and not what it is, so a claim that is true at the values said is false in the model: `first(t, k) + rest(t, k, …) ==
// sumto(t, len(t))` was refused with "false at: k = 0", where it holds (the book's finding 395).
func (x *prover) anyValueOf(goal map[string]bool) (of []string) {
	for v := range goal {
		s, ok := x.syms[v]
		if name, _, _ := strings.Cut(s.f, ofItsTable()); ok && name != "" && name[0] != '#' && name != core.ElemsName {
			name, _, _ = strings.Cut(name, "⟨") // without the function it was made for
			if name = core.ShowName(name); !slices.Contains(of, name) {
				of = append(of, name)
			}
		}
		// WHAT A LOOP GIVES IS ANY VALUE TOO, within what its invariants say: `ensure 2 * r == n * (n - 1)` of a loop that sums was refused with "false at: n = 2", where it holds. What has a name is said with its value.
		if p := x.vars[v]; p != nil && p.v >= 0 && x.varName(v) == "" && !PlantLoopsGiftUnsaid {
			if d := x.def[x.rep(p.v)]; d != nil && d.Op == OLoop && !slices.Contains(of, loopsGift) {
				of = append(of, loopsGift)
			}
		}
	}
	sort.Strings(of)
	return of
}

const loopsGift = "what the loop gives"

// PlantLoopsGiftUnsaid says the values alone where a loop's result is free (TestARefusalSaysWhoseValueIsFree).
var PlantLoopsGiftUnsaid bool

// PlantFalseAtSymbolUnsaid says the values alone, as before (TestARefusalSaysWhoseValueIsFree).
var PlantFalseAtSymbolUnsaid bool

// PlantInstanceWithoutGoal, PlantInstanceUnsaid, PlantFalseAtUnprojected: falseAt's.
var PlantInstanceWithoutGoal, PlantInstanceUnsaid, PlantFalseAtUnprojected bool

// PlantKnownImplied says a fact though another said gives it (TestARefusalSaysNoFactTwice).
var PlantKnownImplied bool

// PlantKnownCompilersName says a fact of a value the compiler named (the same test).
var PlantKnownCompilersName bool

// implied is whether the linear atom g gives f by itself: the same terms at a constant no larger, or an equation of them.
func implied(g, f *presburger.Formula) bool {
	gt, gk := lowest(g)
	ft, fk := lowest(f)
	same := func(sign int64) bool {
		if len(gt) != len(ft) {
			return false
		}
		for v, c := range gt {
			if ft[v].Cmp(c.Mul(presburger.ZOf(sign))) != 0 {
				return false
			}
		}
		return true
	}
	switch {
	case f.Kind == presburger.FEq:
		return g.Kind == presburger.FEq && (same(1) && gk.Cmp(fk) == 0 || same(-1) && gk.Cmp(new(big.Int).Neg(fk)) == 0)
	case same(1): // T + gk >= 0, or = 0, gives T + fk >= 0 where fk >= gk
		return fk.Cmp(gk) >= 0
	case g.Kind == presburger.FEq && same(-1): // -T' + gk = 0 for f's T', so T' = gk and T' + fk >= 0 where fk >= -gk
		return new(big.Int).Add(fk, gk).Sign() >= 0
	}
	return false
}

// lowest is a linear atom's terms in lowest terms with its constant, an inequality's taken down to an integer's.
func lowest(f *presburger.Formula) (map[string]presburger.Z, *big.Int) {
	k := new(big.Int).Set(presburger.KOf(f.T))
	var d presburger.Z
	for _, xc := range f.T.Terms() {
		c := xc.C
		d = presburger.Gcd(d, c)
	}
	out := map[string]presburger.Z{}
	for _, xc := range f.T.Terms() {
		v, c := xc.X, xc.C
		if !c.Zero() {
			out[v] = c.Over(d)
		}
	}
	if d.Cmp(presburger.ZOf(1)) > 0 {
		q, r := new(big.Int).DivMod(k, d.Big(), new(big.Int)) // floor, d > 0
		if f.Kind == presburger.FGe || r.Sign() == 0 {
			return out, q
		}
		for v, c := range out { // an equation no integers satisfy stays as it was
			out[v] = c.Mul(d)
		}
	}
	return out, k
}

// sayFact is a linear atom in the program's notation, "" where it is no linear atom or a variable of it has no name.
func (x *prover) sayFact(f *presburger.Formula) (said string) {
	if f.Kind != presburger.FGe && f.Kind != presburger.FEq {
		return ""
	}
	type term struct {
		name string
		c    presburger.Z
	}
	if x.ofReal(f.T) { // of doubles: said at its own unit, where it is one a program writes
		g, strict, ok := offGrid(f)
		if !ok {
			return ""
		}
		f = g
		if strict {
			defer func() { said = strings.Replace(said, " <= ", " < ", 1) }()
		}
	}
	var pos, neg []term
	for _, xc := range f.T.Terms() {
		v, c := xc.X, xc.C
		if c.Zero() {
			continue
		}
		n := x.varName(v)
		if n == "" {
			return ""
		}
		if c.Sign() > 0 {
			pos = append(pos, term{n, c})
		} else {
			neg = append(neg, term{n, c.Neg()})
		}
	}
	if len(pos)+len(neg) == 0 {
		return ""
	}
	// A REPRESENTATION'S BOUND IS NO FACT OF THE PROGRAM: a value's bound at the target's word, or at the unsigned word's end, says
	// how it is held; a length's 0 <= len(t) is every table's
	if f.Kind == presburger.FGe && len(pos)+len(neg) == 1 && !PlantKnownUnfiltered {
		k := presburger.KOf(f.T)
		u := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 64), big.NewInt(1))
		if len(pos) == 1 && pos[0].c.Is1() && (k.Sign() == 0 && strings.HasPrefix(pos[0].name, "len(") ||
			k.Cmp(big.NewInt(-x.tg.Word.Lo)) == 0) ||
			len(neg) == 1 && neg[0].c.Is1() && (k.Cmp(big.NewInt(x.tg.Word.Hi)) == 0 || k.Cmp(u) == 0) {
			return ""
		}
	}
	if len(pos)+len(neg) == 1 && f.Kind == presburger.FEq && x.textVar(f.T.Terms()[0].X) { // a text and one written out
		n := new(big.Int).Set(presburger.KOf(f.T))
		if len(pos) == 1 {
			n.Neg(n)
		}
		return append(pos, neg...)[0].name + " == " + x.writtenAs(n)
	}
	byName := func(ts []term) { sort.Slice(ts, func(a, b int) bool { return ts[a].name < ts[b].name }) }
	byName(pos)
	byName(neg)
	k := new(big.Int).Set(presburger.KOf(f.T))
	side := func(ts []term, c *big.Int) string {
		var parts []string
		for _, t := range ts {
			if t.c.Is1() {
				parts = append(parts, t.name)
			} else {
				parts = append(parts, fmt.Sprintf("%s * %s", t.c, t.name))
			}
		}
		if c.Sign() > 0 || len(parts) == 0 {
			parts = append(parts, c.String())
		}
		return strings.Join(parts, " + ")
	}
	zero := new(big.Int)
	if f.Kind == presburger.FEq { // P + k = N
		l, r := new(big.Int), new(big.Int)
		if k.Sign() > 0 {
			r.Set(k)
		} else {
			l.Neg(k)
		}
		return side(neg, l) + " == " + side(pos, r)
	}
	// P − N + k ≥ 0: N < P + k + 1, said N < P where k = −1, N + (−k − 1) < P where k < −1, N <= P + k where k ≥ 0
	if k.Sign() < 0 {
		l := new(big.Int).Sub(new(big.Int).Neg(k), big.NewInt(1))
		return side(neg, l) + " < " + side(pos, zero)
	}
	return side(neg, zero) + " <= " + side(pos, k)
}

// varName is a variable of the arithmetic in the program's names, "" where it has none.
func (x *prover) varName(v string) string {
	if x.shownVars == nil {
		x.shownVars = map[string]string{}
	}
	if n, ok := x.shownVars[v]; ok {
		return n
	}
	n := ""
	var id int
	if _, err := fmt.Sscanf(v, "v%d", &id); err == nil && fmt.Sprintf("v%d", id) == v {
		n = x.sourceName(V(id))
		if is, two := x.owns[n]; two && is != x.rootOf(V(id)) && !slices.Contains(x.f.Params, x.rootOf(V(id))) && !PlantNameOfTwo {
			n = ""
		}
	} else if _, err := fmt.Sscanf(v, "n%d", &id); err == nil && fmt.Sprintf("n%d", id) == v {
		if t := x.sourceName(V(id)); t != "" {
			n = "len(" + t + ")"
		}
	}
	x.shownVars[v] = n
	return n
}

// rootOf is what v renames, through every π and ascription.
func (x *prover) rootOf(v V) V {
	if x.piOf == nil {
		x.sourceName(v) // reads them
	}
	for i := 0; i < 64; i++ {
		if of, ok := x.piOf[v]; ok {
			v = of
		} else if s := x.def[v]; s != nil && s.Op == OThe && len(s.Args) == 1 {
			v = s.Args[0]
		} else {
			break
		}
	}
	return v
}

// sourceName is a value in the program's names: its binder (a parameter's, a loop variable's), or the application it computes,
// through a π to what it renames; "" where it has neither.
func (x *prover) sourceName(v V) string {
	if x.binders == nil {
		x.binders, x.piOf = map[V]string{}, map[V]V{}
		for i, p := range x.f.Params {
			if i < len(x.f.ParamNames) && x.f.ParamNames[i] != "" {
				x.binders[p] = x.f.ParamNames[i]
			}
		}
		x.f.Walk(func(r *Region) {
			for i, p := range r.Params {
				if i < len(r.Binders) && r.Binders[i] != "" {
					x.binders[p] = r.Binders[i]
				}
			}
			for _, pi := range r.Pis {
				x.piOf[pi.V] = pi.Of
			}
			for i := range r.Stmts {
				if s := &r.Stmts[i]; s.Binder != "" && len(s.Res) > 0 {
					x.binders[s.Res[0]] = s.Binder
				}
			}
		})
	}
	for i := 0; i < 64; i++ {
		if n := x.binders[v]; n != "" && (!strings.Contains(n, "#") || PlantKnownCompilersName) { // a name the compiler made is none of the program's (finding 315)
			return core.ShowName(n)
		}
		if s := x.def[v]; s != nil && s.Src != nil {
			if t := core.ShowTerm(s.Src); t != "" && !strings.Contains(t, "…") && !strings.Contains(t, "#") {
				return t
			}
		}
		of, ok := x.piOf[v]
		if !ok {
			return ""
		}
		v = of
	}
	return ""
}
