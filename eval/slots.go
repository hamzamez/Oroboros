package eval

import (
	"fmt"
	"math/big"
	"reflect"
	"slices"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
)

// A FUNCTION THE HOST KEEPS is a function of ours, and the places it captures are the program's static state from where it is given
// (ADR 0133, Theorem T): a place's contents become a slot, a read of it a load and a write a store, in program order, so that what any
// host call changes the next read finds. Nothing about the place changes but where it is held.

// slot is a place's contents, or a component of them, in static storage: name's leaves are rec's, in canonical order.
type slot struct {
	name, rec string
	path      []string
	shared    bool // calls that may overlap touch it (step.go)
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
	return slot{s.name, s.rec, append(append([]string(nil), s.path...), l), s.shared}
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
		key := core.SlotLeafName(s.name, k, "get")
		d := e.one_(key, nil)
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
			if v = t; e.logic == nil { // a claim reads what it holds and keeps nothing of it
				v = e.tabulate(rule{n: n, f: t})
			}
		default:
			e.sorts[d.v] = e.kindOf(lf.Type)
		}
		if e.loaded == nil {
			e.loaded = map[string]loaded{}
		}
		e.loaded[key] = loaded{v, e.stamp(key)}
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
	p, ok := e.tg.Prims.Get(name)
	if !ok {
		e.refuse("%s is no leaf of a callback's state", name)
	}
	if e.cur.closed {
		return dyn{e.b.Fresh()}
	}
	return dyn{e.b.Call(e.cur.Region, name, p, as)[0]}
}

// A LEAF WRITTEN BACK AS ITS OWN READ IS NOT WRITTEN: set ∘ get is the identity (the lens law GetPut), where nothing between could
// have written the leaf, no host call (which may reach a slot) and no write of that leaf (a write of another is disjoint storage).
// So a function lent the whole state writes only the leaves it changed, and Prune removes the reads nothing else needs: TinyRetroPad's
// commands copied the window's eight leaves out and back at each call (shapes-2026-12-02). An Option's leaf is its retraction, and
// s ∘ r is the identity on the slot's image (ADR 0164); a table's, its copy, the case 419f2edd had alone.
type loaded struct {
	v     Val
	stamp string
}

// stamp is what a leaf's read depends on: the host calls before it and the leaf's own writes.
func (e *ev) stamp(key string) string {
	if PlantStampBlindToHosts {
		return fmt.Sprintf("@%d", e.leafSets[key])
	}
	return fmt.Sprintf("%d@%d", e.hostN, e.leafSets[key])
}

// sameVal says a and b are one value, through the renamings of the joins between.
func (e *ev) sameVal(a, b Val) bool {
	switch x := a.(type) {
	case dyn:
		y, ok := b.(dyn)
		return ok && e.name(x.v) == e.name(y.v)
	case tup:
		y, ok := b.(tup)
		if !ok || len(x.vs) != len(y.vs) {
			return false
		}
		for i := range x.vs {
			if !e.sameVal(x.vs[i], y.vs[i]) {
				return false
			}
		}
		return true
	case tab:
		y, ok := b.(tab)
		if !ok || len(x.cols) != len(y.cols) {
			return false
		}
		for i := range x.cols {
			if !e.sameVal(x.cols[i], y.cols[i]) {
				return false
			}
		}
		return true
	}
	return reflect.DeepEqual(a, b)
}

// PlantStampBlindToHosts stamps a leaf's read without the host calls before it: a leaf read, a host call that may write it, and
// the read written back is then not written (TestALeafIsWrittenBackOnlyWhereItChanged).
var PlantStampBlindToHosts bool

// save writes what a slot holds, each leaf in its set.
func (e *ev) save(s slot, v Val) {
	s.leaves(func(k int, lf core.Leaf) {
		key := core.SlotLeafName(s.name, k, "get")
		x := e.along(v, lf.Path[len(s.path):])
		if r, ok := e.loaded[key]; ok && r.stamp == e.stamp(key) && e.sameVal(x, r.v) {
			return
		}
		what := s.name
		if n := e.prog.plainSlots[s.name]; n != "" {
			what = n
		}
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
				said := fmt.Sprintf("a callback's state keeps %s's table at its length, %d (ADR 0199)", what, n) // its claim's sentence
				e.requireSaying(p, args, core.ClaimDef, e.what(p, args)+" at "+what, said+", which is not proven here", said+", and is given one of another")
			}
			e.tableIn(e.table(x), lf.Type, core.ClaimDef, what)
			h = e.table(x)
		default:
			n, plain := e.prog.plainSlots[s.name]
			if _, run := x.(dyn); !plain || !run || lf.Type == "bool" {
				if plain {
					what = n
				}
				h = e.in(x, lf.Type, core.ClaimDef, what)
				break
			}
			// A CELL WHOSE SET NOTHING SAYS HOLDS A WORD OF THE HOST'S, signed or unsigned, and which one is found by what is stored in it (ir.slotSets)
			ty := lf.Type
			if t := ir.EitherWord(e.tg); t != "" && !e.prog.checked {
				ty = t
			}
			if p, args, _ := e.formula(func() Val { return prop{e.inSet(x, ty)} }); p != nil {
				said := fmt.Sprintf("the value given `%s` is not proven to be in a word of target %s, which is all its place holds while a function the host keeps uses it", n, e.tg.Name)
				e.requireSaying(p, args, core.ClaimDef, e.what(p, args)+" at "+n, said, said)
			}
			h = e.one(ir.Stmt{Op: ir.OThe, Type: ty, Args: []ir.V{e.atom(x)}})
		}
		e.one_(core.SlotLeafName(s.name, k, "set"), []ir.V{e.atom(h)})
		if e.leafSets == nil {
			e.leafSets = map[string]int{}
		}
		e.leafSets[key]++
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
		if t := lentSet(ty); t != "" {
			e.watch.at[p.l] = true
			e.watch.sets[p.l] = e.tg.UnfoldType("", t)
		}
	}
}

// lentSet is the set a place is lent at, to `s ∈ S inout` or to a table's `t ∈ Array(S) inout`, or "" where a parameter of type ty is lent none.
func lentSet(ty string) string {
	if t, ok := strings.CutPrefix(ty, "cell "); ok {
		return t
	}
	if el, ok := strings.CutPrefix(ty, "buffer "); ok && !PlantTableNoStep {
		return "array " + el
	}
	return ""
}

// lent is a place that a definition whose body is being staged has at a set.
type lent struct {
	l   int
	set string
}

// lends records the sets f has the places of as at for as long as its body is staged: what a function written in that body, and kept by the host, leaves in one is what f was given it to leave. The one answered ends it.
func (e *ev) lends(f clo, as []Val) func() {
	sig, n := e.p.Sigs[f.def], len(e.lentTo)
	if f.def == "" || sig == nil || len(sig.Params) != len(as) || PlantEnclosingLendUnread {
		return func() {}
	}
	for i, a := range as {
		if p, ok := a.(place); ok && len(p.path) == 0 && p.of == nil {
			if t := lentSet(sig.Params[i].Type); t != "" {
				e.lentTo = append(e.lentTo, lent{p.l, e.tg.UnfoldType("", t)})
			}
		}
	}
	if len(e.lentTo) == n {
		return func() {}
	}
	return func() { e.lentTo = e.lentTo[:n] }
}

// lentHere is the set that the nearest definition around has the place at l at, "" where none is lent it.
func (e *ev) lentHere(l int) string {
	for i := len(e.lentTo) - 1; i >= 0; i-- {
		if e.lentTo[i].l == l {
			return e.lentTo[i].set
		}
	}
	return ""
}

// PlantEnclosingLendUnread reads no set off the parameter of a definition that a kept function is written in (TestAKeptFunctionFillsATable).
var PlantEnclosingLendUnread bool

// slotOf makes a place's contents a slot of a set; tables of it are of the lengths they have.
func (e *ev) slotOf(l int, set, host string) slot {
	if s, ok := e.store[l].(slot); ok {
		return s
	}
	e.prog.slots++
	name := fmt.Sprintf("%s~slot%d", e.fname, e.prog.slots)
	if core.ArrayElem(set) != "" {
		n, ok := e.fixedLen(e.store[l])
		if !ok {
			e.refuse("a callback's state keeps a table of a constant length (ADR 0199), and %s's is not known", e.placeName[l])
		}
		name += fmt.Sprintf("=0:%s", n)
	} else if core.IsRecord(set) {
		var lens []string
		for k, lf := range core.LeavesOf(set) {
			if core.ArrayElem(lf.Type) == "" || core.IsCStringList(lf.Type) && !ir.SlotSetsFound(e.tg) { // on Windows a list of C strings, one pointer
				continue
			}
			n, ok := e.fixedLen(e.along(e.store[l], lf.Path))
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
		if x := core.OptionElem(lt); x == "ptr" || e.tg.KindRep(x) == "ptr" {
			lt = x // NULL its 'none (ADR 0164)
		}
		if err := e.tg.RegisterSlotLeaf(name, k, lt); err != nil {
			e.refuse("%v", err)
		}
	})
	return s
}

// slotTable is the table that a static place holds, where t is a place of one: its slot's leaf, and the set it is of. The leaf's table stands for it in what its index owes: N entries, and no code.
func (e *ev) slotTable(t Exp, en *env) (p place, at string, el string, whole Val, ok bool) {
	if e.logic != nil || PlantEntryByTheWhole {
		return
	}
	p, is := e.placeAt(t, en)
	if !is || p.of != nil {
		return
	}
	w, held := e.store[p.l].(slot)
	if !held {
		return
	}
	for _, l := range p.path {
		w = w.in(l)
	}
	w.leaves(func(k int, lf core.Leaf) {
		n, fixed := core.SlotTables(w.name)[k]
		if _, has := e.tg.Prims.Get(core.SlotLeafName(w.name, k, "at")); !fixed || !has || len(lf.Path) != len(w.path) {
			return
		}
		at, el, ok = strings.TrimSuffix(core.SlotLeafName(w.name, k, "at"), "at"), core.ArrayElem(lf.Type), true
		v := e.b.Fresh()
		if e.lens == nil {
			e.lens = map[ir.V]Val{}
		}
		e.lens[v] = integer(n)
		if e.names[v] = core.Name(e.placeName[p.l]); len(p.path) > 0 {
			e.names[v] = core.Name(e.placeName[p.l] + "." + strings.Join(p.path, "."))
		}
		whole = tab{shape: dyn{-1}, cols: []Val{dyn{v}}}
	})
	return
}

// AN ENTRY OF A STATE'S TABLE IS READ AND WRITTEN WHERE IT STANDS: at(i) and put(i, v) of the static region, the store's laws (McCarthy 1962). By the whole table's read, a copy, and its write, another, each entry cost the table
// twice, and a list of a thousand names two thousand copies each. PlantEntryByTheWhole.
func (e *ev) slotAt(t App, en *env) (Val, bool) {
	if len(t.Args) != 1 {
		return nil, false
	}
	p, leaf, el, whole, ok := e.slotTable(t.F, en)
	if !ok {
		return nil, false
	}
	i := e.eval(t.Args[0], en)
	if e.cur.closed {
		return nil, true
	}
	e.outside(p.l, "read")
	e.touch(p.l)
	e.staleRead(p.l)
	e.inDomain(whole, i, "an index")
	d := e.one_(leaf+"at", []ir.V{e.atom(i)})
	e.sorts[d.v] = e.kindOf(el)
	return d, true
}

// slotPut is `s.t[i] := x` where s is static: the index, the value, and then the entry written.
func (e *ev) slotPut(t Assign, en *env) bool {
	a, ok := t.X.(App)
	if !ok || len(a.Args) != 3 {
		return false
	}
	g, ok := a.F.(Glob)
	if !ok {
		return false
	}
	if p, ok := e.tg.Prims.Get(g.Name); !ok || p.Kind != "table-set" {
		return false
	}
	p, leaf, el, whole, ok := e.slotTable(a.Args[0], en)
	if !ok {
		return false
	}
	if q, same := e.placeAt(t.P, en); !same || q.l != p.l || strings.Join(q.path, ".") != strings.Join(p.path, ".") {
		return false
	}
	i, x := e.eval(a.Args[1], en), e.eval(a.Args[2], en)
	if e.cur.closed {
		return true
	}
	e.nwrites++
	e.outside(p.l, "written")
	e.touch(p.l)
	e.inDomain(whole, i, "a store")
	said := e.placeName[p.l]
	if len(p.path) > 0 {
		said += "." + strings.Join(p.path, ".")
	}
	h := e.in(x, el, core.ClaimDef, fmt.Sprintf("%s[%s]", said, e.showVal(i)))
	e.one_(leaf+"put", []ir.V{e.atom(i), e.atom(h)})
	if e.leafSets == nil {
		e.leafSets = map[string]int{}
	}
	e.leafSets[leaf+"get"]++
	return true
}

// PlantEntryByTheWhole reads and writes the whole table for one entry of it, as before (TestAnEntryOfAStatesTableCopiesNone).
var PlantEntryByTheWhole bool

// plainElem is the set of the entries of a table a place holds, where nothing says one: of their kind, found as every value's is, of what is staged so far.
func (e *ev) plainElem(v Val) string {
	t, ok := v.(tab)
	if g, is := v.(graph); is && len(g.vs) > 0 {
		return wordOf(e, e.sortOf(g.vs[0]))
	} else if r, is := v.(rule); is {
		kind := ""
		e.scratch(func() { kind = e.sortOf(e.ruleAt(r, integer(0))) })
		return wordOf(e, kind)
	}
	if !ok || len(t.cols) != 1 || t.strided {
		return ""
	}
	c, ok := t.cols[0].(dyn)
	if !ok {
		return ""
	}
	types, _ := e.b.Kinds(nil, e.soFar(), false)
	if c.v < 0 || int(c.v) >= len(types) {
		return ""
	}
	return wordOf(e, ir.KindOf(core.ArrayElem(types[c.v])))
}

// soFar is what is staged to here, as one body.
func (e *ev) soFar() *ir.Region {
	so := &ir.Region{}
	for _, r := range append(slices.Clone(e.outer), e.cur) {
		so.Stmts = append(so.Stmts, r.Stmts...)
	}
	return so
}

// fixedLen is how long a table is, where that is a constant: known where it was made, or through what stored into it since.
func (e *ev) fixedLen(t Val) (*big.Int, bool) {
	if b, ok := t.(tab); ok && e.madeLen(b) == nil {
		return nil, false
	}
	return intOf(e.length(t))
}

// wordOf is the set a state holds a value of a kind in: a number's the word.
func wordOf(e *ev, kind string) string {
	switch kind {
	case "int":
		return fmt.Sprintf("int %d %d", e.tg.Word.Lo, e.tg.Word.Hi)
	case "bool", "string":
		return kind
	}
	return ""
}

// plainSet is a set of what a place holds whose set nothing says, where its kind has one.
func (e *ev) plainSet(l int) string {
	v, name := e.store[l], e.placeName[l]
	if el := e.plainElem(v); el != "" {
		return "array " + el
	}
	switch e.sortOf(v) {
	case "int":
		return fmt.Sprintf("int %d %d", e.tg.Word.Lo, e.tg.Word.Hi)
	case "bool":
		return "bool"
	}
	of := ""
	switch s := e.sortOf(v); s {
	case "table", "map", "record":
		of = ", which holds a " + s
	}
	e.refuse("a function the host keeps touches %s, a `var`%s: what such a function reads and writes later is a number, a Bool, a table of these or of texts, of one constant length, or a value of a set that is said where the `var` is lent, `s ∈ S inout` (ADR 0133), and this one is lent nowhere", name, of)
	return ""
}

// oneKept is what makes a λ kept as q the function that was kept before.
type oneKept struct {
	lam      int
	env      *env
	of, held string
}

// PlantKeptAtEachGift makes a function of a λ each time it is given to C (TestALambdaOfOneVariableHasOneAddress).
var PlantKeptAtEachGift bool

// PlantKeptAtEachPlace makes a function of a definition at each place it is given to C (TestADefinitionGivenTwiceHasOneAddress).
var PlantKeptAtEachPlace bool

// kept is a function the host keeps, an address of ours (ADR 0133).
func (e *ev) kept(f Val, q string) Val {
	d, cs, ok := e.tg.CallbackDecl(q)
	if !ok {
		e.refuse("%s is a callback type no header declares", core.ShowSet(q))
	}
	which, named := "", false
	if g, isGlob := f.(glob); isGlob {
		which, named = g.name, true
		f = e.etaOf(g, len(d.Params))
	} else if c, ok := f.(clo); ok && c.def != "" && c.env == nil {
		which, named = c.def, true
	} else if ok {
		which = fmt.Sprintf("λ%d", c.lam.id)
	}
	if c, ok := f.(clo); ok && !PlantKeptOfAValue {
		if name := e.ofRun(c, 0); name != "" {
			e.refuse("the function kept as %s reads %s, a value of the run that gives it to the host, and it runs after that, on its own: put it in a `var` of main's, which such a function finds where it is (ADR 0133)", core.ShowSet(q), name)
		}
	}
	ids, held := e.statics(f, d)
	// KEPT IN AN ARM OR A LOOP, what it touches is static from where it is made, so that the other arm and the next round find it there: the entry point again, knowing it, as for a function a host's own call keeps
	// (callback). PlantStaticFromAnArm.
	if !PlantStaticFromAnArm && e.logic == nil && !e.given_ {
		again := false
		for _, l := range ids {
			if _, is := e.store[l].(slot); !is && e.home[l] != e.cur {
				e.prog.staticAt[l], again = held[l], true
			}
		}
		if again {
			panic(restart{})
		}
	}
	// A DEFINITION IS ONE FUNCTION WHEREVER IT IS GIVEN, and has one address: C's "take this one out again" compares addresses, and each place had a function of its own (the raylib session's wall 44). It has no text that
	// anything is bound in, so its name and its type are all of it. PlantKeptAtEachPlace.
	name := fmt.Sprintf("%s~%s~cb", which, q)
	if !named || len(ids) > 0 || PlantKeptAtEachPlace {
		// AND A λ WHAT IT IS BOUND IN: out of one variable it is one text over one environment, and what it touches is in the same slots, so it is the function given before (wall 52). Written at two places, or met in
		// two rounds, it is two. PlantKeptAtEachGift.
		c, _ := f.(clo)
		one := oneKept{lam: c.lam.id, env: c.env, of: q}
		for _, l := range ids {
			one.held += fmt.Sprintf("|%d=%s/%s/%v", l, held[l].name, held[l].rec, held[l].path)
		}
		if was, ok := e.keptAs[one]; ok && !named && !PlantKeptAtEachGift {
			name = was
		} else {
			e.prog.cbs++
			name = fmt.Sprintf("%s~%d~cb", e.fname, e.prog.cbs)
			if e.keptAs == nil {
				e.keptAs = map[oneKept]string{}
			}
			e.keptAs[one] = name
		}
	}
	if e.prog.keep == nil {
		e.refuse("a function the host keeps is built for a program, and this is a part of one")
	}
	// ONE FUNCTION THE HOST KEEPS, HOWEVER OFTEN ITS PROGRAM IS STAGED (factor.go stages an entry twice): of one name, one λ and
	// the same slots, it is the function kept already
	key := ""
	if which != "" {
		key = name + "|" + which + "|" + q
		for _, l := range ids {
			key += fmt.Sprintf("|%d=%s/%s/%v", l, held[l].name, held[l].rec, held[l].path)
		}
	}
	if !e.prog.cbKept[key] || key == "" {
		if err := e.prog.keep(e, name, q, f, d, cs, held); err != nil {
			panic(refusal{msg: fmt.Sprintf("the %s at its field: %v", core.ShowSet(q), err)})
		}
		if key != "" {
			if e.prog.cbKept == nil {
				e.prog.cbKept = map[string]bool{}
			}
			e.prog.cbKept[key] = true
		}
	}
	e.hold(ids, held)
	return e.prim(name+core.AddrSuffix, nil)
}

// ofRun is a variable of c's text bound to what the program computes as it runs, "" where there is none. A function the host keeps is a function of its own here, whose names are its own: such a value's name is another value's in it, and it read that one, a
// message's number for what was counted before the window was made (views-2026-12-26).
func (e *ev) ofRun(c clo, depth int) (found string) {
	at, ok := e.rd.lams[c.lam.id]
	if !ok || at.t == nil || depth > 32 {
		return ""
	}
	var names [][]string
	for b := at.under; b != nil; b = b.up {
		names = append(names, b.ps)
	}
	var walk func(t *core.Term, inner int)
	walk = func(t *core.Term, inner int) {
		if t.Kind == core.KBound && t.Depth >= inner && found == "" {
			d := t.Depth - inner
			var of func(v Val)
			of = func(v Val) {
				for _, a := range atoms(v) {
					switch a := a.(type) {
					case dyn, changes:
						if found = "what it names"; d < len(names) && t.Index < len(names[d]) {
							found = core.Spell(names[d][t.Index])
						}
					case clo:
						if found == "" {
							found = e.ofRun(a, depth+1)
						}
					case graph:
						for _, x := range a.vs {
							of(x)
						}
					case rule:
						of(a.n)
						of(a.f)
					case seg:
						of(a.b)
						of(a.lo)
						of(a.hi)
					}
				}
			}
			of(c.env.at(d, t.Index))
		}
		if t.Kind == core.KFn {
			inner++
		}
		for _, k := range t.Kids {
			walk(k, inner)
		}
	}
	walk(at.t, 0)
	return found
}

// PlantKeptOfAValue lets a function the host keeps read a value of the run that gave it, by a number that is another's in it, as before (TestAKeptFunctionReadsNoValueOfTheRun).
var PlantKeptOfAValue bool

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
	// its body read here is a function the host keeps, run at each of its calls (kept): a `var` it binds is no slot's
	sn, led := e.nloc, e.prog.led.at()
	defer func() {
		e.nloc = sn
		e.prog.led.back(led)
	}()
	e.within(&region{Region: &ir.Region{}, kept: !PlantKeptPlaceAnywhere}, func() {
		was := e.watch
		e.watch = w
		defer func() { e.watch = was }()
		// WHAT IT TOUCHES WILL BE STATIC, and a static table is read as what it holds then: read here as the buffer a `var` holds, one kept over a store was refused (P3) before the place was known to be static
		if !PlantTrialOfBuffers {
			for l := 1; l <= e.nloc; l++ {
				if v := e.store[l]; v != nil && holdsLive(v) {
					e.store[l] = e.leave(v, e.nloc+1, nil)
				}
			}
		}
		var as []Val
		for _, ty := range d.Params {
			v := e.b.Fresh()
			e.b.Declare(v, ty)
			as = append(as, e.known(v, ty))
		}
		e.intoPlaces(d, as)
		e.apply(f, as)
	})
	var ids []int
	for l := range w.at {
		ids = append(ids, l)
	}
	sort.Ints(ids)
	// A PLACE THE HOST'S FUNCTION KEEPS IS ONE FOR EACH RUN OF WHAT BINDS IT (ADR 0133, 0205): its slot is static, one for the
	// whole run, so it may stand only for a `var` bound where the code runs once per run, a staged definition's body included
	// (each call its own). A `var` in the body of a function the host keeps is a fresh cell at each of its calls: a listener
	// that made one and gave it to another listener at each click shared one slot among them all, every click resetting it, a
	// wrong answer (found when step 5(e1) unpinned kept_test's refusals). PlantKeptPlaceAnywhere.
	for _, l := range ids {
		if _, static := e.store[l].(slot); !static && !e.slotOK[l] && !PlantKeptPlaceAnywhere && e.logic == nil && !e.given_ {
			e.refuse("a function the host keeps touches %s, a `var` of a scope that runs more than once (a function the host "+
				"keeps, or a loop's body): its one place cannot hold a value for each run (ADR 0133, 0205)", e.placeName[l])
		}
	}
	// AND A RUN OF THE PROGRAM IS MAIN'S: a function exported to other code runs at each of its calls, and the function the host keeps from one run
	// would find the next run's state in the one place (kept-research §3). PlantKeptOfAnyExport.
	if len(ids) > 0 && !PlantKeptOfAnyExport && e.logic == nil && !e.given_ && !isMain(e.fname) {
		e.refuse("a function the host keeps touches %s, a `var` of %s, which other code may call more than once: its one place cannot hold a value for each "+
			"run, and only main runs once (ADR 0133, 0193)", e.placeName[ids[0]], core.ShowName(e.fname))
	}
	held := map[int]slot{}
	for _, l := range ids {
		set, plain := w.sets[l], false
		if c := w.hosts[l]; c != "" {
			_, set, _ = e.tg.CStruct(c)
		}
		if set == "" {
			set = e.lentHere(l)
		}
		if set == "" {
			if _, is := e.store[l].(slot); !is {
				set = e.plainSet(l)
				plain = true
			}
		}
		host := w.hosts[l]
		if c := e.prog.hostAt[l]; c != "" {
			host = c
			_, set, _ = e.tg.CStruct(c)
		}
		held[l] = e.slotOf(l, set, host)
		if plain {
			if e.prog.plainSlots == nil {
				e.prog.plainSlots = map[string]string{}
			}
			e.prog.plainSlots[held[l].name] = e.placeName[l]
		}
	}
	return ids, held
}

// PlantTrialOfBuffers reads a buffer as one in the trial that finds what a kept function touches (TestAWindowsTableIsWrittenByElement).
var PlantTrialOfBuffers bool

// PlantStaticFromAnArm makes a place static in the arm or the round its function is given to the host in, as before (TestAFunctionIsKeptInOneArm).
var PlantStaticFromAnArm bool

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
		p, ok := e.unlost(en.at(t.D, t.I)).(place)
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
		if n := core.HostSlotName(s.name, "init"); e.tg.Prims.At(n).Form != "" {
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

// PlantKeptPlaceAnywhere makes a slot of any place a function the host keeps touches, as before (TestAKeptPlaceIsOnePerRun).
var PlantKeptPlaceAnywhere bool

// PlantKeptOfAnyExport lets a function exported to other code give the host one that keeps its places, as before (TestAKeptPlaceIsMains).
var PlantKeptOfAnyExport bool

// isMain says a function is the program's own entry, run once: a command names it by its unit, `oro-main` and `gen-main`, which no program's name can be.
func isMain(name string) bool { return name == "main" || strings.HasSuffix(name, "-main") }
