package eval

import (
	"fmt"
	"math/big"
	"os"
	"strings"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/ir"
)

// header is a definition's arguments as its header says they are: each in its parameter's set (spec/eval.md §5).
func (e *ev) header(f clo, as []Val) []Val {
	sig := e.p.Sigs[f.def]
	if f.def == "" || sig == nil || len(sig.Params) != len(as) {
		return as
	}
	out := append([]Val(nil), as...)
	for i, p := range sig.Params {
		if pl, ok := as[i].(place); ok {
			e.lentAt(pl, p.Type)
		}
		e.owesPurity(f.def, i, p, as[i])
		out[i] = e.in(as[i], p.Type, f.def, p.Name)
		if e.logic == nil && !e.cur.closed && saysOf(p.Type) {
			switch w := e.read(as[i]).(type) {
			case tab, rule, graph, seg:
				e.tableIn(w, p.Type, f.def, p.Name)
			}
		}
	}
	if sig.Written != nil && e.logic == nil {
		e.holds(e.over(f.def+"#where", sig.Written, names(sig)), out, f.def, false)
	}
	return out
}

// tableIn owes a table's set of its elements (ADR 0170): the logic's, and where a rule's element is none of the logic's, of the table
// the rule makes.
func (e *ev) tableIn(w Val, ty, def, param string) {
	p, args, _ := e.formula(func() Val { return prop{e.inSet(w, ty)} })
	if p == nil {
		t := e.table(w)
		var why string
		if p, args, why = e.formula(func() Val { return prop{e.inSet(t, ty)} }); p == nil {
			e.refuse("%s's %s in %s is not decided: %s", core.ShowName(def), core.ShowName(param), core.ShowSet(ty), why)
		}
	}
	// said by its sentence (ADR 0204): a host's argument by its place, a definition's parameter by its name
	said := fmt.Sprintf("%s's parameter %s is in %s", core.ShowName(def), core.ShowName(param), core.ShowSet(ty))
	if strings.HasPrefix(param, "argument ") {
		said = fmt.Sprintf("%s of %s is in %s", param, core.ShowName(def), core.ShowSet(ty))
	}
	e.requireSaying(p, args, def, e.what(p, args)+" at "+core.ShowName(param), said+", which is not proven here", said+", and is given a value outside it")
}

// before is what a definition is given, as it is before it is run.
func (e *ev) before(f clo, as []Val) []Val {
	if f.def == "" || e.logic != nil || !e.prog.claimsOf(e.p.Sigs[f.def]) {
		return nil
	}
	return e.reads(as)
}

// answers is what a definition gives, in the set its header says.
func (e *ev) answers(f clo, as, before []Val, v Val) Val {
	sig := e.p.Sigs[f.def]
	if f.def != "" && sig != nil && sig.Result == core.UnitType && !e.cur.closed && e.logic == nil {
		e.in(v, core.UnitType, "", "") // 1 = {()}, a claim with no formula: its value's kind
	}
	if f.def == "" || sig == nil || e.cur.closed || e.logic != nil || !e.prog.claimsOf(sig) {
		return v
	}
	if e.prog.claim(f.def) == each && !e.given_ {
		e.owesOwn(f.def, sig, as, before, v)
	} else if t := sig.Stated(); t != nil {
		defer func() {
			if !e.cur.closed {
				e.ofResult(f.def, sig, t, as, before, v, true)
			}
		}()
	}
	if len(sig.Results) > 1 {
		if t, ok := v.(tup); ok && len(t.vs) == len(sig.Results) {
			vs := make([]Val, len(t.vs))
			for i := range vs {
				vs[i] = e.in(t.vs[i], sig.Results[i], "", "")
			}
			return tup{vs}
		}
		return v
	}
	return e.in(v, sig.Result, "", "")
}

// in is v as a value of a set, at def's parameter.
func (e *ev) in(v Val, ty, def, param string) Val {
	// 1 = {()} HOLDS ONE VALUE (ADR 0072, the book's finding 10): a declared `()` claims the value is the empty product, and a
	// body yielding n is refused. The evaluator yielded nothing for a `()` result whatever the body's value, so `fn nothing(n)
	// () { n }` compiled. PlantUnitClaimUnread reads no claim there.
	if ty == core.UnitType && !PlantUnitClaimUnread {
		if t, ok := e.read(v).(tup); !ok || len(t.vs) != 0 {
			e.refuse("%s is %s, but () is required here", e.showVal(v), e.setOfVal(v))
		}
	}
	if def != "" && e.logic == nil {
		if _, raw := e.tg.Prims[emit.RawName(def)]; !raw || e.sortOf(v) != "table" {
			e.fits(v, e.tg.UnfoldType("", ty), core.ShowName(def)+"'s "+core.ShowName(param))
		}
	}
	// A SET'S NAME DENOTES ITS SET (ADR 0073; the book's finding 176): `go.Word` is -2^63..2^63-1, owed at a call as the range
	// written out is. Read as written, its name had no range, and `g(2^63 + n)` at `v ∈ go.Word` owed nothing.
	if u := e.tg.UnfoldType("", ty); u != "" && u != ty && strings.HasPrefix(u, "int") && !PlantSetNameUnfolded {
		ty = u
	}
	switch w := v.(type) {
	case tup:
		// AN OPTION OWES ITS PAYLOAD'S SET UNDER ITS TAG (ADR 0165, 0170, 0204): m ∈ Option(Array(0..9)) at a call is, where m is
		// 'some(t), t ∈ Array(0..9), owed there as any argument's set is; a definition proven at its unknowns assumes it. The
		// evaluator owed nothing past the tag (TestATableOfProductsOwesItsElements). A tag known only at run time is the general
		// variant's set, owed (stepfive §(d)(i)). PlantPayloadUnowed owes nothing again.
		if f, args, ok := core.Applied(ty); ok && f == "option" && len(args) == 1 && len(w.vs) == 2 && def != "" && e.logic == nil && !PlantPayloadUnowed {
			if t, known := intOf(w.vs[0]); known {
				if s, isSome := intOf(e.global("some#tag")); isSome && t.Cmp(s) == 0 {
					pay := e.in(w.vs[1], args[0], def, param)
					if core.ArrayElem(args[0]) != "" && saysOf(args[0]) {
						switch tv := e.read(pay).(type) {
						case tab, rule, graph, seg:
							e.tableIn(tv, args[0], def, param)
						}
					}
					return tup{[]Val{w.vs[0], pay}}
				}
			}
		}
		if cs := core.ProdTypes(ty); len(cs) == len(w.vs) && cs != nil {
			vs := make([]Val, len(cs))
			for i := range cs {
				vs[i] = e.in(w.vs[i], cs[i], def, param)
			}
			return tup{vs}
		}
	case rec:
		if core.IsRecord(ty) {
			if e.logic == nil {
				e.labels(w, ty, "")
			}
			ls, ts := core.RecordFields(ty)
			vs := append([]Val(nil), w.vs...)
			for i, l := range ls {
				for j, n := range w.labels {
					if n == l {
						vs[j] = e.in(vs[j], ts[i], def, param+"."+l)
					}
				}
			}
			return rec{w.labels, vs}
		}
	case dyn:
		e.owesNumbers(v, ty, def, param)
		lo, hi, ok := core.RangeEnds(ty)
		if !ok || lo == nil && hi == nil && ty != core.ZRange || strings.HasPrefix(ty, "cell ") {
			return v
		}
		if e.logic != nil {
			return v
		}
		if def != "" {
			p, args, _ := e.formula(func() Val { return prop{e.inSet(w, ty)} })
			if p != nil {
				said := fmt.Sprintf("%s's parameter %s is in %s", core.ShowName(def), core.ShowName(param), core.ShowSet(ty))
				say, false_ := said+", which is not proven here", said+", and is given a value outside it"
				if def == core.ClaimDef && !PlantClaimSaidAsParameter { // a binding's claim, `d ∈ 0..100 = b - a`: the claim's own sentence
					said = "the claim " + claimName(param) + " ∈ " + core.ShowSet(ty)
					say, false_ = said+" is not proven: "+e.what(p, args)+" does not follow", said+" is false"
				}
				e.requireSaying(p, args, def, e.what(p, args)+" at "+core.ShowName(param), say, false_)
			}
		}
		return e.one(ir.Stmt{Op: ir.OThe, Type: ty, Args: []ir.V{e.atom(w)}})
	case lit, num:
		e.owesNumbers(v, ty, def, param)
		lo, hi, ok := core.RangeEnds(ty)
		n, isInt := intOf(v)
		if ok && isInt && (lo != nil && n.Cmp(lo) < 0 || hi != nil && n.Cmp(hi) > 0) && def != "" {
			if def == core.ClaimDef { // a binding's claim, `k ∈ 0..5 = n`: the claim's own sentence, and the value that breaks it
				e.refuse("the claim %s ∈ %s is false: its value is %s", claimName(param), core.ShowSet(ty), n)
			}
			e.refuse("%s's parameter %s is declared in %s, and a call passes %s", core.ShowName(def), core.ShowName(param), core.ShowSet(ty), n)
		}
	}
	return v
}

// zero is a record set's zero (data.md §4.6).
func (e *ev) zero(ty string) Val {
	ty = e.tg.UnfoldType("", ty)
	if _, r, ok := e.tg.CStruct(ty); ok {
		ty = r
	}
	if core.IsRecord(ty) {
		ls, ts := core.RecordFields(ty)
		vs := make([]Val, len(ts))
		for i, t := range ts {
			was := e.zeroAt
			if was == "" { // said by the record and the component that has none, as the old compiler said it
				e.zeroAt = fmt.Sprintf("zero(%s): its component %s ∈ %s", core.ShowSet(ty), ls[i], core.ShowSet(t))
			}
			vs[i] = e.zero(t)
			e.zeroAt = was
		}
		return rec{ls, vs}
	}
	at := e.zeroAt
	if at == "" {
		at = "zero(" + core.ShowSet(ty) + "): " + core.ShowSet(ty)
	}
	switch {
	case strings.HasPrefix(ty, "int"):
		if lo, hi, ok := core.RangeEnds(ty); ok && (lo != nil && lo.Sign() > 0 || hi != nil && hi.Sign() < 0) {
			e.refuse("%s has no zero (data.md §4.6, X11): 0 is not in %s", at, core.ShowSet(ty))
		}
		return integer(0)
	case strings.HasPrefix(ty, "option"):
		return e.global("none")
	case ty == "ptr":
		return e.prim("llvm.null", nil)
	case ty == "f64" || ty == core.NumType:
		return lit{core.Decimal(core.DecOfFloat64(0))}
	}
	if core.ArrayElem(ty) != "" {
		return graph{}
	}
	e.refuse("%s has no zero (data.md §4.6, X11): only an integer set holding 0, an Option and a record have one", at)
	return nil
}

func names(sig *core.Sig) []string {
	out := make([]string, len(sig.Params))
	for i, p := range sig.Params {
		out[i] = p.Name
	}
	return out
}

// over is a condition over names as a function of them, read once.
func (e *ev) over(key string, t *core.Term, names []string) clo {
	if c, ok := e.conds[key]; ok {
		return c
	}
	bound := map[string]*core.Term{} // `wc.lpszClassName` is a component of wc (ADR 0128 item 3)
	for _, n := range names {
		bound[n] = core.Name(n)
	}
	c := clo{lam: e.rd.exp(core.Fn(names, core.ProjectBound(core.Unspec(t, e.tg.Spec), bound))).(Lam), src: t, ns: names, key: key}
	e.conds[key] = c
	return c
}

// what is a formula as a message has it.
func (e *ev) what(p *ir.Prop, args []ir.V) string {
	return p.Show(func(i int) string { return core.ShowTerm(e.shown(args[i])) })
}

// holds owes or assumes a condition at arguments.
func (e *ev) holds(c clo, as []Val, of string, assumed bool) {
	p, args, why := e.formula(func() Val { return e.apply(clo{lam: c.lam, env: c.env}, as) })
	switch {
	case p == nil && assumed:
		if os.Getenv("ORO_DEF") != "" {
			fmt.Println("DROPPED", of, why)
		}
	case p == nil:
		e.refuse("%s's condition is not decided: %s", core.ShowName(of), why)
	case assumed:
		e.assumeThat(p, args, of)
	default:
		say, false_ := "", ""
		switch k := c.key[strings.LastIndex(c.key, "#")+1:]; {
		case k == "where" && c.src != nil:
			at := core.ShowTerm(e.saidAt(c, as))
			say = fmt.Sprintf("%s requires %s, which does not follow here", core.ShowName(of), at)
			false_ = fmt.Sprintf("%s's `where` is false at a call: %s requires %s, which does not hold", core.ShowName(of), core.ShowName(of), at)
		case k == "ensure" && c.src != nil:
			say = fmt.Sprintf("the body does not establish its `ensure`, %s", core.ShowTerm(c.src))
		case (k == "invariant" || k == "entry") && c.src != nil && !PlantAssertUnwritten:
			// A LOOP'S INVARIANT is owed on entry and by every `again` (Hoare's rule): said by which, and as written
			if k == "entry" { // at the initial values, as the old compiler said it (`1 <= 0 && 0 <= 2 * 0`)
				say = "a loop's invariant does not hold on entry: " + core.ShowTerm(e.saidAt(c, as))
			} else {
				say = "a loop's invariant does not hold at every iteration: it is not kept by every `again`, " + core.ShowTerm(c.src)
			}
			false_ = say
		}
		if p.K == ir.PFalse && strings.HasPrefix(say, "a loop's invariant") {
			e.refuse("%s", say)
		}
		if p.K == ir.PFalse {
			// FALSE AT ITS ARGUMENTS: the condition as written, and what its names are here
			if c.src != nil && !PlantFalseUnsaid {
				var at []string
				for i, n := range c.ns {
					if i < len(as) && core.Occurs(c.src, n) {
						at = append(at, n+" = "+e.showVal(as[i]))
					}
				}
				if strings.HasSuffix(c.key, "#where") {
					e.refuse("%s's `where` is false at a call: %s requires %s, which does not hold, with %s", core.ShowName(of), core.ShowName(of), core.ShowTerm(c.src), strings.Join(at, ", "))
				}
				e.refuse("%s requires %s, which is false here: %s", core.ShowName(of), core.ShowTerm(c.src), strings.Join(at, ", "))
			}
			e.refuse("%s requires what does not hold here", core.ShowName(of))
		}
		e.requireSaying(p, args, of, e.what(p, args), say, false_)
	}
}

// where is a claim the program writes: an assertion, a case's coverage, a loop's invariant.
func (e *ev) where(t Where, en *env) {
	if l, ok := t.Cond.(Lam); ok && (t.Def == core.LoopInvariantDef || t.Def == core.LoopInvariantProven) {
		e.inv = &clo{lam: l, env: en, src: t.Src, key: "#invariant"}
		return
	}
	if e.logic != nil {
		return
	}
	p, args, why := e.formula(func() Val { return e.eval(t.Cond, en) })
	if p == nil {
		e.refuse("%s is not decided: %s", t.Def, why)
	}
	// as the language says each claim a program writes (emit/requires.go): a case's coverage, an assertion
	say := ""
	switch t.Def {
	case core.CaseCoverDef:
		say = "a case is not proven exhaustive: what its other arms leave is not inside its last arm: " +
			core.ShowCaseCover(e.what(p, args)) + " does not follow"
		// FALSE AT ITS VALUE: the arms the value can meet leave it out, `case n % 7` at n = 3 (the old compiler's sentence)
		e.requireSaying(p, args, t.Def, e.what(p, args), say, "a case has no arm for its value: what its other arms leave is not inside its last arm")
		return
	case core.AssertDef:
		// said as written (`2 * 6 == 3 + 10`), where its value folds (`false`); false where its negation follows
		at := e.what(p, args)
		if t.Src != nil && !PlantAssertUnwritten {
			at = core.ShowTerm(t.Src)
		}
		e.requireSaying(p, args, t.Def, e.what(p, args), "an `assert` does not follow at its point: "+at, "an `assert` is false: "+at)
		return
	}
	e.requireSaying(p, args, t.Def, e.what(p, args), say, "")
}

// invariant owes a loop's invariant at a state, or assumes it of the head's.
func (e *ev) invariant(inv *clo, vs []Val, owed, entry bool) {
	if inv == nil || e.cur.closed {
		return
	}
	if len(inv.lam.Params) != len(vs) {
		e.refuse("an invariant of %d variable(s) for a loop of %d", len(inv.lam.Params), len(vs))
	}
	c := *inv
	if entry {
		c.key = "#entry"
	}
	e.holds(c, vs, core.LoopInvariantDef, !owed)
	if !owed {
		for _, c := range conjuncts(inv.lam.Body) {
			e.assumed(clo{lam: Lam{id: inv.lam.id, Params: inv.lam.Params, Body: c}, env: inv.env}, vs)
		}
	}
}

// claimed is a binder's claim whose set is a term, `x ∈ lo..hi = e`.
func (e *ev) claimed(t Claim, en *env) Val {
	v := e.eval(t.X, en)
	if e.logic != nil {
		return v
	}
	p, args, why := e.formula(func() Val { return prop{e.member(v, e.eval(t.Set, en))} })
	if p == nil {
		e.refuse("the claim on %s is not decided: %s", core.ShowName(t.Name), why)
	}
	said := "the claim " + core.ShowName(t.Name) + " ∈ " + e.showSet(t.Src)
	if p.K == ir.PFalse {
		if n, ok := intOf(v); ok { // the value that breaks it
			e.refuse("%s is false: its value is %s", said, n)
		}
		e.refuse("%s is false (ADR 0049)", said)
	}
	e.requireSaying(p, args, core.ClaimDef, e.what(p, args), said+" is not proven", said+" is false")
	// its ends that are constants are the intervals' too
	var s Val
	e.formula(func() Val { s = e.eval(t.Set, en); return prop{ir.True} })
	if r, ok := s.(tup); ok && len(r.vs) == 2 {
		end := func(v Val, inf string) string {
			if n, ok := intOf(v); ok {
				return n.String()
			}
			return inf
		}
		if d, ok := v.(dyn); ok {
			return e.in(d, "int "+end(r.vs[0], "-inf")+" "+end(r.vs[1], "+inf"), "", "")
		}
	}
	return v
}

// within_ owes an index its table's domain.
func (e *ev) within_(t, i Val) {
	switch t.(type) {
	case mapv, mapLit, shifted:
		return
	}
	e.inDomain(t, i, "an index")
}

func (e *ev) inDomain(t, i Val, what string) {
	if e.logic != nil || e.cur.closed {
		return
	}
	if l, ok := i.(lit); ok && l.t.Kind != core.KInt {
		return
	}
	p, args, _ := e.formula(func() Val {
		n := e.length(t)
		return prop{ir.All(
			e.propOf(e.logicPrim("<=", []Val{integer(0), i})),
			e.propOf(e.logicPrim("<", []Val{i, n})))}
	})
	if p == nil {
		e.refuse("%s is not decided", what)
	}
	e.require(p, args, what, e.what(p, args))
}

// owes claims what a primitive's declaration states of its arguments.
func (e *ev) owes(name string, p emit.Prim, as []Val) {
	for i, a := range as {
		ty := ""
		if i < len(p.Bounds) && p.Bounds[i] != "" {
			ty = p.Bounds[i]
		} else if i < len(p.Args) {
			ty = p.Args[i]
		}
		if _, cmp := cmpOf(name); !cmp && name != "+" && name != "-" && name != "*" && name != "=" {
			e.fits(a, ty, fmt.Sprintf("in argument %d of %s", i+1, core.ShowName(name)))
			// A HOST'S STRING IS THE HOST'S (ADR 0030): go.bytestring is entered as a String only by its decode, go.text, so where
			// the language's String is wanted a host's is another set, where it reached the IR's verifier (W5, `strings.Repeat`
			// given to ++). PlantHostStringTaken takes it so again.
			if ty == "string" && !PlantHostStringTaken {
				// String ↪ the host's type by a declared edge, `(implements string go.bytestring)`, and not back: the way back is a decode
				if got, ok := e.hostGiven(e.read(a)); ok && e.tg.Subsumes("string", e.tg.UnfoldType("", got)) && !e.tg.Subsumes(e.tg.UnfoldType("", got), "string") {
					e.refuse("in argument %d of %s: %s is %s, but String is required here", i+1, core.ShowName(name), e.nameOf(a), core.ShowSet(got))
				}
			}
		} else if name == "+" || name == "-" || name == "*" || name == "<" || name == "<=" || name == ">" || name == ">=" {
			// AN OPERAND OF + − · IS A NUMBER, Int or N (numbers.md §1): which of the two is the operation's to read; anything else
			// is refused by its kind, where it reached the IR's verifier (`1 + "x"`). An order's likewise: `a < b < c` compares
			// a truth value with c
			if s := e.sortOf(a); s != "" && s != "int" && s != "num" && e.tagOf(a) == "" && !PlantArithAnyKind {
				e.fits(a, "int", fmt.Sprintf("in argument %d of %s", i+1, core.ShowName(name)))
			}
		}
		if strings.Contains(ty, "|") { // a union of ranges
			f, args, _ := e.formula(func() Val {
				var ps []*ir.Prop
				for _, r := range strings.Split(ty, "|") {
					ps = append(ps, e.inSet(a, r))
				}
				return prop{ir.Any(ps...)}
			})
			if f != nil {
				e.require(f, args, name, e.what(f, args))
			}
			continue
		}
		// A VALUE ENTERS THE EMPTY INTERFACE AS ONE HOST VALUE (ADR 0190 item 4): a table is one where its host type is known, a
		// host's or a table of host values (boxed); a table of integers is not, its host type being the compiler's choice, and
		// enters by the declaration that names it (go.ints). It reached the IR's verifier (W5) at json.Marshal of `array { 97,
		// 98, 99 }` (the evaluator by default). PlantBoxTakesAnyTable lets it through.
		if e.tg.IsEmptyInterface(ty) && !PlantBoxTakesAnyTable {
			switch s := e.sortOf(a); s {
			case "table", "map", "record", "function":
				if !e.boxed(e.read(a), ty) && !e.tg.Subsumes(e.tableType(e.read(a)), ty) {
					e.refuse("argument %d of %s: %s is %s, but %s is required here", i+1, core.ShowName(name), kind(a), map[string]string{"table": "a table", "map": "a map", "record": "a record", "function": "a function"}[s], core.ShowSet(ty))
				}
			}
		}
		if g, ok := a.(graph); ok && core.ArrayElem(ty) != "" && sortIn(core.ArrayElem(ty)) == "" {
			for k, x := range g.vs {
				switch s := e.sortOf(x); s {
				case "table", "map", "record", "function":
					if core.ArrayElem(e.tg.UnfoldType("", core.ArrayElem(ty))) == "" && !e.boxed(x, core.ArrayElem(ty)) {
						e.refuse("in argument %d of %s: in entry %d of a table: %s is a %s, but %s is required here", i+1, core.ShowName(name), k+1, kind(x), s, core.ShowSet(core.ArrayElem(ty)))
					}
				}
			}
		}
		if core.ArrayElem(ty) != "" && saysOf(ty) && !e.hostWide(ty) {
			if e.hostIn(e.read(a), ty) {
				continue
			}
			switch w := e.read(a).(type) {
			case tab, rule, graph, seg:
				e.tableIn(w, ty, name, fmt.Sprintf("argument %d", i+1))
			}
			continue
		}
		lo, hi, ok := core.RangeEnds(ty)
		if !ok || (lo == nil || lo.Cmp(big.NewInt(e.tg.Word.Lo)) <= 0) && (hi == nil || hi.Cmp(big.NewInt(e.tg.Word.Hi)) >= 0) {
			continue // what is in the word is the decision's
		}
		switch a.(type) {
		case dyn, lit, num:
		default:
			continue
		}
		f, args, _ := e.formula(func() Val { return prop{e.inSet(a, ty)} })
		if f != nil {
			e.require(f, args, name, e.what(f, args))
		}
	}
	if p.Where != nil && len(p.Names) >= len(as) {
		as = append([]Val(nil), as...)
		for i, a := range as {
			switch a.(type) {
			case rule, graph, seg: // the host is given the table it makes
				as[i] = e.table(a)
			}
		}
		e.holds(e.over(name+"#where", p.Where, p.Names[:len(as)]), as, name, false)
	}
}

// ensures assumes what a primitive's declaration states of what it answers.
func (e *ev) ensures(name string, p emit.Prim, as []Val, v Val) {
	if p.Ensures == nil || len(p.Names) != len(as) {
		return
	}
	ns := append(append([]string(nil), p.Names...), core.ResultName)
	vs := append(append([]Val(nil), as...), v)
	for i, a := range as { // a cell the call wrote is what it holds now
		d, ok := a.(dyn)
		if !ok || i >= len(p.Args) {
			continue
		}
		el := strings.TrimPrefix(p.Args[i], "cell ")
		if el == p.Args[i] {
			continue
		}
		if _, r, isStruct := e.tg.CStruct(el); isStruct {
			vs[i] = e.readBack(d, r, nil, nil)
		} else {
			vs[i] = e.one(ir.Stmt{Op: ir.OCellGet, Args: []ir.V{e.name(d.v)}})
		}
	}
	if t, ok := v.(tup); ok {
		for j, x := range t.vs {
			ns, vs = append(ns, core.ResultComponent(j)), append(vs, x)
		}
	}
	e.holds(e.over(name+"#ensures", p.Ensures, ns), vs, name, true)
}

// given is an entry point's `where`, which its callers keep (ADR 0028): a fact of the logic, and of the intervals where it is a
// comparison they read.
func (e *ev) given(name string, as []Val) {
	sig := e.p.Sigs[name]
	if sig == nil || sig.Written == nil || len(sig.Params) != len(as) {
		return
	}
	e.holds(e.over(name+"#where", sig.Written, names(sig)), as, name, true)
	for i, c := range whole(sig.Written) {
		if !core.HasFormula(c) {
			e.assumed(e.over(fmt.Sprintf("%s#where%d", name, i), c, names(sig)), as)
		}
	}
}

// whole is a condition's conjuncts, `a && b` being D's (if a b false).
func whole(t *core.Term) []*core.Term {
	if t.Kind == core.KApp && len(t.Kids) == 4 && t.Kids[0].Kind == core.KName && t.Kids[0].Name == "if" && t.Kids[3].Kind == core.KBool && !t.Kids[3].IsTrue() {
		return append(whole(t.Kids[1]), whole(t.Kids[2])...)
	}
	return []*core.Term{t}
}

func conjuncts(t Exp) []Exp {
	if i, ok := t.(If); ok {
		if l, ok := i.B.(Lit); ok && l.T.Kind == core.KBool && !l.T.IsTrue() {
			return append(conjuncts(i.C), conjuncts(i.A)...)
		}
	}
	return []Exp{t}
}

// assumed states a comparison where the program is, as a value the intervals read; what is no comparison is left to the logic.
func (e *ev) assumed(c clo, as []Val) {
	cur, n, st, depth, defs, outer := e.cur, len(e.cur.Stmts), e.store, e.depth, e.defs, len(e.outer)
	defer func() {
		switch x := recover().(type) {
		case nil:
		case refusal, ir.Refused:
			e.cur, e.store, e.depth, e.defs, e.outer = cur, st, depth, defs, e.outer[:outer]
			e.cur.Stmts = e.cur.Stmts[:n]
		default:
			panic(x)
		}
	}()
	v := e.apply(c, as)
	if d, ok := v.(dyn); ok {
		e.emit(ir.Stmt{Op: ir.OAssume, Args: []ir.V{d.v}})
	}
}

// hostWide is a table's set that says nothing a value of the word does not.
func (e *ev) hostWide(ty string) bool {
	lo, hi, ok := core.RangeEnds(core.ArrayElem(ty))
	return ok && (lo == nil || lo.Cmp(big.NewInt(e.tg.Word.Lo)) <= 0) && (hi == nil || hi.Cmp(big.NewInt(e.tg.Word.Hi)) >= 0)
}

// reads_ is arguments as they are before a call, each place by what it holds.
func (e *ev) reads_(as []Val) []Val {
	out := make([]Val, len(as))
	for i, a := range as {
		out[i] = a
		if p, ok := a.(place); ok {
			out[i] = e.read(p)
		}
	}
	return out
}

// ensured assumes what a declaration that writes places states: of its arguments as they were, of what is in what it was lent, x', and
// of its results, the cells made for the call first.
func (e *ev) ensured(f Val, given, as, outs, val []Val) {
	g, ok := f.(glob)
	if !ok || e.cur.closed {
		return
	}
	p := e.tg.Prims[g.name]
	if p.Ensures == nil || len(p.Names) < len(as) {
		return
	}
	// a lent buffer's name is of what the call left in it (ADR 0070), and a struct's (ADR 0168); a cell's of what it held
	in := map[int]int{}
	for _, ip := range p.InPlace {
		in[ip.Result] = ip.Arg
	}
	// A STATEMENT'S RESULT IS THE BUFFER IT WRITES WHERE IT IS (emit's lentInPlace): a host statement lent a buffer hands it
	// back, its result that buffer's next version, so `result` in its ensure is what the call left there. A segment's
	// variant states its claim so (Move#seg0-1's d'[i] == s[i] over b[4:7] is result(4 + i)), and with no result bound the
	// claim was dropped: an assertion of b[4] after it did not follow (TestTwoSegmentsOfOneBuffer). PlantStmtResultUnbound.
	if p.Kind == "stmt" && core.IsBuffer(p.Result) && p.Value < len(p.Args) && core.IsBuffer(p.Args[p.Value]) && !PlantStmtResultUnbound {
		if _, ok := in[0]; !ok {
			in[0] = p.Value
		}
	}
	lent := map[int]bool{}
	for _, a := range in {
		lent[a] = true
	}
	ns, vs := []string(nil), []Val(nil)
	for i := range as {
		x := given[i]
		if pl, ok := as[i].(place); ok {
			if _, isRec := given[i].(rec); lent[i] || isRec {
				x = e.read(pl)
			}
			ns, vs = append(ns, p.Names[i]+"'"), append(vs, e.read(pl))
		}
		ns, vs = append(ns, p.Names[i]), append(vs, x)
	}
	for k, n := range p.Names[len(as):] { // a C function's out-results, by name
		if k < len(outs) {
			ns, vs = append(ns, n), append(vs, outs[k])
		}
	}
	all := val
	if n := len(p.Results); n > 0 || len(in) > 0 {
		all = nil
		if n == 0 {
			n = 1
		}
		k := 0
		for j := 0; j < n; j++ {
			if i, ok := in[j]; ok && i < len(as) {
				a := as[i]
				if pl, isPlace := a.(place); isPlace && pl.of != nil { // the whole buffer's version, which the claim indexes
					pl.of = nil
					a = pl
				}
				all = append(all, e.read(a))
			} else if k < len(val) {
				all = append(all, val[k])
				k++
			}
		}
	} else if len(outs) > 0 {
		all = append(append([]Val(nil), outs...), val...)
	}
	for j, x := range all {
		ns, vs = append(ns, core.ResultComponent(j)), append(vs, x)
	}
	if len(all) == 1 {
		ns, vs = append(ns, core.ResultName), append(vs, all[0])
	} else if len(all) > 1 {
		ns, vs = append(ns, core.ResultName), append(vs, Val(tup{all}))
	}
	for i, c := range whole(p.Ensures) {
		e.holds(e.over(fmt.Sprintf("%s#ensured%d", g.name, i), c, ns), vs, g.name, true)
	}
}

// boxed says a table the host gave enters the set el as one host value: el the host's empty interface, Σ_T T (ADR 0045, 0190), and
// the table's own host type below it (Subsumes: a frozen table of strings by construction, one of integers by a declared host type,
// item 4). A table the program made has no host type yet, and stays refused.
func (e *ev) boxed(x Val, el string) bool {
	if PlantNoHostTableBoxed {
		return false
	}
	ty, ok := e.hostGiven(x)
	if !ok && !PlantProgramTableUnboxed {
		if t, isTab := x.(tab); isTab && !t.live && len(t.cols) == 1 {
			if d, isDyn := t.cols[0].(dyn); isDyn && e.elemOf[d.v] != "" {
				ty, ok = "array "+e.elemOf[d.v], true
			}
		}
	}
	return ok && e.tg.Subsumes(ty, el)
}

// tableType is a table's set by its elements' sort, `array int` or `array string`, where they have one: what oneHostValue reads.
func (e *ev) tableType(x Val) string {
	var el Val
	switch t := x.(type) {
	case graph:
		if len(t.vs) == 0 {
			return ""
		}
		el = t.vs[0]
	case tab:
		el = t.shape
		if d, ok := t.shape.(dyn); ok && d.v < 0 {
			return ""
		}
	default:
		return ""
	}
	switch s := e.sortOf(el); s {
	case "int", "string", "bool":
		return "array " + s
	}
	return ""
}

// showSet is a claim's set as written, each name of a constant of the program by its value (`0..cap` is `0..100`).
func (e *ev) showSet(t *core.Term) string {
	if t == nil {
		return "its set"
	}
	// a range as J writes it, lo..hi, an omitted end omitted
	if t.Kind == core.KApp && len(t.Kids) == 3 && t.Kids[0].Kind == core.KName && t.Kids[0].Name == "int" {
		end := func(x *core.Term) string {
			if x.Kind == core.KName && (x.Name == "inf" || x.Name == "sup") {
				return ""
			}
			return e.showSet(x)
		}
		return end(t.Kids[1]) + ".." + end(t.Kids[2])
	}
	var sub func(t *core.Term) *core.Term
	sub = func(t *core.Term) *core.Term {
		switch t.Kind {
		case core.KName:
			if d := e.p.Defs[t.Name]; d != nil && d.Kind == core.KInt {
				return d
			}
			return t
		case core.KApp:
			kids := make([]*core.Term, len(t.Kids))
			for i, k := range t.Kids {
				kids[i] = sub(k)
			}
			return core.App(kids[0], kids[1:]...)
		}
		return t
	}
	return core.ShowTerm(sub(t))
}

// showVal is a value as a message shows it.
func (e *ev) showVal(v Val) string {
	switch w := e.read(v).(type) {
	case lit:
		return core.ShowTerm(w.t)
	case num:
		return w.n.String()
	case dyn:
		return core.ShowTerm(e.shown(w.v))
	}
	return kind(v)
}

// setOfVal is the set a message gives a value, by its kind.
func (e *ev) setOfVal(v Val) string {
	return map[string]string{"int": "Int", "string": "String", "bool": "Bool", "num": "N", "table": "a table", "map": "a map",
		"record": "a record", "tuple": "a tuple", "function": "a function"}[e.sortOf(v)]
}

// hostSetOfVal is the set a message gives a value, its host's declared set where it is a host's answer.
func (e *ev) hostSetOfVal(v Val) string {
	if s := e.setOfVal(v); s != "" {
		return s
	}
	if ty, ok := e.hostGiven(e.read(v)); ok {
		return core.ShowSet(ty)
	}
	return kind(v)
}

// PlantUnitClaimUnread reads no claim at a declared `()` (TestAUnitResultIsAClaim).
var PlantUnitClaimUnread bool

// PlantPayloadUnowed owes nothing of an option's payload at a call (TestAnOptionOwesItsPayloadsSet).
var PlantPayloadUnowed bool

// PlantFalseUnsaid says only that a condition does not hold, as before (TestAFalseConditionIsSaid).
var PlantFalseUnsaid bool

// PlantArithAnyKind lets a value of any kind be an operand of + − ·, as before (TestAnArgumentsErrorIsItsCalls).
var PlantArithAnyKind bool

// PlantBoxTakesAnyTable lets any table into the host's empty interface, as before (TestATableOfIntegersIsNoBox).
var PlantBoxTakesAnyTable bool

// PlantProgramTableUnboxed refuses a program's table of host values at the host's empty interface (TestATableOfHostValuesIsBoxed).
var PlantProgramTableUnboxed bool

// hostGiven is the set a host's declaration gives a value it answered, a value of a host type (go.ints's Ints) or a frozen table
// whose one column the host gave.
func (e *ev) hostGiven(x Val) (string, bool) {
	var d dyn
	switch t := x.(type) {
	case dyn:
		d = t
	case tab:
		c, ok := t.cols[0].(dyn)
		if len(t.cols) != 1 || t.live || !ok {
			return "", false
		}
		d = c
	default:
		return "", false
	}
	ty, ok := e.hostTy[d.v]
	return ty, ok
}

// A HOST'S ANSWER IS IN ITS DECLARED SET (ADR 0123: a host result's set is a refinement fact), so a claim on it is the inclusion
// of that set in the claimed one: T ⊆ S, decided on the sets' construction, Array(A) ⊆ Array(B) iff A ⊆ B and lo..hi ⊆ lo'..hi'
// iff lo' ≤ lo and hi ≤ hi'. bytes.Join of bytes.Split's parts owed ∀ i, j : parts[i][j] ∈ 0..255, which the decision's element
// intervals do not reach below one table. PlantHostSetUnread owes it of the formula instead.
func (e *ev) hostIn(x Val, ty string) bool {
	got, ok := e.hostGiven(x)
	return ok && !PlantHostSetUnread && within(e.tg.UnfoldType("", got), e.tg.UnfoldType("", ty))
}

// within says the set a is included in b, by their construction.
func within(a, b string) bool {
	if a == b {
		return true
	}
	if ea, eb := core.ArrayElem(a), core.ArrayElem(b); ea != "" && eb != "" {
		return within(ea, eb)
	}
	la, ha, oka := core.RangeEnds(a)
	lb, hb, okb := core.RangeEnds(b)
	if !oka || !okb {
		return false
	}
	return (lb == nil || la != nil && lb.Cmp(la) <= 0) && (hb == nil || ha != nil && ha.Cmp(hb) <= 0)
}

// PlantHostSetUnread owes a claim on a host's answer of its formula, its declared set unread (TestAHostsAnswerIsInItsSet).
var PlantHostSetUnread bool

// PlantNoHostTableBoxed refuses every table at the host's empty interface, as before (TestAHostTableEntersTheEmptyInterface).
var PlantNoHostTableBoxed bool

// nameOf is a value as a message names it: a literal by its kind, as the checker names one; another by what the program wrote
// where it is known, `n` or `a < b`, and by its kind where not.
func (e *ev) nameOf(v Val) string {
	if d, ok := e.read(v).(dyn); ok {
		if s := core.ShowTerm(e.shown(d.v)); s != "" && s != "…" && s != "`…`" {
			return s
		}
	}
	return kind(v)
}

// setShownOf is the set a message gives a value: a parameter's declared range where it has one, its kind's set otherwise.
func (e *ev) setShownOf(v Val) string {
	if d, ok := e.read(v).(dyn); ok {
		if f := strings.Fields(e.b.Declared(d.v)); len(f) == 3 && f[0] == "int" {
			return f[1] + ".." + f[2]
		}
	}
	return e.hostSetOfVal(v)
}

// saidAt is a condition as written, each parameter's name replaced by its argument as the program wrote it, where that is known:
// `/` requires people != 0, where it said b != 0, the primitive's own parameter (the old compiler's words). A name the argument
// has none for stays the parameter's. PlantWhereByParameters keeps every name the parameter's.
func (e *ev) saidAt(c clo, as []Val) *core.Term {
	m := map[string]*core.Term{}
	ns := c.ns
	if len(ns) == 0 { // a loop's invariant: a λ of the loop's variables
		ns = c.lam.Params
	}
	for i, n := range ns {
		if i >= len(as) || PlantWhereByParameters {
			continue
		}
		switch a := e.read(as[i]).(type) {
		case lit:
			m[n] = a.t
		case dyn:
			if t := e.shown(a.v); t != nil && core.ShowTerm(t) != "…" {
				m[n] = t
			}
		}
	}
	var sub func(t *core.Term) *core.Term
	sub = func(t *core.Term) *core.Term {
		switch t.Kind {
		case core.KName:
			if r, ok := m[t.Name]; ok {
				return r
			}
		case core.KApp:
			kids := make([]*core.Term, len(t.Kids))
			for i, k := range t.Kids {
				kids[i] = sub(k)
			}
			return core.App(kids[0], kids[1:]...)
		}
		return t
	}
	return sub(c.src)
}

// PlantWhereByParameters says a `where` by its parameters' names at a call (TestAWhereIsSaidByItsArguments).
var PlantWhereByParameters bool

// claimName is what a binding's claim is said of: its name, or a record's field by its label alone where the binding's name is
// not known (`the value`.lat was said).
func claimName(param string) string {
	if l, ok := strings.CutPrefix(param, "the value."); ok {
		return l
	}
	return core.ShowName(param)
}

// PlantClaimSaidAsParameter says a binding's claim as a parameter's, `#claim's parameter d` (TestAClaimSaysItsKind).
var PlantClaimSaidAsParameter bool

// PlantAssertUnwritten says an assertion and a loop's invariant by their values, not as written (TestAClaimSaysItsKind).
var PlantAssertUnwritten bool

// PlantHostStringTaken takes a host's string where the language's is wanted, as before (TestAHostsStringIsTheHosts).
var PlantHostStringTaken bool

// PlantStmtResultUnbound binds no result of a host statement's that writes a buffer where it is (TestTwoSegmentsOfOneBuffer).
var PlantStmtResultUnbound bool

// PlantSetNameUnfolded reads a parameter's set by its name, as written, where its range is owed (TestAWholeWordIsAClaimAtTheCall).
var PlantSetNameUnfolded bool
