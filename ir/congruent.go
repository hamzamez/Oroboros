package ir

import (
	"fmt"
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
	c := &canon{x: x, at: map[V]int{}}
	c.stmt(s)
	n := ""
	if !c.bad {
		text := c.b.String()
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

type canon struct {
	x   *prover
	b   strings.Builder
	at  map[V]int
	n   int
	bad bool
}

func (c *canon) bind(vs []V) {
	for _, v := range vs {
		c.at[v] = len(c.at)
	}
}

func (c *canon) use(v V) {
	for {
		if _, ok := c.at[v]; ok {
			break
		}
		if p, ok := c.x.pi[v]; ok {
			v = p.Of
			continue
		}
		if s := c.x.def[v]; s != nil && (s.Op == OThe && (s.Name != AfterName || PlantOneVersion) || s.Op == OFreeze) {
			v = s.Args[0]
			continue
		}
		break
	}
	if k, ok := c.at[v]; ok {
		fmt.Fprintf(&c.b, " #%d", k)
		return
	}
	c.b.WriteString(" ")
	c.b.WriteString(c.x.valueName(v))
}

func (c *canon) stmt(s *Stmt) {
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
