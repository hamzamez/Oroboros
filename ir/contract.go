package ir

import (
	"sort"
	"strings"

	"oroboros/core"
	"oroboros/emit"
)

// A VALUE GIVEN AND KEPT IS COPIED (contraction; law-2026-12-14). A numeral of any size is a table here, and its storage has one owner at a time (release.go): a loop's variable or a choice's result takes it, and what is
// taken is the taker's. A value taken and used after, or given to two variables by one jump, has two owners, so the release pass gave it none, and neither it nor any value that ever flowed into the same variable was
// freed: 782 MB in a million rounds of `y = loop z = b { … }; b + y`. A value is immutable, so a copy of it is it, and no program can tell: linear logic's contraction, A → A ⊗ A, is the copy, made where a value is given and
// something still has it. A table of numerals' rule is the same (ownnum.go), and a constant text's (textown.go).
//
// Given to a join which something else already leaves with no owner, a parameter's value beside, the copies would buy nothing; a parameter's own is therefore copied too, as what is not the function's to give.

// PlantGivenUncopied gives a value as it is, whatever else has it: its variable's values are then never freed (TestAValueGivenAndKeptIsCopied).
var PlantGivenUncopied bool

// Contract copies each numeral that is given where it is not the function's last use of it, and says how many places it copies at.
func Contract(tg *emit.Target, f *Func) (int, error) {
	if PlantGivenUncopied || tg.HasBig() || !termRealized(tg, "release") {
		return 0, nil
	}
	c := newRelCtx(tg, f)
	find := c.classes()
	// the classes that are numerals: one value of them is made by the library, and a program's own table of digits never joins one
	num, foreign, made := map[V]bool{}, map[V]bool{}, map[V]bool{}
	static := func(v V) bool {
		d := c.defOf[v]
		return d != nil && d.Op == OConst && d.Lit != nil && d.Lit.Kind != core.KStr
	}
	ty := NumeralType(tg)
	for v := range c.def {
		if int(v) >= len(f.Types) || f.Types[v] != ty {
			continue
		}
		v = c.rootOf(v)
		d := c.defOf[v]
		made[find(v)] = made[find(v)] || c.births[v]
		switch {
		case d != nil && d.Op == OCall && strings.HasPrefix(d.Name, natPrefix):
			num[find(v)] = true
		case static(v):
			num[find(v)] = true
		case len(c.edges[v]) == 0 && !c.births[v]:
			if _, read := c.borrowOf[v]; read || !c.isParam(v) {
				foreign[find(v)] = true // of a table or a host, whose rule is another
			}
		}
	}
	for _, e := range c.numRead {
		foreign[find(e.res)] = true
	}
	type place struct {
		at loc
		v  V
	}
	ways := map[place]int{} // how many of the place's operands are copies, the last kept as it is where nothing else has it
	for v, ms := range c.moves {
		k := find(v)
		if !num[k] || !made[k] || foreign[k] || c.holdsNumerals(v) || f.Types[v] != ty {
			continue
		}
		d := c.def[v].r
		given := map[loc]int{}
		for _, m := range ms {
			if c.isJoinMove(m) {
				given[m.at]++
			}
		}
		for at, n := range given {
			kept := !c.births[v] && len(c.edges[v]) == 0 || c.loopBetween(d, at)
			for _, u := range c.uses[v] {
				kept = kept || u.at != at && c.mayFollow(d, at, u.at)
			}
			if !kept {
				n--
			}
			if n > 0 {
				ways[place{at, v}] = n
			}
		}
	}
	if len(ways) == 0 {
		return 0, nil
	}
	name, err := natCallee(tg, "copy")
	if err != nil {
		return 0, err
	}
	var ps []place
	nth := map[*Region]int{}
	f.Walk(func(r *Region) { nth[r] = len(nth) })
	for p := range ways {
		ps = append(ps, p)
	}
	sort.Slice(ps, func(i, j int) bool { // the program's order, so that a text is a function of its program
		a, b := ps[i], ps[j]
		if a.at.r != b.at.r {
			return nth[a.at.r] < nth[b.at.r]
		}
		if a.at.i != b.at.i {
			return a.at.i < b.at.i
		}
		return a.v < b.v
	})
	before := map[loc][]Stmt{}
	for _, p := range ps {
		args := p.at.r.Args
		if p.at.i < len(p.at.r.Stmts) {
			args = p.at.r.Stmts[p.at.i].Args
		}
		n := ways[p]
		for j, a := range args {
			if n > 0 && c.rootOf(a) == p.v {
				w := V(len(f.Types))
				f.Types = append(f.Types, ty)
				before[p.at] = append(before[p.at], Stmt{Op: OCall, Name: name, Args: []V{a}, Res: []V{w}, FromTerm: true})
				args[j] = w
				n--
			}
		}
	}
	total := 0
	rs := map[*Region]bool{}
	for at, ss := range before {
		total += len(ss)
		rs[at.r] = true
	}
	for r := range rs {
		var out []Stmt
		for i := 0; i <= len(r.Stmts); i++ {
			out = append(out, before[loc{r, i}]...)
			if i < len(r.Stmts) {
				out = append(out, r.Stmts[i])
			}
		}
		r.Stmts = out
	}
	f.facts = nil
	return total, nil
}

// isParam says v is a value the function is given.
func (c *relCtx) isParam(v V) bool {
	for _, p := range c.f.Params {
		if p == v {
			return true
		}
	}
	return false
}

// isJoinMove says a move gives its value to a loop's variable, or to the result of a loop or a choice.
func (c *relCtx) isJoinMove(m use) bool {
	if m.at.i < len(m.at.r.Stmts) {
		return m.at.r.Stmts[m.at.i].Op == OLoop
	}
	return m.at.r.T == TContinue || m.at.r.T == TBreak || m.at.r.T == TYield && m.to >= 0 && len(c.edges[m.to]) > 0
}
