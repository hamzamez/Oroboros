package core

import (
	"fmt"
	"strings"
)

// WHERE LABELS BECOME POSITIONS ON THE RESIDUAL (ADR 0128, data.md §4.7).
//
// The reducer erases every record it sees built: the δ-rules at a value, and
// the currying isomorphism at each binder a record reaches (a let, β, a loop's
// variable, a header). What it cannot see is a record stored as data, a table
// element read back through `t[i].l`: there the record's labels are its
// table's, known from the table's rule. So the residual, closed, first-order
// and monomorphic (ADR 0036), is walked once with each term's SHAPE, the label
// tree its record set has, computed forward from its values and the names they
// are bound to, and the bijection L ≅ {0 … n−1} is applied:
//
//	(#rec L e…)       the tuple of its leaves, nested records flattened by
//	                  associativity, A × (B × C) ≅ A × B × C
//	(#get l r)        r's leaf at l's position, or the tuple of l's leaves
//	(#with l r x)     the tuple of r's leaves with l's replaced by x's
//
// Then the residual is reduced again, so the tuple's own rules (β-tab, product
// flattening, a loop's exits) apply as to any tuple. A projection whose
// operand has no known shape is refused, saying where.

// shape is a term's record structure: a record's labels and each component's
// shape, or a table's element shape. nil is no record.
type shape struct {
	labels []string
	comps  []*shape
	elem   *shape
	parts  []*shape // a product of several values, not a record: its components' shapes
}

func (s *shape) record() bool { return s != nil && s.labels != nil }

// leaves is how many leaves the flattened record has.
func (s *shape) leaves() int {
	if !s.record() {
		return 1
	}
	n := 0
	for _, c := range s.comps {
		n += c.leaves()
	}
	return n
}

// offset is the first leaf of label l, and its component's shape.
func (s *shape) offset(l string) (int, *shape, bool) {
	o := 0
	for i, m := range s.labels {
		if m == l {
			return o, s.comps[i], true
		}
		o += s.comps[i].leaves()
	}
	return 0, nil, false
}

func sameShape(a, b *shape) bool {
	switch {
	case a == nil || b == nil:
		return a == b
	case strings.Join(a.labels, " ") != strings.Join(b.labels, " ") || len(a.comps) != len(b.comps):
		return false
	case !sameShape(a.elem, b.elem) || len(a.parts) != len(b.parts):
		return false
	}
	for i := range a.parts {
		if !sameShape(a.parts[i], b.parts[i]) {
			return false
		}
	}
	for i := range a.comps {
		if !sameShape(a.comps[i], b.comps[i]) {
			return false
		}
	}
	return true
}

// containsRecordForms reports a residual holding a record's form.
func containsRecordForms(t *Term) bool {
	if t == nil {
		return false
	}
	if t.Kind == KApp && len(t.Kids) > 0 && t.Kids[0].Kind == KName {
		switch t.Kids[0].Name {
		case RecName, GetName, WithName, RecSetName:
			return true
		}
	}
	for _, k := range t.Kids {
		if containsRecordForms(k) {
			return true
		}
	}
	return false
}

type eraser struct {
	e     *Env
	env   map[string]*shape
	fresh int
	// infer is the first passes: shapes are collected, nothing refused, until
	// a pass learns nothing (a least fixed point: a loop variable's shape is
	// its initializer's joined with what its loop's agains pass, and a table's
	// with what is stored into it)
	infer   bool
	changed bool
	loops   [][]string // the enclosing loops' variables, innermost last
}

// learn records n's shape where it had none.
func (x *eraser) learn(n string, s *shape) {
	if s == nil || s == noTail || x.env[n] != nil {
		return
	}
	x.env[n], x.changed = s, true
}

// noTail is the shape of a jump, which has no value: an `again`.
var noTail = &shape{}

func join(a, b *shape) (*shape, bool) {
	switch {
	case a == noTail:
		return b, true
	case b == noTail:
		return a, true
	case a != nil && b != nil && len(a.parts) > 0 && len(a.parts) == len(b.parts):
		// a product of values, its components' shapes: one arm's says the other's
		p := make([]*shape, len(a.parts))
		for i := range p {
			if p[i], _ = join(a.parts[i], b.parts[i]); p[i] == nil && (a.parts[i] == nil || b.parts[i] == nil) {
				if p[i] = a.parts[i]; p[i] == nil {
					p[i] = b.parts[i]
				}
			}
		}
		return &shape{parts: p}, true
	case sameShape(a, b):
		return a, true
	}
	return nil, false
}

// PlantProductUnshaped forgets the shapes of a product's components, as before: a buffer of records written in a loop beside
// another cell is refused where it is next read (TestABufferOfProductsWrittenInAnArm).
var PlantProductUnshaped bool

func (x *eraser) name() string {
	x.fresh++
	return fmt.Sprintf("#re%d", x.fresh)
}

// leavesOf is the leaves of a record term r of shape s, r a name: its
// projections at each leaf position.
func leavesOf(r *Term, s *shape) []*Term {
	out := make([]*Term, s.leaves())
	if len(out) == 1 && !PlantProductOfOne {
		return []*Term{r} // a product of one factor is its factor (data.md §3.6)
	}
	for i := range out {
		out[i] = App(r, Int(int64(i)))
	}
	return out
}

// leafAt is leaf i of a record's product r: its projection, and where r is written out,
// its component, π_i ⟨e₀, …⟩ = e_i, nothing dropped but atoms. Left a redex it was a
// table literal's read to every pass that meets it under an obligation's mark, which
// nothing normalizes.
func leafAt(r *Term, i int) *Term {
	if r.Kind == KFn && len(r.Params) == 1 && !PlantLeafRedexKept {
		b := r.Body()
		if b.Kind == KApp && b.Kids[0].Kind == KName && b.Kids[0].Name == r.Params[0] && i < len(b.Kids)-1 {
			for _, c := range b.Kids[1:] {
				if c.Kind == KApp || c.Kind == KFn {
					return App(r, Int(int64(i)))
				}
			}
			return b.Kids[1+i]
		}
	}
	return App(r, Int(int64(i)))
}

// PlantLeafRedexKept leaves the projection of a record written out a redex
// (TestARecordIsAResultBesideOthers).
var PlantLeafRedexKept bool

// productOf is the product of cs: a product of one factor is its factor (data.md §3.6), no tuple.
func productOf(cs []*Term) *Term {
	if len(cs) == 1 && !PlantProductOfOne {
		return cs[0]
	}
	return tupleOf(cs)
}

// PlantProductOfOne makes a record of one field a tuple of one: a table of them, a loop over one and a result that is one are
// refused, the tuple read as a table (TestARecordOfOneFieldIsItsField).
var PlantProductOfOne bool

func tupleOf(cs []*Term) *Term {
	return Fn([]string{TupleBinder}, App(Name(TupleBinder), cs...))
}

// bind is `let n = v in k(n)`, or k(v) when v is a name.
func (x *eraser) bind(v *Term, k func(*Term) *Term) *Term {
	if v.Kind == KName {
		return k(v)
	}
	n := x.name()
	return App(Name("let"), v, Fn([]string{n}, k(Name(n))))
}

func (x *eraser) walk(t *Term) (*Term, *shape, error) {
	switch t.Kind {
	case KName:
		return t, x.env[t.Name], nil
	case KFn:
		body := openNamed(t)
		// A PRODUCT OF SEVERAL VALUES, (fn (k) (k a b)), which a loop or a conditional that writes
		// several state binders hands on: its shape is its components'.
		if len(t.Params) == 1 && body.Kind == KApp && len(body.Kids) > 2 && body.Kids[0].Kind == KName &&
			body.Kids[0].Name == t.Params[0] && !PlantProductUnshaped {
			kids, shapes, err := x.walkShapes(body.Kids)
			if err != nil {
				return nil, nil, err
			}
			return Fn(t.Params, &Term{Kind: KApp, Kids: kids}), &shape{parts: shapes[1:]}, nil
		}
		b, _, err := x.walk(body)
		if err != nil {
			return nil, nil, err
		}
		return Fn(t.Params, b), nil, nil
	case KApp:
	default:
		return t, nil, nil
	}
	op := t.Kids[0]
	// A MAP READ UNDER ITS ELIMINATOR, ((m k) (fn (t p) B)), of a map whose
	// values are records: the payload p has the map's element shape.
	if t.Kids[0].Kind == KApp && len(t.Kids) == 2 && t.Kids[1].Kind == KFn && len(t.Kids[1].Params) == 2 &&
		len(t.Kids[0].Kids) == 2 && t.Kids[0].Kids[0].Kind == KName && !PlantMapRecordUnshaped {
		if s := x.env[t.Kids[0].Kids[0].Name]; s != nil && s.elem.record() {
			k, _, err := x.walk(t.Kids[0].Kids[1])
			if err != nil {
				return nil, nil, err
			}
			f := t.Kids[1]
			x.learn(f.Params[1], s.elem)
			b, bs, err := x.walk(openNamed(f))
			if err != nil {
				return nil, nil, err
			}
			// THE PAYLOAD TAKEN APART ONCE, as `(a, b) = p` takes a tuple
			// apart: its leaves bound by the product's eliminator at the arm's
			// head, each projection (p j) the j-th, so no pass reads (p j) as
			// a table's indexing.
			if !x.infer && s.elem.leaves() >= 2 {
				p := f.Params[1]
				names := make([]string, s.elem.leaves())
				for j := range names {
					names[j] = x.name()
				}
				b = App(Name(p), Fn(names, leafNames(b, p, names)))
			}
			return App(App(t.Kids[0].Kids[0], k), Fn(f.Params, b)), bs, nil
		}
	}
	// A PRODUCT TAKEN APART, (e (fn (a b) B)): each name has its component's shape.
	if op.Kind == KApp && len(t.Kids) == 2 && t.Kids[1].Kind == KFn && len(t.Kids[1].Params) > 1 && !PlantProductUnshaped {
		e, s, err := x.walk(op)
		if err != nil {
			return nil, nil, err
		}
		f := t.Kids[1]
		if s != nil && len(s.parts) == len(f.Params) {
			for i, p := range s.parts {
				x.learn(f.Params[i], p)
			}
		}
		b, bs, err := x.walk(openNamed(f))
		if err != nil {
			return nil, nil, err
		}
		return App(e, Fn(f.Params, b)), bs, nil
	}
	if op.Kind == KName {
		switch {
		case op.Name == RecName && len(t.Kids) >= 3 && t.Kids[1].Kind == KStr:
			s := &shape{labels: strings.Fields(t.Kids[1].Str)}
			var leaves []*Term
			var binds []*Term
			var names []string
			for _, c := range t.Kids[2:] {
				c2, cs, err := x.walk(c)
				if err != nil {
					return nil, nil, err
				}
				s.comps = append(s.comps, cs)
				if !cs.record() {
					leaves = append(leaves, c2)
					continue
				}
				// a nested record: its leaves, through a name bound once
				n := x.name()
				binds, names = append(binds, c2), append(names, n)
				leaves = append(leaves, leavesOf(Name(n), cs)...)
			}
			out := productOf(leaves)
			for i := len(names) - 1; i >= 0; i-- {
				out = App(Name("let"), binds[i], Fn([]string{names[i]}, out))
			}
			return out, s, nil
		case op.Name == GetName && len(t.Kids) == 3 && t.Kids[1].Kind == KStr:
			r, s, err := x.walk(t.Kids[2])
			if err != nil {
				return nil, nil, err
			}
			if !s.record() && x.infer {
				return t, nil, nil
			}
			if !s.record() {
				return nil, nil, fmt.Errorf("the projection %s reads a term whose record labels are not "+
					"known where it is a value (ADR 0128, data.md §4.7): %s", Spell(t.Kids[1].Str), ShowTerm(t.Kids[2]))
			}
			o, cs, ok := s.offset(t.Kids[1].Str)
			if !ok {
				return nil, nil, outsideProjection(t.Kids[1].Str, s.labels)
			}
			if s.leaves() == 1 && !PlantProductOfOne {
				return r, cs, nil
			}
			if !cs.record() {
				return leafAt(r, o), cs, nil
			}
			return x.bind(r, func(n *Term) *Term {
				cs := make([]*Term, cs.leaves())
				for i := range cs {
					cs[i] = App(n, Int(int64(o+i)))
				}
				return productOf(cs)
			}), cs, nil
		case op.Name == WithName && len(t.Kids) == 4 && t.Kids[1].Kind == KStr:
			r, s, err := x.walk(t.Kids[2])
			if err != nil {
				return nil, nil, err
			}
			v, vs, err := x.walk(t.Kids[3])
			if err != nil {
				return nil, nil, err
			}
			if !s.record() && x.infer {
				return t, nil, nil
			}
			if !s.record() {
				return nil, nil, fmt.Errorf("the override of %s is of a term whose record labels are not "+
					"known where it is a value (ADR 0128, data.md §4.7): %s", Spell(t.Kids[1].Str), ShowTerm(t.Kids[2]))
			}
			o, cs, ok := s.offset(t.Kids[1].Str)
			if !ok {
				return nil, nil, outsideOverride(t.Kids[1].Str, s.labels)
			}
			if !sameShape(cs, vs) && cs.record() {
				return nil, nil, fmt.Errorf("the override of %s gives a value that is not a record of its labels",
					Spell(t.Kids[1].Str))
			}
			out := x.bind(r, func(rn *Term) *Term {
				return x.bind(v, func(vn *Term) *Term {
					leaves := leavesOf(rn, s)
					if cs.record() {
						for i, c := range leavesOf(vn, cs) {
							leaves[o+i] = c
						}
					} else {
						leaves[o] = vn
					}
					return productOf(leaves)
				})
			})
			return out, s, nil
		case op.Name == "let" && len(t.Kids) == 3 && t.Kids[2].Kind == KFn && len(t.Kids[2].Params) == 1:
			v, vs, err := x.walk(t.Kids[1])
			if err != nil {
				return nil, nil, err
			}
			k := t.Kids[2]
			x.learn(k.Params[0], vs)
			b, bs, err := x.walk(openNamed(k))
			if err != nil {
				return nil, nil, err
			}
			return App(op, v, Fn(k.Params, b)), bs, nil
		case op.Name == "if" && len(t.Kids) == 4:
			c, _, err := x.walk(t.Kids[1])
			if err != nil {
				return nil, nil, err
			}
			a, as, err := x.walk(t.Kids[2])
			if err != nil {
				return nil, nil, err
			}
			b, bs, err := x.walk(t.Kids[3])
			if err != nil {
				return nil, nil, err
			}
			s, _ := join(as, bs)
			return App(op, c, a, b), s, nil
		case isPhi(t) && !PlantPhiUnshaped:
			// a φ of m names is its conditional's product (the book's finding 228)
			v, s, err := x.walk(t.Kids[1])
			if err != nil {
				return nil, nil, err
			}
			return App(op, v), s, nil
		case op.Name == "again":
			kids, shapes, err := x.walkShapes(t.Kids[1:])
			if err != nil {
				return nil, nil, err
			}
			if len(x.loops) > 0 {
				ps := x.loops[len(x.loops)-1]
				for i, s := range shapes {
					if i < len(ps) {
						x.learn(ps[i], s)
					}
				}
			}
			return App(op, kids...), noTail, nil
		case op.Name == "set" && len(t.Kids) == 4:
			kids, shapes, err := x.walkShapes(t.Kids[1:])
			if err != nil {
				return nil, nil, err
			}
			s := shapes[0]
			if shapes[2].record() {
				s = &shape{elem: shapes[2]}
			}
			return App(op, kids...), s, nil
		case IsRequireWhere(t) && IsSortClaim(t.Kids[2]):
			// A CALL'S SORT CLAIM (ADR 0154): its value is its body's. Its copy of
			// the argument is erased as the body is; a copy whose records the
			// eraser cannot shape alone (a record read through a table rule whose
			// binder is the body's) leaves the claim to the body's demands.
			b, s, err := x.walk(t.Kids[3])
			if err != nil {
				return nil, nil, err
			}
			c, _, cerr := x.walk(t.Kids[2])
			if cerr != nil {
				return b, s, nil
			}
			return App(op, t.Kids[1], c, b), s, nil
		case (op.Name == RequireWhereName && len(t.Kids) == 4 || op.Name == RequireName && len(t.Kids) == 5) && !PlantMapRecordUnshaped:
			// A CONTRACT MARK'S VALUE IS ITS BODY'S, and so is its shape: a
			// map's insert carries its capacity's `where` (ADR 0121).
			kids, shapes, err := x.walkShapes(t.Kids[1:])
			if err != nil {
				return nil, nil, err
			}
			return App(op, kids...), shapes[len(shapes)-1], nil
		case op.Name == "insert" && len(t.Kids) == 4:
			// A MAP'S VALUE A RECORD (ADR 0128 item 7): the map's element shape,
			// as a table's store gives its table one.
			kids, shapes, err := x.walkShapes(t.Kids[1:])
			if err != nil {
				return nil, nil, err
			}
			s := shapes[0]
			if shapes[2].record() {
				s = &shape{elem: shapes[2]}
			}
			return App(op, kids...), s, nil
		case op.Name == "build-map" && len(t.Kids) == 3 && t.Kids[2].Kind == KFn,
			op.Name == "build" && len(t.Kids) == 3 && t.Kids[2].Kind == KFn:
			n, _, err := x.walk(t.Kids[1])
			if err != nil {
				return nil, nil, err
			}
			f := t.Kids[2]
			b, bs, err := x.walk(openNamed(f))
			if err != nil {
				return nil, nil, err
			}
			if len(f.Params) == 1 {
				x.learn(f.Params[0], bs)
			}
			return App(op, n, Fn(f.Params, b)), bs, nil
		case op.Name == "loop" && len(t.Kids) >= 2 && t.Kids[1].Kind == KFn:
			f := t.Kids[1]
			var inits []*Term
			for i, z := range t.Kids[2:] {
				z2, zs, err := x.walk(z)
				if err != nil {
					return nil, nil, err
				}
				inits = append(inits, z2)
				if i < len(f.Params) {
					x.learn(f.Params[i], zs)
				}
			}
			x.loops = append(x.loops, f.Params)
			b, bs, err := x.walk(openNamed(f))
			x.loops = x.loops[:len(x.loops)-1]
			if err != nil {
				return nil, nil, err
			}
			if bs == noTail {
				bs = nil
			}
			return App(op, append([]*Term{Fn(f.Params, b)}, inits...)...), bs, nil
		case (op.Name == "table" || op.Name == "array") && len(t.Kids) >= 2:
			kids, shapes, err := x.walkShapes(t.Kids[1:])
			if err != nil {
				return nil, nil, err
			}
			var elem *shape
			if op.Name == "table" && len(t.Kids) == 3 && t.Kids[2].Kind == KFn {
				f := t.Kids[2]
				b, bs, err := x.walk(openNamed(f))
				if err != nil {
					return nil, nil, err
				}
				kids[1], elem = Fn(f.Params, b), bs
			} else if op.Name == "array" {
				elem = shapes[0]
			}
			if elem.record() {
				return App(op, kids...), &shape{elem: elem}, nil
			}
			return App(op, kids...), nil, nil
		}
		// alloc(t) is t, extensionally (ADR 0115), and so is its shape
		if op.Name == "alloc" && len(t.Kids) == 2 && !PlantLiteralUnshaped {
			a, s, err := x.walk(t.Kids[1])
			if err != nil {
				return nil, nil, err
			}
			return App(op, a), s, nil
		}
		// A TABLE READ, (t i), of a table whose elements are records.
		if s := x.env[op.Name]; s != nil && s.elem != nil && len(t.Kids) == 2 {
			i, _, err := x.walk(t.Kids[1])
			if err != nil {
				return nil, nil, err
			}
			return App(op, i), s.elem, nil
		}
	}
	kids, shapes, err := x.walkShapes(t.Kids)
	if err != nil {
		return nil, nil, err
	}
	// a literal table's read, ((array e…) i): an entry's shape
	if op.Kind == KApp && len(t.Kids) == 2 && shapes[0] != nil && shapes[0].elem.record() && !PlantLiteralUnshaped {
		return &Term{Kind: KApp, Kids: kids}, shapes[0].elem, nil
	}
	return &Term{Kind: KApp, Kids: kids}, nil, nil
}

// PlantPhiUnshaped forgets what a φ's components are, as before: `qs[n].x` after a conditional that writes qs and another cell, inside one
// more conditional, is a projection of no known labels (TestAPhisComponentsHaveTheirShapes).
var PlantPhiUnshaped bool

// PlantLiteralUnshaped forgets a literal table's records: `t[i].x` of a table written out is refused as a projection of no known
// labels (TestARecordOfOneFieldIsItsField).
var PlantLiteralUnshaped bool

func (x *eraser) walkAll(ts []*Term) ([]*Term, error) {
	out, _, err := x.walkShapes(ts)
	return out, err
}

func (x *eraser) walkShapes(ts []*Term) ([]*Term, []*shape, error) {
	out := make([]*Term, len(ts))
	shapes := make([]*shape, len(ts))
	for i, k := range ts {
		k2, s, err := x.walk(k)
		if err != nil {
			return nil, nil, err
		}
		out[i], shapes[i] = k2, s
	}
	return out, shapes, nil
}

// eraseRecords applies the bijection to a residual that still holds a record's
// form, and reduces the result again (data.md §4.7).
func (e *Env) eraseRecords(nf *Term, fuel *int) (*Term, error) {
	if PlantRecordsUnerased {
		return nf, nil
	}
	nf = e.readClaims(nf, fuel)
	x := &eraser{e: e, env: map[string]*shape{}, infer: true}
	if nf.Kind == KFn {
		for _, p := range nf.Params {
			if s := shapeOf(e.header[p]); s != nil {
				x.env[p] = s
			}
		}
	}
	for i := 0; i < 64; i++ {
		x.changed = false
		if _, _, err := x.walk(nf); err != nil {
			return nil, err
		}
		if !x.changed {
			break
		}
	}
	x.infer, x.fresh = false, 0
	t, _, err := x.walk(nf)
	if err != nil {
		return nil, err
	}
	return normalize(t, e, fuel)
}

// PlantRecordsUnerased leaves a residual's records unplaced, as before the
// pass: a table of records reaches the printers as forms no target has.
var PlantRecordsUnerased bool

// PlantMapRecordUnshaped forgets a map read's payload shape: a record as a
// map's value is refused as a projection of no known labels again
// (TestAProductIsAMapsValue).
var PlantMapRecordUnshaped bool

// leafNames replaces each projection (p j) in t, j a literal leaf, by names[j].
func leafNames(t *Term, p string, names []string) *Term {
	if t == nil {
		return nil
	}
	if t.Kind == KApp && len(t.Kids) == 2 && t.Kids[0].Kind == KName && t.Kids[0].Name == p &&
		t.Kids[1].Kind == KInt && t.Kids[1].Int >= 0 && int(t.Kids[1].Int) < len(names) {
		return Name(names[t.Kids[1].Int])
	}
	if len(t.Kids) == 0 {
		return t
	}
	kids := make([]*Term, len(t.Kids))
	changed := false
	for i, k := range t.Kids {
		kids[i] = leafNames(k, p, names)
		if kids[i] != k {
			changed = true
		}
	}
	if !changed {
		return t
	}
	out := *t
	out.Kids = kids
	return &out
}

// readClaims is nf with each claim's condition that holds a record's form reduced again: a claim hoisted from a value nothing
// reads is of the term as it was written, and what its names stand for was substituted into it after, (#get l (#with m r x)) at
// a record r the lens laws read. Erased as it is, it would be a product, of which neither the IR nor the logic knows a thing.
func (e *Env) readClaims(t *Term, fuel *int) *Term {
	if t == nil || PlantHoistedUnread || !containsRecordForms(t) {
		return t
	}
	if t.Kind == KFn {
		return Fn(t.Params, e.readClaims(openNamed(t), fuel))
	}
	if t.Kind != KApp {
		return t
	}
	c := *t
	c.Kids = make([]*Term, len(t.Kids))
	for i, k := range t.Kids {
		c.Kids[i] = e.readClaims(k, fuel)
	}
	if IsRequireWhere(&c) && !IsInvariantMark(&c) && containsRecordForms(c.Kids[2]) {
		return e.reduceCondition(&c, c.Kids[3], fuel)
	}
	return &c
}

// PlantHoistedUnread erases a hoisted claim's condition as it was written, as before: a lent record's component is proven nowhere
// (TestAComponentsWriteIsItsOwn).
var PlantHoistedUnread bool

// NormalizeUnder is Normalize of a definition under its header: a parameter whose set is a record's, or a table's of records, has
// its labels, which its body alone does not say.
func NormalizeUnder(sig *Sig, t *Term, e *Env, fuel int) (*Term, error) {
	if sig != nil && t != nil && t.Kind == KFn && len(t.Params) == len(sig.Params) && !PlantHeaderUnshaped {
		was := e.header
		e.header = map[string]string{}
		for i, p := range t.Params {
			e.header[p] = sig.Params[i].Type
		}
		defer func() { e.header = was }()
	}
	return Normalize(t, e, fuel)
}

// shapeOf is a set's shape: a record's labels, or its elements', nil for any other.
func shapeOf(ty string) *shape {
	if IsRecord(ty) {
		labels, types := RecordFields(ty)
		s := &shape{labels: labels}
		for _, t := range types {
			s.comps = append(s.comps, shapeOf(t))
		}
		return s
	}
	if elem := ArrayElem(strings.Replace(ty, "buffer ", "array ", 1)); IsRecord(elem) {
		return &shape{elem: shapeOf(elem)}
	}
	return nil
}

// PlantHeaderUnshaped reduces a definition with no label of its header's, as before: one lent a table of records that writes a
// component is decided nowhere (TestATableOfProductsOwesItsElements).
var PlantHeaderUnshaped bool
