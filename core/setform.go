package core

// EVERY SET IS A BASE AND ONE FORMULA, {x ∈ B : φ}, and the operators are membership (ADR 0308 item 3), χ a homomorphism from sets to formulas:
//
//	{x ∈ {x ∈ B : φ} : ψ}         = {x ∈ B : φ ∧ ψ}
//	{x ∈ A : φ} ∩ {x ∈ B : ψ}     = {x ∈ A ∩ B : φ ∧ ψ}
//	{x ∈ A : φ} ∪ {x ∈ B : ψ}     = {x ∈ A ⊔ B : χ_A ∧ φ ∨ χ_B ∧ ψ}        A ⊔ B the least base above both
//	{x ∈ A : φ} ∖ {x ∈ B : ψ}     = {x ∈ A : φ ∧ ¬(χ_B ∧ ψ)}
//
// A base is a set with no formula of its own at its top: a range, a set by its name, and a product, a record's or a table's of parts. Two of one shape meet part by part, a product of
// sets being what it is by its parts, and are joined part by part to what holds both. Two of different shapes have no element in common, and none of these is written of them:
// each is refused where the header is read. Ranges with ends that are numbers keep the normal form they had (algebraic), of which this is the rest.

// setBinder is the element a set's one formula speaks of.
const setBinder = "#n"

// formOf is e as its base and what is asked of setBinder, nil where nothing is; ok false where no such form is known.
func formOf(e Expr) (base, phi Expr, ok bool) {
	if x, s, psi, sep := separation(e); sep {
		base, phi, ok = formOf(s)
		if !ok {
			return nil, nil, false
		}
		psi, ok = substExpr(psi, map[string]Expr{x: &Var{Name: setBinder}})
		return base, bothOf(phi, psi), ok
	}
	op, a, b := setOperator(e)
	if op == "" {
		return e, nil, true
	}
	if r, ok := exprRegion(e); ok && len(r) == 1 {
		return rangeExpr(r[0]), nil, true
	}
	if ts := tagsOf(b); ts != nil && op != "∪" && tagsOf(a) == nil && !PlantConstructorIsNoSet { // `Color ∖ 'blue`, `Color ∩ ('red ∪ 'green)`: the constructors are its values
		base, phi, ok = formOf(a)
		return base, bothOf(phi, isOneOf(ts, op == "∩")), ok && mayHoldTags(base)
	}
	aBase, aPhi, ok1 := formOf(a)
	bBase, bPhi, ok2 := formOf(b)
	if !ok1 || !ok2 {
		return nil, nil, false
	}
	x := &Var{Name: setBinder}
	switch op {
	case "∩":
		base, asks, ok := meetOf(aBase, bBase)
		return base, bothOf(asks, bothOf(aPhi, bPhi)), ok
	case "∪":
		base, ok := hullOf(aBase, bBase)
		if !ok {
			return nil, nil, false
		}
		one, two := bothOf(chiOf(aBase, base, x), aPhi), bothOf(chiOf(bBase, base, x), bPhi)
		if one == nil || two == nil {
			return base, nil, true // one of them is the whole of it
		}
		return base, &Or{Xs: []Expr{one, two}}, true
	}
	if _, ok := hullOf(aBase, bBase); !ok { // ∖ of two that have no element in common is the first: written by mistake, and refused as the others are
		return nil, nil, false
	}
	out := bothOf(chiOf(bBase, aBase, x), bPhi)
	if out == nil {
		return nil, nil, false // nothing is left
	}
	return aBase, bothOf(aPhi, &Not{X: out}), true
}

// tagsOf are the constructors a set is written of, `'red` or `'red ∪ 'green`, nil where it is any other. One with a payload is no value but many, and is not read here.
func tagsOf(e Expr) []Expr {
	if v, ok := e.(*Var); ok && v.Tag {
		return []Expr{e}
	}
	if op, a, b := setOperator(e); op == "∪" {
		if as, bs := tagsOf(a), tagsOf(b); as != nil && bs != nil {
			return append(as[:len(as):len(as)], bs...)
		}
	}
	return nil
}

// PlantConstructorIsNoSet leaves `Color ∖ 'blue` unread, as before (TestTheOperatorsOnSetsAreMembership).
var PlantConstructorIsNoSet bool

// mayHoldTags is whether a base may be a variant's: it is by its name, or by its name at its sets.
func mayHoldTags(b Expr) bool {
	if v, ok := b.(*Var); ok {
		return v.Name != "int" && v.Name != "string" && v.Name != "bool" && v.Name != F64Name
	}
	_, parts, _ := partsOf(b)
	return !isInts(b) && parts == nil && !isArrow(b)
}

// isOneOf is whether setBinder is one of the values, or is none of them.
func isOneOf(vs []Expr, one bool) Expr {
	var out []Expr
	for _, v := range vs {
		var is Expr = &Apply{Fn: &Var{Name: "="}, Args: []Expr{&Var{Name: setBinder}, v}}
		if !one {
			is = &Not{X: is}
		}
		out = append(out, is)
	}
	switch {
	case len(out) == 1:
		return out[0]
	case one:
		return &Or{Xs: out}
	}
	return &And{Xs: out}
}

// algebraicWithin is a set made of others, a table's, a record's, a function's or a variant's at its sets, with each operator inside it as its normal form; ok false where there is none.
func algebraicWithin(e Expr) (Expr, bool) {
	a, ok := e.(*Apply)
	if !ok || PlantSetOperatorsOfRanges || isInts(e) {
		return nil, false
	}
	args, some := a.Args, false
	for i, x := range a.Args {
		if _, _, _, sep := separation(e); sep && i != 1 { // of {x ∈ S : φ}, S alone is a set
			continue
		}
		if n, ok := algebraic(x); ok {
			if !some {
				args, some = append([]Expr(nil), a.Args...), true
			}
			args[i] = n
		}
	}
	out := *a
	out.Args = args
	if x, s, phi, sep := separation(&out); sep && !PlantLawfulSetOnce { // one of a separation is one, so that what is asked is asked of the parameter and named by it
		if y, base, psi, more := separation(s); more {
			if q, ok := substExpr(psi, map[string]Expr{y: &Var{Name: x}}); ok {
				out.Args = []Expr{args[0], base, bothOf(q, phi)}
				return &out, true
			}
		}
	}
	return &out, some
}

// baseOf is what a set's separations and operators are of.
func baseOf(e Expr) Expr {
	if PlantLawfulSetOnce {
		if _, s, _, ok := separation(e); ok {
			return s
		}
		return e
	}
	for {
		if _, s, _, ok := separation(e); ok {
			e = s
		} else if n, ok := algebraic(e); ok && separated1(n) {
			e = n
		} else {
			return e
		}
	}
}

func separated1(e Expr) bool { _, _, _, ok := separation(e); return ok }

// flat is a set as its base and the one formula asked of x, in the order written: of {x ∈ {y ∈ B : φ} : ψ}, x, B and φ[x/y] ∧ ψ. sep is whether anything is asked.
func flat(e Expr) (x string, base, phi Expr, sep bool) {
	if n, ok := algebraic(e); ok {
		e = n
	}
	x, s, phi, sep := separation(e)
	if !sep {
		return "", e, nil, false
	}
	if PlantLawfulSetOnce {
		return x, s, phi, true
	}
	y, base, psi, more := flat(s)
	if !more {
		return x, base, phi, true
	}
	if q, ok := substExpr(psi, map[string]Expr{y: &Var{Name: x}}); ok {
		return x, base, bothOf(q, phi), true
	}
	return x, s, phi, true
}

// PlantLawfulSetOnce narrows a set of records of functions that has laws by nothing more, as before (TestASetWithLawsIsNarrowed).
var PlantLawfulSetOnce bool

// setOperator is a set written with one of the three operators, "" for any other.
func setOperator(e Expr) (string, Expr, Expr) {
	a, ok := e.(*Apply)
	if !ok || len(a.Args) != 2 {
		return "", nil, nil
	}
	if v, ok := a.Fn.(*Var); ok && (v.Name == "∪" || v.Name == "∩" || v.Name == "∖") {
		return v.Name, a.Args[0], a.Args[1]
	}
	return "", nil, nil
}

func bothOf(a, b Expr) Expr {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	}
	return &And{Xs: []Expr{a, b}}
}

// sameSet is whether two bases are written alike, the names of a function's parameters aside.
func sameSet(a, b Expr) bool {
	x, y := a, b
	if isArrow(a) && isArrow(b) {
		x, y = arrowUnnamed(a), arrowUnnamed(b)
	}
	return newDesugarer().term(x).String() == newDesugarer().term(y).String()
}

func arrowUnnamed(e Expr) Expr {
	a, ok := e.(*Apply)
	if !ok || len(a.Args) != 4 {
		return e
	}
	out := *a
	out.Args = a.Args[:3]
	return &out
}

// isInts is whether a base is ℤ or a range of it, whatever its ends.
func isInts(e Expr) bool {
	switch e := e.(type) {
	case *Var:
		return e.Name == "int"
	case *Apply:
		v, ok := e.Fn.(*Var)
		return ok && v.Name == "int" && len(e.Args) == 2
	}
	return false
}

// partsOf are the sets a product, a record's or a table's is made of, and it made again of others; nil for any other set. Two are of one shape where their keys are equal.
func partsOf(e Expr) (key string, parts []Expr, of func([]Expr) Expr) {
	a, ok := e.(*Apply)
	if !ok {
		return "", nil, nil
	}
	v, ok := a.Fn.(*Var)
	if !ok {
		return "", nil, nil
	}
	again := func(head []Expr) func([]Expr) Expr {
		return func(ps []Expr) Expr {
			out := *a
			out.Args = append(append([]Expr(nil), head...), ps...)
			return &out
		}
	}
	if labels, sets := recSet(e); labels != nil {
		return a.Args[0].(*Lit).T.Str, sets, again(a.Args[:1])
	}
	if v.Name == "tuple" || v.Name == "array" && len(a.Args) == 1 {
		return v.Name + itoa(len(a.Args)), a.Args, again(nil)
	}
	return "", nil, nil
}

// meetOf is A ∩ B of two bases, and what of B is asked apart: a range that ends at a term is met by its formula.
func meetOf(a, b Expr) (base, asks Expr, ok bool) {
	if sameSet(a, b) {
		return a, nil, true
	}
	if isInts(a) && isInts(b) {
		both := &Apply{Fn: &Var{Name: "∩"}, Args: []Expr{a, b}}
		if r, ok := exprRegion(both); ok {
			if len(r) == 0 {
				return rangeExpr(emptyInterval()), nil, true
			}
			return rangeExpr(r[0]), nil, true
		}
		return a, chiOf(b, a, &Var{Name: setBinder}), true
	}
	ka, as, of := partsOf(a)
	kb, bs, _ := partsOf(b)
	if as == nil || ka != kb || len(as) != len(bs) {
		return nil, nil, false
	}
	out := make([]Expr, len(as))
	for i := range as {
		base, phi, ok := formOf(&Apply{Fn: &Var{Name: "∩"}, Args: []Expr{as[i], bs[i]}})
		if !ok {
			return nil, nil, false
		}
		out[i] = separate(base, phi)
	}
	return of(out), nil, true
}

// PlantOperatorsBaseAlone keeps a set's base and forgets what else is asked of its elements (TestTheOperatorsOnSetsAreMembership).
var PlantOperatorsBaseAlone bool

func separate(base, phi Expr) Expr {
	if phi == nil || PlantOperatorsBaseAlone {
		return base
	}
	return &Apply{Fn: &Var{Name: SepName}, Args: []Expr{&Var{Name: setBinder}, base, phi}}
}

// hullOf is the least base above two.
func hullOf(a, b Expr) (Expr, bool) {
	if sameSet(a, b) {
		return a, true
	}
	if isInts(a) && isInts(b) {
		if r, ok := exprRegion(&Apply{Fn: &Var{Name: "∪"}, Args: []Expr{a, b}}); ok && len(r) > 0 {
			return rangeExpr(interval{r[0].lo, r[len(r)-1].hi}), true
		}
		return &Var{Name: "int", Made: true}, true
	}
	ka, as, of := partsOf(a)
	kb, bs, _ := partsOf(b)
	if as == nil || ka != kb || len(as) != len(bs) {
		return nil, false
	}
	out := make([]Expr, len(as))
	for i := range as {
		x, _, ok1 := formOf(as[i])
		y, _, ok2 := formOf(bs[i])
		if !ok1 || !ok2 {
			return nil, false
		}
		h, ok := hullOf(x, y)
		if !ok {
			return nil, false
		}
		out[i] = h
	}
	return of(out), true
}

// chiOf is x ∈ A for an x of the base H, nil where every one is.
func chiOf(a, h, x Expr) Expr {
	if sameSet(a, h) {
		return nil
	}
	if isInts(a) {
		return rangeAsks(a, x)
	}
	_, claim := lifted(rangesAsked(a), x)
	return claim
}

// rangeAsks is what a range asks of x, nil where it is ℤ.
func rangeAsks(a, x Expr) Expr {
	r, ok := a.(*Apply)
	if !ok {
		return nil
	}
	var out Expr
	if v, ok := r.Args[0].(*Var); !ok || v.Name != "-inf" {
		out = &Apply{Fn: &Var{Name: "<="}, Args: []Expr{r.Args[0], x}}
	}
	if v, ok := r.Args[1].(*Var); !ok || v.Name != "+inf" {
		out = bothOf(out, &Apply{Fn: &Var{Name: "<="}, Args: []Expr{x, r.Args[1]}})
	}
	return out
}

// rangesAsked is a set of parts with each range in it a separation of ℤ, so that what is lifted out of it is the whole of its membership.
func rangesAsked(e Expr) Expr {
	if isInts(e) {
		return separate(&Var{Name: "int", Made: true}, rangeAsks(e, &Var{Name: setBinder}))
	}
	if x, s, phi, ok := separation(e); ok {
		return &Apply{Fn: &Var{Name: SepName}, Args: []Expr{&Var{Name: x}, rangesAsked(s), phi}}
	}
	_, parts, of := partsOf(e)
	if parts == nil {
		return e
	}
	out := make([]Expr, len(parts))
	for i, p := range parts {
		out[i] = rangesAsked(p)
	}
	return of(out)
}
