package js

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/plan"
)

// A MAP IS THE PAIR (m, |dom m|). |dom m| of a plain object is a listing of its keys, so a program that asks it at each insert, as a capacity has it do (ADR 0121), takes the square of the keys' number. So the length is derived with
// the map (Paige and Koenig 1982): |dom ∅| = 0, |dom(m[k ↦ v])| = |dom m| + [k ∉ dom m], |dom(m[k ↦ ⊥])| = |dom m| − [k ∈ dom m], and a copy's is its source's.
//
// THE COUNT GOES WHERE THE MAP GOES, for it is a property of the object itself, under a symbol: no key is one, a listing of the keys has none, and Object.assign copies it. So two names of one map have one count, whether the second is a
// loop's variable, an arm's result, a process's column or another map's value. It was a variable beside the map before, which a map lost with its block (processes-byhand-2026-12-27, finding 1). The property costs what the variable did
// (jsmaps-2026-12-27).
//
// WHICH MAPS HAVE ONE is decided a class at a time, a class being the values that may be one object (Steensgaard 1996: flow joins classes, and what a class holds is one class more). A class has a count where its length is asked, and every
// object of it is made here and written here alone. One that comes from outside this function or goes out of it, but as its answer, has none, and is listed as before: nobody outside keeps a count right. One that is the answer
// is handed over without its count, since from there it is its receiver's.

// Planted faults, each told by TestAMapsLengthIsKeptBesideIt or TestAMapsCountGoesWithIt.
var (
	PlantLengthListed        bool // lists a map's keys wherever its length is asked
	PlantLengthOutOfItsBlock bool // forgets that what an arm or a loop hands out is what it answers
	PlantCountLeftOfColumn   bool // forgets that what comes out of a process's column is what went in
	PlantCountEveryStore     bool // counts a store under a key that was there
	PlantCountBeforeStore    bool // counts a key before what is stored under it is read, `m[k] := len(m)`
	PlantCountEveryRemoval   bool // counts out a key that was not there
	PlantCountOfOutside      bool // believes a count of a map given from outside, which has none
	PlantCountOfHeldOutside  bool // forgets that what is held by a map from outside is from outside too
	PlantCountAskedAfter     bool // drops the count of an answer that a kept λ may still ask
	PlantCountHandedOver     bool // answers a map with its count
	PlantCountRows           bool // takes a literal's rows for its keys, two of which may be one
	PlantCountOfCopyLost     bool // copies a map that has no count as if it had one
)

type counts struct {
	p       *printer
	up      map[ir.V]ir.V
	in      map[ir.V]ir.V // what a class holds: a column's entries, a map's values
	next    ir.V          // classes that no value names are numbered down from −2
	asked   map[ir.V]bool
	outside map[ir.V]bool
	maybe   map[ir.V]bool // a class in which there may be no map, a null
	kept    bool          // a λ is made here, which may ask after this function has answered
	answers []ir.V
}

func (p *printer) counting() *counts {
	c := &counts{p: p, up: map[ir.V]ir.V{}, in: map[ir.V]ir.V{}, next: -2, asked: map[ir.V]bool{}, outside: map[ir.V]bool{}, maybe: map[ir.V]bool{}}
	for _, v := range p.f.Params {
		if !PlantCountOfOutside {
			c.leaves(v)
		}
	}
	c.region(p.f.Body, nil, nil)
	for _, v := range c.answers {
		if c.kept && !PlantCountAskedAfter || !p.isMap(v) {
			c.leaves(v)
		} else if x, ok := c.in[c.find(v)]; ok {
			c.leaves(x)
		}
	}
	// what is held by what is outside is outside
	for again := !PlantCountOfHeldOutside; again; {
		again = false
		for v, x := range c.in {
			if c.outside[c.find(v)] && !c.outside[c.find(x)] {
				c.outside[c.find(x)], again = true, true
			}
		}
	}
	return c
}

func (c *counts) find(v ir.V) ir.V {
	for {
		w, ok := c.up[v]
		if !ok {
			return v
		}
		v = w
	}
}

// same joins two classes, and what they hold.
func (c *counts) same(v, w ir.V) {
	a, b := c.find(v), c.find(w)
	if a == b {
		return
	}
	c.up[a] = b
	c.asked[b], c.outside[b], c.maybe[b] = c.asked[a] || c.asked[b], c.outside[a] || c.outside[b], c.maybe[a] || c.maybe[b]
	x, held := c.in[a]
	delete(c.in, a)
	if y, ok := c.in[b]; !ok && held {
		c.in[b] = x
	} else if ok && held {
		c.same(x, y)
	}
}

func (c *counts) held(v ir.V) ir.V {
	r := c.find(v)
	if x, ok := c.in[r]; ok {
		return x
	}
	c.next--
	c.in[r] = c.next
	return c.next
}

func (c *counts) leaves(v ir.V) { c.outside[c.find(v)] = true }

// maps says there may be a map in v.
func (c *counts) maps(v ir.V) bool {
	return int(v) < len(c.p.f.Types) && strings.Contains(c.p.f.Types[v], "map ")
}

func (c *counts) pair(vs, ws []ir.V) {
	for i := range vs {
		if i < len(ws) && c.maps(vs[i]) && c.maps(ws[i]) {
			c.same(vs[i], ws[i])
		}
	}
}

func (c *counts) holds(v ir.V, xs []ir.V) {
	for _, x := range xs {
		if c.maps(x) {
			c.same(c.held(v), x)
		}
	}
}

// around is where a loop's rounds and its breaks go.
type around struct {
	vars []ir.V
	out  func([]ir.V)
}

// region joins what flows in r: a round of the loop about it goes to the loop's variables, a break to what the loop answers, and what r yields to out, which is nil for the function's own answer.
func (c *counts) region(r *ir.Region, lp *around, out func([]ir.V)) {
	if r == nil {
		return
	}
	for _, pi := range r.Pis {
		c.pair([]ir.V{pi.V}, []ir.V{pi.Of})
	}
	for i := range r.Stmts {
		c.stmt(&r.Stmts[i], lp)
	}
	switch r.T {
	case ir.TBranch:
		c.region(r.Then, lp, out)
		c.region(r.Else, lp, out)
	case ir.TContinue:
		c.pair(lp.vars, r.Args)
	case ir.TBreak:
		lp.out(r.Args)
	case ir.TYield:
		if out != nil {
			out(r.Args)
			return
		}
		for _, v := range r.Args {
			if c.maps(v) {
				c.answers = append(c.answers, v)
			}
		}
	}
}

func (c *counts) stmt(s *ir.Stmt, lp *around) {
	to := func(vs []ir.V) {
		if !PlantLengthOutOfItsBlock {
			c.pair(s.Res, vs)
		}
	}
	switch s.Op {
	case ir.ONewMap, ir.ONew, ir.OKeys, ir.OAssume:
	case ir.OZero:
		c.maybe[c.find(s.Res[0])] = true
	case ir.OMap:
		c.holds(s.Res[0], s.Args)
	case ir.OCopyMap:
		c.same(c.held(s.Res[0]), c.held(s.Args[0]))
	case ir.OInsert, ir.OSet:
		c.pair(s.Res, s.Args[:1])
		c.holds(s.Args[0], s.Args[1:])
	case ir.OFreeze, ir.ORestrict, ir.OCellRef, ir.OCellGet:
		c.pair(s.Res, s.Args[:1])
	case ir.OCellSet:
		c.pair(s.Args[:1], s.Args[1:2])
	case ir.OLen:
		c.asked[c.find(s.Args[0])] = true
	case ir.OArray:
		c.holds(s.Res[0], s.Args)
	case ir.OIndex, ir.ORead:
		c.holds(s.Args[0], s.Res)
		for _, v := range s.Res {
			if s.Op == ir.ORead && c.maps(v) {
				c.maybe[c.find(v)] = true
			}
		}
	case ir.OIf:
		for _, sub := range s.Sub {
			c.region(sub, lp, to)
		}
	case ir.OTabulate:
		c.region(s.Sub[0], nil, func(vs []ir.V) { c.holds(s.Res[0], vs) })
	case ir.OLoop:
		c.pair(s.Sub[0].Params, s.Args)
		c.region(s.Sub[0], &around{s.Sub[0].Params, to}, nil)
	case ir.OFn:
		// a λ: what it is lent is the caller's own, handed back first; what else it is given or answers is its host's
		c.kept = true
		n := plan.Lent(s)
		ps := s.Sub[0].Params
		c.pair(ps[len(ps)-n:], s.Args)
		for _, v := range ps[:len(ps)-n] {
			c.leaves(v)
		}
		c.region(s.Sub[0], nil, func(vs []ir.V) {
			c.pair(vs, s.Args)
			for _, v := range vs[min(n, len(vs)):] {
				c.leaves(v)
			}
		})
	case ir.OCall:
		c.call(s)
	default:
		c.elsewhere(s)
	}
}

func (c *counts) elsewhere(s *ir.Stmt) {
	for _, vs := range [][]ir.V{s.Args, s.Res} {
		for _, v := range vs {
			if c.maps(v) {
				c.leaves(v)
			}
		}
	}
	for _, sub := range s.Sub {
		c.region(sub, nil, func(vs []ir.V) {
			for _, v := range vs {
				if c.maps(v) {
					c.leaves(v)
				}
			}
		})
	}
}

// call is a process's column where it is one (`proc/vec`, ir/schedule.go), whose entries are what it is given; what a call lends its λ is the caller's own; and any other call's are outside.
func (c *counts) call(s *ir.Stmt) {
	name, column := strings.CutPrefix(strings.TrimPrefix(s.Name, "#raw:"), "proc/vec")
	if column && !PlantCountLeftOfColumn {
		op, _, _ := strings.Cut(name[1:], "#")
		switch op {
		case "empty", "size", "cut":
			return
		case "push":
			c.holds(s.Args[0], s.Args[1:])
			return
		case "put":
			c.holds(s.Args[0], s.Args[2:])
			return
		case "at", "take":
			c.holds(s.Args[0], s.Res)
			return
		}
	}
	if h := plan.HostCall(c.p.tg, s); h.Name != s.Name {
		k := len(s.Res) - len(h.Res)
		q, _ := c.p.tg.Prims.Get(s.Name)
		c.pair(s.Res[:k], s.Args[q.LendArg:q.LendArg+k])
		s = &h
	}
	if PlantCountLeftOfColumn && column {
		return
	}
	c.elsewhere(s)
}

// counted says the map v is has its count.
func (p *printer) counted(v ir.V) bool {
	r := p.counts.find(v)
	return p.counts.asked[r] && !p.counts.outside[r] && p.isMap(v) && !p.keyedByStrings(v) && !PlantLengthListed
}

// countName is the count's own name, a symbol of the module's.
func (p *printer) countName() string {
	p.tg.Printed().JSGlobals[`const $size = Symbol("size");`] = true
	return "$size"
}

// empty is what an empty map is written with: its count, where it has one.
func (p *printer) empty(v ir.V) string {
	if !p.counted(v) {
		return ""
	}
	return "[" + p.countName() + "]: 0"
}

// literalCounted is a literal with its count: its rows' number where their keys are numerals and no two are one, and else its keys' listed. It has a name, since its count is dropped where it is answered.
func (p *printer) literalCounted(s *ir.Stmt, rows []string) {
	keys, sure := map[string]bool{}, true
	for j := 0; j+1 < len(s.Args); j += 2 {
		k := p.constOf(s.Args[j])
		sure = sure && k != nil && !keys[k.String()]
		if k != nil {
			keys[k.String()] = true
		}
	}
	v, n := p.name(s.Res[0]), p.countName()
	rows = append([]string{fmt.Sprintf("[%s]: %d", n, len(rows))}, rows...)
	p.line("const %s = {%s};", v, strings.Join(rows, ", "))
	if !sure && !PlantCountRows {
		p.line("%s[%s] = Object.keys(%s).length;", v, n, v)
	}
}

// insertCounted is a store into a map that has its count, or a removal from it. The key is written once.
func (p *printer) insertCounted(s *ir.Stmt) {
	m, n := p.ref(s.Args[0]), p.countName()
	p.line("{")
	p.ind++
	p.line("const $k = %s;", p.ref(s.Args[1]))
	switch {
	case s.Removes() && PlantCountEveryRemoval:
		p.line("%s[%s]--; delete %s[$k];", m, n, m)
	case s.Removes():
		p.line("if (%s[$k] !== undefined) { %s[%s]--; delete %s[$k]; }", m, m, n, m)
	default:
		v := strings.Join(p.refs(s.Args[2:]), ", ")
		if len(s.Args) > 3 {
			v = "[" + v + "]"
		}
		// what is stored may ask the count, `m[k] := len(m)`, and is before the store
		switch {
		case PlantCountEveryStore:
			p.line("%s[$k] = %s;", m, v)
			p.line("%s[%s]++;", m, n)
		case PlantCountBeforeStore:
			p.line("if (%s[$k] === undefined) %s[%s]++;", m, m, n)
			p.line("%s[$k] = %s;", m, v)
		default:
			p.line("const $new = %s[$k] === undefined;", m)
			p.line("%s[$k] = %s;", m, v)
			p.line("if ($new) %s[%s]++;", m, n)
		}
	}
	p.ind--
	p.line("}")
}

// copyMap is a fresh object of a map's own properties, its count among them: counted anew where the source has none, and dropped where the copy is to have none.
func (p *printer) copyMap(s *ir.Stmt) {
	v, m := p.name(s.Res[0]), p.ref(s.Args[0])
	p.line("const %s = Object.assign({}, %s);", v, m)
	switch from, to := p.counted(s.Args[0]), p.counted(s.Res[0]); {
	case to && !from && !PlantCountOfCopyLost:
		p.line("%s[%s] = Object.keys(%s).length;", v, p.countName(), v)
	case from && !to:
		p.line("delete %s[%s];", v, p.countName())
	}
}

// answered is what this function answers, as it is written: a map without its count, which from there is its receiver's, the page's perhaps, and written without one. What else is answered may ask that count, so it is
// written out first.
func (p *printer) answered(vs []ir.V) []string {
	var drops []string
	for _, v := range vs {
		if !p.isMap(v) || !p.counted(v) || PlantCountHandedOver || p.pl.Zero[p.pl.Res(v)] {
			continue
		}
		at := "["
		if p.counts.maybe[p.counts.find(v)] {
			at = "?.["
		}
		if d := fmt.Sprintf("delete %s%s%s];", p.ref(v), at, p.countName()); !slices.Contains(drops, d) {
			drops = append(drops, d)
		}
	}
	out := p.refs(vs)
	if len(drops) == 0 {
		return out
	}
	for i, v := range vs {
		if _, ok := p.pending[p.pl.Res(v)]; ok {
			t := p.fresh("a")
			p.line("const %s = %s;", t, out[i])
			out[i] = t
		}
	}
	for _, d := range drops {
		p.line("%s", d)
	}
	return out
}
