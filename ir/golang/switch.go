package golang

import (
	"fmt"
	"math/big"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
)

// A CHAIN OF TESTS OF ONE NUMBER IS A SWITCH (switched-2026-12-31): `if x == 0 {…} else if x == 3 || x == 5 {…} … else {…}`, what a `case` over a variant's constructors is staged to. The tests are of distinct constants, so
// they are disjoint, no order of them is meant, and the chain is one function of x on the partition they make. Go looks the arm up in a table where it is told so by a `switch` (cmd/compile, walk/switch.go), and makes of a chain
// what is written, a comparison an arm. A chain is written so where Go would make the table: eight constants at least, and one of each four between the least and the greatest at least. Below that a chain has its likely arm first
// and Go's own search of a switch does not, so it stays. LLVM and V8 make the table of a chain themselves.

// PlantChainWritten writes the chain, as before: a measure's, the answers being the same.
var PlantChainWritten bool

// PlantSwitchTakesTheBreak leaves a loop from within an arm by a plain `break`, which in Go leaves the switch (TestAChainIsASwitch).
var PlantSwitchTakesTheBreak bool

const tableCases, tableDensity = 8, 4 // walk/switch.go's minCases and minDensity

// arm is one arm of a chain: x is one of consts.
type arm struct {
	consts []*big.Int
	body   *ir.Region
	of     *ir.Region // whose statements make the test
}

// chain is the arms of r that Go looks up in a table, r a branch whose statements are printed: x, and what is left where no arm is taken. ok is false where a chain stays one.
func (p *printer) chain(r *ir.Region) (x ir.V, arms []arm, rest *ir.Region, ok bool) {
	if PlantChainWritten {
		return
	}
	x = -1
	seen := map[string]bool{}
	n, least, most := 0, new(big.Int), new(big.Int)
	for rest = r; rest.T == ir.TBranch; rest = rest.Else {
		y, cs, is := p.oneOf(rest.Cond)
		if !is || x >= 0 && y != x || rest != r && !p.testsAlone(rest) || slices.ContainsFunc(cs, func(c *big.Int) bool { return seen[c.String()] }) {
			break
		}
		x = y
		for _, c := range cs {
			seen[c.String()] = true
			if n == 0 || c.Cmp(least) < 0 {
				least = c
			}
			if n == 0 || c.Cmp(most) > 0 {
				most = c
			}
			n++
		}
		if len(seen) != n { // one constant twice in a test
			return
		}
		arms = append(arms, arm{cs, rest.Then, rest})
	}
	width := new(big.Int).Sub(most, least)
	return x, arms, rest, n >= tableCases && width.Cmp(big.NewInt(int64(n)*tableDensity)) <= 0
}

// oneOf reads v as x ∈ cs, a comparison with a constant or a disjunction of such, written where it is read and nowhere else.
func (p *printer) oneOf(v ir.V) (ir.V, []*big.Int, bool) {
	v = p.pl.Res(v)
	s := p.defs[v]
	if s == nil || !p.inline[v] {
		return 0, nil, false
	}
	return p.isOneOf(s)
}

func (p *printer) isOneOf(s *ir.Stmt) (ir.V, []*big.Int, bool) {
	switch s.Op {
	case ir.OEq:
		a, b := p.pl.Res(s.Args[0]), p.pl.Res(s.Args[1])
		if p.pl.IntConst(a) != nil {
			a, b = b, a
		}
		c := p.pl.IntConst(b)
		if t := p.typeOf(a); c == nil || p.pl.IntConst(a) != nil || p.dbl[a] || t != "uint64" && t != p.tg.HostType("int") {
			return 0, nil, false
		}
		return a, []*big.Int{c}, true
	case ir.OIf: // x ∈ A || x ∈ B, the connective of an `if` that answers true
		th, el := s.Sub[0], s.Sub[1]
		if len(s.Res) != 1 || th.T != ir.TYield || len(th.Args) != 1 || el.T != ir.TYield || len(el.Args) != 1 {
			return 0, nil, false
		}
		if d := p.pl.Const[p.pl.Res(th.Args[0])]; d == nil || d.Kind != core.KBool || !d.IsTrue() || !p.onlyTests(th) || !p.onlyTests(el) {
			return 0, nil, false
		}
		x, cs, ok := p.oneOf(s.Args[0])
		if !ok {
			return 0, nil, false
		}
		d := p.defs[p.pl.Res(el.Args[0])]
		if d == nil {
			return 0, nil, false
		}
		y, more, ok := p.isOneOf(d)
		return x, append(cs, more...), ok && x == y
	}
	return 0, nil, false
}

// testsAlone says r's statements make its test and nothing else, so that what is after the test is reached with nothing done.
func (p *printer) testsAlone(r *ir.Region) bool { return p.onlyTests(r) }

func (p *printer) onlyTests(r *ir.Region) bool {
	for i := range r.Stmts {
		s := &r.Stmts[i]
		if s.Op == ir.OConst || !p.pl.Live(s) {
			continue
		}
		if len(s.Res) != 1 || p.pl.Uses[p.pl.Res(s.Res[0])] > 1 {
			return false
		}
		if _, _, ok := p.isOneOf(s); !ok {
			return false
		}
	}
	return true
}

// switched prints a chain as a switch. An arm that leaves the loop says which, `break` alone leaving the switch.
func (p *printer) switched(x ir.V, arms []arm, rest *ir.Region, lp *loopCtx, top bool) {
	for _, a := range arms[1:] {
		for i := range a.of.Stmts {
			p.stmt(&a.of.Stmts[i]) // its constants
		}
	}
	p.line("switch %s {", p.ref(x))
	in := false
	if lp != nil {
		in, lp.inSwitch = lp.inSwitch, true
	}
	for _, a := range arms {
		var cs []string
		for _, c := range a.consts {
			cs = append(cs, c.String())
		}
		p.line("case %s:", strings.Join(cs, ", "))
		p.ind++
		p.region(a.body, lp, top)
		p.ind--
	}
	p.line("default:")
	p.ind++
	p.region(rest, lp, top)
	p.ind--
	if lp != nil {
		lp.inSwitch = in
	}
	p.line("}")
}

// labelled puts lp's label before the text from at on, which is the loop's, where a `break` names it.
func (p *printer) labelled(lp *loopCtx, at int) {
	if !lp.named {
		return
	}
	s := p.b.String()
	p.b.Reset()
	p.b.WriteString(s[:at])
	p.b.WriteString(strings.Repeat("\t", p.ind) + p.labelOf(lp) + ":\n")
	p.b.WriteString(s[at:])
}

func (p *printer) labelOf(lp *loopCtx) string {
	if lp.label == 0 {
		p.labels++
		lp.label = p.labels
	}
	return fmt.Sprintf("loop%d", lp.label)
}
