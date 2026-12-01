package core

// A VARIABLE EVERY `again` PASSES ON UNCHANGED IS ITS INITIAL VALUE, by induction on the iterations: x₀ = a, and xₙ₊₁ = xₙ. So
// (loop (fn (x ȳ) B) a z̄) is (loop (fn (ȳ) B[x := a]) z̄) where a is a name or a literal. A cell a loop was found to write, whose
// write is then folded away, is such a variable; so is a buffer, and a loop that only passes a buffer on consumes it, where a read
// of the buffer written before the loop stands after it once the loop has no effect left.

// PlantConstantVariable keeps a loop's variable that every `again` passes on unchanged (TestALoopsConstantVariableIsItsValue).
var PlantConstantVariable bool

// PlantConstantVariableFirst reads the first `again` alone: a variable a second one changes is then its initial value
// (TestALoopsConstantVariableIsItsValue).
var PlantConstantVariableFirst bool

// constantVars is a loop without the variables that are their initial values. A function of its own, so normalizeStep's frame does
// not grow.
//
//go:noinline
func (e *Env) constantVars(t *Term, fuel *int) (*Term, error) {
	if PlantConstantVariable || !isLoopTerm(t, e) || len(t.Kids) < 4 || len(t.Kids[1].Params) != len(t.Kids)-2 {
		return t, nil
	}
	f := t.Kids[1]
	same := make([]bool, len(f.Params))
	for j, z := range t.Kids[2:] {
		same[j] = z.Kind == KName || z.Kind == KBound || z.Kind == KInt || z.Kind == KBool || z.Kind == KDec
	}
	seen := false
	ok := true
	var walk func(t *Term, d int)
	walk = func(t *Term, d int) {
		switch {
		case t.Kind == KFn:
			walk(t.Kids[0], d+1)
			return
		case t.Kind != KApp:
			return
		}
		h := t.Kids[0]
		if h.Kind == KName && h.Name == "again" {
			if len(t.Kids) != len(same)+1 {
				ok = false
				return
			}
			if !seen || !PlantConstantVariableFirst {
				for j, a := range t.Kids[1:] {
					same[j] = same[j] && a.Kind == KBound && a.Depth == d && a.Index == j
				}
			}
			seen = true
		}
		for i, k := range t.Kids {
			if h.Kind == KName && h.Name == "loop" && i == 1 {
				continue // a nested loop's `again`s are its own
			}
			walk(k, d)
		}
	}
	walk(f.Kids[0], 0)
	var params []string
	subs := make([]*Term, len(same))
	inits := []*Term{}
	for j, x := range apartFrom(f.Params, append([]*Term{f}, t.Kids[2:]...)...) {
		if same[j] {
			subs[j] = t.Kids[2+j]
			continue
		}
		params = append(params, x)
		subs[j] = Name(x)
		inits = append(inits, t.Kids[2+j])
	}
	if !ok || !seen || len(params) == len(same) || len(params) == 0 {
		return t, nil
	}
	var again func(t *Term) *Term
	again = func(t *Term) *Term {
		switch {
		case t.Kind == KFn:
			return FnClosed(t.Params, again(t.Kids[0]))
		case t.Kind != KApp:
			return t
		}
		h := t.Kids[0]
		var kids []*Term
		for i, k := range t.Kids {
			switch {
			case h.Kind == KName && h.Name == "loop" && i == 1:
				kids = append(kids, k)
			case h.Kind == KName && h.Name == "again" && i > 0 && same[i-1]:
			default:
				kids = append(kids, again(k))
			}
		}
		return &Term{Kind: KApp, Kids: kids}
	}
	lam := FnClosed(f.Params, again(f.Kids[0]))
	// a name leaves nothing to reduce; a literal may
	out := App(t.Kids[0], append([]*Term{Fn(params, lam.OpenWith(subs))}, inits...)...)
	for j := range same {
		if same[j] && t.Kids[2+j].Kind != KName && t.Kids[2+j].Kind != KBound {
			return normalize(out, e, fuel)
		}
	}
	return out, nil
}
