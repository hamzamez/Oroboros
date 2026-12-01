package core

import (
	"strconv"
	"strings"
)

// A CLAIM ACTS ON ITS SET'S COMPONENTS. x ∈ S is the partial identity id_S, defined on S, and a set made of sets is a functor
// of them, whose claim is the functor's action on theirs:
//
//	id_{S₁ × … × Sₙ}  = id_{S₁} × … × id_{Sₙ}             a tuple's, its components'
//	id_{Π l ∈ L : S_l} = Π id_{S_l}                        a record's, its fields' (record.go)
//	id_{F(S)}          = F(id_S)                           a variant's, the payload's where its tag selects it
//	id_{S → T}(f)      = id_T ∘ f ∘ id_S                   an arrow's, its argument's at each application
//
// and at a range it is the mark the logic decides. A table's and a map's is a formula (ADR 0170, 0197), since no application
// of an identity to each element is the program's. So a structured set needs no rule of its own: the mark is moved to its
// components where the value is taken apart, which every product is.

// PlantStructuredClaimUnowed owes nothing of a tuple's or a variant's set, as before: f('some(1000)) at f(o ∈ Option(0..9))
// compiles (TestAClaimActsOnItsSetsComponents).
var PlantStructuredClaimUnowed bool

// sumInstance is ty's declaration where ty is a variant's set with arguments, and the arguments.
func (e *Env) sumInstance(ty string) (*Sum, string, []string, bool) {
	head, args, ok := Applied(ty)
	if !ok {
		return nil, "", nil, false
	}
	s := e.SumDecls[head]
	if s == nil || len(s.Params) != len(args) {
		return nil, "", nil, false
	}
	return s, head, args, true
}

// OwesRange is whether a value of ty owes a range: ty is one, or a tuple, a record or a variant of sets one of which does.
func (e *Env) OwesRange(ty string) bool {
	if _, _, ok := IntRangeBig(ty); ok {
		return true
	}
	if IsProd(ty) {
		for _, t := range ProdTypes(ty) {
			if e.OwesRange(t) {
				return true
			}
		}
		return false
	}
	if _, _, args, ok := e.sumInstance(ty); ok {
		for _, t := range args {
			if e.OwesRange(t) {
				return true
			}
		}
		return false
	}
	if elem := ArrayElem(ty); elem != "" {
		return !PlantPayloadElementsUnowed && e.OwesRange(elem)
	}
	_, types := RecordFields(ty)
	for _, t := range types {
		if e.OwesRange(t) {
			return true
		}
	}
	return false
}

// structuredRequire is (#req d p S v) with S a tuple's set or a variant's: v taken apart, each component marked with its own
// set, and put together again.
//
//go:noinline
func (e *Env) structuredRequire(args []*Term, fuel *int) (*Term, bool, error) {
	if args[2].Kind != KStr {
		return nil, false, nil
	}
	ty := args[2].Str
	req := func(name, t string, c *Term) *Term {
		if !e.OwesRange(t) {
			// a binder's claim of a set that is no range is the type checker's
			if args[0].Kind == KStr && args[0].Str == ClaimDef && t != "any" {
				return App(Name(AscribeName), Str(t), c)
			}
			return c
		}
		// a table's is its sort's, and the formula of its elements beside it (ADR 0170)
		if ArrayElem(t) != "" {
			claim := App(Name(SortClaimName), Str(t), Name("#tc"), Str("1"))
			return App(Fn([]string{"#tc"}, App(Name(RequireWhereName), args[0], claim, Name("#tc"))), c)
		}
		return App(Name(RequireName), args[0], Str(args[1].Str+name), Str(t), c)
	}
	if PlantStructuredClaimUnowed && (IsProd(ty) || len(e.SumDecls) > 0) {
		if _, _, _, sum := e.sumInstance(ty); sum || IsProd(ty) {
			t, err := normalize(args[3], e, fuel)
			return t, true, err
		}
	}
	if ts := ProdTypes(ty); len(ts) >= 2 {
		xs := e.freshNames(len(ts), args[3])
		comps := make([]*Term, len(ts))
		for i, t := range ts {
			comps[i] = req("."+strconv.Itoa(i+1), t, Name(xs[i]))
		}
		t, err := normalize(App(args[3], Fn(xs, tupleTerm(comps))), e, fuel)
		return t, true, err
	}
	s, key, targs, ok := e.sumInstance(ty)
	if !ok {
		return nil, false, nil
	}
	sigma := map[string]string{}
	for i, p := range s.Params {
		sigma[p] = targs[i]
	}
	slots := s.Slots()
	xs := e.freshNames(1+len(slots), args[3])
	whole := func(at int, t string, name string) *Term {
		comps := []*Term{Name(xs[0])}
		for j := range slots {
			c := Name(xs[1+j])
			if j == at {
				c = req(name, t, c)
			}
			comps = append(comps, c)
		}
		return tupleTerm(comps)
	}
	body := whole(-1, "", "")
	tags := s.TagSet(key)
	for i := len(s.Variants) - 1; i >= 0; i-- {
		v := s.Variants[i]
		t, param := sigma[v.Payload]
		if !param || !e.OwesRange(t) && (args[0].Str != ClaimDef || t == "any") {
			continue
		}
		marked := whole(s.SlotOf(v.Name), t, "'"+v.Name)
		body = App(Name("if"), App(Name("="), Name(xs[0]), tags.tag(i)), marked, body)
	}
	t, err := normalize(App(args[3], Fn(xs, body)), e, fuel)
	return t, true, err
}

// PlantArrowDomainUnowed owes nothing of what a definition applies its function parameter to: g(500) at g ∈ fn(x ∈ 0..9) (Int)
// compiles (TestAnArrowsDomainIsOwedWhereItIsApplied).
var PlantArrowDomainUnowed bool

// arrowDomains is t with each argument given for a parameter whose set is an arrow made its composition with its domain's
// claims, f ∘ id_S: a definition that applies it owes x ∈ S of what it applies it to. It is made before the state translation
// expands a definition applied to a λ that writes a cell (ADR 0144), after which no λ is left.
func arrowDomains(t *Term, sigs map[string]*Sig) *Term {
	if t == nil || len(t.Kids) == 0 || PlantArrowDomainUnowed {
		return t
	}
	kids := t.Kids
	set := func(i int, k *Term) {
		if &kids[0] == &t.Kids[0] {
			kids = append([]*Term(nil), t.Kids...)
		}
		kids[i] = k
	}
	for i, k := range t.Kids {
		if n := arrowDomains(k, sigs); n != k {
			set(i, n)
		}
	}
	if t.Kind == KApp && t.Kids[0].Kind == KName {
		if sig := sigs[t.Kids[0].Name]; sig != nil {
			for i, p := range sig.Params {
				if p.Arrow == nil || i+1 >= len(kids) || !IsArrowSet(p.Arrow) {
					continue
				}
				if f, ok := onDomain(kids[i+1], t.Kids[0].Name, p); ok {
					set(i+1, f)
				}
			}
		}
	}
	if &kids[0] == &t.Kids[0] {
		return t
	}
	c := *t
	c.Kids = kids
	return &c
}

// onDomain is fn(x̄) { f(x̄ ∈ S̄) }, where a set of the arrow's domain is a range.
func onDomain(f *Term, def string, p SigParam) (*Term, bool) {
	doms, _, _ := ArrowParts(p.Arrow)
	if f.Kind == KFn && len(f.Params) != len(doms) {
		return nil, false // the arity's refusal
	}
	xs := make([]string, len(doms))
	args := make([]*Term, len(doms))
	owed := false
	for j, d := range doms {
		xs[j] = "#d" + strconv.Itoa(j)
		if f.Kind == KFn {
			xs[j] = f.Params[j]
		}
		args[j] = Name(xs[j])
		if ty := TypeTerm(d); ty != "" {
			if _, _, ok := IntRangeBig(ty); ok {
				args[j] = App(Name(RequireName), Str(def), Str(p.Name+"("+strconv.Itoa(j+1)+")"), Str(ty), args[j])
				owed = true
			}
		}
	}
	if !owed {
		return nil, false
	}
	return Fn(xs, App(f, args...)), true
}

// BinderClaim labels a binder's claim of a table's or a map's set, with the binder's name.
const BinderClaim = "the claim "

// PlantBinderTableUnowed leaves a binder's claim of a table's set to the type checker, which reads its sort: x ∈ Array(0..9) over
// a table of 1000 compiles (TestAClaimActsOnItsSetsComponents).
var PlantBinderTableUnowed bool

// claimsElements is whether ty is a table's or a map's set whose elements are a range.
func claimsElements(ty string) bool {
	elem := ArrayElem(ty)
	if _, v, ok := MapTypes(ty); ok {
		elem = v
	}
	_, _, ok := IntRangeBig(elem)
	return ok
}

// SumCase is one variant of a sum's set: its tag, the parameters its payload is, and the value they make.
type SumCase struct {
	Tag    string
	Params []SigParam
	Arg    *Term
}

// SumCases are the cases of a value x of a variant's set ty: ∀ x ∈ 1 + X : φ(x) is φ('none) ∧ ∀ p ∈ X : φ('some(p)), since the set is
// finite and not recursive. ok false where ty is no variant's.
func (e *Env) SumCases(x, ty string) ([]SumCase, bool) {
	s, key, args, ok := e.sumInstance(ty)
	if !ok {
		if s = e.SumDecls[ty]; s == nil || len(s.Params) > 0 {
			return nil, false
		}
		key = ty
	}
	path := ""
	if i := strings.LastIndex(key, "."); i >= 0 {
		path = key[:i+1]
	}
	if len(args) > 0 {
		s = s.instantiate(args)
	}
	var out []SumCase
	for _, v := range s.Variants {
		c := SumCase{Tag: v.Name, Arg: Name(path + v.Name)}
		if v.Payload != "" {
			p := x + "#" + v.Name
			c.Params, c.Arg = []SigParam{{Name: p, Type: v.Payload}}, App(c.Arg, Name(p))
		}
		out = append(out, c)
	}
	return out, true
}

// PlantPayloadElementsUnowed owes nothing of the elements of a table a tuple, a record or a variant holds, as before: f of Option(Array(0..9))
// given others answers them (TestATableOfProductsOwesItsElements).
var PlantPayloadElementsUnowed bool
