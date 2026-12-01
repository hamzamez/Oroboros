package emit

import (
	"oroboros/core"
)

// HOW MANY KEYS A MAP HOLDS, AT A JOIN. dom(m[k ↦ v]) = dom(m) ∪ {k}, so |dom m| <= |dom m[k ↦ v]| <= |dom m| + 1
// (seedInsertSizes). A name bound to a conditional of maps is one arm's, so it lies between the least of the arms' lower
// ends and the greatest of their upper ends, where one end is below the other by a constant: the join of two facts of one
// linear form. With no join a conditional that inserts in both arms left a map of any size, and the next insert's claim,
// |dom m| < c, was refused.

// PlantMapJoinUnsized leaves a map chosen by a conditional with no bound (TestAMapWrittenInBothArmsHasASize).
var PlantMapJoinUnsized bool

// PlantMapJoinOneArm takes a conditional's size from its first arm, which a second arm that inserts twice passes
// (TestAMapWrittenInBothArmsHasASize).
var PlantMapJoinOneArm bool

// mapSpan is lo <= |dom m| <= hi, each linear over names outside the value, or nil.
type mapSpan struct{ lo, hi *linear }

// assumeMapSize assumes of a name bound to a map v its size.
func (r *refiner) assumeMapSize(f *facts, x string, v *core.Term) {
	if PlantMapJoinUnsized || v == nil || v.Kind != core.KApp {
		return
	}
	s, ok := r.mapSpan(v, map[string]mapSpan{}, 0)
	if !ok {
		return
	}
	r.markMap(x)
	n := variable(lengthVar("len", core.Name(x)))
	if s.lo != nil {
		f.assumeLE(s.lo.addScaled(n, -1), "a map keeps its keys")
	}
	if s.hi != nil {
		f.assumeLE(n.addScaled(s.hi, -1), "an insert adds at most one key")
	}
}

// mapSpan is v's, where v is a map; in holds the names bound inside v.
func (r *refiner) mapSpan(v *core.Term, in map[string]mapSpan, depth int) (mapSpan, bool) {
	if v == nil || depth > 24 {
		return mapSpan{}, false
	}
	if v.Kind == core.KName {
		if s, inside := in[v.Name]; inside {
			return s, s.lo != nil || s.hi != nil
		}
		if r.mapBinders[v.Name] {
			n := variable(lengthVar("len", v))
			return mapSpan{n, n}, true
		}
		return mapSpan{}, false
	}
	if v.Kind != core.KApp {
		return mapSpan{}, false
	}
	if b, ok := transparent(v); ok {
		return r.mapSpan(b, in, depth+1)
	}
	with := func(ps []string, s mapSpan) map[string]mapSpan {
		out := map[string]mapSpan{}
		for k, o := range in {
			out[k] = o
		}
		for _, p := range ps {
			out[p] = s
		}
		return out
	}
	if w, lam, ok := asLet(r.tgt, v); ok {
		s, _ := r.mapSpan(w, in, depth+1)
		return r.mapSpan(lam.Body(), with(lam.Params, s), depth+1)
	}
	if k, ok := continuation(r.tgt, v); ok {
		return r.mapSpan(k.Body(), with(k.Params, mapSpan{}), depth+1)
	}
	if prod, k, ok := tupleElim(r.tgt, v); ok {
		at := with(nil, mapSpan{})
		for j, pj := range projections(r.tgt, prod, len(k.Params)) {
			at[k.Params[j]], _ = r.mapSpan(pj, in, depth+1)
		}
		return r.mapSpan(k.Body(), at, depth+1)
	}
	if v.Op().Kind != core.KName {
		return mapSpan{}, false
	}
	p, args := r.tgt.Prims[v.Op().Name], v.Args()
	switch {
	case p.Kind == "map-insert" && len(args) == 3:
		s, ok := r.mapSpan(args[0], in, depth+1)
		if ok && s.hi != nil {
			s.hi = s.hi.addScaled(constant(1), 1)
		}
		return s, ok
	case p.Kind == "cond" && len(args) == 3:
		a, ok := r.mapSpan(args[1], in, depth+1)
		if !ok {
			return mapSpan{}, false
		}
		if PlantMapJoinOneArm {
			return a, true
		}
		b, ok := r.mapSpan(args[2], in, depth+1)
		if !ok {
			return mapSpan{}, false
		}
		end := func(x, y *linear, least bool) *linear {
			if x == nil || y == nil {
				return nil
			}
			d := x.addScaled(y, -1)
			if len(d.coef) != 0 {
				return nil
			}
			if (d.konst < 0) == least {
				return x
			}
			return y
		}
		return mapSpan{end(a.lo, b.lo, true), end(a.hi, b.hi, false)}, true
	}
	return mapSpan{}, false
}

// PlantJoinsValueUnread leaves a join's component without its value: what each arm gave it is joined over a template alone, and
// TinyRetroPad's title is refused (TestTinyRetroPadsTitle).
var PlantJoinsValueUnread bool

// armsValue is v as a conditional of its tails, where each is linear and, as each condition, names nothing bound inside v: what the
// value is, without what its arms do. Their effects are done, and a value is all that is left of them.
func (r *refiner) armsValue(v *core.Term, depth int) (*core.Term, bool) {
	if v == nil || depth > 16 {
		return nil, false
	}
	if b, ok := transparent(v); ok {
		return r.armsValue(b, depth+1)
	}
	without := func(lam *core.Term) (*core.Term, bool) {
		t, ok := r.armsValue(lam.Body(), depth+1)
		if !ok || mentionsAny(t, lam.Params) {
			return nil, false
		}
		return t, true
	}
	if w, lam, ok := asLet(r.tgt, v); ok {
		if _, lin := asLinear(w); lin && !r.mentionsRead(w) {
			return r.armsValue(lam.OpenWith([]*core.Term{w}), depth+1)
		}
		return without(lam)
	}
	if k, ok := continuation(r.tgt, v); ok {
		return without(k)
	}
	if _, k, ok := tupleElim(r.tgt, v); ok {
		return without(k)
	}
	if v.Kind == core.KApp && v.Op().Kind == core.KName {
		if p := r.tgt.Prims[v.Op().Name]; p.Kind == "cond" && len(v.Args()) == 3 {
			c := v.Args()[0]
			if !r.pureTerm(c) || r.mentionsRead(c) {
				return nil, false
			}
			a, ok := r.armsValue(v.Args()[1], depth+1)
			if !ok {
				return nil, false
			}
			b, ok := r.armsValue(v.Args()[2], depth+1)
			if !ok {
				return nil, false
			}
			return core.App(core.Name("if"), c, a, b), true
		}
	}
	if _, ok := asLinear(v); ok && !r.mentionsRead(v) {
		return v, true
	}
	return nil, false
}

// identityFacts are the proven facts a value carries of the name it is bound to inside, said of x: the value is that name, so x is.
func (r *refiner) identityFacts(val *core.Term, x string) []*core.Term {
	var facts []*core.Term
	var inside []string
	for n := 0; n < 64 && val != nil; n++ {
		if core.IsProvenFact(val) && !core.IsProvenInvariant(val) {
			facts = append(facts, val.Kids[2])
			val = val.Kids[3]
			continue
		}
		if b, ok := transparent(val); ok {
			val = b
			continue
		}
		_, lam, ok := asLet(r.tgt, val)
		if !ok {
			break
		}
		inside = append(inside, lam.Params...)
		val = lam.Body()
	}
	if val == nil || val.Kind != core.KName || core.PlantArgumentsEnsureForgotten {
		return nil
	}
	in := false
	for _, y := range inside {
		in = in || y == val.Name
	}
	if !in {
		return nil
	}
	var out []*core.Term
	for _, c := range facts {
		c = core.Rename2(c, map[string]*core.Term{val.Name: core.Name(x)})
		if !mentionsAny(c, inside) {
			out = append(out, c)
		}
	}
	return out
}
