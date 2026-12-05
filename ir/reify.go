package ir

import (
	"fmt"
	"strings"

	"oroboros/core"
	"oroboros/emit"
)

// A NORMAL FORM IS THE EVALUATOR'S RESIDUAL, READ BACK IN J (ADR 0212). Normalization by evaluation (Berger and
// Schwichtenberg 1991): the evaluator evaluates a definition with its parameters reflected as unknowns, and what it leaves, IR_A,
// is reified here into a term of the core, which core.ShowTerm prints in J. The reading is the reader's inverse on the IR's
// image: a region's values a block's bindings, `branch` and `if` an `if`, a `loop` a `loop` whose `continue` is `again` and
// whose `break` its value, a call its application, an integer operation its operator.
//
// WHERE A VALUE STANDS (ADR 0071 read backwards). The residual keeps each evaluation where it was written, so the reading
// only chooses which values are named:
//   - a value used once, by a statement of its own region or that region's exit, is written at its use, where moving it
//     there reorders no effect: a pure value always, an effect where every effect between it and its use moves with it,
//     in the order the residual made them;
//   - a value used twice or more, or used inside a nested region (an arm, a loop's body), is bound where it was made, under
//     the name the program gave it where the evaluator kept one (Stmt.Binder);
//   - a pure value nothing uses is gone already (Prune); an effect nothing uses is a statement.

// Reify is f's body as a core term: λ params. ⟦body⟧.
func Reify(tg *emit.Target, f *Func, params []string) *core.Term {
	r := &reifier{tg: tg, f: f, uses: usesNotPis(f), names: map[V]string{}, taken: map[string]bool{}, inl: map[V]*core.Term{},
		alias: map[V]V{}}
	ps := make([]string, len(f.Params))
	for i, p := range f.Params {
		n := ""
		if i < len(params) {
			n = params[i]
		}
		ps[i] = r.name(p, n)
	}
	return core.Fn(ps, r.region(f.Body))
}

type reifier struct {
	tg    *emit.Target
	f     *Func
	uses  map[V]int
	names map[V]string     // a bound value's name
	taken map[string]bool  // the names given
	inl   map[V]*core.Term // a value written at its use: its term
	alias map[V]V          // an ascription's value is its operand's
	fresh int
}

// name gives v a name: the program's where it has one and it is free, else one made fresh.
func (r *reifier) name(v V, want string) string {
	if n, ok := r.names[v]; ok {
		return n
	}
	if i := strings.Index(want, "#"); i > 0 { // a binder named apart along the scope chain (ADR 0036): its source name
		want = want[:i]
	}
	n := want
	for k := 1; n == "" || r.taken[n] || strings.HasPrefix(n, "#"); k++ {
		if want == "" || strings.HasPrefix(want, "#") {
			r.fresh++
			n = fmt.Sprintf("v%d", r.fresh)
			continue
		}
		n = fmt.Sprintf("%s%d", want, k)
	}
	r.taken[n] = true
	r.names[v] = n
	return n
}

// root is the value a π renames, through every π (spec §6).
func (r *reifier) root(v V) V {
	for {
		w, ok := r.alias[v]
		if !ok {
			return v
		}
		v = w
	}
}

// ref is the term a use of v reads: its term where written at its use, its name where bound.
func (r *reifier) ref(v V) *core.Term {
	for {
		w, ok := r.alias[v]
		if !ok {
			break
		}
		v = w
	}
	if t, ok := r.inl[v]; ok {
		return t
	}
	return core.Name(r.name(v, ""))
}

func (r *reifier) refs(vs []V) []*core.Term {
	out := make([]*core.Term, len(vs))
	for i, v := range vs {
		out[i] = r.ref(v)
	}
	return out
}

// effect says whether a statement does something whether or not it is read: Prune's rule, and a region that does.
func (r *reifier) effect(s *Stmt) bool {
	switch s.Op {
	case OCall:
		q, ok := r.tg.Prims[s.Name]
		return !ok || !q.Pure
	case ORequire, OAssume, OCellSet, OCellRef, OCellFresh, OCellGet, OSet, OInsert:
		return true
	case OIf, OLoop, OBuild, OBuildMap, OTabulate:
		for _, sub := range s.Sub {
			if r.acts(sub) {
				return true
			}
		}
	}
	return false
}

func (r *reifier) acts(g *Region) bool {
	if g == nil {
		return false
	}
	if g.T == TUnreachable {
		return true
	}
	for i := range g.Stmts {
		if r.effect(&g.Stmts[i]) {
			return true
		}
	}
	return g.T == TBranch && (r.acts(g.Then) || r.acts(g.Else))
}

// region is a region's value as a term: its bindings, then what its exit gives.
func (r *reifier) region(g *Region) *core.Term {
	// A π IS THE IDENTITY ON ITS VALUE (spec §6): the name an arm gives a compared value, no use of it
	for _, pi := range g.Pis {
		r.alias[pi.V] = pi.Of
	}
	// WHERE EACH VALUE OF THE REGION IS USED: by a statement of the region or inside its arms (that statement's index, the
	// exit's being len), each use as direct, inside a choice's arm, or inside a region that runs any number of times (a
	// loop's body, a λ's); a value used under two statements is used nowhere in particular (-1)
	const (
		direct = iota
		inArm
		inLoop
	)
	user, via := map[V]int{}, map[V]int{}
	note := func(v V, at, how int) {
		v = r.root(v)
		if old, ok := user[v]; ok && old != at {
			user[v] = -1
			return
		}
		user[v] = at
		via[v] = max(via[v], how)
	}
	var deep func(h *Region, at, how int)
	deep = func(h *Region, at, how int) {
		if h == nil {
			return
		}
		for _, pi := range h.Pis {
			r.alias[pi.V] = pi.Of
		}
		for _, s := range h.Stmts {
			for _, a := range s.Args {
				note(a, at, how)
			}
			for _, sub := range s.Sub {
				if s.Op == OIf {
					deep(sub, at, how)
				} else {
					deep(sub, at, inLoop)
				}
			}
		}
		for _, a := range h.Args {
			note(a, at, how)
		}
		if h.T == TBranch {
			note(h.Cond, at, how)
			deep(h.Then, at, how)
			deep(h.Else, at, how)
		}
	}
	for i, s := range g.Stmts {
		for _, a := range s.Args {
			note(a, i, direct)
		}
		for _, sub := range s.Sub {
			if s.Op == OIf {
				deep(sub, i, inArm)
			} else {
				deep(sub, i, inLoop)
			}
		}
	}
	exit := len(g.Stmts)
	for _, a := range g.Args {
		note(a, exit, direct)
	}
	if g.T == TBranch {
		note(g.Cond, exit, direct)
		deep(g.Then, exit, inArm)
		deep(g.Else, exit, inArm)
	}
	// WHICH VALUES ARE WRITTEN AT THEIR USE, decided use by use in the residual's order. A use evaluates its operands left to
	// right, each with the effects written into it first, and then itself: so the effects a written-in term does are a
	// sequence, and it may be written in only where that sequence is the residual's own order of those effects and no effect
	// that stays bound falls inside it. A pure operand that does no effect is always written in.
	inline := make([]bool, len(g.Stmts))
	def := map[V]int{} // the statement of this region that makes a value
	for i, s := range g.Stmts {
		for _, v := range s.Res {
			def[v] = i
		}
	}
	isEff := make([]bool, len(g.Stmts))
	for i := range g.Stmts {
		isEff[i] = r.effect(&g.Stmts[i])
	}
	seq := make([][]int, len(g.Stmts)) // the effects a statement written in does, in the order it does them
	operands := func(u int) []V {
		if u < len(g.Stmts) {
			return g.Stmts[u].Args
		}
		vs := append([]V(nil), g.Args...)
		if g.T == TBranch {
			vs = append(vs, g.Cond)
		}
		return vs
	}
	for u := 0; u <= len(g.Stmts); u++ {
		var cands []int
		for _, a := range operands(u) {
			a = r.root(a)
			i, ok := def[a]
			if !ok {
				continue
			}
			if s := &g.Stmts[i]; len(s.Res) != 1 || r.uses[a] != 1 || user[a] != u || via[a] != direct || s.Op == OThe {
				continue
			}
			// AN EFFECT THE PROGRAM BOUND STAYS BOUND (ADR 0071): its binder is where the work was written
			if s := &g.Stmts[i]; s.Binder != "" && (isEff[i] || len(seq[i]) > 0) && !PlantBoundEffectWrittenIn {
				continue
			}
			cands = append(cands, i)
		}
		order := func() []int {
			var o []int
			for _, c := range cands {
				if inline[c] {
					o = append(o, seq[c]...)
				}
			}
			if u < len(g.Stmts) && isEff[u] {
				o = append(o, u)
			}
			return o
		}
		for _, c := range cands {
			inline[c] = true
		}
		if o := order(); !effectsInOrder(o, isEff, u, len(g.Stmts)) && !PlantEffectsReordered {
			for _, c := range cands {
				if len(seq[c]) > 0 {
					inline[c] = false // bound where it was made, in the residual's order
				}
			}
		}
		if u < len(g.Stmts) {
			seq[u] = order()
		}
	}
	// A PURE VALUE USED ONCE, IN ONE ARM, is written there (ADR 0071: a pure argument is substituted where it is evaluated at
	// most once, and an arm runs at most once); never into a loop's body, which runs any number of times
	for i := range g.Stmts {
		s := &g.Stmts[i]
		if len(s.Res) == 1 && r.uses[s.Res[0]] == 1 && via[s.Res[0]] == inArm && user[s.Res[0]] >= 0 && !isEff[i] &&
			len(seq[i]) == 0 && s.Op != OThe && !PlantArmValueBound {
			inline[i] = true
		}
	}
	type binding struct {
		names []string
		term  *core.Term
	}
	var binds []binding
	for i := range g.Stmts {
		s := &g.Stmts[i]
		if (s.Op == OThe || s.Op == ORequire) && len(s.Args) >= 1 && len(s.Res) == 1 {
			r.alias[s.Res[0]] = s.Args[0] // an ascription, or a claim's obligation: a check, its value its operand
			continue
		}
		if (s.Op == ORequire || s.Op == OAssume) && len(s.Res) == 0 {
			continue
		}
		t := r.stmt(s)
		switch {
		case inline[i]:
			r.inl[s.Res[0]] = t
		case len(s.Res) == 1 && r.uses[s.Res[0]] == 0 && !isEff[i]:
			// a pure value nothing reads is no statement (Prune leaves an operand of what it took)
		case len(s.Res) == 0 || len(s.Res) == 1 && r.uses[s.Res[0]] == 0 && s.Binder == "":
			binds = append(binds, binding{[]string{"#_"}, t})
		case len(s.Res) == 1:
			binds = append(binds, binding{[]string{r.name(s.Res[0], s.Binder)}, t})
		default:
			ns := make([]string, len(s.Res))
			for k, v := range s.Res {
				ns[k] = r.name(v, "")
			}
			binds = append(binds, binding{ns, t})
		}
	}
	var val *core.Term
	switch g.T {
	case TYield, TBreak:
		val = r.tuple(r.refs(g.Args))
	case TContinue:
		val = core.App(core.Name("again"), r.refs(g.Args)...)
	case TBranch:
		val = core.App(core.Name("if"), r.ref(g.Cond), r.region(g.Then), r.region(g.Else))
	case TUnreachable:
		// the last statement never returns (ADR 0090): it is the region's value
		if n := len(binds); n > 0 {
			val, binds = binds[n-1].term, binds[:n-1]
		} else {
			val = core.App(core.Name("abandon"))
		}
	}
	for k := len(binds) - 1; k >= 0; k-- {
		b := binds[k]
		if len(b.names) == 1 {
			val = core.App(core.Fn(b.names, val), b.term)
		} else {
			val = core.App(b.term, core.Fn(b.names, val)) // a tuple's binding, (v (fn (a b) body))
		}
	}
	return val
}

// tuple is one value, or the tuple of several, or the unit.
func (r *reifier) tuple(ts []*core.Term) *core.Term {
	if len(ts) == 1 {
		return ts[0]
	}
	return core.Fn([]string{"#k"}, core.App(core.Name("#k"), ts...))
}

// operators are the integer operations' names in the core, which J prints infix.
var operators = map[Op]string{OAdd: "+", OSub: "-", OMul: "*", ODiv: "/", ORem: "%", OMod: "mod", OPow: "^", OAnd: "&",
	OOr: "|", OXor: "⊕", OShl: "<<", OShr: ">>", OEq: "=", ONe: "!=", OLt: "<", OLe: "<=", OGt: ">", OGe: ">=", OQuo: "÷"}

// stmt is the term a statement computes.
func (r *reifier) stmt(s *Stmt) *core.Term {
	args := r.refs(s.Args)
	if op, ok := operators[s.Op]; ok {
		return core.App(core.Name(op), args...)
	}
	switch s.Op {
	case OConst:
		return s.Lit
	case OCall:
		if s.Name == ApplyName {
			return core.App(args[0], args[1:]...)
		}
		return core.App(core.Name(s.Name), args...)
	case ONeg:
		return core.App(core.Name("-"), args...)
	case ONot:
		if len(s.Res) == 1 && r.f.Types[s.Res[0]] == "bool" {
			return core.App(core.Name("if"), args[0], core.Bool(false), core.Bool(true))
		}
		return core.App(core.Name("~"), args...)
	case OIf:
		return core.App(core.Name("if"), args[0], r.region(s.Sub[0]), r.region(s.Sub[1]))
	case OLoop:
		body := s.Sub[0]
		ps := make([]string, len(body.Params))
		for i, p := range body.Params {
			n := ""
			if i < len(body.Binders) {
				n = body.Binders[i]
			}
			ps[i] = r.name(p, n)
		}
		return core.App(core.Name("loop"), append([]*core.Term{core.Fn(ps, r.region(body))}, args...)...)
	case OFn:
		body := s.Sub[0]
		ps := make([]string, len(body.Params))
		for i, p := range body.Params {
			n := ""
			if i < len(body.Binders) {
				n = body.Binders[i]
			}
			ps[i] = r.name(p, n)
		}
		return core.Fn(ps, r.region(body))
	case OGlobal:
		return core.Name(s.Name)
	case OLen:
		return core.App(core.Name("len"), args...)
	case OIndex:
		return core.App(args[0], args[1:]...)
	case OArray:
		return core.App(core.Name("array"), args...)
	}
	return core.App(core.Name("#"+s.Op.String()), args...) // a form the reading has no J for yet, named as the IR names it
}

// effectsInOrder says the effects o, a written-in term's in the order it does them, keep the residual's order: increasing, and with
// every effect between the first of them and the use u among them, none that stays bound falling inside.
func effectsInOrder(o []int, isEff []bool, u, n int) bool {
	if len(o) == 0 {
		return true
	}
	in := map[int]bool{}
	for k, i := range o {
		if k > 0 && i <= o[k-1] {
			return false
		}
		in[i] = true
	}
	for j := o[0]; j < u && j < n; j++ {
		if isEff[j] && !in[j] {
			return false
		}
	}
	return true
}

// PlantEffectsReordered writes every effect used once at its use, whatever the order it then does them in: `a = shout(1);
// b = whisper(2); h(b, a)` reads back as h(whisper(2), shout(1)), the effects reversed (TestANormalFormKeepsTheEffectsOrder).
var PlantEffectsReordered bool

// usesNotPis is how many times each value is read, a π's renaming not counted: a π is the identity on its value (spec §6), its
// reads the reads of the value it renames.
func usesNotPis(f *Func) map[V]int {
	n := map[V]int{}
	of := map[V]V{}
	f.Walk(func(r *Region) {
		for _, pi := range r.Pis {
			of[pi.V] = pi.Of
		}
	})
	root := func(v V) V {
		for {
			w, ok := of[v]
			if !ok {
				return v
			}
			v = w
		}
	}
	f.Walk(func(r *Region) {
		for _, s := range r.Stmts {
			for _, a := range s.Args {
				n[root(a)]++
			}
		}
		for _, a := range r.Args {
			n[root(a)]++
		}
		if r.T == TBranch {
			n[root(r.Cond)]++
		}
	})
	return n
}

// PlantBoundEffectWrittenIn writes an effect the program bound at its use, `a = whisper(2); b = shout(1); h(a, b)` read back
// as h(whisper(2), shout(1)) (TestANormalFormKeepsWhereWorkWasWritten); PlantArmValueBound binds a pure value used once in an
// arm where it was made, `n = f(5); if c { n } else { 0 }`.
var PlantBoundEffectWrittenIn, PlantArmValueBound bool

// ApplyName is the residual application of an unknown, a parameter used as a function in a normal form (ADR 0212): its first
// argument is what is applied. Never in a compiled program.
const ApplyName = "#apply"
