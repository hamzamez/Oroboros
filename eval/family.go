package eval

import (
	"slices"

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

// memberOf is what a call of a family calls, and with what; f and as themselves where f is none.
func (e *ev) memberOf(f Val, as []Val) (Val, []Val) {
	name, _ := e.familyCalled(f)
	if name == "" {
		return f, as
	}
	at := e.prog.familyAt(name)
	if len(at) == 0 {
		return f, as
	}
	sig := e.p.Sigs[name]
	if len(as) != len(sig.Params) {
		e.refuse("%s takes %d arguments, %s among them a set, and is given %d", core.ShowName(name), len(sig.Params), core.ShowName(sig.Params[at[0]].Name), len(as))
	}
	if _, left := as[at[0]].(setGap); left {
		as = e.leftOut(name, sig, at, as)
	}
	sets, names := map[string]string{}, make([]string, 0, len(at))
	for _, i := range at {
		s, ok := e.asSet(as[i])
		if !ok {
			e.refuse("%s's parameter %s is a set, which its header names, and it is given %s", core.ShowName(name), core.ShowName(sig.Params[i].Name), e.kindSaid(as[i]))
		}
		if PlantMemberForgetsItsSet {
			if _, _, isRange := core.IntRangeBig(s); isRange {
				s = "int"
			}
		}
		sets[sig.Params[i].Name] = s
		names = append(names, s)
	}
	n := e.makeMember(name, at, names)
	drop := map[int]bool{}
	for _, i := range at {
		drop[i] = true
	}
	var out []Val
	for i, a := range as {
		if !drop[i] {
			out = append(out, a)
		}
	}
	if e.prog.logicKind(n) != "" { // named, and proven where it is used (lemma.go)
		return glob{n}, out
	}
	if e.prog.claimsOf(e.p.Sigs[n]) || e.prog.variantResult(e.p.Sigs[n]) {
		e.prog.claim(n) // as every definition's is, whoever calls it (Claims)
	}
	return e.global(n), out
}

// makeMember is the name of family f's member at the sets given, one to each of its parameters at `at`, made if it is not.
func (e *ev) makeMember(f string, at []int, given []string) string {
	n := core.AtSets(f, given)
	if e.p.Defs[n] != nil {
		return n
	}
	sets := map[string]string{}
	for k, i := range at {
		sets[e.p.Sigs[f].Params[i].Name] = given[k]
	}
	e.p.AddMember(f, n, at, sets, func(ty string) string { return emit.InPlaceOf(ty, sets) })
	if err := e.tg.HeaderSets(n, e.p.Sigs[n], e.prog.Resolved.Sums); err != nil {
		panic(refusal{msg: err.Error()})
	}
	if e.prog.madeAt == nil {
		e.prog.madeAt = map[string]madeAt{}
	}
	e.prog.madeAt[n] = madeAt{f, at, given}
	if e.prog.logicKind(n) == "spec" { // its equation defines a function, as every one's of the program is asked to (proveLogic)
		e.prog.specFunction(n)
	}
	return n
}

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
// Of a whole sort only: `Array(0..9)` in a header promises more, and a double is not equal as a text is.

// free is the member at texts by which member n is proven, "" where n is proven at its own sets.
func (p *Program) free(n string) string {
	m, ok := p.madeAt[n]
	if !ok || PlantEachSortProven {
		return ""
	}
	e := p.ev(&core.Sig{Result: "any", Unstated: true})
	set, rows := append([]string(nil), m.set...), false
	for i, s := range set {
		if core.ProdTypes(s) == nil && !core.IsRecord(s) {
			continue
		}
		if !PlantFreeProofOfRanges && (e.wholeOf(s) != s || !plainRow(s)) {
			return ""
		}
		set[i], rows = "string", true
	}
	if !rows {
		return ""
	}
	return e.makeMember(m.of, m.at, set)
}

// plainRow is whether a row's parts are integers, texts and truth values.
func plainRow(ty string) bool {
	ps := core.ProdTypes(ty)
	if ps == nil {
		_, ps = core.RecordFields(ty)
	}
	if ps == nil {
		return ty == "int" || ty == "string" || ty == "bool"
	}
	return !slices.ContainsFunc(ps, func(p string) bool { return !plainRow(p) })
}

// provenFreely is whether member n is proven by its member at texts.
func (p *Program) provenFreely(n string) (is bool) {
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

// PlantEachSortProven proves a member at a sort of rows at that sort, as before, where the logic has no term of a row (TestASortIsOfAnySet).
var PlantEachSortProven bool

// PlantFreeProofOfRanges proves a member at rows of ranges by the one at texts, which are in no range (the same test).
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
