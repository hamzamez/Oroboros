package core

import (
	"sort"
)

// DECLARATIONS AS TREES — docs/spec/abstract.md §2.6, ADR 0051 (step 1b).
//
// J's reader (jparse.go) reads each top-level declaration into a Decl. A
// definition is a named λ, and a λ carries what it claims (ADR 0051, D1); a
// claim read apart from its definition becomes its Claim (carryClaims). D gives
// the forms back in the order they were written, so every stage after the
// reader reads what it always has.

// carryClaims makes each claim its definition's: a `sig` and the one definition
// of its name, whose value is a λ of the claim's arity. Anything else — no
// definition, two of either, a constant, an arity that disagrees — stays a
// ClaimDecl, so that Load decides it as it always has.
func carryClaims(decls []Decl) []Decl {
	defs := map[string][]*DefDecl{}
	claims := map[string][]*ClaimDecl{}
	for _, d := range decls {
		switch d := d.(type) {
		case *DefDecl:
			defs[d.Name] = append(defs[d.Name], d)
		case *ClaimDecl:
			claims[d.Name] = append(claims[d.Name], d)
		}
	}
	var out []Decl
	for _, d := range decls {
		if c, ok := d.(*ClaimDecl); ok && len(claims[c.Name]) == 1 && len(defs[c.Name]) == 1 {
			if l, ok := defs[c.Name][0].Value.(*Lam); ok && l.Claim == nil && len(l.Params) == len(c.Claim.Params) {
				l.Claim = c.Claim
				continue
			}
		}
		out = append(out, d)
	}
	return out
}

// forms is D of a module's declarations: today's forms, in the order written.
// Each is the declaration term D makes of its tree, read by toForm, today's
// reader of declaration terms.
func (d *desugarer) forms(decls []Decl) ([]Form, error) {
	nos := numbered(decls)
	terms, err := d.placed(decls)
	if err != nil {
		return nil, err
	}
	out := make([]Form, len(terms))
	for i, t := range terms {
		f, err := toForm(t)
		if err != nil {
			return nil, err
		}
		f.Tree = d.treeOf[t]
		f.Claims = d.claimsOf(t, nos)
		if dc, ok := d.declOf[t].(*DefDecl); ok {
			f.OfSet = dc.OfSet
		}
		out[i] = f
	}
	return out, nil
}

// placed is D of each declaration, a term, in the order written.
func (d *desugarer) placed(decls []Decl) ([]*Term, error) {
	type placed struct {
		at int
		t  *Term
	}
	var ts []placed
	d.lifting, d.numbers = true, fileNumbers(decls)
	if err := noLanguageBinder(decls); err != nil {
		return nil, err
	}
	for _, dc := range decls {
		if dd, ok := dc.(*DefDecl); ok {
			if root, ok := dd.Value.(*Lam); ok {
				d.roots[root] = true
			}
		}
	}
	if err := d.noLocalRecursion(decls); err != nil {
		return nil, err
	}
	d.logic = map[string]string{}
	for _, dc := range decls {
		if dc, ok := dc.(*LogicDecl); ok {
			for _, n := range dc.Names {
				d.logic[n] = dc.Kind
			}
		}
	}
	second := map[string]bool{} // the definitions with a second one, at sets with conditions (oversets.go)
	for _, dc := range decls {
		switch dc := dc.(type) {
		case *DefDecl:
			root, _ := dc.Value.(*Lam)
			body, lifted, err := d.liftClaimed(dc.Name, root, d.term(dc.Value))
			if err != nil {
				return nil, err
			}
			for _, t := range lifted {
				ts = append(ts, placed{dc.At, t})
			}
			def := &Term{Kind: KApp, Kids: []*Term{Name("def"), Name(dc.Name), body}}
			if d.treeOf == nil {
				d.treeOf = map[*Term]Expr{}
			}
			d.treeOf[def] = dc.Value
			d.made(def, dc)
			ts = append(ts, placed{dc.At, def})
			if l, ok := dc.Value.(*Lam); ok && l.Claim != nil {
				ts = append(ts, placed{l.Claim.At, d.sig(dc.Name, l.Claim)})
				for _, t := range d.withConditions(dc.Name, body, l.Claim) {
					ts = append(ts, placed{l.Claim.At, t})
					second[dc.Name] = true
				}
			}
		case *ClaimDecl:
			t := d.sig(dc.Name, dc.Claim)
			d.made(t, dc)
			ts = append(ts, placed{dc.Claim.At, t})
		case *VariantDecl:
			ts = append(ts, placed{dc.At, d.variant(dc)})
		case *ModuleDecl:
			ts = append(ts, placed{dc.At, &Term{Kind: KApp, Kids: []*Term{Name("module"), Name(dc.Path)}}})
		case *UseDecl:
			u := &Term{Kind: KApp, Kids: []*Term{Name("use"), Name(dc.Path)}}
			if dc.As != "" {
				u.Kids = append(u.Kids, Name("as"), Name(dc.As))
			}
			ts = append(ts, placed{dc.At, u})
		case *PubDecl:
			e := &Term{Kind: KApp, Kids: []*Term{Name("pub")}}
			for _, n := range dc.Names {
				e.Kids = append(e.Kids, Name(n))
			}
			ts = append(ts, placed{dc.At, e})
		case *ExportDecl:
			e := &Term{Kind: KApp, Kids: []*Term{Name("export")}}
			for _, n := range dc.Names {
				e.Kids = append(e.Kids, Name(n))
			}
			ts = append(ts, placed{dc.At, e})
		case *LogicDecl:
			e := &Term{Kind: KApp, Kids: []*Term{Name("logic"), Name(dc.Kind)}}
			for _, n := range dc.Names {
				e.Kids = append(e.Kids, Name(n))
			}
			ts = append(ts, placed{dc.At, e})
		case *TermDecl:
			ts = append(ts, placed{dc.At, d.term(dc.E)})
		case *ForeignDecl:
			ts = append(ts, placed{dc.At, d.term(dc.E)})
		}
	}
	for _, dc := range decls {
		if dc, ok := dc.(*LogicDecl); ok {
			e := &Term{Kind: KApp, Kids: []*Term{Name("logic"), Name(dc.Kind)}}
			for _, n := range dc.Names {
				if second[n] {
					e.Kids = append(e.Kids, Name(WithCondition(n)))
				}
			}
			if len(e.Kids) > 2 {
				ts = append(ts, placed{dc.At, e})
			}
		}
	}
	if len(ts) == 0 {
		return nil, nil
	}
	sort.SliceStable(ts, func(i, j int) bool { return ts[i].at < ts[j].at })
	out := make([]*Term, len(ts))
	for i, p := range ts {
		out[i] = p.t
	}
	return out, nil
}

// sig is D of a claim: today's `sig`, which binds its own names. A binder or a
// result the header states no set for claims nothing (ADR 0062 item 8), which
// the core spells `any`, the absence of a type (types.md §3.3): a header that
// claimed one parameter and left another, or left its result, reached D with no
// set and crashed it (shape-2026-10-21).
func (d *desugarer) sig(name string, c *Claim) *Term {
	c = separated(c, d.numbers)
	set := func(e Expr) *Term {
		if e == nil {
			return Name("any")
		}
		return d.term(e)
	}
	// AN UNSTATED PARAMETER IS NO CLAIM, not the claim `Any`, as a result is (below): `x ∈ Any` states the host's whole set of
	// values (ADR 0045), and `x` states nothing, which an entry point may not (ADR 0206). The core spells it `_`, read as `any`
	// marked Unstated, so every reader of the type sees what it did and the entry point's check sees the difference
	pset := func(e Expr) *Term {
		if e == nil && !PlantUnstatedParamIsAny {
			return Name(UnstatedResult)
		}
		return set(e)
	}
	params := &Term{Kind: KApp}
	for _, p := range c.Params {
		if p.Name == "" {
			params.Kids = append(params.Kids, pset(p.Set))
			continue
		}
		set := pset(p.Set)
		if p.IsSet {
			set = Name(GivenSet)
		}
		params.Kids = append(params.Kids, &Term{Kind: KApp, Kids: []*Term{Name(p.Name), set}})
	}
	// AN UNSTATED RESULT IS NO CLAIM, not the claim `Any`: `(Any)` states one
	// result of any set, and a header that states none leaves the arity to
	// the body (book finding 24). The core spells it `_`, read as Unstated.
	result := Name(UnstatedResult)
	if c.Result != nil {
		result = d.term(c.Result)
	}
	// ITS CLAIMS' NUMBERS (claimno.go) ride on the `sig` itself: the first's, and how many of its parameters are a lifted λ's context's, which claim nothing of their own
	head := Name("sig")
	head.Int, head.Index = c.No, c.lent
	t := &Term{Kind: KApp, Kids: []*Term{head, Name(name), params, result}}
	if c.Pre != nil {
		t.Kids = append(t.Kids, &Term{Kind: KApp, Kids: []*Term{Name("where"), d.term(c.Pre)}})
	}
	if c.Post != nil {
		t.Kids = append(t.Kids, ensures(d, c))
	}
	if c.laws {
		t.Kids = append(t.Kids, App(Name(LawsName)))
	}
	if c.ofSets && !c.laws {
		t.Kids = append(t.Kids, App(Name(OfSetsName)))
	}
	if c.inSet {
		t.Kids = append(t.Kids, App(Name(InSetName)))
	}
	if q := packsTerm(c); q != nil {
		t.Kids = append(t.Kids, q)
	}
	if c.Takes != nil {
		t.Kids = append(t.Kids, &Term{Kind: KApp, Kids: []*Term{Name("receive"), d.term(c.Takes)}})
	}
	return t
}

// made remembers which declaration a term is of, whose claims' numbers its form carries.
func (d *desugarer) made(t *Term, dc Decl) {
	if d.declOf == nil {
		d.declOf = map[*Term]Decl{}
	}
	d.declOf[t] = dc
}

// PlantUnstatedParamIsAny spells an unstated parameter `any`, as before: a stated `Any` and no set are one again
// (TestAnEntryPointsAnyIsAStatedSet).
var PlantUnstatedParamIsAny bool

// variant is D of a variant declaration.
func (d *desugarer) variant(v *VariantDecl) *Term {
	var head *Term = Name(v.Name)
	if len(v.Params) > 0 {
		head = &Term{Kind: KApp, Kids: []*Term{Name(v.Name)}}
		for _, p := range v.Params {
			head.Kids = append(head.Kids, Name(p))
		}
	}
	t := &Term{Kind: KApp, Kids: []*Term{Name("variant"), head}}
	for _, it := range v.Items {
		switch {
		case it.Success != "":
			t.Kids = append(t.Kids, &Term{Kind: KApp, Kids: []*Term{Name("success"), Name(it.Success)}})
		case it.Relevant:
			t.Kids = append(t.Kids, &Term{Kind: KApp, Kids: []*Term{Name("relevant")}})
		case it.Payload != nil:
			t.Kids = append(t.Kids, &Term{Kind: KApp, Kids: []*Term{Name(it.Ctor), d.term(it.Payload)}})
		default:
			t.Kids = append(t.Kids, Name(it.Ctor))
		}
	}
	if len(v.Sets) > 0 {
		at := &Term{Kind: KApp, Kids: []*Term{Name("instance")}}
		for _, s := range v.Sets {
			at.Kids = append(at.Kids, d.term(s))
		}
		t.Kids = append(t.Kids, at)
	}
	return t
}

// separated is D of a header's separations (ADR 0084, ADR 0061 item 1). The set
// { x ∈ S : φ } has the characteristic function χ_S ∧ φ, so a binder in it is a
// binder in S and the formula φ of that binder:
//
//	x ∈ {t ∈ S : φ}   ⇝   x ∈ S, where φ[x/t]          a parameter: an obligation at each call
//	(r ∈ {t ∈ S : φ}) ⇝   (r ∈ S), ensure φ[r/t]       the result: a claim decided at the definition
//
// which is ADR 0062 item 1 read backwards: a header is f ∈ Π(x̄ ∈ {x̄ ∈ S̄ : φ}).
// {r ∈ U : ψ}, and a separation on one binder is its share of φ or ψ.
func separated(c *Claim, numbers map[string]ends) *Claim {
	and := func(a, b Expr) Expr {
		if b == nil {
			return a
		}
		return &And{Xs: []Expr{a, b}}
	}
	out := *c
	out.Params = append([]ClaimParam(nil), c.Params...)
	// A SET WRITTEN WITH ∪, ∩ AND ∖ over integer ranges is its normal form, a range or a separation (setalg.go)
	for i, p := range out.Params {
		if s, ok := algebraic(p.Set); ok {
			out.Params[i].Set = s
		}
	}
	if s, ok := algebraic(out.Result); ok {
		out.Result = s
	}
	earlier := map[string]bool{}
	known := map[string]ends{} // what the parameters' sets say of them, for a set that ends at one (telescope.go)
	for n, e := range numbers {
		if !headerNames(c, n) {
			earlier[n], known[n] = false, e
		}
	}
	laws := out.Pre == nil || out.laws
	for i, p := range out.Params {
		known[p.Name] = saidEnds(p.Set, known)
		applied := domainsLifted(p.Set, p.Name, earlier, known)
		if s, claim := arrowLifted(p.Set, p.Name, earlier, known); claim != nil && p.Name != "" {
			p.Set, out.Params[i].Set = s, s
			out.Pre = and(claim, out.Pre)
		}
		if x, s, phi, ok := separation(p.Set); ok && p.Name != "" {
			laws = laws && isArrow(p.Set)
			out.Params[i].Set = s
			out.Pre = and(renameExpr(phi, map[string]string{x: p.Name}), out.Pre)
		}
		// A TELESCOPE, `i ∈ 0..len(a)-1`: a range whose end is a term over
		// the earlier parameters is a separation, lo..hi = {x ∈ ℤ : lo ≤ x ≤
		// hi}, so its set is the range with that end open and its formula a
		// conjunct of the `where` (book finding 9; ADR 0061)
		if s, phi, ok := openRange(p.Set, &Var{Name: p.Name}, earlier); ok && p.Name != "" && !PlantTelescopeRefused {
			out.Params[i].Set = s
			out.Pre, laws = and(phi, out.Pre), false
		}
		// A SEPARATION INSIDE A FORMER, the predicate lifted (lift.go)
		set := out.Params[i].Set
		at, place := lentSet(out.Params[i].Set)
		if s, claim := lifted(opened(at, earlier, known), &Var{Name: p.Name}); claim != nil && p.Name != "" {
			out.Params[i].Set = place(s)
			if !PlantSeparationErased {
				out.Pre, laws = and(claim, out.Pre), false
				if at != set && !PlantPlaceLeftAsItIs { // a place lent is of its set when it is given back too
					_, left := lifted(opened(at, earlier, known), &Var{Name: p.Name + "'"})
					out.Post = and(left, out.Post)
				}
			}
		}
		if applied != nil {
			out.Pre = and(applied, out.Pre)
		}
		earlier[p.Name] = true
	}
	out.laws = laws && out.Pre != nil
	if a, ok := out.Result.(*Apply); ok {
		if v, ok := a.Fn.(*Var); ok && v.Name == "tuple" { // OF SEVERAL RESULTS each has its claim, by its own name, and may say the results before it
			parts := append([]Expr(nil), a.Args...)
			var said []Expr
			for i, s := range parts {
				at, place := lentSet(s)
				name := ResultComponent(i)
				if back := c.Back[i]; back != "" { // the place b handed back, b'
					name = back + "'"
				}
				base, claim := lifted(opened(at, earlier, known), &Var{Name: name})
				if claim != nil {
					parts[i] = place(base)
					said = append(said, claim)
				}
				earlier[name], known[name] = true, saidEnds(s, known)
			}
			out.Result = &Apply{Pos: a.Pos, Fn: a.Fn, Args: parts, No: a.No}
			for i := len(said) - 1; i >= 0 && !PlantSeparationErased; i-- { // in the order written
				out.Post = and(said[i], out.Post)
			}
		}
	}
	if x, s, phi, ok := separation(opened(out.Result, earlier, known)); ok {
		out.Result = s
		out.Post = and(renameExpr(phi, map[string]string{x: ResultName}), out.Post)
	}
	at, place := lentSet(out.Result)
	one := ResultName
	if back := c.Back[0]; back != "" {
		one = back + "'"
	}
	if s, claim := lifted(opened(at, earlier, known), &Var{Name: one}); claim != nil {
		out.Result = place(s)
		if !PlantSeparationErased {
			out.Post = and(claim, out.Post)
		}
	}
	out.ofSets = (c.ofSets || c.laws || c.Pre == nil) && out.Pre != nil
	out.inSet = c.inSet || c.Post == nil && out.Post != nil
	return &out
}

// lentSet is the set of what a lent place holds, a cell's S and a buffer's table of V, and that set as the place's again; any other set is itself.
func lentSet(set Expr) (Expr, func(Expr) Expr) {
	as := func(s Expr) Expr { return s }
	a, ok := set.(*Apply)
	if !ok || len(a.Args) != 1 {
		return set, as
	}
	v, ok := a.Fn.(*Var)
	switch {
	case ok && v.Name == "cell":
		return a.Args[0], func(s Expr) Expr { return &Apply{Pos: a.Pos, Fn: a.Fn, Args: []Expr{s}, No: a.No} }
	case ok && v.Name == "buffer":
		return &Apply{Pos: a.Pos, Fn: &Var{Name: "array", Made: true}, Args: a.Args}, func(s Expr) Expr { return &Apply{Pos: a.Pos, Fn: a.Fn, Args: s.(*Apply).Args, No: a.No} }
	}
	return set, as
}

// PlantPlaceLeftAsItIs asks a set written as a separation of what a lent place holds at the call, and not of what is left in it (TestALentPlaceIsOfItsSetWhenGivenBack).
var PlantPlaceLeftAsItIs bool

// openRange is a range with an end that is no literal, int(lo, hi), as its
// separation: the range with that end infinite, and the formula lo ≤ x, x ≤ hi
// of each such end. A telescope is a dependent product, Π(a ∈ A) Π(i ∈ S(a)),
// so an end may name only the parameters before it (earlier); ok is false for
// an end naming anything else, for any other set, and for a literal range.
func openRange(set Expr, x Expr, earlier map[string]bool) (Expr, Expr, bool) {
	a, isApp := set.(*Apply)
	if !isApp || len(a.Args) != 2 {
		return nil, nil, false
	}
	if v, ok := a.Fn.(*Var); !ok || v.Name != "int" {
		return nil, nil, false
	}
	lo, hi := a.Args[0], a.Args[1]
	dependent := false // an end over the file's numbers alone is one, computed where the module is read
	for _, end := range []Expr{lo, hi} {
		if !literalEnd(end) && !namesOnly(end, earlier) {
			return nil, nil, false
		}
		dependent = dependent || !literalEnd(end) && !namesOnly(end, numbersOf(earlier))
	}
	if !dependent {
		return nil, nil, false
	}
	var phi Expr
	and := func(q Expr) {
		if phi == nil {
			phi = q
		} else {
			phi = &And{Xs: []Expr{phi, q}}
		}
	}
	if !literalEnd(lo) {
		and(&Apply{Fn: &Var{Name: "<="}, Args: []Expr{lo, x}})
		lo = &Var{Name: "-inf"}
	}
	if !literalEnd(hi) {
		and(&Apply{Fn: &Var{Name: "<="}, Args: []Expr{x, hi}})
		hi = &Var{Name: "+inf"}
	}
	if phi == nil {
		return nil, nil, false
	}
	return &Apply{Fn: a.Fn, Args: []Expr{lo, hi}}, phi, true
}

// literalEnd is an end no variable stands in: a literal, an infinity, or an
// arithmetic of literals the reader folds (`2^20`).
func literalEnd(e Expr) bool {
	switch e := e.(type) {
	case *Lit:
		return true
	case *Var:
		return e.Name == "+inf" || e.Name == "-inf"
	case *Apply:
		if _, ok := e.Fn.(*Var); !ok {
			return false
		}
		for _, a := range e.Args {
			if !literalEnd(a) {
				return false
			}
		}
		return true
	}
	return false
}

// PlantTelescopeRefused leaves a range with a term end as it is written, as
// before: `i ∈ 0..len(a)-1` is then no type (TestATelescopeIsASeparation).
var PlantTelescopeRefused bool

// namesOnly says every variable standing in e's arguments is one of names.
func namesOnly(e Expr, names map[string]bool) bool {
	switch e := e.(type) {
	case *Lit:
		return true
	case *Var:
		_, ok := names[e.Name]
		return ok || e.Name == "+inf" || e.Name == "-inf"
	case *Apply:
		if _, ok := e.Fn.(*Var); !ok {
			return false
		}
		for _, a := range e.Args {
			if !namesOnly(a, names) {
				return false
			}
		}
		return true
	}
	return false
}

// ensures is a header's `(ensures φ)`, with `(said result r …)` after φ where the header names its results: each of φ's
// result names and the program's name for it (Sig.Said).
func ensures(d *desugarer, c *Claim) *Term {
	t := App(Name("ensures"), d.term(c.Post))
	if len(c.Said) > 0 && !PlantEnsureUnsaid {
		said := App(Name("said"))
		ks := make([]string, 0, len(c.Said))
		for k := range c.Said {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		for _, k := range ks {
			said.Kids = append(said.Kids, Name(k), Name(c.Said[k]))
		}
		t.Kids = append(t.Kids, said)
	}
	return t
}

// PlantEnsureUnsaid drops the way back to a result's name, so a refusal says `result` where the program named its result.
var PlantEnsureUnsaid bool

// separation is { x ∈ S : φ } taken apart.
func separation(e Expr) (x string, s Expr, phi Expr, ok bool) {
	a, isApp := e.(*Apply)
	if !isApp || len(a.Args) != 3 {
		return "", nil, nil, false
	}
	v, isVar := a.Fn.(*Var)
	b, isBinder := a.Args[0].(*Var)
	if !isVar || v.Name != SepName || !isBinder {
		return "", nil, nil, false
	}
	return b.Name, a.Args[1], a.Args[2], true
}
