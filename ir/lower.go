package ir

import (
	"fmt"
	"math/big"
	"strings"

	"oroboros/core"
	"oroboros/emit"
)

// LOWERING, L : residual → IR (spec §8).
//
// L carries an environment from the residual's de Bruijn binders to values: a
// stack of frames, one pushed per λ crossed, and a binder is its frame's slot.
// A λ's body is read through Closed(), which does not rebuild the term, so no
// binder is ever reopened and no term is ever copied (research §4).
//
// Every row of spec §8.1's table is a case below, and anything else is an
// error that names the term: the IR has no opaque operation.

// Options says what the pipeline has already decided when it hands L a
// residual.
type Options struct {
	// Decided: the residual has passed the legality check (ADR 0019): every
	// plain integer operation is proven inside its representation, and every
	// unproven one was rewritten to the target's checked form. Lowering then
	// writes each operation's mode, `exact` or `trap` (spec §4.4). Without it,
	// modes are left undecided, which is IR_A's normal state.
	Decided bool
	// Elements: the decision's own lowering (DischargeRanges), which lowers
	// an element claim's table, (#reqw d φ b) with φ emit.ElementsOf's, and
	// records the values it became, so the claim is decided on their element
	// intervals. Never set for the lowering that is printed: the table is a
	// copy of the argument there, which only the decision may compute.
	Elements bool
}

// Lower lowers one exported definition's residual.
func Lower(tg *emit.Target, name string, sig *core.Sig, t *core.Term, opt Options) (f *Func, err error) {
	l := &lowerer{tg: tg, decl: map[V]string{}, opt: opt, sig: sig}
	defer func() {
		if x := recover(); x != nil {
			e, ok := x.(lowerError)
			if !ok {
				panic(x)
			}
			f, err = nil, fmt.Errorf("%s: lowering: %s", name, e.msg)
		}
	}()
	// A PRODUCT AS A MAP'S VALUE is its components (emit/mapprod.go): every
	// path to the IR comes through here, after the checker read the tuples.
	// A TYPING MARK IS ITS BODY (ADR 0137, 0154): its value is the body's, and
	// its claim the type checker's, decided by Entry where a path checks types.
	if emit.HasTypingMarks(t) {
		t = emit.EraseTypingMarks(t)
	}
	t, _, ferr := emit.FlattenMapProducts(tg, t)
	if ferr != nil {
		return nil, fmt.Errorf("%s: %w", name, ferr)
	}
	f = &Func{Name: name, Body: &Region{}}
	body := t
	if t.Kind == core.KFn {
		l.top = t.Params
		f.Params = l.freshN(len(t.Params))
		for i, p := range f.Params {
			if sig != nil && i < len(sig.Params) && sig.Params[i].Type != "" {
				l.decl[p] = sig.Params[i].Type
			}
		}
		l.push(f.Params, t.Params)
		body = t.Closed()
		l.assumeWhere(sig, f)
	}
	l.tail(body, f.Body, false)
	// The signature's results, which typing reads as demands on what the body
	// yields, and which type a zero that is a result (settleZeros).
	var declared []string
	if sig != nil {
		declared = sig.Results
		if len(declared) == 0 && sig.Result != "" {
			declared = []string{sig.Result}
		}
	}
	f.Types = make([]string, l.nv)
	typeFunc(tg, f, l.decl, declared)
	for promote(tg, f, opt) {
		typeFunc(tg, f, l.decl, declared)
	}
	if handleEqs(tg, f) {
		typeFunc(tg, f, l.decl, declared)
	}
	// Δ AT EVERY SORT BUT ℤ'S (ADR 0186), once typing has given each operand
	// its sort: a host's equality where it computes the diagonal, the derived
	// term inlined where not
	if changed, err := diagonals(tg, f); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	} else if changed {
		typeFunc(tg, f, l.decl, declared)
	}
	// A NUMERAL IS EXACT (ADR 0086): `0.1` is one tenth, which no double holds.
	// One typed as the host's double, where nothing rounds it (numbers.md §9
	// part 4 brings round(F64, …)), has no representation, and nothing rounds
	// it behind the program's back; one typed N is a decimal (numbers.go).
	var inexact error
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OConst || s.Lit.Kind != core.KDec || f.Types[s.Res[0]] == core.NumType || inexact != nil {
				continue
			}
			if _, exact := s.Lit.Dec.Float64(); !exact {
				inexact = fmt.Errorf("%s: lowering: %s is not a double, and a numeral is exact (ADR 0086): no "+
					"representation holds it at a double; round(F64, %s) comes with numbers.md §9 part 4",
					name, s.Lit.Dec, s.Lit.Dec)
			}
		}
	})
	if inexact != nil {
		return nil, inexact
	}
	// A DECLARED RESULT is the signature's, not what the body's yields were
	// typed as: it is a fixed member of its value's class (Theorem D′), and the
	// host compiles the declaration.
	if sig != nil {
		// THE DECLARED ARITY IS THE BOUNDARY, as the types are: a caller is
		// compiled against the signature, so a body yielding a different
		// number of values is refused, not printed with its own. The term
		// backends refused it at emission; the IR's printers took the body's
		// arity and printed `func Three(a int) (int, int)` for a declared
		// (tuple int int int) (irstep4a-2026-09-26).
		declared := len(sig.Results)
		// A HEADER THAT STATES NO RESULT CLAIMS NOTHING (`any`, ADR 0062 item
		// 8): the results are the body's, a product's factors included (book
		// finding 24, where a computed pair met a declared arity of one)
		if declared == 0 && sig.Result != "" && (!sig.Unstated || PlantAnyIsOneResult) {
			declared = 1
		}
		// A BODY THAT NEVER YIELDS ends every path in `unreachable` (the crash,
		// spec/errors.md §8): its value is in 0, the initial object, and the
		// one arrow 0 → R exists for every R, so it has the declared results.
		if declared > 0 && len(f.Results) == 0 && yieldArity(f.Body) < 0 {
			f.Results = append([]string(nil), sig.Results...)
			if len(f.Results) == 0 {
				f.Results = []string{sig.Result}
			}
		}
		if declared > 0 && declared != len(f.Results) {
			return nil, fmt.Errorf("%s: declares %d result(s) and does not produce them: the body yields %d",
				name, declared, len(f.Results))
		}
		// AND THE DECLARED SORTS ARE THE BOUNDARY: each yield meets its
		// declared result, by sort (claim.go). The override below makes W5 check
		// a table result; this checks every other one, which W5 could not.
		claims := sig.Results
		if len(claims) == 0 && sig.Result != "" {
			claims = []string{sig.Result}
		}
		for j, r := range claims {
			if !claimSorts(tg, f.Results[j], r) {
				return nil, fmt.Errorf("%s: its header declares result %s, and the body yields %s",
					core.ShowName(name), core.ShowSet(r), core.ShowSet(f.Results[j]))
			}
		}
		// A RESULT DECLARED IN THE UNSIGNED WORD is its representation at this
		// entry point (ADR 0079 item 3), on a target that realizes that word:
		// a hash reduced `mod 2^64` leaves as a uint64, not as an int.
		fixes := func(r string) bool {
			// and A DECIMAL GRID'S, its numerator's at its scale (numbers.go)
			return declaresTable(tg, r) || (tg.Word.Unsigned || tg.Word.Pair) && tg.ValueType(r) == core.U64Type ||
				decType(r)
		}
		switch {
		case len(sig.Results) > 0 && len(sig.Results) == len(f.Results):
			for j, r := range sig.Results {
				if fixes(r) {
					f.Results[j] = r
				}
			}
		case len(f.Results) == 1 && fixes(sig.Result):
			f.Results[0] = sig.Result
		}
	}
	// A ZERO THAT IS A RESULT takes the declared result's type: a function's
	// yields carry no equation (typing.go), only a demand, so the signature is
	// what types it.
	settleZeros(f, declared)
	f.marks, f.elemMarks, f.undecided = l.marks, l.elemMarks, l.undecided
	Canonicalize(f)
	return f, nil
}

// promote turns a call of an overloaded host operator into the language's
// integer operation when typing has shown both operands are integers
// (JavaScript's `+` over its one number type). Promotion only adds equations
// (the operands and result are `int`), so re-typing after it is monotone and
// the loop in Lower reaches a fixpoint. It reports whether anything changed.
func promote(tg *emit.Target, f *Func, opt Options) bool {
	changed := false
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OCall || len(s.Res) != 1 {
				continue
			}
			p := tg.Prims[s.Name]
			o, m, ok := classify(tg, s.Name, p, len(s.Args), opt)
			if !ok {
				continue
			}
			for _, a := range s.Args {
				if tg.ValueType(f.Types[a]) != "int" {
					ok = false
				}
			}
			if ok {
				// The host primitive is kept as PROVENANCE: JavaScript's `+` is
				// ℤ's only inside ±(2⁵³−1), so a promoted operation is ℤ's under a
				// premise, and outside it is still the host's, which is legal
				// with no portability claim. The decision (Decide)
				// needs to know which is which; the canonical text does not
				// print it, and no printer reads it.
				s.Op, s.Mode = o, m
				if o.IsCmp() {
					s.Mode = MNone
				}
				changed = true
			}
		}
	})
	return changed
}

type lowerError struct{ msg string }

type lowerer struct {
	tg  *emit.Target
	opt Options
	// invs are the decided invariants (each a λ over a loop's variables), by
	// the λ of the loop their mark encloses (Hoare's rule in the IR)
	invs   map[string]*core.Term
	nv     int
	frames [][]V
	// names parallels frames: each binder's name hints, so provenance can be
	// printed with the names the source used (named).
	names [][]string
	decl  map[V]string // types a definition declares: a parameter's, a primitive's result, an ascription
	sig   *core.Sig
	top   []string // the function's parameter hints, which the interval analysis keys its signature by
	marks map[*core.Term][]V
	// elemMarks are the element claims met under Options.Elements, each with
	// the values its table became (Func.elemMarks).
	elemMarks map[*core.Term][]V
	// undecided counts the contract marks met (Func.undecided).
	undecided int
	// lenOfV maps a value defined as (len x), x a bound table, to x's frame
	// (absolute depth, index): a guard on the value is a guard on x's length,
	// as one on (len x) written in place is. β binds a length where the
	// program wrote it, outside a loop that compares against it (ADR 0071).
	lenOfV map[V][2]int
}

func (l *lowerer) fail(format string, args ...any) {
	panic(lowerError{fmt.Sprintf(format, args...)})
}

func (l *lowerer) fresh() V { l.nv++; return V(l.nv - 1) }

func (l *lowerer) freshN(n int) []V {
	out := make([]V, n)
	for i := range out {
		out[i] = l.fresh()
	}
	return out
}

func (l *lowerer) push(vs []V, hints []string) {
	l.frames = append(l.frames, vs)
	l.names = append(l.names, hints)
}

func (l *lowerer) pop() {
	l.frames = l.frames[:len(l.frames)-1]
	l.names = l.names[:len(l.names)-1]
}

// named is t with every bound variable the enclosing binders own replaced by
// its binder's name hint: the source application as the program spelled it,
// for a diagnostic (Stmt.Src). A binder inside t keeps its own λ.
func (l *lowerer) named(t *core.Term) *core.Term {
	var walk func(t *core.Term, depth int) *core.Term
	walk = func(t *core.Term, depth int) *core.Term {
		switch t.Kind {
		case core.KBound:
			if d := t.Depth - depth; d >= 0 && d < len(l.names) {
				hs := l.names[len(l.names)-1-d]
				if t.Index < len(hs) && hs[t.Index] != "" {
					return core.Name(hs[t.Index])
				}
			}
			return t
		case core.KFn:
			return &core.Term{Kind: core.KFn, Params: t.Params, Kids: []*core.Term{walk(t.Kids[0], depth+1)}}
		case core.KApp:
			kids := make([]*core.Term, len(t.Kids))
			for i, k := range t.Kids {
				kids[i] = walk(k, depth)
			}
			// A VARIABLE APPLIED TO ONE ARGUMENT IS A READ: the residual is
			// first-order, so it is a table's element, which J writes t[i]
			if len(t.Kids) == 2 && t.Kids[0].Kind == core.KBound {
				return core.App(core.Name(core.IndexShow), kids[0], kids[1])
			}
			return &core.Term{Kind: core.KApp, Kids: kids}
		}
		return t
	}
	return walk(t, 0)
}

func (l *lowerer) lookup(t *core.Term) V {
	if t.Depth >= len(l.frames) {
		l.fail("an unbound variable (depth %d)", t.Depth)
	}
	f := l.frames[len(l.frames)-1-t.Depth]
	if t.Index >= len(f) || f[t.Index] < 0 {
		l.fail("a variable with no value: %s", core.ShowTerm(t))
	}
	return f[t.Index]
}

func (l *lowerer) emit(r *Region, s Stmt) { r.Stmts = append(r.Stmts, s) }

// one emits a statement with one fresh result and returns it.
func (l *lowerer) one(r *Region, s Stmt) V {
	v := l.fresh()
	s.Res = []V{v}
	l.emit(r, s)
	return v
}

func (l *lowerer) prim(name string) (emit.Prim, bool) {
	p, ok := l.tg.Prims[name]
	return p, ok
}

// isTupleLam recognises the Church encoding of a product, λk. k a₁ … aₙ with
// n ≥ 2: a tuple, which in the IR is a list of values (spec §1.1). It is
// recognised by STRUCTURE — the binder occurs as the head and nowhere else —
// and not by its name hint: the reader spells a tuple's binder `#k`, and a
// variant crossing a boundary is `(fn (#k) (#k tag payload))` (sums.md), the
// same product under another hint.
func isTupleLam(t *core.Term) bool {
	if t.Kind != core.KFn || len(t.Params) != 1 {
		return false
	}
	b := t.Closed()
	if b.Kind != core.KApp || len(b.Kids) < 3 || b.Kids[0].Kind != core.KBound ||
		b.Kids[0].Depth != 0 || b.Kids[0].Index != 0 {
		return false
	}
	for _, a := range b.Kids[1:] {
		if mentions(a, 0) {
			return false
		}
	}
	return true
}

// mentions reports whether t refers to the binder `depth` λs out.
func mentions(t *core.Term, depth int) bool {
	switch t.Kind {
	case core.KBound:
		return t.Depth == depth && t.Index == 0
	case core.KFn:
		return mentions(t.Closed(), depth+1)
	case core.KApp:
		for _, k := range t.Kids {
			if mentions(k, depth) {
				return true
			}
		}
	}
	return false
}

// elementClaim lowers an element claim's table where the where-mark m stands,
// under Options.Elements, and records the values it became (DischargeRanges):
// in value position and in a tail alike, since a mark on a call's result is
// in whichever position the call is. The table is a copy of the argument, so
// A RULE IS LOWERED AS ITS ALLOCATION, tabulate n f, whose element interval is
// its body's: the decision's own lowering is thrown away, and a rule has no
// value of its own (tables.md §2; a segment b[lo:hi] is the rule k ↦ b(lo +
// k)). And IT IS SPECULATIVE, as an assumption is: a copy that does not lower
// (a product where one value is wanted) is rolled back and decides nothing,
// so the claim falls to the logic and no other mark loses its decision.
func (l *lowerer) elementClaim(m *core.Term, r *Region) {
	a, _, _, ok := emit.ElementsOf(m.Kids[2])
	if !ok {
		a, _, _, ok = core.HoistedRange(m)
	}
	if !ok {
		a, _, _, ok = emit.ElementsRead(m.Kids[2])
	}
	if !ok || !l.opt.Elements || PlantElementsByIROff {
		return
	}
	a, _ = emit.ValuesOf(a) // a map's fact is its values'
	mark, nv := len(r.Stmts), l.nv
	frames, names, undecided := append([][]V(nil), l.frames...), append([][]string(nil), l.names...), l.undecided
	defer func() {
		if x := recover(); x != nil {
			if _, ok := x.(lowerError); !ok {
				panic(x)
			}
			r.Stmts, l.nv = r.Stmts[:mark], nv
			l.frames, l.names, l.undecided = frames, names, undecided
			for v := range l.decl {
				if int(v) >= nv {
					delete(l.decl, v)
				}
			}
			for v := range l.lenOfV {
				if int(v) >= nv {
					delete(l.lenOfV, v)
				}
			}
		}
	}()
	var vs []V
	if rule, n, isRule := l.tableRule(a); isRule {
		nv := l.single(n, r)
		body := &Region{Params: l.freshN(1)}
		l.push(body.Params, rule.Params)
		l.tail(rule.Closed(), body, false)
		l.pop()
		vs = []V{l.one(r, Stmt{Op: OTabulate, Args: []V{nv}, Sub: []*Region{body}})}
	} else {
		vs = l.value(a, r)
	}
	if l.elemMarks == nil {
		l.elemMarks = map[*core.Term][]V{}
	}
	l.elemMarks[m] = append(l.elemMarks[m], vs...)
}

// value lowers a term in value position and returns its values: several for a
// tuple.
func (l *lowerer) value(t *core.Term, r *Region) []V {
	// A CONTRACT MARK IS ITS VALUE (core.IsRequire): `(#req d p τ a)` is a, and
	// `(#reqw d c b)` is b. Lowering is transparent to both; a range mark's
	// argument values are recorded, for the obligation ⟦a⟧ ∈ ⟦τ⟧
	// (DischargeRanges).
	if core.IsRequire(t) {
		l.undecided++
		vs := l.value(t.Kids[4], r)
		if l.marks == nil {
			l.marks = map[*core.Term][]V{}
		}
		l.marks[t] = append(l.marks[t], vs...)
		return vs
	}
	if core.IsProvenFact(t) {
		l.awaitInvariant(t)
		return l.value(t.Kids[3], r) // a fact, decided: never printed
	}
	if core.IsRequireWhere(t) {
		l.undecided++
		l.elementClaim(t, r)
		l.awaitInvariant(t)
		return l.value(t.Kids[3], r)
	}
	switch t.Kind {
	case core.KInt, core.KDec, core.KStr, core.KBool:
		return []V{l.one(r, Stmt{Op: OConst, Lit: t})}
	case core.KBound:
		return []V{l.lookup(t)}
	case core.KName:
		// THE UNCONSTRAINED VALUE (data.md §5.5.5): the zero of whatever slot
		// it fills, which typing decides.
		if t.Name == core.AnyName {
			return []V{l.one(r, Stmt{Op: OZero})}
		}
		// A primitive of no arguments is a call; a constant (a host's `nil`,
		// `math.Pi`) is one.
		if p, ok := l.prim(t.Name); ok && len(p.Args) == 0 && p.Kind != "cond" && p.Kind != "let" {
			return []V{l.call(r, t.Name, p, nil)}
		}
		l.fail("the free name %s is not a value the IR has: a global (spec §2.4) is not produced by staging, and a primitive used as a value is a closure", core.ShowName(t.Name))
	case core.KFn:
		// THE UNIT, `(tuple)` = (fn (#k) (#k)), as a value: 1 has one element,
		// and its representation is the singleton {0} ⊂ int (data.md §3.6), so
		// it is the constant 0. It reaches here only as a payload in a slot,
		// which the boundary declares `int` (core.Sum.SlotTypes).
		if b := t.Closed(); len(t.Params) == 1 && strings.HasPrefix(t.Params[0], "#k") && b.Kind == core.KApp &&
			len(b.Kids) == 1 && b.Kids[0].Kind == core.KBound && b.Kids[0].Depth == 0 && b.Kids[0].Index == 0 {
			return []V{l.one(r, Stmt{Op: OConst, Lit: &core.Term{Kind: core.KInt}})}
		}
		if isTupleLam(t) {
			l.push([]V{-1}, t.Params)
			comps := t.Closed().Kids[1:]
			out := make([]V, 0, len(comps))
			// A FACTOR THAT IS SEVERAL VALUES, a sum's tag and slots, is its
			// values in order: A × (B × C) ≅ A × B × C, the flattening a
			// header with such a factor states (ADR 0112).
			for _, c := range comps {
				out = append(out, l.value(c, r)...)
			}
			l.pop()
			return out
		}
		l.fail("a λ in value position is a closure (callbacks.md): %s", core.ShowTerm(l.named(t)))
	}
	op, args := t.Kids[0], t.Kids[1:]
	switch op.Kind {
	case core.KFn: // a β-redex the reducer left: a binding
		var vs []V
		for _, a := range args {
			vs = append(vs, l.single(a, r))
		}
		l.push(vs, op.Params)
		out := l.value(op.Closed(), r)
		l.pop()
		return out
	case core.KBound: // indexing is application (tables.md §3)
		if len(args) == 1 {
			tab := l.lookup(op)
			i := l.single(args[0], r)
			return []V{l.one(r, Stmt{Op: OIndex, Args: []V{tab, i}})}
		}
		l.fail("a bound variable applied to %d arguments: %s", len(args), core.ShowTerm(t))
	case core.KApp:
		if vs, ok := l.eliminator(t, r, func(body *core.Term) []V { return l.value(body, r) }); ok {
			return vs
		}
		// A TABLE WRITTEN AS ITS GRAPH, INDEXED: ((array e…) i). Indexing is
		// application (tables.md §3), and a literal is a table, so it is the
		// literal's value indexed. β-tab folds a literal index; a run-time one
		// reaches here, as a constant table's definition unfolded at its use
		// does (local-2026-10-08, a buffer initialized from one).
		if p, ok := l.prim(opName(op)); ok && p.Kind == "array" && len(args) == 1 {
			tab := l.single(op, r)
			i := l.single(args[0], r)
			return []V{l.one(r, Stmt{Op: OIndex, Args: []V{tab, i}})}
		}
		l.fail("an application whose operator is an application, and not an eliminator: %s", core.ShowTerm(t))
	case core.KName:
	default:
		l.fail("an application of %s", core.ShowTerm(op))
	}
	if op.Name == "again" {
		l.fail("`again` outside a loop's tail (ADR 0015)")
	}
	// A ROUNDING (ADR 0086, numbers.md §3), (round "S" e "m"): one ORound,
	// whose one value is e's, or whose two are the operands of a real quotient
	// at its root (Theorem T: one operation that leaves N per rounding).
	// SelectNumbers realizes it.
	if op.Name == core.RoundName {
		scoped := len(args) == 4 && args[3].Kind == core.KStr && args[3].Str == core.RoundScoped
		if (len(args) != 3 && !scoped) || args[0].Kind != core.KStr || args[2].Kind != core.KStr || !core.RoundModes[args[2].Str] {
			l.fail("a rounding is round(S, e) or round(S, e, mode), with S a set and the mode one of "+
				"'nearest, 'half_away, 'down, 'up, 'zero, 'away, 'sat: %s", core.ShowTerm(t))
		}
		s := Stmt{Op: ORound, Type: args[0].Str, Name: args[2].Str, Src: t, Scoped: scoped}
		if e := args[1]; e.Kind == core.KApp && e.Kids[0].Kind == core.KName && e.Kids[0].Name == core.QuoName && len(e.Kids) == 3 {
			s.Args = []V{l.single(e.Kids[1], r), l.single(e.Kids[2], r)}
		} else {
			s.Args = []V{l.single(e, r)}
		}
		return []V{l.one(r, s)}
	}
	if op.Name == core.QuoName && len(args) == 2 {
		return []V{l.one(r, Stmt{Op: OQuo, Args: []V{l.single(args[0], r), l.single(args[1], r)}, Src: l.named(t)})}
	}
	p, known := l.prim(op.Name)
	if !known {
		l.fail("%s is not a primitive of target %s, and a global (spec §2.4) is not produced by staging", core.ShowName(op.Name), l.tg.Name)
	}
	switch {
	case p.Kind == "let" && len(args) == 2 && args[1].Kind == core.KFn:
		vs := l.letValue(args[0], r)
		l.push(vs[:1], args[1].Params)
		out := l.value(args[1].Closed(), r)
		l.pop()
		return out
	case p.Kind == "cond" && len(args) == 3:
		c, gt, ge := l.cond(args[0], r)
		th, el := &Region{}, &Region{}
		l.guarded(th, gt, func() { l.tail(args[1], th, false) })
		l.guarded(el, ge, func() { l.tail(args[2], el, false) })
		res := l.freshN(arity(yieldArity(th), yieldArity(el)))
		l.emit(r, Stmt{Op: OIf, Args: []V{c}, Res: res, Sub: []*Region{th, el}})
		return res
	case p.Kind == "iterate" && len(args) >= 2 && args[0].Kind == core.KFn:
		var inv *core.Term
		if len(l.invs) > 0 {
			inv = l.invs[core.ShowTerm(args[0])]
		}
		var inits []V
		for _, z := range args[1:] {
			inits = append(inits, l.single(z, r))
		}
		if len(inits) != len(args[0].Params) {
			l.fail("a loop with %d variables and %d initial values", len(args[0].Params), len(inits))
		}
		body := &Region{Params: l.freshN(len(args[0].Params))}
		l.assumeInvariant(inv, body)
		l.push(body.Params, args[0].Params)
		l.tail(args[0].Closed(), body, true)
		l.pop()
		res := l.freshN(arity(breakArity(body), -1))
		l.emit(r, Stmt{Op: OLoop, Args: inits, Res: res, Sub: []*Region{body}})
		return res
	case (p.Kind == "table-build" || p.Kind == "map-build") && len(args) == 2 && args[1].Kind == core.KFn:
		n := l.single(args[0], r)
		body := &Region{Params: l.freshN(1)}
		// A BUILD'S ELEMENT RANGE is the IR's own class hull (Finalize, Theorem
		// D′): its stores and its zero fill, with the loop theorems' bounds.
		// The term analysis's answer, once written here, is no longer asked.
		l.push(body.Params, args[1].Params)
		l.tail(args[1].Closed(), body, false)
		l.pop()
		res := l.freshN(arity(yieldArity(body), -1))
		o := OBuild
		if p.Kind == "map-build" {
			o = OBuildMap
		}
		l.emit(r, Stmt{Op: o, Args: []V{n}, Res: res, Sub: []*Region{body}})
		return res
	case p.Kind == "table-alloc" && len(args) == 1:
		// A RULE η-REDUCED TO A TABLE, (table n s): reduction writes
		// `array { s[i] : i ∈ 0..n - 1 }` so, a table being its function. It
		// is i ↦ s(i) on [0, n), the prefix of s, each read its obligation
		// (ADR 0112's ReadFile, the first program allocating one).
		if a := args[0]; a.Kind == core.KApp && len(a.Kids) == 3 && a.Kids[0].Kind == core.KName && a.Kids[2].Kind != core.KFn {
			if q, ok := l.prim(a.Kids[0].Name); ok && q.Kind == "table" {
				nv := l.single(a.Kids[1], r)
				body := &Region{Params: l.freshN(1)}
				switch f := a.Kids[2]; f.Kind {
				case core.KInt, core.KBool, core.KStr, core.KDec:
					// A CONSTANT RULE, i ↦ c: `array { 0 : _ ∈ 0..n - 1 }` reaches
					// here with the constant in the function's place.
					e := l.single(f, body)
					body.T, body.Args = TYield, []V{e}
				default:
					s := l.single(f, r)
					e := l.fresh()
					body.Stmts = []Stmt{{Op: OIndex, Args: []V{s, body.Params[0]}, Res: []V{e}}}
					body.T, body.Args = TYield, []V{e}
				}
				return []V{l.one(r, Stmt{Op: OTabulate, Args: []V{nv}, Sub: []*Region{body}})}
			}
		}
		if rule, n, ok := l.tableRule(args[0]); ok {
			nv := l.single(n, r)
			body := &Region{Params: l.freshN(1)}
			l.push(body.Params, rule.Params)
			l.tail(rule.Closed(), body, false)
			l.pop()
			return []V{l.one(r, Stmt{Op: OTabulate, Args: []V{nv}, Sub: []*Region{body}})}
		}
		// `alloc t` of a table that is not a rule is the table of t's contents
		// NOW: tabulate (len t) (i ↦ t i). For an immutable t that equals t
		// (η-tab, L12), and a printer may drop the copy where the IR's type
		// says t is immutable. For a live buffer the copy IS the meaning: a
		// later store must not show through (linearity.go: "alloc copies the
		// contents, so it is an ordinary read and must come first").
		t := l.single(args[0], r)
		n := l.one(r, Stmt{Op: OLen, Args: []V{t}})
		body := &Region{Params: l.freshN(1)}
		e := l.fresh()
		body.Stmts = []Stmt{{Op: OIndex, Args: []V{t, body.Params[0]}, Res: []V{e}}}
		body.T, body.Args = TYield, []V{e}
		return []V{l.one(r, Stmt{Op: OTabulate, Args: []V{n}, Sub: []*Region{body}})}
	case p.Kind == "table":
		l.fail("a table rule that was never allocated (tables.md §2): %s", core.ShowTerm(t))
	case p.Kind == "cell-ref" && len(args) == 1:
		return []V{l.one(r, Stmt{Op: OCellRef, Args: []V{l.single(args[0], r)}})}
	case p.Kind == "cell-ref" && len(args) == 2 && args[0].Kind == core.KStr && isRangeType(args[0].Str):
		// A SCALAR'S CELL OF A RANGE (core/outcell.go): a reference to a fresh
		// copy of the claimed value, a cell of the range, which is what a read
		// after the call knows of what the host wrote.
		v := l.one(r, Stmt{Op: OCellRef, Args: []V{l.single(args[1], r)}})
		l.decl[v] = "cell " + args[0].Str
		return []V{v}
	case p.Kind == "cell-ref" && len(args) >= 2 && args[0].Kind == core.KStr:
		// A STRUCT'S CELL (llvm.md §6b): a reference to a region written with
		// the record's leaves, in canonical order; Type is the struct, whose
		// layout the printer reads.
		ty, _, ok := l.tg.CStruct(args[0].Str)
		if !ok {
			l.fail("a struct cell of %s, which has no C layout (llvm.md §6b)", args[0].Str)
		}
		var vs []V
		for _, a := range args[1:] {
			vs = append(vs, l.single(a, r))
		}
		v := l.one(r, Stmt{Op: OCellRef, Type: ty, Args: vs})
		l.decl[v] = "cell " + ty
		return []V{v}
	case p.Kind == "cell-get" && len(args) == 2 && args[1].Kind == core.KInt:
		// a struct cell's leaf j, Lit its index
		return []V{l.one(r, Stmt{Op: OCellGet, Args: []V{l.single(args[0], r)}, Lit: args[1]})}
	case p.Kind == "cell-fresh" && len(args) == 1 && args[0].Kind == core.KStr:
		// a manifest set is its definition (ADR 0112), and a C type with a layout
		// keeps its name as a cell's element (llvm.md §6b)
		ty := strings.TrimPrefix(l.tg.UnfoldType("", "cell "+args[0].Str), "cell ")
		v := l.one(r, Stmt{Op: OCellFresh, Type: ty})
		l.decl[v] = "cell " + ty
		return []V{v}
	case p.Kind == "cell-set" && len(args) == 2:
		// a write through a reference (ADR 0143): its value is the unit
		l.emit(r, Stmt{Op: OCellSet, Args: l.values(args, r)})
		return []V{l.one(r, Stmt{Op: OConst, Lit: &core.Term{Kind: core.KInt}})}
	case p.Kind == "cell-get" && len(args) == 1:
		return []V{l.one(r, Stmt{Op: OCellGet, Args: []V{l.single(args[0], r)}})}
	case p.Kind == "ascribe" && len(args) == 2 && args[0].Kind == core.KStr:
		a := l.single(args[1], r)
		v := l.one(r, Stmt{Op: OThe, Type: args[0].Str, Args: []V{a}})
		// A DECLARED SET IS A CLAIM, NOT A REPRESENTATION (ADR 0079). Inside the
		// word the claim's set is the value's type, a refinement of its operand's.
		// Above it the claim names no representation: the value is its operand's,
		// typed by unification, and the rung above the word follows the facts,
		// the ascription demanding an exact value only where its fact leaves the
		// word (ADR 0034's demand, big.go).
		if l.tg.ValueType(args[0].Str) != core.BigType {
			l.decl[v] = args[0].Str
		}
		return []V{v}
	case p.Kind == "array":
		return []V{l.one(r, Stmt{Op: OArray, Args: l.values(args, r)})}
	case p.Kind == "map":
		var kv []V
		for _, row := range args {
			if row.Kind != core.KApp || len(row.Kids) != 2 {
				l.fail("a map literal's row is `key : value`, got %s", core.ShowTerm(row))
			}
			kv = append(kv, l.single(row.Kids[0], r), l.single(row.Kids[1], r))
		}
		return []V{l.one(r, Stmt{Op: OMap, Args: kv})}
	case p.Kind == "len" || l.tg.IsLengthName(op.Name) && len(args) == 1:
		v := l.one(r, Stmt{Op: OLen, Args: l.values(args, r)})
		if len(args) == 1 && args[0].Kind == core.KBound {
			if l.lenOfV == nil {
				l.lenOfV = map[V][2]int{}
			}
			l.lenOfV[v] = [2]int{len(l.frames) - 1 - args[0].Depth, args[0].Index}
		}
		return []V{v}
	case p.Kind == "table-set" && len(args) == 3:
		return []V{l.one(r, Stmt{Op: OSet, Args: l.values(args, r)})}
	case p.Kind == "map-insert" && len(args) >= 3: // a product's components after the value's key
		return []V{l.one(r, Stmt{Op: OInsert, Args: l.values(args, r)})}
	case p.Kind == "map-keys" && len(args) == 1:
		return []V{l.one(r, Stmt{Op: OKeys, Args: l.values(args, r)})}
	case p.Index && len(args) == 2 && l.isLanguageTable(p):
		return []V{l.one(r, Stmt{Op: OIndex, Args: l.values(args, r)})}
	}
	if o, mode, ok := l.integerOp(op.Name, p, len(args)); ok {
		return []V{l.one(r, Stmt{Op: o, Mode: mode, Args: l.values(args, r), Src: l.named(t), Via: via(l.tg, o, op.Name)})}
	}
	// A CALL WHOSE ONE RESULT IS THE BUFFER IT WRITES IN PLACE (a kept
	// definition answering nothing but its lent buffer, ADR 0113): the value
	// is the argument's own storage, and the call is the host's (threadedCall).
	if p.Host != "" && len(p.Results) == 0 && len(p.InPlace) == 1 {
		return l.threadedCall(r, op.Name, p, l.values(args, r))[:1]
	}
	// A HOST CALL WITH A CALLBACK DURING IT (ADR 0143): each λ at a callback
	// parameter is an `fn` statement, its region the λ's body, its
	// parameters the λ's, its yield the λ's result, and its free values the
	// caller's, read in place. Its value, of the callback type, is the call's
	// argument at that position, so a call's arguments stay its declaration's
	// parameters, one for one. The value is second-class (W16): used once, by
	// that call, which is where the region runs.
	if vs, ok := l.callbackArgs(r, op.Name, p, args); ok {
		v := l.call(r, op.Name, p, vs)
		r.Stmts[len(r.Stmts)-1].Src = l.named(t)
		if p.UnitValue() {
			return []V{l.one(r, Stmt{Op: OConst, Lit: &core.Term{Kind: core.KInt}})}
		}
		return []V{v}
	}
	v := l.call(r, op.Name, p, l.values(args, r))
	if st := &r.Stmts[len(r.Stmts)-1]; st.Op == OCall && len(st.Res) > 0 && st.Res[0] == v {
		st.Src = l.named(t) // an overloaded operator promoted after typing keeps it too
	}
	// A VARIADIC STATEMENT'S VALUE IS THE UNIT (spec/variadic.md §3): the
	// host's results are forgotten, and a statement's convention, "its value is
	// argument 0", would make it the list, which means nothing. The call's own
	// result is then never read.
	if p.UnitValue() {
		return []V{l.one(r, Stmt{Op: OConst, Lit: &core.Term{Kind: core.KInt}})}
	}
	// A HOST'S PRODUCT IS SEVERAL VALUES (ADR 0090): a call into A × B is its
	// results, every one, so a position that holds one value refuses it as it
	// refuses a tuple (single). Returning the first was a silent projection:
	// fmt.Println(1, utf16.EncodeRune(r)) printed one unit of the pair
	// (golib-2026-11-28).
	if st := r.Stmts[len(r.Stmts)-1]; st.Op == OCall && len(st.Res) >= 2 && st.Res[0] == v && !PlantHostProductFirst {
		return st.Res
	}
	return []V{v}
}

// PlantHostProductFirst lowers a call into a host's product as its first
// result alone, the silent projection.
var PlantHostProductFirst bool

// single lowers a term in a position that holds ONE value, and refuses a term
// that yields several. A tuple is several values, so a tuple where one value
// is wanted has no representation there: a table of tuples handed to a host
// as one table, `(strings.Join (array (tuple "a" "1") …) "-")`, was lowered as
// the table of first components, `[]string{"a", …}`, and printed a wrong
// answer (variadic-2026-10-08). Taking the first value silently was the bug.
func (l *lowerer) single(t *core.Term, r *Region) V {
	vs := l.value(t, r)
	if len(vs) != 1 {
		l.manyValues(t, len(vs))
	}
	return vs[0]
}

// letValue lowers a residual let's value, which its one binder holds: several
// values, a tuple or a variant's tag and slots, have no representation there,
// and keeping the first was the silent loss single refuses (ADR 0071 made the
// path reachable: a variant's payload bound outside its constructor).
func (l *lowerer) letValue(t *core.Term, r *Region) []V {
	vs := l.value(t, r)
	if len(vs) > 1 {
		l.manyValues(t, len(vs))
	}
	return vs
}

func (l *lowerer) manyValues(t *core.Term, n int) {
	l.fail("%s is %d values where one is wanted: a tuple, or a variant, which is its tag and its slots "+
		"(ADR 0042), has no representation in this position (a table of tuples is flattened only where "+
		"the program builds it, products.md; a variant is one value only where case-of-case eliminates it)",
		core.ShowTerm(t), n)
}

func (l *lowerer) values(ts []*core.Term, r *Region) []V {
	out := make([]V, len(ts))
	for i, a := range ts {
		out[i] = l.single(a, r)
	}
	return out
}

// threadedCall emits a call with several results and returns the values of its
// threaded results, the ones the core binds. A WRITE-BORROW'S BUFFER COMES BACK AS
// THE SAME STORAGE (ADR 0070): its component is the argument's own value, and the
// call is the host primitive with the host's own results (Prim.Host), so Go gets
// `n := hex.Encode(dst, src)` and nothing manufactures the pair.
func (l *lowerer) threadedCall(r *Region, name string, p emit.Prim, args []V) []V {
	if p.Host == "" {
		l.call(r, name, p, args)
		return r.Stmts[len(r.Stmts)-1].Res
	}
	hp, ok := l.prim(p.Host)
	if !ok {
		l.fail("%s writes a buffer in place, and its host call %s is not declared", core.ShowName(name), p.Host)
	}
	l.call(r, p.Host, hp, args)
	host := r.Stmts[len(r.Stmts)-1].Res
	arg := map[int]int{}
	for _, ip := range p.InPlace {
		arg[ip.Result] = ip.Arg
	}
	n := len(p.Results)
	if n == 0 && p.Result != "" {
		n = 1 // the buffer alone, written in place (a kept definition's, ADR 0113)
	}
	out := make([]V, n)
	next := 0
	for j := range out {
		if i, in := arg[j]; in {
			out[j] = args[i]
			continue
		}
		out[j] = host[next]
		next++
	}
	return out
}

// callbackArgs lowers the arguments of a call of p with a callback parameter
// (ADR 0143): each λ there an `fn` statement, its region the λ's body, its
// parameters the λ's, its yield the λ's result, and its free values the
// caller's, read in place. Its value, of the callback type, is the call's
// argument at that position, so a call's arguments stay its declaration's
// parameters, one for one. The value is second-class (W16): used once, by
// that call, which is where the region runs. ok is false for a p with no
// callback parameter.
//
// A LENDING VARIANT'S λ (emit/lend.go) is lent the call's buffer: its region's
// last parameter is the buffer, each of its exits hands back that parameter's
// version first, and the `fn` statement's operand is the lent buffer itself,
// so the region is a loop over the host's activations whose state is the
// buffer, and the call's first result b′ its last version.
func (l *lowerer) callbackArgs(r *Region, name string, p emit.Prim, args []*core.Term) ([]V, bool) {
	cb := callbackParams(p)
	if len(cb) == 0 {
		return nil, false
	}
	vs := make([]V, len(args))
	lent := V(-1)
	if p.LendOf != "" && p.LendArg < len(args) {
		lent = l.single(args[p.LendArg], r)
		vs[p.LendArg] = lent
	}
	for i, a := range args {
		if p.LendOf != "" && i == p.LendArg {
			continue
		}
		if !cb[i] {
			vs[i] = l.single(a, r)
			continue
		}
		if a.Kind != core.KFn {
			l.fail("a callback parameter takes a λ written at the call (ADR 0143), not %s", core.ShowTerm(l.named(a)))
		}
		// THE CLAIM'S SETS ARE THE HOST'S PROMISE (ADR 0053 item 4): each
		// parameter is declared in its set, as an export's parameter is
		// (ADR 0028), and nothing else bounds what the host passes.
		d, _, ok := l.tg.CallbackDecl(strings.TrimPrefix(p.Args[i], core.CallbackPrefix))
		if !ok || len(d.Params) != len(a.Params) {
			l.fail("%s's callback %s takes %d parameter(s), and the λ %d", core.ShowName(name), p.Args[i], len(d.Params), len(a.Params))
		}
		body := &Region{Params: l.freshN(len(a.Params))}
		for j, q := range body.Params {
			if p.LendOf != "" && j == len(body.Params)-1 {
				continue // the lent buffer: its type is the operand's
			}
			l.decl[q] = d.Params[j]
		}
		l.push(body.Params, a.Params)
		l.tail(a.Closed(), body, false)
		l.pop()
		st := Stmt{Op: OFn, Type: p.Args[i], Sub: []*Region{body}, Src: l.named(a)}
		if lent >= 0 {
			st.Args = []V{lent}
		}
		f := l.one(r, st)
		l.decl[f] = p.Args[i]
		vs[i] = f
	}
	return vs, true
}

// call emits a primitive call with its declared number of results.
func (l *lowerer) call(r *Region, name string, p emit.Prim, args []V) V {
	// A call writing a buffer in place is lowered only by its continuation
	// (threadedCall), which binds the buffer to its argument; here its template,
	// the host's own call, would be printed against the threaded results.
	if p.Host != "" {
		l.fail("%s writes a buffer in place and reaches lowering without its continuation", core.ShowName(name))
	}
	// A HOST CALL HAS A TEMPLATE. A primitive with none is a structural kind
	// this lowering does not know, and printing it as a call printed `()`:
	// the cell forms did, before their lowering existed (outcells-2026-10-09).
	// A NAME REALIZED BY A TERM (ADR 0089) has no template: RealizeOps
	// substitutes the term's instance for the call. Nor has a C function (ADR
	// 0094), whose call the printer derives from its prototype.
	if p.Form == "" && p.CSym == "" && !termRealized(l.tg, name) {
		l.fail("%s has no template and no lowering: a %s is not a host call", core.ShowName(name), p.Kind)
	}
	n := 1
	if len(p.Results) >= 2 {
		n = len(p.Results)
	}
	res := l.freshN(n)
	for i, v := range res {
		switch {
		case p.LendOf != "" && i == 0:
			// b′, the lent buffer's version: the operand's type, which typing
			// equates (lend.go); `buffer any` declares nothing of it
		case n >= 2 && declares(p.Results[i]):
			l.decl[v] = p.Results[i]
		case n == 1 && p.Kind != "stmt" && declares(p.Result):
			l.decl[v] = p.Result
		}
	}
	l.emit(r, Stmt{Op: OCall, Name: name, Args: args, Res: res})
	return res[0]
}

// declares reports whether a declared type says more than the solver would:
// a range, or a host's own name. `int` and `any` say nothing unification does
// not.
func declares(ty string) bool {
	return ty != "" && ty != "any" && ty != "int"
}

// integerOp classifies a primitive once, here, as the language's integer
// operation it is (spec §1.2, §8.1): by the target's own classification
// (emit.ArithOp, emit.CmpOp), and only where the primitive is an integer one —
// `go.f+` is a float call, not `add`.
func (l *lowerer) integerOp(name string, p emit.Prim, n int) (Op, Mode, bool) {
	o, m, ok := classify(l.tg, name, p, n, l.opt)
	if !ok {
		return 0, 0, false
	}
	for _, a := range p.Args {
		if l.tg.ValueType(a) != "int" {
			return 0, 0, false // an overloaded host operator: decided after typing (promote)
		}
	}
	if len(p.Args) != n {
		return 0, 0, false
	}
	return o, m, true
}

// classify is the operation a primitive would be if its operands are
// integers: the target's own classification (emit.ArithOp, emit.CmpOp), where
// nothing in its declaration says otherwise — `go.f+` declares f64 and is a
// float call, and JavaScript's `+` declares `any` and is decided by its
// operands (promote).
func classify(tg *emit.Target, name string, p emit.Prim, n int, opt Options) (Op, Mode, bool) {
	// THE POWER IS THE LANGUAGE'S ON EVERY TARGET (ADR 0185), stated or not:
	// one operation for the decision, expanded after it (pow.go)
	if name == emit.PowerName && n == 2 {
		mode := MNone
		if opt.Decided {
			mode = MExact
		}
		return OPow, mode, true
	}
	// A TARGET THAT STATES ITS REALIZATIONS (ADR 0088, 0089) is read by the
	// statement: a host operation is the language's operation whose stated
	// realizations hold it, on its domain, and nothing is read off a name.
	if tg.States() {
		lang, ok := tg.StatedOp(name)
		if !ok {
			return 0, 0, false
		}
		o, ok := LanguageOp[lang]
		if !ok || (o == ONot) != (n == 1) {
			return 0, 0, false
		}
		mode := MNone
		if opt.Decided && !o.IsCmp() {
			mode = MExact
			if emit.IsCheckedName(name) {
				mode = MTrap
			}
		}
		return o, mode, true
	}
	open := func(ty string) bool { return ty == "" || ty == "any" || tg.ValueType(ty) == "int" }
	for _, a := range p.Args {
		if !open(a) {
			return 0, 0, false
		}
	}
	// THE LANGUAGE'S BOOLEAN OPERATIONS are the language's names only (ADR
	// 0082): a host's own `js.&` is π₃₂ˢ of the and and `java.>>` masks its
	// count, so a program naming one gets the host's meaning, a call.
	if o, ok := bitOps[name]; ok && len(p.Args) == n && (n == 1) == (o == ONot) {
		mode := MNone
		if opt.Decided {
			mode = MExact
		}
		return o, mode, true
	}
	if open(p.Result) {
		ops := map[string]Op{"add": OAdd, "sub": OSub, "mul": OMul, "neg": ONeg, "div": ODiv, "rem": ORem}
		if o, ok := ops[emit.ArithOp(name, n)]; ok {
			if (o == ODiv || o == ORem) && !IntegerDivision(tg, name, p) {
				return 0, 0, false // a host's division in the reals is not ℤ's
			}
			mode := MNone
			if opt.Decided {
				mode = MExact
				if emit.IsCheckedName(name) {
					mode = MTrap
				}
			}
			return o, mode, true
		}
	}
	if n == 2 && (p.Result == "bool" || p.Result == "" || p.Result == "any") {
		ops := map[string]Op{"eq": OEq, "ne": ONe, "lt": OLt, "le": OLe, "gt": OGt, "ge": OGe}
		if o, ok := ops[emit.CmpOp(name)]; ok {
			return o, MNone, true
		}
	}
	return 0, 0, false
}

// termRealized reports a language name whose stated first realization is a
// term (ADR 0089).
func termRealized(tg *emit.Target, name string) bool {
	names, _, ok := tg.RealizedNames(name)
	return ok && tg.IsDefinition(names[0])
}

// LanguageOp is the IR's operation for each of the language's integer names.
var LanguageOp = map[string]Op{"+": OAdd, "-": OSub, "*": OMul, "/": ODiv, "%": ORem,
	"=": OEq, "<": OLt, "<=": OLe, ">": OGt, ">=": OGe,
	"&": OAnd, "|": OOr, "⊕": OXor, "~": ONot, "<<": OShl, ">>": OShr, "mod": OMod}

// via is the host operation a statement of o is computed by, where it is not
// o's first stated realization: a host operation a realization's term names
// (ADR 0089). "" elsewhere, and on a target that states nothing.
func via(tg *emit.Target, o Op, name string) string {
	if !tg.States() || !o.IsArith() {
		return ""
	}
	lang := opLanguageName(o)
	names, _, _ := tg.RealizedNames(lang)
	if name == lang || len(names) == 0 || name == names[0] {
		return ""
	}
	return name
}

func opLanguageName(o Op) string {
	for n, x := range LanguageOp {
		if x == o {
			return n
		}
	}
	return ""
}

// isLanguageTable reports whether an index primitive reads a language table,
// whose element type is the table's: then it is `index` (spec §8.1).
func (l *lowerer) isLanguageTable(p emit.Prim) bool {
	return len(p.Args) == 2 && (core.ArrayElem(p.Args[0]) != "" || l.aliasElem(p.Args[0]))
}

func (l *lowerer) aliasElem(ty string) bool {
	_, ok := newUnifier(l.tg).aliasOf(ty)
	return ok
}

// tableRule recognises `(table n (fn (i) e))`.
func (l *lowerer) tableRule(t *core.Term) (*core.Term, *core.Term, bool) {
	if t.Kind != core.KApp || len(t.Kids) != 3 || t.Kids[0].Kind != core.KName {
		return nil, nil, false
	}
	if p, ok := l.prim(t.Kids[0].Name); !ok || p.Kind != "table" {
		return nil, nil, false
	}
	rule := t.Kids[2]
	if rule.Kind != core.KFn || len(rule.Params) != 1 {
		return nil, nil, false
	}
	return rule, t.Kids[1], true
}

// eliminator lowers the three shapes whose operator is an application: a host
// call's continuation (ADR 0027), a map read's, and a tuple's, which is a join
// point (ADR 0031). `then` continues with the continuation's body.
func (l *lowerer) eliminator(t *core.Term, r *Region, then func(*core.Term) []V) ([]V, bool) {
	op, args := t.Kids[0], t.Kids[1:]
	if len(args) != 1 || args[0].Kind != core.KFn {
		return nil, false
	}
	k := args[0]
	if op.Kind == core.KApp && op.Kids[0].Kind == core.KName {
		if p, ok := l.prim(op.Kids[0].Name); ok && len(p.Results) >= 2 && len(k.Params) == len(p.Results) {
			vs, cb := l.callbackArgs(r, op.Kids[0].Name, p, op.Kids[1:])
			if !cb {
				vs = l.values(op.Kids[1:], r)
			}
			res := l.threadedCall(r, op.Kids[0].Name, p, vs)
			l.push(res, k.Params)
			out := then(k.Closed())
			l.pop()
			return out, true
		}
	}
	// A map read under its eliminator: `((m k) (fn (#t #p) b))`. A table of
	// pairs' element taken apart has the same shape, and the flattening pass
	// rewrites it to its projections before it reaches here (emit/product.go,
	// the book's finding 64).
	// The map is a variable, or a named form giving one (a literal `map`, a
	// `build-map` scope): a variable applied, or a λ, at its place is another
	// shape, (((m k) L) K), a read's elimination itself eliminated (the book's
	// finding 100), whose "key" L was lowered as a value and refused.
	if op.Kind == core.KApp && len(op.Kids) == 2 && len(k.Params) >= 2 && op.Kids[0].Kind != core.KName &&
		(isMapTerm(op.Kids[0]) || PlantReadShapeLoose) &&
		(len(k.Params) == 2 || emit.IsMapSlots(k.Params[1:])) {
		m := l.single(op.Kids[0], r)
		key := l.single(op.Kids[1], r)
		res := l.freshN(len(k.Params)) // the tag and the value's slots, one per component
		l.emit(r, Stmt{Op: ORead, Args: []V{m, key}, Res: res})
		l.push(res, k.Params)
		out := then(k.Closed())
		l.pop()
		return out, true
	}
	// A tuple where β cannot reach it: the producer's values ARE the
	// continuation's names. No projection and no copy (L5). THE UNIT is the
	// tuple of none, (() (fn () b)) = b: a loop of the unit followed by its
	// continuation, windows' `main` before ExitProcess, which the interval
	// route's lowering refused (mapvalue-2026-11-18, vcell-2026-11-18).
	if len(k.Params) == 0 && !PlantUnitUneliminated {
		// 1 is terminal: whatever holds the unit, it binds nothing
		l.value(op, r)
		l.push(nil, nil)
		out := then(k.Closed())
		l.pop()
		return out, true
	}
	if len(k.Params) >= 2 {
		vs := l.value(op, r)
		if len(vs) != len(k.Params) {
			l.fail("a producer of %d values bound to %d names", len(vs), len(k.Params))
		}
		l.push(vs, k.Params)
		out := then(k.Closed())
		l.pop()
		return out, true
	}
	return nil, false
}

// tail lowers a term in TAIL position of r. In a loop body a leaf is a `break`
// and `again` is a `continue`; elsewhere a leaf yields.
func (l *lowerer) tail(t *core.Term, r *Region, loop bool) {
	leaf := func(vs []V) {
		r.Args = vs
		if loop {
			r.T = TBreak
		} else {
			r.T = TYield
		}
	}
	if t.Kind != core.KApp || core.IsRequire(t) {
		leaf(l.value(t, r))
		return
	}
	if core.IsProvenFact(t) {
		l.awaitInvariant(t)
		l.tail(t.Kids[3], r, loop)
		return
	}
	if core.IsRequireWhere(t) {
		l.undecided++
		l.elementClaim(t, r)
		l.awaitInvariant(t)
		l.tail(t.Kids[3], r, loop)
		return
	}
	op, args := t.Kids[0], t.Kids[1:]
	if op.Kind == core.KName {
		if op.Name == "again" {
			if !loop {
				l.fail("`again` outside a loop's tail (ADR 0015)")
			}
			r.T, r.Args = TContinue, l.values(args, r)
			return
		}
		// ABANDON ENDS THE PROCESS (spec/errors.md §8): crash : E → 0. The call
		// is the region's last statement, and the region has no successor.
		// A CALL INTO ∅ (ADR 0090) never returns either: 0 is initial.
		if l.tg.IsBottom(op.Name) {
			if p, ok := l.prim(op.Name); ok {
				l.call(r, op.Name, p, l.values(args, r))
				r.T, r.Args = TUnreachable, nil
				return
			}
		}
		if p, ok := l.prim(op.Name); ok {
			switch {
			case p.Kind == "cond" && len(args) == 3:
				c, gt, ge := l.cond(args[0], r)
				th, el := &Region{}, &Region{}
				l.guarded(th, gt, func() { l.tail(args[1], th, loop) })
				l.guarded(el, ge, func() { l.tail(args[2], el, loop) })
				r.T, r.Cond, r.Then, r.Else = TBranch, c, th, el
				return
			case p.Kind == "let" && len(args) == 2 && args[1].Kind == core.KFn:
				vs := l.letValue(args[0], r)
				l.push(vs[:1], args[1].Params)
				l.tail(args[1].Closed(), r, loop)
				l.pop()
				return
			}
		}
	}
	if op.Kind == core.KFn {
		var vs []V
		for _, a := range args {
			vs = append(vs, l.single(a, r))
		}
		l.push(vs, op.Params)
		l.tail(op.Closed(), r, loop)
		l.pop()
		return
	}
	if op.Kind == core.KApp {
		if _, ok := l.eliminator(t, r, func(body *core.Term) []V { l.tail(body, r, loop); return nil }); ok {
			return
		}
	}
	leaf(l.value(t, r))
}

// arity is a region's result count read at its first leaf, or at the second
// when the first has none; a region that never leaves (every leaf jumps) has 1
// by convention, which W4 then checks against nothing.
func arity(a, b int) int {
	if a >= 0 {
		return a
	}
	if b >= 0 {
		return b
	}
	return 1
}

func yieldArity(r *Region) int {
	switch r.T {
	case TYield:
		return len(r.Args)
	case TBranch:
		if n := yieldArity(r.Then); n >= 0 {
			return n
		}
		return yieldArity(r.Else)
	}
	return -1
}

func breakArity(r *Region) int {
	switch r.T {
	case TBreak:
		return len(r.Args)
	case TBranch:
		if n := breakArity(r.Then); n >= 0 {
			return n
		}
		return breakArity(r.Else)
	}
	return -1
}

// assumeWhere lowers an export's `where` to `assume`s at the function's entry.
// At an export the precondition is ASSUMED, since the callers are outside the
// program (ADR 0028), and an assumption is what refinements.md §3a's second
// route discharges an obligation with. The `where` names parameters; they are
// read here as the entry frame's values. A `where` lowering does not know is
// skipped: an assumption only ever adds facts, so dropping one is sound.
func (l *lowerer) assumeWhere(sig *core.Sig, f *Func) {
	if sig == nil || sig.Where == nil {
		return
	}
	names := make([]string, len(sig.Params))
	above := map[string]bool{}
	for i, p := range sig.Params {
		names[i] = p.Name
		// The `where` is the SOURCE's term, written before the representation
		// passes (PromoteBig, SelectWords) moved a parameter above the word;
		// its operations on that parameter would not mean what they mean now.
		// Those conjuncts are not assumed, and the rest are: `search(t, x ∈
		// Int) where len(t) <= 10^9` keeps its bound on t with x a big integer
		// (ADR 0147), where the whole `where` was dropped
		if vt := l.tg.ValueType(p.Type); vt == core.BigType || vt == core.U64Type {
			if PlantWhereDroppedWhole {
				return
			}
			above[p.Name] = true
		}
	}
	// ONE ASSUMPTION, THE WHERE WITHOUT ITS FORMULAS: a formula (ADR 0145) is
	// the logic's and never lowered, a set's claim and not a value (ADR 0049),
	// so its conjuncts are dropped and the rest is the conjunction it was, its
	// lowering the same text as before the logic
	if w := withoutConjuncts(sig.Where, func(c *core.Term) bool { return core.HasFormula(c) || namesFree(c, above) }); w != nil {
		l.assume(bindNames(w, names, 0), f.Body)
	}
}

// PlantWhereDroppedWhole drops an export's whole `where` when any parameter is
// above the word, as before: chapter 13's search with x ∈ Int then loses
// len(t) <= 10^9 and is refused (TestAWheresWordConjunctsAreAssumed).
var PlantWhereDroppedWhole bool

// namesFree reports a name of the set free in t, by its spelling (a `where`
// over the header's names, before they are bound).
func namesFree(t *core.Term, names map[string]bool) bool {
	if t == nil || len(names) == 0 {
		return false
	}
	if t.Kind == core.KName && names[t.Name] {
		return true
	}
	for _, k := range t.Kids {
		if namesFree(k, names) {
			return true
		}
	}
	return false
}

// withoutConjuncts is a `where` with every conjunct drop holds of removed, D's
// (if a b false) rebuilt around the rest, or nil when none is left.
func withoutConjuncts(t *core.Term, drop func(*core.Term) bool) *core.Term {
	if t.Kind == core.KApp && len(t.Kids) == 4 && t.Kids[0].Kind == core.KName && t.Kids[0].Name == "if" &&
		t.Kids[3].Kind == core.KBool && t.Kids[3].Int == 0 {
		a, b := withoutConjuncts(t.Kids[1], drop), withoutConjuncts(t.Kids[2], drop)
		switch {
		case a == nil:
			return b
		case b == nil:
			return a
		case a == t.Kids[1] && b == t.Kids[2]:
			return t
		}
		return core.App(t.Kids[0], a, b, t.Kids[3])
	}
	if drop(t) {
		return nil
	}
	return t
}

// assume lowers term into r as an assumption, or, where lowering does not
// know it, leaves the lowerer as it was: its statements, its value count, its
// frames, and every map entry made for a value past the count. The frames are
// restored whole: an arm's guard renames its binder's entry to a π (guarded),
// and the failure skips the undo, so binary search's `len(a)` after a `where`
// arm `len(a) <= 1000000` whose other side failed read the π's value as the
// table (W2, W6; logic3-2026-11-20). An assumption dropped is sound.
func (l *lowerer) assume(term *core.Term, r *Region) {
	mark, nv := len(r.Stmts), l.nv
	frames, names, undecided := append([][]V(nil), l.frames...), append([][]string(nil), l.names...), l.undecided
	defer func() {
		if x := recover(); x != nil {
			if _, ok := x.(lowerError); !ok {
				panic(x)
			}
			r.Stmts, l.nv = r.Stmts[:mark], nv
			if !PlantLowerFramesLeft {
				l.frames, l.names = frames, names
			}
			l.undecided = undecided
			for v := range l.decl {
				if int(v) >= nv {
					delete(l.decl, v)
				}
			}
			for v := range l.lenOfV {
				if int(v) >= nv {
					delete(l.lenOfV, v)
				}
			}
			for _, ms := range []map[*core.Term][]V{l.marks, l.elemMarks} {
				for k, vs := range ms {
					for _, v := range vs {
						if int(v) >= nv {
							delete(ms, k)
							break
						}
					}
				}
			}
		}
	}()
	c := l.single(term, r)
	l.emit(r, Stmt{Op: OAssume, Args: []V{c}})
}

// A PROVEN INVARIANT IS ASSUMED AT ITS LOOP'S HEAD (Hoare's rule, j.md §2.8):
// decided by the refinement layer, I holds at entry and is kept by every
// `again`, so it holds of the loop's variables wherever the body begins, a
// theorem about every execution, and the decision may assume it there as the
// refinement layer does. Without it the decision knew of repair's 0 ≤ s ≤ i
// only through a reading of a guard that was unsound (templates-2026-11-26).
// Only the mark of a proven invariant whose body is the loop itself, and of
// its conjuncts only comparisons of linear terms over the variables, which
// lower to no effect.
func (l *lowerer) awaitInvariant(t *core.Term) {
	// only a PROVEN invariant: an undecided mark is lowered too, by the range
	// decision (DischargeRanges) among others, and assuming it there would let
	// the IR's facts take for granted what is still owed
	if PlantInvariantUnassumed || !core.IsProvenInvariant(t) || t.Kids[2].Kind != core.KFn {
		return
	}
	// the loop carries what it writes first (spec/local.md §2.1): an invariant
	// that reads no buffer's elements is over the loop's own variables, the last
	if lam := l.tailLoop(t.Kids[3]); lam != nil && len(lam.Params) >= len(t.Kids[2].Params) {
		if l.invs == nil {
			l.invs = map[string]*core.Term{}
		}
		l.invs[core.ShowTerm(lam)] = t.Kids[2]
	}
}

// tailLoop is the λ of the loop in t's tail, through a build's or a let's
// body: where the state translation puts a loop that writes a buffer (the
// mark encloses the build, the invariant's λ taking the buffer first,
// core/cell.go). Matched at the loop by the λ's text, not its pointer
// (`Closed` rebuilds a body, and a map keyed by a term answers about a copy),
// so a loop elsewhere in t, an initial value's or a size's, never takes it.
func (l *lowerer) tailLoop(t *core.Term) *core.Term {
	for t != nil && t.Kind == core.KApp && len(t.Kids) >= 2 && t.Kids[0].Kind == core.KName {
		p, ok := l.prim(t.Kids[0].Name)
		if !ok {
			return nil
		}
		last := t.Kids[len(t.Kids)-1]
		switch {
		case p.Kind == "iterate" && t.Kids[1].Kind == core.KFn:
			return t.Kids[1]
		case (p.Kind == "table-build" || p.Kind == "let") && last.Kind == core.KFn:
			t = last.Closed()
		default:
			return nil
		}
	}
	return nil
}

func (l *lowerer) assumeInvariant(inv *core.Term, body *Region) {
	if inv == nil || len(inv.Params) > len(body.Params) {
		return
	}
	l.push(body.Params[len(body.Params)-len(inv.Params):], inv.Params)
	defer l.pop()
	var conj func(c *core.Term)
	conj = func(c *core.Term) {
		if c.Kind == core.KApp && len(c.Kids) == 4 && c.Kids[0].Kind == core.KName && c.Kids[0].Name == "if" &&
			c.Kids[3].Kind == core.KBool && !c.Kids[3].IsTrue() {
			conj(c.Kids[1])
			conj(c.Kids[2])
			return
		}
		if c.Kind != core.KApp || len(c.Kids) != 3 || c.Kids[0].Kind != core.KName || !linearCmp(c.Kids[0].Name) ||
			!linearTerm(c.Kids[1]) || !linearTerm(c.Kids[2]) {
			return
		}
		v := l.single(c, body)
		l.emit(body, Stmt{Op: OAssume, Args: []V{v}})
	}
	conj(inv.Closed())
}

func linearCmp(op string) bool {
	switch op {
	case "<", "<=", ">", ">=", "=", "==":
		return true
	}
	return false
}

// linearTerm is a term of integer constants and variables under + and −.
func linearTerm(t *core.Term) bool {
	switch t.Kind {
	case core.KInt, core.KBound, core.KName:
		return true
	case core.KApp:
		if len(t.Kids) == 3 && t.Kids[0].Kind == core.KName && (t.Kids[0].Name == "+" || t.Kids[0].Name == "-") {
			return linearTerm(t.Kids[1]) && linearTerm(t.Kids[2])
		}
	}
	return false
}

// PlantInvariantUnassumed assumes nothing of a proven invariant at its loop's head: the evaluator's (eval/claim.go), and the
// old lowering's, which lowers it as its body alone, as
// before: i − s under 0 ≤ s ≤ i is [−100, 100] at the loop's exit, and
// repair's k + i − s unbounded below, every windows program that reads text
// refused (TestAProvenInvariantIsAssumedAtTheLoopsHead).
var PlantInvariantUnassumed bool

// PlantLowerFramesLeft leaves the frames as a failed assumption left them, as
// first built: a guard's π then stands for its binder after the arm
// (TestAFailedAssumptionLeavesTheFrames).
var PlantLowerFramesLeft bool

// bindNames reads a signature's term, which names parameters, against the
// entry frame: each name becomes that frame's slot.
func bindNames(t *core.Term, names []string, depth int) *core.Term {
	switch t.Kind {
	case core.KName:
		for i, n := range names {
			if n == t.Name {
				return &core.Term{Kind: core.KBound, Depth: depth, Index: i}
			}
		}
		return t
	case core.KFn:
		out := *t
		out.Kids = []*core.Term{bindNames(t.Closed(), names, depth+1)}
		return &out
	case core.KApp:
		out := *t
		out.Kids = make([]*core.Term, len(t.Kids))
		for i, k := range t.Kids {
			out.Kids[i] = bindNames(k, names, depth)
		}
		return &out
	}
	return t
}

// ---------------------------------------------------------------- π-parameters (spec §6)

type guard struct {
	bound *core.Term // the binder whose frame entry the arm renames
	of    V
	rel   string
	other V
	len   bool
}

func flip(rel string) string {
	switch rel {
	case "lt":
		return "gt"
	case "le":
		return "ge"
	case "gt":
		return "lt"
	case "ge":
		return "le"
	}
	return rel
}

func negate(rel string) string {
	switch rel {
	case "lt":
		return "ge"
	case "le":
		return "gt"
	case "gt":
		return "le"
	case "ge":
		return "lt"
	case "eq":
		return "ne"
	case "ne":
		return "eq"
	}
	return rel
}

var cmpRel = map[Op]string{OEq: "eq", ONe: "ne", OLt: "lt", OLe: "le", OGt: "gt", OGe: "ge"}

// lenBinder answers, for a value defined as (len x), x's binder as a variable
// of the current frame, while x is in scope.
func (l *lowerer) lenBinder(v V) (*core.Term, bool) {
	src, ok := l.lenOfV[v]
	if !ok || src[0] >= len(l.frames) || src[1] >= len(l.frames[src[0]]) {
		return nil, false
	}
	return &core.Term{Kind: core.KBound, Depth: len(l.frames) - 1 - src[0], Index: src[1]}, true
}

// lenOf recognises `(len X)` with X a bound variable.
func (l *lowerer) lenOf(t *core.Term) (*core.Term, bool) {
	if t.Kind == core.KApp && len(t.Kids) == 2 && t.Kids[0].Kind == core.KName && t.Kids[1].Kind == core.KBound {
		if p, ok := l.prim(t.Kids[0].Name); ok && (p.Kind == "len" || l.tg.IsLengthName(t.Kids[0].Name)) {
			return t.Kids[1], true
		}
	}
	return nil, false
}

// cond lowers a branch's condition and returns the guards each arm has: a
// comparison guards each operand that is a bound value or the length of one; a
// connective guards what it implies on the arm where it is decided.
func (l *lowerer) cond(t *core.Term, r *Region) (V, []guard, []guard) {
	if t.Kind == core.KApp && len(t.Kids) == 3 && t.Kids[0].Kind == core.KName {
		if p, ok := l.prim(t.Kids[0].Name); ok {
			if o, _, ok := classify(l.tg, t.Kids[0].Name, p, 2, l.opt); ok && o.IsCmp() {
				rel := cmpRel[o]
				a := l.single(t.Kids[1], r)
				b := l.single(t.Kids[2], r)
				// The comparison is the language's where its operands are
				// declared integers, and a call otherwise (promote decides it
				// once they are typed). Its guards are π-parameters either
				// way: a π is the identity (L9), so one on a float is idle,
				// never wrong.
				var c V
				if _, _, definite := l.integerOp(t.Kids[0].Name, p, 2); definite {
					c = l.one(r, Stmt{Op: o, Args: []V{a, b}})
				} else {
					c = l.call(r, t.Kids[0].Name, p, []V{a, b})
				}
				var th, el []guard
				add := func(x *core.Term, of V, rel string, other V, isLen bool) {
					th = append(th, guard{x, of, rel, other, isLen})
					el = append(el, guard{x, of, negate(rel), other, isLen})
				}
				if t.Kids[1].Kind == core.KBound {
					add(t.Kids[1], a, rel, b, false)
					if x, ok := l.lenBinder(a); ok {
						add(x, l.lookup(x), rel, b, true)
					}
				} else if x, ok := l.lenOf(t.Kids[1]); ok {
					add(x, l.lookup(x), rel, b, true)
				}
				if t.Kids[2].Kind == core.KBound {
					add(t.Kids[2], b, flip(rel), a, false)
					if x, ok := l.lenBinder(b); ok {
						add(x, l.lookup(x), flip(rel), a, true)
					}
				} else if x, ok := l.lenOf(t.Kids[2]); ok {
					add(x, l.lookup(x), flip(rel), a, true)
				}
				return c, th, el
			}
		}
	}
	th, el := l.implied(t, r)
	c := l.single(t, r)
	return c, th, el
}

// implied reads the guards a connective establishes: a conjunction's true arm
// has both conjuncts' guards, a disjunction's false arm both negations. Only
// operands that dominate the branch are used: bound values and literals.
func (l *lowerer) implied(t *core.Term, r *Region) (th, el []guard) {
	if t.Kind != core.KApp || t.Kids[0].Kind != core.KName {
		return nil, nil
	}
	p, ok := l.prim(t.Kids[0].Name)
	if !ok {
		return nil, nil
	}
	if o, _, ok := classify(l.tg, t.Kids[0].Name, p, len(t.Kids)-1, l.opt); ok && o.IsCmp() && len(t.Kids) == 3 {
		rel := cmpRel[o]
		dom := func(x *core.Term) (V, bool) {
			switch x.Kind {
			case core.KBound:
				return l.lookup(x), true
			case core.KInt:
				return l.single(x, r), true
			}
			return 0, false
		}
		a, okA := dom(t.Kids[1])
		b, okB := dom(t.Kids[2])
		if !okA || !okB {
			return nil, nil
		}
		if t.Kids[1].Kind == core.KBound {
			th = append(th, guard{t.Kids[1], a, rel, b, false})
			el = append(el, guard{t.Kids[1], a, negate(rel), b, false})
		}
		if t.Kids[2].Kind == core.KBound {
			th = append(th, guard{t.Kids[2], b, flip(rel), a, false})
			el = append(el, guard{t.Kids[2], b, negate(flip(rel)), a, false})
		}
		return th, el
	}
	if p.Kind == "cond" && len(t.Kids) == 4 {
		x, y, z := t.Kids[1], t.Kids[2], t.Kids[3]
		if z.Kind == core.KBool && !z.IsTrue() { // and
			tx, _ := l.implied(x, r)
			ty, _ := l.implied(y, r)
			return append(tx, ty...), nil
		}
		if y.Kind == core.KBool && y.IsTrue() { // or
			_, ex := l.implied(x, r)
			_, ez := l.implied(z, r)
			return nil, append(ex, ez...)
		}
	}
	return nil, nil
}

// guarded lowers one arm with its guards as π-parameters: each guarded binder
// is renamed, for this arm only, by overriding its frame entry.
func (l *lowerer) guarded(r *Region, gs []guard, body func()) {
	type saved struct {
		depth int
		frame []V
	}
	var undo []saved
	current := map[*core.Term]V{}
	for _, g := range gs {
		d := len(l.frames) - 1 - g.bound.Depth
		of := l.frames[d][g.bound.Index]
		if v, ok := current[g.bound]; ok {
			of = v // a second guard on one variable narrows the first π
		}
		pi := l.fresh()
		r.Pis = append(r.Pis, Pi{V: pi, Of: of, Other: g.other, Rel: g.rel, Len: g.len})
		undo = append(undo, saved{d, l.frames[d]})
		f := append([]V(nil), l.frames[d]...)
		f[g.bound.Index] = pi
		l.frames[d] = f
		current[g.bound] = pi
	}
	body()
	for i := len(undo) - 1; i >= 0; i-- {
		l.frames[undo[i].depth] = undo[i].frame
	}
}

// IntegerDivision reports whether a primitive the target classifies as `div` or
// `rem` is ℤ's truncating division (integers.md §3). The same spelling means
// different things on different hosts: Go's `/` on integers truncates, and
// JavaScript's `/` is division in the reals, embedded in floats (7/2 is 3.5).
// So it is ℤ's operation only where the declaration fixes integer operands, or
// the target names it integer division (`idiv`, `irem`).
func IntegerDivision(tg *emit.Target, name string, p emit.Prim) bool {
	seg := name
	if i := strings.LastIndex(seg, "."); i >= 0 {
		seg = seg[i+1:]
	}
	if seg == "idiv" || seg == "irem" {
		return true
	}
	if len(p.Args) == 0 {
		return false
	}
	for _, a := range p.Args {
		if tg.ValueType(a) != "int" {
			return false
		}
	}
	return true
}

// settleZeros makes each zero (OZero) concrete once typing has given it the
// type of the slot it fills. A scalar's zero is a literal, so it becomes the
// constant every printer already inlines: 0, false, 0.0, "". An integer is the
// common case, an enum's slot or a unit's (data.md §3.6: 1 is represented by
// {0} ⊂ int), and it is exactly the literal 0 a nullary constructor wrote
// before Theorem R's encoding existed. A zero no flow typed fills a slot no
// constructor of this program writes, and is that integer. A non-scalar zero
// stays OZero, and each printer spells its host's.
func settleZeros(f *Func, declared []string) {
	zero := map[V]bool{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if r.Stmts[i].Op == OZero {
				zero[r.Stmts[i].Res[0]] = true
			}
		}
	})
	var yields func(r *Region)
	yields = func(r *Region) {
		switch r.T {
		case TYield:
			for j, a := range r.Args {
				if zero[a] && j < len(declared) && (f.Types[a] == "" || f.Types[a] == "any") {
					f.Types[a] = declared[j]
				}
			}
		case TBranch:
			yields(r.Then)
			yields(r.Else)
		}
	}
	yields(f.Body)
	// And the function's own result: typing read it off the first yield, whose
	// component may be a zero it had not typed. The signature's is the type.
	for j := range f.Results {
		if (f.Results[j] == "" || f.Results[j] == "any") && j < len(declared) && declared[j] != "" {
			f.Results[j] = declared[j]
		}
	}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OZero {
				continue
			}
			v := s.Res[0]
			switch ty := f.Types[v]; {
			case ty == "" || ty == "any" || ty == "int" || strings.HasPrefix(ty, "int "):
				if ty == "" || ty == "any" {
					f.Types[v] = "int"
				}
				s.Op, s.Lit = OConst, &core.Term{Kind: core.KInt}
			case ty == core.U64Type && !PlantUZeroOpen:
				// 0 ∈ U: the unsigned word's zero is the integer 0, a fact [0, 0] that a join with the slot's selected value
				// leaves that value's (ReadUvarint's 'ok payload, typed u64 by the evaluator, was ⊤ and refused in S)
				s.Op, s.Lit = OConst, &core.Term{Kind: core.KInt}
			case ty == "bool":
				s.Op, s.Lit = OConst, core.Bool(false)
			case ty == "f64":
				s.Op, s.Lit = OConst, core.Decimal(core.NewDec(new(big.Int), 0))
			case ty == "string":
				s.Op, s.Lit = OConst, core.Str("")
			}
		}
	})
}

// PlantUZeroOpen leaves the unsigned word's zero an OZero, its fact ⊤ (TestTheZeroOfTheUnsignedWordIsZero).
var PlantUZeroOpen bool

// opName is the name an application's head calls, or "".
func opName(t *core.Term) string {
	if t.Kind == core.KApp && len(t.Kids) > 0 && t.Kids[0].Kind == core.KName {
		return t.Kids[0].Name
	}
	return ""
}

// bitOps are the language's Boolean operations, shifts and Euclidean remainder
// by their core names (ADR 0082; core.LanguageSignature).
var bitOps = map[string]Op{"&": OAnd, "|": OOr, "⊕": OXor, "~": ONot, "<<": OShl, ">>": OShr, "mod": OMod}

// PlantAnyIsOneResult counts a header's unstated result as one declared, as
// before: a computed pair is then refused (TestAnUnstatedResultIsTheBodys).
var PlantAnyIsOneResult bool

// isRangeType reports a canonical range, `int 0 4294967295`.
func isRangeType(ty string) bool {
	_, _, ok := core.IntRangeBig(ty)
	return ok
}

// isMapTerm reports a term that can be a map at a read's head: a variable, or
// an application of a named form (a literal `map`, a `build-map` scope). A
// variable applied to an argument, (#vm k), is a read itself, and a λ is no map.
func isMapTerm(m *core.Term) bool {
	switch m.Kind {
	case core.KBound:
		return true
	case core.KApp:
		return len(m.Kids) > 0 && m.Kids[0].Kind == core.KName
	}
	return false
}

// PlantReadShapeLoose takes any application under an eliminator for a map
// read, as before finding 100: (((m k) L) K) then lowers L as a key.
var PlantReadShapeLoose bool

// PlantUnitUneliminated refuses (() (fn () b)) at lowering again: a claim in
// windows' `main` loop is left to the refinement layer alone
// (TestAScalarCellIsTheHostsCell).
var PlantUnitUneliminated bool

// handleEqs makes each `==` whose operands are typed one handle kind that
// kind's equality, the host operation `icmp eq ptr` (ADR 0146 item 2): the
// language's `=` is ℤ's, and a kind's is the host's. It runs once typing has
// given every value its type, which the lowering does not know for a payload
// taken from an Option. It reports whether anything changed.
func handleEqs(tg *emit.Target, f *Func) bool {
	changed := false
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OEq || len(s.Args) != 2 || PlantHandleEqAsInteger {
				continue
			}
			ty := f.Types[s.Args[0]]
			if ty == "" || ty != f.Types[s.Args[1]] || !tg.HandleKind(ty) {
				continue
			}
			if _, ok := tg.Prims[emit.HandleEq(ty)]; !ok {
				continue
			}
			s.Op, s.Name, s.Mode, s.Via = OCall, emit.HandleEq(ty), MNone, ""
			changed = true
		}
	})
	if !changed {
		return false
	}
	// A π names an operand of an IR comparison on one arm (spec §6), and a
	// comparison that became the kind's call is none, as big.go's stripPis
	// says of `big<`: each π on a handle is renamed to its source, the same
	// handle
	ren := map[V]V{}
	f.Walk(func(r *Region) {
		out := r.Pis[:0]
		for _, pi := range r.Pis {
			if tg.HandleKind(f.Types[pi.Of]) || tg.HandleKind(f.Types[pi.Other]) {
				ren[pi.V] = pi.Of
				continue
			}
			out = append(out, pi)
		}
		r.Pis = out
	})
	renameAway(f, ren)
	return true
}

// diagonals makes each `==` at a sort other than ℤ's that sort's diagonal
// (ADR 0186): the host's equality, a call, where its representation is
// injective on the sort; the derived term otherwise, its instance checked once
// against its header and inlined, as a map's realization is (maps.go). A π on
// an operand of such a comparison is renamed to its source: the comparison is
// a call, and a π states only an IR comparison's literal (Theorem E).
func diagonals(tg *emit.Target, f *Func) (bool, error) {
	if PlantDiagonalAsInteger {
		return false, nil
	}
	changed := false
	ren := map[V]V{}
	gone := map[V]bool{}
	var err error
	var region func(r *Region)
	region = func(r *Region) {
		out := make([]Stmt, 0, len(r.Stmts))
		for _, s := range r.Stmts {
			for _, sub := range s.Sub {
				region(sub)
			}
			key := ""
			if s.Op == OEq && len(s.Args) == 2 && len(s.Res) == 1 {
				key = emit.DiagonalKey(f.Types[s.Args[0]])
				if k := emit.DiagonalKey(f.Types[s.Args[1]]); k != key {
					key = ""
				}
			}
			if key == "" {
				out = append(out, s)
				continue
			}
			changed = true
			gone[s.Args[0]], gone[s.Args[1]] = true, true
			name, def := tg.Diagonal(key)
			if !def {
				s.Op, s.Name, s.Mode, s.Via = OCall, name, MNone, ""
				out = append(out, s)
				continue
			}
			c, e := Instance(tg, name)
			if e != nil {
				if err == nil {
					err = fmt.Errorf("Δ at %s on target %s: %w", key, tg.Name, e)
				}
				out = append(out, s)
				continue
			}
			out = inlineInto(f, out, c, s.Args, s.Res, ren)
		}
		r.Stmts = out
		if r.T == TBranch {
			region(r.Then)
			region(r.Else)
		}
	}
	region(f.Body)
	if err != nil || !changed {
		return changed, err
	}
	f.Walk(func(r *Region) {
		out := r.Pis[:0]
		for _, pi := range r.Pis {
			if gone[pi.Of] || gone[pi.Other] {
				ren[pi.V] = pi.Of
				continue
			}
			out = append(out, pi)
		}
		r.Pis = out
	})
	renameAway(f, ren)
	return true, nil
}

// PlantHandleEqAsInteger leaves `==` between two handles the integer
// equality, as the lowering made it: IR_P then does not verify, a handle
// flowing into (eq …) (TestAHandleIsAHostTypeAndItsFailureANiche).
var PlantHandleEqAsInteger bool
