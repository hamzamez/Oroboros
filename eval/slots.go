package eval

import (
	"fmt"
	"sort"
	"strings"

	"oroboros/core"
	"oroboros/ir"
)

// A FUNCTION THE HOST KEEPS is a function of ours, and the places it captures are the program's static state from where it is given
// (ADR 0133, Theorem T): a place's contents become a slot, a read of it a load and a write a store, in program order, so that what any
// host call changes the next read finds. Nothing about the place changes but where it is held.

// slot is a place's contents, or a component of them, in static storage: name's leaves are rec's, in canonical order.
type slot struct {
	name, rec string
	path      []string
}

// sub is the set of a slot's component, and the leaves of it.
func (s slot) sub() string {
	ty := s.rec
	for _, l := range s.path {
		ls, ts := core.RecordFields(ty)
		ty = ""
		for i, n := range ls {
			if n == l {
				ty = ts[i]
			}
		}
	}
	return ty
}

func (s slot) in(l string) slot {
	return slot{s.name, s.rec, append(append([]string(nil), s.path...), l)}
}

// leaves visits a slot's leaves with each one's place in the whole.
func (s slot) leaves(f func(k int, lf core.Leaf)) {
	if !core.IsRecord(s.rec) {
		f(0, core.Leaf{Type: s.rec})
		return
	}
	for k, lf := range core.LeavesOf(s.rec) {
		if len(lf.Path) >= len(s.path) && strings.Join(lf.Path[:len(s.path)], ".") == strings.Join(s.path, ".") {
			f(k, lf)
		}
	}
}

// load is what a slot holds now.
func (e *ev) load(s slot) Val {
	vs := map[string]Val{}
	s.leaves(func(k int, lf core.Leaf) {
		d := e.one_(core.SlotLeafName(s.name, k, "get"), nil)
		var v Val = d
		switch x := core.OptionElem(lf.Type); {
		case x != "":
			v = e.retraction(d, x)
		case core.ArrayElem(lf.Type) != "": // a copy: what the host writes next is another
			e.b.Declare(d.v, "array "+core.ArrayElem(lf.Type))
			t := tab{shape: dyn{-1}, cols: []Val{d}}
			n := Val(integer(core.SlotTables(s.name)[k]))
			if e.lens == nil {
				e.lens = map[ir.V]Val{}
			}
			e.lens[d.v] = n
			if e.slotTab == nil {
				e.slotTab = map[ir.V]string{}
			}
			v = e.tabulate(rule{n, t})
			if c, ok := v.(tab); ok && len(c.cols) == 1 {
				if cd, ok := c.cols[0].(dyn); ok {
					e.slotTab[cd.v] = fmt.Sprintf("%s@%d", core.SlotLeafName(s.name, k, "get"), e.hostN)
				}
			}
		default:
			e.sorts[d.v] = e.kindOf(lf.Type)
		}
		vs[strings.Join(lf.Path, ".")] = v
	})
	var build func(ty string, path []string) Val
	build = func(ty string, path []string) Val {
		if !core.IsRecord(ty) {
			return vs[strings.Join(path, ".")]
		}
		ls, ts := core.RecordFields(ty)
		out := make([]Val, len(ts))
		for i, t := range ts {
			out[i] = build(t, append(append([]string(nil), path...), ls[i]))
		}
		return rec{ls, out}
	}
	return build(s.sub(), s.path)
}

// one_ is a slot's primitive applied, its value if it has one.
func (e *ev) one_(name string, as []ir.V) dyn {
	if len(as) > 0 {
		e.hostN++ // a slot written
	}
	p, ok := e.tg.Prims[name]
	if !ok {
		e.refuse("%s is no leaf of a callback's state", name)
	}
	if e.cur.closed {
		return dyn{e.b.Fresh()}
	}
	return dyn{e.b.Call(e.cur.Region, name, p, as)[0]}
}

// save writes what a slot holds, each leaf in its set.
func (e *ev) save(s slot, v Val) {
	s.leaves(func(k int, lf core.Leaf) {
		x := e.along(v, lf.Path[len(s.path):])
		what := s.name
		if len(lf.Path) > 0 {
			what = lf.PathOf()
		}
		var h Val
		switch o := core.OptionElem(lf.Type); {
		case o != "":
			h = e.section(x, o, what)
		case core.ArrayElem(lf.Type) != "":
			n := core.SlotTables(s.name)[k]
			p, args, _ := e.formula(func() Val { return e.logicCompare("eq", e.length(x), integer(n)) })
			if p != nil {
				e.require(p, args, core.ClaimDef, e.what(p, args)+" at "+what)
			}
			e.tableIn(e.table(x), lf.Type, core.ClaimDef, what)
			if t, ok := x.(tab); ok && len(t.cols) == 1 {
				if d, ok := t.cols[0].(dyn); ok && e.slotTab[e.name(d.v)] == fmt.Sprintf("%s@%d", core.SlotLeafName(s.name, k, "get"), e.hostN) {
					return // what was read of it, with no call between that could write it: set ∘ get is the identity
				}
			}
			h = x
		default:
			h = e.in(x, lf.Type, core.ClaimDef, what)
		}
		e.one_(core.SlotLeafName(s.name, k, "set"), []ir.V{e.atom(h)})
	})
}

// seen records what a function reads and writes of the places around it, and the sets it is lent each at.
type seen struct {
	below int // a place past it is the function's own
	at    map[int]bool
	sets  map[int]string
	hosts map[int]string // the C struct a place is held as, where the host keeps its address
}

func (e *ev) touch(l int) {
	if e.watch != nil && l <= e.watch.below {
		e.watch.at[l] = true
	}
}

// lentAt records the set a place is lent at: the state's.
func (e *ev) lentAt(p place, ty string) {
	if e.watch != nil && p.l <= e.watch.below && len(p.path) == 0 {
		if t := strings.TrimPrefix(ty, "cell "); t != ty {
			e.watch.at[p.l] = true
			e.watch.sets[p.l] = e.tg.UnfoldType("", t)
		}
	}
}

// slotOf makes a place's contents a slot of a set; tables of it are of the lengths they have.
func (e *ev) slotOf(l int, set, host string) slot {
	if s, ok := e.store[l].(slot); ok {
		return s
	}
	e.prog.slots++
	name := fmt.Sprintf("%s~slot%d", e.fname, e.prog.slots)
	if core.IsRecord(set) {
		var lens []string
		for k, lf := range core.LeavesOf(set) {
			if core.ArrayElem(lf.Type) == "" || core.IsCStringList(lf.Type) {
				continue
			}
			n, ok := intOf(e.length(e.along(e.store[l], lf.Path)))
			if !ok {
				e.refuse("a callback's state keeps a table of a constant length (ADR 0199), and %s's is not known", lf.PathOf())
			}
			lens = append(lens, fmt.Sprintf("%d:%s", k, n))
		}
		if host != "" {
			name += "@" + host + "@" + strings.ReplaceAll(strings.Join(lens, "_"), ":", ".")
			if _, err := e.tg.RegisterHostSlot(name); err != nil {
				e.refuse("%v", err)
			}
			return slot{name: name, rec: set}
		}
		if len(lens) > 0 {
			name += "=" + strings.Join(lens, "_")
		}
	}
	s := slot{name: name, rec: set}
	s.leaves(func(k int, lf core.Leaf) {
		lt := lf.Type
		if x := core.OptionElem(lt); x == "ptr" || e.tg.HandleKind(x) {
			lt = x // NULL its 'none (ADR 0164)
		}
		if err := e.tg.RegisterSlotLeaf(name, k, lt); err != nil {
			e.refuse("%v", err)
		}
	})
	return s
}

// plainSet is a set of a value whose set nothing says, where its kind has one.
func (e *ev) plainSet(v Val) string {
	switch e.sortOf(v) {
	case "int":
		return fmt.Sprintf("int %d %d", e.tg.Word.Lo, e.tg.Word.Hi)
	case "bool":
		return "bool"
	}
	e.refuse("a callback's state is given a set where it is lent, `s ∈ S inout`, and this one is lent nowhere (ADR 0133)")
	return ""
}

// kept is a function the host keeps, an address of ours (ADR 0133).
func (e *ev) kept(f Val, q string) Val {
	d, cs, ok := e.tg.CallbackDecl(q)
	if !ok {
		e.refuse("%s is a callback type no header declares", core.ShowSet(q))
	}
	if g, isGlob := f.(glob); isGlob {
		f = e.etaOf(g, len(d.Params))
	}
	ids, held := e.statics(f, d)
	e.prog.cbs++
	name := fmt.Sprintf("%s~%d~cb", e.fname, e.prog.cbs)
	if e.prog.keep == nil {
		e.refuse("a function the host keeps is built for a program, and this is a part of one")
	}
	if err := e.prog.keep(e, name, q, f, d, cs, held); err != nil {
		panic(refusal{msg: fmt.Sprintf("the %s at its field: %v", core.ShowSet(q), err)})
	}
	e.hold(ids, held)
	return e.prim(name+core.AddrSuffix, nil)
}

// hold makes places the program's static state from here.
func (e *ev) hold(ids []int, held map[int]slot) {
	for _, l := range ids {
		if _, is := e.store[l].(slot); !is {
			e.begin(held[l], e.store[l])
			e.store[l] = held[l]
		}
	}
}

// statics are the places a function the host keeps touches, each made a slot of the set it is lent at.
func (e *ev) statics(f Val, d core.CallbackDecl) ([]int, map[int]slot) {
	// what it touches, and the sets it is lent at
	w := &seen{below: e.nloc, at: map[int]bool{}, sets: map[int]string{}, hosts: map[int]string{}}
	e.scratch(func() {
		was := e.watch
		e.watch = w
		defer func() { e.watch = was }()
		var as []Val
		for _, ty := range d.Params {
			v := e.b.Fresh()
			e.b.Declare(v, ty)
			as = append(as, e.known(v, ty))
		}
		e.apply(f, as)
	})
	var ids []int
	for l := range w.at {
		ids = append(ids, l)
	}
	sort.Ints(ids)
	held := map[int]slot{}
	for _, l := range ids {
		set := w.sets[l]
		if c := w.hosts[l]; c != "" {
			_, set, _ = e.tg.CStruct(c)
		}
		if set == "" {
			if _, is := e.store[l].(slot); !is {
				set = e.plainSet(e.store[l])
			}
		}
		host := w.hosts[l]
		if c := e.prog.hostAt[l]; c != "" {
			host = c
			_, set, _ = e.tg.CStruct(c)
		}
		held[l] = e.slotOf(l, set, host)
	}
	return ids, held
}

// etaOf is a name's function, written out.
func (e *ev) etaOf(g glob, n int) Val {
	ps := make([]string, n)
	as := make([]Exp, n)
	for i := range ps {
		ps[i] = fmt.Sprintf("a%d", i)
		as[i] = Var{D: 0, I: i}
	}
	return clo{lam: Lam{id: e.rd.id(), Params: ps, Body: App{F: Glob{Name: g.name}, Args: as}}}
}

// placeAt is the place a component is of, `s.a.b` of a place s.
func (e *ev) placeAt(t Exp, en *env) (place, bool) {
	switch t := t.(type) {
	case Var:
		p, ok := en.at(t.D, t.I).(place)
		return p, ok
	case Get:
		if p, ok := e.placeAt(t.X, en); ok && p.of == nil {
			return place{l: p.l, path: append(append([]string(nil), p.path...), t.L)}, true
		}
	}
	return place{}, false
}

// begin writes a slot's first contents, a C struct's constant fields before them.
func (e *ev) begin(s slot, v Val) {
	if core.IsHostSlot(s.name) {
		if n := core.HostSlotName(s.name, "init"); e.tg.Prims[n].Form != "" {
			e.one_(n, nil)
		}
	}
	e.save(s, v)
}

// address is a place's contents where the host keeps their address (ADR 0191): its slot's, in the C layout.
func (e *ev) address(p place, ctype string) Val {
	if len(p.path) > 0 || p.of != nil {
		e.refuse("a struct the host keeps is a cell of its own, and this is a part of one (ADR 0191)")
	}
	ty, rec, ok := e.tg.CStruct(ctype)
	if !ok {
		e.refuse("%s has no C layout", core.ShowSet(ctype))
	}
	_, static := e.store[p.l].(slot)
	if !e.run[p.l] && !static && e.logic == nil && !e.given_ && (e.watch == nil || p.l > e.watch.below) {
		e.refuse("a host keeps the address of the struct it is given here, and the `var` is of a scope that runs more than once, or is not the entry point's: it takes a `var` of the entry point's own block, one for the whole run (ADR 0191)")
	}
	if e.watch != nil && p.l <= e.watch.below {
		e.watch.at[p.l] = true
		e.watch.hosts[p.l] = ty
		r := e.one(ir.Stmt{Op: ir.OCellFresh, Type: ty})
		e.b.Declare(r.v, "cell "+ty)
		return r
	}
	s, held := e.store[p.l].(slot)
	if !held {
		s = e.slotOf(p.l, rec, ty)
		e.begin(s, e.store[p.l])
		e.store[p.l] = s
	}
	if !core.IsHostSlot(s.name) {
		if e.prog.hostAt[p.l] != "" {
			e.refuse("a struct the host keeps is held as the host holds it, and this one is held already (ADR 0191)")
		}
		// it was given to a function the host keeps before it was given to the host: from the start, then, as the host holds it
		e.prog.hostAt[p.l] = ty
		panic(restart{})
	}
	return e.prim(core.HostSlotName(s.name, "addr"), nil)
}

// restart begins an entry point again, knowing which of its places the host keeps.
type restart struct{}
