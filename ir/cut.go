package ir

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// A PROCESS IS CUT AT THE PLACES IT CAN STOP (lowering-research §2). An ENTRY is its beginning, each `receive`, the head of each loop that holds one, and what follows each `if` or loop that holds one. Between two entries is a piece, code with no
// `receive` in it, every statement of the process in exactly one; it ends by going to an entry, by stopping at one, or by the process's end. So a process of R receives and K constructs that hold one has at most 1 + R + 2K pieces, and no code is
// written twice, where the rest of the program from each `receive` would be written once for each loop around it.

type entryKind uint8

const (
	begins   entryKind = iota
	receives           // stopped at, with a message its scheduler took
	goes               // gone to within a step
)

type entry struct {
	code  int // its number in the program, from 1
	kind  entryKind
	of    *procUnit
	took  []V    // a receive's results
	call  string // and its operation, whose primitive says how a message is held
	woken bool   // stopped at for a time: it takes the clock's message, and no other
	body  *Region
	need  map[V]bool // the names of the process read in it or after it, that it does not make
}

type jumpKind uint8

const (
	goTo   jumpKind = iota
	stopAt          // at a `receive`, until a message comes
	passes          // the message is left as it was
	ends
	crashes
)

// jump is how a piece ends: set says what each name of the entry gone to is, where it is not itself.
type jump struct {
	how  jumpKind
	to   *entry
	set  map[V]V
	args []V // ends: the process's answer
}

// procUnit is one process's function.
type procUnit struct {
	name    string
	f       *Func
	begin   *entry
	entries []*entry
	slot    map[V]int // of each name that crosses an entry, its place among those of its class
	passes  bool      // it may leave a message
}

// cutter cuts a program's processes, their values numbered together.
type cutter struct {
	f     *Func // the one function they become
	main  string
	jumps map[*Region]*jump
	ren   names
	again map[V]Stmt // what is made again where it is read, rather than kept: a constant, the process's own address
	err   error
}

func opOf(s *Stmt) (name, of string) {
	if s.Op != OCall || !strings.HasPrefix(s.Name, "#") {
		return "", ""
	}
	name, of, _ = strings.Cut(s.Name, ":")
	return name, of
}

// stops says that a statement holds a place a piece ends at: a `receive`, a message left, and a crash, which is a jump out of the process and no exception (lowering-research §5). main's crash is the program's own.
func (c *cutter) stops(u *procUnit, s *Stmt) bool {
	switch n, _ := opOf(s); n {
	case core.ReceiveName, core.PassName, core.WaitName:
		return true
	}
	if s.Op == OCall && s.Name == "abandon" {
		return u.name != c.main
	}
	found := false
	for _, sub := range s.Sub {
		(&Func{Body: sub}).Walk(func(r *Region) {
			for i := range r.Stmts {
				if len(r.Stmts[i].Sub) == 0 && c.stops(u, &r.Stmts[i]) {
					found = true
				}
			}
		})
	}
	return found
}

type leaving struct{ yield, brk, cont func([]V) *jump }

func (c *cutter) entry(u *procUnit, k entryKind) *entry {
	e := &entry{kind: k, of: u}
	u.entries = append(u.entries, e)
	return e
}

func (c *cutter) to(e *entry, params []V) func([]V) *jump {
	return func(args []V) *jump {
		set := map[V]V{}
		for i, p := range params {
			set[p] = args[i]
		}
		return &jump{how: goTo, to: e, set: set}
	}
}

func (c *cutter) end(j *jump) *Region {
	r := &Region{T: TUnreachable}
	c.jumps[r] = j
	return r
}

// rest is the piece that begins at r's statement i, what follows r given by k.
func (c *cutter) rest(u *procUnit, r *Region, i int, k leaving) *Region {
	out := &Region{}
	if i == 0 {
		for _, p := range r.Pis { // a guard's other name for a value: the guard may be another piece's
			c.ren[p.V] = p.Of
		}
	}
	leave := func(j *jump) *Region { out.T = TUnreachable; c.jumps[out] = j; return out }
	for ; i < len(r.Stmts); i++ {
		s := &r.Stmts[i]
		if !c.stops(u, s) {
			out.Stmts = append(out.Stmts, *s)
			continue
		}
		name, _ := opOf(s)
		switch {
		case name == core.ReceiveName:
			e := c.entry(u, receives)
			e.took, e.call = s.Res, s.Name
			e.body = c.rest(u, r, i+1, k)
			return leave(&jump{how: stopAt, to: e})
		case name == core.WaitName:
			out.Stmts = append(out.Stmts, *s) // the time asked for, said to the clock
			e := c.entry(u, receives)
			e.woken, u.passes = true, true
			e.body = c.rest(u, r, i+1, k)
			return leave(&jump{how: stopAt, to: e})
		case name == core.PassName:
			u.passes = true
			return leave(&jump{how: passes})
		case s.Op == OCall:
			return leave(&jump{how: crashes})
		case s.Op == OIf:
			e := c.entry(u, goes)
			e.body = c.rest(u, r, i+1, k)
			in := leaving{yield: c.to(e, s.Res), brk: k.brk, cont: k.cont}
			out.T, out.Cond = TBranch, s.Args[0]
			out.Then, out.Else = c.rest(u, s.Sub[0], 0, in), c.rest(u, s.Sub[1], 0, in)
			return out
		case s.Op == OLoop:
			after := c.entry(u, goes)
			after.body = c.rest(u, r, i+1, k)
			head := c.entry(u, goes)
			in := s.Sub[0]
			back := c.to(head, in.Params)
			head.body = c.rest(u, in, 0, leaving{brk: c.to(after, s.Res), cont: back})
			return leave(back(s.Args))
		default:
			if c.err == nil {
				c.err = fmt.Errorf("%s: a `receive`, or a crash of the process, stands in %s, which a process does not stop in the middle of", u.name, s.Op)
			}
			return leave(&jump{how: crashes})
		}
	}
	switch r.T {
	case TBranch:
		out.T, out.Cond = TBranch, r.Cond
		out.Then, out.Else = c.rest(u, r.Then, 0, k), c.rest(u, r.Else, 0, k)
	case TYield:
		return leave(k.yield(r.Args))
	case TBreak:
		return leave(k.brk(r.Args))
	case TContinue:
		return leave(k.cont(r.Args))
	default:
		out.T = r.T
	}
	return out
}

// unit cuts one function, whose values are numbered in c.f already.
func (c *cutter) unit(u *procUnit) {
	u.f.Walk(func(r *Region) {
		for _, s := range r.Stmts {
			n, _ := opOf(&s)
			if (s.Op == OConst || s.Op == OZero || s.Op == OGlobal || n == core.SelfName) && len(s.Res) == 1 {
				c.again[s.Res[0]] = s
			}
		}
	})
	u.begin = c.entry(u, begins)
	u.begin.body = c.rest(u, u.f.Body, 0, leaving{yield: func(args []V) *jump { return &jump{how: ends, args: args} }})
	c.shorten(u)
}

// regions are those of a piece, where it may end: not what is inside its statements.
func (c *cutter) regions(r *Region, f func(*Region)) {
	f(r)
	if r.T == TBranch {
		c.regions(r.Then, f)
		c.regions(r.Else, f)
	}
}

// PlantEntriesKept leaves every entry its own piece (TestAProcessIsCut).
var PlantEntriesKept bool

// shorten puts a piece with one way to it where it is gone to, and lets a jump to a piece that only jumps go where that goes, so what is left has two ways to it or is a `receive`.
func (c *cutter) shorten(u *procUnit) {
	for !PlantEntriesKept {
		ways := map[*entry][]*Region{}
		for _, e := range u.entries {
			c.regions(e.body, func(r *Region) {
				if j := c.jumps[r]; j != nil && j.to != nil {
					ways[j.to] = append(ways[j.to], r)
				}
			})
		}
		changed := false
		for i, e := range u.entries {
			if e.kind != goes {
				continue
			}
			j := c.jumps[e.body]
			only := j != nil && len(e.body.Stmts) == 0 && j.to != e
			if !only && len(ways[e]) > 1 {
				continue
			}
			inside := false
			c.regions(e.body, func(r *Region) { inside = inside || len(ways[e]) == 1 && r == ways[e][0] })
			if inside {
				continue
			}
			for _, r := range ways[e] {
				from := c.jumps[r]
				if only {
					c.jumps[r] = composed(from, j)
					continue
				}
				for p, a := range from.set {
					c.ren[p] = a
				}
				r.Stmts = append(r.Stmts, e.body.Stmts...)
				r.T, r.Cond, r.Then, r.Else = e.body.T, e.body.Cond, e.body.Then, e.body.Else
				delete(c.jumps, r)
				if j != nil {
					c.jumps[r] = j
				}
			}
			u.entries = slices.Delete(u.entries, i, i+1)
			changed = true
			break
		}
		if !changed {
			return
		}
	}
}

// composed is j, taken where from has just set its names.
func composed(from, j *jump) *jump {
	at := func(v V) V {
		if a, ok := from.set[v]; ok {
			return a
		}
		return v
	}
	out := &jump{how: j.how, to: j.to, set: map[V]V{}}
	for p, a := range from.set {
		out.set[p] = a
	}
	for p, a := range j.set {
		out.set[p] = at(a)
	}
	for _, a := range j.args {
		out.args = append(out.args, at(a))
	}
	return out
}

// resolve reads each value by what it is, once nothing renames any more.
func (c *cutter) resolve(u *procUnit) {
	for _, e := range u.entries {
		renameUses(e.body, c.ren.root)
		c.regions(e.body, func(r *Region) {
			if j := c.jumps[r]; j != nil {
				for p, a := range j.set {
					j.set[p] = c.ren.root(a)
				}
				for i, a := range j.args {
					j.args[i] = c.ren.root(a)
				}
			}
		})
	}
}

// reads are the values a piece reads and does not make, those of its jumps by what the entries gone to need.
func (c *cutter) reads(e *entry) map[V]bool {
	made, read := map[V]bool{}, map[V]bool{}
	for _, v := range e.took {
		made[v] = true
	}
	(&Func{Body: e.body}).Walk(func(r *Region) {
		for _, v := range r.Params {
			made[v] = true
		}
		for _, p := range r.Pis {
			made[p.V], read[p.Of], read[p.Other] = true, true, true
		}
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				made[v] = true
			}
			for _, v := range r.Stmts[i].Args {
				read[v] = true
			}
			for _, v := range r.Stmts[i].Store {
				read[v] = true
			}
		}
		if j := c.jumps[r]; j != nil {
			for _, a := range j.args {
				read[a] = true
			}
			if j.to != nil {
				for v := range j.to.need {
					if a, ok := j.set[v]; ok {
						v = a
					}
					read[v] = true
				}
			}
		} else {
			for _, a := range r.Args {
				read[a] = true
			}
		}
		if r.T == TBranch {
			read[r.Cond] = true
		}
	})
	for v := range read {
		if made[v] || v < 0 {
			delete(read, v)
		} else if _, ok := c.again[v]; ok {
			delete(read, v)
		}
	}
	return read
}

// lives finds what each entry needs, the least such: what its piece reads and does not make, and what those it leads to need.
func (c *cutter) lives(u *procUnit) {
	for _, e := range u.entries {
		e.need = map[V]bool{}
	}
	for changed := true; changed; {
		changed = false
		for _, e := range u.entries {
			if n := c.reads(e); len(n) != len(e.need) {
				e.need, changed = n, true
			}
		}
	}
}

func sorted(m map[V]bool) []V {
	out := make([]V, 0, len(m))
	for v := range m {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// PlantSlotsShared gives two names needed at one entry one place (TestAProcessIsCut).
var PlantSlotsShared bool

// places gives each name that crosses an entry a place in the process's record, one it keeps: two needed at one entry have two, and the rest may share.
func (c *cutter) places(u *procUnit, class func(V) string) {
	u.slot = map[V]int{}
	beside := map[V]map[V]bool{}
	for _, e := range u.entries {
		for v := range e.need {
			if beside[v] == nil {
				beside[v] = map[V]bool{}
			}
			for w := range e.need {
				if v != w && class(v) == class(w) {
					beside[v][w] = true
				}
			}
		}
	}
	all := map[V]bool{}
	for v := range beside {
		all[v] = true
	}
	for _, v := range sorted(all) {
		taken := map[int]bool{}
		for w := range beside[v] {
			if s, ok := u.slot[w]; ok && !PlantSlotsShared {
				taken[s] = true
			}
		}
		s := 0
		for taken[s] {
			s++
		}
		u.slot[v] = s
	}
}
