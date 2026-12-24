package core

import (
	"fmt"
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
	d.lifting = true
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
			ts = append(ts, placed{dc.At, def})
			if l, ok := dc.Value.(*Lam); ok && l.Claim != nil {
				ts = append(ts, placed{l.Claim.At, d.sig(dc.Name, l.Claim)})
			}
		case *ClaimDecl:
			ts = append(ts, placed{dc.Claim.At, d.sig(dc.Name, dc.Claim)})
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
	c = separated(c)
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
		params.Kids = append(params.Kids, &Term{Kind: KApp, Kids: []*Term{Name(p.Name), pset(p.Set)}})
	}
	// AN UNSTATED RESULT IS NO CLAIM, not the claim `Any`: `(Any)` states one
	// result of any set, and a header that states none leaves the arity to
	// the body (book finding 24). The core spells it `_`, read as Unstated.
	result := Name(UnstatedResult)
	if c.Result != nil {
		result = d.term(c.Result)
	}
	t := &Term{Kind: KApp, Kids: []*Term{Name("sig"), Name(name), params, result}}
	if c.Pre != nil {
		t.Kids = append(t.Kids, &Term{Kind: KApp, Kids: []*Term{Name("where"), d.term(c.Pre)}})
	}
	if c.Post != nil {
		t.Kids = append(t.Kids, ensures(d, c))
	}
	return t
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
	return t
}

// ---- Host declarations (step 1c, ADR 0051 D4) ----

// TermTree is the tree a target file's term reads as: a name, a literal, an
// application of them, or a product `(tuple …)`, which the reader has made a
// Church tuple. A target file's set expressions, claims and host clauses are
// only these, so D(TermTree(t)) is t. Any other λ is refused: no declaration's
// claim holds one, and reading one back would need its body opened.
func TermTree(t *Term) (Expr, error) {
	switch t.Kind {
	case KName:
		return &Var{Name: t.Name}, nil
	case KInt, KDec, KStr, KBool:
		return &Lit{T: t}, nil
	case KApp:
		if len(t.Kids) == 0 {
			return &EmptyList{}, nil
		}
		fn, err := TermTree(t.Kids[0])
		if err != nil {
			return nil, err
		}
		a := &Apply{Fn: fn}
		for i, k := range t.Kids[1:] {
			// A QUANTIFIER'S BINDER (ADR 0145): (#forall S (fn (x) φ)), a host's
			// promise over the buffer it wrote (L5), read back as the parser
			// built it, its body opened on its own name
			if i == 1 && k.Kind == KFn && len(k.Params) == 1 && t.Kids[0].Kind == KName &&
				(t.Kids[0].Name == ForallName || t.Kids[0].Name == ExistsName) {
				body, err := TermTree(k.Body())
				if err != nil {
					return nil, err
				}
				a.Args = append(a.Args, &Lam{Params: k.Params, Body: body})
				continue
			}
			e, err := TermTree(k)
			if err != nil {
				return nil, err
			}
			a.Args = append(a.Args, e)
		}
		return a, nil
	case KFn:
		// THE PRODUCT FORMER, which the reader has already made a Church tuple:
		// `(tuple A B)` reads as `(fn (#k) (#k A B))`, and D's clause for Σ₀'s
		// `tuple` builds exactly that term back.
		if b := t.Closed(); len(t.Params) == 1 && t.Params[0] == TupleBinder && b.Kind == KApp &&
			len(b.Kids) > 0 && b.Kids[0].Kind == KBound && b.Kids[0].Depth == 0 && b.Kids[0].Index == 0 {
			a := &Apply{Fn: &Var{Name: "tuple"}}
			for _, k := range b.Kids[1:] {
				e, err := TermTree(k)
				if err != nil {
					return nil, err
				}
				a.Args = append(a.Args, e)
			}
			return a, nil
		}
	}
	return nil, fmt.Errorf("%s is not a set expression, a claim or a host clause", t)
}

// NamedParam marks a host's parameter whose name is a type former's, `buffer`, `array`, `cell`: a name and its set, and no set.
const NamedParam = "#named"

// ParamTerm is a parameter as a header's datum holds it, `(x S)`, marked where that would read as a former applied.
func ParamTerm(name string, set *Term) *Term {
	t := App(Name(name), set)
	if TypeName(t) != "" && !PlantNameReadAsFormer {
		return App(Name(NamedParam), Name(name), set)
	}
	return t
}

// ParamOf is the parameter of a datum without its mark, and whether it had it.
func ParamOf(t *Term) (*Term, bool) {
	if t.Kind == KApp && len(t.Kids) == 3 && t.Kids[0].Kind == KName && t.Kids[0].Name == NamedParam {
		return App(t.Kids[1], t.Kids[2]), true
	}
	return t, false
}

// PlantNameReadAsFormer reads it as the former, as before: WebGL's bindBuffer asked for a table of buffers (TestAHostsParameterNamedAsAFormer).
var PlantNameReadAsFormer bool

// HostSig is D of a host definition: today's target-file `sig`, a usage mode
// written back as the type former it was spelled with — a linear table as
// `(buffer V)`, an inout parameter as `(cell T)`, and a variadic list of them as
// `(array (cell T))` (ADR 0050, decision 2).
func HostSig(def *DefDecl) *Term {
	d := newDesugarer()
	l := HostLam(def)
	c, h := l.Claim, def.Host
	variadic := false
	for _, m := range h.Markers {
		variadic = variadic || m == "variadic"
	}
	params := &Term{Kind: KApp}
	for i, p := range c.Params {
		set := p.Set
		switch {
		case p.Mode == Linear:
			set = formed("buffer", set.(*Apply).Args[0])
		case p.Mode == InOut && variadic && i == len(c.Params)-1:
			set = formed("array", formed("cell", set.(*Apply).Args[0]))
		case p.Mode == InOut:
			set = formed("cell", set)
		}
		if p.Name == "" {
			params.Kids = append(params.Kids, d.term(set))
		} else {
			params.Kids = append(params.Kids, ParamTerm(p.Name, d.term(set)))
		}
	}
	res := c.Result
	switch {
	case len(c.ResultModes) == 1 && c.ResultModes[0] == Linear:
		res = formed("buffer", res.(*Apply).Args[0])
	case len(c.ResultModes) > 1:
		t := res.(*Apply)
		comps := append([]Expr(nil), t.Args...)
		for i, m := range c.ResultModes {
			if m == Linear {
				comps[i] = formed("buffer", comps[i].(*Apply).Args[0])
			}
		}
		res = &Apply{Fn: t.Fn, Args: comps}
	}
	result := d.term(res)
	// A head that binds its static parameters, the outer λ's (spec/typevalues.md §4).
	head := Name(def.Name)
	if outer := def.Value.(*Lam); outer != l {
		head = App(Name(def.Name))
		for _, p := range outer.Claim.Params {
			if p.Set == nil {
				head.Kids = append(head.Kids, Name(p.Name))
			} else {
				head.Kids = append(head.Kids, App(Name(p.Name), d.term(p.Set)))
			}
		}
	}
	t := &Term{Kind: KApp, Kids: []*Term{Name("sig"), head, params, result}}
	for _, m := range h.Markers {
		t.Kids = append(t.Kids, Name(m))
	}
	if c.Pre != nil {
		t.Kids = append(t.Kids, App(Name("where"), d.term(c.Pre)))
	}
	if c.Post != nil {
		t.Kids = append(t.Kids, ensures(d, c))
	}
	for _, ip := range h.InPlace {
		t.Kids = append(t.Kids, App(Name("inplace"), Int(int64(ip[0])), Int(int64(ip[1]))))
	}
	if len(h.Kept) > 0 {
		kept := []*Term{Name("kept")}
		for _, i := range h.Kept {
			kept = append(kept, Int(int64(i)))
		}
		t.Kids = append(t.Kids, App(kept[0], kept[1:]...))
	}
	if len(h.Outs) > 0 {
		outs := []*Term{Name("outs")}
		for _, i := range h.Outs {
			outs = append(outs, Int(int64(i)))
		}
		t.Kids = append(t.Kids, App(outs[0], outs[1:]...))
	}
	for _, w := range []struct {
		word string
		of   [][]int
	}{{"over", h.Over}, {"calls-len", h.CallsLen}} {
		for _, o := range w.of {
			kids := []*Term{Name(w.word)}
			for _, i := range o {
				kids = append(kids, Int(int64(i)))
			}
			t.Kids = append(t.Kids, App(kids[0], kids[1:]...))
		}
	}
	host := App(Name("host"), Name(h.Kind), Str(h.Template))
	for _, k := range h.Clauses {
		host.Kids = append(host.Kids, d.term(k))
	}
	t.Kids = append(t.Kids, host)
	return t
}

// HostLam is a host definition's λ, the one whose body is the host's: the
// definition's value, or, under static parameters, the body of the static λ
// that binds them (spec/typevalues.md §4).
func HostLam(def *DefDecl) *Lam {
	l := def.Value.(*Lam)
	if inner, ok := l.Body.(*Lam); ok {
		return inner
	}
	return l
}

// formed is a type former applied to one set, `(buffer V)`.
func formed(name string, x Expr) Expr { return &Apply{Fn: &Var{Name: name}, Args: []Expr{x}} }

// separated is D of a header's separations (ADR 0084, ADR 0061 item 1). The set
// { x ∈ S : φ } has the characteristic function χ_S ∧ φ, so a binder in it is a
// binder in S and the formula φ of that binder:
//
//	x ∈ {t ∈ S : φ}   ⇝   x ∈ S, where φ[x/t]          a parameter: an obligation at each call
//	(r ∈ {t ∈ S : φ}) ⇝   (r ∈ S), ensure φ[r/t]       the result: a claim decided at the definition
//
// which is ADR 0062 item 1 read backwards: a header is f ∈ Π(x̄ ∈ {x̄ ∈ S̄ : φ}).
// {r ∈ U : ψ}, and a separation on one binder is its share of φ or ψ.
func separated(c *Claim) *Claim {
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
	for i, p := range out.Params {
		if x, s, phi, ok := separation(p.Set); ok && p.Name != "" {
			out.Params[i].Set = s
			out.Pre = and(renameExpr(phi, map[string]string{x: p.Name}), out.Pre)
		}
		// A TELESCOPE, `i ∈ 0..len(a)-1`: a range whose end is a term over
		// the earlier parameters is a separation, lo..hi = {x ∈ ℤ : lo ≤ x ≤
		// hi}, so its set is the range with that end open and its formula a
		// conjunct of the `where` (book finding 9; ADR 0061)
		if s, phi, ok := openRange(p.Set, &Var{Name: p.Name}, earlier); ok && p.Name != "" && !PlantTelescopeRefused {
			out.Params[i].Set = s
			out.Pre = and(phi, out.Pre)
		}
		// A SEPARATION INSIDE A FORMER, the predicate lifted (lift.go)
		if s, claim := lifted(out.Params[i].Set, &Var{Name: p.Name}); claim != nil && p.Name != "" {
			out.Params[i].Set = s
			if !PlantSeparationErased {
				out.Pre = and(claim, out.Pre)
			}
		}
		earlier[p.Name] = true
	}
	if x, s, phi, ok := separation(out.Result); ok {
		out.Result = s
		out.Post = and(renameExpr(phi, map[string]string{x: ResultName}), out.Post)
	}
	if s, claim := lifted(out.Result, &Var{Name: ResultName}); claim != nil {
		out.Result = s
		if !PlantSeparationErased {
			out.Post = and(claim, out.Post)
		}
	}
	return &out
}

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
	for _, end := range []Expr{lo, hi} {
		if !literalEnd(end) && !namesOnly(end, earlier) {
			return nil, nil, false
		}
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
		return names[e.Name] || e.Name == "+inf" || e.Name == "-inf"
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
