package core

// A CLOSED FORMULA IS DECIDED BY EVALUATION (refinements.md §3a, the third
// route, over the logic's formers): ∀ x ∈ lo..hi : φ with lo and hi closed is
// the finite conjunction of φ's instances, and ∃ the disjunction, so over a
// literal table each read is an entry and each instance a comparison of
// literals. The base64 alphabet's distinctness, ∀ i ∈ 0..63 : ∀ j ∈ 0..i−1 :
// a[j] ≠ a[i], is 2,016 of them. The array property fragment decides the same
// formula over a table the program does not write out; here nothing is searched.

// formulaBudget bounds the instances one evaluation makes.
const formulaBudget = 1 << 16

// PlantFormulaUnevaluated leaves every quantifier to the prover
// (TestAHostStringIsATableOfBytes).
var PlantFormulaUnevaluated bool

// EvaluateFormula decides the formula t under the substitution sub, its leaves
// rewritten by laws. Where it is false, failing is the first instance that is,
// in t's own names, its quantified variables the integers it failed at.
func EvaluateFormula(t *Term, sub map[string]*Term, w Word, laws func(*Term) *Term) (value, ok bool, failing *Term) {
	if PlantFormulaUnevaluated {
		return false, false, nil
	}
	budget := formulaBudget
	// each argument once: a literal read 2,016 times is one literal
	m := make(map[string]*Term, len(sub))
	for n, a := range sub {
		m[n] = a
	}
	memo := map[string]*Term{}
	leaf := func(x *Term) *Term {
		x = foldLiteralReads(x)
		return foldLiteralReads(laws(Rename2(x, m)))
	}
	var eval func(x *Term) (bool, bool, *Term)
	eval = func(x *Term) (bool, bool, *Term) {
		if budget--; budget < 0 {
			return false, false, nil
		}
		if x.Kind == KApp && len(x.Kids) == 3 && x.Kids[0].Kind == KName && x.Kids[2].Kind == KFn && len(x.Kids[2].Params) == 1 &&
			(x.Kids[0].Name == ForallName || x.Kids[0].Name == ExistsName) {
			lo, hi, ok := literalRange(x.Kids[1], func(end *Term) *Term { return leaf(end) }, w)
			if !ok || hi-lo > formulaBudget {
				return false, false, nil
			}
			all := x.Kids[0].Name == ForallName
			for v := lo; v <= hi; v++ {
				r, ok, why := eval(x.Kids[2].OpenWith([]*Term{Int(v)}))
				if !ok {
					return false, false, nil
				}
				if r != all {
					return r, true, why
				}
			}
			return all, true, x
		}
		if x.Kind == KApp && len(x.Kids) == 3 && x.Kids[0].Kind == KName && (x.Kids[0].Name == ImpliesName || x.Kids[0].Name == IffName) {
			a, ok, _ := eval(x.Kids[1])
			if !ok {
				return false, false, nil
			}
			if x.Kids[0].Name == ImpliesName && !a {
				return true, true, nil
			}
			b, ok, why := eval(x.Kids[2])
			if !ok {
				return false, false, nil
			}
			if x.Kids[0].Name == IffName {
				return a == b, true, x
			}
			return b, true, why
		}
		if x.Kind == KApp && len(x.Kids) == 4 && x.Kids[0].Kind == KName && x.Kids[0].Name == "if" {
			c, ok, why := eval(x.Kids[1])
			if !ok {
				return false, false, nil
			}
			if c {
				r, ok, why := eval(x.Kids[2])
				if x.Kids[2].Kind == KBool {
					why = x // a negation is its own reason
				}
				return r, ok, why
			}
			if x.Kids[3].Kind == KBool && !x.Kids[3].IsTrue() {
				// a conjunction's first half failed: it is the reason
				return false, true, why
			}
			return eval(x.Kids[3])
		}
		l := leaf(x)
		key := l.String()
		v, seen := memo[key]
		if !seen {
			r, ok := Evaluate(l, w)
			if !ok {
				return false, false, nil
			}
			v = Bool(r)
			memo[key] = v
		}
		return v.IsTrue(), true, x
	}
	return eval(t)
}

// literalRange is the ends of a set written `(int lo hi)`, each closed after f.
func literalRange(s *Term, f func(*Term) *Term, w Word) (int64, int64, bool) {
	if s.Kind != KApp || len(s.Kids) != 3 || s.Kids[0].Kind != KName || s.Kids[0].Name != "int" && s.Kids[0].Name != ".." {
		return 0, 0, false
	}
	end := func(t *Term) (int64, bool) {
		t = f(t)
		if t.Kind == KInt {
			return t.Int, true
		}
		v, ok := EvalEndpoint(t)
		if !ok || !v.IsInt64() {
			return 0, false
		}
		return v.Int64(), true
	}
	lo, ok1 := end(s.Kids[1])
	hi, ok2 := end(s.Kids[2])
	return lo, hi, ok1 && ok2
}

// foldLiteralReads is t with each read of a table written as its graph at a
// literal index its entry, and each `len` of one its length.
func foldLiteralReads(t *Term) *Term {
	if t == nil || t.Kind != KApp {
		return t
	}
	isGraph := func(a *Term) bool {
		return a.Kind == KApp && len(a.Kids) >= 1 && a.Kids[0].Kind == KName && a.Kids[0].Name == "array"
	}
	if isGraph(t) {
		return t
	}
	kids := make([]*Term, len(t.Kids))
	changed := false
	for i, k := range t.Kids {
		kids[i] = foldLiteralReads(k)
		changed = changed || kids[i] != k
	}
	if len(kids) == 2 && isGraph(kids[0]) && kids[1].Kind == KInt && kids[1].Int >= 0 && kids[1].Int < int64(len(kids[0].Kids)-1) {
		return kids[0].Kids[1+kids[1].Int]
	}
	if len(kids) == 2 && kids[0].Kind == KName && kids[0].Name == "len" && isGraph(kids[1]) {
		return Int(int64(len(kids[1].Kids) - 1))
	}
	if !changed {
		return t
	}
	return &Term{Kind: KApp, Kids: kids}
}
