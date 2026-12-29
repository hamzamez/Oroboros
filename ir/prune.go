package ir

import (
	"fmt"
	"strings"

	"github.com/hamzamez/oroboros/emit"
)

// Prune removes what nothing reads: a statement with no effect and no reader, a φ's component, a loop's variable that only itself
// is computed of. What is needed is the least set that holds what has an effect, what is claimed and what the function answers, and
// each needed value's operands. A loop stays: one that does not end is no value.
//
// WHAT IS ASKED OF ITS KIND IS NEEDED (asked, a builder's Asked): in a proof a header that claims nothing of the answer leaves it read by nothing, and it was gone, with all that made it, before the question was put
// (TestABodyThatMakesAnElementIsProvenAtItsSet).
func Prune(tg *emit.Target, body *Region, params []V, asked ...V) { prune(tg, body, false, asked...) }

// PruneDecided is Prune once every verdict is taken and counted: a loop the decision proved ends, doing nothing but compute
// results nothing reads, goes too. Before, the loop is the program's and its verdict is counted (5(c)).
func PruneDecided(tg *emit.Target, body *Region) { prune(tg, body, true) }

func prune(tg *emit.Target, body *Region, decided bool, asked ...V) {
	// NO CLAIM IS LOST HERE: each is proven, run or refused (claimsOwed), and one that goes with what holds it is none of these. The count a function is made with is taken after its first pruning, which it could
	// say nothing of
	if owed := claimsOwed(&Func{Body: body}); owed > 0 && !PlantPrunedClaimUnheard {
		defer func() {
			if n := claimsOwed(&Func{Body: body}); n != owed {
				panic(Refused{fmt.Sprintf("internal: %d claim(s) were owed and %d are left once what nothing reads is gone, so what they asked is not known (ir/prune.go)", owed, n)})
			}
		}()
	}
	needed(tg, body, decided, asked...).sweep(body)
}

// idleLoop is whether a loop of body ends, does nothing and has no result read: one PruneDecided drops.
func idleLoop(tg *emit.Target, body *Region) bool {
	p := needed(tg, body, true)
	for _, l := range p.quiet {
		if !p.guarded[l] {
			return true
		}
	}
	return false
}

// needed is what body needs.
func needed(tg *emit.Target, body *Region, decided bool, asked ...V) *pruner {
	p := &pruner{tg: tg, def: map[V]*Stmt{}, of: map[V]Pi{}, pis: map[V][]Pi{}, owner: map[V]*Stmt{}, need: map[V]bool{},
		guarded: map[*Stmt]bool{}, decided: decided}
	p.fx = EffectsOf(tg, body)
	p.index(body)
	p.roots(body, true)
	for _, v := range asked {
		p.mark(v)
	}
	p.drain()
	// A LOOP PROVEN TO END, WITH NO EFFECT IN IT, is a value: needed where a result of it is read, and then its guards, and
	// nothing otherwise (a pure term evaluated no times, ADR 0071). Its guards are marked once a result is.
	for changed := true; changed; {
		changed = false
		for _, l := range p.quiet {
			if !p.guarded[l] && p.anyNeeded(l.Res) {
				p.guarded[l] = true
				p.guards(l.Sub[0])
				p.drain()
				changed = true
			}
		}
	}
	return p
}

func (p *pruner) drain() {
	for len(p.work) > 0 {
		v := p.work[len(p.work)-1]
		p.work = p.work[:len(p.work)-1]
		p.operands(v)
	}
}

// applied marks what a λ that a call applies needs: its region answers its host.
func (p *pruner) applied(s *Stmt) {
	p.answers(s.Sub[0])
	for _, a := range s.Args {
		p.mark(a)
	}
}

// proof is whether s is a proof's own region, which no call is given and whose claims are owed all the same (eval/element.go).
func (p *pruner) proof(s *Stmt) bool { return s.Type == ProofRegion && !PlantProofPruned }

// PlantProofPruned drops a proof's region as a λ nobody applies, its claims with it, and PlantPrunedClaimUnheard says nothing of it: together `assert order.compare(a, b) == 0` was proven of any two tables, on a
// branch for a day (TestAProofIsNotPruned).
var PlantProofPruned, PlantPrunedClaimUnheard bool

// PlantUnappliedLambdaKept keeps a λ whose call is dropped (TestACallOfWhatNeverEndsStays).
var PlantUnappliedLambdaKept bool

func (p *pruner) anyNeeded(vs []V) bool {
	for _, v := range vs {
		if p.need[v] {
			return true
		}
	}
	return false
}

// quietLoop is a loop the decision proved ends and that does nothing but compute its results. PlantEndingLoopKept keeps
// every loop, as before.
//
// An assumption in it is no effect a run sees (the logic never prints): it goes with the loop.
func (p *pruner) quietLoop(s *Stmt) bool {
	if s.Op != OLoop || !s.Halts || !p.decided || PlantEndingLoopKept {
		return false
	}
	was := p.noAssume
	p.noAssume = true
	defer func() { p.noAssume = was }()
	return !p.acts(s.Sub[0])
}

// PlantIdleLoopLeft leaves a loop that ends and whose results nothing reads where the logic had no table of its own (TestALoopNothingReadsGoes).
var PlantIdleLoopLeft bool

// PlantEndingLoopKept keeps a loop whose results nothing reads, as before (TestTheLogicIsErased).
var PlantEndingLoopKept bool

type pruner struct {
	tg       *emit.Target
	fx       *Effects
	def      map[V]*Stmt
	of       map[V]Pi    // a π's value
	pis      map[V][]Pi  // what is known of a value on its arms, which the decision reads whoever else does
	owner    map[V]*Stmt // a loop's variable's loop
	need     map[V]bool
	work     []V
	quiet    []*Stmt        // the loops quietLoop admits, their guards marked once a result is needed
	guarded  map[*Stmt]bool // of them, those whose guards are marked
	noAssume bool           // an assumption is no root: what the computation alone needs (EraseGhosts)
	decided  bool           // every verdict taken and counted: an ending loop nothing reads goes (PruneDecided)
}

func (p *pruner) index(r *Region) {
	for _, q := range r.Pis {
		p.of[q.V] = q
		p.pis[q.Of] = append(p.pis[q.Of], q)
	}
	for i := range r.Stmts {
		s := &r.Stmts[i]
		for _, v := range s.Res {
			p.def[v] = s
		}
		if s.Op == OLoop {
			for _, v := range s.Sub[0].Params {
				p.owner[v] = s
			}
		}
		for _, sub := range s.Sub {
			p.index(sub)
		}
	}
	if r.T == TBranch {
		p.index(r.Then)
		p.index(r.Else)
	}
}

func (p *pruner) mark(v V) {
	if !p.need[v] {
		p.need[v] = true
		for _, q := range p.pis[v] {
			p.mark(q.V)
		}
		p.work = append(p.work, v)
	}
}

// effect says whether a statement is done whether or not it is read; one of regions is asked by them (acts).
func (p *pruner) effect(s *Stmt) bool {
	return len(s.Sub) == 0 && p.stays(p.fx.Stmt(s))
}

// stays is the condition put to an effect (effect.go): it is seen, or it is of the logic, whose claims are asked and whose assumptions are taken. While a loop's
// verdict is still to be counted, a loop stays.
func (p *pruner) stays(e Effect) bool {
	return e.Seen() || e.Asks() || e.Claims || e.Assumes && !p.noAssume || e.Loops && !p.decided
}

// actsAtEach is whether making a table does something at each index: it is then made though nothing reads it, as a loop that does something is
// run (effects.md §2). `t = alloc(array { { io.print_int(k); k } : k ∈ 0..3 }); 7` printed nothing. PlantTableActsDropped.
func (p *pruner) actsAtEach(s *Stmt) bool {
	return s.Op == OTabulate && !PlantTableActsDropped && p.acts(s.Sub[0])
}

// PlantTableActsDropped takes out a table nothing reads whatever making it does, as before (TestARulesEffectHappensOnce).
var PlantTableActsDropped bool

// acts says whether a region does anything.
func (p *pruner) acts(r *Region) bool { return p.stays(p.fx.Region(r)) }

// roots marks what is needed whoever reads it: outer says the region is the function's, whose exits are its answer.
func (p *pruner) roots(r *Region, outer bool) {
	for i := range r.Stmts {
		s := &r.Stmts[i]
		if p.effect(s) {
			for _, a := range s.Args {
				p.mark(a)
			}
		}
		switch s.Op {
		case OIf:
			if p.acts(s.Sub[0]) || p.acts(s.Sub[1]) {
				p.mark(s.Args[0])
			}
		case OTabulate:
			if p.actsAtEach(s) {
				p.mark(s.Args[0])
				p.answers(s.Sub[0])
			}
		case OFn: // MADE, NOT RUN: it is needed where the call it is given to is, and what it reads then (operands)
			if !p.proof(s) && !PlantUnappliedLambdaKept {
				continue
			}
			p.applied(s)
		}
		for _, sub := range s.Sub {
			p.roots(sub, false)
		}
		if s.Op == OLoop {
			if p.quietLoop(s) {
				p.quiet = append(p.quiet, s)
			} else {
				p.guards(s.Sub[0])
			}
		}
	}
	if outer {
		p.answers(r)
	}
	if r.T == TBranch {
		p.mark(r.Cond)
		p.roots(r.Then, false)
		p.roots(r.Else, false)
	}
}

func (p *pruner) answers(r *Region) {
	if r.T == TYield {
		for _, a := range r.Args {
			p.mark(a)
		}
	}
	if r.T == TBranch {
		p.answers(r.Then)
		p.answers(r.Else)
	}
}

// guards marks what decides where a loop goes.
func (p *pruner) guards(r *Region) {
	if r.T == TBranch {
		p.mark(r.Cond)
		p.guards(r.Then)
		p.guards(r.Else)
	}
}

// exits are a region's edges of one kind.
func exits(r *Region, t Term, f func(*Region)) {
	if r.T == t {
		f(r)
	}
	if r.T == TBranch {
		exits(r.Then, t, f)
		exits(r.Else, t, f)
	}
}

func at(vs []V, v V) int {
	for i, w := range vs {
		if w == v {
			return i
		}
	}
	return -1
}

// operands marks what v is computed of.
func (p *pruner) operands(v V) {
	if o, ok := p.of[v]; ok {
		p.mark(o.Of)
		p.mark(o.Other)
		return
	}
	if l := p.owner[v]; l != nil {
		j := at(l.Sub[0].Params, v)
		if j < len(l.Args) {
			p.mark(l.Args[j])
		}
		exits(l.Sub[0], TContinue, func(r *Region) { p.mark(r.Args[j]) })
		return
	}
	s := p.def[v]
	if s == nil {
		return
	}
	switch s.Op {
	case OIf:
		p.mark(s.Args[0])
		j := at(s.Res, v)
		for _, sub := range s.Sub {
			exits(sub, TYield, func(r *Region) { p.mark(r.Args[j]) })
		}
	case OLoop:
		j := at(s.Res, v)
		exits(s.Sub[0], TBreak, func(r *Region) { p.mark(r.Args[j]) })
	case OTabulate:
		p.mark(s.Args[0])
		p.answers(s.Sub[0])
	case OFn:
		p.applied(s)
		if !PlantUnappliedLambdaKept {
			p.roots(s.Sub[0], false)
		}
	default:
		for _, a := range s.Args {
			p.mark(a)
		}
	}
}

func keep(vs []V, ok []bool) []V {
	out := vs[:0:0]
	for i, v := range vs {
		if i < len(ok) && ok[i] {
			out = append(out, v)
		}
	}
	return out
}

func (p *pruner) needed(vs []V) []bool {
	ok := make([]bool, len(vs))
	for i, v := range vs {
		ok[i] = p.need[v]
	}
	return ok
}

func (p *pruner) sweep(r *Region) {
	var pis []Pi
	for _, q := range r.Pis {
		if p.need[q.V] {
			pis = append(pis, q)
		}
	}
	r.Pis = pis
	var out []Stmt
	for i := range r.Stmts {
		s := r.Stmts[i]
		live := p.effect(&s)
		for _, v := range s.Res {
			live = live || p.need[v]
		}
		switch s.Op {
		case OIf:
			live = live || p.acts(s.Sub[0]) || p.acts(s.Sub[1])
		case OLoop:
			live = live || !p.quietLoop(&s)
		case OTabulate:
			live = live || p.actsAtEach(&s)
		case OFn:
			live = live || p.proof(&s) || PlantUnappliedLambdaKept
		case OConst:
			// a π reads it, whose other side it is
			live = true
		}
		if !live {
			continue
		}
		switch s.Op {
		case OIf:
			ok := p.needed(s.Res)
			for _, sub := range s.Sub {
				exits(sub, TYield, func(r *Region) { r.Args = keep(r.Args, ok) })
			}
			s.Res = keep(s.Res, ok)
		case OLoop:
			ok := p.needed(s.Res)
			exits(s.Sub[0], TBreak, func(r *Region) { r.Args = keep(r.Args, ok) })
			s.Res = keep(s.Res, ok)
			ok = p.needed(s.Sub[0].Params)
			exits(s.Sub[0], TContinue, func(r *Region) { r.Args = keep(r.Args, ok) })
			s.Args = keep(s.Args, ok)
			s.Sub[0].Params = keep(s.Sub[0].Params, ok)
		}
		for _, sub := range s.Sub {
			p.sweep(sub)
		}
		out = append(out, s)
	}
	r.Stmts = out
	if r.T == TBranch {
		p.sweep(r.Then)
		p.sweep(r.Else)
	}
}

// THE LOGIC'S OWN TABLES ARE ERASED WITH IT (ADR 0049, ADR 0177 item 4). A table the computation never reads, written only for
// the claims (the merge sort's run tables, sorted-research §5), is needed by the assumptions alone once every claim is decided:
// an invariant's conjunct assumed at its loop's head reads it. EraseGhosts takes out each assumption whose formula reads such
// a table, the facts it gave being drawn already and true of what remains, and Prune then takes the table, its stores and its
// fill. An assumption over what the computation computes anyway stays: it costs nothing and later analyses read it.
// PlantGhostKept keeps every assumption. It answers whether it took any out.
func EraseGhosts(tg *emit.Target, f *Func) bool { return eraseGhosts(tg, f, false) }

// eraseCounters is EraseGhosts of the rest that costs something and that the computation does not need: A LOOP'S VARIABLE, an n that only `invariant s <= 65535 * n` reads, counted in each round; and WHAT NO WORD HOLDS, `2^62 * n`,
// which was held exactly and multiplied in each round (shrink-2026-12-20). Every verdict is taken, but the intervals read the assumption still, so it is taken out of a copy, kept where the decision proves as much without it. It
// answers the decision the program is judged and counted by, the one without the ghosts where they went: a claim's arithmetic is no operation of the program's. PlantCounterGhostKept.
func eraseCounters(tg *emit.Target, f *Func, checked bool, leg *Legality) *Legality {
	if PlantCounterGhostKept {
		return leg
	}
	any := false
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			any = any || r.Stmts[i].Op == OAssume
		}
	})
	if !any {
		return leg
	}
	g := f.Copy()
	keepsItsFact(tg, g)
	if !eraseGhosts(tg, g, true) {
		return leg
	}
	PruneDecided(tg, g.Body)
	l := Decide(tg, g, checked)
	if !noWorse(l, leg) {
		return leg
	}
	*f = *g
	return l
}

// keepsItsFact says on each operation what it has of a claim's own, the same operation of the same values (onevalue.go): the claim may go, and what was proven of the value is so without it. Left unsaid, `a + b - c - d` of a body
// was proven by its premise alone, which so stayed, held in two words, where `a + b - d - c`, proven by itself, let it go. PlantClaimsFactLeft.
func keepsItsFact(tg *emit.Target, f *Func) {
	if PlantClaimsFactLeft || len(f.facts) != f.NV() {
		return
	}
	from := earlier(f)
	if len(from) == 0 {
		return
	}
	spec := specOnly(f)
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if !countedOp(s) || s.Lemma || s.Type != "" || spec[s.Res[0]] || !isZ(f.Types[s.Res[0]]) {
				continue
			}
			if w, ok := from[s.Res[0]]; ok && spec[w] {
				if v := f.facts[s.Res[0]].v; !v.bot && v.within(ei(tg.Word.Lo), ei(tg.Word.Hi)) {
					s.Lemma, s.Type = true, rangeText(v)
				}
			}
		}
	})
}

// PlantClaimsFactLeft says nothing of them (TestAPremiseIsHeldAlikeWhateverTheBody).
var PlantClaimsFactLeft bool

// PlantCounterGhostKept computes what only a proven claim is of (TestAClaimComputesNothing).
var PlantCounterGhostKept bool

func eraseGhosts(tg *emit.Target, f *Func, counters bool) bool {
	if PlantGhostKept {
		return false
	}
	p := &pruner{tg: tg, def: map[V]*Stmt{}, of: map[V]Pi{}, pis: map[V][]Pi{}, owner: map[V]*Stmt{}, need: map[V]bool{},
		guarded: map[*Stmt]bool{}, noAssume: true, fx: EffectsOf(tg, f.Body)}
	p.index(f.Body)
	p.roots(f.Body, true)
	p.drain()
	ghost := func(root V) bool { // the formula reads a table the computation does not need
		seen := map[V]bool{}
		var walk func(v V) bool
		walk = func(v V) bool {
			if v < 0 || seen[v] {
				return false
			}
			seen[v] = true
			if !p.need[v] && int(v) < len(f.Types) {
				if t := unbuffer(f.Types[v]); strings.HasPrefix(t, "array ") {
					return true
				}
			}
			if p.need[v] {
				return false
			}
			if counters && (p.owner[v] != nil || int(v) < len(f.facts) && len(f.facts) == f.NV() && isZ(f.Types[v]) && !f.facts[v].v.bot &&
				!f.facts[v].v.within(ei(tg.Word.Lo), ei(tg.Word.Hi)) && !f.facts[v].v.within(ei(0), u64Max)) {
				return true
			}
			if o, ok := p.of[v]; ok {
				return walk(o.Of) || walk(o.Other)
			}
			if l := p.owner[v]; l != nil {
				j := at(l.Sub[0].Params, v)
				found := j < len(l.Args) && walk(l.Args[j])
				exits(l.Sub[0], TContinue, func(x *Region) {
					if j < len(x.Args) && walk(x.Args[j]) {
						found = true
					}
				})
				return found
			}
			s := p.def[v]
			if s == nil {
				return false
			}
			found := false
			yields := func(r *Region, t Term, j int) {
				exits(r, t, func(x *Region) {
					if j < len(x.Args) && walk(x.Args[j]) {
						found = true
					}
				})
			}
			switch s.Op { // what v is computed of, as operands reads it
			case OIf:
				found = walk(s.Args[0])
				for _, sub := range s.Sub {
					yields(sub, TYield, at(s.Res, v))
				}
			case OLoop:
				yields(s.Sub[0], TBreak, at(s.Res, v))
			default:
				for _, a := range s.Args {
					found = found || walk(a)
				}
			}
			return found
		}
		return walk(root)
	}
	// decided first and taken out after: the index points into the statements a removal moves
	drop := map[V]bool{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OAssume && len(s.Args) == 1 && ghost(s.Args[0]) {
				drop[s.Args[0]] = true
			}
		}
	})
	f.Walk(func(r *Region) {
		out := r.Stmts[:0]
		for _, s := range r.Stmts {
			if s.Op == OAssume && len(s.Args) == 1 && drop[s.Args[0]] {
				continue
			}
			out = append(out, s)
		}
		r.Stmts = out
	})
	took := len(drop) > 0
	return took
}

// PlantGhostKept keeps the assumptions that read the logic's own tables, and so the tables (TestTheLogicIsErased).
var PlantGhostKept bool
