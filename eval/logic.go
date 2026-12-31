package eval

import (
	"fmt"
	"math/big"
	"slices"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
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
	elems []Val // the tables whose elements it speaks of as a set
	args  []ir.V
	n     int
	cases int               // how many more cases of the quantifier being run are staged, 0 where none is (quantified)
	of    map[string]string // the types of its variables, where they are known
	base  int               // the places that were before the formula: what it may read and never write (ADR 0049)
}

// arg is the operand v, named by the value it is. AN OPERAND HAS A PLACE ONCE THE CLAIM IS WHOLE (placed), since a term is kept by whoever was given it, a rule or a function made in the claim, and may be
// read in another: a rule's table is made before the claim that names it (ruled), and what its entries owe is a claim of its own. With its place in the first one's operands it was, in the second, an operand
// that was not there, and the compiler stopped (the folds' finding 2), or another value, of which something else was then proven. PlantOperandByPlace.
func (c *claimant) arg(v ir.V) *ir.Expr {
	for i, a := range c.args {
		if a == v {
			if PlantOperandByPlace {
				return &ir.Expr{K: ir.EArg, I: i}
			}
			return &ir.Expr{K: ir.EArg, I: int(v)}
		}
	}
	c.args = append(c.args, v)
	if PlantOperandByPlace {
		return &ir.Expr{K: ir.EArg, I: len(c.args) - 1}
	}
	return &ir.Expr{K: ir.EArg, I: int(v)}
}

// PlantOperandByPlace has a term speak of its operand by its place in the claim it was first in (TestATermIsOfItsValueInAnyClaim).
var PlantOperandByPlace bool

// placed is p with its operands by their places in args.
func (c *claimant) placed(p *ir.Prop) *ir.Prop {
	if PlantOperandByPlace {
		return p
	}
	at := make(map[int]int, len(c.args))
	for i, v := range c.args {
		at[int(v)] = i
	}
	return p.Placed(func(v int) int {
		i, ok := at[v]
		if !ok { // a term of another claim, of a value this one had not named
			i = len(c.args)
			at[v], c.args = i, append(c.args, ir.V(v))
		}
		return i
	})
}

// undecided is a formula the logic has no form for.
type undecided struct{ what string }

// formula is t as a formula, and its operands; ok is false where the logic has no form for it.
func (e *ev) formula(t func() Val) (p *ir.Prop, args []ir.V, why string) {
	was, around, held := e.logic, e.around, e.during
	e.logic = &claimant{base: e.nloc}
	if was != nil { // a formula inside a formula writes none of the outer's places either
		e.logic.base = was.base
	}
	if around != nil && !PlantOperandByPlace { // and names no variable of its
		e.logic.n = around.n
	}
	e.around = e.logic
	cur, st, outer, n := e.cur, e.store, len(e.outer), len(e.cur.Stmts)
	closed := e.cur.closed
	defer func() {
		c := e.logic
		e.logic, e.around = was, around
		if x := recover(); x != nil {
			e.cur, e.store, e.outer = cur, st, e.outer[:outer]
			e.back(held)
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
		p = c.placed(p)
		args = c.args
		if was == nil && !e.assuming && !e.owning && len(c.elems) > 0 && !e.cur.closed {
			e.owning = true
			for _, t := range c.elems {
				e.ownElements(t)
			}
			e.owning = false
		}
		if was == nil && !e.cur.closed { // owed or given
			for _, t := range c.elems {
				e.literalElements(t)
			}
		}
	}()
	return e.propOf(t()), nil, ""
}

// termSize is how many parts a term may have, written out, that a name in a claim stands for. TERMS ARE SHARED WHILE A CLAIM IS MADE AND WRITTEN OUT BY WHO READS IT: a point turned seventy times, each of its numbers used twice in the next, is a
// few hundred terms and 2^198 parts (raylib's games/roundelay/test.oro took 7 GB, 2026-12-30). A term grows so only through a name used twice, so it is asked where a name is bound. A loop in a claim had stopped it before, until one whose rounds
// are known was opened. What is more is proven at its elements, if it is, as what loops is (element.go): code shares what it computes. PlantTermOfAnySize.
const termSize = 1 << 16

// named asks it of what a function in a claim is given, or a loop's round.
func (e *ev) named(as []Val) {
	if e.logic == nil || PlantTermOfAnySize {
		return
	}
	for _, a := range as {
		for _, v := range atoms(a) {
			n, ok := termSize, true
			switch v := v.(type) {
			case term:
				ok = termWithin(v.x, &n)
			case prop:
				ok = within(v.p, &n)
			}
			if !ok {
				panic(undecided{termTooLong})
			}
		}
	}
}

// termTooLong is why such a claim has no formula, and byElements says whether it is asked at its elements, as one with a loop is.
const termTooLong = "it says too much, written out: a number in it is used more than once in the next, and that in the next, again and again"

func byElements(why string) bool {
	return why == loopInFormula || why == termTooLong || why == termAsValue && !PlantTermIsNoValue
}

// termAsValue is why a claim has no formula where something computed of its variables is given to what takes a value of the program's, a host's operation: at one element it is one.
const termAsValue = "a term of the logic as a value"

// PlantTermIsNoValue refuses such a claim, as before (TestATermGivenToAHostIsAskedAtTheElements).
var PlantTermIsNoValue bool

// PlantTermOfAnySize writes out any (TestATermInAClaimIsOfASize).
var PlantTermOfAnySize bool

// within counts p's parts off n, and stops where there are more.
func within(p *ir.Prop, n *int) bool {
	if p == nil {
		return true
	}
	if *n--; *n < 0 || !termWithin(p.L, n) || !termWithin(p.R, n) {
		return false
	}
	for _, s := range p.Subs {
		if !within(s, n) {
			return false
		}
	}
	return true
}

func termWithin(x *ir.Expr, n *int) bool {
	if x == nil {
		return true
	}
	if *n--; *n < 0 || !termWithin(x.L, n) || !termWithin(x.R, n) || !within(x.Cond, n) {
		return false
	}
	for _, a := range x.Args {
		if !termWithin(a, n) {
			return false
		}
	}
	return true
}

// require claims p where the program is.
func (e *ev) require(p *ir.Prop, args []ir.V, of, what string) {
	e.requireSaying(p, args, of, what, "", "")
}

// PlantPlainClaimOwed owes a claim of constants alone, `∀ k, 0 <= 97 && 97 <= 255`, so a loop that makes one is no loop staging runs (TestATableOfTextsIsReadInALoopThatIsRun).
var PlantPlainClaimOwed bool

// requireSaying owes p, saying say where it is not proven and false where its negation is (ir.Claim).
func (e *ev) requireSaying(p *ir.Prop, args []ir.V, of, what, say, false_ string) {
	if e.unneeded(p) {
		return
	}
	if p.K == ir.PTrue || !PlantPlainClaimOwed && p.Plain() {
		e.owedHere().Is()
		return
	}
	if PlantClaimUnsaid {
		say, false_ = "", ""
	}
	if p.K == ir.PAnd && slices.ContainsFunc(p.Subs, func(q *ir.Prop) bool { return q.K == ir.PSet }) { // a number in a set of its own is the numbers' passes' to answer, which read it alone
		var rest []*ir.Prop
		for _, q := range p.Subs {
			if q.K == ir.PSet {
				e.requireSaying(q, args, of, what, say, false_)
			} else {
				rest = append(rest, q)
			}
		}
		if len(rest) > 0 {
			e.requireSaying(ir.All(rest...), args, of, what, say, false_)
		}
		return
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
	k := e.keyOf(p, of, say)
	if !e.takes() && e.runsClaim(k, p, args, of, what, say, false_) {
		e.owedHere().Is()
		return
	}
	if q := e.sureOf(p); q != p && q.K == ir.PTrue { // nothing of it is sure in a draft
		return
	} else {
		p = q
	}
	e.emit(ir.Stmt{Op: ir.ORequire, Args: args, Claim: &ir.Claim{P: p, Of: of, What: what, Assumed: e.takes(), Theorem: e.believed, Say: say, False: false_, Parts: parts, Key: k, End: e.owedUnless()}})
}

// requireParts owes a conjunction said by a sentence, each conjunct with its own text for the sentence to name the one that fails.
func (e *ev) requireParts(p *ir.Prop, args []ir.V, of, what, say, false_ string, parts []string, sayPart, falsePart string) {
	if e.unneeded(p) {
		return
	}
	if PlantClaimUnsaid {
		e.requireSaying(p, args, of, what, say, false_)
		return
	}
	k := e.keyOf(p, of, say)
	if !e.takes() && e.runsClaim(k, p, args, of, what, say, false_) {
		e.owedHere().Is()
		return
	}
	if q := e.sureOf(p); q != p && q.K == ir.PTrue { // nothing of it is sure in a draft
		return
	} else {
		p = q
	}
	e.emit(ir.Stmt{Op: ir.ORequire, Args: args, Claim: &ir.Claim{P: p, Of: of, What: what, Assumed: e.takes(), Theorem: e.believed, Say: say, False: false_,
		Parts: parts, SayPart: sayPart, FalsePart: falsePart, Key: k, End: e.owedUnless()}})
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
	if e.unpaid {
		p = e.sureOf(p)
	}
	if p == nil || p.K == ir.PTrue || e.unneeded(p) {
		return
	}
	e.emit(ir.Stmt{Op: ir.ORequire, Args: args, Claim: &ir.Claim{P: p, Of: of, Assumed: true, Theorem: e.theorem || e.believed}})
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
	case seg, rule, graph, shifted, eitherOf:
		panic(undecided{"a table of the compiler's, as a value"})
	}
	if t, ok := v.(tup); ok && len(t.vs) == 2 { // a range in a formula is the pair of its ends
		panic(undecided{"a pair, or a range, stands where a number does"})
	}
	panic(undecided{"a term is " + kind(v)})
}

var logicOps = map[string]ir.ExprKind{"+": ir.EAdd, "-": ir.ESub, "*": ir.EMul, "/": ir.EDiv, "%": ir.ERem, "mod": ir.EMod}

// logicRat is foldRat in a claim: A CONSTANT OF ℚ IS AN ELEMENT OF ℚ in the logic as in the computation (ADR 0156, 0188), so + − ·
// and a comparison of two constants, a numeral among them, are their values. The logic's terms are ℤ's, and a numeral not folded
// was a symbol of its own, of which 980 <= 1000.0 was not proven: an invariant true on entry refused there (the book's finding 340,
// logicrat-2026-12-21). PlantLogicRationalSymbol.
func logicRat(name string, as []Val) (Val, bool) {
	if PlantLogicRationalSymbol {
		return nil, false
	}
	return foldRat(name, as)
}

// PlantLogicRationalSymbol leaves a numeral in a claim a symbol of its own, as before (TestAClaimFoldsItsNumerals).
var PlantLogicRationalSymbol bool

// noTruth refuses a truth where a number is: a formula written as a term is 1 or 0 (termOf), so `(a < b) + 1 == 2` was accepted of a claim, where the same in the program is refused.
func (e *ev) noTruth(name string, as []Val) {
	for _, a := range as {
		if _, is := a.(prop); (is || e.sortOf(e.read(a)) == "bool") && !PlantTruthIsANumber {
			panic(undecided{fmt.Sprintf("%s takes numbers, and is given a truth", core.ShowName(name))})
		}
		if e.isText(a) {
			panic(undecided{fmt.Sprintf("%s takes numbers, and is given a text", core.ShowName(name))})
		}
	}
}

// PlantTruthIsANumber reads a truth in a claim's arithmetic as 1 or 0 (TestAFunctionOfTheLogicIsATruth).
var PlantTruthIsANumber bool

// logicPrim is an operation as the logic means it.
func (e *ev) logicPrim(name string, as []Val) Val {
	if k, ok := logicOps[name]; ok && len(as) == 2 {
		if v, ok := fold(name, as); ok {
			return v
		}
		if v, ok := logicRat(name, as); ok {
			return v
		}
		e.noTruth(name, as)
		return term{ir.Binary(k, e.termOf(as[0]), e.termOf(as[1]))}
	}
	switch name {
	case core.ElemsName:
		if len(as) == 1 {
			return elemsOf{as[0]}
		}
		return prop{e.isElement(as[0], as[1])}
	case core.SuchName:
		return suchThat{as[0], as[1]}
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
	case core.IncludedName:
		return e.askedOfSets(as)
	case "..":
		return tup{vs: as}
	case "inf", "sup":
		return e.end(name, as)
	case "table":
		return e.ruleOf(as[0], as[1])
	case "array":
		return graph{as}
	}
	if len(as) == 2 {
		if o, ok := cmpOf(name); ok {
			if v, ok := fold(name, as); ok {
				return v
			}
			if v, ok := logicRat(name, as); ok {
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
	// AND g IS THE ENCODING ON Σ*, `ensure b == utf8_encode(s)`: of a String, a host's string of the program's own text, it is the language's name, so what a host says of its strings' bytes is said of the text's
	if len(as) == 1 && e.tg.LawEncodes(name) && e.sortOf(e.read(as[0])) == "string" && !PlantEncodingApart {
		name = "utf8-encode"
	}
	p, known := e.tg.Prims.Get(name)
	if !known && e.tg.Prims.At("go."+name).Name != "" { // a bare name in an axiom of Go's is of Go's own module
		return e.logicPrim("go."+name, as)
	}
	if !known && e.prog.logicKind(name) == "spec" {
		e.rightSorts(name, as)
		return e.symbolAt(name, as)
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
		return e.ruleOf(as[0], as[1])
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
		// A CALL THAT ANSWERS () AND WRITES NOTHING IT IS GIVEN IS (): its set has one value, so a claim knows it whatever the call does, as it knows `ignore(e)`'s (Ignore, eval.go). `{ io.print_int(w); w }` answers w.
		// One that may write a table, a cell or an object, or that calls a function, changes what the claim reads after it, and is undecided still. PlantDiscardInClaim.
		// And one into ∅ never answers: it is no value at all, `abandon` or a host's exit, so nothing is known of it (ADR 0090).
		if p.Kind == "stmt" && p.HostCall() && len(p.Results) == 0 && !PlantDiscardInClaim && onlyRead(p) && !e.tg.IsBottom(name) {
			return unit()
		}
		panic(undecided{core.ShowName(name) + " has an effect, and a claim has none"})
	}
	// A FACT OF ONE CALL OF A CALLBACK IS NOT KEPT TO THE NEXT (ADR 0200 item 6): a loop's invariant holds past the point it is
	// proven at, and a spec is a fact of the call it is given in. PlantSpecInInvariant.
	if known && p.Spec && e.inInvariant && !PlantSpecInInvariant {
		e.refuse("%s is the logic's, and a loop's `invariant` holds it past the call it is a fact of (ADR 0200)", core.ShowName(name))
	}
	law := e.prog.hostLaw(name, p, known)
	if known && law == nil && promises(e.tg, p) {
		if v, ok := e.ranHost(name, as); ok {
			return v
		}
		if e.byPromise {
			panic(undecided{loopInFormula})
		}
	}
	// A LIST WRITTEN AT A CALL IS THE CALL'S ARGUMENTS here too (ADR 0046 item 5): `Math.min(a, b)` is min of two, a symbol of a and b, and no function of a table.
	if n := len(as) - 1; known && p.Variadic && n >= 0 && law == nil && !PlantListIsATable {
		if l, ok := e.read(as[n]).(graph); ok {
			as = append(append([]Val(nil), as[:n]...), l.vs...)
		}
	}
	if _, bit := ir.LanguageOp[name]; bit {
		e.noTruth(name, as)
	} else if known {
		for i, a := range as {
			if i < len(p.Args) && !p.Variadic {
				e.givenKind(name, a, e.prog.denotes(p.Args[i]))
			}
		}
	}
	var xs []*ir.Expr
	for _, a := range as {
		xs = append(xs, e.termOf(e.read(a)))
	}
	return term{&ir.Expr{K: ir.ESym, X: name, Args: xs, Law: law}}
}

// PlantListIsATable leaves the list of a call in a claim a table, which the logic has no term for (TestAListIsTheCallsArguments).
var PlantListIsATable bool

// PlantEncodingApart has a host's bytes of a text be other bytes than the text's own (TestStringsAreInOrder).
var PlantEncodingApart bool

// hostLaw is what a host's pure function of integers promises of its value, as a law of its symbol (ir.Law), nil where it promises nothing the logic has a formula of.
func (p *Program) hostLaw(name string, h emit.Prim, known bool) *ir.Law {
	if !known || !h.Pure || h.Spec || h.Ensures == nil || len(h.Results) > 1 || len(h.Names) != len(h.Args) || PlantHostLawUnsaid {
		return nil
	}
	return p.lawOf(name, h, nil)
}

// promised is what a definition gives in a claim, v, as a value of its own with the definition's `ensure` known of it (ir.Law): F(x̄) = its body, and ψ(x̄, F(x̄)), a theorem where the definition's claim is proven once for every argument of its header's sets.
//
// WHERE THE BODY IS OPAQUE, a host's function applied in it, the `ensure` is all there is to know: `far(p, t[q])` unfolded to OnesCount64(p ⊕ t[q]), and that far promises a distance was left behind with its name, so a program that sorts by far proved by a lemma of its own what far says
// (near's counted). Where the body is arithmetic, unfolding says all of it, and it is unfolded as before. PlantDefinitionLawUnsaid.
func (e *ev) promised(f clo, as []Val, v Val) Val {
	sig := e.p.Sigs[f.def]
	x, ok := v.(term)
	if !ok || f.env != nil || sig == nil || sig.Stated() == nil || len(sig.Results) > 1 || len(sig.Params) != len(as) || PlantDefinitionLawUnsaid || !opaque(x.x) {
		return v
	}
	h := emit.Prim{Result: sig.Result, Where: sig.Written, Ensures: sig.Stated()}
	for _, q := range sig.Params {
		h.Names, h.Args = append(h.Names, q.Name), append(h.Args, q.Type)
	}
	for _, t := range append([]string{h.Result}, h.Args...) {
		if d := e.prog.denotes(t); d != "int" && !strings.HasPrefix(d, "int ") {
			return v
		}
	}
	if !PlantOpenDefinitionLaw && (e.prog.claim(f.def) != proven || !PlantPromiseOnItsBodysWord && !e.prog.stands(f.def)) {
		return v
	}
	l := e.prog.lawOf(f.def, h, f.lam.Body)
	if l == nil {
		return v
	}
	xs := make([]*ir.Expr, len(as))
	for i, a := range as {
		xs[i] = e.termOf(e.read(a))
	}
	return term{&ir.Expr{K: ir.ESym, X: f.def, Args: xs, Law: l}}
}

// PlantDefinitionLawUnsaid unfolds a definition in a claim and says nothing of what it promises. PlantOpenDefinitionLaw takes the promise of one whose claim is not proven once (TestADefinitionInAClaimKeepsItsPromise).
var PlantDefinitionLawUnsaid, PlantOpenDefinitionLaw bool

// stands is whether a definition's claim is proven with every claim its body makes. `claim` proves the first from the second, an assertion or a loop's invariant in the body being each call's to owe; and a claim that applies the definition makes no call. So `fn g(n ∈ 0..9) (r ∈ Int) ensure r == 5 { c = OnesCount64(n); assert c == 5; c }`
// was proven, by nobody's word but its own, and `assert g(k) == 5` with it (promisewhole-2026-12-22). PlantPromiseOnItsBodysWord.
func (p *Program) stands(name string) bool {
	if p.wholes[name] {
		return true
	}
	if ok, asked := p.standing[name]; asked {
		return ok
	}
	if p.standing == nil {
		p.standing = map[string]bool{}
	}
	p.standing[name] = false // asked of itself, it does not
	defer p.led.apart()()
	p.standing[name] = p.theorem(name, p.reads(name), func() bool { return p.proveWhole(name) })
	return p.standing[name]
}

// PlantPromiseOnItsBodysWord takes a definition's promise where its body's own claims are not proven, as before (TestADefinitionInAClaimKeepsItsPromise).
var PlantPromiseOnItsBodysWord bool

// opaque is whether a term applies a function the logic has no equation of.
func opaque(x *ir.Expr) bool {
	if x == nil {
		return false
	}
	if o, bit := ir.LanguageOp[x.X]; x.K == ir.ESym && x.Spec == nil && len(x.Args) > 0 && !(bit && o.IsBit()) {
		return true
	}
	for _, a := range append([]*ir.Expr{x.L, x.R}, x.Args...) {
		if opaque(a) {
			return true
		}
	}
	return false
}

// lawOf is a function's law, of its sets, its `where` and its `ensure`, and that it is its body where one is given.
func (p *Program) lawOf(name string, h emit.Prim, body Exp) *ir.Law {
	if l, ok := p.laws[name]; ok {
		return l
	}
	if p.laws == nil {
		p.laws = map[string]*ir.Law{}
	}
	p.laws[name] = nil // of itself it says nothing more
	for _, t := range append([]string{h.Result}, h.Args...) {
		if p.denotes(t) != "int" && !strings.HasPrefix(p.denotes(t), "int ") {
			return nil
		}
	}
	e := p.ev(&core.Sig{Result: "any", Unstated: true})
	e.cur = &region{Region: &ir.Region{T: ir.TYield}}
	l := &ir.Law{}
	var as []Val
	for _, q := range h.Names {
		q = ownVariable(q)
		l.Params = append(l.Params, q)
		as = append(as, term{&ir.Expr{K: ir.EVar, X: q}})
	}
	of := func(key string, t *core.Term, ns []string, vs []Val) *ir.Prop {
		var ps []*ir.Prop
		for _, c := range termConjuncts(t) {
			q, args, _ := e.formula(func() Val { return e.apply(e.over(name+key+c.String(), c, ns), vs) })
			if q == nil || len(args) > 0 {
				if key == "#where" { // where it holds has no formula, so neither has where the promise does
					return nil
				}
				continue
			}
			ps = append(ps, q)
		}
		return ir.All(ps...)
	}
	in := []*ir.Prop{}
	for i, a := range as {
		q, args, _ := e.formula(func() Val { return prop{e.inSet(a, h.Args[i])} })
		if q == nil || len(args) > 0 {
			return nil
		}
		in = append(in, q)
	}
	if h.Where != nil {
		w := of("#where", h.Where, h.Names, as)
		if w == nil {
			return nil
		}
		in = append(in, w)
	}
	l.In = ir.All(in...)
	l.Says = of("#law", h.Ensures, append(append([]string(nil), h.Names...), core.ResultName), append(append([]Val(nil), as...), term{&ir.Expr{K: ir.EVar, X: core.ResultName}}))
	if l.Says.K == ir.PTrue {
		return nil
	}
	if body != nil {
		q, args, _ := e.formula(func() Val {
			return prop{ir.Cmp("eq", &ir.Expr{K: ir.EVar, X: core.ResultName}, e.termOf(e.eval(body, &env{as, nil})))}
		})
		if q == nil || len(args) > 0 {
			return nil
		}
		l.Says = ir.All(q, l.Says)
	}
	p.laws[name] = l
	return l
}

// PlantHostLawUnsaid says of a host's function in a claim its set and not its promise (TestAHostsPromiseIsOfALibrarysFunction).
var PlantHostLawUnsaid bool

// ruled is a table a spec is applied to. A RULE IS A TABLE, and a spec of one is of its values: `h = array { a[i] % 10 : … }; assert sum(h, n) <= 9 * n` had no form, h being the
// compiler's own function and a formula's operands values of the program. It is named here as the table it is, before the claim, which is the only thing that reads it, so it is gone with the claim
// and nothing of it is computed (rules-2026-12-13). A rule over a formula's own variable is another table at each of its values, and has no name.
func (e *ev) ruled(v Val) Val {
	switch v.(type) {
	case rule, graph, seg, shifted:
	default:
		return v
	}
	was := e.logic
	e.logic = nil
	defer e.quiet()()
	defer func() {
		e.logic = was
		if x := recover(); x != nil {
			why := ""
			switch x := x.(type) {
			case refusal:
				why = x.msg
			case undecided:
				why = x.what
			default:
				panic(x)
			}
			panic(undecided{"a function of the logic is applied to a rule that is no table of the program's by itself, where one over a name the claim quantifies is another at each of its values: " + why})
		}
	}()
	// its ends as the formula says them, `0..len(t) - 1` in an `ensure`, computed
	switch r := v.(type) {
	case rule:
		v = rule{e.computed(r.n, was), r.f, r.at, r.into}
	case seg:
		r.lo, r.hi = e.computed(r.lo, was), e.computed(r.hi, was)
		v = r
	case graph:
		vs := make([]Val, len(r.vs))
		for i, x := range r.vs {
			vs[i] = e.computed(x, was)
		}
		v = graph{vs}
	}
	return e.alloc(v)
}

// computed is a term of a formula as the program computes it, its operands c's.
func (e *ev) computed(v Val, c *claimant) Val {
	t, ok := v.(term)
	if !ok {
		return v
	}
	var of func(x *ir.Expr) Val
	of = func(x *ir.Expr) Val {
		switch x.K {
		case ir.EConst:
			return num{x.N}
		case ir.EArg:
			if PlantOperandByPlace {
				return dyn{c.args[x.I]}
			}
			return dyn{ir.V(x.I)}
		case ir.ELen:
			return e.length(of(x.L))
		}
		for op, k := range logicOps {
			if k == x.K {
				return e.prim(op, []Val{of(x.L), of(x.R)})
			}
		}
		panic(undecided{termAsValue})
	}
	return of(t.x)
}

// PlantTextsUncompared leaves two texts written out to the prover, which has no rule of them: `"gc" == "gc"` did not follow (TestTwoTextsWrittenOutAreCompared).
var PlantTextsUncompared bool

// logicCompare is a comparison, a product's componentwise.
func (e *ev) logicCompare(rel string, a, b Val) Val {
	a, b = e.read(a), e.read(b)
	if rel == "eq" {
		switch x := a.(type) {
		case tup:
			if y, ok := b.(tup); ok && len(x.vs) == len(y.vs) {
				if by := e.slotsOf(x, y); by != nil && !PlantAbsenceComparedInAClaim {
					return prop{e.sameInjectionSaid(x, y, by)}
				}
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
		// TWO TEXTS WRITTEN OUT are one or are not, and the evaluator says which, as it does of a computation's
		if x, ok := a.(lit); ok && x.t.Kind == core.KStr && !PlantTextsUncompared {
			if y, ok := b.(lit); ok && y.t.Kind == core.KStr {
				if x.t.Str == y.t.Str {
					return prop{ir.All()}
				}
				return prop{ir.Any()}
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
	e.textBesideNumber(a, b)
	if rel != "eq" && rel != "ne" {
		e.noTruth(map[string]string{"lt": "<", "le": "<=", "gt": ">", "ge": ">="}[rel], []Val{a, b})
	}
	return prop{ir.Cmp(rel, e.termOf(a), e.termOf(b))}
}

// sameInjectionSaid is Δ of a sum as a formula, sameInjection's (call.go): the tags are the same, and the payloads where the tag selects one.
func (e *ev) sameInjectionSaid(x, y tup, by [][]int64) *ir.Prop {
	tag := x.vs[0]
	if _, ok := intOf(e.read(tag)); !ok {
		if _, ok := intOf(e.read(y.vs[0])); ok {
			tag = y.vs[0]
		}
	}
	ps := []*ir.Prop{e.propOf(e.logicCompare("eq", x.vs[0], y.vs[0]))}
	for j, tags := range by {
		p, q := e.read(x.vs[j+1]), e.read(y.vs[j+1])
		_, no1 := p.(absent)
		_, no2 := q.(absent)
		if no1 || no2 {
			continue // a side that never wrote the slot has no tag that selects it
		}
		var selected []*ir.Prop
		for _, t := range tags {
			selected = append(selected, e.propOf(e.logicCompare("eq", tag, integer(t))))
		}
		if on := ir.Any(selected...); on.K != ir.PFalse {
			ps = append(ps, ir.Implies(on, e.propOf(e.logicCompare("eq", p, q))))
		}
	}
	return ir.All(ps...)
}

// PlantAbsenceComparedInAClaim compares every slot of two values of a variant in a claim, as before: `either(a, 'none) == a` did not follow of an a read from a table, whose 'none's slot
// holds what it holds (TestTwoAbsencesAreOneInAClaim).
var PlantAbsenceComparedInAClaim bool

// quantified is ∀ x ∈ S : φ or ∃.
func (e *ev) quantified(name string, as []Val) Val {
	if len(as) != 2 {
		panic(undecided{"a quantifier of no body"})
	}
	if e.logic.cases > 0 { // within a quantifier run case by case
		if p, ok := e.each(name, as); ok {
			return prop{p}
		}
		return prop{e.quantifiedAt(name, as)}
	}
	run := func(cases int) (*ir.Prop, bool) {
		e.logic.cases = cases
		defer func() { e.logic.cases = 0 }()
		return e.each(name, as)
	}
	// A FEW CASES ARE STAGED, each then known; more are arithmetic, the formula built once and its cases run compiled (ir.Closed); and what that does not say is staged as far as it goes,
	// a table's reads or a definition of the logic's among them. PlantLawUncounted.
	if p, ok := run(2048); ok {
		return prop{p}
	}
	var p *ir.Prop
	var no any // what has no formula, where something has none
	func() {
		held := e.during
		defer func() {
			if x := recover(); x != nil {
				if _, ok := x.(undecided); !ok {
					panic(x)
				}
				e.back(held)
				no = x
			}
		}()
		p = e.quantifiedAt(name, as)
	}()
	if p != nil && !PlantLawUncounted {
		if holds, known := ir.Closed(p); known && holds {
			return prop{ir.True}
		} else if known {
			return prop{ir.False}
		}
		// AND A LAW OF BITS IS OF ONE BIT, however long the range (ir/onebit.go)
		if holds, known := ir.OfOneBit(p); known && holds {
			return prop{ir.True}
		} else if known {
			return prop{ir.False}
		}
	}
	if PlantLawUncounted && p != nil {
		return prop{p}
	}
	if q, ok := run(1 << 20); ok {
		return prop{q}
	}
	if p == nil {
		panic(no)
	}
	return prop{p}
}

// PlantLawUncounted leaves a law over a finite range to the prover's procedures, which have no product modulo a number (TestALawOverARangeIsItsCases).
var PlantLawUncounted bool

// quantifiedAt is the quantifier's formula at a variable.
func (e *ev) quantifiedAt(name string, as []Val) *ir.Prop {
	// ∀ u ∈ elems(t) : φ(u) IS ∀ k ∈ 0..len(t) - 1 : φ(t[k]), and ∃ alike, the quantifier along t : [0, n) → S, its image's: where it is owed. Where it is
	// assumed, u ∈ elems(t) is a predicate of t and u with t's reads in it (isElement), which says no more: what is proven of every set that
	// holds t's elements is proven of the least (ADR 0231)
	if s, ok := as[0].(elemsOf); ok && !e.assuming {
		e.logic.n++
		k := term{&ir.Expr{K: ir.EVar, X: fmt.Sprintf("x%d", e.logic.n)}}
		t := e.read(s.t)
		if in := e.among(t, k); in != nil {
			kind := ir.PForall
			if name == core.ExistsName {
				kind = ir.PExists
			}
			return &ir.Prop{K: kind, X: k.x.X, Subs: []*ir.Prop{in, e.propOf(e.apply(as[1], []Val{k}))}}
		}
		dom := ir.All(ir.Cmp("le", ir.Const(0), k.x), ir.Cmp("lt", k.x, e.termOf(e.length(t))))
		kind := ir.PForall
		if name == core.ExistsName {
			kind = ir.PExists
		}
		return &ir.Prop{K: kind, X: k.x.X, Subs: []*ir.Prop{dom, e.propOf(e.apply(as[1], []Val{e.elementAt(t, k)}))}}
	}
	if p := e.overFew(name, as); p != nil {
		return p
	}
	var xs []string
	v := e.anElement(e.rowsIn(as[0]), &xs)
	if t, ok := v.(term); ok && len(xs) == 1 && e.logic.of[xs[0]] == "" {
		if base, _, ok := e.conditioned(as[0]); ok {
			e.ofType(t, base)
		}
	}
	k := ir.PForall
	if name == core.ExistsName {
		k = ir.PExists
	}
	if len(xs) == 0 { // of the unit
		if p := e.propOf(e.apply(as[1], []Val{v})); k == ir.PForall {
			return ir.Implies(e.member(v, as[0]), p)
		} else {
			return ir.All(e.member(v, as[0]), p)
		}
	}
	p := &ir.Prop{K: k, X: xs[len(xs)-1], Subs: []*ir.Prop{e.member(v, as[0]), e.propOf(e.apply(as[1], []Val{v}))}}
	for i := len(xs) - 2; i >= 0; i-- {
		p = &ir.Prop{K: k, X: xs[i], Subs: []*ir.Prop{ir.True, p}}
	}
	return p
}

// rowsIn is the set of rows a quantifier ranges over, or a pattern's proof at an element, "" where it is of single values.
func (e *ev) rowsIn(s Val) string {
	base, _, ok := e.conditioned(s)
	if base = e.prog.denotes(base); !ok || PlantElementAnInteger || core.ProdTypes(base) == nil && !core.IsRecord(base) {
		return ""
	}
	return base
}

// anElement is any element of a set, its variables added to xs: AN ELEMENT OF A PRODUCT IS ITS PARTS, ∀ p ∈ A × B : φ(p) being ∀ a ∈ A : ∀ b ∈ B : φ(a, b). One variable for a record had no fields, so a law over records
// was not decided, `c ∈ order.Preorder(Job)` given an order by a field.
func (e *ev) anElement(ty string, xs *[]string) Val {
	ls, ts := core.RecordFields(ty)
	if !core.IsRecord(ty) {
		ls, ts = nil, core.ProdTypes(ty)
	}
	if ts == nil && ls == nil && ty != core.UnitType {
		e.logic.n++
		x := fmt.Sprintf("x%d", e.logic.n)
		*xs = append(*xs, x)
		v := term{&ir.Expr{K: ir.EVar, X: x}}
		e.ofType(v, ty)
		return v
	}
	vs := make([]Val, len(ts))
	for i, t := range ts {
		vs[i] = e.anElement(e.prog.denotes(t), xs)
	}
	if ls != nil {
		return rec{ls, vs}
	}
	return tup{vs: vs}
}

// overFew is the quantifier over a set of few elements that no line says anything of, nil over another. A QUANTIFIER'S VARIABLE IS ANY NUMBER BUT FOR WHAT ITS SET SAYS OF IT, and a set that says nothing may be read so only
// where it has elements without end, as the texts do. Of Bool nothing was said, and `∃ x ∈ Bool : ∃ y ∈ Bool : ∃ w ∈ Bool : x != y && y != w && x != w` was proven (wrong-answers, 2026-12-29). Bool is its two
// cases; rows of nothing else have no line here, and the claim is not decided.
func (e *ev) overFew(name string, as []Val) *ir.Prop {
	if PlantBoolAnyNumber {
		return nil
	}
	var conds []Val
	base := as[0]
	for s, ok := base.(suchThat); ok; s, ok = base.(suchThat) {
		conds, base = append(conds, s.phi), s.base
	}
	var ty string
	switch s := base.(type) {
	case set:
		ty = s.ty
	case lit:
		if s.t.Kind == core.KStr {
			ty = s.t.Str
		}
	}
	if ty = e.prog.denotes(ty); !ofTruths(ty) {
		return nil
	}
	if ty != "bool" {
		panic(undecided{"a quantifier over " + core.ShowSet(ty) + ", which has few elements"})
	}
	var ps []*ir.Prop
	for _, b := range []bool{true, false} {
		v := lit{core.Bool(b)}
		p := e.propOf(e.apply(as[1], []Val{v}))
		for _, c := range conds {
			if in := e.propOf(e.apply(c, []Val{v})); name == core.ForallName {
				p = ir.Implies(in, p)
			} else {
				p = ir.All(in, p)
			}
		}
		ps = append(ps, p)
	}
	if name == core.ForallName {
		return ir.All(ps...)
	}
	return ir.Any(ps...)
}

// ofTruths is whether a set is Bool, or rows of nothing else.
func ofTruths(ty string) bool {
	ps := core.ProdTypes(ty)
	if ps == nil {
		_, ps = core.RecordFields(ty)
	}
	if ps == nil {
		return ty == "bool"
	}
	return !slices.ContainsFunc(ps, func(p string) bool { return !ofTruths(p) })
}

// PlantBoolAnyNumber reads a variable over Bool as any number, as before (TestAQuantifierOverBoolIsItsTwoCases).
var PlantBoolAnyNumber bool

// member is v ∈ S as a formula.
func (e *ev) member(v Val, s Val) *ir.Prop {
	switch s := s.(type) {
	case tup: // lo..hi
		if len(s.vs) == 2 {
			e.textBesideNumber(v, integer(0))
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
	case elemsOf:
		return e.isElement(s.t, v)
	case suchThat:
		if PlantConditionUnread {
			return e.member(v, s.base)
		}
		return ir.All(e.member(v, s.base), e.propOf(e.apply(s.phi, []Val{v})))
	case lit:
		if s.t.Kind == core.KStr {
			return e.inSet(v, s.t.Str)
		}
	}
	panic(undecided{"a quantifier over " + kind(s)})
}

// among is x ∈ {v₁, …, vₙ}, t a literal table of integers written out, nil where it is another: one of so many values, between the least and the greatest of them.
// Read at an index, each element is a choice of n, and the law of an order, of three of them, n³ terms: forty numbers sorted took gigabytes
// (preorderlaw-2026-12-12). PlantLiteralByIndex.
func (e *ev) among(t, x Val) *ir.Prop {
	g, ok := t.(graph)
	if !ok || len(g.vs) == 0 || PlantLiteralByIndex {
		return nil
	}
	var ns []*big.Int
	seen := map[string]bool{}
	for _, v := range g.vs {
		n, ok := intOf(v)
		if !ok {
			return nil
		}
		if !seen[n.String()] {
			seen[n.String()] = true
			ns = append(ns, n)
		}
	}
	sort.Slice(ns, func(i, j int) bool { return ns[i].Cmp(ns[j]) < 0 })
	var one []*ir.Prop
	for _, n := range ns {
		one = append(one, ir.Cmp("eq", e.termOf(x), ir.ConstBig(n)))
	}
	return ir.All(ir.Cmp("le", ir.ConstBig(ns[0]), e.termOf(x)), ir.Cmp("le", e.termOf(x), ir.ConstBig(ns[len(ns)-1])), ir.Any(one...))
}

// PlantLiteralElemsLost says nothing of an element of a literal table (TestAClaimOfALiteralTable).
var PlantLiteralElemsLost bool

// PlantLiteralByIndex reads a literal table's element in a claim by its index (TestASortIsOfALiteralTable).
var PlantLiteralByIndex bool

// elemsOf is a table's elements, as a set.
type elemsOf struct{ t Val }

// suchThat is a set with a condition, { x ∈ base : phi(x) }.
type suchThat struct{ base, phi Val }

// PlantConditionUnread takes such a set for its base (TestALawIsSaidOnce).
var PlantConditionUnread bool

// isElement is u ∈ elems(t), a predicate the logic knows of what it is told: an element read of t is one (elementsOf), and what is moved is.
func (e *ev) isElement(t, u Val) *ir.Prop {
	// a literal table's are its integers: no term of the logic names it, so a promise that said `r[p] ∈ elems(t)` of one was lost (litspec-2026-12-19). PlantLiteralElemsLost.
	if in := e.among(e.read(t), u); in != nil && !PlantLiteralElemsLost {
		return in
	}
	// of a segment, by its range: {b[k] : k ∈ lo..hi - 1}, the table b's own symbol with its ends (content.go, members)
	if s, ok := e.read(t).(seg); ok {
		b := e.read(s.b)
		e.logic.elems = append(e.logic.elems, b)
		return ir.Cmp("eq", &ir.Expr{K: ir.ESym, X: core.ElemsName, Args: []*ir.Expr{e.termOf(b), e.termOf(s.lo), e.termOf(s.hi), e.termOf(u)}}, ir.Const(1))
	}
	e.logic.elems = append(e.logic.elems, e.read(t))
	return ir.Cmp("eq", &ir.Expr{K: ir.ESym, X: core.ElemsName, Args: []*ir.Expr{e.termOf(e.read(t)), e.termOf(u)}}, ir.Const(1))
}

// elementsOf states of each table whose elements a header speaks of that they are: ∀ k ∈ 0..len(t) - 1 : t[k] ∈ elems(t).
func (e *ev) elementsOf(sig *core.Sig, as []Val) {
	if sig == nil || sig.Written == nil || PlantElementsUnstated {
		return
	}
	for i, q := range sig.Params {
		if core.ArrayElem(q.Type) == "" || !core.SpeaksOfElems(sig.Written, q.Name) {
			continue
		}
		t := e.read(as[i])
		e.ownElements(t)
		if n, ok := tableOf(t); ok {
			if e.saidElems == nil {
				e.saidElems = map[ir.V]bool{}
			}
			e.saidElems[n] = true // said once, at the head
		}
	}
}

// ownElements states of a table that each element of it is one.
func (e *ev) ownElements(t Val) {
	n, ok := tableOf(t)
	if !ok || e.saidElems[n] || PlantElementsUnstated {
		return
	}
	p, args, _ := e.formula(func() Val {
		k := term{&ir.Expr{K: ir.EVar, X: "k"}}
		dom := ir.All(ir.Cmp("le", ir.Const(0), k.x), ir.Cmp("lt", k.x, e.termOf(e.length(t))))
		return prop{&ir.Prop{K: ir.PForall, X: "k", Subs: []*ir.Prop{dom, e.isElement(t, e.elementAt(t, k))}}}
	})
	e.assumeThat(p, args, "#elems")
}

// literalElements says what the elements of a table written out are, ∀ x : x ∈ elems(t) ⇒ x is one of its integers. A call makes a literal a table of the program before its promise is read, which says `r[p] ∈ elems(t)` of
// that table, and `r[0] == 87 || r[0] == 503` was open (litelem-2026-12-20). Once a table, where a formula first speaks of its elements. PlantMadeElementsUnsaid.
func (e *ev) literalElements(t Val) {
	n, ok := tableOf(t)
	g, made := e.literalOf[n]
	if !ok || !made || PlantMadeElementsUnsaid {
		return
	}
	delete(e.literalOf, n)
	p, args, _ := e.formula(func() Val {
		x := term{&ir.Expr{K: ir.EVar, X: "x"}}
		in := e.among(g, x)
		if in == nil {
			panic(undecided{"not of integers"})
		}
		return prop{&ir.Prop{K: ir.PForall, X: "x", Subs: []*ir.Prop{e.isElement(t, x), in}}}
	})
	e.assumeThat(p, args, "#elems")
}

// PlantMadeElementsUnsaid says nothing of what a table made of a literal holds (TestAClaimOfALiteralTable).
var PlantMadeElementsUnsaid bool

// tableOf is the value a table is, where it is one column.
func tableOf(t Val) (ir.V, bool) {
	if t, ok := t.(tab); ok && len(t.cols) == 1 {
		if d, ok := t.cols[0].(dyn); ok {
			return d.v, true
		}
	}
	return 0, false
}

// PlantElementsUnstated says nothing of a table's own elements (TestASortOwesAnOrderOfItsElements).
var PlantElementsUnstated bool

func openEnd(v Val) bool {
	g, ok := v.(glob)
	return ok && (g.name == "+inf" || g.name == "-inf")
}

// inSet is v ∈ ty as a formula: a range's ends, a product's components, a table's elements.
func (e *ev) inSet(v Val, ty string) *ir.Prop {
	ty = e.prog.denotes(ty)
	if c, ok := v.(eitherOf); ok {
		if PlantOneArmsSetOwed {
			return ir.Any(ir.Neg(c.p), e.inSet(c.x, ty))
		}
		return ir.All(ir.Any(ir.Neg(c.p), e.inSet(c.x, ty)), ir.Any(c.p, e.inSet(c.y, ty)))
	}
	if cs := core.ProdTypes(ty); cs != nil {
		if t, ok := v.(tup); ok && len(t.vs) == len(cs) {
			var ps []*ir.Prop
			for i := range cs {
				ps = append(ps, e.inSet(t.vs[i], cs[i]))
			}
			return ir.All(ps...)
		}
		return e.unsaid(v, ty)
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
		return e.unsaid(v, ty)
	}
	if vr, ok := e.prog.variant(ty); ok && !PlantVariantSaysNothing && !PlantVariantHasNoLine {
		return e.inVariant(v, vr)
	}
	if lo, hi, ok := core.RangeEnds(ty); ok {
		e.textBesideNumber(v, integer(0))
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
	// A MAP'S VALUES ARE A TABLE'S ELEMENTS, vals(m) = m ∘ keys(m) (ADR 0197 item 3; ir/mapcontent.go)
	if _, x, ok := core.MapTypes(unbuffer(ty)); ok && e.prog.saysOf(x) {
		if PlantMapValuesUnowed {
			return ir.All()
		}
		switch m := e.read(v).(type) {
		case mapLit:
			var ps []*ir.Prop
			for _, r := range m.rows {
				ps = append(ps, e.inSet(e.read(r[1]), x))
			}
			return ir.All(ps...)
		case mapv:
			if m.shape == nil { // nothing is in it
				return ir.All()
			}
			e.logic.n++
			n := fmt.Sprintf("x%d", e.logic.n)
			i := term{&ir.Expr{K: ir.EVar, X: n}}
			in := ir.All(ir.Cmp("le", ir.Const(0), i.x), ir.Cmp("lt", i.x, e.termOf(e.length(m))))
			return &ir.Prop{K: ir.PForall, X: n, Subs: []*ir.Prop{in, e.inSet(e.logicAt(m, i), x)}}
		}
	}
	if el := core.ArrayElem(ty); el != "" && e.prog.saysOf(el) {
		// AN EMPTY TABLE IS OF EVERY SET OF TABLES: `array { }` where records were wanted was asked of its elements as of the number an unwritten one is held as. PlantEmptyTableAsked.
		if n, ok := e.length(e.read(v)).(lit); ok && n.t.Kind == core.KInt && n.t.Int == 0 && !PlantEmptyTableAsked {
			return ir.All()
		}
		if g, ok := e.read(v).(graph); ok && e.prog.saysOfNumbers(el) { // each element written, which the numbers' passes decide, where at an index of its own it is a choice of all
			var ps []*ir.Prop
			for _, x := range g.vs {
				ps = append(ps, e.inSet(e.read(x), el))
			}
			return ir.All(ps...)
		}
		e.logic.n++
		x := fmt.Sprintf("x%d", e.logic.n)
		i := term{&ir.Expr{K: ir.EVar, X: x}}
		v = e.read(v)
		in := ir.All(ir.Cmp("le", ir.Const(0), i.x), ir.Cmp("lt", i.x, e.termOf(e.length(v))))
		// WHAT A PART HOLDS IS WHAT ITS TABLE HOLDS BETWEEN ITS ENDS (part.go), asked over the table's own index, x ∈ lo..hi-1 where it said b(lo + k) for k < hi - lo: so
		// what the whole holds is said of the same term, and b[1:n] of a table of squares is of squares. That x is an index of b follows (segOwes) and is said.
		for s, ok := v.(seg); ok && !PlantPartHeldByOffset; s, ok = v.(seg) {
			v = e.read(s.b)
			in = ir.All(ir.Cmp("le", ir.Const(0), i.x), ir.Cmp("le", e.termOf(s.lo), i.x), ir.Cmp("lt", i.x, e.termOf(s.hi)), ir.Cmp("lt", i.x, e.termOf(e.length(v))))
			if t, ok := v.(seg); ok { // a part of a part, as one of the table
				v = seg{b: t.b, lo: e.prim("+", []Val{t.lo, s.lo}), hi: e.prim("+", []Val{t.lo, s.hi})}
			}
		}
		return &ir.Prop{K: ir.PForall, X: x, Subs: []*ir.Prop{in, e.inSet(e.elementAt(v, i), el)}}
	}
	return e.unsaid(v, ty)
}

// PlantEmptyTableAsked asks of a table of no elements that each is in its set, as before (TestAnEmptyTableIsOfEverySet).
var PlantEmptyTableAsked bool

// PlantPartHeldByOffset asks what a part holds at lo + k, as before (TestAChoiceOfSegmentsIsASegmentOfTheChoice).
var PlantPartHeldByOffset bool

// PlantMapValuesUnowed owes nothing of a map's values, which a definition assumes (TestAParametersSetIsOwedAtTheCall).
var PlantMapValuesUnowed bool

// unsaid is the claim v ∈ ty where this compiler has no line for such a value of such a set. Nothing is claimed where the set says nothing; where it says something the claim is not decided, and its program refused. It was True, for
// any set there was no line for: a variant's payload was owed by nobody for a week, and nothing said so (ADR 0227). A maker of claims is total, or it is no proof that none is missing. PlantUnsaidIsTrue.
func (e *ev) unsaid(v Val, ty string) *ir.Prop {
	if !e.prog.saysOf(ty) || PlantUnsaidIsTrue {
		return ir.True
	}
	panic(undecided{"what " + core.ShowSet(ty) + " says of " + e.showVal(v)})
}

// PlantVariantHasNoLine takes out the line of a variant, as a set added to the language has none until it is written (TestASetWithNoLineIsHeard).
var PlantVariantHasNoLine bool

// PlantUnsaidIsTrue claims nothing, and says nothing, where a set has no line (TestASetWithNoLineIsHeard).
var PlantUnsaidIsTrue bool

// elementAt is a table's element in a formula.
func (e *ev) elementAt(v Val, i term) Val {
	switch t := v.(type) {
	case rule:
		return e.ruleAt(t, i)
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

// ofBoth is the variant two arms of a choice in a claim are of, where they are not of two.
func (e *ev) ofBoth(x, y tup) string {
	s, t := x.variantOf(e), y.variantOf(e)
	switch {
	case PlantChoiceOfNoVariant:
	case s == t || t == "":
		return s
	case s == "":
		return t
	}
	return ""
}

// PlantChoiceOfNoVariant forgets it, as before, and two absences are compared by what is beside them (TestTwoAbsencesAreOneInAClaim).
var PlantChoiceOfNoVariant bool

// PlantNothingIsANumber reads an entry of a table of no entries as a number beside a record too, as before (TestAnEmptyTablesEntryHasItsShape).
var PlantNothingIsANumber bool

// zerosOf is 0 in the shape of v: what a table of no entries, read in a claim as 0 (logicAt), has at an index where its entries are records or variants.
// A read outside a table's domain is a value all the same, the logic's functions being total, and one value: of the shape its entries have, and the same whoever asks.
func zerosOf(v Val) Val {
	each := func(vs []Val) []Val {
		out := make([]Val, len(vs))
		for i, u := range vs {
			out[i] = zerosOf(u)
		}
		return out
	}
	switch v := v.(type) {
	case tup:
		return tup{vs: each(v.vs), of: v.of}
	case rec:
		return rec{v.labels, each(v.vs)}
	case prop:
		return prop{ir.False}
	}
	if _, ok := truth(v); ok {
		return prop{ir.False}
	}
	return integer(0)
}

// shaped is x, or the zeros of y's shape where x is the number 0 and y has parts.
func shaped(x, y Val) Val {
	n, ok := intOf(x)
	if !ok || n.Sign() != 0 || PlantNothingIsANumber {
		return x
	}
	switch y := y.(type) {
	case tup:
		if len(y.vs) > 0 {
			return zerosOf(y)
		}
	case rec:
		return zerosOf(y)
	}
	return x
}

func (e *ev) logicChoice(p *ir.Prop, x, y Val) Val {
	x, y = shaped(x, y), shaped(y, x)
	switch u := x.(type) {
	case tup:
		if w, ok := y.(tup); ok && len(u.vs) == len(w.vs) {
			vs := make([]Val, len(u.vs))
			for i := range vs {
				vs[i] = e.logicChoice(p, u.vs[i], w.vs[i])
			}
			return tup{vs: vs, of: e.ofBoth(u, w)}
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
	if (noTerm(x) || noTerm(y)) && !PlantStaticArmUndecided {
		return eitherOf{p, x, y}
	}
	return term{&ir.Expr{K: ir.EIte, Cond: p, L: e.termOf(x), R: e.termOf(y)}}
}

// PlantOneArmsSetOwed owes of a choice of two tables the first one's set alone (TestARowIsAddedToATableOfRecords).
var PlantOneArmsSetOwed bool

// PlantStaticArmUndecided has no form for a choice of a static table and another, as before (TestARowIsAddedToATableOfRecords).
var PlantStaticArmUndecided bool

// noTerm says v is a table of the compiler's, no term of the logic.
func noTerm(v Val) bool {
	switch v.(type) {
	case seg, rule, graph, shifted, eitherOf:
		return true
	}
	return false
}

// logicAt is a table's element in the logic.
func (e *ev) logicAt(t Val, i Val) Val {
	if m, ok := t.(mapv); ok { // its values, a row each
		t = tab{shape: m.shape, cols: []Val{m.v}, strided: len(atoms(m.shape)) > 1}
	}
	switch t := t.(type) {
	case eitherOf:
		return e.logicChoice(t.p, e.elementAt(t.x, term{e.termOf(i)}), e.elementAt(t.y, term{e.termOf(i)}))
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
	if op || cmp || core.IsFormulaHead(n) {
		return true
	}
	_, whole := ir.LanguageOp[n]
	return (whole || languageFunction[n]) && !core.PlantClaimAsksTheHost
}

// languageFunction are Σ_L's other functions of values, which a claim means without a host: a symbol of the logic, with what the logic knows of it. What writes, stops or makes a table is not one.
var languageFunction = map[string]bool{core.ConcatName: true, "string-of": true, "nulfree": true, "ascii": true, "utf8-valid": true, "utf8-decode": true, "utf8-encode": true, core.RoundName: true, "^": true}

// each is a quantifier over a few known elements, where what it says of each is known: a literal table's.
func (e *ev) each(name string, as []Val) (*ir.Prop, bool) {
	r, ok := as[0].(tup)
	if !ok || len(r.vs) != 2 {
		return nil, false
	}
	lo, ok1 := intOf(r.vs[0])
	hi, ok2 := intOf(r.vs[1])
	if !ok1 || !ok2 || !lo.IsInt64() || !hi.IsInt64() || ir.CasesOf(lo.Int64(), hi.Int64()) > 256 {
		return nil, false
	}
	all := name == core.ForallName
	for n, k := ir.CasesOf(lo.Int64(), hi.Int64()), lo.Int64(); n > 0; n, k = n-1, k+1 {
		if e.logic.cases == 1 { // no more cases are staged, and those around this one are none of them known
			return nil, false
		}
		e.logic.cases--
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

// PlantWritingCallIsUnit takes a call that may write what it is given for one that writes nothing, in a claim (TestADiscardInAClaimIsTheUnit).
var PlantWritingCallIsUnit bool

// onlyRead reports that a host's call leaves all it is given as it was: a number, a truth value and a text are values, and of anything else the declaration says so, `ensure a' == a` (emit's Lent).
func onlyRead(p emit.Prim) bool {
	if PlantWritingCallIsUnit {
		return true
	}
	for i, a := range p.Args {
		switch {
		case a == "bool", a == "string", a == "int", strings.HasPrefix(a, "int "):
		case strings.HasPrefix(a, emit.CallbackPrefix), p.Lent(i).Writes:
			return false
		}
	}
	return true
}
