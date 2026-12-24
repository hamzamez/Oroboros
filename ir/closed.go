package ir

import (
	"fmt"
	"hash/fnv"
	"math/big"
	"os"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A CLOSED LOOP IS RUN AFTER THE DECISION (ADR 0250): a loop whose initial values and every value its body reads from outside are
// computed from constants alone is run by the IR's interpreter (run.go), the one the analyses are tested against, and its results
// take their values where nothing is lost: an integer or a Boolean inside the target's word a constant, a table every reader of
// which is a `freeze` an `array` of constants at each freeze. Legality and the counts are taken before (ADR 0210); the loop and
// what only it read are then pruned. PlantClosedLoopKept runs none (TestAClosedLoopIsRunAfterTheDecision).

// PlantClosedLoopKept leaves every closed loop as code, as before ADR 0250.
var PlantClosedLoopKept bool

// ClosedLoopsRun says closed loops are run, and a call of constants computed (eval's ofConstants); false leaves them as code, for a test of what the passes do with a loop over
// constants, as eval.StaticLoopFuel = 0 is for staging's (ORO_CLOSED_LOOPS=0 says it to a process).
var ClosedLoopsRun = os.Getenv("ORO_CLOSED_LOOPS") != "0"

// PlantClosedTableWritten gives a table result its constants whatever reads it, a store or a host's lend among them: constant data
// written (staticbuf-2026-12-08's crash).
var PlantClosedTableWritten bool

// PlantSaidNewPooled gives a table an answer claims new to the pool of constants (TestAFunctionSaysWhatItGives).
var PlantSaidNewPooled bool

// closedTableMost is the longest table a run gives as constants.
const closedTableMost = 1 << 16

// closedBudget is the regions a closed loop's run may enter: a compile's fuel, as ADR 0217's 4,096 rounds are staging's. Measured
// on the corpus's runs that fold (closedloop-2026-12-18): CRC-32's table 514, tree's parse and walk 329, popcount's pow3(1000)
// 8,848, the most. A run past it is left as code and its work lost (random.oro's lehmer, a million rounds over ℤ/2¹²⁸, 190 ms at
// 2¹⁶), so it is twice the most and no more.
const closedBudget = 1 << 14

// RunClosed runs f's closed loops and gives their results their values, answering how many it ran.
func RunClosed(tg *emit.Target, f *Func) int {
	if PlantClosedLoopKept || !ClosedLoopsRun {
		return 0
	}
	ran := 0
	failed := map[V]bool{} // a loop tried and left, by its first result
	for {
		c := newClosure(tg, f)
		done := false
		f.Walk(func(r *Region) {
			if done {
				return
			}
			for i := range r.Stmts {
				s := &r.Stmts[i]
				if s.Op != OLoop || len(s.Res) == 0 || failed[s.Res[0]] {
					continue
				}
				out, ok := c.run(tg, f, s)
				if !ok {
					failed[s.Res[0]] = true
					continue
				}
				// every loop it ran, itself and those in it, counted proven (ADR 0217 item 5)
				var count func(s *Stmt)
				count = func(s *Stmt) {
					if s.Op == OLoop && s.Node != 0 && !s.FromTerm {
						f.ranNodes = append(f.ranNodes, s.Node)
					}
					for _, sub := range s.Sub {
						sub.walkStmts(count)
					}
				}
				count(s)
				stmts := append([]Stmt(nil), r.Stmts[:i]...)
				stmts = append(stmts, out...)
				r.Stmts = append(stmts, r.Stmts[i+1:]...)
				done = true
				return
			}
		})
		if !done {
			break
		}
		ran++
	}
	if ran > 0 {
		Prune(tg, f.Body, f.Params)
	}
	return ran
}

// closure knows each value's definition and readers, and which values are closed.
type closure struct {
	tg      *emit.Target
	names   map[V][]V // a value's π
	def     map[V]*Stmt
	pi      map[V]V // a π's source
	readers map[V][]*Stmt
	other   map[V]bool // read by a terminator, a branch or a π
	closed  map[V]bool
	inner   map[V]bool // defined inside a region: a parameter's, a statement's in a sub-region
}

func newClosure(tg *emit.Target, f *Func) *closure {
	c := &closure{tg: tg, names: map[V][]V{}, def: map[V]*Stmt{}, pi: map[V]V{}, readers: map[V][]*Stmt{}, other: map[V]bool{}, closed: map[V]bool{}}
	var walk func(r *Region)
	walk = func(r *Region) {
		for _, p := range r.Pis {
			c.pi[p.V] = p.Of
			c.names[p.Of] = append(c.names[p.Of], p.V)
			c.other[p.Of] = true
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, v := range s.Res {
				c.def[v] = s
			}
			for _, a := range s.Args {
				c.readers[a] = append(c.readers[a], s)
			}
			for _, sub := range s.Sub {
				walk(sub)
			}
		}
		for _, a := range r.Args {
			c.other[a] = true
		}
		if r.T == TBranch {
			c.other[r.Cond] = true
			walk(r.Then)
			walk(r.Else)
		}
	}
	walk(f.Body)
	return c
}

// isClosed says v is computed from constants alone, by statements outside any loop being run.
func (c *closure) isClosed(v V) bool {
	if k, ok := c.closed[v]; ok {
		return k
	}
	c.closed[v] = false // a cycle is no closed value
	ok := false
	if of, isPi := c.pi[v]; isPi {
		ok = c.isClosed(of)
	} else if s := c.def[v]; s != nil {
		switch s.Op {
		case OConst:
			ok = s.Lit != nil && (s.Lit.Kind == core.KInt || s.Lit.Kind == core.KBool)
		case OGlobal:
			_, ok = GlobalInts(s)
		case OAdd, OSub, OMul, ONeg, ODiv, ORem, OAnd, OOr, OXor, ONot, OShl, OShr, OMod, OEq, ONe, OLt, OLe, OGt, OGe,
			OIndex, OLen, OArray, ONew, OSet, OFreeze, OThe:
			ok = s.Mode != MWrap || s.Op == OAdd || s.Op == OSub || s.Op == OMul
			for _, a := range s.Args {
				ok = ok && c.isClosed(a)
			}
			if s.Op == ONew || s.Op == OSet {
				ok = ok && !c.written(v)
			}
		}
	}
	c.closed[v] = ok
	return ok
}

// written says a buffer's contents are not its statements' alone: a call is lent it, or a part of it, to write. The call hands back the same storage and the IR has one name for both (ADR 0070), so what is read of it after the call is the host's: hex.Encode wrote a table of zeros, and the loop over it was run on the
// zeros (closedwritten-2026-12-24, a wrong answer from 2026-12-18). What only reads it, and a store and a loop, whose results are versions of their own, leave it what it is.
func (c *closure) written(v V) bool {
	if PlantClosedHostWrite {
		return false
	}
	for _, w := range c.names[v] {
		if c.written(w) {
			return true
		}
	}
	for _, u := range c.readers[v] {
		switch u.Op {
		case OIndex, OLen, OFreeze, OSet, OLoop:
		case ORestrict, OThe:
			for _, w := range u.Res {
				if c.written(w) {
					return true
				}
			}
		case OCall:
			p, ok := c.tg.Prims.Get(u.Name)
			for i, a := range u.Args {
				if a == v && (!ok || i >= len(p.Args) || !strings.HasPrefix(p.Args[i], "array ")) {
					return true
				}
			}
		default:
			return true
		}
	}
	return false
}

// PlantClosedHostWrite runs a loop over a table a host has written on what it was made of (TestAClosedLoopReadsWhatAHostWrote).
var PlantClosedHostWrite bool

// run runs loop s where it is closed, answering the statements that take its place.
func (c *closure) run(tg *emit.Target, f *Func, s *Stmt) (out []Stmt, ok bool) {
	for _, a := range s.Args {
		if !c.isClosed(a) {
			return nil, false
		}
	}
	// A RESULT THE DECISION PLACES OUTSIDE THE WORD could never be kept, so the loop is not run (random.oro's lehmer, a million
	// rounds over ℤ/2¹²⁸, its result in U): the run's work would be lost
	for _, r := range s.Res {
		if lo, hi, ok := core.IntRangeBig(f.Types[r]); ok && (lo.Cmp(big.NewInt(tg.Word.Lo)) < 0 || hi.Cmp(big.NewInt(tg.Word.Hi)) > 0) {
			return nil, false
		}
	}
	inside := map[V]bool{}
	var free []V
	var scan func(r *Region)
	scan = func(r *Region) {
		for _, p := range r.Params {
			inside[p] = true
		}
		for _, p := range r.Pis {
			inside[p.V] = true
		}
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				inside[v] = true
			}
		}
		read := func(v V) {
			if !inside[v] {
				free = append(free, v)
			}
		}
		for _, p := range r.Pis {
			read(p.Of)
			read(p.Other)
		}
		for i := range r.Stmts {
			for _, a := range r.Stmts[i].Args {
				read(a)
			}
			for _, sub := range r.Stmts[i].Sub {
				scan(sub)
			}
		}
		for _, a := range r.Args {
			read(a)
		}
		if r.T == TBranch {
			read(r.Cond)
			scan(r.Then)
			scan(r.Else)
		}
	}
	scan(s.Sub[0])
	for _, v := range free {
		if !inside[v] && !c.isClosed(v) {
			return nil, false
		}
	}
	in := &interp{f: f, env: make([]cval, f.NV()), quiet: true, tg: tg, budget: closedBudget}
	defer func() {
		if r := recover(); r != nil {
			out, ok = nil, false
		}
	}()
	done := map[V]bool{}
	var value func(v V)
	value = func(v V) {
		if done[v] {
			return
		}
		done[v] = true
		if of, isPi := c.pi[v]; isPi {
			value(of)
			in.bind(v, in.env[of])
			return
		}
		d := c.def[v]
		for _, a := range d.Args {
			value(a)
		}
		in.stmt(d)
	}
	for _, a := range s.Args {
		value(a)
	}
	for _, v := range free {
		if !inside[v] {
			value(v)
		}
	}
	in.stmt(s)
	inWord := func(x *big.Int) bool {
		return x != nil && x.IsInt64() && x.Int64() >= tg.Word.Lo && x.Int64() <= tg.Word.Hi
	}
	var tables []Stmt // each freeze's global, put where the freeze is
	for _, r := range s.Res {
		x, ty := in.env[r], f.Types[r]
		switch {
		case ty == "bool":
			lit := core.Bool(x.b)
			out = append(out, Stmt{Op: OConst, Lit: lit, Res: []V{r}})
		case strings.HasPrefix(ty, "int"):
			if !inWord(x.i) || x.tab {
				return nil, false
			}
			out = append(out, Stmt{Op: OConst, Lit: intLit(x.i), Res: []V{r}})
		case x.tab && (strings.HasPrefix(ty, "buffer ") || strings.HasPrefix(ty, "array ")) && isIntTable(ty):
			if len(x.arr) > closedTableMost || c.other[r] && !PlantClosedTableWritten {
				return nil, false
			}
			readers := c.readers[r]
			for _, u := range readers {
				if u.Op != OFreeze && !PlantClosedTableWritten {
					return nil, false
				}
				if u.Op == OFreeze && f.saidNew[u.Res[0]] && !PlantSaidNewPooled { // the pool's is one for every call
					return nil, false
				}
			}
			xs := make([]*big.Int, len(x.arr))
			for i, e := range x.arr {
				if !inWord(e) {
					return nil, false
				}
				xs[i] = e
			}
			// the program's one copy, named by its integers as the evaluator names one (ADR 0209)
			h := fnv.New64a()
			for _, x := range xs {
				fmt.Fprintf(h, "%d,", x)
			}
			g := GlobalTable(fmt.Sprintf("tbl%x", h.Sum64()), xs)
			if PlantClosedTableWritten {
				g.Res = []V{r}
				out = append(out, g)
				continue
			}
			for _, u := range readers {
				t := g
				t.Res = u.Res
				tables = append(tables, t)
			}
		default:
			return nil, false
		}
	}
	// each freeze of a table result becomes its global, where the freeze is
	for _, t := range tables {
		u := c.def[t.Res[0]]
		u.Op, u.Args, u.Sub, u.Name, u.Lit = OGlobal, nil, nil, t.Name, t.Lit
	}
	return out, true
}

// isIntTable says ty is a table or a buffer of integers.
func isIntTable(ty string) bool {
	el := strings.TrimPrefix(strings.TrimPrefix(ty, "buffer "), "array ")
	return el == "int" || strings.HasPrefix(el, "int ")
}

// walkStmts calls f on each statement of r and of the regions its branches go to, not into a statement's own regions.
func (r *Region) walkStmts(f func(s *Stmt)) {
	for i := range r.Stmts {
		f(&r.Stmts[i])
	}
	if r.T == TBranch {
		r.Then.walkStmts(f)
		r.Else.walkStmts(f)
	}
}
