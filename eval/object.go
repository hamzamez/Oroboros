package eval

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
)

// overObjects is a host's function at its arguments, each record of functions where it takes an interface a program may be given as those functions (ADR 0284, emit/object.go): the call of F
// at a record is F_x's at the record's functions, each through the definition that owes the method's header.
func (e *ev) overObjects(name string, p emit.Prim, as []Val) (string, emit.Prim, []Val) {
	for i := range as {
		ms, comp, ok := e.tg.Methods(p, i)
		if !ok {
			continue
		}
		r, ok := e.read(as[i]).(rec)
		if !ok {
			continue
		}
		of := p.Args[i]
		e.isObject(r, of, core.ShowName(name)+" is given")
		fs := make([]Val, len(ms))
		for k, m := range ms {
			f := r.vs[slices.Index(r.labels, m)]
			if g, ok := f.(clo); ok {
				g.into = e.tg.LentTo(of, m)
				f = g
			}
			fs[k] = e.apply(glob{emit.ObjectHeld(comp, m)}, []Val{f})
			if g, ok := fs[k].(clo); ok {
				g.methods = map[string]Val{}
				for j, l := range r.labels {
					g.methods[l] = r.vs[j]
				}
				fs[k] = g
			}
		}
		q, err := e.tg.OverObject(name, p, i)
		if err != nil {
			e.refuse("%v", err)
		}
		as = append(slices.Clone(as), fs[1:]...)
		as[i] = fs[0]
		name, p = q, e.tg.Prims.At(q)
	}
	return name, p, as
}

// isObject asks that a record be an object of the interface: a function for each of its methods, and no more.
func (e *ev) isObject(r rec, of, where string) {
	ms := e.tg.Objects[of]
	for _, l := range r.labels {
		if !slices.Contains(ms, l) {
			e.refuse("%s a record with %s, and %s has no such method: a program's own is a record of its methods, %s", where, l, core.ShowSet(of), strings.Join(ms, ", "))
		}
	}
	for _, m := range ms {
		k := slices.Index(r.labels, m)
		if k < 0 {
			e.refuse("%s a record with no %s, and %s has one: a program's own is a record of all its methods, %s", where, m, core.ShowSet(of), strings.Join(ms, ", "))
		}
		if ty := e.setOfVal(r.vs[k]); ty != "" && ty != "a function" {
			e.refuse("%s a record whose %s is %s, and %s of %s is a function: `%s : fn(…) { … }`", where, m, ty, m, core.ShowSet(of), m)
		}
		if p, ok := e.tg.Prims.Get(e.tg.CompanionOf(of) + "." + m); ok && p.Pure && !PlantMethodPurityUnowed {
			if why := e.impurity(e.read(r.vs[k])); why != "" {
				e.refuse("%s a record whose %s %s, and %s of %s is `pure`: it only answers, however often it is asked (ADR 0284)", where, m, why, m, core.ShowSet(of))
			}
		}
	}
}

// PlantMethodPurityUnowed takes a method declared pure whatever it does (TestAnObjectsLengthIsKept).
var PlantMethodPurityUnowed bool

// framed owes, after a method's body, that what the object's other methods answered before it they answer still, where the method's header says so.
func (e *ev) framed(q string, cs emit.CallbackSig, f Val) func() {
	g, ok := f.(clo)
	if !ok || g.methods == nil || len(cs.Keeps) == 0 || emit.PlantFrameUnowed {
		return func() {}
	}
	was := make([]Val, len(cs.Keeps))
	for i, m := range cs.Keeps {
		was[i] = e.read(e.apply(g.methods[m], nil))
	}
	return func() {
		for i, m := range cs.Keeps {
			is := e.read(e.apply(g.methods[m], nil))
			e.holds(e.over(q+"#keeps:"+m, core.App(core.Name("="), core.Name("after"), core.Name("before")), []string{"after", "before"}), []Val{is, was[i]}, q, false)
		}
	}
}

// hostPromised assumes what a host promises of what it gives a function, the claim's `where`, in the function's body: of a method's, what is said of the object is said by its other methods.
// Of a function given beside other arguments, `Shuffle(n, swap)`, it may speak of those: `where i < n`.
func (e *ev) hostPromised(q string, cs emit.CallbackSig, f Val, args []Val, of map[string]Val) {
	if cs.Where == nil || len(args) < len(cs.Params) {
		return
	}
	w, ns := cs.Given(cs.Params), slices.Clone(cs.Params)
	if w == nil {
		return
	}
	vs := e.reads_(args[:len(cs.Params)])
	for _, n := range slices.Sorted(maps.Keys(of)) {
		ns, vs = append(ns, n), append(vs, of[n])
	}
	if g, ok := f.(clo); ok {
		for _, m := range slices.Sorted(maps.Keys(g.methods)) {
			ns, vs = append(ns, emit.AnswerOf+m), append(vs, g.methods[m])
		}
	}
	e.holds(e.over(q+"#given", w, ns), vs, q, true)
	for i, c := range whole(w) {
		if !core.HasFormula(c) {
			e.assumed(e.over(fmt.Sprintf("%s#given%d", q, i), c, ns), vs)
		}
	}
}

// callOf gives the arguments of a call that a claim of one of its functions names, each as it is at the call: what a function writes later is not what the host was given.
func (e *ev) callOf(c *applied, cs emit.CallbackSig) map[string]Val {
	of := map[string]Val{}
	if cs.Where == nil || PlantCallUnnamed {
		return of
	}
	for k, n := range c.p.Names {
		if k < len(c.args) && !slices.Contains(cs.Params, n) && core.Occurs(cs.Where, n) {
			of[n] = e.read(c.args[k])
		}
	}
	return of
}

// PlantCallUnnamed tells a function given to a host nothing of the call's other arguments (TestAFunctionIsToldOfItsCall).
var PlantCallUnnamed bool

// intoPlaces makes of each table a function is lent to write (`p ∈ Array(0..255) inout` in the header of the method it is) a place, which its calls lend on, and gives the places.
func (e *ev) intoPlaces(d core.CallbackDecl, args []Val) []lentTo {
	var into []lentTo
	for j, ty := range d.Params {
		if !strings.HasPrefix(ty, "buffer ") || j >= len(args) {
			continue
		}
		e.nloc++
		e.store[e.nloc] = args[j]
		args[j] = place{l: e.nloc}
		into = append(into, lentTo{place{l: e.nloc}, ty, e.atom(e.store[e.nloc])})
	}
	return into
}

// lentTo is a table a host lends a function, and its set.
type lentTo struct {
	p  place
	ty string
	v  ir.V // as it is lent
}

// handBack gives each back to the host as the function left it.
func (e *ev) handBack(into []lentTo) {
	var ps []place
	var lent []ir.V
	for _, l := range into {
		ps, lent = append(ps, l.p), append(lent, l.v)
	}
	for k, v := range e.giveBack(ps, lent) {
		name := e.tg.HandBack(into[k].ty)
		e.b.Call(e.cur.Region, name, e.tg.Prims.At(name), []ir.V{v})
	}
}

// giveBack is what a function leaves in ps, the tables it was lent as lent: of each a version of its own storage, which the host or the call reads when the function has ended. Another table,
// `t := array { 1, 2 }` or `t := u`, is written into it: it was the value of a variable of the function's own, and lost with it. All are taken before one is written, since `x = t; t := u; u := x` leaves each in
// the other's.
func (e *ev) giveBack(ps []place, lent []ir.V) []ir.V {
	of := ir.LineageOf(e.cur.Region, func(x ir.V) (ir.V, bool) { was, ok := e.versionOf[x]; return was, ok })
	out, left := make([]ir.V, len(ps)), map[int]tab{}
	for k, p := range ps {
		x := e.read(p)
		if PlantLentWholeLost {
			out[k] = e.atom(x)
			continue
		}
		if t, ok := x.(tab); ok && len(t.cols) == 1 {
			if a := e.atom(t.cols[0]); of.Version(a, lent[k]) {
				out[k] = a
				continue
			}
		}
		t := e.table(x)
		if len(t.cols) != 1 {
			e.refuse("a table a host lends to be written is one column, and this is of %d (not built)", len(t.cols))
		}
		if len(lent) > 1 && !of.Made(e.atom(t.cols[0])) && !PlantLentWrittenAtOnce { // it may be another of those lent
			t = e.tabulate(rule{n: e.length(t), f: t})
		}
		left[k] = t
	}
	for k, p := range ps {
		t, ok := left[k]
		if !ok {
			continue
		}
		n, to := e.length(t), tab{shape: t.shape, cols: []Val{dyn{lent[k]}}, live: true}
		name := e.placeName[p.l]
		if name == "" {
			name = "it"
		}
		if q, args, _ := e.formula(func() Val { return e.logicCompare("eq", n, e.length(to)) }); q != nil {
			said := fmt.Sprintf("a function writes in the table it is lent, whose length stays, and what it leaves in %s", core.ShowName(name))
			e.requireSaying(q, args, core.ClaimDef, e.what(q, args)+" at "+name, said+" is not proven of that length", said+" is of another length")
		}
		made := e.fillBy(to, n, func(i Val) Val { return e.at(t, i) })
		e.filled(made, n, t)
		out[k] = e.atom(made.cols[0])
	}
	return out
}

// PlantLentWrittenAtOnce writes each table a function leaves without first taking the others (TestATableLentIsWrittenWhole).
var PlantLentWrittenAtOnce bool

// PlantLentWholeLost gives back whatever the function left, its own table's or not, as before (TestATableLentIsWrittenWhole).
var PlantLentWholeLost bool

// versionIs notes that v is what a call gave back of the buffers cols.
func (e *ev) versionIs(cols []Val, v Val) {
	now := []Val{v}
	if t, ok := v.(tab); ok {
		now = t.cols
	}
	for k, c := range cols {
		was, ok := c.(dyn)
		if !ok || k >= len(now) {
			continue
		}
		if n, ok := now[k].(dyn); ok {
			if e.versionOf == nil {
				e.versionOf = map[ir.V]ir.V{}
			}
			e.versionOf[n.v] = was.v
		}
	}
}
