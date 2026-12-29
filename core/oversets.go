package core

import (
	"cmp"
	"slices"
	"strings"
)

// A SET GIVEN TO A CALL MAY HAVE A CONDITION, `largest(0..len(jobs) - 1, t)` and `largest(Even, t)` (ADR 0319). Such a set is {x ∈ B : φ(x)}, B a set known while compiling and φ of whatever is in
// scope, a number that only the run knows among it. So with a definition over sets D writes a second one, over a set and a condition on it:
//
//	fn largest(S, t ∈ Array(S)) (r ∈ S) { e }
//	fn largest#where(S, S#has ∈ fn(x ∈ S) (Bool) pure, t ∈ Array(set { x ∈ S : S#has(x) })) (r ∈ set { x ∈ S : S#has(x) }) { e }
//
// which is the first with {x ∈ S : S#has(x)} for S, and a definition as any other: its header's conditions are lifted out of tables and functions as a written one's are (lift.go, telescope.go), its claims are proven of
// it, for every condition at once where they can be, and φ is a function it is given, which holds the numbers it names as every function does. The program has no set when it runs: a set is a base, which is static, and
// a function, which is erased as any is. Who calls largest at such a set calls this one (eval/family.go).

// WithCondition is the name of a definition's second one.
func WithCondition(f string) string { return f + conditionSuffix }

// OfCondition is the definition n is the second one of.
func OfCondition(n string) (string, bool) { return strings.CutSuffix(n, conditionSuffix) }

const conditionSuffix = "#where"

// ByConsequence is the name of the second one n, where its body is a call of the first (eval's byConsequence).
func ByConsequence(n string) string { return strings.Replace(n, conditionSuffix, consequenceSuffix, 1) }

const consequenceSuffix = conditionSuffix + "#base"

// ConditionOf is the name of the condition on the set S.
func ConditionOf(S string) string { return S + "#has" }

// onTheSet is the S that φ is the condition of, where φ is x ↦ S#has(x) and no more: what a message says as S.
func onTheSet(phi *Term) (string, bool) {
	if phi.Kind != KFn || len(phi.Params) != 1 {
		return "", false
	}
	b := phi.Kids[0]
	if b.Kind != KApp || len(b.Kids) != 2 || b.Kids[0].Kind != KName || b.Kids[1].Kind != KBound {
		return "", false
	}
	return strings.CutSuffix(b.Kids[0].Name, ConditionOf(""))
}

// setGivenIn are the parameters of a header that stand in it as sets, by name.
func setGivenIn(c *Claim) map[string]bool {
	unset := map[string]bool{}
	for _, p := range c.Params {
		if p.Set == nil && p.Name != "" {
			unset[p.Name] = true
		}
	}
	if len(unset) == 0 {
		return nil
	}
	out := map[string]bool{}
	var in func(e Expr)
	in = func(e Expr) {
		if _, s, phi, ok := separation(e); ok {
			in(s)
			in(phi)
			return
		}
		switch e := e.(type) {
		case *Var:
			if unset[e.Name] {
				out[e.Name] = true
			}
		case *Apply:
			if v, ok := e.Fn.(*Var); ok && v.Name == "int" { // a range's ends are numbers
				return
			}
			for _, x := range e.Args {
				in(x)
			}
		case *Lam:
			// a condition's: what its quantifiers range over is a set, and is found where they are (quantified)
			in(e.Body)
		}
	}
	for _, p := range c.Params {
		if p.Set != nil {
			in(p.Set)
		}
		if p.IsSet {
			return nil // it goes by the cases of its set, and a condition is none of them
		}
	}
	if c.Result != nil {
		in(c.Result)
	}
	return out
}

// withConditions is D of a definition's second one, nil where it has none: def is its function, D's of its body, and c its header.
func (d *desugarer) withConditions(name string, def *Term, c *Claim) []*Term {
	if c == nil || def.Kind != KFn || PlantConditionedSetRefused {
		return nil
	}
	given := setGivenIn(c)
	if len(given) == 0 || c.Takes != nil || c.packs != nil || len(def.Params) != len(c.Params) {
		return nil
	}
	conditioned := func(S string) Expr {
		x := &Var{Name: conditionBinder}
		return &Apply{Fn: &Var{Name: SepName}, Args: []Expr{x, &Var{Name: S}, &Apply{Fn: &Var{Name: ConditionOf(S)}, Args: []Expr{x}}}}
	}
	sets, terms := map[string]Expr{}, map[string]*Term{}
	for S := range given {
		sets[S] = conditioned(S)
		terms[ownSet+S] = Name(S)
		terms[S] = App(Name(SuchName), Name(S), Fn([]string{conditionBinder}, App(Name(ConditionOf(S)), Name(conditionBinder))))
	}
	good := true
	of := func(e Expr) Expr {
		if e == nil {
			return nil
		}
		out, ok := substExpr(e, sets)
		good = good && ok
		return out
	}
	k := *c
	k.Params, k.Result, k.Pre, k.Post = nil, of(c.Result), of(c.Pre), of(c.Post)
	var params []string
	k.lent = 0
	for i, p := range c.Params {
		if p.Name != def.Params[i] {
			return nil
		}
		set := given[p.Name]
		p.Set = of(p.Set)
		k.Params, params = append(k.Params, p), append(params, p.Name)
		if set {
			x := conditionBinder
			k.Params = append(k.Params, ClaimParam{Pos: p.Pos, Name: ConditionOf(p.Name), Set: arrowOf([]string{x}, []Expr{&Var{Name: p.Name}}, &Var{Name: "bool"}, true)})
			params = append(params, ConditionOf(p.Name))
		}
		if i < c.lent {
			k.lent = len(params)
		}
	}
	if !good {
		return nil
	}
	b := def.Body()
	if namedInText(b, given) { // a set its body says of a value, `y ∈ S = e`: read at the base it would claim less than it says
		return nil
	}
	calls := namesIt(b, name)
	if calls && d.logic[name] != "lemma" { // a function of the logic is told nothing of what it is given, and is asked at the base (eval's secondOf)
		return nil
	}
	n := numberer{def: WithCondition(name), line: int(def.Line)}
	own := k // what a λ captures has no claim of its own, and its header's numbers begin behind it (sig)
	own.No, own.Params = 0, k.Params[k.lent:]
	n.header(&own)
	k.No = own.No
	out := Fn(params, subst(selfWithConditions(b, name, c, given), terms))
	out.Line = def.Line
	it := App(Name("def"), Name(WithCondition(name)), out)
	if d.secondOf == nil {
		d.secondOf = map[*Term][]Written{}
	}
	d.secondOf[it] = append([]Written{}, n.out...)
	return []*Term{it, d.sig(WithCondition(name), &k)}
}

// claimsOf are the claims written in what a declaration's term is of: the declaration's, or a second definition's header's and those of the first that stand in its body.
func (d *desugarer) claimsOf(t *Term, nos map[Decl][]Written) []Written {
	out, is := d.secondOf[t]
	if !is {
		return nos[d.declOf[t]]
	}
	in := map[int64]bool{}
	var walk func(t *Term)
	walk = func(t *Term) {
		if (t.Kind == KStr || t.Kind == KName) && t.Int != 0 {
			in[t.Int] = true
		}
		for _, k := range t.Kids {
			walk(k)
		}
	}
	walk(t.Kids[2])
	for _, ws := range nos {
		for _, w := range ws {
			if in[w.No] {
				w.Def = t.Kids[1].Name
				out = append(out, w)
			}
		}
	}
	slices.SortFunc(out, func(a, b Written) int { return cmp.Compare(a.No, b.No) })
	return out
}

// conditionBinder binds the element a condition is asked of.
const conditionBinder = "x"

// arrowOf is Π(names ∈ sets). result as a header writes it.
func arrowOf(names []string, sets []Expr, result Expr, pure bool) Expr {
	ns := make([]Expr, len(names))
	for i, n := range names {
		ns[i] = &Lit{T: Str(n)}
	}
	return &Apply{Fn: &Var{Name: ArrowSetName}, Args: []Expr{&Apply{Fn: &Var{Name: "#params"}, Args: sets}, result, &Lit{T: Bool(pure)}, &Apply{Fn: &Var{Name: "#names"}, Args: ns}}}
}

// namedInText is whether a term says one of the names in a set's text: an ascription's, a rounding's, an inclusion's.
func namedInText(t *Term, names map[string]bool) bool {
	if t.Kind == KFn {
		return namedInText(t.Kids[0], names)
	}
	at, member := 0, false
	if t.Kind == KApp && len(t.Kids) > 0 {
		at, member = claimSetAt(t), IsMember(t)
	}
	for i, k := range t.Kids {
		if k.Kind == KStr && (i > 0 && i == at || member && i%2 == 1) &&
			slices.ContainsFunc(strings.FieldsFunc(k.Str, func(r rune) bool { return strings.ContainsRune(" (),;:{}", r) }), func(w string) bool { return names[w] }) || namedInText(k, names) {
			return true
		}
	}
	return false
}

// selfWithConditions has a function of the logic, or a theorem, that calls itself at its own sets call its second one, at its own conditions.
func selfWithConditions(t *Term, name string, c *Claim, given map[string]bool) *Term {
	if t.Kind == KFn {
		out := *t
		out.Kids = []*Term{selfWithConditions(t.Kids[0], name, c, given)}
		return &out
	}
	if len(t.Kids) == 0 {
		return t
	}
	out := *t
	out.Kids = make([]*Term, 0, len(t.Kids))
	own := t.Kind == KApp && t.Kids[0].Kind == KName && t.Kids[0].Name == name && len(t.Kids) == len(c.Params)+1
	for i, p := range c.Params {
		own = own && (!given[p.Name] || t.Kids[i+1].Kind == KName && t.Kids[i+1].Name == p.Name)
	}
	for i, k := range t.Kids {
		switch {
		case own && i == 0:
			k = Name(WithCondition(name))
		case own && given[c.Params[i-1].Name]:
			out.Kids = append(out.Kids, Name(ownSet+k.Name), Name(ConditionOf(k.Name)))
			continue
		default:
			k = selfWithConditions(k, name, c, given)
		}
		out.Kids = append(out.Kids, k)
	}
	return &out
}

// ownSet marks the base of a definition's own set, in a call of itself, from what stands for the set with its condition.
const ownSet = "#own:"

// PlantConditionedSetRefused writes no second definition, as before (TestASetWithAConditionIsGivenToACall).
var PlantConditionedSetRefused bool
