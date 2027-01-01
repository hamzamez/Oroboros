package ir

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// WHAT THE COMPILER ENDS (ADR 0292, `implicit`; emit/implicit.go has the declarations). A kind K of a host's objects may have a map that ends a value, K → I, and one that has it twice, K → K ⊗ K. The program then says neither, and this pass writes them:
//
//	drop  where a value that the function has is live before a point and dead after it, on that path: after its last use, or as an arm is entered that does not use it
//	dup   where a value is given away and is used after, or was the function's to look at and not its own
//
// GIVEN AWAY is what a permission does: to a call that takes it, `where p ↦ _`, to what a choice or a loop's round makes of it, to a cell of the program's state, and to the function's caller. So each value has one owner at each point, and what it is on each path is the resources of separation logic: {p ↦ v} S {p ↦ v}
// for a use, {p ↦ v} S {emp} for a gift, and at the end of each path emp.
//
// WHERE is a part of what it means (ADR 0292, settled 1): at the last use, and no later. A table's release (release.go, W11) may be later, at the end of the region a table is made in, for nobody can tell; so its ownership is this one's and its places are not, and these are written before any other pass looks, as calls that are not pure and which none may move.
//
// A value that may be none, NULL, is asked first, `if p == NULL { } else { End(p) }`, but where the path knows it.
//
// THE CHECK IS W19's (taken.go), which reads what this wrote as it reads a program's own endings: given up once on every path and read by nothing after. A mistake here is a refusal there. The program may write the ending itself, and that call is then the last use; what it reads after is W19's to refuse.

// EndImplicit writes them, before the function's states are named.
func EndImplicit(tg *emit.Target, f *Func) error {
	ends := tg.Implicit()
	if ends == nil || PlantNothingEnded || !slices.ContainsFunc(f.Types, func(k string) bool { return ends[k].Drop != "" }) {
		return nil
	}
	c := &ender{tg: tg, f: f, ends: ends, w: whereItGoes(tg, f), alias: map[V]V{}, in: map[V][]V{}, at: map[V]loc{}, owned: map[V]bool{}, null: map[V]bool{}, parts: map[V][]V{}, puts: map[*Region][]ending{}}
	c.region(f.Body, nil, nil)
	c.own()
	for _, v := range c.order {
		if c.owned[v] {
			c.is, c.near = c.names(v)
			c.walk(c.at[v].r, c.at[v].i, lives{}, v, 0)
		}
	}
	// what the function has only to look at, and gives away
	for _, m := range c.gifts {
		if r := c.root(m.v); c.kind(r) && !c.owned[r] && m.to != nil && !c.none(r) && c.takes(m) && !(len(m.to) == 0 && c.ofACell(r, 0)) {
			c.dup(m, r, 0)
		}
	}
	if c.err != nil {
		return c.err
	}
	c.write()
	return nil
}

// PlantNothingEnded writes no ending (TestAKindEndsItself).
var PlantNothingEnded bool

// PlantEndedLate ends a value where the region it is made in ends, as a table's release may, and PlantEndedInOneArm leaves out the arm that does not use it (TestAKindEndsItself).
var PlantEndedLate, PlantEndedInOneArm bool

// PlantHeldForgotten ends an object where it is last used itself, whatever holds it (TestAnObjectIsHeldUntilItsHolderEnds).
var PlantHeldForgotten bool

// PlantNoSecondOwner gives away what is used after with no second owner made (TestAKindIsHadTwice).
var PlantNoSecondOwner bool

type ender struct {
	tg    *emit.Target
	f     *Func
	w     *goesTo
	ends  map[string]emit.Ends
	alias map[V]V   // a π or a `the` to what it renames
	in    map[V][]V // what a choice or a loop makes, of what
	at    map[V]loc // where a value is first had, just after it is made
	order []V
	owned map[V]bool
	null  map[V]bool // it may be NULL
	parts map[V][]V  // what is made of a value and may be a part of it
	gifts []gift
	is    map[V]bool // the names of the value being walked
	near  map[V]bool // and of its parts
	puts  map[*Region][]ending
	where []*Region // the regions written in, in the order they were met
	err   error
}

// gift is a value given away by argument k of a statement, or by the end of a region, to `to`, nil where it is a call that takes it.
type gift struct {
	r  *Region
	i  int // the statement, or len(Stmts) for the end
	k  int
	v  V
	to []V // what it becomes, for a join
}

// ending is a call to be written before statement i of a region: an ending of v, or a second owner of it in the place of an operand.
type ending struct {
	i    int
	v    V
	dup  bool
	k    int
	null int8
	seq  int
}

func (c *ender) kind(v V) bool { return v >= 0 && c.ends[c.f.Types[v]].Drop != "" }

func (c *ender) root(v V) V {
	for {
		u, ok := c.alias[v]
		if !ok {
			return v
		}
		v = u
	}
}

// region reads r: brk and cont are what a loop's exits and rounds give their values to.
func (c *ender) region(r *Region, yields, conts []V) {
	for _, p := range r.Pis {
		c.alias[p.V] = p.Of
	}
	give := func(i int, vs, to []V) {
		for k, v := range vs {
			if k >= len(to) || !c.kind(v) {
				continue
			}
			c.in[to[k]] = append(c.in[to[k]], v)
			c.gifts = append(c.gifts, gift{r, i, k, v, []V{to[k]}})
		}
		for k, v := range vs {
			if k < len(to) && !c.kind(v) {
				c.parts[v] = append(c.parts[v], to[k])
			}
		}
	}
	for i := range r.Stmts {
		s := &r.Stmts[i]
		for _, v := range s.Res {
			if c.kind(v) {
				c.at[v] = loc{r, i + 1}
				c.order = append(c.order, v)
			}
		}
		switch s.Op {
		case OThe:
			c.alias[s.Res[0]] = s.Args[0]
			continue
		case OIf:
			for _, b := range s.Sub {
				c.region(b, s.Res, nil)
			}
			continue
		case OLoop:
			b := s.Sub[0]
			give(i, s.Args, b.Params)
			for _, v := range b.Params {
				if c.kind(v) {
					c.at[v] = loc{b, 0}
					c.order = append(c.order, v)
				}
			}
			c.region(b, s.Res, b.Params)
			continue
		case OCall:
			p, _ := c.tg.Prims.Get(s.Name)
			if _, op := leafAt(s); op == "set" && c.kind(leafValue(s)) {
				c.gifts = append(c.gifts, gift{r: r, i: i, k: len(s.Args) - 1, v: leafValue(s), to: []V{}})
			}
			for k, a := range s.Args {
				if p.Takes[k] && c.kind(a) {
					c.gifts = append(c.gifts, gift{r: r, i: i, k: k, v: a})
				}
			}
			for j, v := range s.Res {
				if c.kind(v) && p.Tells() {
					c.owned[v] = p.Gives(j)
					c.null[v] = p.Niche != "" || p.Program || strings.HasPrefix(s.Name, "#raw:")
				}
			}
		}
		c.made(s)
		for _, b := range s.Sub {
			for _, v := range b.Params {
				if c.kind(v) {
					c.at[v] = loc{b, 0}
					c.order = append(c.order, v)
				}
			}
			c.region(b, nil, nil)
		}
	}
	switch r.T {
	case TYield, TBreak:
		give(len(r.Stmts), r.Args, yields)
	case TContinue:
		give(len(r.Stmts), r.Args, conts)
	case TBranch:
		c.region(r.Then, yields, conts)
		c.region(r.Else, yields, conts)
	}
}

// made records what a statement's answers may be a part of, as W19 has it (takenCtx.makes).
func (c *ender) made(s *Stmt) {
	if s.Op == ORequire || s.Op == OAssume {
		return
	}
	p, ok := c.tg.Prims.Get(s.Name)
	host := s.Op == OCall && ok && p.HostCall()
	for k, a := range s.Args {
		for j, v := range s.Res {
			if at, ok := p.Holding[k]; s.Op == OCall && ok && (at < 0 || at == j) && !PlantHeldForgotten { // v holds a, which is live while v is, and is ended after it
				c.parts[a] = append(c.parts[a], v)
				continue
			}
			if host && p.Left(k) == emit.LeftBack && !strings.HasPrefix(c.f.Types[v], "array ") || host && p.Gives(j) || !c.w.mem(v) {
				continue
			}
			c.parts[a] = append(c.parts[a], v)
		}
	}
}

// own is the least fixed point of what the function has: what a call gives, and what a choice or a loop makes of any of it.
func (c *ender) own() {
	for more := true; more; {
		more = false
		for j, vs := range c.in {
			for _, v := range vs {
				r := c.root(v)
				if c.owned[r] && !c.owned[j] {
					c.owned[j], more = true, true
				}
				if (c.null[r] || c.none(r)) && !c.null[j] {
					c.null[j], more = true, true
				}
			}
		}
	}
}

// none is a value that is the one that says none.
func (c *ender) none(v V) bool {
	s := c.w.def[v]
	return s != nil && (s.Op == OZero || s.Op == OCall && strings.HasPrefix(s.Name, "#null:"))
}

// ofACell is a value read out of the program's state, or none: put back, it is the cell's still, and in another cell W19's to refuse.
func (c *ender) ofACell(v V, depth int) bool {
	v = c.root(v)
	if vs := c.in[v]; len(vs) > 0 && depth < 8 {
		return !slices.ContainsFunc(vs, func(u V) bool { return !c.ofACell(u, depth+1) })
	}
	if c.none(v) {
		return true
	}
	s := c.w.def[v]
	if s == nil {
		return false
	}
	_, op := leafAt(s)
	return op == "get"
}

// names are v's, and those of what may be a part of it.
func (c *ender) names(v V) (is, near map[V]bool) {
	is, near = map[V]bool{v: true}, map[V]bool{v: true}
	for more := true; more; {
		more = false
		add := func(m map[V]bool, a, b V) {
			if m[a] && !m[b] {
				m[b], more = true, true
			}
		}
		for b, a := range c.alias {
			add(is, a, b)
			add(near, a, b)
		}
		for a, bs := range c.parts {
			for _, b := range bs {
				add(near, a, b)
			}
		}
		for b, as := range c.in { // what a choice makes of a part, or of what holds v, may be it; what one makes of v itself has v, and is a value of its own
			for _, a := range as {
				if !is[a] && !PlantHeldForgotten {
					add(near, a, b)
				}
			}
		}
	}
	return is, near
}

// lives is what is live where a region ends, by the way it does.
type lives struct{ yield, brk, cont bool }

func (c *ender) uses(r *Region, i int) bool {
	s := &r.Stmts[i]
	if s.Op == ORequire || s.Op == OAssume { // a claim runs nothing
		return false
	}
	if slices.ContainsFunc(s.Args, func(v V) bool { return c.near[v] }) {
		return true
	}
	return slices.ContainsFunc(s.Sub, func(b *Region) bool { return c.live(b, 0, lives{}) })
}

// live is whether the value is used from statement i of r on, on some path, or as it ends.
func (c *ender) live(r *Region, i int, ex lives) bool {
	for ; i < len(r.Stmts); i++ {
		if c.uses(r, i) {
			return true
		}
	}
	if slices.ContainsFunc(r.Args, func(v V) bool { return c.near[v] }) {
		return true
	}
	switch r.T {
	case TYield:
		return ex.yield
	case TBreak:
		return ex.brk
	case TContinue:
		return ex.cont
	case TBranch:
		return c.near[r.Cond] || c.live(r.Then, 0, ex) || c.live(r.Else, 0, ex)
	}
	return false
}

// takes is whether a gift is of a value to an owner: to a call that takes it, and to what is owned.
func (c *ender) takes(m gift) bool {
	return len(m.to) == 0 || c.owned[m.to[0]]
}

// walk follows the value from statement i of r, where the function has it: it is ended where it is dead, had twice where it is given away and is live after. null is what the path knows of it.
func (c *ender) walk(r *Region, i int, ex lives, v V, null int8) {
	for ; ; i++ {
		if !c.live(r, i, ex) {
			if PlantEndedLate && r.T == TYield {
				i = len(r.Stmts)
			}
			if !(i == 0 && c.stops(r)) {
				c.put(r, ending{i: i, v: v, null: null})
			}
			return
		}
		if i == len(r.Stmts) {
			break
		}
		s := &r.Stmts[i]
		after := c.live(r, i+1, ex)
		again := after || s.Op == OLoop && c.live(s.Sub[0], 0, lives{}) // given to a loop's first round, and read in the rounds by its own name
		given := 0
		for _, m := range c.gifts {
			if m.r != r || m.i != i || !c.is[m.v] || !c.takes(m) {
				continue
			}
			ends := s.Op == OCall && s.Name == c.ends[c.f.Types[v]].Drop
			if given++; !ends && (again || given > 1) { // the program's own ending is the last use, and what is read after it W19 refuses
				c.dup(m, v, null)
				given--
			}
		}
		if given > 0 {
			return
		}
		switch s.Op {
		case OIf:
			for k, b := range s.Sub {
				if !after && !c.live(b, 0, lives{}) && PlantEndedInOneArm {
					continue
				}
				c.walk(b, 0, lives{yield: after}, v, c.knows(r, i, s.Args[0], k == 0, null))
			}
			if !after {
				return
			}
		case OLoop:
			if c.live(s.Sub[0], 0, lives{}) {
				c.walk(s.Sub[0], 0, lives{brk: after, cont: true}, v, null)
				if !after {
					return
				}
			}
		}
	}
	// where r ends
	given, live := 0, r.T == TYield && ex.yield || r.T == TBreak && ex.brk || r.T == TContinue && ex.cont
	if r.T == TBranch {
		c.walk(r.Then, 0, ex, v, c.knows(r, len(r.Stmts), r.Cond, true, null))
		c.walk(r.Else, 0, ex, v, c.knows(r, len(r.Stmts), r.Cond, false, null))
		return
	}
	for _, m := range c.gifts {
		if m.r == r && m.i == len(r.Stmts) && c.is[m.v] && c.takes(m) {
			if given++; live || given > 1 {
				c.dup(m, v, null)
			}
		}
	}
}

// stops is an arm that only stops the program, a trap's or an `abandon`'s, and no program's end (ADR 0302): nothing is ended there, as no table is released. A path that comes to no end after doing more, a windows program's `main`, which leaves by ExitProcess, ends what it has at its last use as any other.
func (c *ender) stops(r *Region) bool {
	return r.T == TUnreachable && !c.w.endsWell(r) && !slices.ContainsFunc(r.Stmts[:max(0, len(r.Stmts)-1)], func(s Stmt) bool {
		p, _ := c.tg.Prims.Get(s.Name)
		return s.Op == OCall && !p.Pure || len(s.Sub) > 0
	})
}

// knows is what a choice on the truth t, taken or not, says of the value: whether it is none.
func (c *ender) knows(r *Region, i int, t V, taken bool, null int8) int8 {
	s := c.w.def[t]
	for ; s != nil && s.Op == ONot; s = c.w.def[s.Args[0]] {
		taken = !taken
	}
	if s == nil || s.Op != OCall || !isNull(s.Name) || !c.is[s.Args[0]] {
		return null
	}
	if taken {
		return isNone
	}
	return isSome
}

func (c *ender) put(r *Region, p ending) {
	if p.null == isNone {
		return
	}
	if p.null == 0 && !c.null[c.root(p.v)] {
		p.null = isSome
	}
	if p.seq = len(c.puts[r]); p.seq == 0 {
		c.where = append(c.where, r)
	}
	c.puts[r] = append(c.puts[r], p)
}

// dup has v twice for a gift m of it.
func (c *ender) dup(m gift, v V, null int8) {
	if PlantNoSecondOwner {
		return
	}
	k := c.f.Types[v]
	if c.ends[k].Dup == "" {
		if c.err == nil {
			how := "a choice or a loop's round gives it on"
			if m.i < len(m.r.Stmts) && m.r.Stmts[m.i].Op == OCall {
				how = callText(&m.r.Stmts[m.i]) + " takes it"
			}
			c.err = fmt.Errorf("a %s has one owner, for nothing says how one is had twice, `(p) (q) implicit ensure q == p && q ↦ _`: %s, and it is used after that or is another's (ADR 0292)", core.ShowSet(k), how)
		}
		return
	}
	c.put(m.r, ending{i: m.i, v: m.v, dup: true, k: m.k, null: null})
}

// write puts the calls in their places, the last made ended first where several end at one.
func (c *ender) write() {
	fresh := func(ty string) V {
		v := V(len(c.f.Types))
		c.f.Types = append(c.f.Types, ty)
		return v
	}
	for _, r := range c.where {
		ps := c.puts[r]
		slices.SortStableFunc(ps, func(a, b ending) int {
			if a.i != b.i {
				return a.i - b.i
			}
			if a.dup != b.dup { // what is had twice is had before the statement, and what ends there ended before it
				return map[bool]int{false: -1, true: 1}[a.dup]
			}
			return b.seq - a.seq
		})
		var out []Stmt
		at := 0
		for _, p := range ps {
			out = append(out, r.Stmts[at:p.i]...)
			at = p.i
			k := c.f.Types[p.v]
			name, res := c.ends[k].Drop, []V{fresh("int")} // a call that answers (), as the evaluator writes one
			if p.dup {
				name, res = c.ends[k].Dup, []V{fresh(k)}
			}
			st := Stmt{Op: OCall, Name: name, Args: []V{p.v}, Res: res}
			if p.null != isSome {
				t := fresh("bool")
				out = append(out, Stmt{Op: OCall, Name: core.IsNullName(k), Args: []V{p.v}, Res: []V{t}})
				none, some := &Region{T: TYield}, &Region{Stmts: []Stmt{st}, T: TYield}
				iff := Stmt{Op: OIf, Args: []V{t}, Sub: []*Region{none, some}}
				if p.dup {
					none.Args, some.Args = []V{p.v}, []V{res[0]}
					iff.Res = []V{fresh(k)}
					res = iff.Res
				}
				st = iff
			}
			out = append(out, st)
			if p.dup {
				if p.i < len(r.Stmts) {
					r.Stmts[p.i].Args = slices.Clone(r.Stmts[p.i].Args)
					r.Stmts[p.i].Args[p.k] = res[0]
				} else {
					r.Args = slices.Clone(r.Args)
					r.Args[p.k] = res[0]
				}
			}
		}
		r.Stmts = append(out, r.Stmts[at:]...)
	}
}
