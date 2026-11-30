package core

// A STATEMENT'S CONDITIONAL IS A JOIN. η for the terminal object takes a binding of a unit apart into no
// components, (let V (fn (_) B)) ⟶ (V (fn () B)), and a conditional pushes its eliminator into each arm (case-of-case,
// Prawitz's commuting conversion), so B is copied once for each arm. That is the law for a sum or a tuple, where an arm's
// value is known and B reduces against it. The unit has one value: **B reduces against nothing**, the copies are equal,
// and n statements are 2ⁿ of them. So a conditional that is the unit in each arm, and does something in one, is bound
// where it stands, its arms' values a word nothing reads: V is sequenced before B, which is what a statement is, and
// the point after it is a join point (Maurer, Downen, Ariola and Peyton Jones 2017) that no name is needed for.

// PlantUnitPushed copies what follows a statement's conditional into each arm, as before: eight in a row are 1,541
// lines of Go (TestAStatementsConditionalIsAJoin).
var PlantUnitPushed bool

// unitJoin is v with each unit its tails give made a word, where v is a conditional of two or more such tails.
func (e *Env) unitJoin(v *Term) (*Term, bool) {
	if PlantUnitPushed {
		return nil, false
	}
	if n, ok := e.tupleTails(v, false); !ok || n != 0 {
		return nil, false
	}
	tails := 0
	var walk func(t *Term) (*Term, bool)
	walk = func(t *Term) (*Term, bool) {
		if t.Kind == KFn {
			tails++
			return Int(0), true // a unit, by tupleTails
		}
		if t.Kind != KApp {
			return nil, false
		}
		if isAbandon(t, e) {
			return t, true
		}
		last := func(i int, under bool) (*Term, bool) {
			k := t.Kids[i]
			var in *Term
			var ok bool
			if under {
				in, ok = walk(k.Closed())
				if ok {
					in = FnClosed(k.Params, in)
				}
			} else {
				in, ok = walk(k)
			}
			if !ok {
				return nil, false
			}
			c := *t
			c.Kids = append([]*Term(nil), t.Kids...)
			c.Kids[i] = in
			return &c, true
		}
		op := t.Kids[0]
		switch {
		case isMultiApp(t, e):
			return last(1, true)
		case op.Kind != KName:
			return nil, false
		case op.Name == RequireWhereName && len(t.Kids) == 4:
			return last(3, false)
		case op.Name == "let" && len(t.Kids) == 3 && t.Kids[2].Kind == KFn:
			return last(2, true)
		case op.Name == "if" && len(t.Kids) == 4:
			a, ok := walk(t.Kids[2])
			if !ok {
				return nil, false
			}
			b, ok := walk(t.Kids[3])
			if !ok {
				return nil, false
			}
			c := *t
			c.Kids = []*Term{op, t.Kids[1], a, b}
			return &c, true
		}
		return nil, false
	}
	out, ok := walk(v)
	return out, ok && tails >= 2
}

// unitBound is body with x bound to v, where v is such a conditional: sequenced before it, or dropped where it does nothing. A
// function of its own, so normalizeStep's frame does not grow.
//
//go:noinline
func (e *Env) unitBound(x string, v, body *Term) (*Term, bool) {
	u, ok := e.unitJoin(v)
	if !ok {
		return nil, false
	}
	if e.pureTerm(u, map[string]bool{}) {
		return subst(body, map[string]*Term{x: Unit()}), true
	}
	return App(Name("let"), u, Fn([]string{x}, body)), true
}
