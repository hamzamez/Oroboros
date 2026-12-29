package eval

import (
	"math/big"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// A SET A DEFINITION IS GIVEN IS KNOWN WHILE COMPILING, AND SO IS WHAT IT IS A PART OF (ADR 0314): `if S ⊆ 0..255 { by_counting(t) } else { by_merging(t) }` has one body at each set. Inclusion is decided by the sets as they are written, and
// nothing is asked of the prover: a better one would else change which body runs, and with it an answer. Of two sets this has no rule for, the program is refused.

// askedOfSets is S ⊆ T of two sets.
func (e *ev) askedOfSets(as []Val) Val {
	var of [2]string
	for i, a := range as {
		s, ok := a.(set)
		if ok {
			of[i] = e.prog.denotes(s.ty)
		}
		if ok && of[i] == "" {
			e.refuse("S ⊆ T is decided while compiling, of ranges and of products, records and tables of them: one of the two has a condition no range says, or ends at what only a run knows")
		}
		if !ok || !e.prog.isSet(of[i]) {
			e.refuse("S ⊆ T is asked of two sets, and %s is none", core.ShowSet(s.ty))
		}
	}
	is, known := e.prog.included(of[0], of[1])
	if !known {
		e.refuse("whether %s ⊆ %s is not known: inclusion is decided of sets of numbers, of texts and truth values, and of products, records and tables of those", core.ShowSet(of[0]), core.ShowSet(of[1]))
	}
	return lit{core.Bool(is != PlantInclusionTurned)}
}

// included is whether s ⊆ t, both as denotes has them. A product is componentwise, but for an empty one, which is in every set; a table's are its elements', the empty table being of every set of tables.
func (p *Program) included(s, t string) (is, known bool) {
	if s == t || p.emptySet(s) {
		return true, true
	}
	a, ofNums := numsetOf(s)
	b, too := numsetOf(t)
	if ofNums && too && (!PlantIntsNoNumbers || a.d != nil && b.d != nil && a.d.Cmp(b.d) == 0) {
		is, known = a.in(b)
		return is && known, known
	}
	ks, kt := p.kindOfSet(s), p.kindOfSet(t)
	if ks == "" || kt == "" {
		return false, p.hostsOwn(s) && kt != "" // a value of the host's own is none of the language's; the other way a host's set may be of anything
	}
	if ks != kt {
		return false, true // two kinds of value have none in common
	}
	if strings.HasPrefix(ks, "variant ") { // of two such, only that they are the same
		return false, false
	}
	var xs, ys []string
	switch {
	case ks == "table":
		if u := core.ArrayElem(t); p.emptySet(core.ArrayElem(s)) {
			return true, true
		} else {
			return p.included(p.denotes(core.ArrayElem(s)), p.denotes(u))
		}
	case strings.HasPrefix(ks, "record "):
		_, xs = core.RecordFields(s)
		_, ys = core.RecordFields(t)
	default:
		xs, ys = core.ProdTypes(s), core.ProdTypes(t)
	}
	is, known = true, true
	for i := range xs {
		one, sure := p.included(p.denotes(xs[i]), p.denotes(ys[i]))
		if sure && !one {
			return false, true
		}
		is, known = is && one, known && sure
	}
	return is && known, known
}

// endsOf are a set of integers' ends, nil where it has none.
func endsOf(ty string) (lo, hi *big.Int, ok bool) {
	if ty == "int" {
		return nil, nil, true
	}
	return core.RangeEnds(ty)
}

// kindOfSet is what kind of value a set is of, two of different kinds having none in common; "" where this has no rule for it.
func (p *Program) kindOfSet(ty string) string {
	if _, _, ok := endsOf(ty); ok {
		return "int"
	}
	if ty == "string" || ty == "bool" || ty == core.UnitType {
		return ty
	}
	if ofNumbers(ty) || ty == core.F64Name || ty == core.NumType {
		return "number"
	}
	if s, _ := p.sumOf(ty); s != nil {
		return "variant " + s.Name
	}
	if core.IsRecord(ty) {
		ls, _ := core.RecordFields(ty)
		return "record " + strings.Join(ls, " ")
	}
	if ps := core.ProdTypes(ty); ps != nil {
		return "product " + strings.Repeat("×", len(ps))
	}
	if core.ArrayElem(ty) != "" {
		return "table"
	}
	return ""
}

// emptySet is whether a set is known to have no element: a range whose ends cross, and rows with a part of one.
func (p *Program) emptySet(ty string) bool {
	ty = p.denotes(ty)
	if f := strings.Fields(ty); len(f) == 3 && f[0] == "int" { // which RangeEnds has no ends of
		lo, a := new(big.Int).SetString(f[1], 10)
		hi, b := new(big.Int).SetString(f[2], 10)
		return a && b && lo.Cmp(hi) > 0
	}
	ps := core.ProdTypes(ty)
	if core.IsRecord(ty) {
		_, ps = core.RecordFields(ty)
	}
	for _, q := range ps {
		if p.emptySet(q) {
			return true
		}
	}
	return false
}

// hostsOwn is whether a set is one of the host's that says nothing of what is in it: a handle's, an object's. The host's set of everything is none.
func (p *Program) hostsOwn(ty string) bool {
	_, host := p.Target.Types[ty]
	return host && ty != "any" && p.kindOfSet(ty) == ""
}

// isSet is whether a text names a set at all, and not a name nothing gives one.
func (p *Program) isSet(ty string) bool {
	if p.kindOfSet(ty) != "" || ofNumbers(ty) || strings.Contains(ty, " ") {
		return true
	}
	_, is := p.variant(ty)
	_, host := p.Target.Types[ty]
	return is || host || ty == core.F64Name
}

// asksOfASet is whether definition f asks what a set is a part of, itself or in a definition it names. Such a one looks at its set, so it is no proof at texts for another (free): its body there is another body.
func (p *Program) asksOfASet(f string) bool {
	if is, ok := p.asksSets[f]; ok {
		return is
	}
	if p.asksSets == nil {
		p.asksSets = map[string]bool{}
	}
	p.asksSets[f] = false // while it is looked at: one that calls itself asks by what else it holds
	var in func(t *core.Term) bool
	in = func(t *core.Term) bool {
		if t == nil {
			return false
		}
		if t.Kind == core.KName {
			return t.Name == core.IncludedName || t.Name == core.CasesName || t.Name == core.InGivenName || p.Defs[t.Name] != nil && p.asksOfASet(t.Name)
		}
		for _, k := range t.Kids {
			if in(k) {
				return true
			}
		}
		return false
	}
	is := in(p.Defs[f])
	p.asksSets[f] = is
	return is
}

// PlantInclusionTurned answers each the other way, and PlantAskedOfTexts proves a definition that asks of its set by the one at texts (TestABodyIsChosenByTheSetGiven).
var PlantInclusionTurned, PlantAskedOfTexts bool
