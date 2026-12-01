package eval

import (
	"math/big"
	"strings"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/ir"
)

// threaded is a callee that is lent buffers, its value their versions and then its result; celled one that writes cells.
type threaded struct {
	f    Val
	d    core.BorrowDecl
	name string
}
type celled struct {
	f    Val
	d    core.CellDecl
	name string
}

// lendCall is a call that lends buffers, and perhaps cells beside them: each place takes its next version, and the value is the
// cells' made for the call and then the result (spec/eval.md §6).
func (e *ev) lendCall(t threaded, as []Val) Val {
	cd, cells := e.p.Cells[t.name]
	return e.placesCall(t.f, t.name, as, t.d.Params, t.d.Results, cd, cells)
}

func (e *ev) cellCall(t celled, as []Val) Val {
	return e.placesCall(t.f, t.name, as, nil, t.d.Arity, t.d, true)
}

func (e *ev) placesCall(f Val, name string, as []Val, lent []int, results int, cd core.CellDecl, cells bool) Val {
	args := append([]Val(nil), as...)
	if cells && len(cd.Outs) > 0 && len(args) == cd.NArgs-len(cd.Outs) {
		for _, s := range cd.OutSets {
			args = append(args, out{s})
		}
	}
	e.apart(name, args)
	isLent := map[int]bool{}
	places := make([]place, len(lent))
	for k, i := range lent {
		isLent[i] = true
		p, ok := args[i].(place)
		if !ok {
			e.refuse("argument %d of %s is a buffer it is lent, and takes a `var`; %s is none", i+1, core.ShowName(name), kind(args[i]))
		}
		places[k] = p
		args[i] = e.read(p)
	}
	type ref struct {
		at int
		p  place
		r  dyn
	}
	var refs []ref
	var outs []dyn
	for i := range args {
		if !cells || !cd.At(i) || isLent[i] {
			continue
		}
		if cd.CTypes != nil {
			for j, q := range cd.Params {
				if q == i && cd.CTypes[j] != "" {
					e.refuse("a struct a host writes: not built in the evaluator")
				}
			}
		}
		ty := ""
		for j, q := range cd.Params {
			if q == i && j < len(cd.Sets) {
				ty = cd.Sets[j]
			}
		}
		switch a := args[i].(type) {
		case place:
			s := ir.Stmt{Op: ir.OCellRef, Args: []ir.V{e.atom(e.read(a))}}
			r := e.one(s)
			if ty != "" {
				e.b.Declare(r.v, "cell "+ty)
			}
			refs = append(refs, ref{i, a, r})
			args[i] = r
		case out:
			if ty == "" {
				ty = a.ty
			}
			ty = strings.TrimPrefix(e.tg.UnfoldType("", "cell "+a.ty), "cell ")
			r := e.one(ir.Stmt{Op: ir.OCellFresh, Type: ty})
			e.b.Declare(r.v, "cell "+ty)
			outs = append(outs, r)
			args[i] = r
		default:
			e.refuse("argument %d of %s is a cell the host writes, and takes a cell in scope or `out S`; %s is neither (spec/local.md §5)",
				i+1, core.ShowName(name), kind(a))
		}
	}
	v := e.applyThreaded(f, args, len(lent)+results)
	if e.cur.closed {
		return absent{}
	}
	var parts []Val
	switch n := len(lent) + results; {
	case n == 0:
	case n == 1:
		parts = []Val{v}
	default:
		p, ok := v.(tup)
		if !ok || len(p.vs) != n {
			e.refuse("%s hands back %d value(s), and gives %s", core.ShowName(name), n, kind(v))
		}
		parts = p.vs
	}
	for k, p := range places {
		e.write(p, e.version(e.read(p), parts[k]))
	}
	for _, r := range refs {
		e.write(r.p, e.one(ir.Stmt{Op: ir.OCellGet, Args: []ir.V{r.r.v}}))
	}
	var val []Val
	for _, o := range outs {
		val = append(val, e.one(ir.Stmt{Op: ir.OCellGet, Args: []ir.V{o.v}}))
	}
	val = append(val, parts[len(lent):]...)
	if len(val) == 1 {
		return val[0]
	}
	return tup{val}
}

// version is a buffer's next version, as the buffer the place holds.
func (e *ev) version(old, v Val) Val {
	switch o := old.(type) {
	case tab:
		switch n := v.(type) {
		case tab:
			return tab{shape: o.shape, cols: n.cols, live: true}
		case dyn:
			return tab{shape: o.shape, cols: []Val{n}, live: true}
		}
	case mapv:
		switch n := v.(type) {
		case mapv:
			return mapv{o.shape, n.v, true}
		case dyn:
			return mapv{o.shape, n, true}
		}
	}
	return v
}

// apart holds a call's lent places to P2: none is another, nor within another (ADR 0205).
func (e *ev) apart(name string, as []Val) {
	var ps []place
	for _, a := range as {
		if p, ok := a.(place); ok {
			for _, q := range ps {
				if p.l != q.l {
					continue
				}
				n := min(len(p.path), len(q.path))
				over := true
				for i := 0; i < n; i++ {
					over = over && p.path[i] == q.path[i]
				}
				if over {
					e.refuse("one place is lent to one call of %s twice (ADR 0205, P2)", core.ShowName(name))
				}
			}
			ps = append(ps, p)
		}
	}
}

// applyThreaded applies a callee to what it is lent, a host's by the primitive whose results are the buffers' versions first.
func (e *ev) applyThreaded(f Val, as []Val, n int) Val {
	g, ok := f.(glob)
	if !ok {
		return e.apply(f, as)
	}
	p := e.tg.Prims[g.name]
	vs := e.hostArgs(g.name, p, as)
	if e.cur.closed {
		return absent{}
	}
	var res []ir.V
	if p.Host != "" {
		res = e.b.Threaded(e.cur.Region, g.name, p, vs)
	} else {
		res = e.b.Call(e.cur.Region, g.name, p, vs)
	}
	if e.tg.IsBottom(g.name) {
		e.cur.closed = true
		return absent{}
	}
	if len(res) == 1 {
		return dyn{res[0]}
	}
	var out []Val
	for i, r := range res {
		ty := ""
		if i < len(p.Results) {
			ty = p.Results[i]
		}
		out = append(out, e.known(r, ty))
	}
	return tup{out}
}

// known is a host's value of a set.
func (e *ev) known(v ir.V, ty string) Val {
	ty = e.tg.UnfoldType("", ty)
	if strings.HasPrefix(ty, "buffer ") {
		return tab{shape: dyn{-1}, cols: []Val{dyn{v}}, live: true}
	}
	if core.ArrayElem(ty) != "" {
		return tab{shape: dyn{-1}, cols: []Val{dyn{v}}}
	}
	if _, x, ok := core.MapTypes(ty); ok {
		return mapv{e.ofSet(x), dyn{v}, false}
	}
	return dyn{v}
}

// ofSet is the shape of a set's values.
func (e *ev) ofSet(ty string) Val {
	if cs := core.ProdTypes(ty); cs != nil {
		vs := make([]Val, len(cs))
		for i, c := range cs {
			vs[i] = e.ofSet(c)
		}
		return tup{vs}
	}
	if core.IsRecord(ty) {
		ls, ts := core.RecordFields(ty)
		vs := make([]Val, len(ts))
		for i, c := range ts {
			vs[i] = e.ofSet(c)
		}
		return rec{ls, vs}
	}
	return dyn{-1}
}

// reflect is a host call's value.
func (e *ev) reflect(p emit.Prim, res []ir.V) Val {
	if len(res) == 1 {
		return e.known(res[0], p.Result)
	}
	var out []Val
	for i, r := range res {
		ty := ""
		if i < len(p.Results) {
			ty = p.Results[i]
		}
		out = append(out, e.known(r, ty))
	}
	return tup{out}
}

// hostArgs reifies a call's arguments, a function the host applies during it a region of it (ADR 0143).
func (e *ev) hostArgs(name string, p emit.Prim, as []Val) []ir.V {
	cb := ir.CallbackParams(p)
	if len(p.Args) > 0 && len(as) != len(p.Args) {
		e.refuse("%s takes %d argument(s), given %d", core.ShowName(name), len(p.Args), len(as))
	}
	vs := make([]ir.V, len(as))
	for i, a := range as {
		if !cb[i] {
			if pl, ok := a.(place); ok {
				a = e.read(pl)
			}
			vs[i] = e.atom(a)
			continue
		}
		vs[i] = e.callback(name, p.Args[i], a)
	}
	return vs
}

// callback is a function a host applies during its call, a region whose parameters are the claim's unknowns.
func (e *ev) callback(name, ty string, f Val) ir.V {
	q := strings.TrimPrefix(ty, core.CallbackPrefix)
	d, _, ok := e.tg.CallbackDecl(q)
	if !ok {
		e.refuse("%s's callback %s is not declared", core.ShowName(name), q)
	}
	body := &region{Region: &ir.Region{Params: e.b.FreshN(len(d.Params)), T: ir.TYield}}
	var args []Val
	for j, v := range body.Params {
		e.b.Declare(v, d.Params[j])
		args = append(args, e.known(v, d.Params[j]))
	}
	before := e.store
	e.within(body, func() {
		v := e.apply(f, args)
		if e.cur.closed {
			body.T = ir.TUnreachable
			return
		}
		for id, w := range before {
			if x, ok := e.store[id]; ok && !same(w, x, 1<<30) {
				e.refuse("the function given to %s writes a place: not built in the evaluator", core.ShowName(name))
			}
		}
		body.Args = []ir.V{e.atom(v)}
	})
	r := e.one(ir.Stmt{Op: ir.OFn, Type: ty, Sub: []*ir.Region{body.Region}})
	e.b.Declare(r.v, ty)
	return r.v
}

// prim is a primitive's value at arguments.
func (e *ev) prim(name string, as []Val) Val {
	if e.cur.closed {
		return absent{}
	}
	p, known := e.tg.Prims[name]
	if !known {
		switch name {
		case core.QuoName:
			return e.one(ir.Stmt{Op: ir.OQuo, Args: e.atoms(as)})
		case "array":
			return graph{as}
		case "table":
			return rule{as[0], as[1]}
		case "len":
			return e.length(e.read(as[0]))
		case "inf", "sup":
			return e.end(name, as)
		case "..":
			return tup{as}
		case "abandon":
			e.refuse("this target has no way to stop the program")
		}
		if d := e.p.Defs[name]; d != nil {
			return e.apply(e.global(name), as)
		}
		e.refuse("%s is not bound", core.ShowName(name))
	}
	if len(p.Static) > 0 {
		return e.instance(name, p, as)
	}
	if v, ok := fold(name, as); ok {
		return v
	}
	if name == "=" && len(as) == 2 {
		if v, ok := e.equal(as[0], as[1]); ok {
			return v
		}
	}
	switch p.Kind {
	case "len":
		return e.length(e.read(as[0]))
	case "array":
		return graph{as}
	case "table":
		return rule{as[0], as[1]}
	case "map":
		var rows [][2]Val
		for i := 0; i+1 < len(as); i += 2 {
			rows = append(rows, [2]Val{as[i], as[i+1]})
		}
		return mapLit{rows}
	case "table-alloc":
		return e.alloc(as[0])
	case "table-set":
		return e.storeInto(as[0], as[1], as[2])
	case "map-insert":
		return e.insert(as[0], as[1], as[2])
	case "map-keys":
		m := as[0]
		return tab{shape: dyn{-1}, cols: []Val{e.one(ir.Stmt{Op: ir.OKeys, Args: []ir.V{e.atom(m)}})}}
	}
	if p.Index && len(as) == 2 && (core.ArrayElem(p.Args[0]) != "" || core.ArrayElem(e.tg.UnfoldType("", p.Args[0])) != "") {
		return e.one(ir.Stmt{Op: ir.OIndex, Args: e.atoms(as)})
	}
	if e.tg.IsLengthName(name) && len(as) == 1 {
		return e.length(e.read(as[0]))
	}
	if o, m, v, ok := e.b.Integer(name, len(as)); ok {
		d := e.one(ir.Stmt{Op: o, Mode: m, Args: e.atoms(as), Via: v})
		if o.IsCmp() {
			e.sayCompare(d.v, o, as)
		}
		return d
	}
	vs := e.hostArgs(name, p, as)
	if e.cur.closed {
		return absent{}
	}
	var res []ir.V
	if p.Host != "" {
		res = e.b.Threaded(e.cur.Region, name, p, vs)
	} else {
		res = e.b.Call(e.cur.Region, name, p, vs)
	}
	if e.tg.IsBottom(name) {
		e.cur.closed = true
		return absent{}
	}
	if p.UnitValue() {
		return unit()
	}
	v := e.reflect(p, res)
	if d, ok := v.(dyn); ok && len(as) == 2 {
		if o, ok := cmpOf(name); ok {
			e.sayCompare(d.v, o, as)
		}
	}
	return v
}

// cmpOf is the comparison a name spells, an overloaded operator's decided by its operands' sort.
func cmpOf(name string) (ir.Op, bool) {
	o, ok := map[string]ir.Op{"eq": ir.OEq, "ne": ir.ONe, "lt": ir.OLt, "le": ir.OLe, "gt": ir.OGt, "ge": ir.OGe}[emit.CmpOp(name)]
	return o, ok
}

func (e *ev) sayCompare(v ir.V, o ir.Op, as []Val) {
	if !plain(as[0]) || !plain(as[1]) {
		return
	}
	rel := ir.Rel(o)
	e.said[v] = says{yes: []guard{{rel, as[0], as[1]}}, no: []guard{{ir.Negate(rel), as[0], as[1]}}}
}

func plain(v Val) bool {
	switch l := v.(type) {
	case dyn, num:
		return true
	case lit:
		return l.t.Kind == core.KInt
	}
	return false
}

// instance is a declaration over sets at the sets it is applied to (spec/typevalues.md §5).
func (e *ev) instance(name string, p emit.Prim, as []Val) Val {
	n := len(p.Static)
	if len(as) < n {
		e.refuse("%s takes %d static argument(s), a set for each", core.ShowName(name), n)
	}
	var sets []string
	for _, a := range as[:n] {
		s, ok := a.(set)
		if !ok {
			e.refuse("%s's static argument is %s, which is no set", core.ShowName(name), kind(a))
		}
		sets = append(sets, s.ty)
	}
	q, err := e.tg.Instantiate(name, sets)
	if err != nil {
		panic(refusal{err.Error()})
	}
	if len(as) == n {
		return glob{q}
	}
	return e.prim(q, as[n:])
}

// alloc is a table the program holds, its contents now.
func (e *ev) alloc(v Val) Val {
	switch t := v.(type) {
	case rule, graph, seg:
		return e.table(t)
	case tab:
		if !t.live {
			return t
		}
		n := e.length(t)
		return e.tabulate(rule{n, t})
	case dyn:
		return e.tabulate(rule{e.length(t), t})
	}
	e.refuse("alloc of %s", kind(v))
	return nil
}

func (e *ev) storeInto(b, i, x Val) Val {
	switch t := b.(type) {
	case tab:
		return e.put(tab{shape: t.shape, cols: t.cols, live: true}, i, x)
	case dyn:
		return e.put(tab{shape: dyn{-1}, cols: []Val{t}, live: true}, i, x)
	case mapv, mapLit:
		return e.insert(b, i, x)
	case absent:
		return t
	}
	e.refuse("a store into %s, which is no buffer", kind(b))
	return nil
}

func (e *ev) insert(m, k, x Val) Val {
	t, ok := m.(mapv)
	if !ok {
		e.refuse("an insert into %s, which is no map buffer", kind(m))
	}
	xs := atoms(x)
	if len(xs) != len(atoms(t.shape)) {
		panic(reshape{shape: shapeOf(x)})
	}
	args := append([]ir.V{e.atom(t.v), e.atom(k)}, e.atoms(xs)...)
	return mapv{shapeOf(x), e.one(ir.Stmt{Op: ir.OInsert, Args: args}), true}
}

// end is a range's least or greatest element.
func (e *ev) end(name string, as []Val) Val {
	if r, ok := as[0].(tup); ok && len(r.vs) == 2 {
		if name == "inf" {
			return r.vs[0]
		}
		return r.vs[1]
	}
	e.refuse("%s takes a range with literal ends", name)
	return nil
}

// equal is Δ at a sort the values show (ADR 0186): a product's and a record's componentwise, a static table's pointwise.
func (e *ev) equal(a, b Val) (Val, bool) {
	a, b = e.read(a), e.read(b)
	if _, ok := a.(absent); ok {
		return boolean(true), true
	}
	if _, ok := b.(absent); ok {
		return boolean(true), true
	}
	all := func(xs, ys []Val) Val {
		var at func(i int) Val
		at = func(i int) Val {
			if i == len(xs) {
				return boolean(true)
			}
			if i == len(xs)-1 {
				return e.prim("=", []Val{xs[i], ys[i]})
			}
			return e.branch(e.prim("=", []Val{xs[i], ys[i]}), func() Val { return at(i + 1) }, func() Val { return boolean(false) })
		}
		return at(0)
	}
	switch x := a.(type) {
	case tup:
		if y, ok := b.(tup); ok && len(x.vs) == len(y.vs) {
			return all(x.vs, y.vs), true
		}
		e.refuse("= of %s and %s", kind(a), kind(b))
	case rec:
		if y, ok := b.(rec); ok && len(x.vs) == len(y.vs) {
			return all(x.vs, y.vs), true
		}
		e.refuse("= of %s and %s", kind(a), kind(b))
	case clo, glob:
		e.refuse("two functions are compared, which nothing decides (ADR 0186)")
	case graph:
		if y, ok := b.(graph); ok {
			if len(x.vs) != len(y.vs) {
				return boolean(false), true
			}
			if len(x.vs) == 0 {
				return boolean(true), true
			}
			return all(x.vs, y.vs), true
		}
	case rule:
		return e.pointwise(x, b), true
	case lit:
		if y, ok := b.(lit); ok && x.t.Kind == core.KBool && y.t.Kind == core.KBool {
			return boolean(x.t.IsTrue() == y.t.IsTrue()), true
		}
		if y, ok := b.(lit); ok && x.t.Kind == core.KStr && y.t.Kind == core.KStr {
			return boolean(x.t.Str == y.t.Str), true
		}
	}
	switch y := b.(type) {
	case rule:
		return e.pointwise(y, a), true
	case tup, rec:
		e.refuse("= of %s and %s", kind(a), kind(b))
	}
	if x, ok := a.(tab); ok && len(x.cols) > 1 {
		return e.pointwise(rule{e.length(x), x}, b), true
	}
	if same(a, b, 1<<30) {
		if _, ok := a.(dyn); !ok {
			return boolean(true), true
		}
	}
	return nil, false
}

// pointwise is Δ of a rule and a table: the same length, and each value equal.
func (e *ev) pointwise(x rule, b Val) Val {
	n := x.n
	return e.branch(e.prim("=", []Val{n, e.length(b)}), func() Val {
		body := &region{Region: &ir.Region{Params: e.b.FreshN(1)}}
		i := dyn{body.Params[0]}
		e.within(body, func() {
			c := e.prim(">=", []Val{i, n})
			th := &region{Region: &ir.Region{T: ir.TBreak}}
			el := &region{Region: &ir.Region{}}
			cv := e.atom(c)
			body.T, body.Cond, body.Then, body.Else = ir.TBranch, cv, th.Region, el.Region
			e.within(th, func() { e.assume(cv, true); th.Args = []ir.V{e.atom(boolean(true))} })
			e.within(el, func() {
				e.assume(cv, false)
				q := e.atom(e.prim("=", []Val{e.index(x, i), e.index(b, i)}))
				go_, stop := &region{Region: &ir.Region{T: ir.TContinue}}, &region{Region: &ir.Region{T: ir.TBreak}}
				el.T, el.Cond, el.Then, el.Else = ir.TBranch, q, go_.Region, stop.Region
				e.within(go_, func() { go_.Args = []ir.V{e.atom(e.prim("+", []Val{i, integer(1)}))} })
				e.within(stop, func() { stop.Args = []ir.V{e.atom(boolean(false))} })
			})
		})
		r := e.b.Fresh()
		e.emit(ir.Stmt{Op: ir.OLoop, Args: []ir.V{e.atom(integer(0))}, Res: []ir.V{r}, Sub: []*ir.Region{body.Region}})
		return dyn{r}
	}, func() Val { return boolean(false) })
}

// fold is an operation of the language at constants, exactly (ADR 0156).
func fold(name string, as []Val) (Val, bool) {
	if len(as) != 2 {
		return nil, false
	}
	x, ok1 := intOf(as[0])
	y, ok2 := intOf(as[1])
	if !ok1 || !ok2 {
		return nil, false
	}
	if name == "=" {
		return boolean(x.Cmp(y) == 0), true
	}
	z := new(big.Int)
	switch name {
	case "+":
		z.Add(x, y)
	case "-":
		z.Sub(x, y)
	case "*":
		z.Mul(x, y)
	case "/", "%", "mod":
		if y.Sign() == 0 {
			return nil, false
		}
		switch name {
		case "/":
			z.Quo(x, y)
		case "%":
			z.Rem(x, y)
		default:
			z.Mod(x, new(big.Int).Abs(y))
		}
	case "&":
		z.And(x, y)
	case "|":
		z.Or(x, y)
	case "⊕":
		z.Xor(x, y)
	case "<<", ">>":
		if y.Sign() < 0 || y.Cmp(big.NewInt(1<<16)) > 0 {
			return nil, false
		}
		if name == "<<" {
			z.Lsh(x, uint(y.Int64()))
		} else {
			z.Rsh(x, uint(y.Int64()))
		}
	case "^":
		if y.Sign() < 0 || y.Cmp(big.NewInt(1<<14)) > 0 {
			return nil, false
		}
		z.Exp(x, y, nil)
	case "<":
		return boolean(x.Cmp(y) < 0), true
	case "<=":
		return boolean(x.Cmp(y) <= 0), true
	case ">":
		return boolean(x.Cmp(y) > 0), true
	case ">=":
		return boolean(x.Cmp(y) >= 0), true
	default:
		return nil, false
	}
	return constant(z), true
}

// constant is an integer's, of any size.
func constant(z *big.Int) Val {
	if z.IsInt64() {
		return integer(z.Int64())
	}
	return num{z}
}
