package core

import (
	"strconv"
	"strings"
)

// A CONDITIONAL THAT WRITES m STATE BINDERS IS A φ OF m NAMES. S translates `if c { a } else { b }`, a statement, to
// (x₁ … xₘ) := if c then π(S⟦a⟧) else π(S⟦b⟧), π the selection of what either arm writes: SSA's φ (Appel 1998), which
// for m = 1 is a `let`. At m ≥ 2 it is a tuple pattern over a conditional, and case-of-case would push what follows
// into each arm, which n statements copy 2ⁿ times. The mark says it is a φ: ((#phi V) (fn (x̄) K)).
//
// Its meaning is (V (fn (x̄) K)), which the reducer reads where V is no conditional (a known condition's arm), or where a
// component is a sum's value or a function, so that K reduces against it: there the copy is the gain. Where every
// component is data K reduces against nothing, and V is a join point (Maurer, Downen, Ariola and Peyton Jones 2017),
// K its continuation, in the text once. A record's or a tuple's component is its components (associativity of ×), and the
// unit's is none (1 × A ≅ A).
const PhiName = "#phi"

// PlantPhiPushed reads the mark as nothing: the copies are back (TestAStatementThatWritesIsAJoin).
var PlantPhiPushed bool

func isPhi(t *Term) bool {
	return t.Kind == KApp && len(t.Kids) == 2 && t.Kids[0].Kind == KName && t.Kids[0].Name == PhiName
}

// phiJoin is ((#phi V) K), V a normal form.
//
//go:noinline
func (e *Env) phiJoin(op *Term, args []*Term, fuel *int) (*Term, error) {
	v := op.Kids[1]
	app := func(f *Term) *Term { return &Term{Kind: KApp, Kids: append([]*Term{f}, args...)} }
	phi := func(b *Term) *Term { return app(App(Name(PhiName), b)) }
	push := func() (*Term, error) { return normalize(app(v), e, fuel) }
	if len(args) != 1 || args[0].Kind != KFn {
		return push()
	}
	// of one name it is a let, whose value may be a record
	if len(args[0].Params) == 1 {
		if labels, ok := e.recordTails(v, false); ok && isIfApp(v, e) && !PlantPhiPushed {
			apart := e.takeApart(v, labels, args[0])
			if len(strings.Fields(labels)) == 1 && !PlantProductOfOne {
				return normalize(apart, e, fuel)
			}
			return normalize(App(App(Name(PhiName), apart.Kids[0]), apart.Kids[1]), e, fuel)
		}
		return normalize(App(args[0], v), e, fuel)
	}
	switch {
	case PlantPhiPushed:
		return push()
	case IsRequireWhere(v):
		return normalize(&Term{Kind: KApp, Kids: []*Term{v.Kids[0], v.Kids[1], v.Kids[2], phi(v.Kids[3])}}, e, fuel)
	case (isLetApp(v, e) || isMultiApp(v, e)) && allPure(args, e):
		i := len(v.Kids) - 1
		lam := v.Kids[i]
		names := e.freshNames(len(lam.Params), append([]*Term{lam}, args...)...)
		fresh := make([]*Term, len(names))
		for j, n := range names {
			fresh[j] = Name(n)
		}
		kids := append([]*Term(nil), v.Kids...)
		kids[i] = Fn(names, phi(lam.OpenWith(fresh)))
		return normalize(&Term{Kind: KApp, Kids: kids}, e, fuel)
	case !isIfApp(v, e):
		return push()
	}
	cols, flat, ok := e.columns(v, len(args[0].Params), false)
	if !ok {
		return push()
	}
	if flat {
		k, err := normalize(args[0], e, fuel)
		if err != nil {
			return nil, err
		}
		return App(op, k), nil
	}
	nv, k, ok := e.flatten(v, args[0], cols)
	if !ok {
		return push()
	}
	if len(k.Params) == 1 {
		return normalize(App(Name("let"), nv, k), e, fuel)
	}
	return normalize(App(App(Name(PhiName), nv), k), e, fuel)
}

// column is one component of a product: a record's labels, a tuple's size, or -1 for a scalar.
type column struct {
	labels string
	size   int
}

// columns are the components of v, whose every tail is an n-tuple, and whether each is a scalar. It is no answer where one is a
// sum's value or a function, unless v is an exit's, where K cannot reach it and a sum is its representation's components.
func (e *Env) columns(v *Term, n int, exits bool) ([]column, bool, bool) {
	if m, ok := e.tupleTails(v, false); !ok || m != n || n == 1 {
		return nil, false, false
	}
	cols := make([]column, n)
	flat := true
	for j := range cols {
		pj, ok := e.columnTails(v, j, n)
		if !ok {
			return nil, false, false
		}
		cols[j].size = -1
		if ls, ok := e.recordTails(pj, false); ok {
			cols[j] = column{labels: ls, size: len(strings.Fields(ls))}
		} else if m, ok := e.tupleTails(pj, false); ok {
			if !exits && e.taggedTails(pj) {
				return nil, false, false
			}
			cols[j].size = m
		} else if !exits && !dataTails(pj) {
			return nil, false, false
		}
		flat = flat && cols[j].size < 0
	}
	return cols, flat, true
}

// flatten is (v lam) with each column its components, A × (B × C) ≅ A × B × C, in v's tails and in lam's names.
func (e *Env) flatten(v, lam *Term, cols []column) (*Term, *Term, bool) {
	at := func(c *Term, j, i int) *Term {
		if cols[j].labels != "" {
			return App(Name(GetName), Str(strings.Fields(cols[j].labels)[i]), c)
		}
		xs := e.freshNames(cols[j].size, c)
		return App(c, Fn(xs, Name(xs[i])))
	}
	apart := func(comps []*Term) *Term {
		var out []*Term
		for j, c := range comps {
			if cols[j].size < 0 {
				out = append(out, c)
			}
			for i := 0; i < cols[j].size; i++ {
				out = append(out, at(c, j, i))
			}
		}
		if len(out) == 1 {
			return out[0]
		}
		return tupleTerm(out)
	}
	nv, ok := e.mapTails(v, len(cols), func(comps []*Term) *Term { return e.evaluated(comps, apart) })
	if !ok {
		return nil, nil, false
	}
	var params []string
	subs := make([]*Term, len(cols))
	own := apartFrom(lam.Params, lam)
	for j, x := range lam.Params {
		if cols[j].size < 0 {
			params = append(params, own[j])
			subs[j] = Name(own[j])
			continue
		}
		parts := make([]*Term, cols[j].size)
		for i := range parts {
			l := strconv.Itoa(i)
			if cols[j].labels != "" {
				l = strings.Fields(cols[j].labels)[i]
			}
			l = fieldName(x, l, lam)
			params = append(params, l)
			parts[i] = Name(l)
		}
		subs[j] = tupleTerm(parts)
		if cols[j].labels != "" {
			subs[j] = App(Name(RecName), append([]*Term{Str(cols[j].labels)}, parts...)...)
		}
	}
	return nv, Fn(params, lam.OpenWith(subs)), true
}

// PlantExitsRecordWhole leaves a record a component of what a loop or a scope hands back: a block with a record's cell and
// a loop beside it is refused (TestARecordsCellIsHandedBackByALoop).
var PlantExitsRecordWhole bool

// recordExits is ((loop …) (fn (x̄) K)), or a scope's, with each record among its components its fields: a record is erased
// where it is taken apart, and one a loop hands back beside its value was a name's, which no rule takes apart.
//
//go:noinline
func (e *Env) recordExits(op *Term, args []*Term, fuel *int) (*Term, bool) {
	if PlantExitsRecordWhole || len(args) != 1 || args[0].Kind != KFn || len(args[0].Params) == 1 {
		return nil, false
	}
	if !isLoopTerm(op, e) && !(op.Kind == KApp && len(op.Kids) == 3 && op.Kids[0].Kind == KName && e.Prim[op.Kids[0].Name] &&
		(op.Kids[0].Name == "build" || op.Kids[0].Name == "build-map")) {
		return nil, false
	}
	cols, flat, ok := e.columns(op, len(args[0].Params), true)
	if !ok {
		return nil, false
	}
	if t, ok := e.constantColumns(op, args[0], cols); ok {
		return t, true
	}
	// an unselected slot's value is read by an arm its tag never takes, and is read by nothing once that is seen
	unselected := false
	for j := range cols {
		pj, ok := e.columnTails(op, j, len(cols))
		unselected = unselected || ok && e.anyTails(pj)
	}
	if unselected {
		if k, err := normalize(args[0], e, fuel); err == nil {
			if t, ok := e.constantColumns(op, k, cols); ok {
				return t, true
			}
		}
	}
	if flat {
		return nil, false
	}
	v, k, ok := e.flatten(op, args[0], cols)
	if !ok {
		return nil, false
	}
	if len(k.Params) == 1 {
		return App(Name("let"), v, k), true
	}
	return App(v, k), true
}

// constantColumns is (v lam) without the components that are one value at every exit and no name of v's: a cell the loop
// does not write is its value before it. Asked of a literal, and of a record, a tuple and a sum, which a name does not hold.
func (e *Env) constantColumns(v, lam *Term, cols []column) (*Term, bool) {
	n := len(cols)
	vals := make([]*Term, n)
	same := make([]bool, n)
	for j := range same {
		same[j] = true
	}
	base := e.tailDepth
	_, ok := e.mapTails(v, n, func(comps []*Term) *Term {
		for j, c := range comps {
			switch {
			case !same[j]:
			case isAny(c) && boundOccurrences(lam.Kids[0], 0, j) > 0:
				same[j] = false // an unselected slot's value is no value, where something reads it
			case cols[j].size < 0 && !literalTerm(c):
				same[j] = false
			case !closedTerm(c, 0, e.tailDepth-base) || !duplicable(c) || !e.settled(c):
				same[j] = false
			default:
				// in the scope v is in, past the binders its exit is under
				c = shift(c, 0, base-e.tailDepth)
				if vals[j] != nil && !vals[j].Equal(c) {
					same[j] = false
				}
				vals[j] = c
			}
		}
		return Int(0)
	})
	if !ok {
		return nil, false
	}
	var keep []int
	var params []string
	subs := make([]*Term, n)
	own := apartFrom(lam.Params, append([]*Term{lam}, vals...)...)
	for j, x := range own {
		if same[j] && vals[j] != nil {
			subs[j] = vals[j]
			continue
		}
		keep = append(keep, j)
		params = append(params, x)
		subs[j] = Name(x)
	}
	if len(keep) == n && n > 0 {
		return nil, false
	}
	if len(keep) == 0 {
		// it hands back nothing that was not known: what it does stands before K, its value a word nothing reads
		nv, ok := e.mapTails(v, n, func([]*Term) *Term { return Int(0) })
		if !ok {
			return nil, false
		}
		return App(Name("let"), nv, Fn(e.freshNames(1, lam), lam.OpenWith(subs))), true
	}
	nv, ok := e.selectTails(v, keep, n)
	if !ok {
		return nil, false
	}
	k := Fn(params, lam.OpenWith(subs))
	if len(params) == 1 {
		return App(Name("let"), nv, k), true
	}
	return App(nv, k), true
}

func literalTerm(t *Term) bool {
	// a variable from outside the loop, a cell it does not write, is itself at every exit
	if (t.Kind == KName || t.Kind == KBound) && !PlantUnwrittenCellHandedBack {
		return true
	}
	switch t.Kind {
	case KInt, KBool, KStr, KDec:
		return true
	}
	return isAny(t)
}

// PlantUnwrittenCellHandedBack has a loop hand back a cell it does not write as a value of its own, under a new name that nothing says
// is the cell: what was known of it is lost (TestTinyRetroPadsTitle).
var PlantUnwrittenCellHandedBack bool

// closedTerm is whether no index of t reaches one of the k binders about it.
func closedTerm(t *Term, d, k int) bool {
	switch t.Kind {
	case KBound:
		return t.Depth < d || t.Depth >= d+k
	case KFn:
		return closedTerm(t.Kids[0], d+1, k)
	}
	for _, c := range t.Kids {
		if !closedTerm(c, d, k) {
			return false
		}
	}
	return true
}

// anyTails is whether every tail of a loop's or a scope's component is the value of no slot.
func (e *Env) anyTails(t *Term) bool {
	if t.Kind != KApp || len(t.Kids) == 0 {
		return isAny(t)
	}
	if t.Kids[0].Kind == KName {
		switch {
		case t.Kids[0].Name == "again" || e.Bottom[t.Kids[0].Name]:
			return true
		case t.Kids[0].Name == "if" && len(t.Kids) == 4:
			return e.anyTails(t.Kids[2]) && e.anyTails(t.Kids[3])
		case t.Kids[0].Name == "loop" && len(t.Kids) >= 2 && t.Kids[1].Kind == KFn:
			return e.anyTails(t.Kids[1].Closed())
		}
	}
	if k := t.Kids[len(t.Kids)-1]; k.Kind == KFn {
		return e.anyTails(k.Closed())
	}
	if t.Kids[0].Kind == KName && t.Kids[0].Name == RequireWhereName {
		return e.anyTails(t.Kids[len(t.Kids)-1])
	}
	return false
}

// taggedTails is whether a tuple of t's tails is a sum's value, its first component a tag's literal.
func (e *Env) taggedTails(t *Term) bool {
	tagged := false
	n, ok := e.tupleTails(t, false)
	if !ok || n < 2 {
		return false
	}
	_, ok = e.mapTails(t, n, func(comps []*Term) *Term {
		tagged = tagged || comps[0].Kind == KInt && comps[0].Tag != nil
		return comps[0]
	})
	return tagged || !ok
}

// dataTails is whether no tail is a λ.
func dataTails(t *Term) bool {
	if t.Kind != KApp || len(t.Kids) == 0 {
		return t.Kind != KFn
	}
	op := t.Kids[0]
	switch {
	case op.Kind == KApp && len(t.Kids) == 2 && t.Kids[1].Kind == KFn:
		return dataTails(t.Kids[1].Closed())
	case op.Kind != KName:
		return true
	case op.Name == "if" && len(t.Kids) == 4:
		return dataTails(t.Kids[2]) && dataTails(t.Kids[3])
	case op.Name == RequireWhereName && len(t.Kids) == 4:
		return dataTails(t.Kids[3])
	case op.Name == "loop" && len(t.Kids) >= 2 && t.Kids[1].Kind == KFn:
		return dataTails(t.Kids[1].Closed())
	case op.Name == "let" && len(t.Kids) == 3 && t.Kids[2].Kind == KFn:
		return dataTails(t.Kids[2].Closed())
	}
	return true
}

// keptNames is a φ's binders' own names, the fresh one where what moves under them reads the name.
func keptNames(own, fresh []string, args []*Term) []string {
	out := append([]string(nil), fresh...)
	for i, x := range own {
		free := true
		for _, a := range args {
			free = free && occurrences(a, x) == 0
		}
		if free {
			out[i] = x
		}
	}
	return out
}

// multiPush is the n-ary let's commuting conversion, (((p a…) (fn (x̄) M)) k…) ⟶ ((p a…) (fn (x̄) (M k…))), a φ's binders
// keeping their names. A function of its own, so normalizeStep's frame does not grow.
//
//go:noinline
func (e *Env) multiPush(op *Term, args []*Term) *Term {
	lam := op.Kids[1]
	names := e.freshNames(len(lam.Params), append([]*Term{lam}, args...)...)
	if isPhi(op.Kids[0]) {
		names = keptNames(lam.Params, names, append([]*Term{lam}, args...))
	}
	fresh := make([]*Term, len(lam.Params))
	for i := range names {
		fresh[i] = Name(names[i])
	}
	app := append([]*Term{lam.OpenWith(fresh)}, args...)
	return &Term{Kind: KApp, Kids: []*Term{op.Kids[0], Fn(names, &Term{Kind: KApp, Kids: app})}}
}

// PlantLetTupleKept leaves a product a name holds where nothing takes the name apart yet: a cell holding an option, handed on by a
// conditional that writes another, or to a loop, or read by nothing, is refused (TestALoopCarriesAnOption).
var PlantLetTupleKept bool

// inPhi is whether a variable is handed on by a φ: in what it is of, an arm's value.
func inPhi(t *Term, depth int) bool {
	if t.Kind == KFn {
		return inPhi(t.Kids[0], depth+1)
	}
	if isPhi(t) && boundOccurrences(t.Kids[1], depth, 0) > 0 {
		return true
	}
	for _, k := range t.Kids {
		if inPhi(k, depth) {
			return true
		}
	}
	return false
}

// handedOn is whether a variable is handed on whole, by a φ or to a loop, as one of its initial values or by an `again`, or is read by
// nothing, where its value stands for what it does.
func handedOn(t *Term, depth int) bool {
	return inPhi(t, depth) || toLoop(t, depth) || boundOccurrences(t, depth, 0) == 0
}

func toLoop(t *Term, depth int) bool {
	if t.Kind == KFn {
		return toLoop(t.Kids[0], depth+1)
	}
	if t.Kind != KApp {
		return false
	}
	at := len(t.Kids)
	if h := t.Kids[0]; h.Kind == KName && h.Name == "loop" {
		at = 2
	} else if h.Kind == KName && h.Name == "again" {
		at = 1
	}
	for i, k := range t.Kids {
		if i >= at && k.Kind == KBound && k.Depth == depth && k.Index == 0 || toLoop(k, depth) {
			return true
		}
	}
	return false
}

// tupleJoin is (λx. b) v, v a value of n-tuples that b hands on whole: a product is held by no variable, so x is its components,
// a φ's, and b stands once. Where b takes x apart it reduces against v's tails, and tupleApart pushes it into them.
func (e *Env) tupleJoin(v *Term, n int, lam *Term) *Term {
	t := e.tupleApart(v, n, lam)
	return App(App(Name(PhiName), t.Kids[0]), t.Kids[1])
}
