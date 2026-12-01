package emit

import (
	"fmt"

	"oroboros/core"
)

// FLATTENING A PRODUCT IS CURRYING, AND THAT IS THE WHOLE PASS.
//
// products.md derives the product as `Π` over a statically finite index set,
// and derives its representation from one isomorphism:
//
//	Π_{(i,j) ∈ I×J} V  ≅  Π_{i∈I} Π_{j∈J} V
//
// Right to left is an array of k-tuples; left to right is a flat table indexed
// by `k·i + j`. They are the same object, so **which one is emitted is a target
// decision** (ADR 0003), and this pass emits the flat one — for a reason that
// is measured rather than chosen: it is what `tree.oro`, `freq.oro` and
// `kara/core.oro` already write by hand, so adopting the type cannot cost
// speed on any host. The other representations are a target declaration and a
// benchmark, in that order, and products.md §8 says not to pick one by argument.
//
// So the pass is one rewrite in four positions, and after it the term is
// EXACTLY what a hand-strided program is: ordinary tables and ordinary index
// arithmetic. Nothing downstream — the checker, the refinement layer, the
// interval analysis, the four backends — learns that products exist. That is
// the point, and it is why this could be built without touching a backend.
//
//	((t i) j)              ->  (t (+ (* k i) j))          projection, j static
//	(set b i (tuple v…))   ->  k nested sets              construction
//	(len t)                ->  (/ (len t) k)              elements, not slots
//	(build n f)            ->  (build (* k n) f)          capacity in slots
//
// WHY THE FIELD INDEX MUST BE STATIC IS NOT A RESTRICTION WE IMPOSE.
// tables.md §5.3: a dynamic index forces homogeneity and forces existence, and
// it is the same condition doing both. Read backwards it defines the product —
// a statically indexed table may vary its family — so a product whose field
// index were dynamic would simply be an array, and it is one.

// prodTable reports the arity of a table whose element is a product, and the
// element type the flat table gets.
//
// COMPONENTS MUST SHARE A REPRESENTATION, and that is what this build covers.
// `(array int int)` is `Π_{Fin 2} int`, a fixed-length HOMOGENEOUS table, and it
// flattens into a table of the same element. `(array int string)` is the
// genuinely heterogeneous product; it is a type, it type-checks, and it has no
// representation here — that is the layout machinery products.md §8 puts last,
// and refusing it by name is better than flattening it into a slot that cannot
// hold both.
func prodTable(ty string) (int, string, bool) {
	elem := core.ArrayElem(ty)
	if elem == "" {
		return 0, "", false
	}
	parts := core.ProdTypes(elem)
	if core.IsRecord(elem) && !PlantRecordTableKept {
		parts = core.RecordLeafTypes(elem) // a record is its leaves (data.md §4.7)
	}
	if len(parts) < 2 {
		return 0, "", false
	}
	// The flat element must hold every component. Where each is an integer —
	// possibly a range — that is the join, which is the same rule `bufferElem`
	// uses when a buffer has several stores.
	// THROUGH IntRange AND NOT ValueType, which is scalarrange-2026-08-31's own
	// trap: `ValueType` normalises a range to `int` because that is the TYPING
	// answer, and this wants the REPRESENTATION one. Calling the wrong one gave
	// `array int` where `array int 0 65535` was meant, so a pair of bytes lost
	// its element width and every operation reading one went unbounded — the
	// same distinction `storedRange` records one layer down.
	lo, hi, any, wide := int64(0), int64(0), false, false
	for _, p := range parts {
		l, h, ok := core.IntRange(p)
		if !ok {
			// A component with no range is an `int` if it is one, and
			// otherwise has no place in a flat table of integers.
			if p != "int" {
				return 0, "", false
			}
			wide = true
			continue
		}
		if !any || l < lo {
			lo = l
		}
		if !any || h > hi {
			hi = h
		}
		any = true
	}
	if wide || !any {
		return len(parts), "int", true
	}
	return len(parts), fmt.Sprintf("int %d %d", lo, hi), true
}

// FlattenType rewrites a type so that no product survives in it: an array or
// buffer of a k-product becomes a table of the flat element. Every other type
// is returned unchanged.
func FlattenType(ty string) string {
	k, elem, ok := prodTable(ty)
	if !ok {
		return ty
	}
	if core.IsBuffer(ty) {
		return "buffer " + elem
	}
	_ = k
	return "array " + elem
}

// FlattenProducts rewrites an array of products into a flat table and returns
// the number of projections it uncurried. It returns the ORIGINAL term when
// nothing fired: a pass that rebuilds a term it did not change hands back a
// different pointer, and this compiler has been bitten four times by a map keyed
// on one.
func FlattenProducts(tgt *Target, sig *core.Sig, t *core.Term) (*core.Term, *core.Sig, int, error) {
	f := &flattener{tgt: tgt, arity: map[string]int{}}
	if sig != nil && t != nil && t.Kind == core.KFn {
		// The signature is the only place a product can be DECLARED, so it is
		// the only seed. A local `build` is found on the way down, from the
		// products it stores.
		body, raw, _ := openFresh(t, map[string]bool{}, mangle)
		for i, name := range raw {
			if i >= len(sig.Params) {
				break
			}
			if k, _, ok := prodTable(sig.Params[i].Type); ok {
				f.arity[name] = k
			}
		}
		if len(f.arity) == 0 && !f.anyProduct(body) {
			return t, sig, 0, nil
		}
		out, err := f.walk(body)
		if err != nil {
			return t, sig, 0, err
		}
		if f.n == 0 {
			return t, sig, 0, nil
		}
		return core.Fn(raw, out), flattenSig(sig), f.n, nil
	}
	if !f.anyProduct(t) {
		return t, sig, 0, nil
	}
	out, err := f.walk(t)
	if err != nil || f.n == 0 {
		return t, sig, 0, err
	}
	return out, flattenSig(sig), f.n, nil
}

// flattenSig rewrites the declared types so the checker, which runs after this
// pass, sees the flat table the program has become.
func flattenSig(sig *core.Sig) *core.Sig {
	if sig == nil {
		return nil
	}
	out := *sig
	out.Params = append([]core.SigParam(nil), sig.Params...)
	for i := range out.Params {
		out.Params[i].Type = FlattenType(out.Params[i].Type)
	}
	if !PlantResultUnflattened {
		out.Result = FlattenType(out.Result)
	}
	out.Results = append([]string(nil), sig.Results...)
	for i := range out.Results {
		out.Results[i] = FlattenType(out.Results[i])
	}
	return &out
}

type flattener struct {
	tgt   *Target
	arity map[string]int          // a table's name -> the arity of its product element
	split map[string][]*core.Term // a literal table of tuples of several sorts -> its columns, each a table
	n     int
}

// columns is a literal table of k-tuples as its k columns, where they are not all of one sort: [0, n) → A × B ≅ ([0, n) → A) × ([0, n) → B),
// where the interleaving of Theorem P needs one table's element set to hold A and B. A string's column beside an integer's was put in one
// table, which no host has (a menu's (command, text), 2026-12-01).
func (f *flattener) columns(t *core.Term) []*core.Term {
	k, flat := f.litProduct(t)
	if k == 0 || PlantMixedTupleInterleaved {
		return nil
	}
	cols := make([]*core.Term, k)
	sorts := map[core.Kind]bool{}
	for j := range cols {
		kids := []*core.Term{t.Kids[0]}
		for i := 1 + j; i < len(flat.Kids); i += k {
			kids = append(kids, flat.Kids[i])
			switch e := flat.Kids[i].Kind; e {
			case core.KStr, core.KBool:
				sorts[e] = true
			default:
				sorts[core.KInt] = true
			}
		}
		cols[j] = &core.Term{Kind: core.KApp, Kids: kids}
	}
	if len(sorts) < 2 {
		return nil
	}
	return cols
}

// PlantMixedTupleInterleaved puts a literal table of tuples of several sorts in one table (TestTinyRetroPadsMenus).
var PlantMixedTupleInterleaved bool

// columnsOf are the columns a table read's head is read through, where it is split.
func (f *flattener) columnsOf(h *core.Term) []*core.Term {
	if h.Kind == core.KName {
		return f.split[h.Name]
	}
	return f.columns(h)
}

// anyProduct is the cheap test that lets a program with no products pay nothing:
// a product literal in a store is the only way one can appear without being
// declared.
func (f *flattener) anyProduct(t *core.Term) bool {
	if t == nil {
		return false
	}
	if f.isKind(t, "table-set") && len(t.Kids) == 4 && f.prodLit(t.Kids[3]) != nil {
		return true
	}
	if k, _ := f.litProduct(t); k > 0 {
		return true
	}
	if t.Kind == core.KFn {
		return f.anyProduct(t.Closed())
	}
	for _, k := range t.Kids {
		if f.anyProduct(k) {
			return true
		}
	}
	return false
}

func (f *flattener) isKind(t *core.Term, kind string) bool {
	if t == nil || t.Kind != core.KApp || len(t.Kids) == 0 || t.Kids[0].Kind != core.KName {
		return false
	}
	p, ok := f.tgt.Prims[t.Kids[0].Name]
	return ok && p.Kind == kind
}

// prodLit returns the components of `(tuple v1 … vk)` used as a VALUE — the
// product's introduction form — or nil.
//
// A tuple reads as its Church term `(fn (#k) (#k v…))` (spec/data.md §3.4), so
// this is `multiValue`'s shape at any arity of two or more: the one recogniser
// the backends already use for several results, now the one this pass uses for
// an element. `(array a b)` is a table of two and no longer a product.
func (f *flattener) prodLit(t *core.Term) []*core.Term {
	if t == nil || t.Kind != core.KFn || len(t.Params) != 1 {
		return nil
	}
	b := t.Body()
	if b.Kind != core.KApp || len(b.Args()) < 2 {
		return nil
	}
	parts, _ := multiValue(t, len(b.Args()))
	return parts
}

// litProduct is a table literal whose every element is a product literal of
// one arity k ≥ 2, and the flat literal of their components in order.
func (f *flattener) litProduct(t *core.Term) (int, *core.Term) {
	if !f.isKind(t, "array") || len(t.Kids) < 2 {
		return 0, nil
	}
	k := 0
	flat := []*core.Term{t.Kids[0]}
	for _, e := range t.Kids[1:] {
		vs := f.prodLit(e)
		if vs == nil || k != 0 && len(vs) != k {
			return 0, nil
		}
		k = len(vs)
		flat = append(flat, vs...)
	}
	return k, &core.Term{Kind: core.KApp, Kids: flat}
}

// onlyReads reports whether every occurrence of the name x in t reads a table
// of k-tuples through its arity: ((x i) (fn (y₁ … yₖ) …)), ((x i) j) with j a
// constant, or (len x).
func onlyReads(t *core.Term, x string, k int) bool {
	total, reads := 0, 0
	var walk func(t *core.Term)
	walk = func(t *core.Term) {
		if t == nil {
			return
		}
		if t.Kind == core.KName && t.Name == x {
			total++
			return
		}
		if t.Kind == core.KApp && len(t.Kids) == 2 {
			if in := t.Kids[0]; in.Kind == core.KApp && len(in.Kids) == 2 && in.Kids[0].Kind == core.KName &&
				in.Kids[0].Name == x && (t.Kids[1].Kind == core.KFn && len(t.Kids[1].Params) == k || t.Kids[1].Kind == core.KInt) {
				reads++
			}
			if t.Kids[0].Kind == core.KName && t.Kids[0].Name == "len" && t.Kids[1].Kind == core.KName && t.Kids[1].Name == x {
				reads++
			}
		}
		if t.Kind == core.KFn {
			walk(t.Closed())
			return
		}
		for _, c := range t.Kids {
			walk(c)
		}
	}
	walk(t)
	return total > 0 && total == reads
}

// headArity is the arity of a table read's head, a name bound to a table of
// products or a literal one, and the head the flat table is read through.
func (f *flattener) headArity(h *core.Term) (int, *core.Term) {
	if h.Kind == core.KName {
		return f.arity[h.Name], h
	}
	if k, flat := f.litProduct(h); k > 0 && !PlantNoLiteralProduct {
		return k, flat
	}
	return 0, nil
}

// PlantNoLiteralProduct leaves a literal table of tuples unflattened, as
// before finding 101: read at an index not known when compiling, its element
// reaches the lowering as two values where one is wanted.
var PlantNoLiteralProduct bool

func mul(k int, e *core.Term) *core.Term {
	if e.Kind == core.KInt {
		return core.Int(int64(k) * e.Int)
	}
	return core.App(core.Name("*"), core.Int(int64(k)), e)
}

func add(e *core.Term, j int) *core.Term {
	if j == 0 {
		return e
	}
	if e.Kind == core.KInt {
		return core.Int(e.Int + int64(j))
	}
	return core.App(core.Name("+"), e, core.Int(int64(j)))
}

// elements are the components of an element of a table of products, `(t i)`.
func (f *flattener) elements(t *core.Term) []*core.Term {
	if t == nil || t.Kind != core.KApp || len(t.Kids) != 2 || t.Kids[0].Kind != core.KName {
		return nil
	}
	n := f.arity[t.Kids[0].Name]
	if n == 0 {
		return nil
	}
	out := make([]*core.Term, n)
	for j := range out {
		out[j] = core.App(t, core.Int(int64(j)))
	}
	return out
}

func (f *flattener) walk(t *core.Term) (*core.Term, error) {
	if t == nil {
		return nil, nil
	}

	// A TABLE SPLIT INTO ITS COLUMNS, read: each component is its column's element
	if t.Kind == core.KApp && len(t.Kids) == 2 && t.Kids[0].Kind == core.KApp && len(t.Kids[0].Kids) == 2 {
		if cols := f.columnsOf(t.Kids[0].Kids[0]); cols != nil {
			idx := t.Kids[0].Kids[1]
			switch k := t.Kids[1]; {
			case k.Kind == core.KFn && len(k.Params) == len(cols):
				body, raw, _ := openFresh(k, map[string]bool{}, mangle)
				out, err := f.walk(body)
				if err != nil {
					return nil, err
				}
				ix, err := f.walk(idx)
				if err != nil {
					return nil, err
				}
				for j := len(cols) - 1; j >= 0; j-- {
					c, err := f.walk(cols[j])
					if err != nil {
						return nil, err
					}
					out = core.App(core.Name("let"), core.App(c, ix), core.Fn([]string{raw[j]}, out))
				}
				f.n++
				return out, nil
			case k.Kind == core.KInt && k.Int >= 0 && int(k.Int) < len(cols):
				f.n++
				return f.walk(core.App(cols[k.Int], idx))
			}
		}
	}
	if f.isKind(t, "len") && len(t.Kids) == 2 && t.Kids[1].Kind == core.KName && f.split[t.Kids[1].Name] != nil {
		f.n++
		return core.App(t.Kids[0], f.split[t.Kids[1].Name][0]), nil
	}

	// ELIMINATION — `((t i) (fn (x₀ … xₖ₋₁) M))`, a tuple pattern on an element,
	// `(x, y) = p[i]`. By η for products, p = ⟨π₀ p, …, πₖ₋₁ p⟩, so the
	// eliminator applied to an element is the continuation applied to its
	// projections, each then uncurried below: (λx⃗. M) (t (k·i + 0)) … The index
	// is pure here (an impure argument is let-bound by β, ADR 0010), so it may be
	// repeated. Missing, the pair reached lowering as an application and was
	// read as a map's (present, value), x the flag (the book's finding 64).
	if t.Kind == core.KApp && len(t.Kids) == 2 && t.Kids[1].Kind == core.KFn && !PlantNoProductElim {
		inner, k := t.Kids[0], t.Kids[1]
		if inner.Kind == core.KApp && len(inner.Kids) == 2 {
			if n, head := f.headArity(inner.Kids[0]); n > 0 && len(k.Params) == n {
				projs := make([]*core.Term, n)
				for j := range projs {
					projs[j] = core.App(inner, core.Int(int64(j)))
				}
				// a literal head is flat already, so its projections are
				// uncurried here: the flat literal has no arity to read
				if head != inner.Kids[0] {
					idx, err := f.walk(inner.Kids[1])
					if err != nil {
						return nil, err
					}
					for j := range projs {
						projs[j] = core.App(head, add(mul(n, idx), j))
					}
					f.n++
				}
				return f.walk(core.App(k, projs...))
			}
		}
	}

	// PROJECTION of a product written out, `((fn (k) (k a b)) j)`: its component.
	if t.Kind == core.KApp && len(t.Kids) == 2 && t.Kids[1].Kind == core.KInt && !PlantProductStoredBare {
		if vs := f.prodLit(t.Kids[0]); vs != nil && t.Kids[1].Int >= 0 && t.Kids[1].Int < int64(len(vs)) {
			return f.walk(vs[t.Kids[1].Int])
		}
	}

	// PROJECTION — `((t i) j)`, the curried form, uncurried.
	if t.Kind == core.KApp && len(t.Kids) == 2 && t.Kids[1].Kind == core.KInt {
		inner := t.Kids[0]
		if inner.Kind == core.KApp && len(inner.Kids) == 2 {
			if k, head := f.headArity(inner.Kids[0]); k > 0 {
				j := int(t.Kids[1].Int)
				if j < 0 || j >= k {
					return nil, fmt.Errorf("field %d of a %d-component product: "+
						"a product's field index is static and must name a field", j, k)
				}
				idx, err := f.walk(inner.Kids[1])
				if err != nil {
					return nil, err
				}
				f.n++
				return core.App(head, add(mul(k, idx), j)), nil
			}
		}
	}

	// FIELD UPDATE — `(set (b i) j v)`, the exact dual of `((b i) j)`.
	//
	// Set applied to a PROJECTION, because read applied to a projection is what
	// a field access is; one surface, both directions. Without it a program that
	// changes one field has to rewrite the whole element, which is what the
	// run-length counter in freq.oro would have had to do — and rewriting a
	// field you did not change is how a swap becomes a copy (effects.md §7c).
	if f.isKind(t, "table-set") && len(t.Kids) == 4 && t.Kids[2].Kind == core.KInt {
		if proj := t.Kids[1]; proj.Kind == core.KApp && len(proj.Kids) == 2 &&
			proj.Kids[0].Kind == core.KName {
			if k, ok := f.arity[proj.Kids[0].Name]; ok {
				j := int(t.Kids[2].Int)
				if j < 0 || j >= k {
					return nil, fmt.Errorf("field %d of a %d-component product", j, k)
				}
				idx, err := f.walk(proj.Kids[1])
				if err != nil {
					return nil, err
				}
				v, err := f.walk(t.Kids[3])
				if err != nil {
					return nil, err
				}
				f.n++
				return core.App(t.Kids[0], proj.Kids[0], add(mul(k, idx), j), v), nil
			}
		}
	}

	// CONSTRUCTION — `(set b i (tuple v1 … vk))` becomes k stores, and the
	// order is the field order so the emitted code reads like the source.
	if f.isKind(t, "table-set") && len(t.Kids) == 4 {
		if root := BufferRoot(t.Kids[1]); root != "" {
			if k, ok := f.arity[root]; ok {
				// THE VALUE UNDER BINDINGS, `b[i] := (x = e; (…))` and `b[i] := b[i] with { l : e }`:
				// E[let x = e in v] is let x = e in E[v], where the buffer is a name and
				// the index a value, both evaluated whenever; and a binding of an element
				// of a table of products is its projections' name, so it is them.
				value := t.Kids[3]
				var outer []*core.Term
				whole := t.Kids[1].Kind == core.KName && !PlantProductStoredBare
				for whole && value.Kind == core.KApp && len(value.Kids) == 3 && value.Kids[0].Kind == core.KName &&
					value.Kids[0].Name == "let" && value.Kids[2].Kind == core.KFn && len(value.Kids[2].Params) == 1 {
					e := value.Kids[1]
					if e.Kind == core.KApp && len(e.Kids) == 2 {
						if n, _ := f.headArity(e.Kids[0]); n > 0 {
							value = value.Kids[2].OpenWith([]*core.Term{e})
							continue
						}
					}
					body, raw, _ := openFresh(value.Kids[2], map[string]bool{}, mangle)
					outer = append(outer, core.App(value.Kids[0], e, core.Fn(raw, core.Name(raw[0]))))
					value = body
				}
				vs := f.prodLit(value)
				if whole && vs == nil {
					vs = f.elements(value)
				}
				if vs == nil {
					return nil, fmt.Errorf("a table whose element is a %d-component "+
						"product is written with a tuple, `(v1, …, v%d)`, not with a scalar", k, k)
				}
				if len(vs) != k {
					return nil, fmt.Errorf("%d values stored into a %d-component product",
						len(vs), k)
				}
				b, err := f.walk(t.Kids[1])
				if err != nil {
					return nil, err
				}
				idx, err := f.walk(t.Kids[2])
				if err != nil {
					return nil, err
				}
				for j, v := range vs {
					vv, err := f.walk(v)
					if err != nil {
						return nil, err
					}
					// the k stores are one, of a value evaluated before it: a component
					// that reads the buffer is read before the first of them
					if whole && j > 0 && mentionsName(vv, root) {
						n := fmt.Sprintf("%s#c%d", root, 1000*f.n+len(outer))
						outer = append(outer, core.App(core.Name("let"), vv, core.Fn([]string{n}, core.Name(n))))
						vv = core.Name(n)
					}
					b = core.App(t.Kids[0], b, add(mul(k, idx), j), vv)
				}
				f.n++
				for j := len(outer) - 1; j >= 0; j-- {
					l := outer[j]
					e, err := f.walk(l.Kids[1])
					if err != nil {
						return nil, err
					}
					b = core.App(l.Kids[0], e, core.Fn([]string{l.Kids[2].Params[0]}, b))
				}
				return b, nil
			}
		}
	}

	// LENGTH — a table of products has as many ELEMENTS as it has slots divided
	// by the arity, and a program that asks how many words there are must not be
	// told how many offsets there are.
	if t.Kind == core.KApp && len(t.Kids) == 2 && t.Kids[0].Kind == core.KName &&
		t.Kids[1].Kind == core.KName {
		if p, ok := f.tgt.Prims[t.Kids[0].Name]; ok && p.Kind == "len" {
			if k, ok := f.arity[t.Kids[1].Name]; ok {
				f.n++
				return core.App(core.Name("/"), t, core.Int(int64(k))), nil
			}
		}
	}

	// A `build` whose stores are products: its capacity is in slots, and its
	// binder joins the environment for the body.
	if f.isKind(t, "table-build") && len(t.Kids) == 3 &&
		t.Kids[2].Kind == core.KFn && len(t.Kids[2].Params) == 1 {
		lam := t.Kids[2]
		body, raw, _ := openFresh(lam, map[string]bool{}, mangle)
		if k := f.storedArity(body, raw[0]); k > 0 {
			f.arity[raw[0]] = k
			inner, err := f.walk(body)
			delete(f.arity, raw[0])
			if err != nil {
				return nil, err
			}
			n, err := f.walk(t.Kids[1])
			if err != nil {
				return nil, err
			}
			f.n++
			return core.App(t.Kids[0], mul(k, n), core.Fn(raw, inner)), nil
		}
	}

	// A PRODUCT OF SEVERAL VALUES TAKEN APART, one of them a version of a product table: what a
	// conditional, or a loop, that writes it beside something else hands on.
	if t.Kind == core.KApp && len(t.Kids) == 2 && t.Kids[1].Kind == core.KFn && t.Kids[0].Kind == core.KApp {
		body, raw, _ := openFresh(t.Kids[1], map[string]bool{}, mangle)
		var bound []string
		for i, k := range f.handing(func(n string) int { return f.arity[n] }).of(t.Kids[0], len(raw), nil) {
			if k > 0 {
				f.arity[raw[i]] = k
				bound = append(bound, raw[i])
			}
		}
		if len(bound) > 0 {
			inner, err := f.walk(body)
			for _, n := range bound {
				delete(f.arity, n)
			}
			if err != nil {
				return nil, err
			}
			e, err := f.walk(t.Kids[0])
			if err != nil {
				return nil, err
			}
			return core.App(e, core.Fn(raw, inner)), nil
		}
	}

	// A BINDER THAT RENAMES A PRODUCT TABLE CARRIES THE ARITY WITH IT, and this
	// is not an extra: a `build`'s binder is almost always rebound by the `loop`
	// that fills it, so without propagation the arity is known for exactly one
	// term and lost immediately. ADR 0018's threaded buffer travels through
	// `loop` variables and `let`s, and the arity travels with it.
	if f.isKind(t, "iterate") && len(t.Kids) >= 2 && t.Kids[1].Kind == core.KFn {
		lam := t.Kids[1]
		inits := t.Kids[2:]
		body, raw, _ := openFresh(lam, map[string]bool{}, mangle)
		var bound []string
		for i, z := range inits {
			if i < len(raw) {
				if k := f.arityOf(z); k > 0 {
					f.arity[raw[i]] = k
					bound = append(bound, raw[i])
				}
			}
		}
		inner, err := f.walk(body)
		for _, n := range bound {
			delete(f.arity, n)
		}
		if err != nil {
			return nil, err
		}
		kids := make([]*core.Term, len(t.Kids))
		kids[0], kids[1] = t.Kids[0], core.Fn(raw, inner)
		for i, z := range inits {
			zz, err := f.walk(z)
			if err != nil {
				return nil, err
			}
			kids[2+i] = zz
		}
		out := *t
		out.Kids = kids
		return &out, nil
	}
	if t.Kind == core.KApp && len(t.Kids) == 3 && t.Kids[0].Kind == core.KName &&
		t.Kids[0].Name == "let" && t.Kids[2].Kind == core.KFn &&
		len(t.Kids[2].Params) == 1 {
		v, err := f.walk(t.Kids[1])
		if err != nil {
			return nil, err
		}
		// AN ELEMENT OF A TABLE OF PRODUCTS, BOUND, is its components bound, what a store of it
		// whole reads: a swap's `b[i], b[j] := b[j], b[i]`.
		if es := f.elements(t.Kids[1]); es != nil && !PlantProductStoredBare {
			names := make([]string, len(es))
			refs := make([]*core.Term, len(es)+1)
			refs[0] = core.Name("#k")
			_, raw, _ := openFresh(t.Kids[2], map[string]bool{}, mangle)
			for j := range es {
				names[j] = fmt.Sprintf("%s#e%d", raw[0], j)
				refs[j+1] = core.Name(names[j])
			}
			out, err := f.walk(t.Kids[2].OpenWith([]*core.Term{core.Fn([]string{"#k"}, &core.Term{Kind: core.KApp, Kids: refs})}))
			if err != nil {
				return nil, err
			}
			for j := len(es) - 1; j >= 0; j-- {
				e, err := f.walk(es[j])
				if err != nil {
					return nil, err
				}
				out = core.App(t.Kids[0], e, core.Fn([]string{names[j]}, out))
			}
			f.n++
			return out, nil
		}
		body, raw, _ := openFresh(t.Kids[2], map[string]bool{}, mangle)
		if cols := f.columns(t.Kids[1]); cols != nil && onlyReads(body, raw[0], len(cols)) {
			names := make([]string, len(cols))
			refs := make([]*core.Term, len(cols))
			for j := range cols {
				names[j] = fmt.Sprintf("%s#%d", raw[0], j)
				refs[j] = core.Name(names[j])
			}
			if f.split == nil {
				f.split = map[string][]*core.Term{}
			}
			f.split[raw[0]] = refs
			out, err := f.walk(body)
			delete(f.split, raw[0])
			if err != nil {
				return nil, err
			}
			for j := len(cols) - 1; j >= 0; j-- {
				c, err := f.walk(cols[j])
				if err != nil {
					return nil, err
				}
				out = core.App(t.Kids[0], c, core.Fn([]string{names[j]}, out))
			}
			f.n++
			return out, nil
		}
		k := f.arityOf(t.Kids[1])
		// A LITERAL TABLE OF TUPLES BOUND TO A NAME is its flat table where
		// every use of the name reads through the arity: a tuple pattern on an
		// element, a projection, or its length. Handed whole to anything else (a
		// variadic's table, a host), its elements are the tuples, and flattening
		// it would change the table's length.
		if kl, flat := f.litProduct(t.Kids[1]); k == 0 && kl > 0 && !PlantNoLiteralProduct && onlyReads(body, raw[0], kl) {
			k = kl
			if v, err = f.walk(flat); err != nil {
				return nil, err
			}
			f.n++
		}
		if k > 0 {
			f.arity[raw[0]] = k
		}
		inner, err := f.walk(body)
		if k > 0 {
			delete(f.arity, raw[0])
		}
		if err != nil {
			return nil, err
		}
		return core.App(t.Kids[0], v, core.Fn(raw, inner)), nil
	}
	if t.Kind == core.KFn {
		body, raw, _ := openFresh(t, map[string]bool{}, mangle)
		out, err := f.walk(body)
		if err != nil {
			return nil, err
		}
		return core.Fn(raw, out), nil
	}

	kids := make([]*core.Term, len(t.Kids))
	changed := false
	for i, k := range t.Kids {
		out, err := f.walk(k)
		if err != nil {
			return nil, err
		}
		kids[i] = out
		if out != k {
			changed = true
		}
	}
	if !changed {
		return t, nil
	}
	out := *t
	out.Kids = kids
	return &out, nil
}

// arityOf is the arity a term carries: a name that is a product table, or a
// store chain rooted at one — `(set b i v)` hands back `b`, which is what makes
// a threaded buffer a single value through a whole loop.
func (f *flattener) arityOf(t *core.Term) int {
	if t == nil {
		return 0
	}
	if t.Kind == core.KName {
		return f.arity[t.Name]
	}
	if root := BufferRoot(t); root != "" {
		return f.arity[root]
	}
	// A LOOP THAT THREADS A PRODUCT TABLE yields a version of it (ADR 0018's
	// threaded buffer, through the state translation's loops): a program-order
	// store of a record or a tuple, `b[k] := (…)`, binds the filled buffer by a
	// let before the loop that reads it (records-2026-11-17 §4).
	if f.isKind(t, "iterate") && !PlantNoLoopVersion {
		k := 0
		f.threads(t, func(z *core.Term) bool {
			if a := f.arityOf(z); a > 0 {
				k = a
				return true
			}
			return false
		})
		if k > 0 {
			return k
		}
	}
	// A `build` that fills itself with products IS a product table, and this is
	// how one reaches a `let`: `(let (build …) (fn (sp) …))` is what a helper
	// returning a table becomes once reduction has inlined it, so without this
	// the arity stops at the definition boundary that no longer exists.
	if f.isKind(t, "table-build") && len(t.Kids) == 3 &&
		t.Kids[2].Kind == core.KFn && len(t.Kids[2].Params) == 1 {
		body, raw, _ := openFresh(t.Kids[2], map[string]bool{}, mangle)
		return f.storedArity(body, raw[0])
	}
	return f.handing(func(n string) int { return f.arity[n] }).of(t, 1, nil)[0]
}

func (f *flattener) handing(at func(string) int) handing { return handing{f.tgt, BufferRoot, at} }

// storedArity reads a local buffer's product arity off its stores, which is the
// same syntactic evidence `bufferElem` reads an element width from.
//
// IT MUST FOLLOW THE REBINDING, and that is the whole subtlety: a `build`'s
// binder is almost always handed straight to a `loop`, so the stores are to the
// LOOP's variable and not to the binder. Looking for stores to the binder alone
// finds none, on every program anyone would write. So the walk carries the set
// of names that alias the buffer — the same propagation the rewrite does, done
// once in the other direction.
func (f *flattener) storedArity(body *core.Term, name string) int {
	alias := map[string]bool{name: true}
	rootOf := func(t *core.Term) string {
		if t == nil {
			return ""
		}
		if t.Kind == core.KName {
			return t.Name
		}
		return BufferRoot(t)
	}
	versions := f.handing(func(n string) int {
		if alias[n] {
			return 1
		}
		return 0
	})
	found := 0
	var walk func(*core.Term)
	walk = func(t *core.Term) {
		if t == nil || found < 0 {
			return
		}
		// what a product of several values hands on, taken apart
		if t.Kind == core.KApp && len(t.Kids) == 2 && t.Kids[1].Kind == core.KFn && t.Kids[0].Kind == core.KApp {
			b, raw, _ := openFresh(t.Kids[1], map[string]bool{}, mangle)
			for i, k := range versions.of(t.Kids[0], len(raw), nil) {
				if k > 0 {
					alias[raw[i]] = true
				}
			}
			walk(t.Kids[0])
			walk(b)
			return
		}
		if f.isKind(t, "iterate") && len(t.Kids) >= 2 && t.Kids[1].Kind == core.KFn {
			b, raw, _ := openFresh(t.Kids[1], map[string]bool{}, mangle)
			for i, z := range t.Kids[2:] {
				if i < len(raw) && alias[rootOf(z)] {
					alias[raw[i]] = true
				}
			}
			walk(b)
			for _, z := range t.Kids[2:] {
				walk(z)
			}
			return
		}
		if t.Kind == core.KApp && len(t.Kids) == 3 && t.Kids[0].Kind == core.KName &&
			t.Kids[0].Name == "let" && t.Kids[2].Kind == core.KFn &&
			len(t.Kids[2].Params) == 1 {
			b, raw, _ := openFresh(t.Kids[2], map[string]bool{}, mangle)
			if alias[rootOf(t.Kids[1])] || f.threads(t.Kids[1], func(z *core.Term) bool { return alias[rootOf(z)] }) ||
				versions.of(t.Kids[1], 1, nil)[0] > 0 {
				alias[raw[0]] = true
			}
			walk(t.Kids[1])
			walk(b)
			return
		}
		if f.isKind(t, "table-set") && len(t.Kids) == 4 && alias[rootOf(t.Kids[1])] {
			if vs := f.prodLit(t.Kids[3]); vs != nil {
				if found != 0 && found != len(vs) {
					found = -1
					return
				}
				found = len(vs)
			}
		}
		if t.Kind == core.KFn {
			b, raw, _ := openFresh(t, map[string]bool{}, mangle)
			_ = raw
			walk(b)
			return
		}
		for _, k := range t.Kids {
			walk(k)
		}
	}
	walk(body)
	if found < 0 {
		return 0
	}
	return found
}

// threads reports a loop one of whose initializers satisfies p: the loop's
// value, a version of what it threads, where the initializer is a buffer.
func (f *flattener) threads(t *core.Term, p func(*core.Term) bool) bool {
	if !f.isKind(t, "iterate") || len(t.Kids) < 2 {
		return false
	}
	for _, z := range t.Kids[2:] {
		if p(z) {
			return true
		}
	}
	return false
}

// PlantNoLoopVersion forgets that a loop threading a product table yields a
// version of it: a buffer of tuples written in program order is refused again.
var PlantNoLoopVersion bool

// PlantNoProductElim leaves a tuple pattern on a table's element un-flattened,
// finding 64's shape: TestATuplePatternOnAnElementIsItsProjections must catch
// it.
var PlantNoProductElim bool

// PlantProductStoredBare stores a product only where it is written as one, and its components
// one at a time, as before: `b[i].l := e` is refused, and so is a component that reads what
// another replaces (TestAComponentsWriteIsItsOwn).
var PlantProductStoredBare bool

// PlantRecordTableKept flattens no table of records at a header, and PlantResultUnflattened no table of products a definition answers,
// as before: a claim on either is undecided (TestATableOfProductsOwesItsElements).
var PlantRecordTableKept, PlantResultUnflattened bool
