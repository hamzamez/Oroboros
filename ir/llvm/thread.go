package llvm

import (
	"fmt"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
)

// A JUMP THAT ANSWERS ITS LOOP'S FIRST QUESTION GOES TO THE ANSWER (thread-2027-01-01).
//
// A loop whose body begins `x == c -> A; else -> B` over a variable x is two states, A and B, and the question which. A jump out of B that gives x a constant for which the answer is A is
// step ∘ again where the step is known: it is A at the values the jump gives. So it stores them in the loop's slots, as any jump, and goes to A and not to the question. A reads the loop's variables from the
// slots itself, since it is come to by two ways. Nothing is written twice, and no other jump changes.
//
// WHAT MAY BE PASSED OVER is what stands before the question: constants, what no code reads, and the comparison, which nobody reads but the branch.
//
// ONLY OUT OF THE OTHER ARM. A jump of A's own to A, or of A's to B beside B's to A, would make a round that does not pass the loop's head, a loop with two ways in (Hecht and Ullman 1974), which LLVM's loop
// passes leave alone. So of the two arms one is chosen, the first that the other jumps to so, and every round passes the head still.
//
// What it is for: a parser that notes `fail = 1` and goes round. The round that a letter matched and the round that it did not were one jump with the match added to both places, so that each step waited for the letter;
// apart, the machine guesses the match, as it does in C (`goto failed`).

// PlantEveryJumpAnswers takes any constant given to the variable for the answer, and PlantNoJumpAnswers has none (TestAJumpThatAnswersTheQuestion).
var PlantEveryJumpAnswers, PlantNoJumpAnswers bool

// answers finds f's jumps that answer their loop's first question: p.passes, each jump's region and the arm it goes to, and p.entered, that arm and its loop's variables.
func (p *printer) answers() {
	p.passes, p.entered, p.armOf = map[*ir.Region]*ir.Region{}, map[*ir.Region][]ir.V{}, map[*ir.Region]string{}
	if PlantNoJumpAnswers {
		return
	}
	defs, reads := map[ir.V]*ir.Stmt{}, map[ir.V]int{}
	p.f.Walk(func(r *ir.Region) {
		for _, a := range r.Args {
			reads[p.pl.Res(a)]++
		}
		if r.T == ir.TBranch {
			reads[p.pl.Res(r.Cond)]++
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, v := range s.Res {
				defs[v] = s
			}
			for _, a := range s.Args {
				reads[p.pl.Res(a)]++
			}
		}
	})
	p.f.Walk(func(r *ir.Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == ir.OLoop {
				p.answersOf(s.Sub[0], defs, reads)
			}
		}
	})
}

func (p *printer) answersOf(body *ir.Region, defs map[ir.V]*ir.Stmt, reads map[ir.V]int) {
	if body.T != ir.TBranch {
		return
	}
	cond := p.pl.Res(body.Cond)
	for i := range body.Stmts {
		s := &body.Stmts[i]
		if s.Op != ir.OConst && p.pl.Live(s) && !(len(s.Res) == 1 && s.Res[0] == cond && s.Op.IsCmp()) {
			return
		}
	}
	at := func(v ir.V) int {
		for k, q := range body.Params {
			if p.pl.Res(q) == p.pl.Res(v) {
				return k
			}
		}
		return -1
	}
	number := func(v ir.V) (int64, bool) {
		if d := defs[p.pl.Res(v)]; d != nil && d.Op == ir.OConst {
			if c, ok := ir.ConstValue(d.Lit); ok && c.IsInt64() {
				return c.Int64(), true
			}
		}
		return 0, false
	}
	// the question, of the variable at k: x op c, or x itself
	k, ask := at(body.Cond), func(v ir.V) (bool, bool) {
		if d := defs[p.pl.Res(v)]; d != nil && d.Op == ir.OConst && d.Lit != nil && d.Lit.Kind == core.KBool {
			return d.Lit.IsTrue(), true
		}
		return false, false
	}
	if k < 0 {
		q := defs[cond]
		if q == nil || !q.Op.IsCmp() || q.Name != "" || len(q.Args) != 2 || reads[cond] != 1 {
			return
		}
		c, ok := number(q.Args[1])
		if k = at(q.Args[0]); k < 0 || !ok {
			return
		}
		ask = func(v ir.V) (bool, bool) {
			x, ok := number(v)
			if !ok {
				return false, false
			}
			switch q.Op {
			case ir.OEq:
				return x == c || PlantEveryJumpAnswers, true
			case ir.ONe:
				return x != c, true
			case ir.OLt:
				return x < c, true
			case ir.OLe:
				return x <= c, true
			case ir.OGt:
				return x > c, true
			case ir.OGe:
				return x >= c, true
			}
			return false, false
		}
	}
	for _, yes := range []bool{true, false} {
		to, from := body.Then, body.Else
		if !yes {
			to, from = from, to
		}
		found := false
		jumps(from, func(j *ir.Region) {
			if a, known := ask(j.Args[k]); known && a == yes {
				p.passes[j], found = to, true
			}
		})
		if found {
			p.entered[to] = body.Params
			return
		}
	}
}

// jumps calls f for each jump in r that goes round the loop r is an arm of.
func jumps(r *ir.Region, f func(*ir.Region)) {
	if r.T == ir.TContinue {
		f(r)
	}
	if r.T == ir.TBranch {
		jumps(r.Then, f)
		jumps(r.Else, f)
	}
	for i := range r.Stmts {
		if s := &r.Stmts[i]; s.Op != ir.OLoop && s.Op != ir.OTabulate {
			for _, q := range s.Sub {
				jumps(q, f)
			}
		}
	}
}

// oneJump is whether a branch's two arms are both jumps that only compute, and one place to go to: what `selects` writes as one jump of chosen values.
func (p *printer) oneJump(r *ir.Region) bool {
	return p.speculable(r.Then, ir.TContinue) && p.speculable(r.Else, ir.TContinue) && p.passes[r.Then] == nil && p.passes[r.Else] == nil
}

// arm prints an arm of a branch. One that is come to past the question reads its loop's variables itself, under names of its own.
func (p *printer) arm(r *ir.Region, label string, x exits) {
	p.label(label)
	vars := p.entered[r]
	if len(vars) == 0 {
		p.region(r, x)
		return
	}
	before := map[ir.V]string{}
	for _, v := range p.read(vars) {
		if p.pl.Res(v) != v {
			continue
		}
		if n, had := p.names[v]; had {
			before[v] = n
		}
		p.names[v] = fmt.Sprintf("%%v%d%s", v, p.fresh("in"))
		p.line("%s = load %s, ptr %s", p.names[v], p.ty(v), p.slot(v))
	}
	p.region(r, x)
	for _, v := range vars {
		delete(p.names, v)
		if n, had := before[v]; had {
			p.names[v] = n
		}
	}
}
