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
	}
}

// hostPromised assumes what a host promises of what it gives a function, the claim's `where`, in the function's body: of a method's, what is said of the object is said by its other methods.
func (e *ev) hostPromised(q string, cs emit.CallbackSig, f Val, args []Val) {
	if cs.Where == nil || len(args) < len(cs.Params) {
		return
	}
	w, ns := cs.Given(cs.Params), slices.Clone(cs.Params)
	if w == nil {
		return
	}
	vs := e.reads_(args[:len(cs.Params)])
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
		into = append(into, lentTo{place{l: e.nloc}, ty})
	}
	return into
}

// lentTo is a table a host lends a function, and its set.
type lentTo struct {
	p  place
	ty string
}

// handBack gives each back to the host as the function left it.
func (e *ev) handBack(into []lentTo) {
	for _, l := range into {
		t, ok := e.read(l.p).(tab)
		if !ok || len(t.cols) != 1 {
			e.refuse("a table a host lends to be written is one column, and this is of %d (not built)", len(t.cols))
		}
		name := emit.HandedBack + ":" + l.ty
		if _, ok := e.tg.Prims.Get(name); !ok {
			e.tg.SetPrim(name, emit.Prim{Name: name, Args: []string{l.ty}, Result: core.UnitType, Kind: "stmt", Form: " "})
		}
		e.b.Call(e.cur.Region, name, e.tg.Prims.At(name), []ir.V{e.atom(t)})
	}
}
