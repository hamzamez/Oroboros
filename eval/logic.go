package eval

import (
	"fmt"
	"strings"

	"oroboros/core"
	"oroboros/ir"
)

// THE LOGIC'S MEANING OF A TREE (spec/eval.md §5): a formula or a term over the program's values, which never prints. It is the
// evaluator with another meaning for an unknown operation: no statement, a term.

type (
	// term is a term of the logic, prop a formula.
	term struct{ x *ir.Expr }
	prop struct{ p *ir.Prop }
)

// claimant collects a formula's operands.
type claimant struct {
	args []ir.V
	n    int
	base int // the places that were before the formula: what it may read and never write (ADR 0049)
}

func (c *claimant) arg(v ir.V) *ir.Expr {
	for i, a := range c.args {
		if a == v {
			return &ir.Expr{K: ir.EArg, I: i}
		}
	}
	c.args = append(c.args, v)
	return &ir.Expr{K: ir.EArg, I: len(c.args) - 1}
}

// undecided is a formula the logic has no form for.
type undecided struct{ what string }

// formula is t as a formula, and its operands; ok is false where the logic has no form for it.
func (e *ev) formula(t func() Val) (p *ir.Prop, args []ir.V, why string) {
	was := e.logic
	e.logic = &claimant{base: e.nloc}
	if was != nil { // a formula inside a formula writes none of the outer's places either
		e.logic.base = was.base
	}
	cur, st, outer, depth, defs, n := e.cur, e.store, len(e.outer), e.depth, e.defs, len(e.cur.Stmts)
	closed := e.cur.closed
	defer func() {
		c := e.logic
		e.logic = was
		if x := recover(); x != nil {
			e.cur, e.store, e.outer, e.depth, e.defs = cur, st, e.outer[:outer], depth, defs
			e.cur.Stmts = e.cur.Stmts[:n]
			e.cur.closed = closed
			switch x := x.(type) {
			case undecided:
				p, why = nil, x.what
				return
			case refusal:
				p, why = nil, x.msg
				return
			}
			panic(x)
		}
		args = c.args
	}()
	return e.propOf(t()), nil, ""
}

// require claims p where the program is.
func (e *ev) require(p *ir.Prop, args []ir.V, of, what string) {
	e.requireSaying(p, args, of, what, "", "")
}

// requireSaying owes p, saying say where it is not proven and false where its negation is (ir.Claim).
func (e *ev) requireSaying(p *ir.Prop, args []ir.V, of, what, say, false_ string) {
	if p.K == ir.PTrue {
		return
	}
	if PlantClaimUnsaid {
		say, false_ = "", ""
	}
	// A CONJUNCTION IS OWED WHOLE, AND NAMED BY THE CONJUNCT THAT FAILS: owed apart, φ ∧ ψ loses the strength induction draws
	// from the whole (freq's store, 0 <= d ∧ d < len(dt), inductive where d < len(dt) alone is not), so each conjunct's text
	// goes with it for the refusal to name (ir.Claim.Parts)
	var parts []string
	if p.K == ir.PAnd && say == "" {
		for _, q := range p.Subs {
			parts = append(parts, e.what(q, args))
		}
	}
	e.emit(ir.Stmt{Op: ir.ORequire, Args: args, Claim: &ir.Claim{P: p, Of: of, What: what, Assumed: e.given_ || e.decided(), Say: say, False: false_, Parts: parts}})
}

// requireParts owes a conjunction said by a sentence, each conjunct with its own text for the sentence to name the one that fails.
func (e *ev) requireParts(p *ir.Prop, args []ir.V, of, what, say, false_ string, parts []string, sayPart, falsePart string) {
	if PlantClaimUnsaid {
		e.requireSaying(p, args, of, what, say, false_)
		return
	}
	e.emit(ir.Stmt{Op: ir.ORequire, Args: args, Claim: &ir.Claim{P: p, Of: of, What: what, Assumed: e.given_ || e.decided(), Say: say, False: false_,
		Parts: parts, SayPart: sayPart, FalsePart: falsePart}})
}

// part is a conjunct as a refusal says it: an argument of SayPart's and FalsePart's %s, never a format, so its `%` is
// itself (the book's finding 313: `0 <= n %% 2`).
func part(s string) string {
	if PlantPartEscaped {
		return strings.ReplaceAll(s, "%", "%%")
	}
	return s
}

// PlantPartEscaped escapes a conjunct as a format again, so a refusal says `n %% 2`.
var PlantPartEscaped bool

// PlantClaimUnsaid says every claim by its formula alone, its kind unsaid (TestAClaimSaysItsKind).
var PlantClaimUnsaid bool

// assumeThat states p, proven elsewhere or a host's word.
func (e *ev) assumeThat(p *ir.Prop, args []ir.V, of string) {
	if p != nil && ir.PlantEnsureAffineUnread {
		p = withoutAffine(p)
	}
	if p == nil || p.K == ir.PTrue {
		return
	}
	e.emit(ir.Stmt{Op: ir.ORequire, Args: args, Claim: &ir.Claim{P: p, Of: of, Assumed: true, Theorem: e.theorem}})
}

// propOf is a value of the logic as a formula.
func (e *ev) propOf(v Val) *ir.Prop {
	switch v := v.(type) {
	case prop:
		return v.p
	case lit:
		if b, ok := truth(v); ok {
			if b {
				return ir.True
			}
			return ir.False
		}
	case dyn:
		return &ir.Prop{K: ir.PBool, L: e.logic.arg(e.name(v.v))}
	case term:
		return &ir.Prop{K: ir.PBool, L: v.x}
	}
	panic(undecided{"a formula is " + kind(v)})
}

// termOf is a value of the logic as a term.
func (e *ev) termOf(v Val) *ir.Expr {
	switch v := v.(type) {
	case term:
		return v.x
	case dyn:
		return e.logic.arg(e.name(v.v))
	case lit:
		switch v.t.Kind {
		case core.KInt:
			return ir.Const(v.t.Int)
		case core.KStr:
			return &ir.Expr{K: ir.ESym, X: fmt.Sprintf("%q", v.t.Str)}
		case core.KBool:
			if v.t.IsTrue() {
				return ir.Const(1)
			}
			return ir.Const(0)
		case core.KDec:
			return &ir.Expr{K: ir.ESym, X: v.t.String()}
		}
	case num:
		return ir.ConstBig(v.n)
	case tab:
		if len(v.cols) == 1 {
			return e.termOf(v.cols[0])
		}
	case mapv:
		return e.termOf(v.v)
	case absent:
		return ir.Const(0)
	case tup:
		if len(v.vs) == 0 {
			return ir.Const(0)
		}
	case prop:
		return &ir.Expr{K: ir.EIte, Cond: v.p, L: ir.Const(1), R: ir.Const(0)}
	case seg, rule, graph, shifted:
		panic(undecided{"a table of the compiler's, as a value"})
	}
	panic(undecided{"a term is " + kind(v)})
}

var logicOps = map[string]ir.ExprKind{"+": ir.EAdd, "-": ir.ESub, "*": ir.EMul, "/": ir.EDiv, "%": ir.ERem, "mod": ir.EMod}

// logicPrim is an operation as the logic means it.
func (e *ev) logicPrim(name string, as []Val) Val {
	if k, ok := logicOps[name]; ok && len(as) == 2 {
		if v, ok := fold(name, as); ok {
			return v
		}
		return term{ir.Binary(k, e.termOf(as[0]), e.termOf(as[1]))}
	}
	switch name {
	case core.ForallName, core.ExistsName:
		return e.quantified(name, as)
	case core.MemberName:
		return prop{e.inLifted(as)}
	case core.ImpliesName:
		return prop{ir.Implies(e.propOf(as[0]), e.propOf(as[1]))}
	case core.IffName:
		a, b := e.propOf(as[0]), e.propOf(as[1])
		return prop{ir.All(ir.Implies(a, b), ir.Implies(b, a))}
	case "len":
		return e.length(e.read(as[0]))
	case "..":
		return tup{as}
	case "inf", "sup":
		return e.end(name, as)
	case "table":
		return rule{as[0], as[1]}
	case "array":
		return graph{as}
	}
	if len(as) == 2 {
		if o, ok := cmpOf(name); ok {
			if v, ok := fold(name, as); ok {
				return v
			}
			return e.logicCompare(ir.Rel(o), as[0], as[1])
		}
	}
	switch local := name[strings.LastIndex(name, ".")+1:]; {
	case local == "&&" && len(as) == 2:
		return prop{ir.All(e.propOf(as[0]), e.propOf(as[1]))}
	case local == "||" && len(as) == 2:
		return prop{ir.Any(e.propOf(as[0]), e.propOf(as[1]))}
	case local == "!" && len(as) == 1:
		return prop{ir.Neg(e.propOf(as[0]))}
	}
	// A LAW OF THE HOST'S, g(f(x)) = x (emit/hostlaw.go): bytes_of_string of what string_of_bytes made of t is t, as t was then.
	// The laws are read in a claim and nowhere else; in the program b(s(t)) is a copy. encoding's NewEncoding of
	// string_of_bytes(rule) owed its alphabet's 64 distinct bytes of an opaque term.
	if len(as) == 1 {
		if f := e.tg.LawInverse(name); f != "" {
			if d, ok := e.read(as[0]).(dyn); ok && e.madeOf[d.v].f == f {
				return e.madeOf[d.v].x
			}
		}
	}
	if (strings.HasSuffix(name, "bytes_of_string") || strings.HasSuffix(name, "bytes-of-string")) && len(as) == 1 || name == "utf8-encode" {
		if l, ok := as[0].(lit); ok && l.t.Kind == core.KStr {
			return bytesOf(l.t.Str)
		}
	}
	p, known := e.tg.Prims[name]
	if !known && e.tg.Prims["go."+name].Name != "" { // a bare name in an axiom of Go's is of Go's own module
		return e.logicPrim("go."+name, as)
	}
	if !known && e.prog.logicKind(name) == "spec" {
		s := e.prog.spec(name)
		if len(as) != len(s.Params) {
			panic(undecided{fmt.Sprintf("%s is a function of %d, given %d", core.ShowName(name), len(s.Params), len(as))})
		}
		xs := make([]*ir.Expr, len(as))
		for i, a := range as {
			xs[i] = e.termOf(e.read(a))
		}
		return term{&ir.Expr{K: ir.ESym, X: name, Args: xs, Spec: s}}
	}
	if !known {
		if d := e.p.Defs[name]; d != nil {
			return e.apply(e.global(name), as)
		}
	}
	if known && p.Kind == "len" || e.tg.IsLengthName(name) && len(as) == 1 {
		return e.length(e.read(as[0]))
	}
	if known && p.Kind == "table" {
		return rule{as[0], as[1]}
	}
	if known && p.Kind == "array" {
		return graph{as}
	}
	if known && !p.Pure && p.Form == "#" && strings.HasPrefix(name, "#arrow:") {
		// an impure arrow's application: an unknown of its own, equal to no other (no congruence)
		e.unknownN++
		var xs []*ir.Expr
		for _, a := range as {
			xs = append(xs, e.termOf(e.read(a)))
		}
		return term{&ir.Expr{K: ir.ESym, X: fmt.Sprintf("%s#%d", name, e.unknownN), Args: xs}}
	}
	if known && !p.Pure && !p.Spec {
		panic(undecided{core.ShowName(name) + " has an effect, and a claim has none"})
	}
	// A FACT OF ONE CALL OF A CALLBACK IS NOT KEPT TO THE NEXT (ADR 0200 item 6): a loop's invariant holds past the point it is
	// proven at, and a spec is a fact of the call it is given in. PlantSpecInInvariant.
	if known && p.Spec && e.inInvariant && !PlantSpecInInvariant {
		e.refuse("%s is the logic's, and a loop's `invariant` holds it past the call it is a fact of (ADR 0200)", core.ShowName(name))
	}
	var xs []*ir.Expr
	for _, a := range as {
		xs = append(xs, e.termOf(e.read(a)))
	}
	return term{&ir.Expr{K: ir.ESym, X: name, Args: xs}}
}

// logicCompare is a comparison, a product's componentwise.
func (e *ev) logicCompare(rel string, a, b Val) Val {
	a, b = e.read(a), e.read(b)
	if rel == "eq" {
		switch x := a.(type) {
		case tup:
			if y, ok := b.(tup); ok && len(x.vs) == len(y.vs) {
				var ps []*ir.Prop
				for i := range x.vs {
					ps = append(ps, e.propOf(e.logicCompare(rel, x.vs[i], y.vs[i])))
				}
				return prop{ir.All(ps...)}
			}
		case rec:
			if y, ok := b.(rec); ok && len(x.vs) == len(y.vs) {
				var ps []*ir.Prop
				for i := range x.vs {
					ps = append(ps, e.propOf(e.logicCompare(rel, x.vs[i], y.vs[i])))
				}
				return prop{ir.All(ps...)}
			}
		}
		_, p1 := a.(prop)
		_, p2 := b.(prop)
		_, b1 := truth(a)
		_, b2 := truth(b)
		if p1 || p2 || b1 || b2 {
			x, y := e.propOf(a), e.propOf(b)
			return prop{ir.All(ir.Implies(x, y), ir.Implies(y, x))}
		}
	}
	return prop{ir.Cmp(rel, e.termOf(a), e.termOf(b))}
}

// quantified is ∀ x ∈ S : φ or ∃.
func (e *ev) quantified(name string, as []Val) Val {
	if len(as) != 2 {
		panic(undecided{"a quantifier of no body"})
	}
	if p, ok := e.each(name, as); ok {
		return prop{p}
	}
	e.logic.n++
	x := fmt.Sprintf("x%d", e.logic.n)
	v := term{&ir.Expr{K: ir.EVar, X: x}}
	dom := e.member(v, as[0])
	body := e.propOf(e.apply(as[1], []Val{v}))
	k := ir.PForall
	if name == core.ExistsName {
		k = ir.PExists
	}
	return prop{&ir.Prop{K: k, X: x, Subs: []*ir.Prop{dom, body}}}
}

// member is v ∈ S as a formula.
func (e *ev) member(v Val, s Val) *ir.Prop {
	switch s := s.(type) {
	case tup: // lo..hi
		if len(s.vs) == 2 {
			var ps []*ir.Prop
			if !openEnd(s.vs[0]) {
				ps = append(ps, ir.Cmp("le", e.termOf(s.vs[0]), e.termOf(v)))
			}
			if !openEnd(s.vs[1]) {
				ps = append(ps, ir.Cmp("le", e.termOf(v), e.termOf(s.vs[1])))
			}
			return ir.All(ps...)
		}
	case set:
		return e.inSet(v, s.ty)
	case lit:
		if s.t.Kind == core.KStr {
			return e.inSet(v, s.t.Str)
		}
	}
	panic(undecided{"a quantifier over " + kind(s)})
}

func openEnd(v Val) bool {
	g, ok := v.(glob)
	return ok && (g.name == "+inf" || g.name == "-inf")
}

// inSet is v ∈ ty as a formula: a range's ends, a product's components, a table's elements.
func (e *ev) inSet(v Val, ty string) *ir.Prop {
	ty = e.prog.denotes(ty)
	if cs := core.ProdTypes(ty); cs != nil {
		if t, ok := v.(tup); ok && len(t.vs) == len(cs) {
			var ps []*ir.Prop
			for i := range cs {
				ps = append(ps, e.inSet(t.vs[i], cs[i]))
			}
			return ir.All(ps...)
		}
		return ir.True
	}
	if core.IsRecord(ty) {
		if r, ok := v.(rec); ok {
			ls, ts := core.RecordFields(ty)
			var ps []*ir.Prop
			for i, l := range ls {
				ps = append(ps, e.inSet(e.get(r, l), ts[i]))
			}
			return ir.All(ps...)
		}
		return ir.True
	}
	if vr, ok := e.prog.variant(ty); ok && !PlantVariantSaysNothing {
		return e.inVariant(v, vr)
	}
	if lo, hi, ok := core.RangeEnds(ty); ok {
		var ps []*ir.Prop
		if lo != nil {
			ps = append(ps, ir.Cmp("ge", e.termOf(v), ir.ConstBig(lo)))
		}
		if hi != nil {
			ps = append(ps, ir.Cmp("le", e.termOf(v), ir.ConstBig(hi)))
		}
		return ir.All(ps...)
	}
	if ofNumbers(ty) {
		return e.inNumbers(v, ty)
	}
	if el := core.ArrayElem(ty); el != "" && e.prog.saysOf(el) {
		e.logic.n++
		x := fmt.Sprintf("x%d", e.logic.n)
		i := term{&ir.Expr{K: ir.EVar, X: x}}
		v = e.read(v)
		in := ir.All(ir.Cmp("le", ir.Const(0), i.x), ir.Cmp("lt", i.x, e.termOf(e.length(v))))
		return &ir.Prop{K: ir.PForall, X: x, Subs: []*ir.Prop{in, e.inSet(e.elementAt(v, i), el)}}
	}
	return ir.True
}

// elementAt is a table's element in a formula.
func (e *ev) elementAt(v Val, i term) Val {
	switch t := v.(type) {
	case rule:
		return e.apply(t.f, []Val{i})
	case seg:
		return e.elementAt(e.read(t.b), term{ir.Binary(ir.EAdd, e.termOf(t.lo), i.x)})
	}
	return e.logicAt(v, i)
}

// logicIf is a choice in the logic.
func (e *ev) logicIf(c Val, a, b func() Val) Val {
	p := e.propOf(c)
	x, y := a(), b()
	return e.logicChoice(p, x, y)
}

func (e *ev) logicChoice(p *ir.Prop, x, y Val) Val {
	switch u := x.(type) {
	case tup:
		if w, ok := y.(tup); ok && len(u.vs) == len(w.vs) {
			vs := make([]Val, len(u.vs))
			for i := range vs {
				vs[i] = e.logicChoice(p, u.vs[i], w.vs[i])
			}
			return tup{vs}
		}
	case rec:
		if w, ok := y.(rec); ok && len(u.vs) == len(w.vs) {
			vs := make([]Val, len(u.vs))
			for i := range vs {
				vs[i] = e.logicChoice(p, u.vs[i], w.vs[i])
			}
			return rec{u.labels, vs}
		}
	}
	if same(x, y, 1<<30) {
		return x
	}
	_, p1 := x.(prop)
	_, p2 := y.(prop)
	_, b1 := truth(x)
	_, b2 := truth(y)
	if p1 || p2 || b1 || b2 {
		a, b := e.propOf(x), e.propOf(y)
		return prop{ir.Any(ir.All(p, a), ir.All(ir.Neg(p), b))}
	}
	return term{&ir.Expr{K: ir.EIte, Cond: p, L: e.termOf(x), R: e.termOf(y)}}
}

// logicAt is a table's element in the logic.
func (e *ev) logicAt(t Val, i Val) Val {
	switch t := t.(type) {
	case tab:
		if t.strided {
			as := atoms(t.shape)
			vs := make([]Val, len(as))
			for c := range as {
				k := ir.Binary(ir.EAdd, ir.Binary(ir.EMul, ir.Const(int64(len(as))), e.termOf(i)), ir.Const(int64(c)))
				vs[c] = term{&ir.Expr{K: ir.EAt, L: e.termOf(t.cols[0]), R: k}}
			}
			return with(t.shape, vs)
		}
		vs := make([]Val, len(t.cols))
		for c := range t.cols {
			vs[c] = term{&ir.Expr{K: ir.EAt, L: e.termOf(t.cols[c]), R: e.termOf(i)}}
		}
		return with(t.shape, vs)
	case graph:
		// a literal's element, the choice on its index
		if len(t.vs) == 0 {
			return integer(0)
		}
		out := t.vs[len(t.vs)-1]
		for k := len(t.vs) - 2; k >= 0; k-- {
			out = e.logicChoice(ir.Cmp("eq", e.termOf(i), ir.Const(int64(k))), t.vs[k], out)
		}
		return out
	}
	return term{&ir.Expr{K: ir.EAt, L: e.termOf(t), R: e.termOf(i)}}
}

// logicName is a name a formula may read that a target need not have.
func logicName(n string) bool {
	_, op := logicOps[n]
	_, cmp := cmpOf(n)
	return op || cmp || core.IsFormulaHead(n)
}

// each is a quantifier over a few known elements, where what it says of each is known: a literal table's.
func (e *ev) each(name string, as []Val) (*ir.Prop, bool) {
	r, ok := as[0].(tup)
	if !ok || len(r.vs) != 2 {
		return nil, false
	}
	lo, ok1 := intOf(r.vs[0])
	hi, ok2 := intOf(r.vs[1])
	if !ok1 || !ok2 || !lo.IsInt64() || !hi.IsInt64() || hi.Int64()-lo.Int64() > 255 {
		return nil, false
	}
	all := name == core.ForallName
	for k := lo.Int64(); k <= hi.Int64(); k++ {
		p := e.propOf(e.apply(as[1], []Val{integer(k)}))
		switch {
		case p.K == ir.PTrue && !all:
			return ir.True, true
		case p.K == ir.PFalse && all:
			return ir.False, true
		case p.K != ir.PTrue && p.K != ir.PFalse:
			return nil, false
		}
	}
	if all {
		return ir.True, true
	}
	return ir.False, true
}

// made is a pure host function f and the argument x it was applied to.
type made struct {
	f string
	x Val
}

// PlantSpecInInvariant lets a spec stand in a loop's invariant (TestAWindowProcedureReadsWhatItIsLent).
var PlantSpecInInvariant bool

// withoutAffine is p with each conjunct that compares with an affine term, a sum or a difference, read as true: the fault
// ir.PlantEnsureAffineUnread plants where a host's ensure is assumed, File.Read's n <= hi - lo read as nothing
// (TestAnEnsuresAffineTermBoundsItsResult).
func withoutAffine(p *ir.Prop) *ir.Prop {
	affine := func(x *ir.Expr) bool { return x != nil && (x.K == ir.EAdd || x.K == ir.ESub) }
	switch p.K {
	case ir.PAnd:
		var subs []*ir.Prop
		for _, q := range p.Subs {
			subs = append(subs, withoutAffine(q))
		}
		return ir.All(subs...)
	case ir.PCmp:
		if affine(p.L) || affine(p.R) {
			return ir.True
		}
	}
	return p
}
