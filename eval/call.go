package eval

import (
	"fmt"
	"maps"
	"math"
	"math/big"
	"slices"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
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
	// AN OUT PARAMETER IS A RESULT (ADR 0131): a call of the declared arity less its out-results has each filled, `out T`;
	// core.PlantOutsUnfilled leaves them for the caller, here as in core's fillOuts (TestASegmentIsPassed)
	maybe := map[int]string{} // the out results that are Options, by argument, with their elements' types
	if cells && len(cd.Outs) > 0 && len(args) == cd.NArgs-len(cd.Outs) && !core.PlantOutsUnfilled {
		for _, s := range cd.OutSets {
			if x := core.OptionElem(s); x != "" { // a handle the host may leave NULL
				s = x
				maybe[len(args)] = x
			}
			args = append(args, out{ty: s})
		}
	}
	if g, ok := f.(glob); ok { // an integer beside a place is a double where one is wanted, as in a call that lends none
		if p, ok := e.tg.Prims.Get(g.name); ok {
			e.asDoubles(p, args)
		}
	}
	e.apart(name, args)
	given := e.reads_(args)
	var rows map[int]emit.Rows
	if g, ok := f.(glob); ok {
		n := e.byBuffer(g.name, args)
		if p, ok := e.tg.Prims.Get(n); ok {
			rows = p.Rows
			if !PlantOwedBeforeCounted {
				e.counted(name, p, len(args))
			}
			e.owes(n, p, given[:len(as)])
		}
	}
	isLent := map[int]bool{}
	places, laid := make([]place, len(lent)), map[int]tab{}
	for k, i := range lent {
		isLent[i] = true
		p, ok := args[i].(place)
		if !ok {
			e.refuse("argument %d of %s is a buffer it is lent, and takes a `var`; %s is none", i+1, core.ShowName(name), e.kindSaid(args[i]))
		}
		places[k] = p
		e.own(p)
		args[i] = e.read(p)
		if r, ok := rows[i]; ok {
			if t, ok := args[i].(tab); ok && !t.laidAs(r.At) { // C's array of structs: a copy side by side is lent, and read back (ADR 0323)
				laid[k] = e.laidOut(t, r.At)
				args[i] = laid[k]
			}
		}
	}
	type ref struct {
		at int
		p  place
		r  dyn
	}
	var refs []ref
	var outs []dyn
	structs := map[int]string{} // the struct a cell argument is of
	var outRecs []string
	outSets := map[ir.V]string{}
	var outAt []int
	for i := range args {
		if !cells || !cd.At(i) && keptAt(cd, i) == "" || isLent[i] {
			continue
		}
		if c := keptAt(cd, i); c != "" {
			p, ok := args[i].(place)
			if !ok {
				e.refuse("argument %d of %s is a struct the host keeps, and takes a cell; %s is none (ADR 0191)", i+1, core.ShowName(name), e.kindSaid(args[i]))
			}
			args[i] = e.address(p, c)
			continue
		}
		if st, rec := cd.StructAt(i); st != "" {
			at := i
			switch a := args[i].(type) {
			case place:
				r := e.structRef(st, rec, e.read(a), func(j int) string { return cd.LenAt(at, j) }, true)
				refs = append(refs, ref{i, a, r})
				structs[i] = rec
				e.refersTo(r, given[i])
				args[i] = r
			case out:
				var r dyn
				if cd.InlineAt(i) {
					r = e.structRef(st, rec, e.zeroLeaves(cd, i, rec), nil, false)
				} else {
					ty, _, ok := e.tg.CStruct(st)
					if !ok {
						e.refuse("a struct cell of %s, which has no C layout (llvm.md §6b)", st)
					}
					r = e.one(ir.Stmt{Op: ir.OCellFresh, Type: ty})
					e.b.Declare(r.v, "cell "+ty)
				}
				outs, outRecs, outAt = append(outs, r), append(outRecs, rec), append(outAt, i)
				args[i] = r
			default:
				e.refuse("argument %d of %s is a cell the host writes, and takes a cell in scope or `out S`; %s is neither (spec/local.md §5)",
					i+1, core.ShowName(name), kind(a))
			}
			continue
		}
		ty := ""
		for j, q := range cd.Params {
			if q == i && j < len(cd.Sets) {
				ty = cd.Sets[j]
			}
		}
		switch a := args[i].(type) {
		case place:
			said := "a cell" // the cell by its binder, `the claim hi ∈ …`, as the old compiler said it
			if n := e.placeName[a.l]; n != "" && len(a.path) == 0 {
				said = n
			}
			if !PlantCellTableShared { // the reference is to a fresh copy (ADR 0048), and a table's copy is its contents: the host writes the storage it is given
				switch v := e.read(a).(type) {
				case tab, graph, rule:
					e.write(a, e.wholeCopy(v))
				case mapv:
					e.ownBuffer(a)
				}
			}
			v := e.asDouble(e.read(a), ty)
			e.owesFormat(v, ty, core.ClaimDef, said)
			s := ir.Stmt{Op: ir.OCellRef, Args: []ir.V{e.atom(e.in(v, ty, core.ClaimDef, said))}}
			r := e.one(s)
			if ty != "" {
				e.b.Declare(r.v, "cell "+ty)
			}
			refs = append(refs, ref{i, a, r})
			e.refersTo(r, given[i])
			args[i] = r
		case out:
			declared := ty
			ty = strings.TrimPrefix(e.tg.UnfoldType("", "cell "+a.ty), "cell ")
			e.wholeCell(name, ty, declared, a.no)
			r := e.one(ir.Stmt{Op: ir.OCellFresh, Type: ty})
			e.b.Declare(r.v, "cell "+ty)
			outSets[r.v] = ty
			outs, outRecs, outAt = append(outs, r), append(outRecs, ""), append(outAt, i)
			args[i] = r
		case graph: // a variadic list of cells (fmt.Sscan): each a cell of its own, the list a table of their addresses
			var vs []ir.V
			for _, x := range a.vs {
				switch c := x.(type) {
				case place:
					r := e.one(ir.Stmt{Op: ir.OCellRef, Args: []ir.V{e.atom(e.read(c))}})
					refs = append(refs, ref{i, c, r})
					vs = append(vs, r.v)
				case out:
					ty := strings.TrimPrefix(e.tg.UnfoldType("", "cell "+c.ty), "cell ")
					e.wholeCell(name, ty, "", c.no)
					r := e.one(ir.Stmt{Op: ir.OCellFresh, Type: ty})
					e.b.Declare(r.v, "cell "+ty)
					outSets[r.v] = ty
					outs, outRecs, outAt = append(outs, r), append(outRecs, ""), append(outAt, i)
					vs = append(vs, r.v)
				default:
					e.refuse("argument %d of %s is a list of cells the host writes, and one of them is %s (spec/local.md §5)", i+1, core.ShowName(name), e.kindSaid(x))
				}
			}
			l := e.one(ir.Stmt{Op: ir.OArray, Args: vs})
			args[i] = l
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
			e.refuse("%s hands back %d value(s), and gives %s", core.ShowName(name), n, e.kindSaid(v))
		}
		parts = p.vs
	}
	for k, p := range places {
		if o, ok := e.read(p).(tab); ok && len(o.cols) == 1 {
			if c, ok := o.cols[0].(dyn); ok {
				if d, ok := parts[k].(dyn); ok && e.elemOf[c.v] != "" {
					e.elemOf[d.v] = e.elemOf[c.v] // the version a host hands back holds what it was lent (ADR 0191)
				}
			}
		}
		if t, ok := laid[k]; ok && !PlantRowsNotReadBack {
			b := e.read(p).(tab)
			e.write(p, e.fillFrom(b, e.length(b), e.version(t, e.later(t, parts[k])).(tab)))
			continue
		}
		if _, ok := laid[k]; ok {
			continue // the fault's
		}
		e.write(p, e.version(e.read(p), e.later(e.read(p), parts[k])))
	}
	var answer Val // what the call says of whether it did what it was asked (emit/givenwhen.go)
	if results == 1 {
		answer = parts[len(lent)]
	}
	for _, r := range refs {
		if rec := structs[r.at]; rec != "" {
			at := r.at
			e.write(r.p, e.readBack(r.r, rec, structOf(cd, at), e.read(r.p), func(j int) string { return cd.LenAt(at, j) }, e.tg.StructParts(name, at, false), answer))
			continue
		}
		e.write(r.p, e.one(ir.Stmt{Op: ir.OCellGet, Args: []ir.V{r.r.v}}))
	}
	var val []Val
	said := map[int]Val{} // WHAT IS PROMISED OF AN OPTION IS OF WHAT IS IN IT, left through a pointer as answered: said of the Option, which no function takes, it was known nowhere (leftpromise-2027-01-01)
	for k, o := range outs {
		if outRecs[k] != "" {
			at := outAt[k]
			val = append(val, e.readBack(o, outRecs[k], structOf(cd, at), nil, func(j int) string { return cd.LenAt(at, j) }, e.tg.StructParts(name, at, false), answer))
			continue
		}
		// WHAT A HOST WRITES IS OF THE SET THE CELL IS OF, known as its answer is: a time.Time out of json.Unmarshal went to a function of another host's type, and
		// the IR's verifier alone refused it, in its own words
		got := e.one(ir.Stmt{Op: ir.OCellGet, Args: []ir.V{o.v}})
		if ty := outSets[o.v]; ty != "" && !PlantOutsSetUnknown {
			if !strings.HasPrefix(ty, "int") && !PlantOutsTableUntyped {
				e.b.Declare(got.v, ty) // the host's own type, as an answer's is: a byte of a []byte is read as a byte, and go.Ints goes where a box is asked
			}
			if g, from, ok := e.tg.GivenOut(name, outAt[k]); ok { // said to be new, or to hold what the call was given: a step that says so (emit/givenout.go)
				s := ir.Stmt{Op: ir.OCall, Name: g.Name, Args: []ir.V{got.v}}
				for _, i := range from {
					s.Args = append(s.Args, e.atom(args[i]))
				}
				if g.When != nil {
					s.Args = append(s.Args, e.atom(answer))
				}
				got = e.one(s)
			}
			if x := maybe[outAt[k]]; x != "" && !PlantOutHandleNeverNull {
				left := e.known(got.v, ty)
				if !PlantLeftOptionUnsaid {
					said[len(val)] = left
				}
				val = append(val, e.retraction(left, x)) // of its kind, which `'some(k)` has it by: a window's handle went where a menu's is asked
				continue
			}
			val = append(val, e.known(got.v, ty))
			continue
		}
		val = append(val, got)
	}
	promised := slices.Clone(val)
	for k, v := range said {
		promised[k] = v
	}
	e.ensured(f, given, as, promised, parts[len(lent):])
	val = append(val, parts[len(lent):]...)
	if len(val) == 1 {
		return val[0]
	}
	if g, ok := f.(glob); ok {
		return answers(e.tg.Prims.At(g.name), val)
	}
	return tup{vs: val}
}

// answers is what a call gives back, several values: of a host's function a product, and no variant of ours, since utf8.DecodeRuneInString's two passed for an Option(Int).
// One of the program's own may answer a variant, its tag and its slots.
func answers(p emit.Prim, vs []Val) Val {
	if p.Program || PlantHostPairOfNothing {
		return tup{vs: vs}
	}
	return tup{vs: vs, of: plainProduct}
}

// PlantHostPairOfNothing does not say it (TestAPairIsNoOption).
var PlantHostPairOfNothing bool

// A HOST WRITES A PLACE'S OWN STORAGE (ADR 0048: a host writes a cell through a reference to a fresh copy). What a place lent to
// a host holds is written in place, so it must be storage the place owns: a buffer's live version. A cell holds a value, and a
// value's storage is not the place's: a literal table is static data (ADR 0209), the program's one copy, read by every statement
// that names it, which P3 (ADR 0205) cannot see apart, its reads being statements apart. So a lent place that holds a value is
// given its copy first, once: the call's version is then the place's own. crypto's ConstantTimeCopy into `var d :=
// b("......")` wrote the global, and every later "......" read "abcdef" (step 5(d)'s acceptance programs). PlantLentValueShared
// lends the value itself.
func (e *ev) own(p place) {
	whole := place{l: p.l, path: p.path}
	switch w := e.read(whole).(type) {
	case tab:
		if w.live || PlantLentValueShared {
			return
		}
	case graph, rule, dyn:
		if PlantLentValueShared {
			return
		}
	case mapv:
		// a map value lent to be written is copied first, as a table is (ADR 0216): `var after := before` then `bump(after)`
		// had lent before's frozen map itself, which W7 refused
		if w.live || PlantLentValueShared {
			return
		}
	default:
		return
	}
	e.write(whole, e.adopt(e.read(whole)))
}

// ownBuffer is own for a definition's borrow: only a table or a map value is made a buffer, a scalar cell lent `inout` and a
// literal read in place left as they are.
func (e *ev) ownBuffer(p place) {
	switch w := e.read(place{l: p.l}).(type) {
	case tab:
		if !w.live {
			e.own(p)
		}
	case mapv:
		if !w.live {
			e.own(p)
		}
	}
}

// PlantCellTableShared lends a host the storage a cell's table is in, whoever else holds it: json.Unmarshal of `["x"]` into `var box := t` made t "x;b;c" (TestACellsTableIsItsOwn).
var PlantCellTableShared bool

// PlantLentValueShared lends a cell's value itself to a host that writes it (TestALentValueIsCopied).
var PlantLentValueShared bool

// version is a buffer's next version, as the buffer the place holds.
func (e *ev) version(old, v Val) Val {
	switch o := old.(type) {
	case tab:
		for _, c := range o.cols {
			e.writes(c, "a call it is lent to")
		}
		e.versionIs(o.cols, v)
		switch n := v.(type) {
		case tab:
			return tab{shape: o.shape, cols: n.cols, live: true, strided: o.strided, at: o.at}
		case dyn:
			return tab{shape: o.shape, cols: []Val{n}, live: true, strided: o.strided, at: o.at}
		}
	case mapv:
		e.writes(o.v, "a call it is lent to")
		switch n := v.(type) {
		case mapv:
			return mapv{o.shape, n.v, true, o.cap}
		case dyn:
			return mapv{o.shape, n, true, o.cap}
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
				if over && p.of != nil && q.of != nil {
					// TWO PARTS OF ONE BUFFER LENT AT ONCE ARE APART, hi₁ <= lo₂ or hi₂ <= lo₁: the law's one statement (emit's
					// derived host variant stated it too, a field nothing read since step 5, owedsweep-2026-12-10).
					// PlantSegmentsOverlap owes nothing, and b[0:3] and b[2:5] are lent to one RtlMoveMemory (TestTwoSegmentsOfOneBuffer)
					if PlantSegmentsOverlap {
						continue
					}
					f, args, _ := e.formula(func() Val {
						a := e.propOf(e.logicPrim("<=", []Val{p.of.hi, q.of.lo}))
						b := e.propOf(e.logicPrim("<=", []Val{q.of.hi, p.of.lo}))
						return prop{ir.Any(a, b)}
					})
					if f != nil {
						// said as the old compiler said it: the call, the two parts, and the apartness they owe (ADR 0084 item 6)
						b := e.placeName[p.l]
						part := func(q place) string {
							return fmt.Sprintf("%s[%s:%s]", b, e.showVal(q.of.lo), e.showVal(q.of.hi))
						}
						said := fmt.Sprintf("%s is lent two parts of one buffer, %s and %s, and a call owns what it is lent separately, so "+
							"they must be apart: %s <= %s or %s <= %s", core.ShowName(name), part(q), part(p), e.showVal(q.of.hi), e.showVal(p.of.lo),
							e.showVal(p.of.hi), e.showVal(q.of.lo))
						e.requireSaying(f, args, name, e.what(f, args)+", two parts of one buffer lent at once", said+", which does not follow", said+", which is false")
						continue
					}
				}
				// one place within another, lent at once: a call owns what it is lent, so a place has one owner. Copy-in/copy-out
				// and reference differ only where the callee reads one alias after writing the other; P2 keeps every answer
				// independent of which a target uses. PlantPlaceLentTwice lets it through, and both(n, n) compiles
				// (TestAModeIsKept; the evaluator, holding a place as a static value, answers it by reference, 11)
				if over && !PlantPlaceLentTwice {
					e.refuse("one place is lent to one call of %s twice (ADR 0205, P2)", core.ShowName(name))
				}
			}
			ps = append(ps, p)
		}
	}
}

// readApart holds a host's call to P2 of what it reads: no part of a buffer it is lent another part of (ADR 0084 item 6).
func (e *ev) readApart(name string, as []Val) {
	if strings.Contains(name, "#seg") { // a part's variant, over the buffer and its ends: its parts were held at its call
		return
	}
	for _, l := range as {
		p, ok := l.(place)
		if !ok {
			continue
		}
		for _, a := range as {
			var lo, hi Val
			t, whole := a.(tab)
			if s, ok := a.(seg); ok {
				t, _ = s.b.(tab)
				lo, hi = s.lo, s.hi
			} else if !whole {
				continue
			}
			held, ok := e.store[p.l].(tab)
			if !ok || len(p.path) > 0 || !t.live || len(t.cols) == 0 || len(held.cols) == 0 || !same(t.cols[0], held.cols[0], 1<<30) {
				continue
			}
			if PlantSegmentsOverlap && lo != nil && p.of != nil {
				continue
			}
			if lo == nil || p.of == nil {
				e.refuse("one buffer is lent to one call of %s and read by it: a call owns what it is lent (ADR 0084)", core.ShowName(name))
			}
			f, args, _ := e.formula(func() Val {
				return prop{ir.Any(e.propOf(e.logicPrim("<=", []Val{p.of.hi, lo})), e.propOf(e.logicPrim("<=", []Val{hi, p.of.lo})))}
			})
			if f != nil {
				b := e.placeName[p.l]
				said := fmt.Sprintf("%s is lent two parts of one buffer, %s[%s:%s] and %s[%s:%s], and a call owns what it is lent separately, "+
					"so they must be apart: %s <= %s or %s <= %s", core.ShowName(name), b, e.showVal(p.of.lo), e.showVal(p.of.hi), b,
					e.showVal(lo), e.showVal(hi), e.showVal(p.of.hi), e.showVal(lo), e.showVal(hi), e.showVal(p.of.lo))
				e.requireSaying(f, args, name, e.what(f, args)+", two parts of one buffer lent at once", said+", which does not follow", said+", which is false")
			}
		}
	}
}

// applyThreaded applies a callee to what it is lent, a host's by the primitive whose results are the buffers' versions first.
func (e *ev) applyThreaded(f Val, as []Val, n int) Val {
	g, ok := f.(glob)
	if !ok {
		return e.apply(f, as)
	}
	g.name = e.byBuffer(g.name, as)
	p := e.tg.Prims.At(g.name)
	res := e.host(g.name, p, as)
	defer e.handOn()
	if e.cur.closed {
		return absent{}
	}
	if isUnit(p, res) { // and so where it writes a cell it is lent, C's `void crop(Image *)` (raylib's wall 53)
		return unit()
	}
	if len(res) == 1 {
		e.made_(g.name, p, as, dyn{res[0]})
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
	return answers(p, out)
}

// known is a host's value of a set.
func (e *ev) known(v ir.V, ty string) Val {
	ty = e.tg.UnfoldType("", ty)
	e.sorts[v] = e.kindOf(ty)
	e.hostTy[v] = ty
	live := strings.HasPrefix(ty, "buffer ")
	if _, x, ok := core.MapTypes(unbuffer(ty)); ok {
		return mapv{e.ofSet(x), dyn{v}, live, nil}
	}
	if el := core.ArrayElem(ty); el != "" || live {
		if live {
			el = strings.TrimPrefix(ty, "buffer ")
		}
		sh := e.ofSet(el)
		return tab{shape: sh, cols: []Val{dyn{v}}, live: live, strided: len(atoms(sh)) > 1}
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
		return tup{vs: vs}
	}
	if core.IsRecord(ty) {
		ls, ts := core.RecordFields(ty)
		vs := make([]Val, len(ts))
		for i, c := range ts {
			vs[i] = e.ofSet(c)
		}
		return rec{ls, vs}
	}
	if _, ok := core.AddressOf(ty); ok && !PlantAddressSetForgotten {
		return dyn{e.addressLeaf(ty)}
	}
	return dyn{-1}
}

// reflect is a host call's value.
func (e *ev) reflect(p emit.Prim, res []ir.V) Val {
	// A HOST CALL DECLARED () ANSWERS (), the one value of 1 = {()}: as a value of no sort it was no unit, so `fn s() () { flag.Parse() }`
	// was refused, "`go/flag`.Parse() is , but () is required here", and a choice of it and () was two sorts (the book's finding 344,
	// counter.oro's set_textContent). PlantUnitCallAValue.
	if isUnit(p, res) {
		return unit()
	}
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
	return answers(p, out)
}

func isUnit(p emit.Prim, res []ir.V) bool {
	return len(res) == 1 && len(p.Results) == 0 && p.Result == core.UnitType && !PlantUnitCallAValue
}

// PlantUnitCallAValue answers a host call declared () as a value of no sort (TestAHostCallDeclaredUnitIsTheUnit).
var PlantUnitCallAValue bool

// host emits a call of a primitive, and is what it answers: its results, after its lent buffers' versions where it is lent some.
func (e *ev) host(name string, p emit.Prim, as []Val) []ir.V {
	e.hostN++ // what a slot held may be written from here (slots.go)
	if len(e.locks) > 0 && e.tg.IsBottom(name) {
		e.crash()
	}
	whole := as
	as = e.inStructs(name, as)
	c := &applied{name: name, p: p}
	if e.tg.Orders != nil && !p.Pure && p.Kind != emit.ProcessKind {
		e.oneThing()()
	}
	vs := e.hostArgs(c, as)
	if e.cur.closed {
		return nil
	}
	var res []ir.V
	switch {
	case len(c.lent) > 0:
		vs = append(vs, c.before...)
		res = e.b.Call(e.cur.Region, c.name, c.p, vs)
		for k, l := range c.lent { // each buffer's version, in the order it was lent
			e.write(l, e.version(e.read(l), dyn{res[k]}))
		}
		res = res[len(c.lent):]
	case p.Host != "":
		res = e.b.Threaded(e.cur.Region, name, p, vs)
	default:
		res = e.b.Call(e.cur.Region, name, p, vs)
	}
	if n := len(e.cur.Stmts); n > 0 && !p.Pure && !e.cur.closed {
		if s := &e.cur.Stmts[n-1]; s.Op == ir.OCall {
			s.Wrote = e.said_(name, as)
			if s.Line == 0 {
				s.Line = e.line
			}
			e.wrote = s.Wrote
		}
	}
	for _, f := range c.after {
		f()
	}
	if len(p.Parts) > 0 && !e.cur.closed && !PlantPartsNotTaken {
		e.partsTaken(name, p, whole)
	}
	e.handing = c.handing // marked by the caller once the call's answer and `ensure` are read
	if e.tg.IsBottom(name) {
		e.cur.closed = true
	}
	// a host's answer is named in messages by its call, `strings.Repeat("ab", 3)`, as the program wrote it
	if len(res) == 1 && !PlantHostAnswerUnnamed {
		if t := e.tableWritten(p, as); t != nil { // a table lent to it to be written is after it the table it was, by its name (the book's finding 419)
			e.names[res[0]] = t
		} else if _, named := e.names[res[0]]; !named {
			args := make([]*core.Term, len(as))
			for i, a := range as {
				args[i] = core.Name("…")
				switch w := e.read(a).(type) {
				case lit:
					args[i] = w.t
				case dyn:
					args[i] = e.shown(w.v)
				}
			}
			e.names[res[0]] = core.App(core.Name(name), args...)
		}
	}
	return res
}

// tableWritten is the name of the one table a call was lent to write, nil of any other call and of a table with no name.
func (e *ev) tableWritten(p emit.Prim, as []Val) *core.Term {
	k := p.LendArg
	if p.Lends() == 0 && p.Kind == "stmt" { // a statement's answer is its written argument's next version
		k = p.Value
	}
	if p.Lends() > 1 || k >= len(as) || k >= len(p.Args) || core.BufferElem(p.Args[k]) == "" || PlantTableNamedByItsCall {
		return nil
	}
	a := e.read(as[k])
	if w, ok := a.(tab); ok && len(w.cols) == 1 {
		a = w.cols[0]
	}
	if t := e.shownVal(a); t != nil && t.Kind == core.KName && t.Name != "…" {
		return t
	}
	return nil
}

// PlantTableNamedByItsCall names a table a host's function wrote by that call, as before (TestATableTheHostFilledIsSaidOfOnce).
var PlantTableNamedByItsCall bool

// asDoubles makes each integer given to a host's function a double where that is what it takes.
func (e *ev) asDoubles(p emit.Prim, as []Val) {
	if e.logic != nil || e.cur.closed || p.Form == "" && p.CSym == "" || PlantIntegerNoDouble {
		return
	}
	for i := range as {
		if i >= len(p.Args) {
			return
		}
		switch as[i].(type) {
		case place, out: // the cell's, made with its reference
		default:
			ty := p.Args[i]
			if r, ok := p.Rows[i]; ok {
				ty = "array " + e.tg.UnfoldType("", r.Set)
			}
			as[i] = e.asDouble(as[i], ty)
			if c := core.CellElem(ty); c != "" {
				ty = c // a struct given by its address
			}
			if _, r, ok := e.tg.CStruct(ty); ok {
				as[i] = e.tablesIncluded(as[i], r)
			}
		}
	}
}

// PlantNumbersAreHostsInts takes the arithmetic of numbers for the host's integers, so -x of a double given to a host was refused as "the host's Int" (TestAFormatIsAsked).
var PlantNumbersAreHostsInts bool

// PlantIntegerNoDouble gives a host its F64 an integer as it is, as before (TestAnIntegerIsADoubleToAHost).
var PlantIntegerNoDouble bool

// PlantRuleClaimedAsFormula owes a host's rule argument's set of the rule's formula (TestARulesExtensionIsWhatAHostIsOwed).
var PlantRuleClaimedAsFormula bool

// PlantHostAnswerUnnamed names no host's answer (TestAHostsStringIsTheHosts).
var PlantHostAnswerUnnamed bool

// PlantLentOneBuffer lends a call one buffer at most, as before (TestAFunctionGivenToAHostWritesSeveralBuffers).
var PlantLentOneBuffer bool

// applied is a host call being made: lent is the buffer a function given to it writes, and after what is read when it is done.
type applied struct {
	handing []handing // the buffers it is given and may keep
	name    string
	args    []Val // the call's arguments, a callback's tables among them
	p       emit.Prim
	lent    []place       // the buffers a function given to it writes, in the order of their places
	wrote   map[int]bool  // what its functions write between them, where it is given several
	all     []int         // the buffers any of its functions writes, where it is given several: each is lent them all
	shared  map[int]bool  // the cells one of its functions writes and another touches, where it is given several
	refs    map[int][]dyn // and the one reference to each
	before  []ir.V
	after   []func()
}

// counted refuses a call of more or fewer arguments than its declaration has. It is asked before what the declaration states of them: a condition over one left out was "not decided: n is not bound", a name the program never wrote.
func (e *ev) counted(name string, p emit.Prim, n int) {
	if len(p.Args) > 0 && n != len(p.Args) {
		e.refuse("%s takes %d argument(s), given %d", core.ShowName(name), len(p.Args), n)
	}
}

// PlantOwedBeforeCounted owes a call's condition before its arguments are counted, as before (TestALeftOutArgumentIsCounted).
var PlantOwedBeforeCounted bool

// hostArgs reifies a call's arguments, a function the host applies during it a region of it (ADR 0143).
func (e *ev) hostArgs(c *applied, as []Val) []ir.V {
	p := c.p
	cb := ir.CallbackParams(p)
	e.counted(c.name, p, len(as))
	vs := make([]ir.V, len(as))
	c.args = as
	e.shares(c, cb, as)
	for i, a := range as {
		if !cb[i] {
			if pl, ok := a.(place); ok {
				a = e.read(pl)
			}
			// a buffer at a table parameter the call does not give back (no `x' ↦ _`) is handed on (ADR 0191)
			// one its answer holds is lent till that is given up, `ensure k ↦ x`: read as before, and a write of it is W19's to refuse (ADR 0292)
			if _, held := p.Holding[i]; emit.Holds(p, i) && !e.tg.Observes(p, i) && !held {
				for _, v := range storage(a) {
					c.handing = append(c.handing, handing{v, c.name, at(p.Names, i), p.Left(i) != emit.LeftBack})
				}
			}
			if r, ok := p.Rows[i]; ok {
				a = e.asRows(a, r.At)
			}
			vs[i] = e.atom(a)
			continue
		}
		vs[i] = e.callback(c, i, p.Args[i], a)
	}
	e.readsWhatIsWritten(c, as, vs)
	return vs
}

// asRows is a table of records as C's array of structs, each field at its place in the struct (emit/ctable.go).
func (e *ev) asRows(a Val, at []int) Val {
	t := e.table(e.read(a))
	if t.laidAs(at) {
		return a
	}
	return e.interleave(t, at)
}

// PlantRowsNotReadBack leaves what C wrote in the copy (TestATableOfStructsCWritesIsReadBack).
var PlantRowsNotReadBack bool

// laidAs says that t lies as C's array of structs whose fields are at these places: of one field it does, as every table does.
func (t tab) laidAs(at []int) bool {
	return len(t.cols) == 1 && !t.strided || t.strided && (slices.Equal(t.at, at) || t.at == nil && slices.IsSorted(at))
}

// A CALL HOLDS WHAT IT WRITES (separation: {x ↦ _} C {x ↦ _} owns x for the whole of C; Reynolds 1978, a procedure and its argument do not interfere), so a function it is
// given reads nothing of x while it runs. What x holds between two of its calls is said by nobody, and the function was judged by what x held before: `u[t[0] - 3]` in the
// comparator of a sort of t was proven inside u and stopped the program (underwrite-2026-12-23, wrong-answers.md). x's length is fixed, and may be read.
// PlantReadsWhatIsWritten.
func (e *ev) readsWhatIsWritten(c *applied, as []Val, vs []ir.V) {
	if e.cur.closed || e.logic != nil || PlantReadsWhatIsWritten {
		return
	}
	held := map[ir.V]Val{}
	for i, a := range as {
		if ir.CallbackParams(c.p)[i] || i >= len(c.p.Args) || !e.tg.MayWrite(c.p, i) && !strings.HasPrefix(c.p.Args[i], "buffer ") { // a table it may write, or one it is lent, `inout`
			continue
		}
		if pl, ok := a.(place); ok {
			a = e.read(pl)
		}
		if g, ok := a.(seg); ok { // a part's buffer: which of its places the function reads is not asked
			a = e.read(g.b)
		}
		for _, v := range storage(a) {
			held[v] = a
		}
	}
	if len(held) == 0 {
		return
	}
	for i := range e.cur.Stmts {
		s := &e.cur.Stmts[i]
		if s.Op != ir.OFn || len(s.Res) == 0 || !slices.Contains(vs, s.Res[0]) {
			continue
		}
		(&ir.Func{Body: &ir.Region{Stmts: []ir.Stmt{*s}}}).Walk(func(r *ir.Region) {
			for j := range r.Stmts {
				t := &r.Stmts[j]
				if t.Op == ir.OLen || t.Op == ir.OAssume || t.Op == ir.ORequire && t.Claim != nil && t.Claim.Assumed { // what the host says of its own calls
					continue
				}
				for _, v := range t.Args {
					if x, ok := held[v]; ok {
						if t.Line > 0 {
							e.line = t.Line
						}
						e.refuse("the function given to %s reads %s, which the call is writing: what it holds between two calls of the function is said by nobody. Read what is "+
							"needed before the call, `k = …`, or give the call a table of its own", core.ShowName(strings.TrimSuffix(c.name, emit.LendSuffix)), e.nameOf(x))
					}
				}
			}
		})
	}
}

// PlantKeptInsideItsStep gives a host a function to keep that touches what the step around it has, as before: staged without end, and a crash (TestACallThatMayOverlapHoldsWhatIsShared).
var PlantKeptInsideItsStep bool

// PlantReadsWhatIsWritten lets a function a call is given read what the call writes, as before (TestAFunctionReadsNothingItsCallWrites).
var PlantReadsWhatIsWritten bool

// shares is what the functions given to one call have in common: a cell one of them writes and another touches is one place for all of them, so each reads it
// through the one reference. Each was given a reference of its own, or the value from before the call: `strings.FieldsFuncSeq(s, f, yield)`, whose f read what yield had written, cut "a1b2c3d" as if
// nothing had been (sharedcell-2026-12-24, wrong-answers.md). PlantFunctionsShareNothing.
func (e *ev) shares(c *applied, cb map[int]bool, as []Val) {
	kp, _ := e.tg.Prims.Get(strings.TrimSuffix(c.name, emit.LendSuffix))
	n := 0
	for i := range cb {
		if !kp.Kept[i] {
			n++
		}
	}
	if n < 2 || PlantFunctionsShareNothing {
		return
	}
	wrote, by := map[int]bool{}, map[int]int{}
	for i, a := range as {
		if cb[i] && !kp.Kept[i] && !PlantFirstCallOnly {
			e.assigned(a, map[int]bool{}, wrote)
		}
	}
	for n := -1; n != len(wrote); { // until a round finds no more: what one writes another may run after (written)
		n = len(wrote)
		clear(by)
		for i, a := range as {
			if !cb[i] || kp.Kept[i] {
				continue
			}
			d, _, ok := e.tg.CallbackDecl(strings.TrimPrefix(c.p.Args[i], core.CallbackPrefix))
			if !ok {
				continue
			}
			w, touched := e.touches(a, d, wrote)
			for _, id := range w {
				wrote[id] = true
			}
			for _, id := range touched {
				by[id]++
			}
		}
	}
	c.wrote = wrote
	c.shared, c.refs = map[int]bool{}, map[int][]dyn{}
	for id := range wrote {
		if _, ok := e.store[id].(tab); ok {
			c.all = append(c.all, id)
		}
		if by[id] > 1 {
			c.shared[id] = true
		}
	}
}

// touches is the places a function writes, and those it reads or writes, of the ones there are now: it is staged and thrown away.
//
// Of the places in left it knows nothing: a call before this one wrote them.
//
// A MAP IT PUTS SOMETHING IN HAS A SHAPE FROM HERE. One nothing was put in is known to be empty, `len` 0 and each read 'none, and is held so (mapv, its shape nil); a function given to a host puts something in it at one call and reads it at the next,
// so its reads were of an empty map: `if len(m) < 4 { m[x] := 1 }` over six numbers put all of them in, and `len(m)` after was 0. PlantMapEmptyInACallback.
func (e *ev) touches(f Val, d core.CallbackDecl, left map[int]bool) (wrote, touched []int) {
	for {
		found := map[int]Val{}
		wrote, touched = e.touchesOnce(f, d, left, found)
		if len(found) == 0 || PlantMapEmptyInACallback {
			return wrote, touched
		}
		for id, shape := range found {
			m := e.store[id].(mapv)
			m.shape = shape
			e.store[id] = m
		}
	}
}

// PlantMapEmptyInACallback reads a map a function given to a host fills as the empty one it was before the call (TestAMapAFunctionOfAHostsFills).
var PlantMapEmptyInACallback bool

func (e *ev) touchesOnce(f Val, d core.CallbackDecl, left map[int]bool, found map[int]Val) (wrote, touched []int) {
	before, n := e.store, e.nloc
	w := &seen{below: n, at: map[int]bool{}, sets: map[int]string{}, hosts: map[int]string{}}
	e.scratch(func() {
		before = maps.Clone(e.store)
		for id := range left {
			if _, ok := before[id].(tab); ok {
				continue
			}
			var vs []Val
			for _, a := range atoms(before[id]) {
				r := e.one(ir.Stmt{Op: ir.OCellRef, Args: []ir.V{e.atom(a)}})
				vs = append(vs, e.one(ir.Stmt{Op: ir.OCellGet, Args: []ir.V{e.name(r.v)}}))
			}
			before[id] = with(before[id], vs)
		}
		e.store = maps.Clone(before)
		was := e.watch
		e.watch = w
		defer func() { e.watch = was }()
		var args []Val
		for _, ty := range d.Params {
			v := e.b.Fresh()
			e.b.Declare(v, ty)
			args = append(args, e.known(v, ty))
		}
		e.intoPlaces(d, args)
		e.apply(f, args)
		for id := 1; id <= n; id++ {
			if x, ok := e.store[id]; ok && !same(before[id], x, 1<<30) {
				wrote = append(wrote, id)
				w.at[id] = true
				if m, ok := before[id].(mapv); ok && m.shape == nil {
					if n, ok := x.(mapv); ok && n.shape != nil {
						found[id] = n.shape
					}
				}
			}
		}
	})
	for id := range w.at {
		touched = append(touched, id)
	}
	sort.Ints(touched)
	return wrote, touched
}

// PlantFirstCallOnly takes what a function given to a host writes at its first call for all it writes, as before (TestWhatALaterCallWrites).
var PlantFirstCallOnly bool

// PlantFunctionsShareNothing gives each function of a call the cells as they were before it, as before (TestTwoFunctionsOfOneCallShareACell).
var PlantFunctionsShareNothing bool

// callback is a function a host applies during its call, a region whose parameters are the claim's unknowns. What it writes of the
// program's is threaded by the host's order, which the claim must promise: a cell through a reference, a buffer lent to the call.
func (e *ev) callback(c *applied, i int, ty string, f Val) ir.V {
	q := strings.TrimPrefix(ty, core.CallbackPrefix)
	d, cs, ok := e.tg.CallbackDecl(q)
	if !ok {
		e.refuse("%s's callback %s is not declared", core.ShowName(c.name), q)
	}
	unknowns := func() ([]ir.V, []Val) {
		vs := e.b.FreshN(len(d.Params))
		var args []Val
		for j, v := range vs {
			e.b.Declare(v, d.Params[j])
			args = append(args, e.known(v, d.Params[j]))
		}
		return vs, args
	}
	// A FUNCTION THE HOST KEEPS runs after the call, at each event (ADR 0193): what it touches is static state from here, a slot
	// Read off the declaration itself: by the name a program writes, a host operation held as its raw call was not found (Go's flag.Func)
	if kp, ok := e.tg.Prims.Get(strings.TrimSuffix(c.name, emit.LendSuffix)); ok && kp.Kept[i] {
		ids, held := e.statics(f, d)
		again := false
		for _, l := range ids {
			for _, h := range e.locks {
				if h.l == l && !PlantKeptInsideItsStep { // the entry was staged again and again, and came to nothing
					e.refuse("the function %s keeps touches %s, and it is given inside a step that has %s: called before the step ends it would wait for ever, and "+
						"after it %s is not the step's to lend (ADR 0267). Give it to the host where %s is a `var`, outside the definition %s is lent to",
						core.ShowName(c.name), e.placeName[l], e.placeName[l], e.placeName[l], e.placeName[l], e.placeName[l])
				}
			}
			// ITS CALLS MAY OVERLAP, one another and main, where its host promises nothing of their order: a count does not say when
			s, is := e.store[l].(slot)
			if overlap := !cs.Ordered; !is || overlap && !s.shared {
				h := held[l]
				h.shared = overlap
				e.prog.staticAt[l], again = h, true
			}
		}
		if again { // static from where it is made, on every path: the entry point again, knowing it
			panic(restart{})
		}
	}
	// what it writes: its first call runs from what is known here and the next from what that left, so the least set W such that a call which knows nothing of W writes
	// nothing else. Run once from what is known, a branch no first call takes wrote nothing: `if n == 0 { n := 1 } else { m := 5 }` over three calls left m as it was
	// (objects-2026-12-24, wrong-answers.md). PlantFirstCallOnly.
	left := maps.Clone(c.wrote)
	if left == nil {
		left = map[int]bool{}
	}
	if !PlantFirstCallOnly {
		e.assigned(f, map[int]bool{}, left)
	}
	var wrote, touched []int
	for n := -1; n != len(left); {
		n = len(left)
		wrote, touched = e.touches(f, d, left)
		for _, id := range wrote {
			left[id] = true
		}
		if PlantFirstCallOnly {
			break
		}
	}
	for _, id := range c.all {
		if !slices.Contains(wrote, id) {
			wrote = append(wrote, id)
		}
	}
	sort.Ints(wrote)
	before := e.store
	if len(c.shared) > 0 {
		for _, id := range touched {
			if c.shared[id] && !slices.Contains(wrote, id) {
				if !cs.InOrder() {
					e.refuse("the function given to %s reads %s, which another function given to the same call writes, and the host does not promise the order of its calls (ADR 0143)",
						core.ShowName(c.name), e.placeName[id])
				}
				wrote = append(wrote, id)
			}
		}
		sort.Ints(wrote)
	}
	if len(wrote) > 0 && !cs.InOrder() {
		e.refuse("the function given to %s writes a place, and the host does not promise the order of its calls (ADR 0143)", core.ShowName(c.name))
	}
	type held struct {
		id   int
		refs []dyn
	}
	var cells []held
	// THE BUFFERS IT WRITES ARE LENT TOGETHER (ADR 0171, several): B₁ ⊗ … ⊗ Bₙ is one borrow, so the call is lent each and hands each
	// back, in the order of their places. A table of tuples is several columns, each lent as one.
	var lent []int
	for _, id := range wrote {
		if t, ok := e.store[id].(tab); ok {
			if len(t.cols) != 1 {
				e.refuse("the function given to %s writes a table of %d columns: a lent table is of one (not built)", core.ShowName(c.name), len(t.cols))
			}
			if PlantLentOneBuffer && len(lent) > 0 {
				e.refuse("the function given to %s writes two buffers: not built", core.ShowName(c.name))
			}
			lent = append(lent, id)
		}
	}
	if len(c.lent) > 0 && len(lent) > 0 { // lent already, by another of the call's functions
		ty = c.p.Args[i]
	} else if len(lent) > 0 {
		if len(lent) > emit.LendMost {
			e.refuse("the function given to %s writes %d buffers, and a call is lent %d at most", core.ShowName(c.name), len(lent), emit.LendMost)
		}
		v, known := e.tg.Prims.Get(emit.LendName(c.name, len(lent)))
		if !known {
			e.refuse("the function given to %s writes a buffer, and the call cannot be lent one", core.ShowName(c.name))
		}
		for _, id := range lent {
			c.lent = append(c.lent, place{l: id})
			c.before = append(c.before, e.atom(e.store[id].(tab).cols[0]))
		}
		c.p, c.name = v, emit.LendName(c.name, len(lent))
		ty = c.p.Args[i]
	}
	for _, id := range wrote {
		w := e.store[id]
		if _, ok := w.(tab); ok {
			continue
		}
		var h held
		h.id = id
		if rs, made := c.refs[id]; made {
			h.refs = rs
			cells = append(cells, h)
			continue
		}
		for _, a := range atoms(w) {
			h.refs = append(h.refs, e.one(ir.Stmt{Op: ir.OCellRef, Args: []ir.V{e.atom(a)}}))
		}
		if c.shared[id] {
			c.refs[id] = h.refs
		}
		cells = append(cells, h)
	}
	fetch := func(h held) Val {
		var vs []Val
		for _, r := range h.refs {
			vs = append(vs, e.one(ir.Stmt{Op: ir.OCellGet, Args: []ir.V{e.name(r.v)}}))
		}
		return with(e.store[h.id], vs)
	}
	ps, args := unknowns()
	into := e.intoPlaces(d, args)
	of := e.callOf(c, cs)
	body := &region{Region: &ir.Region{Params: ps, T: ir.TYield}, many: true, fn: true}
	st := ir.Stmt{Op: ir.OFn, Type: ty}
	ans := int64(0)
	if h, ok := e.tg.Prims.Get(c.name); ok && e.prog.led != nil && e.runs() {
		ans = ansNo(e.prog.led.hostNo(c.name, h, e.paid()), i)
	}
	var lentParams []ir.V
	for range c.lent {
		lentParams = append(lentParams, e.b.Fresh())
	}
	if len(c.lent) > 0 {
		st.Args = append([]ir.V(nil), c.before...)
		body.Params = append(body.Params, lentParams...)
	}
	e.within(body, func() {
		for _, h := range cells {
			e.store[h.id] = fetch(h)
		}
		for k, l := range c.lent {
			e.write(l, e.version(e.read(l), dyn{lentParams[k]}))
		}
		e.overTables(c, i, args)
		e.hostPromised(q, cs, f, args, of)
		keep := e.framed(q, cs, f)
		v := e.apply(f, args)
		keep()
		// ITS ANSWER IS IN THE CLAIM'S RESULT (ADR 0053, 0190): the host is given s ∘ f ∘ r, and s's payload is the host's own
		// value, of the claim's result set. 'some(3) where WalkDirFunc answers Option(error) reached go build.
		e.notReached(ans)
		if res := d.Result; res != "" && res != core.UnitType && !e.cur.closed && !PlantCallbackAnswerUnread {
			where := "the function given to " + core.ShowName(strings.TrimSuffix(c.name, emit.LendSuffix)) + " answers"
			sets, vs := emit.AnswerSets(res), []Val{v}
			if len(sets) > 1 {
				if b, err := e.tg.ResolveBackend(); err == nil && b != "go" {
					e.refuse("%s %s, several values, and a host's function answers one: several are Go's", where, core.ShowSet(res))
				}
				t, ok := e.read(v).(tup)
				if !ok || len(t.vs) != len(sets) {
					e.refuse("%s: %s is %s, but %s is required here", where, e.showVal(v), e.setOfVal(v), core.ShowSet(res))
				}
				vs = t.vs
			}
			for i, res := range sets {
				v := vs[i]
				was := e.asks(ans, "the function's answer")
				e.into(fmt.Sprintf("#%d", i+1))
				if ans != 0 {
					if st.Answers == nil {
						st.Answers = &ir.Ends{}
					}
					*st.Answers = append(*st.Answers, e.ends(range_))
				}
				e.fits(v, res, where)
				e.ofKind(v, res, where)
				if e.prog.saysOf(res) && !PlantAnswerTableUnowed { // a number's range is decided on the IR (ir.CheckCallbackResults), a table's elements owed here
					switch w := e.read(v).(type) {
					case tab, rule, graph, seg, mapv, mapLit:
						e.tableIn(w, res, strings.TrimSuffix(c.name, emit.LendSuffix), "the function's answer")
					}
				}
				// AN ANSWER IS AN ARGUMENT OF THE HOST, so what it may be is what an argument may be: the language's value where the
				// target says it is among the host's (`axiom String ⊆ go.bytestring`), by W5's relation. Every language value was refused
				// here, and os.Expand's λ could not answer "1" (surveywalls-2026-12-21). PlantAnswerNoArgument.
				if e.opaqueHost(res) && e.setOfVal(v) != "" && e.tagOf(v) == "" && (PlantAnswerNoArgument || !e.languageAgrees(v, res)) {
					e.refuse("%s: %s is %s, but %s is required here", where, e.showVal(v), e.setOfVal(v), core.ShowSet(res))
				}
				e.kindLeft(v, res, where)
				e.on = was
			}
		}
		if e.cur.closed {
			body.T = ir.TUnreachable
			return
		}
		e.handBack(into)
		for _, h := range cells {
			for k, a := range like(before[h.id], e.store[h.id]) {
				e.emit(ir.Stmt{Op: ir.OCellSet, Args: []ir.V{e.name(h.refs[k].v), e.atom(a)}})
			}
		}
		if len(c.lent) > 0 {
			body.Args = nil
			body.Args = e.giveBack(c.lent, lentParams)
			if t, ok := v.(tup); ok && len(t.vs) == 0 && (cs.Result == "" || cs.Result == core.UnitType) {
				return
			}
		}
		if t, ok := e.read(v).(tup); ok && len(t.vs) > 1 && len(emit.AnswerSets(d.Result)) == len(t.vs) {
			for _, x := range t.vs { // several answers, each the host's
				body.Args = append(body.Args, e.atom(x))
			}
			return
		}
		body.Args = append(body.Args, e.atom(v))
	})
	st.Sub = []*ir.Region{body.Region}
	r := e.one(st)
	e.b.Declare(r.v, ty)
	for _, h := range cells {
		c.after = append(c.after, func() { e.store[h.id] = fetch(h) })
	}
	return r.v
}

// A CALLBACK OVER A TABLE IS CALLED ON ITS ELEMENTS (ADR 0172, 0175, `x ∈ elems(a)`): the host's j-th call is on a(j), so each
// claim parameter over a table is one of its elements, ∃ j ∈ 0..len(a) − 1 : x = a(j), a hypothesis at the region's head the
// logic Skolemizes (ADR 0168). The IR's intervals read a table's element facts; a table bounded only by a `where` ∀ is the
// logic's, and x was nothing to it: a histogram over forEach, its h[x] refused (TestACountIsAtMostBMinusOneWhenRead).
// PlantAnswerTableUnowed asks nothing of the elements of a table a host's function answers, as before: Go refused the program (TestAFunctionGivenToAHostAnswersSeveral).
var PlantAnswerTableUnowed bool

// PlantElemsUnassumed assumes nothing.
func (e *ev) overTables(c *applied, i int, params []Val) {
	if PlantElemsUnassumed || e.logic != nil {
		return
	}
	for j, k := range c.p.Over[i] {
		if k < 0 || k >= len(c.args) || j >= len(params) {
			continue
		}
		t := e.read(c.args[k])
		x := params[j]
		p, args, _ := e.formula(func() Val {
			e.logic.n++
			name := fmt.Sprintf("x%d", e.logic.n)
			v := term{&ir.Expr{K: ir.EVar, X: name}}
			dom := e.member(v, tup{vs: []Val{integer(0), e.logicPrim("-", []Val{e.length(t), integer(1)})}})
			body := e.propOf(e.logicCompare("eq", x, e.apply(t, []Val{v})))
			return prop{&ir.Prop{K: ir.PExists, X: name, Subs: []*ir.Prop{dom, body}}}
		})
		if p != nil {
			e.assumeThat(p, args, c.name)
		}
	}
}

// PlantElemsUnassumed assumes nothing of a callback's parameter over a table (TestACountIsAtMostBMinusOneWhenRead's evaluator
// witness, eval/callback_test.go).
var PlantElemsUnassumed bool

// prim is a primitive's value at arguments.
func (e *ev) prim(name string, as []Val) Val {
	if e.cur.closed {
		return absent{}
	}
	if strings.HasPrefix(name, core.MakerPrefix) {
		return e.making(name, as)
	}
	if set, ok := strings.CutPrefix(name, core.ObjectPrefix); ok {
		return e.asObject(as[0], set)
	}
	if e.logic != nil {
		return e.logicPrim(name, as)
	}
	if ts := e.arrowDom[name]; ts != nil {
		q := strings.TrimPrefix(name, "#arrow:")
		e.owesElements(q, q, ts, as)
	}
	if c, is := e.arrowSaid[name]; is {
		e.owesApplied(c, as)
	}
	name = e.byBuffer(name, as)
	p, known := e.tg.Prims.Get(name)
	if known && len(e.tg.Products) > 0 {
		for i := range as {
			if i < len(p.Args) {
				if x, ok := e.asProduct(as[i], p.Args[i]); ok {
					as = slices.Clone(as)
					as[i] = x
				}
			}
		}
	}
	if known && len(e.tg.Objects) > 0 {
		name, p, as = e.overObjects(name, p, as)
	}
	// A SPEC IS THE LOGIC'S (ADR 0200 item 1): a symbol with no body, computed by nothing, standing in a `where`, an `ensure` or
	// an `assert` and nowhere else. In a computation it reached the lowering, which found no template. PlantSpecComputed.
	if known && p.Spec && !PlantSpecComputed {
		e.refuse("%s is the logic's: a function with no body is computed by nothing (ADR 0200)", core.ShowName(name))
	}
	if name == core.QedName { // a proof's end, or a case's (lemma.go)
		if u, ok := as[0].(tup); !ok || len(u.vs) > 0 {
			e.refuse("the block ends in %s, and its header says it answers (): discard it with a statement after it, `()`", e.kindSaid(as[0]))
		}
		e.concludes()
		return tup{}
	}
	if !known && e.prog.logicKind(name) == "spec" && !PlantSpecComputed {
		e.refuse("%s calls itself, so it is a function of the logic: it is never run (a repetition that runs is a loop, ADR 0014), and stands in a `where`, an `ensure`, an `invariant` or an `assert` (ADR 0268)", core.ShowName(name))
	}
	if !known {
		if v, ok := e.processOp(name, as); ok {
			return v
		}
		switch name {
		case core.ZeroName:
			s, ok := as[0].(set)
			if !ok {
				e.refuse("zero takes a set")
			}
			return e.zero(s.ty)
		case core.QuoName:
			e.noHostDouble(as...)
			if v, ok := quotient(as[0], as[1]); ok {
				return e.foldedOf(v, e.said_(name, as))
			}
			return e.one(ir.Stmt{Op: ir.OQuo, Args: e.atoms(as), Src: e.said_(name, as)})
		case "array":
			e.entriesOneSort(as)
			return e.born(graph{as})
		case core.TableName:
			return e.byRule(as[0], as[1])
		case "len":
			return e.length(e.read(as[0]))
		case "inf", "sup":
			return e.end(name, as)
		case core.IncludedName:
			return e.askedOfSets(as)
		case "..":
			return e.rangeSet(as)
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
	if languageOperator[name] {
		e.noHostDouble(as...)
		if name != "=" && name != "==" {
			e.noHostObject(name, as)
		}
	}
	if len(as) == 2 && (name == "=" || name == "==") {
		e.oneSet(as[0], as[1])
		e.oneSort(as[0], as[1])
		if e.onlyTag(as[0], as[1]) {
			return lit{core.Bool(true)}
		}
	}
	// A FOLD IS AN EQUATION BETWEEN PURE TERMS (ADR 0114): an operator folds at constants only where the target's primitive
	// is pure, as `tutorial-sloppy`'s `*` is not. PlantFoldImpure folds it all the same.
	fv, ok := fold(name, as)
	if !ok {
		if fv, ok = foldRat(name, as); !ok {
			fv, ok = e.foldStr(name, as)
		}
		if ok {
			fv = e.foldedOf(fv, e.said_(name, as))
		}
	}
	if v := fv; ok && (p.Pure || PlantFoldImpure) {
		return v
	}
	// after the sets' and sorts' checks and the fold: L4 is an identity on what passes them (join.go)
	if v, ok := e.choiceEq(name, as); ok {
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
		e.entriesOneSort(as)
		return e.born(graph{as})
	case "table":
		return e.byRule(as[0], as[1])
	case "map":
		var rows [][2]Val
		for i := 0; i+1 < len(as); i += 2 {
			rows = append(rows, [2]Val{as[i], as[i+1]})
		}
		e.rowsOneSort(rows)
		e.keysApart(rows)
		return mapLit{rows}
	case "table-alloc":
		return e.alloc(as[0])
	case "table-set":
		return e.storeInto(as[0], as[1], as[2])
	case "map-insert":
		return e.insert(as[0], as[1], as[2])
	case "remove-call": // one written as its own is the write of a `var` (syn.go)
		if len(as) != 2 {
			e.refuse("`remove` is lent a map a `var` holds and is given a key, `remove(m, k)` (docs/spec/maps.md §3.4); it is given %d argument(s)", len(as))
		}
		if e.sortOf(as[0]) == "map" {
			e.refuse("`remove` is lent a map by the name of the `var` that holds it, `remove(m, k)` (docs/spec/maps.md §3.4), and this map is given by none: a record's part is not lent yet, and `remove` is given to nobody as a value")
		}
		e.refuse("`remove` is lent a map a `var` holds, by its name, and is given a key, `remove(m, k)` (docs/spec/maps.md §3.4); what is given here in the map's place is %s", e.kindSaid(e.read(as[0])))
	case "map-remove":
		return e.remove(as[0], as[1])
	case "map-keys":
		m := e.atom(as[0])
		ks := e.one(ir.Stmt{Op: ir.OKeys, Args: []ir.V{m}})
		if k := e.keysOf(m); k != "" && !PlantKeysOfNoSort {
			e.sortIs(ks.v, "array "+k)
		}
		return tab{shape: dyn{-1}, cols: []Val{ks}}
	}
	if p.Index && len(as) == 2 && (core.ArrayElem(p.Args[0]) != "" || core.ArrayElem(e.tg.UnfoldType("", p.Args[0])) != "") {
		return e.one(ir.Stmt{Op: ir.OIndex, Args: e.atoms(as)})
	}
	// A HOST'S OWN LENGTH OF A TEXT is the host's operation, `go.len(s)` the bytes of Go's string: of a table it is the table's length, which the language has too (B59's 2). PlantHostLengthOfATable.
	if e.tg.IsLengthName(name) && len(as) == 1 && (name == "len" || p.Form == "" || PlantHostLengthOfATable || e.sortOf(e.read(as[0])) != "string") {
		return e.length(e.read(as[0]))
	}
	// A RULE AT A HOST'S ARGUMENT IS ITS EXTENSION (ADR 0176), made here, once, before the claims the declaration states of it:
	// a table's set is owed of the table the host is given, whose elements' facts are the IR's (an ⊕'s exact, xorZ), where the
	// rule's formula held ⊕ as a symbol of no law, and `array { msg[j] ⊕ k[j] : … }` at hex.EncodeToString was not proven a byte
	// table (golibcbc-2026-12-09). The call reads the same table. PlantRuleClaimedAsFormula owes the rule's formula, as before.
	if e.logic == nil && !e.cur.closed && p.Form != "" && !PlantRuleClaimedAsFormula {
		for i := range as {
			if i < len(p.Args) && core.ArrayElem(p.Args[i]) != "" {
				if r, ok := e.read(as[i]).(rule); ok {
					as[i] = e.table(r)
				}
			}
		}
	}
	// AN INTEGER IS A DOUBLE WHERE IT IS WITHIN ±2^53, F64 being a set of numbers and no other sort: at a host's F64 it is given as round(F64, n), which is n, its bound the obligation that a rounding of an integer has (numbers.md §5). A constant was
	// converted, and one known when the program runs reached the verifier (golib's workers, browser-draw). PlantIntegerNoDouble.
	e.asDoubles(p, as)
	e.noRun = false
	e.owes(name, p, as)
	noRun := e.noRun
	if l, ok := first(as).(lit); ok && name == "utf8-encode" && l.t.Kind == core.KStr {
		return bytesOf(l.t.Str)
	}
	if o, m, v, ok := e.b.Integer(name, len(as)); ok {
		if noRun || (o == ir.ODiv || o == ir.ORem || o == ir.OMod) && isZero(as[1]) { // owed that no run comes here: any number is what it gives, and `i / 0` is no program of Go's
			return integer(0)
		}
		vs := e.atoms(as)
		d := e.one(ir.Stmt{Op: o, Mode: m, Args: vs, Via: v, Src: e.said_(name, as), Node: e.node})
		e.names[d.v] = e.said_(name, as)
		if p.Result != "" && (e.sortOf(d) != "num" || PlantNumbersAreHostsInts) { // a coercion's declared host type, go.ints's Ints, what a box reads; the difference of two numbers is no integer the host made
			e.hostTy[d.v] = p.Result
		}
		e.made_(name, p, as, d)
		if o.IsCmp() {
			e.sayCompare(d.v, o, as, vs)
		}
		return d
	}
	res := e.host(name, p, as)
	defer e.handOn()
	if e.cur.closed {
		return absent{}
	}
	v := e.reflect(p, res)
	e.made_(name, p, as, v)
	e.ensures(name, p, as, v)
	if d, ok := v.(dyn); ok && len(as) == 2 {
		if o, ok := cmpOf(name); ok {
			e.sayCompare(d.v, o, as, e.lastArgs(d.v))
		}
	}
	return v
}

// PlantHostLengthOfATable has `go.len` of a text be the language's length, which a text has not (TestGosLengthOfAText).
var PlantHostLengthOfATable bool

// PlantMadeOfAPartUnread notes nothing of what was made of a part of a table, so a claim of its text's bytes is lost (TestATextOfAPartIsOfThePart).
var PlantMadeOfAPartUnread bool

// made_ notes what a pure host function of one argument made v of, for a law of the host's to undo in a claim (logic.go).
func (e *ev) made_(name string, p emit.Prim, as []Val, v Val) {
	d, ok := v.(dyn)
	if !ok || !p.Pure {
		return
	}
	if len(as) == 1 {
		e.madeOf[d.v] = made{name, as[0]}
	}
	if f, at, ok := strings.Cut(name, "#seg"); ok && at == "0" && len(as) == 3 && !PlantMadeOfAPartUnread { // of a part alone (emit/segment.go)
		e.madeOf[d.v] = made{f, seg{b: as[0], lo: as[1], hi: as[2]}}
	}
}

// EQUALITY IS THE DIAGONAL OF ONE SORT (ADR 0186): Δ_S relates two values of S, so an equality of two known sorts, an integer
// and a String, is refused by that reason; ℤ and N are one order (numbers.md §1). `k == word` reached the IR's verifier as
// (eq string int) (the evaluator by default). PlantTwoSortsEqual lets it through.
func (e *ev) oneSort(a, b Val) {
	if PlantTwoSortsEqual || e.logic != nil || e.tagOf(a) != "" || e.tagOf(b) != "" {
		return
	}
	name := map[string]string{"int": "an integer", "num": "a number", "string": "a String", "bool": "a Bool", "table": "a table", "map": "a map"}
	x, y := e.sortOf(a), e.sortOf(b)
	// A HANDLE'S ONE OPERATION IS == WITHIN ITS KIND (ADR 0146): a window and a device context are two sets, as an integer and
	// a String are. The kinds were read by no rule here, so `w == d` compiled. A refusal of sort, which no argument changes, so
	// a definition nothing calls owes it too (Kinds, ADR 0204). PlantHandleKindsEqual.
	if x != y && e.tg.HandleKind(x) && e.tg.HandleKind(y) && !PlantHandleKindsEqual {
		panic(refusal{fmt.Sprintf("a handle's one operation is equality with a handle of its own kind, and these are %s and %s (ADR 0146)",
			core.ShowSet(x), core.ShowSet(y)), true, false, 0, false})
	}
	// A HOST'S TEXT AND A STRING ARE TWO SETS, as an argument's check says (hostmade-2026-12-21): the language's String and Go's
	// string both read as texts here, and `s == os.Args()[0]` reached the verifier's W5 (found by the search of reach-2026-12-21).
	// Two of the host's texts compare by the host's ==. PlantHostTextEqualsString.
	// A RELATION OF THE TWO SIDES, NOT OF WHICH CAME FROM A HOST: a String a host call answered (`strings.ToLower(s)`) is a String, and
	// `args[0] == strings.ToLower(s)` reached W5 while `s == args[0]` was refused (the search, 2026-12-21). PlantHostTextBesideHostString.
	if !PlantHostTextEqualsString {
		ma, ha := e.hostGiven(a)
		mb, hb := e.hostGiven(b)
		// a String: of the sort, not given by the host as another set
		isString := func(sort, m string, h bool) bool {
			return sort == "string" && (!h || m == "string" && !PlantHostTextBesideHostString)
		}
		// a host's text: the String embeds in it by the target's edge and not back (axiom String ⊆ bytestring)
		hostText := func(m string, h bool) bool {
			if !h || m == "" || m == "string" {
				return false
			}
			u := e.tg.UnfoldType("", m)
			return e.tg.Subsumes("string", u) && !e.tg.Subsumes(u, "string")
		}
		for _, side := range [][2]int{{0, 1}, {1, 0}} {
			ss, ms, hs := []string{x, y}, []string{ma, mb}, []bool{ha, hb}
			if isString(ss[side[0]], ms[side[0]], hs[side[0]]) && hostText(ms[side[1]], hs[side[1]]) && e.tg.DiagonalOver("string", e.tg.UnfoldType("", ms[side[1]])) == "" {
				panic(refusal{fmt.Sprintf("Δ_S is a relation on one set S, and these are a String and the host's %s%s (ADR 0186, 0030)",
					core.ShowSet(ms[side[1]]), e.asText(ms[side[1]])), true, false, 0, false})
			}
		}
	}
	// A HOST'S VALUE AND ONE OF THE LANGUAGE'S are of one set only where the target says the one is among the other: `args[0] == true` reached the verifier's W5 (the search, 2026-12-24).
	// PlantHostBesideAnySort.
	for _, side := range [][2]Val{{a, b}, {b, a}} {
		ty, given := e.hostGiven(side[0])
		other := name[e.sortOf(side[1])]
		if _, too := e.hostGiven(side[1]); PlantHostBesideAnySort || !given || too || ty == "" || other == "" || name[e.sortOf(side[0])] != "" || e.languagesOwn(ty) || e.languageAgrees(side[1], ty) ||
			e.sortOf(side[1]) == "string" && e.tg.DiagonalOver("string", e.tg.UnfoldType("", ty)) != "" {
			continue
		}
		panic(refusal{fmt.Sprintf("Δ_S is a relation on one set S, and these are the host's %s and %s, which no value is both of (ADR 0186)", core.ShowSet(ty), other), true, false, 0, false})
	}
	// TWO OF THE HOST'S SETS, neither within the other: no value is known to be of both, a page's DocumentReadyState and a ShadowRootMode. It reached the verifier. PlantTwoHostSetsUnsaid.
	if ma, ha := e.hostGiven(a); ha && !PlantTwoHostSetsUnsaid {
		if mb, hb := e.hostGiven(b); hb && ma != mb {
			s, t := e.tg.UnfoldType("", ma), e.tg.UnfoldType("", mb)
			_, _, hs := e.tg.HostDiagonal(s)
			_, _, ht := e.tg.HostDiagonal(t)
			if hs && ht && !e.tg.Subsumes(s, t) && !e.tg.Subsumes(t, s) {
				panic(refusal{fmt.Sprintf("Δ_S is a relation on one set S, and these are the host's %s and %s, which no value is known to be both of (ADR 0186)", core.ShowSet(ma), core.ShowSet(mb)), true, false, 0, false})
			}
		}
	}
	if name[x] == "" || name[y] == "" || x == y || (x == "int" || x == "num") && (y == "int" || y == "num") {
		return
	}
	panic(refusal{fmt.Sprintf("Δ_S is a relation on one sort S, and these are %s and %s, which no value is both of (ADR 0186)", name[x], name[y]), true, false, 0, false})
}

// A TABLE'S ENTRIES ARE OF ONE SORT (data.md: a table is a function [0, n) → S): a literal's entries are its values, so they
// join as a choice's arms do (join.go) and as Δ's sides must (oneSort), ℤ within ℚ. The evaluator let `array { 1.0, "a" }`
// through to the IR's verifier, which refused it in its own words (W5, emitstaged-2026-12-06); it is the language's refusal,
// said where the literal is written (rows-2026-12-06). PlantEntriesTwoSorts lets the entries through again.
func (e *ev) entriesOneSort(as []Val) {
	e.ofOneSort(as, "a table's elements are of one sort, and its entry")
}

// ofOneSort refuses values of two sorts, said by what they are of.
func (e *ev) ofOneSort(as []Val, said string) {
	if PlantEntriesTwoSorts || e.logic != nil || len(as) < 2 {
		return
	}
	name := map[string]string{"int": "an integer", "num": "a number", "string": "a String", "bool": "a Bool"}
	is := func(v Val) string {
		if s := name[e.sortOf(v)]; s != "" && e.tagOf(v) == "" {
			return s
		}
		return e.armSaid(v)
	}
	for k, b := range as[1:] {
		if !e.twoSets(as[0], b) {
			continue
		}
		i, why := strings.LastIndex(said, " and "), "data.md: a table is a function [0, n) → S"
		if strings.HasPrefix(said, "a map") { // it cited the table's (the book's finding 351)
			why = "maps.md: a map is a finite function, its keys of one set and its values of one"
		}
		first, other := "1", fmt.Sprint(k+2)
		if !strings.HasPrefix(said, "a map") { // a map's keys have no index, and a table's entry is said by the one a program reads it at (the book's finding 408)
			first, other = "at index 0", fmt.Sprintf("at index %d", k+1)
		}
		panic(refusal{fmt.Sprintf("%s %s is %s%s %s %s (%s)", said, first, is(as[0]), said[i:], other, is(b), why), true, false, 0, false})
	}
}

// PlantEntriesTwoSorts lets a literal's entries of two sorts through to the IR (TestATablesEntriesAreOfItsElementsKind).
var PlantEntriesTwoSorts bool

// PlantHandleKindsEqual lets an equality of two kinds of handle through (TestAHandleIsAHostTypeAndItsFailureANiche).
var PlantHandleKindsEqual bool

// PlantTwoSortsEqual lets an equality of two sorts through (TestAValueOfAnotherKindIsRefusedAtItsCall).
var PlantTwoSortsEqual bool

// said_ is an application as a message shows it.
func (e *ev) said_(name string, as []Val) *core.Term {
	t := core.App(core.Name(name))
	for _, a := range as {
		switch v := a.(type) {
		case lit:
			if w := e.folded[v.t]; w != nil {
				t.Kids = append(t.Kids, w)
			} else {
				t.Kids = append(t.Kids, v.t)
			}
		case num:
			t.Kids = append(t.Kids, core.Name(v.n.String()))
		case dyn:
			s := e.shown(v.v)
			if n := saidSize; !saidWithin(s, &n) && !PlantSaidOfAnySize {
				s = core.Name("…")
			}
			t.Kids = append(t.Kids, s)
		default:
			t.Kids = append(t.Kids, core.Name("…"))
		}
	}
	return t
}

// saidSize is how many parts of an operand a message writes out. WHAT A VALUE IS CALLED IS MADE OF WHAT ITS OPERANDS ARE CALLED, each used as often as it is named: sixty-four `x + x - x` of one another were 3^64 parts, written for a refusal that never
// came (2026-12-30). What is longer than anybody reads is `…`. PlantSaidOfAnySize.
const saidSize = 400

// PlantSaidOfAnySize writes any operand out (TestAClaimOfDoublingTermsEnds).
var PlantSaidOfAnySize bool

// saidWithin counts t's parts off n, and stops where there are more.
func saidWithin(t *core.Term, n *int) bool {
	if *n--; *n < 0 {
		return false
	}
	for _, k := range t.Kids {
		if !saidWithin(k, n) {
			return false
		}
	}
	return true
}

// shown is a value as a message shows it: by the name that binds it, or by what computes it.
func (e *ev) shown(v ir.V) *core.Term {
	for i := 0; i < 64; i++ { // a π is shown by its value's name
		if t, ok := e.names[v]; ok {
			return t
		}
		src, ok := e.piSrc[v]
		if !ok {
			break
		}
		v = src
	}
	// a length by its table's name, `len(h)`
	if t, ok := e.lenOf[v]; ok && t != v {
		if n := e.shown(t); n.Kind != core.KName || n.Name != "…" {
			return core.App(core.Name("len"), n)
		}
	}
	// what a place holds now is shown by the place's name (a cell's value after a join, `k`)
	for id, w := range e.store {
		if n := e.placeName[id]; n != "" {
			for _, a := range atoms(w) {
				if d, ok := a.(dyn); ok && d.v == v {
					return core.Name(n)
				}
			}
		}
	}
	return core.Name("…")
}

// cmpOf is the comparison a name spells, an overloaded operator's decided by its operands' sort.
func cmpOf(name string) (ir.Op, bool) {
	o, ok := map[string]ir.Op{"eq": ir.OEq, "ne": ir.ONe, "lt": ir.OLt, "le": ir.OLe, "gt": ir.OGt, "ge": ir.OGe}[emit.CmpOp(name)]
	return o, ok
}

// lastArgs are the operands of the statement that made v, the last one written.
func (e *ev) lastArgs(v ir.V) []ir.V {
	if n := len(e.cur.Stmts); n > 0 {
		if s := e.cur.Stmts[n-1]; len(s.Res) == 1 && s.Res[0] == v && len(s.Args) == 2 {
			return s.Args
		}
	}
	return []ir.V{-1, -1}
}

func (e *ev) sayCompare(v ir.V, o ir.Op, as []Val, vs []ir.V) {
	if !plain(as[0]) || !plain(as[1]) {
		return
	}
	rel := ir.Rel(o)
	e.said[v] = says{yes: []guard{{rel, as[0], as[1], vs[0], vs[1]}}, no: []guard{{ir.Negate(rel), as[0], as[1], vs[0], vs[1]}}, is: true}
}

func plain(v Val) bool {
	switch l := v.(type) {
	case dyn, num:
		return true
	case lit:
		return l.t.Kind == core.KInt || l.t.Kind == core.KDec
	}
	return false
}

// setMade is a function of sets at sets, written where a declaration over sets is applied to one: `Array(0..255)`, `go.Chan(Int)`. It is a set, a value of staging, as a name of one and a range are (spec/typevalues.md §1).
func (e *ev) setMade(n string, args []Exp, en *env) (Val, bool) {
	_, defined := e.p.Defs[n]
	_, prim := e.tg.Prims.Get(n)
	_, former := e.tg.Formers[n]
	if defined || prim || !former && !core.SetFormer(n) || core.PlantSetsNamedOnly {
		return nil, false
	}
	if !former && (n == core.DecSetName || n == core.FixedSetName) {
		return e.gridMade(n, args, en), true
	}
	var of []string
	for i, a := range args {
		s, ok := e.eval(a, en).(set)
		if !ok {
			e.refuse("%s is a function of sets, and its argument %d is none", core.ShowName(n), i+1)
		}
		of = append(of, s.ty)
	}
	arity := map[string]int{"Array": 1, "Option": 1, "Map": 2}[n]
	if !former && len(of) != arity {
		e.refuse("%s is of %d set%s, and is given %d", n, arity, map[bool]string{true: "", false: "s"}[arity == 1], len(of))
	}
	if former {
		return set{n + "(" + strings.Join(of, ", ") + ")"}, true
	}
	if n == "Option" { // as core.OptionElem reads it
		return set{"option(" + of[0] + ")"}, true
	}
	return set{core.LangSetWord(n) + " " + strings.Join(of, " ")}, true
}

// gridMade is D(k, lo..hi) or fixed(d, lo..hi) where a set is given: k or d a number known while compiling, as the ends are.
func (e *ev) gridMade(n string, args []Exp, en *env) Val {
	if len(args) != 2 {
		e.refuse("%s is of a number and a range, `%s(2, 0..100)`, and is given %d", n, n, len(args))
	}
	d, ok := intOf(e.eval(args[0], en))
	if !ok {
		e.refuse("%s's first argument is a number known while compiling", n)
	}
	of, why := e.givenSet(e.eval(args[1], en))
	if why != "" {
		e.refuse("%s's second argument is a range, and is %s", n, why)
	}
	lo, hi, ok := core.IntRangeBig(of)
	if !ok {
		e.refuse("%s's second argument is a range, and is %s", n, core.ShowSet(of))
	}
	ty := core.TypeTerm(core.App(core.Name(n), core.IntLiteral(d.String()), core.App(core.Name("int"), core.IntLiteral(lo.String()), core.IntLiteral(hi.String()))))
	if ty == "" {
		e.refuse("%s(%s, %s) is no set: the first is a whole number, places from 0 to 1000 or a denominator from 1, and the second a range", n, d, core.ShowSet(of))
	}
	return set{ty}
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
			e.refuse("%s's static argument is %s, which is no set", core.ShowName(name), e.kindSaid(a))
		}
		sets = append(sets, s.ty)
	}
	q, err := e.tg.Instantiate(name, sets)
	if err != nil {
		panic(refusal{msg: err.Error()})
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
		return e.tableOnce(t)
	case tab:
		// a frozen table is a value, and its copy is itself; a table a host gave is a window into memory the host may write
		// (ADR 0191), a place, and alloc is how a program asks for its value: copied, as the old compiler did (tally's lines)
		if !t.live && !e.hostGave(t) {
			return t
		}
		n := e.length(t)
		return e.tabulate(rule{n: n, f: t})
	case dyn:
		return e.tabulate(rule{n: e.length(t), f: t})
	}
	e.refuse("alloc of %s", e.kindSaid(v))
	return nil
}

// PlantValueStored stores into a table that is a value, as before (TestAStoreIntoAValueIsIntoItsCopy).
var PlantValueStored bool

func (e *ev) storeInto(b, i, x Val) Val {
	// A STORE INTO A TABLE THAT IS A VALUE IS INTO ITS COPY, as an insert into a map's is (ADR 0216): a `var` given another table whole, `a := t`, holds a value, which never changes, and which its other holders
	// read. PlantValueStored.
	if !PlantValueStored && e.logic == nil {
		switch t := b.(type) {
		case tab:
			if !t.live {
				b = e.adopt(t)
			}
		case rule, graph:
			b = e.adopt(b)
		case dyn:
			if e.sortOf(t) == "table" {
				b = e.adopt(t)
			}
		}
	}
	switch t := b.(type) {
	case tab:
		return e.put(tab{shape: t.shape, cols: t.cols, live: true, strided: t.strided}, i, x)
	case dyn:
		return e.put(tab{shape: dyn{-1}, cols: []Val{t}, live: true}, i, x)
	case mapv, mapLit:
		return e.insert(b, i, x)
	case seg:
		return seg{b: e.storeInto(t.b, e.prim("+", []Val{t.lo, i}), x), lo: t.lo, hi: t.hi}
	case absent:
		return t
	case tup: // a component of a table's element, written alone (products.md)
		if n, ok := intOf(i); ok && n.IsInt64() && n.Sign() >= 0 && n.Int64() < int64(len(t.vs)) {
			vs := append([]Val(nil), t.vs...)
			vs[n.Int64()] = x
			return t.with(vs)
		}
	}
	if k := e.sortOf(b); k == "table" {
		e.refuse("`:=` writes a `var`, and what is written here is a table, a value, which never changes (ADR 0018, 0047): make it a buffer where " +
			"it is bound, `var t := …`")
	}
	e.refuse("a store into %s, which is no buffer", e.kindSaid(b))
	return nil
}

// remove is m[k ↦ ⊥], k in the map's domain no more, and the map itself where it was not (ADR 0279): total, so nothing is owed.
func (e *ev) remove(m, k Val) Val {
	switch t := m.(type) {
	case mapv: // a value never changes, so what a cell holds of one is its copy (insert)
		if !t.live {
			m = e.adopt(t)
		}
	case mapLit:
		e.refuse("`remove` takes an entry out of a map a `var` holds, and what is given here is a map, a value, which never changes (ADR 0047): write `var m := map(c)` and insert its rows")
	case absent:
		return m
	case tab, rule, graph, seg:
		e.refuse("`remove` takes an entry out of a map, and what is given here is a table, whose places are its length's and are all there (docs/spec/maps.md §3.4)")
	}
	t, ok := m.(mapv)
	if !ok {
		e.refuse("`remove` takes an entry out of a map, and what is given here is %s", e.kindSaid(m))
	}
	e.keyKind(k)
	e.stands(t.v)
	args := []ir.V{e.atom(t.v), e.atom(k)}
	e.writes(t.v, "a removal")
	return mapv{t.shape, e.one(ir.Stmt{Op: ir.OInsert, Args: args}), true, t.cap}
}

func (e *ev) insert(m, k, x Val) Val {
	t, ok := m.(mapv)
	if !ok {
		e.refuse("an insert into %s, which is no map buffer", e.kindSaid(m))
	}
	// AN INSERT INTO A MAP VALUE IS INTO ITS COPY (ADR 0216): a value never changes, so a cell holding one that is written
	// holds the copy written, and the value, wherever else it is held, stays as it was. `var after := before` lent to a
	// definition that inserts had inserted into before's frozen map, which W7 refused
	if !t.live {
		t = e.adopt(t).(mapv)
	}
	xs := atoms(x)
	e.keyKind(k)
	e.stores(t.shape, x, "a map")
	if t.shape != nil && len(xs) != len(atoms(t.shape)) {
		panic(reshape{shape: e.shapeOf(x), was: t.shape})
	}
	e.stands(t.v)
	if t.cap != nil {
		n := e.length(t)
		p, ps, _ := e.formula(func() Val { return e.logicPrim("<", []Val{n, t.cap}) })
		if p != nil {
			e.require(p, ps, "a map's capacity", e.what(p, ps))
		}
	}
	args := append([]ir.V{e.atom(t.v), e.atom(k)}, e.atoms(xs)...)
	e.writes(t.v, "an insert")
	return mapv{e.shapeOf(x), e.one(ir.Stmt{Op: ir.OInsert, Args: args}), true, t.cap}
}

// rangeSet is lo..hi in a computation (ADR 0213): A RANGE IS A STATIC SET, {k ∈ ℤ : lo ≤ k ≤ hi}, ∅ where lo > hi, the
// evaluator's static set value, which has no atoms, so nothing carries it to run time: a choice of two ranges by a run-time
// condition, a loop's range that changes, a range given to a host, each takes a value's atoms and is refused there in Law S's
// words (spec/typevalues.md §1). An end known only at run time makes a set that depends on the run, refused where it is
// written. It had been the pair of its ends, which the products' machinery carried to run time, ∅ given ends with it.
// PlantRangeAsPair makes it the pair again.
func (e *ev) rangeSet(as []Val) Val {
	if PlantRangeAsPair || len(as) != 2 {
		return tup{vs: as}
	}
	lo, ok1 := intOf(e.read(as[0]))
	hi, ok2 := intOf(e.read(as[1]))
	if !ok1 || !ok2 {
		e.refuse("%s..%s is a range, a set of integers, a static value: its ends are known at compile time, and %s is known only at "+
			"run time, so the set would depend on the run (Law S, spec/typevalues.md §1, ADR 0213)",
			e.showVal(as[0]), e.showVal(as[1]), map[bool]string{true: e.showVal(as[1]), false: e.showVal(as[0])}[ok1])
	}
	return set{"int " + lo.String() + " " + hi.String()}
}

// PlantRangeAsPair reads lo..hi as the pair of its ends, as before ADR 0213 (TestARangeIsAStaticSet).
var PlantRangeAsPair bool

// end is a range's least or greatest element: a static range's literal ends (ADR 0213), ∅ having none (ADR 0090); and in a
// formula, where a range is the pair of its ends and they may be terms, the pair's.
func (e *ev) end(name string, as []Val) Val {
	// A STATIC RANGE'S ENDS ARE ITS LITERALS, and ∅ has none (ADR 0090, 0213)
	if s, ok := e.read(as[0]).(set); ok {
		// the ends as written, `int lo hi`, a reversed pair ∅'s (IntRangeBig reads that as no range)
		f := strings.Fields(s.ty)
		lo, ok1 := new(big.Int).SetString(fieldAt(f, 1), 10)
		hi, ok2 := new(big.Int).SetString(fieldAt(f, 2), 10)
		if len(f) != 3 || f[0] != "int" || !ok1 || !ok2 {
			e.refuse("%s takes a range with both ends, and %s is none", name, core.ShowSet(s.ty))
		}
		if lo.Cmp(hi) > 0 && !PlantEmptyRangeEnd {
			e.refuse("%s(%s) is of a range, which has a %s element only where it is not empty, and %s is empty", name,
				core.ShowSet(s.ty), map[string]string{"inf": "least", "sup": "greatest"}[name], core.ShowSet(s.ty))
		}
		if name == "inf" {
			return num{lo}
		}
		return num{hi}
	}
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
//
// A SUM'S UNSELECTED SLOT IS THE UNIT OF ∧. A variant reaches here as (tag, slot₁, …, slotₖ), and Δ_{ΣAᵢ}(x, y) = [tag x = tag y] ∧ Δ_{Aₜ}(xₜ, yₜ): the slots the tag does not select leave the meet, each contributing ⊤ (sameInjection). A slot one
// side never wrote, `absent`, is one no tag of that side selects. PlantAbsentUnequal contributes ⊥, and 'none == 'none is false (TestEqualityIsTheDiagonal).
// PlantTwoHostSetsUnsaid leaves two of the host's sets with nothing in common to the verifier, as before (TestATextOfOursAndTheHostsAreCompared).
var PlantTwoHostSetsUnsaid bool

// PlantSelfCompared leaves a text beside itself to the IR, as before (TestATextOfOursAndTheHostsAreCompared).
var PlantSelfCompared bool

// PlantHostBesideAnySort leaves a host's value beside the language's of any sort to the verifier, as before (TestNoProgramOfHostCallsReachesTheVerifier).
var PlantHostBesideAnySort bool

func (e *ev) equal(a, b Val) (Val, bool) {
	a, b = e.read(a), e.read(b)
	_, absA := a.(absent)
	_, absB := b.(absent)
	if absA || absB {
		return boolean(!PlantAbsentUnequal), true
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
	if e.partIsEmpty(a, b) {
		return e.prim("<=", []Val{a, b}), true
	}
	if e.partIsEmpty(b, a) {
		return e.prim("<=", []Val{b, a}), true
	}
	switch x := a.(type) {
	case tup:
		if y, ok := b.(tup); ok && len(x.vs) == len(y.vs) {
			if by := e.slotsOf(x, y); by != nil && !PlantUnselectedCompared {
				return e.sameInjection(x, y, by), true
			}
			return all(x.vs, y.vs), true
		}
		e.refuse("`==` between %s and %s: Δ_S is a relation on one sort S (ADR 0186)", e.nameOf(a), e.nameOf(b))
	case rec:
		if y, ok := b.(rec); ok && len(x.vs) == len(y.vs) {
			return all(x.vs, y.vs), true
		}
		e.refuse("`==` between %s and %s: Δ_S is a relation on one sort S (ADR 0186)", e.nameOf(a), e.nameOf(b))
	case clo, glob:
		// a refusal of sort, which no argument changes, so a definition nothing calls owes it too (Kinds, ADR 0204)
		panic(refusal{"two functions are compared, and equality of functions is extensional, f = g iff f(x) = g(x) for every x, " +
			"which no procedure decides (Rice): `==` is the diagonal of every first-order sort, and a function's is not computable (ADR 0186)", true, false, 0, false})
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
	// Δ IS REFLEXIVE: one text beside itself is true whatever it is, and its arm's fact, h = h, was read as no fact of the call that compares them (IR_P did not verify, W6).
	if x, ok := a.(dyn); ok && e.logic == nil && !PlantSelfCompared {
		if y, ok := b.(dyn); ok && x.v == y.v && x.v >= 0 {
			made, given := e.hostGiven(a)
			if ty := e.tg.UnfoldType("", made); given && e.tg.DiagonalOver(ty, ty) != "" || !given && (e.sortOf(a) == "string" || e.sortOf(a) == "bool") {
				return boolean(true), true
			}
		}
	}
	switch y := b.(type) {
	case rule:
		return e.pointwise(y, a), true
	case tup, rec:
		e.refuse("`==` between %s and %s: Δ_S is a relation on one sort S (ADR 0186)", e.nameOf(a), e.nameOf(b))
	}
	if x, ok := a.(tab); ok && len(x.cols) > 1 {
		return e.pointwise(rule{n: e.length(x), f: x}, b), true
	}
	// A TABLE OF TABLES IS EQUAL ROW BY ROW (ADR 0186, the book's finding 319): Δ of a table is its length's and its elements', and an element's is its own sort's; a target's equality is of a
	// table of words, and a table of tables reached the IR's `eq`, which W5 refused. Its type is declared where it is a parameter, so its rows' are known, and so at every depth. PlantRowsEqualAsWords.
	if ty := e.tableTypeOf(a); ty != "" && core.ArrayElem(core.ArrayElem(ty)) != "" && !PlantRowsEqualAsWords {
		return e.rowsEqual(a, b, ty), true
	}
	if same(a, b, 1<<30) {
		if _, ok := a.(dyn); !ok {
			return boolean(true), true
		}
	}
	return nil, false
}

// PlantUnselectedCompared compares every slot under equal tags, as before: two absences are equal only where whoever made each left the same in the slot, and a host's leaves what it likes (TestTwoAbsencesAreEqual).
var PlantUnselectedCompared bool

// slotsOf is, of two values of one variant, the tags that select each slot; nil where they are of none.
func (e *ev) slotsOf(x, y tup) [][]int64 {
	head := x.variantOf(e)
	if e.prog.Sums[head] == nil && head != "option" {
		head = y.variantOf(e)
	}
	s := e.prog.Sums[head]
	if s == nil && head == "option" {
		s = core.OptionSum()
	}
	if s == nil || len(s.Slots())+1 != len(x.vs) {
		return nil
	}
	by := make([][]int64, len(x.vs)-1)
	for i, c := range s.Variants {
		if j := s.SlotOf(c.Name); j >= 0 {
			by[j] = append(by[j], int64(i))
		}
	}
	return by
}

// sameInjection is Δ of a sum: the tags are the same, and so are the payloads in the slot that tag selects. A slot nobody selects holds what whoever made the value left there.
func (e *ev) sameInjection(x, y tup, by [][]int64) Val {
	tag := x.vs[0]
	if _, ok := intOf(e.read(tag)); !ok { // the one known of the two, which decides what is asked
		if _, ok := intOf(e.read(y.vs[0])); ok {
			tag = y.vs[0]
		}
	}
	var payload func(j int) Val
	payload = func(j int) Val {
		if j == len(by) {
			return boolean(true)
		}
		var selected func(i int) Val
		selected = func(i int) Val {
			if i == len(by[j]) {
				return boolean(false)
			}
			return e.branch(e.prim("=", []Val{tag, integer(by[j][i])}), func() Val { return boolean(true) }, func() Val { return selected(i + 1) })
		}
		return e.branch(selected(0), func() Val { return e.prim("=", []Val{x.vs[j+1], y.vs[j+1]}) }, func() Val { return payload(j + 1) })
	}
	return e.branch(e.prim("=", []Val{x.vs[0], y.vs[0]}), func() Val { return payload(0) }, func() Val { return boolean(false) })
}

// PlantRowsEqualAsWords leaves `==` of two tables of tables to the target's equality of a table of words, as before: IR_P does not verify (TestATableOfTablesIsEqualRowByRow).
var PlantRowsEqualAsWords bool

// tableTypeOf is the declared type of a table that is one value, a parameter or what it was given; "" where it is not declared.
func (e *ev) tableTypeOf(v Val) string {
	switch t := e.read(v).(type) {
	case tab:
		if len(t.cols) == 1 {
			if d, ok := t.cols[0].(dyn); ok {
				return unbuffer(e.b.Declared(d.v))
			}
		}
	case dyn:
		return unbuffer(e.b.Declared(t.v))
	}
	return ""
}

// rowsEqual is Δ of two tables whose type is ty, a table of tables: the same length, and each pair of rows equal by their own type's Δ.
func (e *ev) rowsEqual(a, b Val, ty string) Val {
	row := core.ArrayElem(ty)
	return e.pointwiseBy(rule{n: e.length(e.read(a)), f: e.read(a)}, b, func(x, y Val) Val {
		if core.ArrayElem(core.ArrayElem(row)) != "" {
			return e.rowsEqual(x, y, row)
		}
		return e.prim("=", []Val{x, y})
	})
}

func unbuffer(ty string) string { return strings.TrimPrefix(ty, "buffer ") }

// pointwise is Δ of a rule and a table: the same length, and each value equal.
func (e *ev) pointwise(x rule, b Val) Val {
	return e.pointwiseBy(x, b, func(p, q Val) Val { return e.prim("=", []Val{p, q}) })
}

// pointwiseBy is pointwise with each pair of values compared by eq.
func (e *ev) pointwiseBy(x rule, b Val, eq func(p, q Val) Val) Val {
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
				q := e.atom(eq(e.index(x, i), e.index(b, i)))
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

// foldBits is how long a number the compiler multiplies out: past it the operation is the program's, as a shift or a power past its own bound is. A constant squared forty times has more digits than a machine holds,
// and the compiler had set out to write them. PlantFoldUnbounded has no such bound (TestAConstantTooLongIsTheProgramsToMake).
const foldBits = 1 << 18

var PlantFoldUnbounded bool

func foldable(bits int) bool { return bits <= foldBits || PlantFoldUnbounded }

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
		if !foldable(x.BitLen() + y.BitLen()) {
			return nil, false
		}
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
		if q, ok := core.NegativePower(x, y); ok && !core.PlantNegativePowerUnread {
			if q.IsInt() {
				return constant(q.Num()), true
			}
			return numeral(q), true
		}
		if y.Sign() < 0 || y.Cmp(big.NewInt(1<<14)) > 0 || !foldable(x.BitLen()*int(y.Int64())) {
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

func first(as []Val) Val {
	if len(as) == 0 {
		return nil
	}
	return as[0]
}

// bytesOf is a literal's UTF-8 (ADR 0187).
func bytesOf(s string) Val {
	vs := make([]Val, len(s))
	for i := range vs {
		vs[i] = integer(int64(s[i]))
	}
	return graph{vs}
}

// byBuffer is a C function's variant at the buffers given for its C strings (ADR 0168).
func (e *ev) byBuffer(name string, as []Val) string {
	vs := e.tg.CStrVariants[name]
	if len(vs) == 0 || e.logic != nil {
		return name
	}
	var mask uint
	args := e.tg.Prims.At(name).Args
	for i, a := range as {
		if i < len(args) && args[i] == "string" && e.sortOf(e.read(a)) == "table" {
			mask |= 1 << i
		}
	}
	for _, v := range vs {
		if v.Mask == mask {
			return v.Variant
		}
	}
	return name
}

// keptAt is the C struct a declaration keeps at an argument, or "".
func keptAt(d core.CellDecl, i int) string {
	for j, k := range d.Kept {
		if k == i {
			return d.KeptTypes[j]
		}
	}
	return ""
}

// hostGave says a table's one column is a value a host gave (hostTy records it where the host's declaration typed it).
func (e *ev) hostGave(t tab) bool {
	if len(t.cols) != 1 || PlantAllocKeepsWindow {
		return false
	}
	d, ok := t.cols[0].(dyn)
	if !ok {
		return false
	}
	_, ok = e.hostTy[d.v]
	return ok
}

// PlantAllocKeepsWindow reads alloc of a host's table as the table itself, as before: tally-java's lines then is a window read
// after the next call (TestAnAllocCopiesAHostsWindow).
var PlantAllocKeepsWindow bool

// PlantCallbackAnswerUnread takes a callback's answer of any kind (TestACallbacksOptionIsItsHostsPoint).
var PlantCallbackAnswerUnread bool

// opaqueHost is whether a set is a host's type of its own, no integer, Boolean, number, string or address: go's `error`. No value
// a program makes is one; only a host's answer, or its declared constructor, is.
func (e *ev) opaqueHost(ty string) bool {
	ty = e.tg.UnfoldType("", ty)
	if _, host := e.tg.Types[ty]; !host {
		return false
	}
	switch e.tg.ValueType(ty) {
	case "int", "bool", "f64", "string", "ptr":
		return false
	}
	return true
}

// shownVal is a value's term in a message, a literal's own or a value's name, nil where it has none.
func (e *ev) shownVal(v Val) *core.Term {
	switch w := e.read(v).(type) {
	case lit:
		return w.t
	case dyn:
		if t := e.shown(w.v); t.Kind != core.KName || t.Name != "…" {
			return t
		}
	}
	return nil
}

// PlantSpecComputed lets a spec into a computation, as before (TestAWindowProcedureReadsWhatItIsLent).
var PlantSpecComputed bool

// PlantFoldImpure folds a language operator at constants whatever its primitive's purity (TestAFoldIsBetweenPureTerms).
var PlantFoldImpure bool

// PlantEmptyRangeEnd gives ∅ its written ends, as before: sup(3..1) is 1 (TestARangeIsAStaticSet).
var PlantEmptyRangeEnd bool

func fieldAt(f []string, i int) string {
	if i < len(f) {
		return f[i]
	}
	return ""
}

// PlantAbsentUnequal compares a sum's unselected slot as ⊥, not as ∧'s unit (equal).
var PlantAbsentUnequal bool

// PlantPlaceLentTwice lends one place to one call twice (apart).
var PlantPlaceLentTwice bool

// wholeCell refuses `out S` where S is less than the cell can hold: the host is given the cell and never S, so it writes any value of
// the cell's type, 85 where S is 0..5, and what is read there was believed of S (outwhole-2026-12-23). A type is read by its
// integers: one stands for the target's word, or the unsigned one, and a table's element for the narrow type its table is of. A
// parameter whose set the declaration states is the host's word, and S holds that set.
func (e *ev) wholeCell(name, ty, declared string, no int64) {
	if PlantOutsSetBelieved {
		return
	}
	defer func(was asked) { e.on = was }(e.asks(no, ""))
	defer e.ended(range_) // whatever it finds: refused, the compile is
	fs := strings.Fields(ty)
	if declared != "" && ty == declared {
		return
	}
	for i := 0; i+2 < len(fs); i++ {
		if strings.TrimLeft(fs[i], "(") != "int" {
			continue
		}
		end := strings.TrimRight(fs[i+2], ")")
		lo, hi, ok := core.IntRangeBig("int " + fs[i+1] + " " + end)
		if !ok {
			continue
		}
		wlo, whi := big.NewInt(e.tg.Word.Lo), big.NewInt(e.tg.Word.Hi)
		if u := new(big.Int).SetUint64(math.MaxUint64); e.tg.Word.Unsigned && lo.Sign() == 0 && hi.Cmp(u) == 0 {
			continue
		}
		if i > 0 && fs[i-1] == "array" {
			if r, ok := e.tg.ElemRepr("int " + fs[i+1] + " " + end); ok {
				wlo, whi = big.NewInt(r.Lo), big.NewInt(r.Hi)
			}
		}
		if dlo, dhi, ok := core.IntRangeBig(declared); ok {
			wlo, whi = dlo, dhi
		}
		if lo.Cmp(wlo) > 0 || hi.Cmp(whi) < 0 {
			all := "Int"
			if wlo.Int64() != e.tg.Word.Lo || whi.Int64() != e.tg.Word.Hi {
				all = wlo.String() + ".." + whi.String()
			}
			e.refuse("`out` names integers of %s..%s, and %s is given a cell and not the set: it writes there any of %s. Say %s, and ask of the value "+
				"what is needed of it, `if`", lo, hi, core.ShowName(name), all, all)
		}
	}
}

// PlantLeftOptionUnsaid promises it of the Option, as before (TestAPromiseOfWhatIsLeft).
var PlantLeftOptionUnsaid bool

// PlantOutHandleNeverNull reads a handle a host wrote as one, whatever it is: OpenProcessToken of no process then answers 'some(NULL) (TestAHandleAHostWritesMayBeNone).
var PlantOutHandleNeverNull bool

// PlantOutsSetBelieved believes what a host wrote is of the set the program named, as before (TestAnOutCellIsOfAWholeType).
var PlantOutsSetBelieved bool

// PlantOutsTableUntyped reads what is out of a cell at the type its uses give it, as before: Go refused an element of a []byte as an int
// (TestAnOutCellIsOfAWholeType).
var PlantOutsTableUntyped bool

// PlantOutsSetUnknown knows of a value a host wrote in an out cell nothing of its set, as before (TestAnOutCellOfAFormersSet).
var PlantOutsSetUnknown bool

// PlantSegmentsOverlap owes nothing of two parts of one buffer lent at once, or one lent and one read (apart, readApart).
var PlantSegmentsOverlap bool

// PlantAnswerNoArgument refuses every language value a λ answers its host at the host's set, as before
// (TestWhatALambdaGivesItsHost).
var PlantAnswerNoArgument bool

// PlantHostTextBesideHostString takes a String a host call answered for a host's text at ==, as before (TestNoProgramOfHostCallsReachesTheVerifier).
var PlantHostTextBesideHostString bool

// PlantHostTextEqualsString takes a String and a host's text for one sort at ==, as before (TestNoProgramOfHostCallsReachesTheVerifier).
var PlantHostTextEqualsString bool
