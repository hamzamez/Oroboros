package ir

import (
	"os"
	"sort"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// THE STATES ARE NAMED (spec/states.md §6): the evaluator's last act on a function, before any pass moves a statement. What may reach what is found first and over the whole function, a union of the values one of which may be a part of another;
// then one walk in the program's order gives each statement the states it reads and makes. It asks none of the rules it is to replace.

// StatesOn has every function's states named, and the order of what the passes leave of it checked by them; ORO_STATES sets it (spec §7).
var StatesOn = os.Getenv("ORO_STATES") != ""

type namer struct {
	tg     *emit.Target
	f      *Func
	up     []int32          // union-find over the values and, first, H
	hosts  map[int32]bool   // the roots one of whose values is the host's, whose content changes
	place  map[string]int32 // each other place's number, by its slot and leaf
	places map[int32]int32  // a root's
	last   []int32          // the last state made of each place
	cur    []int32          // and what each is at
	fns    map[V]*Stmt
	given  map[V]bool // to a call
	views  []V        // what a call answers of an object's memory
	writes map[*Region][]int32
}

// nameStates names f's.
func nameStates(tg *emit.Target, f *Func) {
	n := &namer{tg: tg, f: f, up: make([]int32, len(f.Types)+1), hosts: map[int32]bool{}, place: map[string]int32{}, places: map[int32]int32{},
		last: make([]int32, StateOwn), cur: make([]int32, StateOwn), fns: map[V]*Stmt{}, given: map[V]bool{}, writes: map[*Region][]int32{}}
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
	for _, v := range n.views {
		n.hosts[n.root(v)] = true
	}
	n.region(f.Body)
}

func (n *namer) find(x int32) int32 {
	for n.up[x] != x {
		n.up[x] = n.up[n.up[x]]
		x = n.up[x]
	}
	return x
}

func (n *namer) root(v V) int32 { return n.find(int32(v) + 1) }

func (n *namer) mem(v V) bool {
	return v >= 0 && int(v) < len(n.f.Types) && n.tg.HasMemory(n.f.Types[v])
}

// meet says one of a and b may be a part of the other, or the other itself.
func (n *namer) meet(a, b V) {
	if n.mem(a) && n.mem(b) {
		n.union(int32(a)+1, int32(b)+1)
	}
}

func (n *namer) union(a, b int32) {
	a, b = n.find(a), n.find(b)
	if a > b { // H, 0, stays a root
		a, b = b, a
	}
	n.up[b] = a
}

// anyones says others may reach v.
func (n *namer) anyones(v V) {
	if n.mem(v) {
		n.union(0, int32(v)+1)
	}
}

func (n *namer) meetAll(as, bs []V) {
	for i := range as {
		if i < len(bs) {
			n.meet(as[i], bs[i])
		}
	}
}

// reach walks r, whose yield gives out, and whose nearest loop is l.
func (n *namer) reach(r *Region, out []V, l *Stmt) {
	for _, pi := range r.Pis {
		n.meet(pi.Of, pi.V)
	}
	for i := range r.Stmts {
		s := &r.Stmts[i]
		switch s.Op {
		case OCall:
			n.call(s)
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
			}
			for _, b := range s.Sub {
				for _, p := range b.Params {
					n.anyones(p) // what the host gives it
				}
				n.reach(b, nil, nil)
			}
			continue
		default:
			for _, a := range append(append([]V(nil), s.Args...), s.Res...) { // what is made of a thing with memory may share it
				for _, b := range s.Res {
					n.meet(a, b)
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
		n.meetAll(r.Args, l.Sub[0].Params)
	}
}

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
		if !n.mem(a) || !p.Lent(i).Keeps || ok && p.Pure {
			continue
		}
		if !(i == 0 && len(p.Names) > 0 && p.Names[0] == "self") {
			n.anyones(a)
		}
		if first >= 0 {
			n.meet(first, a)
		}
		first = a
	}
	for j, v := range s.Res {
		if !n.mem(v) || p.Gives(j) {
			continue
		}
		of := false
		for _, a := range s.Args {
			if n.mem(a) {
				n.meet(a, v)
				of = true
			}
		}
		if !of {
			n.anyones(v)
		}
	}
	for j, v := range s.Res {
		if n.mem(v) && n.tg.Window(p, j) {
			n.views = append(n.views, v)
		}
	}
}

// at is the place v's content is, and whether it has one.
func (n *namer) at(v V) (int32, bool) {
	if !n.mem(v) {
		return 0, false
	}
	r := n.root(v)
	if r == 0 {
		return StateH, true
	}
	if !n.hosts[r] {
		return 0, false
	}
	p, ok := n.places[r]
	if !ok {
		p = n.fresh()
		n.places[r] = p
	}
	return p, true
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
	of := func(v V, to *[]int32) {
		if p, ok := n.at(v); ok {
			*to = append(*to, p)
		}
	}
	switch s.Op {
	case OCellGet:
		of(s.Args[0], &reads)
	case OCellSet:
		of(s.Args[0], &writes)
	case OCellRef, OCellFresh:
		of(s.Res[0], &writes)
	case OCall:
		if name, _, op, slot := slotLeafOf(s.Name); slot {
			switch op {
			case "get":
				reads = append(reads, n.named(s.Name))
			case "set":
				writes = append(writes, n.named(s.Name[:len(s.Name)-len("set")]+"get"))
			default:
				writes = append(writes, n.named(name))
				reads = writes
			}
			return reads, writes
		}
		p, ok := n.tg.Prims.Get(s.Name)
		pure := ok && p.Pure
		for i, a := range s.Args {
			cell := i < len(p.Args) && core.IsCell(p.Args[i])
			of(a, &reads)
			if !pure && p.Lent(i).Writes || cell && p.Lent(i).Writes {
				of(a, &writes)
			}
		}
		if !pure {
			writes = append(writes, StateH, StateO)
			reads = append(reads, StateH, StateO)
		}
	}
	return reads, writes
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

// changes is the places running r may change.
func (n *namer) changes(r *Region) []int32 {
	if ws, ok := n.writes[r]; ok {
		return ws
	}
	var ws []int32
	for i := range r.Stmts {
		ws = append(ws, n.stmtChanges(&r.Stmts[i])...)
	}
	if r.T == TBranch {
		ws = append(append(ws, n.changes(r.Then)...), n.changes(r.Else)...)
	}
	ws = set32(ws)
	n.writes[r] = ws
	return ws
}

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

func (n *namer) region(r *Region) {
	for i := range r.Stmts {
		n.stmt(&r.Stmts[i])
	}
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
		s.In = n.make(writes)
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
	n.goes(s.To)
}
