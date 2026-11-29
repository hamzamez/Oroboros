package emit

import "oroboros/core"

// A CELL A λ WRITES STAYS IN ℕ (ADR 0192). A host that applies a λ in order is
// a loop the program does not see, and the λ's cell c = (#ref v) its variable.
// Every value c ever holds is v or what some (#store-ref c e) wrote, whatever
// the host's number of calls, so a set containing v and closed under every
// write's e contains them all. The set asked of is ℕ, closed under + and ·:
//
//	N(n)          iff n ≥ 0, a literal
//	N(x)          iff x is let-bound to (#deref c), or to a value e with N(e)
//	N(a + b), N(a · b), N(if φ then a else b)   iff N(a) and N(b)
//
// N(v) and N(e) at every write give c ∈ ℕ by induction on the writes, so every
// read is assumed 0 ≤ x. A cell a host is handed, or that goes anywhere but a
// read and a write, has writers this does not see, and nothing is said of it.
//
// PlantCellNatUnread says it of a cell whatever its writes are: a λ counting
// down from 0 then stores below its table (TestACountedIndexNeedsNoClamp).
var PlantCellNatUnread bool

// cellNat reports whether the cell c = (#ref v), in scope in body, holds only
// naturals.
func cellNat(tgt *Target, c string, v, body *core.Term) bool {
	defs := map[string]*core.Term{}
	var writes []*core.Term
	var visit func(t *core.Term) bool
	visit = func(t *core.Term) bool {
		switch t.Kind {
		case core.KName:
			return t.Name != c
		case core.KFn:
			return visit(t.OpenWith(paramNames(t)))
		case core.KApp:
			op := t.Op()
			if op.Kind == core.KName {
				switch {
				case op.Name == core.DerefName && len(t.Kids) == 2 && t.Kids[1].Kind == core.KName:
					return true
				case op.Name == core.StoreRefName && len(t.Kids) == 3 && t.Kids[1].Kind == core.KName:
					if t.Kids[1].Name == c {
						writes = append(writes, t.Kids[2])
					}
					return visit(t.Kids[2])
				}
			}
			if val, lam, ok := asLet(tgt, t); ok {
				defs[lam.Params[0]] = val
			}
			for _, k := range t.Kids {
				if !visit(k) {
					return false
				}
			}
		}
		return true
	}
	if !visit(body) {
		return false
	}
	if PlantCellNatUnread {
		return true
	}
	known := map[string]bool{}
	var nat func(e *core.Term) bool
	nat = func(e *core.Term) bool {
		switch e.Kind {
		case core.KInt:
			return e.Int >= 0
		case core.KName:
			if n, seen := known[e.Name]; seen {
				return n
			}
			d, ok := defs[e.Name]
			known[e.Name] = ok && nat(d)
			return known[e.Name]
		case core.KApp:
			op := e.Op()
			if op.Kind != core.KName {
				return false
			}
			switch {
			case op.Name == core.DerefName && len(e.Kids) == 2:
				return e.Kids[1].Kind == core.KName && e.Kids[1].Name == c
			case (op.Name == "+" || op.Name == "*") && len(e.Kids) == 3:
				return nat(e.Kids[1]) && nat(e.Kids[2])
			case op.Name == "if" && len(e.Kids) == 4:
				return nat(e.Kids[2]) && nat(e.Kids[3])
			}
		}
		return false
	}
	for _, e := range append(writes, v) {
		if !nat(e) {
			return false
		}
	}
	return true
}

// noteCellNat records, at `let x = (#ref v) in body`, a cell that stays in ℕ.
func (r *refiner) noteCellNat(x string, v, body *core.Term) {
	if v == nil || v.Kind != core.KApp || len(v.Kids) != 2 || v.Op().Kind != core.KName || v.Op().Name != core.RefName || v.Kids[1].Kind == core.KStr {
		return
	}
	if !cellNat(r.tgt, x, v.Kids[1], body) {
		return
	}
	if r.cellNats == nil {
		r.cellNats = map[string]bool{}
	}
	r.cellNats[x] = true
}

// paramNames is a λ's own binders, the names its body opens with: a residual's
// are apart along the scope chain (ADR 0036).
func paramNames(t *core.Term) []*core.Term {
	ns := make([]*core.Term, len(t.Params))
	for i, p := range t.Params {
		ns[i] = core.Name(p)
	}
	return ns
}
