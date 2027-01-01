package ir

import (
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// THE STATES ARE NAMED (spec/states.md §6): the evaluator's last act on a function, before any pass moves a statement. What may reach what is found first and over the whole function, a union of the values one of which may be a part of another;
// then one walk in the program's order gives each statement the states it reads and makes. It asks none of the rules it is to replace.

// StatesOn has every function's states named, and the order of what the passes leave of it checked by them; ORO_STATES sets it (spec §7).
var StatesOn = os.Getenv("ORO_STATES") != ""

// of is a value and one of the places it is of.
type of struct {
	v V
	p int32
}

type namer struct {
	endless bool
	tg      *emit.Target
	fx      *Effects
	f       *Func
	up      []int32          // union-find over the values and, first, H
	hosts   map[int32]bool   // the roots one of whose values is the host's, whose content changes
	place   map[string]int32 // each other place's number, by its slot and leaf
	places  map[int32]int32  // a root's
	last    []int32          // the last state made of each place
	cur     []int32          // and what each is at
	fns     map[V]*Stmt
	keptFns map[V]bool           // the functions the host keeps
	zero    map[*Stmt]map[V]bool // the cells a call is given that hold the zero of their set, which holds nothing
	given   map[V]bool           // to a call
	def     map[V]*Stmt
	views   []V             // what a call answers of an object's memory
	flow    map[V][]V       // a value to those that may be a part of it, or it
	lent    map[V][]int32   // a part of what an object holds: at a state, and nothing once that is gone (spec §3)
	mark    map[of]int32    // the state of a place a value was made at
	keeps   []tableKept     // a table of numbers or texts a call keeps, and what else it was given or answered, which holds it from there on
	held    map[V]int32     // such a table's place, of all that the component holds: a call given a cell of it writes there, and no other (keptin-2026-12-23)
	names   map[*Stmt][][]V // of a call, the names of each table it keeps
	kept    map[V]bool      // and those held already
	others  []V             // of these, the ones that are not the function's alone: a parameter, a constant
	writes  map[*Region][]int32
}

// ReadsOf is, of each statement's first result, the calls that made what it reads, and of −1 those that made what the function leaves: what taking a statement out may not change (spec/states.md §6).
func (b *Builder) ReadsOf(params []V, body *Region) map[V]string {
	if !StatesOn {
		return nil
	}
	f := &Func{Params: params, Types: make([]string, b.l.nv), Body: cloneRegion(body), makes: b.sorts}
	typeFunc(b.tg, f, b.decl, b.declared())
	nameStates(b.tg, f, true)
	made := map[State]string{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OCall {
				for _, k := range s.To {
					made[k] = fmt.Sprintf(" %s %v", s.Name, s.Args)
				}
			}
		}
	})
	said := func(ks []State) (out string) {
		for _, k := range ks {
			out += made[k]
		}
		return out
	}
	reads := map[V]string{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; len(s.Res) > 0 && s.Op != OLoop && s.Op != OIf {
				reads[s.Res[0]] = said(s.At)
			}
		}
	})
	if f.Body.T == TYield {
		reads[-1] = said(f.Body.At)
	}
	return reads
}

// declared is the sets of what the function answers, as its header says them.
func (b *Builder) declared() []string {
	if b.sig == nil || len(b.sig.Results) > 0 || b.sig.Result == "" {
		if b.sig != nil {
			return b.sig.Results
		}
		return nil
	}
	return []string{b.sig.Result}
}

// ReadsKept asks that what is left of the body reads what it read.
func (b *Builder) ReadsKept(was map[V]string, params []V, body *Region) error {
	if !StatesOn {
		return nil
	}
	f := &Func{Params: params, Body: body}
	for v, is := range b.ReadsOf(params, body) {
		if old, ok := was[v]; ok && old != is {
			return judged(f, "named", fmt.Errorf("states: %%%d read what was made by%s, and with a statement taken out what was made by%s", v, old, is))
		}
	}
	return judged(f, "named", nil)
}

// nameStates names f's; endless says which loops end has not been asked yet, so that each may be what the program stops at.
func nameStates(tg *emit.Target, f *Func, endless bool) *namer {
	n := &namer{endless: endless, tg: tg, f: f, keptFns: KeptFns(tg, f), zero: map[*Stmt]map[V]bool{}, fx: &Effects{tg: tg, tys: f.Types}, def: map[V]*Stmt{}, up: make([]int32, len(f.Types)+1), hosts: map[int32]bool{}, place: map[string]int32{}, places: map[int32]int32{},
		last: make([]int32, StateOwn), cur: make([]int32, StateOwn), fns: map[V]*Stmt{}, given: map[V]bool{}, flow: map[V][]V{}, lent: map[V][]int32{}, mark: map[of]int32{}, held: map[V]int32{}, names: map[*Stmt][][]V{}, kept: map[V]bool{}, writes: map[*Region][]int32{}}
	f.born = map[V]State{}
	for i := range n.up {
		n.up[i] = int32(i)
	}
	for _, p := range f.Params {
		n.anyones(p)
	}
	n.reach(f.Body, nil, nil)
	for v := range f.Types {
		if tg.Object(f.Types[v]) || core.IsCell(f.Types[v]) {
			n.hosts[n.root(V(v))] = true
		}
	}
	todo := slices.Clone(n.views)
	for _, v := range todo {
		if !n.plain(v) {
			n.hosts[n.root(v)] = true
		}
	}
	for v, ps := range n.lent {
		n.lent[v] = set32(ps)
	}
	if PlantLentIsOwned {
		todo, n.lent = nil, nil
	}
	for len(todo) > 0 { // what is made of a view is of its owners' too
		v := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if PlantWindowNotShared {
			break
		}
		for _, w := range n.flow[v] {
			if more := set32(append(slices.Clone(n.lent[w]), n.lent[v]...)); len(more) > len(n.lent[w]) {
				n.lent[w] = more
				todo = append(todo, w)
			}
		}
	}
	n.holding()
	n.bear(f.Params)
	n.region(f.Body)
	return n
}

// tableKept is a call that keeps the table t with what is its component's, by.
type tableKept struct {
	s     *Stmt
	t, by V
}

// holds says the tables s keeps are held from after it: what it writes in what holds them was there before, unless they were held already.
func (n *namer) holds(s *Stmt, was []int32) {
	for _, vs := range n.names[s] {
		held := false
		for _, v := range vs {
			held = held || n.kept[v]
		}
		for _, v := range vs {
			if p, ok := n.held[v]; ok && !held && n.mark[of{v, p}] == was[p] {
				n.mark[of{v, p}] = n.cur[p]
			}
			n.kept[v] = true
		}
	}
}

// plain is a table that holds no object.
func (n *namer) plain(v V) bool {
	if !n.table(v) {
		return false
	}
	e := n.f.Types[v]
	for x := core.ArrayElem(e); x != ""; x = core.ArrayElem(e) {
		e = x
	}
	return !n.tg.HasMemory(e) && e != "any"
}

// holding gives each table a call keeps, by all its names, the place of what holds it.
func (n *namer) holding() {
	if len(n.keeps) == 0 || PlantHeldUnnamed {
		return
	}
	back := map[V][]V{}
	for a, bs := range n.flow {
		for _, b := range bs {
			back[b] = append(back[b], a)
		}
	}
	made := map[V]bool{}
	n.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			p, ok := n.tg.Prims.Get(s.Name)
			for j, v := range s.Res {
				made[v] = s.Op == OCall && ok && p.Gives(j) || s.Op == ONew || s.Op == OArray && !n.constant(s)
			}
		}
	})
	for _, k := range n.keeps {
		at := n.named(fmt.Sprintf("held %d", n.root(k.by)))
		seen := map[V]bool{}
		for todo := []V{k.t}; len(todo) > 0; {
			v := todo[len(todo)-1]
			todo = todo[:len(todo)-1]
			if seen[v] || !n.plain(v) {
				continue
			}
			seen[v] = true
			n.held[v] = at
			from := slices.ContainsFunc(back[v], n.plain)
			if !from && !made[v] && !PlantKeptTableOwn {
				n.others = append(n.others, v)
			}
			todo = append(append(todo, back[v]...), n.flow[v]...)
		}
		var vs []V
		for v := range seen {
			vs = append(vs, v)
		}
		n.names[k.s] = append(n.names[k.s], vs)
	}
}

// constant is a table of constants, which the compiler may hold once for every run.
func (n *namer) constant(s *Stmt) bool {
	for _, a := range s.Args {
		if d := n.def[a]; d == nil || d.Op != OConst {
			return false
		}
	}
	return true
}

// PlantElementsGiven takes the objects in a table a call gives for new, as the table is (TestAnObjectNamedByWhatMadeItHasItsState).
var PlantElementsGiven bool

// PlantHeldUnnamed names no state of the tables an object keeps (TestAWindowIsAtAState).
var PlantHeldUnnamed bool

// PlantLentIsOwned takes a part of what an object holds for a table of the program's (TestAWindowIsAtAState).
var PlantLentIsOwned bool

// during is no state: what a place is while a call that changes it runs.
const during = -1

// PlantReadWhileChanged takes a call given a part of what it changes to read it before (TestAWindowIsAtAState).
var PlantReadWhileChanged bool

// PlantEndReadsNothing lets a path end whatever was left out on the way (TestAWindowIsAtAState).
var PlantEndReadsNothing bool

// table is a value of memory that is no object: an object is its identity, wherever it was read, and what it holds is its place's.
func (n *namer) table(v V) bool {
	t := n.f.Types[v]
	return n.mem(v) && (strings.HasPrefix(t, "array ") || strings.HasPrefix(t, "map ") || strings.HasPrefix(t, "buffer "))
}

// flows says to is from, or a part of it.
func (n *namer) flows(from, to V) {
	n.meet(from, to)
	if n.table(to) && n.mem(from) {
		n.flow[from] = append(n.flow[from], to)
	}
}

// lentAt is the states the operands vs are at.
func (n *namer) lentAt(vs []V) (ks []State) {
	for _, v := range vs {
		for _, p := range n.lentOf(v) {
			ks = append(ks, State{p, n.mark[of{v, p}]})
		}
	}
	return ks
}

// lentOf is the places a table is a part of, or that hold it. A live buffer has a value for each of its versions, and one name at a time: it is at what it is (W7).
func (n *namer) lentOf(v V) (ps []int32) {
	if v >= 0 && int(v) < len(n.f.Types) && core.IsBuffer(n.f.Types[v]) {
		return nil
	}
	for _, o := range n.lent[v] {
		ps = append(ps, n.placeOf(rootOf(n.up, o)))
	}
	if p, ok := n.held[v]; ok {
		ps = append(ps, p)
	}
	return ps
}

// marks says vs are at the states their places are at here.
func (n *namer) marks(vs []V) {
	for _, v := range vs {
		for _, p := range n.lentOf(v) {
			n.mark[of{v, p}] = n.cur[p]
		}
	}
}

// states is a set of them, in order.
func states(ks []State) []State {
	sort.Slice(ks, func(i, j int) bool { return ks[i].P < ks[j].P || ks[i].P == ks[j].P && ks[i].K < ks[j].K })
	out := ks[:0]
	for i, k := range ks {
		if i == 0 || k != ks[i-1] {
			out = append(out, k)
		}
	}
	return out
}

func rootOf(up []int32, x int32) int32 {
	for up[x] != x {
		up[x] = up[up[x]]
		x = up[x]
	}
	return x
}

func joined(up []int32, a, b int32) {
	a, b = rootOf(up, a), rootOf(up, b)
	if a > b { // H, 0, stays a root
		a, b = b, a
	}
	up[b] = a
}

func (n *namer) root(v V) int32 { return rootOf(n.up, int32(v)+1) }

func (n *namer) mem(v V) bool {
	return v >= 0 && int(v) < len(n.f.Types) && (n.tg.HasMemory(n.f.Types[v]) || n.tg.Object(n.f.Types[v])) // JavaScript's Set is an any
}

// meet says one of a and b may be a part of the other, or the other itself.
func (n *namer) meet(a, b V) {
	if n.mem(a) && n.mem(b) && !n.plain(a) && !n.plain(b) { // a table of numbers or texts holds no way to anything: it has owners
		joined(n.up, int32(a)+1, int32(b)+1)
	}
}

// anyones says others may reach v.
func (n *namer) anyones(v V) {
	if n.mem(v) && !n.plain(v) {
		joined(n.up, 0, int32(v)+1)
	}
}

func (n *namer) meetAll(as, bs []V) {
	for i := range as {
		if i < len(bs) {
			n.flows(as[i], bs[i])
		}
	}
}

// emptyCells puts in of the cells each call of r, no region inside it, is given that hold the zero of their set: made in r, and given to no call before.
func emptyCells(r *Region, of map[*Stmt]map[V]bool) {
	zeros := map[V]bool{}
	for i := range r.Stmts {
		s := &r.Stmts[i]
		switch {
		case s.Op == OCellFresh && !PlantZeroHolds:
			zeros[s.Res[0]] = true
		case s.Op == OCall:
			for _, a := range s.Args {
				if zeros[a] {
					if of[s] == nil {
						of[s] = map[V]bool{}
					}
					of[s][a] = true
				}
				delete(zeros, a)
			}
		case s.Op != OCellGet && (len(s.Sub) > 0 || slices.ContainsFunc(s.Args, func(a V) bool { return zeros[a] })):
			clear(zeros)
		}
	}
}

// reach walks r, whose yield gives out, and whose nearest loop is l.
func (n *namer) reach(r *Region, out []V, l *Stmt) {
	for _, pi := range r.Pis {
		n.flows(pi.Of, pi.V)
	}
	emptyCells(r, n.zero)
	for i := range r.Stmts {
		s := &r.Stmts[i]
		for _, v := range s.Res {
			n.def[v] = s
		}
		switch s.Op {
		case OCall:
			n.call(s)
		case OCellGet: // an object a call left in the cell is an answer of its, and nothing says that it is new
			for _, v := range s.Res {
				if n.flows(s.Args[0], v); !PlantLeftInACellIsNew {
					n.anyones(v)
				}
			}
		case OLoop:
			n.meetAll(s.Args, s.Sub[0].Params)
			n.reach(s.Sub[0], nil, s)
			continue
		case OIf:
			for _, b := range s.Sub {
				n.reach(b, s.Res, l)
			}
			continue
		case OFn:
			if len(s.Res) == 1 {
				n.fns[s.Res[0]] = s
				if n.keptFns[s.Res[0]] && !PlantKeptFnRunsNow { // it runs in any call after, which reaches what it has
					free(s.Sub[0], n.anyones)
				}
			}
			for _, b := range s.Sub {
				for _, p := range b.Params {
					if !PlantGivenIsTheFunctions {
						n.anyones(p) // what the host gives it
					}
				}
				n.reach(b, nil, nil)
			}
			continue
		default:
			if (PlantElementApart || PlantElementUnowned) && s.Op == OIndex && !n.table(s.Res[0]) {
				if PlantElementUnowned {
					n.anyones(s.Res[0])
				}
				break
			}
			if PlantOwnerInATable && len(s.Res) == 1 && n.table(s.Res[0]) && !n.plain(s.Res[0]) {
				break
			}
			for _, a := range append(append([]V(nil), s.Args...), s.Res...) { // what is made of a thing with memory may share it
				for _, b := range s.Res {
					if a != b {
						n.flows(a, b)
					}
				}
			}
			for _, a := range s.Args { // a store: what is put in and where
				n.meet(a, s.Args[0])
			}
		}
		for _, b := range s.Sub {
			n.reach(b, s.Res, l)
		}
	}
	switch r.T {
	case TBranch:
		n.reach(r.Then, out, l)
		n.reach(r.Else, out, l)
	case TYield:
		n.meetAll(r.Args, out)
	case TBreak:
		n.meetAll(r.Args, l.Res)
	case TContinue:
		if !PlantWindowBackEdge {
			n.meetAll(r.Args, l.Sub[0].Params)
		}
	}
}

// PlantObjectOfATable has an object answered to a call given a table alone be the table's, and nobody else's (TestAnObjectsFactOutlivesACallThatCannotReachIt).
var PlantObjectOfATable bool

func (n *namer) call(s *Stmt) {
	if _, _, _, slot := slotLeafOf(s.Name); slot {
		return
	}
	p, ok := n.tg.Prims.Get(s.Name)
	for _, a := range s.Args {
		n.given[a] = true
	}
	first := V(-1) // of what it is given and may keep
	for i, a := range s.Args {
		if !n.mem(a) || p.Left(i) == emit.LeftBack && !PlantGivenBackIsKept || ok && p.Pure {
			continue
		}
		if !(i == 0 && len(p.Names) > 0 && p.Names[0] == "self") && !PlantWindowOwnerKept {
			n.anyones(a)
		}
		if first >= 0 {
			n.meet(first, a)
		}
		first = a
	}
	for j, v := range s.Res {
		if PlantPureNewAnyones && p.Pure && p.Gives(j) || PlantOwnerGraphUnbuilt {
			n.anyones(v)
		}
		if PlantWindowOwnerNew {
			continue
		}
		if PlantPureAnswerShared && p.Pure {
			n.flows(s.Args[0], v)
		}
		if !n.mem(v) || p.Gives(j) && (!n.table(v) || n.plain(v) || PlantElementsGiven) { // of a table of objects the table is given, and what it holds was there before
			continue
		}
		of := false
		for _, a := range s.Args {
			if n.mem(a) {
				n.flows(a, v)
				if !n.plain(a) || n.plain(v) || PlantObjectOfATable { // a table of numbers has no object to hand out
					of = true
				}
			}
		}
		if !of {
			n.anyones(v)
		}
	}
	if ok && p.HostCall() {
		n.keeping(s, p)
	}
	for j, v := range s.Res {
		if n.mem(v) && n.tg.Window(p, j) {
			n.views = append(n.views, v)
			own := false
			for _, a := range s.Args {
				if n.mem(a) && !n.plain(a) {
					n.lent[v] = append(n.lent[v], int32(a)+1)
					own = true
				}
			}
			if !own {
				n.lent[v] = append(n.lent[v], 0)
			}
		}
	}
}

// keeping records the tables of numbers or texts the call keeps with an object it was given or answers.
func (n *namer) keeping(s *Stmt, p emit.Prim) {
	by := V(-1)
	for i, a := range s.Args {
		if n.mem(a) && !n.plain(a) && p.Left(i) != emit.LeftBack {
			by = a
		}
	}
	for j, v := range s.Res {
		if n.mem(v) && !n.plain(v) && !(p.Pure && p.Gives(j)) {
			by = v
		}
	}
	for i, a := range s.Args {
		if _, held := p.Holding[i]; held { // `ensure k ↦ x && x' == x`: the host reads x while k has it and writes none of it, so x is what it was, and that the program writes none is W19's (ADR 0292)
			continue
		}
		if by >= 0 && n.plain(a) && p.Left(i) != emit.LeftBack {
			n.keeps = append(n.keeps, tableKept{s, a, by})
		}
	}
}

func (n *namer) isHeld(p int32) bool {
	for _, q := range n.held {
		if p == q {
			return true
		}
	}
	return false
}

// writesHeld is the places of held tables the call s writes: of what holds a cell it is given, and, a function of the program that has such a call, of all it is given.
func (n *namer) writesHeld(s *Stmt, p emit.Prim) (out []int32) {
	for _, a := range s.Args {
		if n.zero[s][a] { // it writes what the cell held, and not what it leaves there
			continue
		}
		if cell := core.IsCell(n.f.Types[a]) && n.tg.HasMemory(core.CellElem(n.f.Types[a])); cell && !p.Program || p.Program && p.WritesHeld && n.mem(a) && !n.plain(a) {
			if at, ok := n.place[fmt.Sprintf("held %d", n.root(a))]; ok {
				out = append(out, at)
			}
		}
	}
	return out
}

// places are where v's content is, none where it is a table of the program's.
func (n *namer) placesOf(v V) []int32 {
	switch {
	case !n.mem(v):
		return nil
	case n.plain(v):
		return n.lentOf(v)
	}
	if r := n.root(v); r == 0 || n.hosts[r] {
		return []int32{n.placeOf(r)}
	}
	return nil
}

func (n *namer) placeOf(root int32) int32 {
	if root == 0 {
		return StateH
	}
	p, ok := n.places[root]
	if !ok {
		p = n.fresh()
		n.places[root] = p
	}
	return p
}

func (n *namer) fresh() int32 {
	n.last, n.cur = append(n.last, 0), append(n.cur, 0)
	return int32(len(n.last)) - 1
}

func (n *namer) named(k string) int32 {
	p, ok := n.place[k]
	if !ok {
		p = n.fresh()
		n.place[k] = p
	}
	return p
}

// row is the places a statement alone reads and writes, its bodies apart (spec §2).
func (n *namer) row(s *Stmt) (reads, writes []int32) {
	switch s.Op {
	case OLoop:
		if n.endless && !s.Halts {
			reads, writes = append(reads, StateO), append(writes, StateO)
		}
	case ORequire, OAssume: // a claim speaks of each as it is there
		for _, a := range s.Args {
			if !n.plain(a) {
				reads = append(reads, n.placesOf(a)...)
			}
		}
	case OCellGet, OCellSet, OCellRef, OCellFresh, OCall:
		r, w := n.fx.alone(s)
		reads, writes = n.at(r), n.at(w)
		if p, ok := n.tg.Prims.Get(s.Name); ok && s.Op == OCall {
			writes = append(writes, n.writesHeld(s, p)...)
		}
	}
	return reads, writes
}

// at is the places of a footprint (effect.go), by their numbers: the world is what others reach and what is seen outside, and a lock its own.
func (n *namer) at(ps Places) (out []int32) {
	for _, p := range ps {
		switch p.kind {
		case inWorld:
			out = append(out, StateH, StateO)
		case inSlot:
			out = append(out, n.named(fmt.Sprintf("slot %s %d", p.slot, p.leaf)))
		default:
			out = append(out, n.placesOf(p.v)...)
		}
	}
	return out
}

func set32(xs []int32) []int32 {
	sort.Slice(xs, func(i, j int) bool { return xs[i] < xs[j] })
	out := xs[:0]
	for i, x := range xs {
		if i == 0 || x != xs[i-1] {
			out = append(out, x)
		}
	}
	return out
}

// changes is the places running r may change, for whoever goes on after it: nobody does after a path that ends the program. PlantEndFollowed.
func (n *namer) changes(r *Region) []int32 {
	if ws, ok := n.writes[r]; ok {
		return ws
	}
	var ws []int32
	if goesOn(r) {
		if r.T == TBranch {
			ws = append(append(ws, n.changes(r.Then)...), n.changes(r.Else)...)
		}
		for i := range r.Stmts {
			ws = append(ws, n.stmtChanges(&r.Stmts[i])...)
		}
	}
	ws = set32(ws)
	n.writes[r] = ws
	return ws
}

// goesOn is whether a path through r is left.
func goesOn(r *Region) bool {
	if r.T == TBranch {
		return goesOn(r.Then) || goesOn(r.Else)
	}
	return r.T != TUnreachable || PlantEndFollowed
}

// round is the places a path through a loop's body that goes round may change, and whether one does: what is changed on the way out no round finds changed. PlantWayOutIsARound.
func (n *namer) round(r *Region) (ws []int32, goes bool) {
	switch r.T {
	case TContinue:
		goes = true
	case TBranch:
		a, inA := n.round(r.Then)
		b, inB := n.round(r.Else)
		ws, goes = append(a, b...), inA || inB
	default:
		goes = PlantWayOutIsARound
	}
	if !goes {
		return nil, false
	}
	for i := range r.Stmts {
		ws = append(ws, n.stmtChanges(&r.Stmts[i])...)
	}
	return ws, true
}

// PlantWayOutIsARound has a loop's rounds begin after what only the way out of it changes (TestAWindowIsAtAState).
var PlantWayOutIsARound bool

// PlantRuleIsOnce has a table's rule done once, so that no entry sees what the ones before it changed (TestAnObjectsFactOutlivesACallThatCannotReachIt).
var PlantRuleIsOnce bool

func (n *namer) stmtChanges(s *Stmt) []int32 {
	if s.Op == OFn { // the call's it is given to
		return nil
	}
	_, ws := n.row(s)
	for _, b := range s.Sub {
		ws = append(ws, n.changes(b)...)
	}
	for _, b := range n.bodies(s) {
		ws = append(ws, n.changes(b)...)
	}
	return set32(ws)
}

// bodies are those of the functions a call is given.
func (n *namer) bodies(s *Stmt) (out []*Region) {
	if s.Op == OCall {
		for _, a := range s.Args {
			if fn := n.fns[a]; fn != nil {
				out = append(out, fn.Sub...)
			}
		}
	}
	return out
}

func (n *namer) make(ps []int32) (ks []State) {
	for _, p := range ps {
		n.last[p]++
		ks = append(ks, State{p, n.last[p]})
	}
	return ks
}

func (n *namer) goes(ks []State) {
	for _, k := range ks {
		n.cur[k.P] = k.K
	}
}

// within names a body that begins at in.
func (n *namer) within(b *Region, in []State) {
	was := append([]int32(nil), n.cur...)
	n.goes(in)
	n.region(b)
	copy(n.cur, was) // what is numbered since is at its first state there
	for p := len(was); p < len(n.cur); p++ {
		n.cur[p] = 0
	}
}

// bear says what the places of vs are at here, where they are first had.
func (n *namer) bear(vs []V) {
	for _, v := range vs {
		if n.mem(v) && !n.plain(v) {
			for _, p := range n.placesOf(v) {
				n.f.born[v] = State{p, n.cur[p]}
			}
		}
	}
}

func (n *namer) region(r *Region) {
	n.marks(r.Params)
	n.bear(r.Params)
	for _, pi := range r.Pis {
		for _, p := range n.lentOf(pi.V) {
			if n.mark[of{pi.V, p}] = n.mark[of{pi.Of, p}]; PlantPiForgetsItsWindow {
				n.mark[of{pi.V, p}] = n.cur[p]
			}
		}
	}
	for i := range r.Stmts {
		n.stmt(&r.Stmts[i])
	}
	r.At = n.lentAt(r.Args)
	if r.T != TBranch && r.T != TUnreachable && !PlantEndReadsNothing { // whoever goes on from here sees what was done
		r.At = append(r.At, State{StateH, n.cur[StateH]}, State{StateO, n.cur[StateO]})
	}
	if r == n.f.Body && r.T != TUnreachable {
		for _, v := range n.others { // by what keeps it: of what else it is a part, its own reads ask
			if p, ok := n.held[v]; ok && !PlantOthersWindowRead {
				r.At = append(r.At, State{p, n.mark[of{v, p}]})
			} else {
				r.At = append(r.At, n.lentAt([]V{v})...)
			}
		}
	}
	r.At = states(r.At)
	if r.T == TBranch {
		n.within(r.Then, nil)
		n.within(r.Else, nil)
	}
}

func (n *namer) stmt(s *Stmt) {
	s.At, s.To, s.In = nil, nil, nil
	reads, _ := n.row(s)
	writes := n.stmtChanges(s)
	for _, p := range set32(append([]int32(nil), reads...)) {
		s.At = append(s.At, State{p, n.cur[p]})
	}
	if s.Op != OLen { // a window's length is its own, and reads nothing of what it shows
		lent := n.lentAt(s.Args)
		if len(n.names[s]) > 0 { // its own keeping is after its own writes
			lent = slices.DeleteFunc(lent, func(k State) bool { return n.isHeld(k.P) && k.K == n.cur[k.P] })
		}
		if s.Op == OCall && !PlantReadWhileChanged {
			for i := range lent { // what a call changes while it reads it is read at no one state
				if slices.Contains(writes, lent[i].P) {
					lent[i].K = during
				}
			}
		}
		s.At = states(append(s.At, lent...))
	}
	switch s.Op {
	case OFn:
		if len(s.Res) == 1 && n.given[s.Res[0]] {
			return // its call names it
		}
		s.In = n.make(n.changes(s.Sub[0]))
		for _, b := range s.Sub {
			n.within(b, s.In)
		}
		return
	case OLoop:
		round, _ := n.round(s.Sub[0])
		s.In = n.make(set32(round))
	case OTabulate: // a rule's entries are its rounds
		if !PlantRuleIsOnce {
			s.In = n.make(n.changes(s.Sub[0]))
		}
	}
	for _, b := range s.Sub {
		n.within(b, s.In)
	}
	if s.Op == OCall {
		for _, a := range s.Args {
			if fn := n.fns[a]; fn != nil {
				fn.In = n.make(writes)
				for _, b := range fn.Sub {
					n.within(b, fn.In)
				}
			}
		}
	}
	s.To = n.make(writes)
	was := n.cur
	if len(n.names[s]) > 0 {
		was = slices.Clone(n.cur)
	}
	n.goes(s.To)
	n.holds(s, was)
	n.bear(s.Res)
	n.marks(s.Res)
}

// PlantKeptFnRunsNow has a function the host keeps run in the call it is given to and in no other, as before (TestWhatAKeptFunctionWritesEndsAWindow).
var PlantKeptFnRunsNow bool

// PlantZeroHolds has the first call given a fresh cell write what it leaves there (TestAnObjectsFactOutlivesACallThatCannotReachIt).
var PlantZeroHolds bool

// PlantOthersWindowRead reads a table others may have, at the function's end, in the host's memory too that it is a window on (TestAnObjectsFactOutlivesACallThatCannotReachIt).
var PlantOthersWindowRead bool
