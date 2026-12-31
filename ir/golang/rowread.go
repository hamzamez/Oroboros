package golang

import (
	"fmt"
	"strings"

	"github.com/hamzamez/oroboros/ir"
)

// A LOOP ALONG A ROW READS A SLICE OF IT (rowread-2026-12-31). Let a loop count j from 0 by 1, be left only where j reaches n, and read t[b + j] in every turn, b the same in each. If it has a turn, its turns
// are j = 0 … n − 1, and each read's place was proven in t: so b ≥ 0 and b + n − 1 < len t, which is all that the slice t[b : b+n] asks. The slice is taken only if there is a turn; it is empty where there is none.
//
//	row[j] = t[b + j]     for 0 ≤ j < n, one memory: a store through either is read through the other
//
// Nothing is proven here again and nothing is assumed: what a turn does proves it. A read in an arm, or a loop that may be left early, proves nothing of the last place, and has no slice. What Go gains is one test of the
// bound for the row in place of one for each element: j < len row is the loop's own.

// PlantNoRows reads each element of a row by its place in the table, as before (TestALoopAlongARowReadsASlice).
var PlantNoRows bool

// PlantRowOfAnArm takes a row for what an arm alone reads, a place no turn need come to (TestALoopAlongARowReadsASlice).
var PlantRowOfAnArm bool

// PlantRowOfNoTurn takes a row where the loop may have no turn (TestALoopAlongARowReadsASlice).
var PlantRowOfNoTurn bool

// rowsAtMost is how many rows one loop takes: each is a pointer and a length kept in registers.
const rowsAtMost = 4

type along struct {
	p    *printer
	loop *ir.Stmt
	j    ir.V              // the count
	in   map[ir.V]*ir.Stmt // what the loop's body defines
	par  map[ir.V]bool     // its parameters and the names its guards give
	mem  map[ir.V]ir.V     // a choice of one table by an `if` is that table, written in an arm or not
}

// rows writes, before the loop s, the slices it reads its rows through, and says of each read and store along one what it is.
func (p *printer) rows(s *ir.Stmt, post map[int]bool, one func(int) bool) {
	if PlantNoRows || p.err != nil {
		return
	}
	body := s.Sub[0]
	if body.T != ir.TBranch {
		return
	}
	a := &along{p: p, loop: s, in: map[ir.V]*ir.Stmt{}, par: map[ir.V]bool{}, mem: map[ir.V]ir.V{}}
	used := map[ir.V]bool{} // a table something other than a read or a store of an element uses
	if !a.simple(body, used) {
		return
	}
	// the guard: left where j reaches n, and nowhere else
	c := a.in[p.pl.Res(body.Cond)]
	if c == nil || len(c.Args) != 2 {
		return
	}
	x, y := c.Args[0], c.Args[1]
	op := c.Op
	if op == ir.OLe || op == ir.OGt { // n ≤ j, n > j
		x, y = y, x
		op = map[ir.Op]ir.Op{ir.OLe: ir.OGe, ir.OGt: ir.OLt}[op]
	}
	out, turn := body.Then, body.Else
	if op == ir.OLt {
		out, turn = body.Else, body.Then
	} else if op != ir.OGe {
		return
	}
	if out.T != ir.TBreak || !goesOn(turn) {
		return
	}
	at := -1
	for k, q := range body.Params {
		if p.pl.Res(q) == p.pl.Res(x) {
			at = k
		}
	}
	if at < 0 || !post[at] || !one(at) || p.typeOf(body.Params[at]) != "int" {
		return
	}
	if z := p.constOf(s.Args[at]); z == nil || z.Sign() != 0 {
		return
	}
	a.j = p.pl.Res(body.Params[at])
	n, ok := a.free(y)
	if !ok {
		return
	}
	// a parameter that is a table is the same one in each turn, or it is no row's
	for k, q := range body.Params {
		for _, args := range continues(turn, nil) {
			if k < len(args) && a.memory(args[k]) != p.pl.Res(q) {
				used[p.pl.Res(q)] = true
			}
		}
	}
	type row struct{ name, tab, base string }
	var rows []row
	byKey := map[string]string{}
	see := func(st *ir.Stmt, first bool) {
		if st.Op != ir.OIndex && st.Op != ir.OSet || len(st.Args) < 2 {
			return
		}
		t := a.memory(st.Args[0])
		if used[t] || a.in[t] != nil || !strings.HasPrefix(p.typeOf(t), "[]") || p.typeOf(st.Args[1]) != "int" {
			return
		}
		b, ok := a.base(st.Args[1])
		if !ok || b == "" && a.known(t, y) {
			return
		}
		tab := p.ref(t)
		if !bareName.MatchString(tab) {
			return
		}
		key := tab + "[" + b
		name, have := byKey[key]
		if !have {
			if !first || len(rows) == rowsAtMost {
				return
			}
			name = fmt.Sprintf("row%d", p.rowN)
			p.rowN++
			byKey[key] = name
			rows = append(rows, row{name, tab, b})
		}
		if p.along == nil {
			p.along = map[*ir.Stmt]string{}
		}
		p.along[st] = name + "[" + p.name(a.j) + "]"
	}
	for i := range turn.Stmts {
		see(&turn.Stmts[i], true)
	}
	var arms func(r *ir.Region)
	arms = func(r *ir.Region) {
		for i := range r.Stmts {
			if r != turn {
				see(&r.Stmts[i], PlantRowOfAnArm)
			}
			for _, sub := range r.Stmts[i].Sub {
				arms(sub)
			}
		}
		if r.T == ir.TBranch {
			arms(r.Then)
			arms(r.Else)
		}
	}
	arms(turn)
	if len(rows) == 0 {
		return
	}
	some := false // whether there is a turn for certain
	if k := p.constOf(y); k != nil && k.Sign() > 0 {
		some = true
	}
	of := func(r row) string {
		if r.base == "" {
			return fmt.Sprintf("%s[:%s]", r.tab, n)
		}
		return fmt.Sprintf("%s[%s : %s+%s]", r.tab, r.base, r.base, n)
	}
	if some || PlantRowOfNoTurn {
		for _, r := range rows {
			p.line("%s := %s", r.name, of(r))
		}
	} else {
		for _, r := range rows {
			p.line("var %s %s", r.name, p.typeOf(a.tableOf(r.tab)))
		}
		p.line("if %s > 0 {", n)
		for _, r := range rows {
			p.line("\t%s = %s", r.name, of(r))
		}
		p.line("}")
	}
	// one length for them all, which the guard reads
	if !some {
		for _, r := range rows[1:] {
			p.line("%s = %s[:len(%s)]", r.name, r.name, rows[0].name)
		}
		if v := p.pl.Res(body.Cond); p.inline[v] {
			p.rename[v] = fmt.Sprintf("(%s >= len(%s))", p.name(a.j), rows[0].name)
			if op == ir.OLt {
				p.rename[v] = fmt.Sprintf("(%s < len(%s))", p.name(a.j), rows[0].name)
			}
		}
	}
}

// known is whether Go sees by itself that t has n elements: it was made of n just before, or n is its length.
func (a *along) known(t, n ir.V) bool {
	res := a.p.pl.Res
	for k, q := range a.loop.Sub[0].Params {
		if q == t && k < len(a.loop.Args) {
			t = res(a.loop.Args[k])
		}
	}
	if d := a.p.defs[res(n)]; d != nil && d.Op == ir.OLen && res(d.Args[0]) == t {
		return true
	}
	d := a.p.defs[t]
	return d != nil && d.Op == ir.ONew && len(d.Args) > 0 && res(d.Args[0]) == res(n)
}

// tableOf is the value a table's name in the text is.
func (a *along) tableOf(tab string) ir.V {
	var v ir.V
	fmt.Sscanf(strings.Trim(tab, "()"), "v%d", &v)
	return v
}

// memory is the table a value of the loop is, whatever arm it came by.
func (a *along) memory(v ir.V) ir.V {
	v = a.p.pl.Res(v)
	if m, ok := a.mem[v]; ok {
		return m
	}
	return v
}

// yields is what each way through an arm answers.
func yields(r *ir.Region, out [][]ir.V) [][]ir.V {
	switch r.T {
	case ir.TYield:
		return append(out, r.Args)
	case ir.TBranch:
		return yields(r.Else, yields(r.Then, out))
	}
	return out
}

// goesOn is whether every way out of r is the loop's next turn.
func goesOn(r *ir.Region) bool {
	switch r.T {
	case ir.TContinue:
		return true
	case ir.TBranch:
		return goesOn(r.Then) && goesOn(r.Else)
	}
	return false
}

// continues is what each next turn is given.
func continues(r *ir.Region, out [][]ir.V) [][]ir.V {
	switch r.T {
	case ir.TContinue:
		return append(out, r.Args)
	case ir.TBranch:
		return continues(r.Else, continues(r.Then, out))
	}
	return out
}

// simple is whether r does nothing that may end the program, wait, or be left: arithmetic, tests, reads and stores of elements, and arms of these. It gathers what r defines, and the tables used otherwise.
func (a *along) simple(r *ir.Region, used map[ir.V]bool) bool {
	res := a.p.pl.Res
	for _, q := range r.Params {
		a.par[res(q)] = true
	}
	for i := range r.Stmts {
		s := &r.Stmts[i]
		for _, v := range s.Res {
			if res(v) == v {
				a.in[v] = s
			}
		}
		args := s.Args
		switch {
		case s.Mode == ir.MTrap:
			return false
		case s.Op == ir.OConst || s.Op == ir.OThe || s.Op == ir.OAssume || s.Op == ir.OLen || s.Op.IsCmp() || s.Op.IsArith():
			if s.Op == ir.OLen {
				args = nil
			}
		case s.Op == ir.OIndex:
			args = args[1:]
		case s.Op == ir.OSet:
			args = args[1:]
		case s.Op == ir.OCall:
			if q, ok := a.p.tg.Prims.Get(s.Name); !ok || !q.Pure || q.Kind != "expr" {
				return false
			}
		case s.Op == ir.OIf:
		default:
			return false
		}
		for _, v := range args {
			used[a.memory(v)] = true
		}
		for _, sub := range s.Sub {
			if sub.T != ir.TYield && sub.T != ir.TBranch || !a.simple(sub, used) {
				return false
			}
		}
		if s.Op != ir.OIf {
			continue
		}
		var all [][]ir.V
		for _, sub := range s.Sub {
			all = yields(sub, all)
		}
		for j, v := range s.Res {
			one := ir.V(-1)
			for k, ys := range all {
				if m := a.memory(ys[j]); k == 0 {
					one = m
				} else if m != one {
					one = -1
					break
				}
			}
			if one >= 0 {
				a.mem[res(v)] = one
				continue
			}
			for _, ys := range all {
				used[a.memory(ys[j])] = true
			}
		}
	}
	switch r.T {
	case ir.TBranch:
		return a.simple(r.Then, used) && a.simple(r.Else, used)
	case ir.TUnreachable:
		return false
	}
	return true
}

// free is a value's text before the loop, where the count is not in it: one the loop does not make, or a sum, difference or product of such.
func (a *along) free(v ir.V) (string, bool) {
	p := a.p
	v = p.pl.Res(v)
	if v == a.j || a.par[v] || p.typeOf(v) != "int" {
		return "", false
	}
	if p.constOf(v) != nil {
		return p.ref(v), true
	}
	s := a.in[v]
	if s == nil {
		return p.ref(v), true
	}
	if s.Op != ir.OAdd && s.Op != ir.OSub && s.Op != ir.OMul || s.Mode != ir.MExact || len(s.Args) != 2 {
		return "", false
	}
	x, ok := a.free(s.Args[0])
	if !ok {
		return "", false
	}
	y, ok := a.free(s.Args[1])
	if !ok {
		return "", false
	}
	return p.Op(s, []string{x, y}), true
}

// base is b where a place is b + j, "" where it is j itself.
func (a *along) base(v ir.V) (string, bool) {
	p := a.p
	v = p.pl.Res(v)
	if v == a.j {
		return "", true
	}
	s := a.in[v]
	if s == nil || s.Mode != ir.MExact || len(s.Args) != 2 || s.Op != ir.OAdd && s.Op != ir.OSub {
		return "", false
	}
	join := func(x, y string, op string) string {
		switch {
		case x == "" && op == "+":
			return y
		case x == "":
			return "(-" + y + ")"
		}
		return "(" + x + " " + op + " " + y + ")"
	}
	if x, ok := a.base(s.Args[0]); ok {
		if y, ok := a.free(s.Args[1]); ok {
			return join(x, y, map[ir.Op]string{ir.OAdd: "+", ir.OSub: "-"}[s.Op]), true
		}
		return "", false
	}
	if s.Op == ir.OAdd {
		if x, ok := a.base(s.Args[1]); ok {
			if y, ok := a.free(s.Args[0]); ok {
				return join(x, y, "+"), true
			}
		}
	}
	return "", false
}
