package eval

import (
	"math/big"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A MEMBER OF A FAMILY IS MADE WHERE IT IS CALLED (core/family.go; docs/setparam-research.md §3): `push(0..9, t, n, x)` calls push#[int 0 9], the definition push is at 0..9, made once for its sets.

// PlantFamilyUnmade calls the family itself, whose header names a set that is none (TestAHeaderNamesASetItIsGiven).
var PlantFamilyUnmade bool

// PlantMemberForgetsItsSet makes the member of the whole sort whatever set the call gives, so that `push(0..9, t, n, 12)` owes nothing (the same test).
var PlantMemberForgetsItsSet bool

// familyAt are a definition's parameters that are sets its header names.
func (p *Program) familyAt(name string) []int {
	at, ok := p.families[name]
	if !ok {
		if d := p.Defs[name]; d != nil && d.Kind == core.KFn && !PlantFamilyUnmade {
			if at = core.FamilyAt(p.Sigs[name], emit.TypeNames); len(at) > 0 && len(d.Params) != len(p.Sigs[name].Params) {
				at = nil
			}
		}
		if p.families == nil {
			p.families = map[string][]int{}
		}
		p.families[name] = at
	}
	return at
}

// familyCalled is the definition a call names, and how many arguments it writes. A function of the logic is called by its name (lemma.go), any other by its value.
func (e *ev) familyCalled(f Val) (name string, takes int) {
	switch f := f.(type) {
	case clo:
		if f.def != "" {
			return f.def, e.writtenArity(f)
		}
	case glob:
		if e.prog.logicKind(f.name) == "spec" {
			return f.name, e.p.Sigs[f.name].WrittenArity()
		}
	}
	return "", 0
}

// memberOf is what a call of a family calls, and with what, and whether f is one; f and as themselves where it is none.
func (e *ev) memberOf(f Val, as []Val) (Val, []Val, bool) {
	name, _ := e.familyCalled(f)
	if name == "" {
		return f, as, false
	}
	at := e.prog.familyAt(name)
	if len(at) == 0 {
		return f, as, false
	}
	sig := e.p.Sigs[name]
	if len(as) != len(sig.Params) {
		e.refuse("%s takes %d arguments, %s among them a set, and is given %d", core.ShowName(name), len(sig.Params), core.ShowName(sig.Params[at[0]].Name), len(as))
	}
	_, left := as[at[0]].(setGap)
	if left {
		as = e.leftOut(name, sig, at, as)
	}
	names, conds, conditioned := make([]string, 0, len(at)), map[int]Val{}, false
	for _, i := range at {
		s, phi, ok := e.conditioned(as[i])
		if !ok {
			e.refuse("%s's parameter %s is a set, which its header names, and it is given %s", core.ShowName(name), core.ShowName(sig.Params[i].Name), e.kindSaid(as[i]))
		}
		if PlantMemberForgetsItsSet {
			if _, _, isRange := core.IntRangeBig(s); isRange {
				s = "int"
			}
		}
		names, conds[i], conditioned = append(names, s), phi, conditioned || phi != nil
	}
	to, second, base := at, false, name
	if conditioned {
		name, to, second = e.secondOf(name, at)
	}
	n := e.makeMember(name, to, names)
	if second {
		n = e.byConsequence(base, at, names, n)
	}
	if left {
		if e.prog.atSort == nil {
			e.prog.atSort = map[string]string{}
		}
		e.prog.atSort[n] = strings.Join(names, ", ")
	}
	drop := map[int]bool{}
	for _, i := range at {
		drop[i] = true
	}
	var out []Val
	for i, a := range as {
		if !drop[i] {
			out = append(out, a)
		} else if second && conds[i] != nil {
			out = append(out, conds[i])
		} else if second {
			out = append(out, e.condOf(inEvery))
		}
	}
	if e.prog.logicKind(n) != "" { // named, and proven where it is used (lemma.go)
		return glob{n}, out, true
	}
	if e.prog.claimsOf(e.p.Sigs[n]) || e.prog.variantResult(e.p.Sigs[n]) {
		e.prog.claim(n) // as every definition's is, whoever calls it (Claims)
	}
	return e.global(n), out, true
}

// makeMember is the name of family f's member at the sets given, one to each of its parameters at `at`, made if it is not.
func (e *ev) makeMember(f string, at []int, given []string) string {
	n := core.AtSets(f, given)
	made := e.p.Defs[n] != nil
	if _, known := e.prog.madeAt[n]; known || made && PlantMemberForgottenAgain {
		return n
	}
	if !made {
		sets := map[string]string{}
		for k, i := range at {
			sets[e.p.Sigs[f].Params[i].Name] = given[k]
		}
		e.p.AddMember(f, n, at, sets, func(ty string) string { return emit.InPlaceOf(ty, sets) }, func(t *core.Term) *core.Term { return e.casesAt(f, t, emit.InPlaceOf) })
		if err := e.tg.HeaderSets(n, e.p.Sigs[n], e.prog.Resolved.Sums); err != nil {
			panic(refusal{msg: err.Error()})
		}
	}
	// a program compiled a second time (its bodies opened, its refusals asked for) has its members made and is a new Program, which is told of each as the first was
	if e.prog.madeAt == nil {
		e.prog.madeAt = map[string]madeAt{}
	}
	e.prog.madeAt[n] = madeAt{f, at, given}
	if e.prog.logicKind(n) == "spec" { // its equation defines a function, as every one's of the program is asked to (proveLogic)
		defer func() {
			// ONE THAT IS REFUSED IS NOT MADE: it may have been tried at texts for a proof at another set, and left among the program's it had the program refused for what it does not say. Whoever names it again asks again
			if x := recover(); x != nil {
				if !made {
					e.prog.forget(n)
				}
				panic(x)
			}
		}()
		e.prog.specFunction(n)
	}
	return n
}

// trial takes back what is made of the logic's from here on, where it is called.
func (p *Program) trial() func() {
	was := map[string]bool{}
	for m := range p.madeAt {
		was[m] = true
	}
	return func() {
		for m := range p.madeAt {
			if !was[m] && p.Logic[m] != "" {
				p.forget(m)
			}
		}
	}
}

// forget takes a member back.
func (p *Program) forget(n string) {
	if PlantRefusedMemberLeft {
		return
	}
	delete(p.Defs, n)
	delete(p.Sigs, n)
	delete(p.Written, n)
	delete(p.Logic, n)
	delete(p.madeAt, n)
}

// PlantRefusedMemberLeft leaves it among the program's, as before (TestAFunctionOfTheLogicIsAtTextsWhereItsBodyIs).
var PlantRefusedMemberLeft bool

// hasEquation is whether a function of the logic has an equation at sets: `if n <= 0 { x } else { f(S, x, n - 1) }` has at every set, and with 0 for x at one of numbers alone. PlantEquationAtAnySet.
func (p *Program) hasEquation(e *ev, f string, at []int, set []string) (is bool) {
	n := core.AtSets(f, set)
	if was, asked := p.equation[n]; asked {
		return was
	}
	defer func() {
		if x := recover(); x != nil {
			if _, ok := x.(refusal); !ok {
				panic(x)
			}
			is = false
		}
		if p.equation == nil {
			p.equation = map[string]bool{}
		}
		p.equation[n] = is
	}()
	if !PlantEquationAtAnySet {
		e.makeMember(f, at, set)
	}
	return true
}

// PlantEquationAtAnySet asks a function of the logic at texts whatever its body is (TestAFunctionOfTheLogicIsAtTextsWhereItsBodyIs).
var PlantEquationAtAnySet bool

// PlantMemberForgottenAgain tells a program compiled a second time nothing of the members made for the first, as before (TestADefinitionOverSetsIsAskedUncalled).
var PlantMemberForgottenAgain bool

// isMember is whether n is a family's at sets: asked its claims where it is called, or tried, and not as one of the program's.
func isMember(n string) bool { return strings.Contains(n, "#[") && strings.HasSuffix(n, "]") }

// madeAt is what a member is of: its family, and a set to each of its parameters at `at`.
type madeAt struct {
	of  string
	at  []int
	set []string
}

// A PROOF AT TEXTS IS A PROOF AT EVERY SORT (Reynolds 1983, Wadler 1989). What is written for any S does nothing with what is in S but hand it on and ask whether two are one, so all that a proof can use is that S has
// an equality. Texts are a sort of which the prover knows no more than that: an infinite one, into which any other goes one to one, and a claim that holds of any texts holds of what they stand for. So a member at a
// sort of rows, of which the logic has no one term, is proven by the member at texts. Its own body is staged at its own sort all the same, and one that adds two of them is refused there.
//
// AND OF INTEGERS, which have terms: one proof is every set's. What adds two elements is none at texts, and is proven at its own.
//
// AND OF A SET THAT IS LESS THAN ITS SORT, `record { a ∈ 0..9, b ∈ Int }`: what the body answers of S it was given of S, having no way to make one. But where a definition is given two sets of one sort, both are
// texts there, and one that answers T's element for S's is proven at texts and false at them, so it is asked at its own.

// free is the member at texts by which member n is proven, "" where n is proven at its own sets.
func (p *Program) free(n string) string {
	m, ok := p.madeAt[n]
	if !ok || PlantEachSortProven {
		return ""
	}
	of, at := m.of, m.at
	first, cond := core.OfCondition(m.of)
	if cond {
		if of, at = first, p.familyAt(first); PlantConditionProvenApart || len(at) != len(m.set) {
			return ""
		}
	}
	if p.asksOfASet(of) && !PlantAskedOfTexts {
		return ""
	}
	e := p.ev(&core.Sig{Result: "any", Unstated: true})
	set, other := append([]string(nil), m.set...), false
	for i, s := range set {
		if s == "string" && !cond {
			continue
		}
		w := p.asTexts(s)
		if w == "" || (cond || !endless(s)) && p.saysHowMany(of, at[i]) && !PlantFiniteSetFree {
			return ""
		}
		for j, t := range m.set {
			if (t != s || cond && i != j) && p.asTexts(t) == w && !PlantFreeProofOfRanges {
				return ""
			}
		}
		if s == "string" && !p.movesAlone(e, of, at, set, i) {
			return ""
		}
		set[i], other = "string", true
	}
	if !other || p.logicKind(of) == "spec" && !p.hasEquation(e, of, at, set) {
		return ""
	}
	if !PlantTriedIsOwed {
		known := len(p.Logic)
		m := e.makeMember(of, at, set)
		if len(p.Logic) > known && p.Logic[m] == "lemma" { // the program has none of that name so far; its own use of it is asked there
			if p.ForOthers == nil {
				p.ForOthers = map[string]bool{}
			}
			p.ForOthers[m] = true
		}
		return m
	}
	return e.makeMember(of, at, set)
}

// PlantTriedIsOwed asks of the program what the compiler tried at texts for a member's proof and did not find (TestAMemberTakesARecord).
var PlantTriedIsOwed bool

// AND OF A SET WITH A CONDITION, {x ∈ B : φ(x)}, which is a set as another is: the second definition (ADR 0319) is the first one of such a set, and is proven by the first at texts, for every φ. What is asked
// of a finite set is asked of it, since φ may leave few. Where B is texts itself, that proof is at the set's own sort, and a body that makes a text of its own, `t[0] ++ "a"`, passes it: so there the body is
// staged at integers as well, and one that means something at both only hands on what it is given (movesAlone).
//
// The heap over the places 0..n of a table was proven with φ in every step: its order is one among the numbers that have φ, and each instance of the order's laws asked φ of three elements. It took 36 s, or did not end.

// movesAlone is whether f's body has a meaning at integers too, in place of the texts of its set i.
func (p *Program) movesAlone(e *ev, f string, at []int, set []string, i int) bool {
	if PlantTextsOwnUnasked {
		return true
	}
	other := append([]string(nil), set...)
	other[i] = "int"
	m := e.makeMember(f, at, other)
	is, asked := p.staged[m]
	if !asked {
		is = p.stages(m)
		if p.staged == nil {
			p.staged = map[string]bool{}
		}
		p.staged[m] = is
	}
	return is
}

// stages is whether a definition's body has a meaning at its sets, whatever becomes of its claims.
func (p *Program) stages(name string) (is bool) {
	defer func() {
		if x := recover(); x != nil {
			if _, ok := x.(refusal); !ok {
				panic(x)
			}
			is = false
		}
	}()
	defer p.arrows(name)()
	defer p.led.apart()()
	defer p.proves(name)()
	_, err := p.stagedAtUnknowns(name)
	return err == nil
}

// PlantConditionProvenApart proves a second definition by itself, its condition in every step, as before (TestASecondDefinitionIsProvenByTheFirst).
var PlantConditionProvenApart bool

// PlantTextsOwnUnasked takes a body proven at texts for one that makes none of its own (TestASecondDefinitionIsProvenByTheFirst).
var PlantTextsOwnUnasked bool

// endless is whether a set has elements without end: it goes one to one with the texts then, both ways, and whatever is so of the one is so of the other.
func endless(s string) bool {
	ps := core.ProdTypes(s)
	if ps == nil {
		_, ps = core.RecordFields(s)
	}
	if ps == nil {
		return s == "string" || s == "int" || strings.HasPrefix(s, "int -inf ") || strings.HasPrefix(s, "int ") && strings.HasSuffix(s, " +inf")
	}
	return slices.ContainsFunc(ps, endless)
}

// saysHowMany is whether family f's proof may rest on how many elements its set parameter i has. A FINITE SET IS A PART OF THE TEXTS and no more: what is so of every text is so of it, and "some three are all different" is so
// of texts and not of `record { a ∈ Bool }`, nor is "of any three two are equal" ever so of texts, from which anything then follows. A body's run at a finite set is its run at the texts its elements stand for, so the claims
// that must carry over are those of its header, its `where` from the set to the texts and its `ensure` back, and the steps its caller is told of: every ∀ over the set where it is owed, and no other.
func (p *Program) saysHowMany(f string, i int) bool {
	sig, d := p.Sigs[f], p.Defs[f]
	if sig == nil || i >= len(sig.Params) || d == nil || d.Kind != core.KFn || i >= len(d.Params) {
		return true
	}
	s := sig.Params[i].Name
	given := map[string]bool{} // the functions of s's elements that answer a number
	for _, q := range sig.Params {
		switch {
		case q.Arrow != nil && !PlantFiniteLawUnread:
			doms, res, _ := core.ArrowParts(q.Arrow)
			ty := core.TypeTerm(res)
			if slices.Contains(emit.TypeNames(ty), s) || slices.ContainsFunc(doms, func(d *core.Term) bool { return !holdsParts(core.TypeTerm(d), s) }) {
				return true
			}
			given[q.Name] = ty == "int" || strings.HasPrefix(ty, "int ")
		case !holdsParts(q.Type, s):
			return true
		}
	}
	for _, c := range conjunctsOf(sig.Written) {
		if counts(c, s, -1) && !ofRepeated(c, s, given) {
			return true
		}
	}
	return counts(sig.Stated(), s, 1) || counts(d.Body(), d.Params[i], 1)
}

// PlantFiniteLawUnread takes a function that is given for one whose laws may say how many elements there are, as before (TestASecondDefinitionIsProvenByTheFirst).
var PlantFiniteLawUnread bool

// holdsParts is whether a set is made of the elements of s and of nothing else that turns on s: s, a table, a pair or a record of what is.
func holdsParts(ty, s string) bool {
	for strings.HasPrefix(ty, "array ") || strings.HasPrefix(ty, "buffer ") || strings.HasPrefix(ty, "cell ") { // a cell is one that is lent
		ty = ty[strings.IndexByte(ty, ' ')+1:]
	}
	if ty == s {
		return true
	}
	ps := core.ProdTypes(ty)
	if core.IsRecord(ty) {
		_, ps = core.RecordFields(ty)
	}
	if len(ps) > 0 {
		return !slices.ContainsFunc(ps, func(q string) bool { return !holdsParts(q, s) })
	}
	return !slices.Contains(strings.FieldsFunc(ty, func(r rune) bool { return strings.ContainsRune(" (),;:{}", r) }), s)
}

// conjunctsOf is t's conjuncts, φ && ψ being `if φ { ψ } else { false }`.
func conjunctsOf(t *core.Term) []*core.Term {
	if t == nil {
		return nil
	}
	if t.Kind == core.KApp && len(t.Kids) == 4 && t.Kids[0].Name == "if" && t.Kids[3].Kind == core.KBool && !t.Kids[3].IsTrue() {
		return append(conjunctsOf(t.Kids[1]), conjunctsOf(t.Kids[2])...)
	}
	return []*core.Term{t}
}

// A LAW THAT HOLDS OF A REPEATED ELEMENT SAYS NOTHING OF HOW MANY THERE ARE. Let c be a function of a finite set's elements with a law, ∀ u, v ∈ S : c(u, v) == -c(v, u). The texts are more than S has, and a proof at texts
// takes the law of all of them. Let each text that stands for no element of S be another copy of one that is, e: what c answers of it is what it answers of e, and the law holds of it because it holds of e, where the law
// says nothing by `==` of two elements. So there is such a c at texts, the one of S is a part of it, and what is proven of it is so of the part.
//
// Where S has no element there is none to be repeated, and a law false of every function would hold there: `∀ u ∈ S : c(u, u) != c(u, u)`, from which anything follows at texts. So it must hold of the function that is 0
// everywhere, which is one at texts; the law of a preorder does.

// ofRepeated is whether c is such a law: ∀ over s, of numbers the given functions answer alone, and so of the function 0.
func ofRepeated(c *core.Term, s string, given map[string]bool) bool {
	for c.Kind == core.KApp && len(c.Kids) == 3 && c.Kids[0].Name == core.ForallName && c.Kids[1].Kind == core.KName && c.Kids[1].Name == s && c.Kids[2].Kind == core.KFn {
		c = c.Kids[2].Body()
	}
	v, ok := atZero(c, given)
	return ok && (v.Sign() != 0 || PlantLawOfNoneTaken)
}

// PlantLawOfNoneTaken takes a law no function obeys for one that some function at texts does (TestASecondDefinitionIsProvenByTheFirst).
var PlantLawOfNoneTaken bool

// atZero is what a formula of closed numbers is where each given function answers 0, a truth value 1 or 0; false where it says anything else. An element alone is none of it, so `u == v` is not.
func atZero(t *core.Term, given map[string]bool) (*big.Int, bool) {
	truth := func(b bool) (*big.Int, bool) {
		if b {
			return big.NewInt(1), true
		}
		return new(big.Int), true
	}
	switch t.Kind {
	case core.KInt:
		return big.NewInt(t.Int), true
	case core.KBool:
		return truth(t.IsTrue())
	case core.KApp:
		if t.Kids[0].Kind != core.KName {
			return nil, false
		}
		if given[t.Kids[0].Name] {
			for _, k := range t.Kids[1:] {
				if k.Kind != core.KName {
					return nil, false
				}
			}
			return new(big.Int), true
		}
		var vs []*big.Int
		for _, k := range t.Kids[1:] {
			v, ok := atZero(k, given)
			if !ok {
				return nil, false
			}
			vs = append(vs, v)
		}
		switch op := t.Kids[0].Name; {
		case op == "if" && len(vs) == 3:
			if vs[0].Sign() != 0 {
				return vs[1], true
			}
			return vs[2], true
		case op == "not" && len(vs) == 1:
			return truth(vs[0].Sign() == 0)
		case op == "-" && len(vs) == 1:
			return new(big.Int).Neg(vs[0]), true
		case len(vs) != 2:
			return nil, false
		case op == "#implies":
			return truth(vs[0].Sign() == 0 || vs[1].Sign() != 0)
		case op == "+":
			return new(big.Int).Add(vs[0], vs[1]), true
		case op == "-":
			return new(big.Int).Sub(vs[0], vs[1]), true
		case op == "*":
			return new(big.Int).Mul(vs[0], vs[1]), true
		case op == "=":
			return truth(vs[0].Cmp(vs[1]) == 0)
		case op == "!=":
			return truth(vs[0].Cmp(vs[1]) != 0)
		case op == "<":
			return truth(vs[0].Cmp(vs[1]) < 0)
		case op == "<=":
			return truth(vs[0].Cmp(vs[1]) <= 0)
		case op == ">":
			return truth(vs[0].Cmp(vs[1]) > 0)
		case op == ">=":
			return truth(vs[0].Cmp(vs[1]) >= 0)
		}
	}
	return nil, false
}

// counts is whether t says of the set s what a part of s may not have: an ∃ over s where t is owed (way 1), a ∀ where it is assumed (−1), either where it is both (0).
func counts(t *core.Term, s string, way int) bool {
	if t == nil {
		return false
	}
	of := func(way int, ts ...*core.Term) bool {
		return slices.ContainsFunc(ts, func(k *core.Term) bool { return counts(k, s, way) })
	}
	if t.Kind != core.KApp || len(t.Kids) == 0 || t.Kids[0].Kind != core.KName {
		return of(way, t.Kids...)
	}
	is := func(k *core.Term, b bool) bool { return k.Kind == core.KBool && k.IsTrue() == b }
	switch ks := t.Kids[1:]; {
	case t.Kids[0].Name == core.ForallName || t.Kids[0].Name == core.ExistsName:
		want := 1
		if t.Kids[0].Name == core.ExistsName {
			want = -1
		}
		return len(ks) > 0 && core.Occurs(ks[0], s) && way != want || of(way, ks...)
	case t.Kids[0].Name == "#implies" && len(ks) == 2:
		return of(-way, ks[0]) || of(way, ks[1])
	case t.Kids[0].Name == "not" && len(ks) == 1:
		return of(-way, ks[0])
	case t.Kids[0].Name == "if" && len(ks) == 3:
		c := 0
		if is(ks[2], false) || is(ks[1], true) { // φ && ψ, φ || ψ
			c = way
		} else if is(ks[2], true) || is(ks[1], false) { // φ ⇒ ψ, !φ && ψ
			c = -way
		}
		return of(c, ks[0]) || of(way, ks[1:]...)
	case t.Kids[0].Name == "=" || t.Kids[0].Name == "!=":
		return of(0, ks...)
	}
	return of(way, t.Kids[1:]...)
}

// PlantFiniteSetFree proves a member at a finite set by the one at texts whatever its header says of how many there are (TestAProofAtTextsIsOfNoNumber).
var PlantFiniteSetFree bool

// asTexts is the whole sort of a set whose elements go one to one into the texts, and "" of any other. Every set of the language does whose `==` is the diagonal (ADR 0186): what is made of finitely many things of such sets is a thing one can
// write down. So numbers with a point do, F64's too, having no NaN, no ∞ and one zero (ADR 0086), and tables, rows and variants. A function is none, nor what is the host's, its double among them, where NaN is not even itself.
// A table of records with a price in it could not be sorted: only integers, texts and truth values were taken so (comparing-2026-12-30). PlantPointNoText.
func (p *Program) asTexts(ty string) string {
	all := func(ps []string) string {
		for i, q := range ps {
			if ps[i] = p.asTexts(q); ps[i] == "" {
				return ""
			}
		}
		return "(" + strings.Join(ps, ", ") + ")"
	}
	if el := core.ArrayElem(ty); el != "" {
		if s := all([]string{el}); s != "" && !PlantPointNoText {
			return "array " + s
		}
		return ""
	}
	if ps := core.ProdTypes(ty); ps != nil {
		return all(slices.Clone(ps))
	}
	if ls, ps := core.RecordFields(ty); ps != nil {
		if s := all(slices.Clone(ps)); s != "" {
			return "record " + strings.Join(ls, " ") + s
		}
		return ""
	}
	switch s := sortIn(ty); s {
	case "int", "string", "bool":
		return s
	case "num":
		if !PlantPointNoText {
			return s
		}
	case "":
		sum, args := p.sumOf(ty)
		if sum == nil || PlantPointNoText {
			return ""
		}
		out, sets := sum.Name, sum.Payloads(args)
		for _, c := range sum.Variants {
			if c.Payload != "" && c.Payload != core.UnitType {
				q := p.asTexts(sets[c.Name])
				if q == "" {
					return ""
				}
				out += " '" + c.Name + "(" + q + ")"
			}
		}
		return out
	}
	return ""
}

// PlantPointNoText takes integers, texts and truth values alone, and rows of them, as before (TestATableOfPricesIsSorted).
var PlantPointNoText bool

// provenFreely is whether member n is proven by its member at texts.
func (p *Program) provenFreely(n string) (is bool) {
	// A PROOF THAT FAILS LEAVES NOTHING OF THE LOGIC'S: what was made at texts for it is no part of the program, and its claims were to be asked of nobody
	takeBack := p.trial()
	defer func() {
		if !is {
			takeBack()
		}
	}()
	m := p.free(n)
	if m == "" {
		return false
	}
	defer func() {
		if x := recover(); x != nil { // not at texts, so whether it is at its own sets is asked of them
			if _, ok := x.(refusal); !ok {
				panic(x)
			}
			is = false
		}
	}()
	if p.claim(m) != proven {
		return false
	}
	if p.wholes[m] {
		p.wholes[n] = true
	}
	if p.led != nil {
		p.led.stored[n] = true
	}
	return true
}

// uncalledAtTexts asks a definition over sets that nothing calls its own claims, at texts: it was asked at the sets it is called at, and so at none (`fn lost(S, t ∈ Array(S)) (r ∈ Array(S)) ensure len(r) == len(t) + 1 { t }`
// compiled). Where it is no definition of texts there is no telling, and `oro check` says so (Unasked).
func (p *Program) uncalledAtTexts(f string) (asked bool) {
	at := p.familyAt(f)
	if p.asksOfASet(f) || PlantUncalledFamilyUnasked {
		return false
	}
	set := make([]string, len(at))
	for i, k := range at {
		if set[i] = "string"; p.saysHowMany(f, k) {
			return false
		}
	}
	takeBack := p.trial()
	defer func() {
		if x := recover(); x != nil {
			if r, ok := x.(refusal); !ok || r.claim && !r.sort && !strings.Contains(r.msg, notDecided) {
				panic(x)
			}
			takeBack()
			asked = false // a condition with no meaning at texts, `x > 0`, is of a set of numbers, and none is known
		}
	}()
	m := p.ev(&core.Sig{Result: "any", Unstated: true}).makeMember(f, at, set)
	if p.Logic[m] == "lemma" { // proven here, where what it says may have no meaning, and not among the program's (proveLogic)
		p.proveLemma(m)
		if p.ForOthers == nil {
			p.ForOthers = map[string]bool{}
		}
		p.ForOthers[m] = true
	} else {
		p.claim(m)
	}
	return true
}

// PlantUncalledFamilyUnasked asks it nothing, as before (TestADefinitionOverSetsIsAskedUncalled).
var PlantUncalledFamilyUnasked bool

// notDecided is what a refusal says of a condition the logic has no form for.
const notDecided = "'s condition is not decided: "

// PlantUncalledTheoremUnasked asks nothing of a theorem over sets that nothing uses, as before (TestADefinitionOverSetsIsAskedUncalled).
var PlantUncalledTheoremUnasked bool

// PlantEachSortProven proves a member at a sort of rows at that sort, as before, where the logic has no term of a row (TestASortIsOfAnySet).
var PlantEachSortProven bool

// PlantFreeProofOfRanges proves a member at two sets of one sort by the one at texts, where the two are one (the same test).
var PlantFreeProofOfRanges bool

// asSet is the set a value is, by its text.
func (e *ev) asSet(v Val) (string, bool) {
	switch v := v.(type) {
	case set: // in a formula Int and Nat keep their names, which the logic reads
		if v.ty == core.NatSet {
			return "int 0 +inf", true
		}
		if w := core.LangSetWord(v.ty); w != "" {
			return w, true
		}
		return v.ty, true
	case tup: // a range, or ℕ, in a formula: the pair of its ends
		if e.logic == nil || len(v.vs) != 2 {
			return "", false
		}
		if n, ok := intOf(v.vs[0]); ok && openEnd(v.vs[1]) {
			return "int " + n.String() + " +inf", true
		} else if m, both := intOf(v.vs[1]); ok && both {
			return "int " + n.String() + " " + m.String(), true
		}
	}
	return "", false
}
