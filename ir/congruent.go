package ir

import (
	"fmt"
	"slices"
	"strings"
)

// TWO COMPUTATIONS WRITTEN ALIKE ARE ONE VALUE. A pure conditional or loop is named by its text, what it reads from outside by its own
// name, so that a condition asked twice is the same condition.

// congruent is a name every value computed alike has, or "" where the statement is not pure or is large.
func (x *prover) congruent(v V) string {
	if n, ok := x.same_[v]; ok {
		return n
	}
	s := x.def[v]
	if s == nil || s.Op != OIf && s.Op != OLoop {
		return ""
	}
	n := ""
	if text := x.textOf(s); text != "" {
		k, ok := x.texts[text]
		if !ok {
			k = len(x.texts)
			x.texts[text] = k
		}
		n = fmt.Sprintf("g%d", k)
	}
	for i, r := range s.Res {
		if n == "" {
			x.same_[r] = ""
		} else {
			x.same_[r] = fmt.Sprintf("%s.%d", n, i)
		}
	}
	return x.same_[v]
}

// textOf is what s computes, as a text two that compute alike share, "" where s is not pure or is large.
func (x *prover) textOf(s *Stmt) string {
	c := &canon{x: x, at: map[V]int{}, read: map[V]bool{}}
	for _, r := range s.Sub {
		c.reads(r)
	}
	if c.stmt(s); c.bad {
		return ""
	}
	return c.b.String()
}

type canon struct {
	x   *prover
	b   strings.Builder
	at  map[V]int
	n   int
	bad bool
	// read are the values the answer is computed of: what a claim alone reads is no part of the computation
	read map[V]bool
}

// PlantClaimsOperandsWritten has a computation's text hold what its claims are made of (TestAConditionAskedTwiceIsOneCondition).
var PlantClaimsOperandsWritten bool

// reads notes what region r reads, its statements last to first, and of a statement that only computes nothing where nobody reads it.
func (c *canon) reads(r *Region) {
	note := func(vs ...V) {
		for _, v := range vs {
			for p, ok := c.x.pi[v]; ok && !c.read[v]; p, ok = c.x.pi[v] {
				c.read[v] = true
				v = p.Of
			}
			c.read[v] = true
		}
	}
	note(r.Args...)
	if r.T == TBranch {
		note(r.Cond)
		c.reads(r.Then)
		c.reads(r.Else)
	}
	for i := len(r.Stmts) - 1; i >= 0; i-- {
		s := &r.Stmts[i]
		if s.Op == ORequire || s.Op == OAssume || c.idle(s) || len(s.Res) == 1 && c.constant(s.Res[0]) != "" {
			continue
		}
		note(s.Args...)
		for _, q := range s.Sub {
			c.reads(q)
		}
	}
}

// idle is a statement that computes what nobody reads.
func (c *canon) idle(s *Stmt) bool {
	switch s.Op {
	case OCall, OSet, OInsert, OCellRef, OCellFresh, OCellGet, OCellSet, ONew, ONewMap, OCopyMap, OFn, OThe, OFreeze:
		return false
	}
	return !PlantClaimsOperandsWritten && len(s.Sub) == 0 && !slices.ContainsFunc(s.Res, func(v V) bool { return c.read[v] })
}

func (c *canon) bind(vs []V) {
	for _, v := range vs {
		c.at[v] = len(c.at)
	}
}

// renamed is v past what only names it again. It is no x.rep, which decides which of two tables stands for both and so is asked in the prover's own order alone.
func (c *canon) renamed(v V) V {
	for {
		if _, ok := c.at[v]; ok {
			return v
		}
		if p, ok := c.x.pi[v]; ok {
			v = p.Of
			continue
		}
		if s := c.x.def[v]; s != nil && (s.Op == OThe && (s.Name != AfterName || PlantOneVersion) || s.Op == OFreeze) {
			v = s.Args[0]
			continue
		}
		return v
	}
}

func (c *canon) use(v V) {
	v = c.renamed(v)
	if k, ok := c.at[v]; ok {
		fmt.Fprintf(&c.b, " #%d", k)
		return
	}
	if k := c.constant(v); k != "" {
		c.b.WriteString(" =" + k)
		return
	}
	if s := c.x.def[v]; c.written(s) { // a table given by its entries is them, wherever it was made
		if c.n += len(s.Args); c.n > 120 {
			c.bad = true
			return
		}
		c.b.WriteString(" [")
		for _, a := range s.Args {
			c.use(a)
		}
		c.b.WriteString("]")
		return
	}
	c.b.WriteString(" ")
	c.b.WriteString(c.x.valueName(v))
}

// constant is what v is, where it is known while compiling: a literal, a table of literals, or an entry of one at a literal. IT HAS NO PLACE, being the same wherever it is written: one copy of a function
// reads '/' as 47 and another reads a table's entry 0, made inside the loop or before it, as each was staged.
func (c *canon) constant(v V) string {
	s := c.x.def[v]
	if s == nil || PlantClaimsOperandsWritten {
		return ""
	}
	switch s.Op {
	case OConst:
		if s.Lit != nil {
			return s.Lit.String()
		}
	case OGlobal:
		if _, ok := GlobalInts(s); ok {
			return s.Lit.String()
		}
	case OIndex:
		t, i := c.x.def[c.renamed(s.Args[0])], c.x.def[s.Args[1]]
		if t == nil || i == nil || i.Op != OConst || i.Lit == nil {
			return ""
		}
		if xs, ok := GlobalInts(t); ok {
			if k, ok := ConstValue(i.Lit); ok && k.Sign() >= 0 && k.IsInt64() && k.Int64() < int64(len(xs)) {
				return xs[k.Int64()].String()
			}
		}
	}
	return ""
}

func (c *canon) written(s *Stmt) bool {
	return s != nil && s.Op == OArray && !PlantClaimsOperandsWritten
}

func (c *canon) stmt(s *Stmt) {
	if c.idle(s) || c.written(s) || len(s.Res) == 1 && c.constant(s.Res[0]) != "" {
		return
	}
	c.n++
	if c.n > 120 || c.bad {
		c.bad = true
		return
	}
	switch s.Op {
	case OThe, OFreeze:
		return // another name
	case ORequire, OAssume:
		return
	case OCall:
		if !c.x.tg.Prims.At(s.Name).Pure {
			c.bad = true
		}
		for _, a := range s.Args { // of an object, which is another thing where it stands (stateat.go)
			c.bad = c.bad || c.x.object(a)
		}
	case OSet, OInsert, OCellRef, OCellFresh, OCellGet, OCellSet, ONew, ONewMap, OCopyMap, OFn:
		c.bad = true
	}
	fmt.Fprintf(&c.b, "(%d %s", s.Op, s.Name)
	if s.Lit != nil {
		c.b.WriteString(s.Lit.String())
	}
	for _, a := range s.Args {
		c.use(a)
	}
	for _, r := range s.Sub {
		c.region(r)
	}
	c.b.WriteString(")")
	c.bind(s.Res)
}

func (c *canon) region(r *Region) {
	c.b.WriteString("{")
	c.bind(r.Params)
	for i := range r.Stmts {
		c.stmt(&r.Stmts[i])
	}
	fmt.Fprintf(&c.b, "%s", r.T)
	if r.T == TBranch {
		c.use(r.Cond)
		c.region(r.Then)
		c.region(r.Else)
	}
	for _, a := range r.Args {
		c.use(a)
	}
	c.b.WriteString("}")
}
