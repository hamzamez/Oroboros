package core

import (
	"fmt"
	"math/big"
)

// A REPLACEMENT, `set { e : x ∈ S, … }` (ADR 0061 item 2, ADR 0229): the values of e as its binders range over their sets, Fraenkel's image. Its
// characteristic function is an existential,
//
//	{e : x̄ ∈ S̄} = {y ∈ B : ∃ x̄ ∈ S̄ : y = e}        B any set that holds e's values
//
// so it is a separation, and everything a separation reaches it reaches: a header, a binder, a former (lift.go). What is left to choose is B,
// which is all a representation sees, and B is the least set this reader can name that holds the image:
//
//	e = ±x + c, x a range                  that range itself, and no ∃
//	e = a·x + c over integers              the hull, and a | y − c
//	e = (p·x + c) / d, p = ±1              the grid fixed(d, …) between the image's ends (numbers.md §2)
//	e of +, −, ·, /, % over integers       the hull of e's values by intervals, ℤ where one is unbounded
//
// (#image e x₁ S₁ …) is the former as written; imageSet is its normal form, taken where a set is read (parser.set), once a set-valued function's
// parameters have their arguments.
const ImageName = "#image"

func isImage(e Expr) ([]Expr, bool) {
	a, ok := e.(*Apply)
	if !ok {
		return nil, false
	}
	v, ok := a.Fn.(*Var)
	return a.Args, ok && v.Name == ImageName
}

// imageSet is the normal form of a replacement whose binders' sets are already sets: a range, a grid, or a separation.
func (p *parser) imageSet(args []Expr) (Expr, error) {
	e := args[0]
	type binder struct {
		x      string
		lo, hi *big.Rat // nil where infinite
		phi    Expr     // what else its set says of x
		set    Expr     // its range, as a quantifier writes it
	}
	var bs []binder
	in := map[string]int{}
	for i := 1; i+1 < len(args); i += 2 {
		b := binder{x: args[i].(*Var).Name}
		if _, dup := in[b.x]; dup {
			return nil, fmt.Errorf("a replacement binds %s twice", Spell(b.x))
		}
		s := args[i+1]
		for {
			y, base, phi, ok := separation(s)
			if !ok {
				break
			}
			phi = renameExpr(phi, map[string]string{y: b.x})
			if b.phi == nil {
				b.phi = phi
			} else {
				b.phi = &And{Xs: []Expr{phi, b.phi}}
			}
			s = base
		}
		g, lo, hi, ok := gridOfExpr(rangeAsWritten(s))
		if !ok || g.Kind != 'z' {
			return nil, fmt.Errorf("a replacement's binder ranges over integers, `set { e : %s ∈ 0..9 }`, and %s's set is %s (ADR 0229)", Spell(b.x), Spell(b.x), p.showSet(s))
		}
		b.lo, b.hi, b.set = lo, hi, rangeAsWritten(s)
		in[b.x] = len(bs)
		bs = append(bs, b)
	}
	box := func(x string) (imageIV, bool) {
		if i, ok := in[x]; ok {
			return imageIV{bs[i].lo, bs[i].hi}, true
		}
		return imageIV{}, false
	}
	y := "y"
	for k, used := 1, (&Apply{Fn: &Var{Name: "#"}, Args: args}); mentionsVar(used, y); k++ {
		y = fmt.Sprintf("y%d", k)
	}
	exists := func() Expr {
		f := Expr(&Apply{Fn: &Var{Name: "="}, Args: []Expr{&Var{Name: y}, e}})
		for i := len(bs) - 1; i >= 0; i-- {
			if bs[i].phi != nil {
				f = &And{Xs: []Expr{bs[i].phi, f}}
			}
			f = &Apply{Fn: &Var{Name: ExistsName}, Args: []Expr{bs[i].set, &Lam{Params: []string{bs[i].x}, Body: f}}}
		}
		return f
	}
	if a, x, c, ok := p.linearIn(e, in); ok && len(bs) == 1 && x != "" {
		b := bs[0]
		ends := imageIV{b.lo, b.hi}.scale(a).shift(c)
		d := new(big.Int).Set(a.Denom())
		whole := new(big.Rat).Mul(c, new(big.Rat).SetInt(d)).IsInt()
		switch {
		case a.IsInt() && c.IsInt() && new(big.Int).Abs(a.Num()).Cmp(big.NewInt(1)) == 0 && b.phi == nil:
			return ends.set(), nil
		case a.IsInt() && c.IsInt() && b.phi == nil:
			// {a·x + c : x ∈ lo..hi} = {y between its ends : a | y − c}: no ∃, so it is decided by one remainder, and may be tested
			by := &Lit{T: bigLiteral(new(big.Int).Abs(a.Num()).String())}
			var off Expr = &Var{Name: y}
			if c.Sign() != 0 {
				off = &Apply{Fn: &Var{Name: "-"}, Args: []Expr{off, &Lit{T: bigLiteral(c.Num().String())}}}
			}
			zero := func(e Expr) Expr { return &Apply{Fn: &Var{Name: "="}, Args: []Expr{e, &Lit{T: Int(0)}}} }
			return &Apply{Fn: &Var{Name: SepName}, Args: []Expr{&Var{Name: y}, ends.set(), zero(&Apply{Fn: &Var{Name: "%"}, Args: []Expr{off, by}})}}, nil
		case a.IsInt() && c.IsInt():
		case !whole || new(big.Int).Abs(a.Num()).Cmp(big.NewInt(1)) != 0 || b.phi != nil:
			return nil, fmt.Errorf("the values of a replacement are a grid of numbers where its formula is x ÷ d + c, d and c·d integers, and `set { %s : … }` "+
				"is not one: write the grid and its condition, set { y ∈ fixed(d, lo..hi) : … } (numbers.md §2)", ShowTerm(DesugarFor(e)))
		case ends.lo == nil || ends.hi == nil:
			return nil, fmt.Errorf("a grid of numbers lies between two ends (numbers.md §2), and %s's set has none", Spell(b.x))
		default: // the grid (1/d)ℤ between the image's ends, whose own ends are integers
			lo, hi := ratFloor(ends.lo), ratCeil(ends.hi)
			grid := &Apply{Fn: &Var{Name: FixedSetName, Made: true}, Args: []Expr{&Lit{T: bigLiteral(d.String())},
				&Apply{Fn: &Var{Name: "int", Made: true}, Args: []Expr{&Lit{T: bigLiteral(lo.String())}, &Lit{T: bigLiteral(hi.String())}}}}}
			var phi []Expr
			at := func(q *big.Rat) Expr { return &Lit{T: Decimal(DecOfRat(q))} }
			if !ends.lo.IsInt() {
				phi = append(phi, &Apply{Fn: &Var{Name: "<="}, Args: []Expr{at(ends.lo), &Var{Name: y}}})
			}
			if !ends.hi.IsInt() {
				phi = append(phi, &Apply{Fn: &Var{Name: "<="}, Args: []Expr{&Var{Name: y}, at(ends.hi)}})
			}
			switch len(phi) {
			case 0:
				return grid, nil
			case 1:
				return &Apply{Fn: &Var{Name: SepName}, Args: []Expr{&Var{Name: y}, grid, phi[0]}}, nil
			}
			return &Apply{Fn: &Var{Name: SepName}, Args: []Expr{&Var{Name: y}, grid, &And{Xs: phi}}}, nil
		}
	}
	hull, ok := p.imageHull(e, box)
	if !ok {
		return nil, fmt.Errorf("a replacement's values are integers, or a grid of numbers: the set of `%s` is not found from its formula, so write it, "+
			"set { y ∈ S : ∃ … : y == %s } (ADR 0229)", ShowTerm(DesugarFor(e)), ShowTerm(DesugarFor(e)))
	}
	return &Apply{Fn: &Var{Name: SepName}, Args: []Expr{&Var{Name: y}, hull.set(), exists()}}, nil
}

// DesugarFor is D of an expression for a message.
func DesugarFor(e Expr) *Term { return newDesugarer().term(e) }

func (p *parser) showSet(e Expr) string { return ShowSet(TypeTerm(newDesugarer().term(e))) }

// rangeAsWritten is a range as a quantifier writes its set, lo..hi, where a header's is (int lo hi); any other set as it is.
func rangeAsWritten(s Expr) Expr {
	if a, ok := s.(*Apply); ok && len(a.Args) == 2 {
		if v, ok := a.Fn.(*Var); ok && v.Name == "int" {
			inf := func(e Expr, n string) bool { w, ok := e.(*Var); return ok && w.Name == n }
			if inf(a.Args[0], "-inf") && inf(a.Args[1], "+inf") {
				return &Var{Name: "Int"}
			}
			return &Apply{Fn: &Var{Name: ".."}, Args: a.Args}
		}
	}
	if v, ok := s.(*Var); ok && v.Name == "int" {
		return &Var{Name: "Int"}
	}
	return s
}

func mentionsVar(e Expr, x string) bool {
	found := false
	var walk func(e Expr)
	walk = func(e Expr) {
		switch t := e.(type) {
		case *Var:
			found = found || t.Name == x
		case *Apply:
			walk(t.Fn)
			for _, a := range t.Args {
				walk(a)
			}
		case *Lam:
			for _, q := range t.Params {
				found = found || q == x
			}
			walk(t.Body)
		case *And:
			for _, a := range t.Xs {
				walk(a)
			}
		case *Or:
			for _, a := range t.Xs {
				walk(a)
			}
		case *If:
			walk(t.C)
			walk(t.A)
			walk(t.B)
		case *Not:
			walk(t.X)
		}
	}
	walk(e)
	return found
}

// linearIn is e as a·x + c over one of the binders, x "" where e is a constant; ok false where it is neither.
func (p *parser) linearIn(e Expr, in map[string]int) (a *big.Rat, x string, c *big.Rat, ok bool) {
	zero := new(big.Rat)
	if v, isVar := e.(*Var); isVar {
		if _, bound := in[v.Name]; bound {
			return big.NewRat(1, 1), v.Name, zero, true
		}
		if n, known := p.consts[v.Name]; known {
			return zero, "", new(big.Rat).SetInt(n), true
		}
		return nil, "", nil, false
	}
	if q, isConst := constRat(e); isConst {
		return zero, "", q, true
	}
	t, isApp := e.(*Apply)
	if !isApp || len(t.Args) != 2 {
		return nil, "", nil, false
	}
	f, isVar := t.Fn.(*Var)
	if !isVar {
		return nil, "", nil, false
	}
	a1, x1, c1, ok1 := p.linearIn(t.Args[0], in)
	a2, x2, c2, ok2 := p.linearIn(t.Args[1], in)
	if !ok1 || !ok2 || x1 != "" && x2 != "" && x1 != x2 {
		return nil, "", nil, false
	}
	if x1 == "" {
		x1 = x2
	}
	done := func(a, c *big.Rat) (*big.Rat, string, *big.Rat, bool) {
		if a.Sign() == 0 {
			return zero, "", c, true
		}
		return a, x1, c, true
	}
	switch f.Name {
	case "+":
		return done(new(big.Rat).Add(a1, a2), new(big.Rat).Add(c1, c2))
	case "-":
		return done(new(big.Rat).Sub(a1, a2), new(big.Rat).Sub(c1, c2))
	case "*":
		if a1.Sign() != 0 && a2.Sign() != 0 {
			return nil, "", nil, false
		}
		k, b, c := c1, a2, c2
		if a1.Sign() != 0 {
			k, b, c = c2, a1, c1
		}
		return done(new(big.Rat).Mul(k, b), new(big.Rat).Mul(k, c))
	case QuoName:
		if a2.Sign() != 0 || c2.Sign() == 0 {
			return nil, "", nil, false
		}
		return done(new(big.Rat).Quo(a1, c2), new(big.Rat).Quo(c1, c2))
	}
	return nil, "", nil, false
}

// imageIV is an interval of ℚ, an end nil where it is infinite.
type imageIV struct{ lo, hi *big.Rat }

func (v imageIV) scale(k *big.Rat) imageIV {
	by := func(x *big.Rat) *big.Rat {
		if x == nil {
			return nil
		}
		return new(big.Rat).Mul(x, k)
	}
	if k.Sign() < 0 {
		return imageIV{by(v.hi), by(v.lo)}
	}
	return imageIV{by(v.lo), by(v.hi)}
}

func (v imageIV) shift(c *big.Rat) imageIV {
	by := func(x *big.Rat) *big.Rat {
		if x == nil {
			return nil
		}
		return new(big.Rat).Add(x, c)
	}
	return imageIV{by(v.lo), by(v.hi)}
}

// set is the range between v's ends, each an integer.
func (v imageIV) set() Expr {
	if v.lo == nil && v.hi == nil {
		return &Var{Name: "int", Made: true}
	}
	end := func(x *big.Rat, inf string) Expr {
		if x == nil {
			return &Var{Name: inf}
		}
		return endExpr(x.Num(), inf)
	}
	return &Apply{Fn: &Var{Name: "int", Made: true}, Args: []Expr{end(v.lo, "-inf"), end(v.hi, "+inf")}}
}

func ratFloor(q *big.Rat) *big.Int { // ⌊q⌋: Div is Euclid's, the denominator positive
	return new(big.Int).Div(q.Num(), q.Denom())
}

func ratCeil(q *big.Rat) *big.Int {
	return new(big.Int).Neg(ratFloor(new(big.Rat).Neg(q)))
}

// imageHull is the interval of an integer formula's values, ok false where the formula is not one this reads. A name it does not know, a header's
// earlier parameter, is any integer.
func (p *parser) imageHull(e Expr, box func(string) (imageIV, bool)) (imageIV, bool) {
	point := func(q *big.Rat) (imageIV, bool) { return imageIV{q, q}, q.IsInt() }
	switch t := e.(type) {
	case *Var:
		if v, ok := box(t.Name); ok {
			return v, true
		}
		if n, ok := p.consts[t.Name]; ok {
			return point(new(big.Rat).SetInt(n))
		}
		return imageIV{}, true
	case *Lit:
		if q, ok := constRat(e); ok {
			return point(q)
		}
		return imageIV{}, false
	case *If:
		a, ok1 := p.imageHull(t.A, box)
		b, ok2 := p.imageHull(t.B, box)
		return a.join(b), ok1 && ok2
	case *Apply:
		f, isVar := t.Fn.(*Var)
		if !isVar || len(t.Args) != 2 {
			return imageIV{}, false
		}
		a, ok1 := p.imageHull(t.Args[0], box)
		b, ok2 := p.imageHull(t.Args[1], box)
		if !ok1 || !ok2 {
			return imageIV{}, false
		}
		add := func(x, y *big.Rat) *big.Rat {
			if x == nil || y == nil {
				return nil
			}
			return new(big.Rat).Add(x, y)
		}
		switch f.Name {
		case "+":
			return imageIV{add(a.lo, b.lo), add(a.hi, b.hi)}, true
		case "-":
			n := b.scale(big.NewRat(-1, 1))
			return imageIV{add(a.lo, n.lo), add(a.hi, n.hi)}, true
		case "*":
			return a.times(b), true
		case "/", "%", "mod", "^":
			return imageIV{}, true // an integer, its ends left to the logic
		}
	}
	return imageIV{}, false
}

func (v imageIV) join(w imageIV) imageIV {
	out := imageIV{}
	if v.lo != nil && w.lo != nil {
		out.lo = v.lo
		if w.lo.Cmp(v.lo) < 0 {
			out.lo = w.lo
		}
	}
	if v.hi != nil && w.hi != nil {
		out.hi = v.hi
		if w.hi.Cmp(v.hi) > 0 {
			out.hi = w.hi
		}
	}
	return out
}

func (v imageIV) times(w imageIV) imageIV {
	if v.lo == nil || v.hi == nil || w.lo == nil || w.hi == nil {
		if v.lo != nil && w.lo != nil && v.lo.Sign() >= 0 && w.lo.Sign() >= 0 {
			return imageIV{new(big.Rat).Mul(v.lo, w.lo), nil}
		}
		return imageIV{}
	}
	var out imageIV
	for i, x := range []*big.Rat{v.lo, v.hi} {
		for j, y := range []*big.Rat{w.lo, w.hi} {
			q := new(big.Rat).Mul(x, y)
			if i+j == 0 || q.Cmp(out.lo) < 0 {
				out.lo = q
			}
			if i+j == 0 || q.Cmp(out.hi) > 0 {
				out.hi = q
			}
		}
	}
	return out
}

// inSet is a quantifier over a set: over a range as it is, and over a separation relativized, ∀ x ∈ {x ∈ B : φ} : ψ is ∀ x ∈ B : φ ⇒ ψ and ∃ is
// ∃ x ∈ B : φ ∧ ψ. A program's named set is unfolded, as in any other set position.
func (p *parser) quantified(q, x string, set, body Expr) (Expr, error) {
	named := false
	switch s := set.(type) {
	case *Var:
		_, named = p.setDefs[s.Name]
	case *Apply:
		if v, ok := s.Fn.(*Var); ok {
			_, fn := p.setFns[v.Name]
			named = fn || v.Name == SepName || v.Name == ImageName || v.Name == "∪" || v.Name == "∩" || v.Name == "∖"
		}
	}
	if named && !PlantQuantifierSetUnread {
		s := p.set(set)
		if args, ok := isImage(s); ok {
			if _, err := p.imageSet(args); err != nil {
				return nil, err
			}
		}
		if n, ok := algebraic(s); ok {
			s = n
		}
		for {
			y, base, phi, ok := separation(s)
			if !ok {
				break
			}
			phi = renameExpr(phi, map[string]string{y: x})
			if q == ForallName {
				body = &Apply{Fn: &Var{Name: ImpliesName}, Args: []Expr{phi, body}}
			} else {
				body = &And{Xs: []Expr{phi, body}}
			}
			s = base
		}
		set = rangeAsWritten(s)
	}
	return &Apply{Fn: &Var{Name: q}, Args: []Expr{set, &Lam{Params: []string{x}, Body: body}}}, nil
}

// PlantQuantifierSetUnread leaves a quantifier's set as it is written, as before: `∃ k ∈ Small` was of a name no one had bound
// (TestAReplacementIsItsImage).
var PlantQuantifierSetUnread bool
