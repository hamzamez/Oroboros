package eval

import (
	"fmt"
	"math/big"
	"os"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
)

// PlantClaimsTableRun gives a body the table its claims made of a rule (TestAClaimsTableIsNotTheProgramsOwn).
var PlantClaimsTableRun bool

// ownRules are the arguments of a body that is proven already: a rule or a literal given is its own, for the body has no claim left to read the table that was made of it, which
// is the claims' at the call alone and is erased with them. Given the table instead, freq made one of `array { k : k ∈ 0..n-1 }` and copied it, for a claim (ADR 0049: the logic
// never prints; permutation-2026-12-13).
func (e *ev) ownRules(given, as []Val) []Val {
	out := append([]Val(nil), as...)
	for i, a := range given {
		switch e.read(a).(type) {
		case rule, graph, seg:
			if i < len(out) {
				out[i] = a
			}
		}
	}
	return out
}

// header is a definition's arguments as its header says they are: each in its parameter's set (spec/eval.md §5).
func (e *ev) header(f clo, as []Val) []Val {
	sig := e.p.Sigs[f.def]
	e.enters(f)
	if f.def == "" || sig == nil || len(sig.Params) != len(as) {
		return e.hostsOptions(f.def, as)
	}
	out := append([]Val(nil), as...)
	if e.logic == nil && !e.cur.closed && e.prog.speaksOfSpec(f.def) {
		// A SPEC IS OF A TABLE, and what staging knows as a literal or a rule is one once it is made: the definition's claims then read the one
		// the program does (ADR 0230)
		for i, a := range out {
			switch e.read(a).(type) {
			case rule, graph, seg:
				out[i] = e.table(e.read(a))
			}
		}
		as = out
	} else if e.byCode != nil && e.logic == nil && !e.cur.closed && sig.Stated() != nil {
		out = e.asTables(out)
		as = out
	}
	for i, p := range sig.Params {
		held := false // a cell whose kind is asked here, of what it holds
		if pl, ok := as[i].(place); ok {
			e.lentAt(pl, p.Type)
			if el := core.CellElem(p.Type); el != "" {
				was := e.asks(p.No, p.Name)
				if ty := e.prog.denotes(el); e.keptIn(pl, ty) {
					e.ended(kinds_)
					e.ended(whole_)
				} else {
					e.lentIn(e.peek(pl), ty, f.def, p.Name)
				}
				held = true
				e.on = was
			}
		} else if e.logic == nil && !PlantModeTakesValue {
			// A MODE IS A PLACE (spec/local.md §5): `x ∈ T inout` takes a cell in scope and `b ∈ Array(V) linear` a buffer, so a
			// definition with a mode is called by its name, with a `var`. Given a value (bound to a name, handed on, a λ's
			// parameter), it wrote to a copy, and was refused at the write as a literal that is no place (TestAModeIsKept).
			if t := strings.TrimPrefix(p.Type, "cell "); t != p.Type {
				e.refuse("%s's parameter %s takes a cell in scope, and is given %s: a definition with a mode is called by its name, with a `var` (spec/local.md §5)",
					core.ShowName(f.def), core.ShowName(p.Name), kind(as[i]))
			}
			if strings.HasPrefix(p.Type, "buffer ") {
				e.refuse("%s's parameter %s takes a buffer in scope, and is given %s: a definition with a mode is called by its name, with a `var` (spec/local.md §5)",
					core.ShowName(f.def), core.ShowName(p.Name), kind(as[i]))
			}
		}
		e.owesPurity(f.def, i, p, as[i])
		given := e.embedded(as[i], e.prog.denotes(p.Type))
		was := e.asks(p.No, p.Name)
		e.on.kind = held
		out[i] = e.intoSet(given, p.Type, f.def, p.Name)
		if p.Arrow != nil { // a function, whose sets are owed where it is applied and in the `where`
			if s := e.sortOf(given); s == "function" || s == "" {
				e.ended(kind_)
			}
		}
		e.on = was
		// AN ARROW'S DOMAIN IS OWED WHERE IT IS APPLIED (id_T ∘ f ∘ id_S): a λ given at `g ∈ fn(x ∈ 0..9) (Int)` carries the
		// domain, and `g(500)` in the body owes 500 ∈ 0..9. Applied bare, the λ took 500 (TestAnArrowsDomainIsOwedWhereItIsApplied).
		// PlantArrowDomainUnread.
		if c, ok := out[i].(clo); ok && p.Arrow != nil && !e.believed { // within a body proven whole it is its caller's still
			c.given = true
			c.domT = elemsDomain(sig, i, out)
			if c.domOf == "" {
				c.domOf, c.domParam = f.def, p.Name
			}
			out[i] = c
		}
		if c, ok := out[i].(clo); ok && p.Arrow != nil && core.IsArrowSet(p.Arrow) && !PlantArrowDomainUnread {
			doms, cod, _ := core.ArrowParts(p.Arrow)
			if ty := core.TypeTerm(cod); !PlantArrowSetsOfRangesAlone && !isRange(ty) && arrowSays(cod, ty) {
				c.cod, c.domOf, c.domParam = ty, f.def, p.Name
				out[i] = c
			}
			if all := e.saidApplied(f.def, sig, i, out); len(all) > 0 && e.logic == nil {
				c.says, c.domOf, c.domParam = all, f.def, p.Name
				out[i] = c
			}
			if len(doms) == len(c.lam.Params) {
				var ds []string
				any := false
				for _, d := range doms {
					ty := core.TypeTerm(d)
					if _, _, ok := core.IntRangeBig(ty); !ok && (PlantArrowSetsOfRangesAlone || !arrowSays(d, ty)) {
						ty = ""
					}
					any = any || ty != ""
					ds = append(ds, ty)
				}
				if any {
					c.dom, c.domOf, c.domParam = ds, f.def, p.Name
					out[i] = c
				}
			}
		}
	}
	if sig.Written != nil && e.logic == nil {
		was := e.asks(sig.WhereNo, "")
		e.holds(e.over(f.def+"#where", sig.Written, names(sig)), out, f.def, false)
		e.on = was
	}
	return out
}

// intoSet is v as a value of a set at def's parameter, a table's set of its elements owed with it. IT IS THE SAME AT EVERY PART: v ∈ S₁ × S₂ is each part
// in its own, a record's and a pair's as a tag's. A table was asked where it was the parameter itself, and a record's part ∈ Array(0..255) given 305 was
// not, so a definition answering 0..255 answered 305 (recordpart-2026-12-23). PlantPartUnowed.
func (e *ev) intoSet(v Val, ty, def, param string) Val {
	out := e.in(v, ty, def, param)
	if def == "" || e.logic != nil || e.cur.closed || !e.prog.saysOf(ty) {
		return out
	}
	switch w := e.read(v).(type) {
	case tab, rule, graph, seg, mapv, mapLit:
		e.tableIn(w, ty, def, param)
	case dyn: // a row, read out of a table of tables: a table all the same, whose elements are owed as any's
		if core.ArrayElem(e.prog.denotes(ty)) != "" && !PlantRowUnasked {
			e.tableIn(e.tableLike(w), ty, def, param)
		}
	}
	return out
}

// PlantRowUnasked asks nothing of a row read out of a table of tables, as before (TestARowIsInItsSet).
var PlantRowUnasked bool

// lentIn owes what a cell holds when it is lent to a parameter of set ty, `x ∈ S inout`: the parameter is the caller's place, whose every value is in S, the first with those the body
// leaves (owesOwn). Nothing had asked it of the first: `fn bump(x ∈ 0..5 inout) (0..5) { x }` given a cell of 500 answered 500 (claimends-2026-12-25). PlantCellLentUnclaimed.
func (e *ev) lentIn(x Val, ty, def, param string) {
	if e.logic != nil || e.cur.closed || PlantCellLentUnclaimed {
		return
	}
	e.partAt(param)
	e.ofKind(x, ty, core.ShowPart(def, param))
	if !e.prog.saysOf(ty) {
		return
	}
	p, args, why := e.formula(func() Val { return prop{e.inSet(x, ty)} })
	if p == nil {
		e.refuse("%s's %s in %s is not decided: %s", core.ShowName(def), core.ShowName(param), core.ShowSet(ty), why)
	}
	defer func(was bool) { e.deep = was }(e.deep)
	e.deep = true
	said := fmt.Sprintf("%s is in %s", core.ShowParam(def, param), core.ShowSet(ty))
	e.requireSaying(p, args, def, e.what(p, args)+" at "+core.ShowName(param), said+", which is not proven here", said+", and is given a value outside it")
}

// keptIn is whether a place is a slot of set ty: what a function the host keeps leaves there is owed the set at every write, leaf by leaf (save), so whatever is read of it is in it.
func (e *ev) keptIn(p place, ty string) bool {
	s, ok := e.store[p.l].(slot)
	if _, plain := e.prog.plainSlots[s.name]; !ok || plain || p.of != nil {
		return false
	}
	for _, l := range p.path {
		s = s.in(l)
	}
	return s.sub() != "" && e.prog.denotes(s.sub()) == ty
}

// PlantCellLentUnclaimed asks nothing of what a cell holds when it is lent, as before (TestACellLentIsInItsSet).
var PlantCellLentUnclaimed bool

// partInto is intoSet at a part of a value.
func (e *ev) partInto(v Val, ty, def, param string) Val {
	if PlantPartUnowed {
		return e.in(v, ty, def, param)
	}
	return e.intoSet(v, ty, def, param)
}

// PlantPartUnowed asks nothing of a table that is a part of a record or a pair, as before (TestARecordsTableIsInItsSet).
var PlantPartUnowed bool

// tableIn owes a table's set of its elements (ADR 0170): the logic's, and where a rule's element is none of the logic's, of the table
// the rule makes.
func (e *ev) tableIn(w Val, ty, def, param string) {
	if PlantElementClaimUnowed {
		return
	}
	e.partAt(param)
	if g, ok := w.(graph); ok && ofNumbers(e.prog.denotes(core.ArrayElem(e.prog.denotes(ty)))) && !PlantNumbersSayNothing { // numbers written out, each by itself: that is what the numbers' own passes answer
		defer func(was asked) { e.on = was }(e.into("[]"))
		for i, x := range g.vs {
			e.owesNumbers(x, e.prog.denotes(core.ArrayElem(e.prog.denotes(ty))), def, fmt.Sprintf("%s[%d]", param, i))
		}
		return
	}
	defer func(was bool) { e.deep = was }(e.deep)
	e.deep = true
	p, args, _ := e.formula(func() Val { return prop{e.inSet(w, ty)} })
	if p == nil {
		t := e.table(w)
		var why string
		if p, args, why = e.formula(func() Val { return prop{e.inSet(t, ty)} }); p == nil {
			e.refuse("%s's %s in %s is not decided: %s", core.ShowName(def), core.ShowName(param), core.ShowSet(ty), why)
		}
	}
	// said by its sentence (ADR 0204): a host's argument by its place, a definition's parameter by its name
	said := fmt.Sprintf("%s is in %s", core.ShowParam(def, param), core.ShowSet(ty))
	if strings.HasPrefix(param, "the function's answer") {
		said = fmt.Sprintf("the function given to %s answers in %s", core.ShowName(def), core.ShowSet(ty))
	}
	if strings.HasPrefix(param, "argument ") {
		said = fmt.Sprintf("%s of %s is in %s", param, core.ShowName(def), core.ShowSet(ty))
	}
	say, false_ := said+", which is not proven here", said+", and is given a value outside it"
	if def == core.ClaimDef {
		said = "the claim " + claimName(param) + " ∈ " + core.ShowSet(ty)
		say, false_ = said+" is not proven: "+e.what(p, args)+" does not follow", said+" is false"
	}
	if at := e.entryOutside(w, ty); at != "" { // which one, where it is written (the book's finding 353)
		say, false_ = say+": "+at, false_+": "+at
	}
	e.requireSaying(p, args, def, e.what(p, args)+" at "+core.ShowName(param), say, false_)
}

// entryOutside names the first entry of a written table that is a number outside its set, "" where none is seen to be.
func (e *ev) entryOutside(w Val, ty string) string {
	g, ok := w.(graph)
	el := core.ArrayElem(ty)
	if !ok || el == "" {
		return ""
	}
	lo, hi, isRange := core.RangeEnds(e.prog.denotes(el))
	for i, y := range g.vs {
		if t, ok := e.read(y).(tup); ok { // a variant's: which constructor's payload it is (the book's finding 368)
			if at := e.payloadOutside(t, el); at != "" {
				return fmt.Sprintf("in the entry at index %d, %s", i, at)
			}
			continue
		}
		if n, isInt := intOf(e.read(y)); isRange && isInt && (lo != nil && n.Cmp(lo) < 0 || hi != nil && n.Cmp(hi) > 0) {
			return fmt.Sprintf("the entry at index %d is %s", i, n)
		}
		if at := e.entryOutside(e.read(y), el); at != "" {
			return fmt.Sprintf("in the entry at index %d, %s", i, at)
		}
	}
	return ""
}

// payloadOutside names the constructor of a variant's value whose payload is a number outside its set, "" where none is seen to be.
func (e *ev) payloadOutside(t tup, ty string) string {
	vr, ok := e.prog.variant(ty)
	if !ok || len(t.vs) == 0 {
		return ""
	}
	tag, known := intOf(t.vs[0])
	for j, s := range vr.slots {
		for _, c := range vr.of[j] {
			if !known || !tag.IsInt64() || tag.Int64() != c.tag || j+1 >= len(t.vs) {
				continue
			}
			lo, hi, isRange := core.RangeEnds(e.prog.denotes(s))
			if n, isInt := intOf(e.read(t.vs[j+1])); isRange && isInt && (lo != nil && n.Cmp(lo) < 0 || hi != nil && n.Cmp(hi) > 0) {
				return fmt.Sprintf("`'%s` carries %s, outside %s", c.name, n, core.ShowSet(s))
			}
			if at := e.entryOutside(e.read(t.vs[j+1]), s); at != "" {
				return fmt.Sprintf("in what `'%s` carries, %s", c.name, at)
			}
		}
	}
	return ""
}

// PlantElementClaimUnowed owes nothing of a table's elements at a call, as the old compiler had it before the book's finding 135
// (emit's TestATablesSetIsOwedAtACall).
var PlantElementClaimUnowed bool

// before is what a definition is given, as it is before it is run: read only where its header states an `ensure`, the one claim
// that names a place's value before the call beside the one after (x and x'); read for a set alone, a callback's slot was loaded
// and the load left unread (`up(n ∈ 0..1000 inout)` in the browser's counter once its cell's set was a claim). PlantBeforeAlways.
func (e *ev) before(f clo, as []Val) []Val {
	if f.def == "" || e.logic != nil || !e.prog.claimsOf(e.p.Sigs[f.def]) {
		return nil
	}
	if e.p.Sigs[f.def].Stated() == nil && !PlantBeforeAlways {
		return nil
	}
	return e.reads(as)
}

// PlantBeforeAlways reads what a claimed definition is lent before its call whether an `ensure` names it or not
// (TestAClaimedCallReadsOnlyWhatItsEnsureNames).
var PlantBeforeAlways bool

// made is what a definition answers, the tables it says are new made where it ends: `ensure r ↦ _` is of memory, and a table by a rule has none yet. Left a rule, `array { w[k] : … }` of a window w was read where its caller read it, past the window's end, and the caller refused.
func (e *ev) made(sig *core.Sig, v Val) Val {
	t := sig.Stated()
	if t == nil || PlantRuleSaidNew {
		return v
	}
	for _, c := range whole(t) {
		if _, _, ok := core.Given(c); !ok {
			continue
		}
		table := func(x Val) Val {
			switch x.(type) {
			case rule, graph, seg:
				// THE POOL OF CONSTANTS (ADR 0209) IS A CHOICE OF REPRESENTATION, of one object for every call, and no table that is new
				defer func(was bool) { e.anew = was }(e.anew)
				e.anew = !PlantNewTablePooled
				return e.table(x)
			}
			return x
		}
		if c.Kids[1].Name == core.ResultName {
			v = table(v)
		}
		if u, ok := v.(tup); ok {
			vs := slices.Clone(u.vs)
			for j := range vs {
				if c.Kids[1].Name == core.ResultComponent(j) {
					vs[j] = table(vs[j])
				}
			}
			v = u.with(vs)
		}
	}
	return v
}

// PlantNewTablePooled answers a table of constants a header says is new from the pool (TestAFunctionSaysWhatItGives).
var PlantNewTablePooled bool

// PlantRuleSaidNew leaves a table by a rule that a function says is new to be computed where it is read (TestAFunctionSaysWhatItGives).
var PlantRuleSaidNew bool

// PlantAnswersKindUnasked asks a result's kind only where something reads it (TestAValueOfTheWrongSetIsRefused).
var PlantAnswersKindUnasked bool

// PlantOneForSeveral says nothing of a body that answers one value where its header says several (TestAnObjectOwesItsHeaders).
var PlantOneForSeveral bool

// answersKind asks that what a definition gives is of the kind its header says, a definition's at each call and an entry point's of its body.
func (e *ev) answersKind(def string, sig *core.Sig, as []Val, v Val) {
	if sig == nil || sig.Unstated || e.prog.normal || PlantAnswersKindUnasked || e.cur.closed || PlantHandedNotGiven {
		return
	}
	on := e.on
	defer func() { e.on = on }()
	e.on = asked{}
	v = e.withLent(def, sig, as, v)
	no, _ := e.nosOf(def, sig)
	e.asks(no, "")
	its := core.ShowName(def) + "'s"
	if who, m, ok := emit.GivenAs(def); ok {
		its = who + ": " + m + "'s"
	}
	if def == e.entryOf { // the message opens with its name
		its = "its"
	}
	said := sig.Results
	if len(sig.Whole) > 0 { // a variant's results are its tag and its slots, and what it is said to be is here
		said = sig.Whole
	}
	if t, ok := e.read(v).(tup); ok && len(t.vs) == 0 && sig.Result != core.UnitType && (len(said) == 0 && sig.Result != "" || len(said) > 0 && said[0] != core.UnitType) {
		sets := append([]string(nil), said...)
		if len(sets) == 0 {
			sets = []string{sig.Result}
		}
		for i, s := range sets {
			sets[i] = core.ShowSet(s)
		}
		e.refuse("%s header says it answers %s, and its body answers nothing, ()", its, strings.Join(sets, " × "))
	}
	if len(said) == 1 {
		e.saysWhich(v, said[0], its)
		e.ofKind(v, said[0], its+" answer")
	} else if vs, ok := e.read(v).(tup); ok && len(said) > 1 && len(vs.vs) == len(said) {
		for i, x := range vs.vs {
			was := e.into(fmt.Sprintf("#%d", i+1))
			e.ofKind(x, said[i], fmt.Sprintf("%s answer %d", its, i+1))
			e.on = was
		}
	} else if ty := e.setOfVal(v); len(said) > 1 && ty != "" && !PlantOneForSeveral { // `(0..9, 0..9) { k }`, said where it is taken apart, of a table
		sets := make([]string, len(said))
		for i, s := range said {
			sets[i] = core.ShowSet(s)
		}
		e.refuse("%s header says it answers %s, and its body answers %s", its, strings.Join(sets, " × "), ty)
	} else if len(sig.Results) <= 1 && sig.Result != core.UnitType {
		e.saysWhich(v, sig.Result, its)
		e.ofKind(v, sig.Result, its+" answer")
	}
}

// saysWhich refuses a plain value answered where the header says an Option: an argument's 'some may be left out, an answer's may not (ADR 0282), and it is said
// of the answer, of the set its value is of, where the caller's kind check named the value a call had made of it (the book's finding 366).
func (e *ev) saysWhich(v Val, ty, its string) {
	if core.OptionElem(ty) == "" || e.logic != nil {
		return
	}
	switch e.read(v).(type) {
	case absent, tup:
		return
	}
	if e.sortOf(v) != "" && e.setOfVal(v) != "" {
		e.refuse("%s header says it answers %s, and its body answers %s: an answer says which it is, `'some(…)` or `'none`", its, core.ShowSet(ty), e.setOfVal(v))
	}
}

// answers is what a definition gives, in the set its header says: owed here where the definition does not stand alone, but where its body is closed, which owes it itself.
func (e *ev) answers(f clo, as, before []Val, v Val, closed, loose bool) Val {
	sig := e.p.Sigs[f.def]
	if f.def != "" && sig != nil && sig.Result == core.UnitType && !e.cur.closed && e.logic == nil {
		no, _ := e.nosOf(f.def, sig)
		was := e.asks(no, "")
		e.in(v, core.UnitType, "", "") // 1 = {()}, a claim with no formula: its value's kind
		e.on = was
	}
	if sig != nil { // of what never answers, nothing is said
		e.notReached(sig.ResultNo)
		e.notReached(sig.EnsureNo)
	}
	if f.def == "" || sig == nil || e.cur.closed || e.logic != nil {
		return v
	}
	// WHAT IT GIVES IS OF ITS HEADER'S KIND, read or not: `fn h(n) (Int) { "a" }` compiled where nothing read h(n), and `len(h(n))` answered for a table of
	// texts said to be of integers (payloadparts-2026-12-23). A header that says no set says nothing. PlantAnswersKindUnasked.
	e.answersKind(f.def, sig, as, v)
	if !e.prog.claimsOf(sig) {
		return v
	}
	if e.prog.normal { // a normal form decides no claim (ADR 0212): the value is what the call gives
		return v
	}
	v = e.made(sig, v)
	if (e.prog.claim(f.def) == each || loose) && (!e.given_ || e.owesBody) && !e.believed && !closed {
		e.owesResult(f.lam.Body, func() { e.leavingAt(f.def, func() { e.owesOwn(f.def, sig, as, before, v) }) })
	} else if t := sig.Stated(); t != nil {
		defer func() {
			if !e.cur.closed {
				defer func(was bool) { e.unpaid = was }(e.unpaid)
				e.unpaid = e.prog.claim(f.def) == each && !closed
				e.ofResult(f.def, sig, t, as, before, v, true)
			}
		}()
	}
	if len(sig.Results) > 1 {
		if t, ok := v.(tup); ok && (len(t.vs) == len(sig.Results) || !PlantResultBesideVariant && slotsIn(t) == len(sig.Results)) {
			// a variant is its tag and its payloads in the header and one part of the value: its payloads' sets hold under its tag alone, and are not claimed here
			vs, k := make([]Val, len(t.vs)), 0
			for i, x := range t.vs {
				if n := slotsIn(x); n != 1 && len(t.vs) != len(sig.Results) {
					vs[i], k = x, k+n
					continue
				}
				vs[i], k = e.in(x, sig.Results[k], "", ""), k+1
			}
			return t.with(vs)
		}
		return v
	}
	return e.in(v, sig.Result, "", "")
}

// PlantResultBesideVariant claims nothing of a result with a variant among its parts, as before: `(n ∈ 0..2^63-1, r ∈ result.Result((), error))` said nothing of n, and a sum proven in it was held in the unsigned word or
// above (TestAResultBesideAVariantIsClaimed).
var PlantResultBesideVariant bool

// slotsIn counts the values a header's flat results give for one of its parts.
func slotsIn(v Val) int {
	t, ok := v.(tup)
	if !ok || len(t.vs) == 0 {
		return 1
	}
	n := 0
	for _, x := range t.vs {
		n += slotsIn(x)
	}
	return n
}

// in is v as a value of a set, at def's parameter.
func (e *ev) in(v Val, ty, def, param string) Val {
	// 1 = {()} HOLDS ONE VALUE (ADR 0072, the book's finding 10): a declared `()` claims the value is the empty product, and a
	// body yielding n is refused. The evaluator yielded nothing for a `()` result whatever the body's value, so `fn nothing(n)
	// () { n }` compiled. PlantUnitClaimUnread reads no claim there.
	if ty == core.UnitType && !PlantUnitClaimUnread {
		if t, ok := e.read(v).(tup); !ok || len(t.vs) != 0 {
			is := e.hostSetOfVal(v) // "sum is , but () is required here", of a number the program does not know, said no sort and not what to do (the book's finding 389)
			if def == "" {
				e.refuse("the value it ends in is %s, but () is required here: `ignore(…)` discards a value", is)
			}
			e.refuse("%s is %s, but () is required here", e.showVal(v), is)
		}
		e.ended(kind_)
	}
	e.partAt(param)
	if def != "" && e.logic == nil {
		if _, raw := e.tg.Prims.Get(emit.RawName(def)); !raw || e.sortOf(v) != "table" {
			where := core.ShowPart(def, param)
			if e.tg.IsDefinition(def) { // whose header names its own module's sets bare
				ty = e.tg.SetIn(def[:max(strings.LastIndexByte(def, '.'), 0)], ty)
			}
			if def == core.ClaimDef { // an ascription, `x ∈ S = e`: the claim itself, no definition's parameter
				where = "the claim ∈ " + core.ShowSet(ty)
			}
			e.ofItsVariant(v, e.prog.denotes(ty), where)
			e.fits(v, e.tg.UnfoldType("", ty), where)
			e.fitsWithin(v, ty, where)
			if ty != "any" && !ir.PlantHeaderTakesAnyObject { // a header's set is a claim, of an object the host made too: `f(t ∈ Array(0..255))` was given a Blob, and its length was undefined
				e.hostsOwn(v, e.prog.denotes(ty), where)
			}
			e.kindLeft(v, ty, where)
		}
	}
	// A SET'S NAME DENOTES ITS SET (ADR 0073; the book's finding 176): `go.Word` is -2^63..2^63-1, owed at a call as the range
	// written out is. Read as written, its name had no range, and `g(2^63 + n)` at `v ∈ go.Word` owed nothing.
	ty = e.prog.denotes(ty)
	switch w := v.(type) {
	case tup:
		// AN OPTION OWES ITS PAYLOAD'S SET UNDER ITS TAG (ADR 0165, 0170, 0204): m ∈ Option(Array(0..9)) at a call is, where m is
		// 'some(t), t ∈ Array(0..9), owed there as any argument's set is; a definition proven at its unknowns assumes it. The
		// evaluator owed nothing past the tag (TestATableOfProductsOwesItsElements). A tag known only at run time is the general
		// variant's set, owed (stepfive §(d)(i)). PlantPayloadUnowed owes nothing again.
		if vr, ok := e.prog.variant(ty); ok && len(w.vs) == len(vr.slots)+1 && def != "" && e.logic == nil && !PlantPayloadUnowed {
			return e.payloads(w, vr, def, param)
		}
		if cs := core.ProdTypes(ty); len(cs) == len(w.vs) && cs != nil {
			vs := make([]Val, len(cs))
			e.ended(kind_)
			for i := range cs {
				vs[i] = e.partInto(w.vs[i], cs[i], def, fmt.Sprintf("%s.%d", param, i+1)) // a component, `x.1`
			}
			return w.with(vs)
		}
		if def != "" {
			where := core.ShowPart(def, param)
			if def == core.ClaimDef {
				where = "the claim ∈ " + core.ShowSet(ty)
			}
			e.ofSize(w, ty, where)
		}
	case rec:
		if _, ok := e.tg.Objects[ty]; ok && e.logic == nil { // an interface's object (object.go)
			where := core.ShowPart(def, param) + " is given"
			if def == "" || def == core.ClaimDef {
				where = "this is"
			}
			e.isObject(w, ty, where)
			e.ended(kind_)
			return v
		}
		if core.IsRecord(ty) {
			ls, ts := core.RecordFields(ty)
			if def != "" && def != core.ClaimDef && !PlantRecordGivenWhole { // given at a call: of what it has, the labels that are asked (ADR 0308 item 2)
				w = e.cutTo(w, ls, core.ShowPart(def, param))
			}
			if e.logic == nil {
				e.labels(w, ty, "")
				e.ended(kind_)
			}
			vs := append([]Val(nil), w.vs...)
			for i, l := range ls {
				for j, n := range w.labels {
					if n == l {
						vs[j] = e.partInto(vs[j], ts[i], def, param+"."+l)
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
		// A RANGE IS A CLAIM AT THE CALL, whatever its ends (ADR 0197): the whole word's too, which the old compiler exempted.
		// One rule, two procedures: the logic here for a run-time value, evaluation below for a closed one. PlantRangeUnowed
		// owes it by neither, and g(2^63 + n) at v ∈ -2^63..2^63-1 compiles (TestAWholeWordIsAClaimAtTheCall).
		if def != "" && !PlantRangeUnowed {
			p, args, _ := e.formula(func() Val { return prop{e.inSet(w, ty)} })
			if p != nil {
				said := fmt.Sprintf("%s is in %s", core.ShowParam(def, param), core.ShowSet(ty))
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
		if ok && isInt && (lo != nil && n.Cmp(lo) < 0 || hi != nil && n.Cmp(hi) > 0) && def != "" && !PlantRangeUnowed {
			if def == core.ClaimDef { // a binding's claim, `k ∈ 0..5 = n`: the claim's own sentence, and the value that breaks it
				e.refuse("the claim %s ∈ %s is false: its value is %s", claimName(param), core.ShowSet(ty), n)
			}
			e.refuse("%s is declared in %s, and a call passes %s", core.ShowParam(def, param), core.ShowSet(ty), n)
		}
		if ok && isInt && def != "" && !PlantRangeUnowed {
			e.ended(range_)
		}
	}
	return v
}

// PlantTableZero gives a program's table the empty table as its zero, as the evaluator did until the book's finding 306: a
// record with a table component has a zero, against X11.
var PlantTableZero bool

// zero is a record set's zero (data.md §4.6).
func (e *ev) zero(ty string) Val {
	ty = e.tg.UnfoldType("", ty)
	if _, r, ok := e.tg.CStruct(ty); ok {
		ty = r
		// A C STRUCT'S ZERO IS ITS BYTES' (C's `T x = {0}`): a table field's (pointer, count) of zeros decodes to the empty
		// table, which no program's own record has (X11, the book's finding 306)
		was := e.zeroC
		e.zeroC = true
		defer func() { e.zeroC = was }()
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
		return e.global(core.NoneName())
	case ty == "ptr":
		return e.prim("llvm.null", nil)
	case ty == "f64" || ty == core.NumType:
		return lit{core.Decimal(core.DecOfFloat64(0))}
	}
	if core.ArrayElem(ty) != "" && (e.zeroC || PlantTableZero) {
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

// PlantPromiseWhole gives a promise whole or not at all (TestASortIsOfALiteralTable).
var PlantPromiseWhole bool

// atWith is what a condition's names are at a call, where any is said, and atColon the same after a refusal's words.
func atWith(at []string) string  { return listed(", with ", at) }
func atColon(at []string) string { return listed(": ", at) }

func listed(before string, at []string) string {
	if len(at) == 0 {
		return ""
	}
	return before + strings.Join(at, ", ")
}

// holds owes or assumes a condition at arguments.
func (e *ev) holds(c clo, as []Val, of string, assumed bool) {
	defer func(was bool) { e.assuming = was }(e.assuming)
	assumed = assumed || e.believed // proven where the definition is, of every argument
	e.assuming = assumed || e.given_ && !e.owesBody
	// A TABLE OF THE COMPILER'S IS A TABLE IN A CONDITION, as at a set (tableIn): a literal argument is no term of the logic until
	// it is made, the table of constants whose facts are its literal's (ADR 0209). `g(array { 104, 105 })` at `where
	// utf8_valid(b)` was refused as "not decided", a correct program (emitstaged-2026-12-06). PlantWhereTablesUnmade.
	var made []Val
	ask := func(formula func(func() Val) (*ir.Prop, []ir.V, string)) (p *ir.Prop, args []ir.V, why string) {
		if p, args, why = formula(func() Val { return e.apply(clo{lam: c.lam, env: c.env}, as) }); p != nil || assumed || PlantWhereTablesUnmade {
			return
		}
		if made == nil {
			any := false
			made = make([]Val, len(as))
			for i, a := range as {
				made[i] = a
				switch t := e.read(a).(type) {
				case graph, rule, seg:
					made[i], any = e.table(t), true
				}
			}
			if !any {
				made = made[:0]
			}
		}
		if len(made) > 0 {
			p, args, why = formula(func() Val { return e.apply(clo{lam: c.lam, env: c.env}, made) })
		}
		return
	}
	formula := e.formula
	if !assumed {
		formula = e.owedFormula
	}
	p, args, why := ask(formula)
	if p == nil && !assumed && byElements(why) {
		// what the logic has no formula of is proven at its elements, its calls run (element.go)
		if w := e.byElements(c.lam.Body, &env{as, c.env}, func(p *ir.Prop, args []ir.V) { e.owesSaid(c, as, of, p, args) }); w == "" {
			return
		} else if os.Getenv("ORO_DEF") != "" {
			fmt.Println("AT ELEMENTS", of, w)
		}
		p, args, why = ask(e.formula)
	}
	switch {
	case p == nil && assumed:
		// φ ∧ ψ GIVES ψ where φ has no formula here: sort.by's promise of a literal table says of its elements that they are the table's, which the
		// compiler's own table has no name for, and that they are in order, which it has (preorderlaw-2026-12-12). PlantPromiseWhole.
		if cs := conjuncts(c.lam.Body); len(cs) > 1 && !PlantPromiseWhole {
			for _, q := range cs {
				one := c
				one.lam.Body = q
				one.key = ""
				e.holds(one, as, of, true)
			}
			return
		}
		if os.Getenv("ORO_DEF") != "" {
			fmt.Println("DROPPED", of, why)
		}
	case p == nil:
		if e.asking() { // its header's fault, one at every call
			defer func() { e.all.defs[of] = true }()
		}
		e.refuse("%s"+notDecided+"%s", core.ShowName(of), why)
	case assumed:
		e.assumeThat(p, args, of)
	default:
		e.owesSaid(c, as, of, p, args)
	}
}

// PlantEnsureWhole says an `ensure` of several conjuncts whole, as before (TestAnEnsureSaysTheConjunctThatFails).
var PlantEnsureWhole bool

// PlantPartsByCount matches a condition's parts to its formula's only where there are as many of each, as before (TestARefusalNamesThePartThatFails).
var PlantPartsByCount bool

// conjunctsSaid is of each conjunct of the condition's formula p the text of the one written it comes from, nil where that is not known. THE TWO ARE NOT AS MANY WHERE ONE SAYS NOTHING: a part true at these arguments, `3 < 8`, or one the logic has
// nothing to hold of, a function's set at a λ, is no conjunct of p, and one may be several. So where the counts differ each part is asked its own formula, and how many conjuncts it is.
func (e *ev) conjunctsSaid(c clo, as []Val, p *ir.Prop, texts []*core.Term, show func(*core.Term) string) (parts []string) {
	if len(texts) < 2 {
		return nil
	}
	subs := 1
	if p.K == ir.PAnd {
		subs = len(p.Subs)
	}
	if p.K == ir.PAnd && subs == len(texts) {
		for _, t := range texts {
			parts = append(parts, part(show(t)))
		}
		return parts
	}
	qs := conjuncts(c.lam.Body)
	if PlantPartsByCount || len(qs) != len(texts) {
		return nil
	}
	cur, stmts, led := e.cur, len(e.cur.Stmts), e.prog.led.at()
	defer e.quiet()()
	defer func(was bool) { // asked of the text alone: the program is as it was
		e.cur, e.assuming = cur, was
		e.cur.Stmts = e.cur.Stmts[:stmts]
		e.prog.led.back(led)
	}(e.assuming)
	e.assuming = true
	for i, q := range qs {
		one := c.lam
		one.Body = q
		r, _, _ := e.formula(func() Val { return e.apply(clo{lam: one, env: c.env}, as) })
		n := 1
		switch {
		case r == nil:
			return nil
		case r.K == ir.PTrue:
			n = 0
		case r.K == ir.PAnd:
			n = len(r.Subs)
		}
		for ; n > 0; n-- {
			parts = append(parts, part(show(texts[i])))
		}
	}
	if len(parts) != subs {
		return nil
	}
	return parts
}

// falseHere refuses what is false where it is owed, or in the rule of a table that may have no entries, owes that no run comes there. A RULE IS RUN ONCE FOR EACH ENTRY, so of an empty table it is not, and `array { k / n : k ∈ 0..n - 1 }` at n = 0 is
// the empty table: a function of the empty set owes nothing. How many there are the decision knows. PlantEmptyTablesRuleOwes.
func (e *ev) falseHere(of, f string, a ...any) {
	if !e.perhapsNone || PlantEmptyTablesRuleOwes || e.logic != nil {
		e.refuse(f, a...)
	}
	say := fmt.Sprintf(f, a...)
	e.emit(ir.Stmt{Op: ir.ORequire, Claim: &ir.Claim{P: ir.False, Of: of, What: say, Assumed: e.takes(), Theorem: e.believed, Say: say, False: say, Key: e.keyOf(ir.False, of, say), End: e.owedUnless()}})
	e.noRun = true
}

// PlantEmptyTablesRuleOwes refuses it whether there are entries or none, as before (TestATableOfNoEntriesOwesNothing).
var PlantEmptyTablesRuleOwes bool

// mayBeNone is said of a rule being staged at an index, n its table's length: until what it gives is called, it is run at no index where n is not known above 0. A definition's body is its own, shared by its calls.
func (e *ev) mayBeNone(n Val) func() {
	was := e.perhapsNone
	k, known := intOf(n)
	e.perhapsNone = was || !known || k.Sign() <= 0
	return func() { e.perhapsNone = was }
}

// owes is a condition's formula p owed, said as the condition is written.
func (e *ev) owesSaid(c clo, as []Val, of string, p *ir.Prop, args []ir.V) {
	say, false_ := "", ""
	switch k := c.key[strings.LastIndex(c.key, "#")+1:]; {
	case k == "where" && c.src != nil:
		said := e.saidAt(c, as)
		at := core.ShowTerm(said)
		left := e.setLeftOut(of, at)
		say = fmt.Sprintf("%s requires %s, which does not follow here%s", core.ShowName(of), at, left)
		false_ = fmt.Sprintf("%s's `where` is false at a call: %s requires %s, which does not hold%s", core.ShowName(of), core.ShowName(of), at, left)
		// each conjunct as written at the call, so the refusal names the one that fails (ir.Claim.SayPart)
		if parts := e.conjunctsSaid(c, as, p, termConjuncts(said), core.ShowTerm); parts != nil {
			sayPart := strings.ReplaceAll(core.ShowName(of), "%", "%%") + " requires %s, which does not follow here" + left
			falsePart := strings.ReplaceAll(fmt.Sprintf("%s's `where` is false at a call: %s requires ", core.ShowName(of), core.ShowName(of)), "%", "%%") + "%s, which does not hold" + left
			if len(parts) > 1 {
				e.requireParts(p, args, of, e.what(p, args), say, false_, parts, sayPart, falsePart)
				return
			}
			if p.K != ir.PFalse { // the one part that is still to be asked
				say, false_ = fmt.Sprintf(sayPart, parts[0]), fmt.Sprintf(falsePart, parts[0])
			}
		}
	case k == "ensure" && c.src != nil:
		say = fmt.Sprintf("the body does not establish its `ensure`, %s", c.shown())
		if who, m, ok := emit.GivenAs(of); ok {
			say = fmt.Sprintf("%s does not establish %s's `ensure`, %s", who, m, c.shown())
		} else if parts := e.conjunctsSaid(c, as, p, termConjuncts(c.src), func(t *core.Term) string { one := c; one.src = t; return one.shown() }); parts != nil && !PlantEnsureWhole { // the one that fails, as a `where`'s
			sayPart := "the body does not establish its `ensure`, %s"
			if len(parts) > 1 {
				e.requireParts(p, args, of, e.what(p, args), say, false_, parts, sayPart, sayPart+", which does not hold")
				return
			}
			if p.K != ir.PFalse {
				say = fmt.Sprintf(sayPart, parts[0])
			}
		}
	case strings.HasPrefix(k, "keeps:"):
		if who, m, ok := emit.GivenAs(of); ok {
			say = fmt.Sprintf("%s changes what its %s answers, which %s's header says it leaves as it was", who, strings.TrimPrefix(k, "keeps:"), m)
			false_ = say
		}
	case (k == "invariant" || k == "entry") && c.src != nil && !PlantAssertUnwritten:
		// A LOOP'S INVARIANT is owed on entry and by every `again` (Hoare's rule): said by which, and as written
		if k == "entry" { // at the initial values, as the old compiler said it (`1 <= 0 && 0 <= 2 * 0`)
			say = "a loop's invariant does not hold on entry: " + core.ShowTerm(e.saidAt(c, as))
		} else {
			say = "a loop's invariant does not hold at every iteration: it is not kept by every `again`, " + core.ShowTerm(c.src)
		}
		false_ = say
	}
	if p.K == ir.PFalse && (strings.HasPrefix(say, "a loop's invariant") || strings.Contains(c.key, "#keeps:")) {
		e.refuse("%s", say)
	}
	if p.K == ir.PFalse {
		// FALSE AT ITS ARGUMENTS: the condition as written, and what its names are here
		if c.src != nil && !PlantFalseUnsaid {
			var at []string
			for i, n := range c.ns {
				if i < len(as) && core.Occurs(c.src, n) && e.sortOf(as[i]) != "function" { // a function is not said, the instance saying what it did
					at = append(at, componentsSaid(core.ShowName(c.nameOf(n)))+" = "+e.showVal(as[i]))
				}
			}
			if strings.HasSuffix(c.key, "#where") {
				// THE INSTANCE THAT IS FALSE: a conjunct, and in a ∀ over a range its first false instance, a witness of ¬∀
				// (finitely many where the range's ends are known), said by its parameters (the old compiler's words)
				if inst, law := e.falseInstance(c.src, c.ns, as, 0); inst != nil && !PlantInstanceUnsaid {
					for _, n := range c.ns { // a part of a table, whose ends the part itself owes by what the program wrote (segOwes): owed here too, and refused there
						if core.Occurs(inst, n) && strings.HasSuffix(n, "#hi") && !PlantOutsideAtOnce {
							e.requireSaying(p, args, of, e.what(p, args), "", "")
							return
						}
					}
					said := core.ShowTerm(inst)
					if law != nil { // the law by its name, and where it breaks
						said = core.ShowTerm(law) + ": " + said
					}
					e.falseHere(of, "%s's `where` is false at a call: %s requires %s, which is false%s", core.ShowName(of), core.ShowName(of),
						said, atWith(at)) // by its parameters' names, and what they are here
					return
				}
				e.falseHere(of, "%s's `where` is false at a call: %s requires %s, which does not hold%s", core.ShowName(of), core.ShowName(of), core.ShowTerm(c.src), atWith(at))
				return
			}
			if strings.HasSuffix(c.key, "#ensure") { // an `ensure` false where it is decided: the body's, by its kind
				e.falseHere(of, "%s: the body does not establish its `ensure`, %s, which is false here%s", core.ShowName(of), c.shown(), atColon(at))
				return
			}
			e.falseHere(of, "%s requires %s, which is false here%s", core.ShowName(of), core.ShowTerm(c.src), atColon(at))
			return
		}
		e.falseHere(of, "%s requires what does not hold here", core.ShowName(of))
		return
	}
	e.requireSaying(p, args, of, e.what(p, args), say, false_)
}

// where is a claim the program writes: an assertion, a case's coverage, a loop's invariant.
func (e *ev) where(t Where, en *env) {
	if l, ok := t.Cond.(Lam); ok && (t.Def == core.LoopInvariantDef || t.Def == core.LoopInvariantProven) {
		e.inv = e.stated(&clo{lam: l, env: en, src: t.Src, key: "#invariant", no: t.No})
		e.notReached(t.No)
		return
	}
	if e.logic != nil {
		return
	}
	e.notReached(t.No)
	defer func(was asked) { e.on = was }(e.asks(t.No, ""))
	if a, ok := t.Cond.(App); ok && t.Def == core.AssertDef { // a lemma used (lemma.go)
		if g, ok := a.F.(Glob); ok && e.prog.logicKind(g.Name) == "lemma" {
			given := e.terms(a.Args, en)
			on := e.on
			e.useLemma(g.Name, given)
			e.on = on
			e.ended(range_) // proven where it is written, or refused
			return
		}
	}
	// A BINDER'S TABLE OR MAP CLAIM (ADR 0170, 0197): `x ∈ Array(0..9) = e` is D's typing mark #in(S, x, 1) on the binder, the
	// formula of x's elements' set, owed as a parameter's is. Read as a call, #in was no name. PlantBinderMarkUnread.
	if a, ok := t.Cond.(App); ok && strings.HasPrefix(t.Def, core.BinderClaim) && len(a.Args) == 3 {
		if g, ok := a.F.(Glob); ok && g.Name == core.SortClaimName {
			if PlantBinderMarkUnread {
				return
			}
			if l, ok := a.Args[0].(Lit); ok && l.T.Kind == core.KStr {
				x := e.read(e.eval(a.Args[1], en))
				p, args, why := e.formula(func() Val { return prop{e.inSet(x, l.T.Str)} })
				if p == nil {
					e.refuse("%s ∈ %s is not decided: %s", t.Def, core.ShowSet(l.T.Str), why)
				}
				said := t.Def + " ∈ " + core.ShowSet(l.T.Str)
				defer func(was bool) { e.deep = was }(e.deep)
				e.deep = true
				e.requireSaying(p, args, t.Def, e.what(p, args), said+" is not proven: "+e.what(p, args)+" does not follow", said+" is false")
				return
			}
		}
	}
	if strings.HasPrefix(t.Def, core.BinderClaim) {
		e.into("[φ]")
	}
	p, args, why := e.owedFormula(func() Val { return e.eval(t.Cond, en) })
	if p == nil && e.believed { // a claim of a body proven whole, which has no formula at this call's arguments
		return
	}
	if p == nil {
		if byElements(why) && e.byElements(t.Cond, en, func(p *ir.Prop, args []ir.V) {
			e.requireSaying(p, args, t.Def, e.what(p, args), "an `assert` does not follow at its point: "+core.ShowTerm(t.Src), "")
		}) == "" {
			return
		}
		if byElements(why) {
			p, args, why = e.formula(func() Val { return e.eval(t.Cond, en) })
		}
		if p == nil {
			e.refuse("%s is not decided: %s", t.Def, why)
		}
	}
	// as the language says each claim a program writes (emit/requires.go): a case's coverage, an assertion
	say := ""
	// A CLAIM THE COMPILER WRITES FOR A PROGRAM'S VALUE says it as the program would (core.SaidClaim): a list of C strings' part,
	// `lpstrFilter requires lpstrFilter[i][0] != ""`, where its value has no name the program wrote (finding 313)
	if of, said, ok := strings.Cut(t.Def, core.SaidSep); ok && of == core.CaseCoverDef {
		// WHICH CONSTRUCTORS HAVE NO ARM IS THE DEFINITION'S to answer for: no caller can add one. So it is owed where the definition is proven, at every value of its sets.
		defer func(was bool) { e.given_ = was }(e.given_)
		e.given_ = false
		if ns := strings.Split(said, core.SaidSep); len(ns) > 1 {
			if said = core.CaseLeaves(ns[0], ns[1:]); p.K == ir.PAnd && len(p.Subs) == len(ns)-1 { // those the value may be of are found by the proof
				e.requireParts(p, args, of, e.what(p, args), said, said, ns[1:], core.SaidSep+ns[0], "")
				return
			}
		}
		e.requireSaying(p, args, of, e.what(p, args), said, said)
		return
	} else if ok {
		e.requireSaying(p, args, of, e.what(p, args), of+" requires "+said+", which does not follow here", of+" requires "+said+", which is false")
		return
	}
	// A BINDER IN A SEPARATION (core/desugar.go): its formula, as written
	if strings.HasPrefix(t.Def, core.BinderClaim) {
		at := e.what(p, args)
		if t.Src != nil {
			at = core.ShowTerm(t.Src)
		}
		e.requireSaying(p, args, t.Def, e.what(p, args), t.Def+" is in its set is not proven: "+at+" does not follow", t.Def+" is in its set is false: "+at)
		return
	}
	switch t.Def {
	case core.CaseCoverDef:
		say = "a case is not proven exhaustive: what its other arms leave is not inside its last arm: " +
			core.ShowCaseCover(e.what(p, args)) + " does not follow"
		// FALSE AT ITS VALUE: the arms the value can meet leave it out, `case n % 7` at n = 3 (the old compiler's sentence)
		e.requireSaying(p, args, t.Def, e.what(p, args), say, "a case has no arm for its value: what its other arms leave is not inside its last arm")
		return
	case core.LoopInvariantDef: // of a loop that never goes round (core/desugar.go)
		at := e.what(p, args)
		if t.Src != nil {
			at = core.ShowTerm(t.Src)
		}
		at = "a loop's invariant does not hold on entry: " + at
		e.requireSaying(p, args, t.Def, e.what(p, args), at, at)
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
	// A PROVEN INVARIANT IS ASSUMED AT ITS LOOP'S HEAD (Hoare's rule); ir.PlantInvariantUnassumed assumes nothing there
	// (TestAProvenInvariantIsAssumedAtTheLoopsHead), the fault the old lowering's had
	if !owed && ir.PlantInvariantUnassumed {
		return
	}
	c := *inv
	if entry {
		c.key = "#entry"
	}
	was := e.inInvariant
	e.inInvariant = true
	defer func() { e.inInvariant = was }()
	defer func(was asked) { e.on = was }(e.asks(inv.no, ""))
	if !owed {
		e.on = asked{}
	}
	if inv := e.invAt; owed { // which a draft may leave (draft.go)
		e.invAt = &invariantAt{c, vs}
		defer func() { e.invAt = inv }()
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
	if e.notReached(t.No); t.No != 0 && e.prog.led != nil {
		e.prog.led.need[t.No] = []claimPart{{"[φ]", range_}}
	}
	defer func(was asked) { e.on = was }(e.asks(t.No, ""))
	e.into("[φ]")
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
			w := e.in(d, "int "+end(r.vs[0], "-inf")+" "+end(r.vs[1], "+inf"), "", "")
			return e.endsOf(t.Set, en, d, w)
		}
	}
	return v
}

// endsOf gives w, the name of d in lo..hi, its ends where one is computed: `at ∈ 0..n - 1 = m` is a name of m that the intervals know to be below n, so at + 1 fits (ADR 0236 item 4). The
// fact is the NAME's and so begins here: said of m itself, as an assumption, it was known before its own proof and proved it (stablesort-2026-12-13). PlantComputedEndUnread.
func (e *ev) endsOf(set Exp, en *env, d dyn, w Val) Val {
	a, ok := set.(App)
	if g, is := a.F.(Glob); !ok || !is || g.Name != "int" || len(a.Args) != 2 || PlantComputedEndUnread {
		return w
	}
	ends := []ir.V{d.v}
	computed := false
	for _, x := range a.Args {
		v := e.eval(x, en)
		_, known := intOf(v)
		_, run := v.(dyn)
		if !known && !run {
			return w
		}
		computed = computed || run
		ends = append(ends, e.atom(v))
	}
	if !computed {
		return w
	}
	return e.one(ir.Stmt{Op: ir.OThe, Type: "int", Args: ends})
}

// PlantComputedEndUnread tells the intervals a claimed binder's constant ends alone (TestABindersComputedEndIsKnown).
var PlantComputedEndUnread bool

// within_ owes an index its table's domain.
func (e *ev) within_(t, i Val) {
	switch t.(type) {
	case mapv, mapLit, shifted:
		return
	}
	e.inDomain(t, i, "an index")
}

// PlantKnownIndexOwed owes an index's claim even where the index and the length are both known (TestAKnownIndexIsDecidedNow).
var PlantKnownIndexOwed bool

func (e *ev) inDomain(t, i Val, what string) {
	if e.logic != nil || e.cur.closed || PlantDomainUnowed {
		return
	}
	if l, ok := i.(lit); ok && l.t.Kind != core.KInt {
		return
	}
	if _, ok := e.read(i).(tup); ok { // several values are no index: "an index is not decided"
		e.fits(i, "int", "in an index")
	}
	// AN INDEX AND A LENGTH BOTH KNOWN ARE DECIDED BY EVALUATION, as staging folds any constant (ADR 0009): 0 <= k < n at two integers
	// is true or false now, and true it is no obligation. Owed, a grammar's class tables, each entry an inner table read at a known
	// k, gave the prover thousands of such claims and half its compile (grammarlib-2026-12-18). False, it is owed as before, so the
	// refusal says it. PlantKnownIndexOwed owes it.
	if k, ok := i.(lit); ok && !PlantKnownIndexOwed {
		if n, ok := e.length(t).(lit); ok && n.t.Kind == core.KInt && k.t.Int >= 0 && k.t.Int < n.t.Int {
			return
		}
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
	if PlantDomainUnsaid {
		e.require(p, args, what, e.what(p, args))
		return
	}
	// SAID BY THE APPLICATION (the old compiler's words, tables.md §6): `t[i] is an indexing, and i < len(t) does not follow`,
	// a store `b[n] := … is a store, defined only on its table's domain`; where a conjunct is false at its values, false. Said
	// as `a store requires false`, the store and its index were lost.
	tn := e.tableName(t)
	label := fmt.Sprintf("%s[%s] is an indexing", tn, e.showVal(i))
	if what == "a store" {
		label = fmt.Sprintf("%s[%s] := … is a store, defined only on its table's domain", tn, e.showVal(i))
	}
	esc := strings.ReplaceAll(label, "%", "%%")
	for _, q := range []func() Val{
		func() Val { return e.logicPrim("<=", []Val{integer(0), i}) },
		func() Val { return e.logicPrim("<", []Val{i, e.length(t)}) },
	} {
		if c, _, _ := e.formula(func() Val { return prop{e.propOf(q())} }); c != nil && c.K == ir.PFalse {
			e.noEntry(t, c, what, label+", and its index is outside it")
			return
		}
	}
	if p.K == ir.PFalse {
		e.noEntry(t, p, what, label+", and its index is outside it")
		return
	}
	w := e.what(p, args)
	var parts []string
	if p.K == ir.PAnd {
		for _, q := range p.Subs {
			parts = append(parts, part(e.what(q, args)))
		}
	}
	e.requireParts(p, args, what, w, label+", and "+w+" does not follow", label+", and "+w+" is false here", parts,
		esc+", and %s does not follow", esc+", and %s is false here")
}

// noEntry refuses an index that no entry of t has, where it may be reached: behind a test that staging does not decide, `i < n - 1 && u[i + 1] == c` of a table one long whose n it does not know, that no run comes there is the prover's to find, and the claim owed is false (TestAnIndexNeverReachedIsNone). A part with ends outside is the same. A table that
// staging holds has no entry to go on with, and is refused here.
func (e *ev) noEntry(t Val, p *ir.Prop, what, said string) {
	if _, ok := e.read(t).(tab); !ok || PlantOutsideAtOnce {
		e.refuse("%s", said)
	}
	e.requireSaying(p, nil, what, "false", said, said)
}

// PlantOutsideAtOnce refuses an index outside a table wherever it is written, reached or not, as before (TestAnIndexNeverReachedIsNone).
var PlantOutsideAtOnce bool

// languagesOwn says a host's type is a number or a truth value, which the language's sets hold as their own.
func (e *ev) languagesOwn(ty string) bool {
	k := e.kindOf(ty)
	return k == "int" || k == "bool" || k == "num" || k == "big" || ty == core.BigType || strings.HasSuffix(ty, ".big")
}

// languageAgrees says a value of the language's is among a host's set by the verifier's relation (W5), `axiom String ⊆ go.bytestring`
// its edge: what an argument may be, and so what a λ may answer its host.
func (e *ev) languageAgrees(a Val, ty string) bool {
	of := map[string]string{"int": "int", "string": "string", "bool": "bool", "num": core.F64Name}[e.sortOf(a)]
	if e.sortOf(a) == "table" {
		of = e.tableType(e.read(a))
	}
	return of != "" && e.tg.Agrees(of, ty)
}

// asText names the way from a host's text to the language's, the `text` of the module that owns the set (`go.bytestring`'s go.text, `js.DOMString`'s js.text), and is "" where there is none.
func (e *ev) asText(ty string) string {
	m, _, _ := strings.Cut(ty, ".")
	if p, ok := e.tg.Prims.Get(m + ".text"); !ok || len(p.Args) != 1 || !e.tg.Agrees(ty, p.Args[0]) {
		return ""
	}
	return ": " + m + ".text(…) is a host's text as one"
}

// hostsOwn refuses a number, a text, a truth value or a tuple of the language at a set of the host's own (`big.Rat`, `time.Time`), whose values only the host makes, unless
// the target says the language's are among them (`axiom String ⊆ bytestring`). It had reached the IR's verifier, in its words: W5, `%0 is int 7 7 and flows into`.
func (e *ev) hostsOwn(a Val, ty, where string) {
	if PlantHostsOwnUnsaid || ty == "" || e.tg.IsEmptyInterface(ty) || e.tagOf(a) != "" {
		if ty != "" && e.tg.IsEmptyInterface(ty) { // which holds every value
			e.ended(kind_)
		}
		return
	}
	_, _, host := e.tg.HostDiagonal(ty)
	// A VALUE THE HOST MADE is of the type it made it at, which is the host's: where that is not what is wanted, by the verifier's own
	// relation (W5), it is said here in the program's words. Exempt whatever its type, `bytes.ToUpper(t)`'s []byte given to go.text,
	// which wants a bytestring, reached W5 (assessment-2026-12-21b, item 1). PlantHostGivenExempt. And WHATEVER IS WANTED, the
	// host's set or the language's: a bytestring and a bytes.Reader given for a []byte, Array(0..255), reached it too, found by
	// random programs of host calls (reach-2026-12-21). PlantHostMadeAtHostsAlone.
	// (where a set of the language's is wanted, a value of its kind is the decision's to bound, Array(0..255) given for Array(0..127)
	// or the host's integer for an Int: only a value of another kind, a text or an object for a table, is refused here)
	if made, given := e.hostGiven(a); given && (host || !PlantHostMadeAtHostsAlone && !e.languagesOwn(made) && e.kindOf(made) != e.kindOf(ty)) {
		if PlantHostGivenExempt || made == "" || e.tg.Agrees(made, ty) {
			if !PlantHostGivenExempt && made != "" {
				e.ended(kind_)
			}
			return
		}
		why := ", whose values only the host's functions make"
		switch {
		case ty == "string": // the language's own, entered from the host's text by its decode (ADR 0030)
			why = e.asText(made)
		case !host: // a set of the language's, which the program's own values are of too
			why = ""
		}
		e.refuse("%s: %s is the host's %s, but %s is required here%s", where, e.nameOf(a), core.ShowSet(made), core.ShowSet(ty), why)
	}
	if !host {
		return
	}
	sort := e.sortOf(a)
	is := map[string]string{"int": "Int", "string": "String", "bool": "Bool", "num": "N", "tuple": "a tuple", "table": "a table"}[sort]
	of := sort // its type, by the relation the verifier asks (W5), so nothing it takes is refused here
	switch sort {
	case "num":
		of = core.F64Name
	case "int": // an integer is a number, embedded where a double is wanted: a struct's field of C's `float` is given 1
		if e.tg.IsHostDouble(ty) {
			of = core.F64Name
		}
	case "table":
		of = e.tableType(e.read(a))
	}
	if is == "" || of == "" || sort != "tuple" && e.tg.Agrees(of, ty) {
		if is != "" && of != "" {
			e.ended(kind_)
		}
		return
	}
	e.refuse("%s: %s is %s, but %s is required here, whose values only the host's functions make", where, e.nameOf(a), is, core.ShowSet(ty))
}

// PlantHostMadeAtHostsAlone asks a value the host made of its type only where the host's own set is wanted, as before
// (TestAVerifiersFailureIsTheCompilers).
var PlantHostMadeAtHostsAlone bool

// PlantHostGivenExempt leaves a value the host made, at whatever type, to the IR's verifier, as before (TestAVerifiersFailureIsTheCompilers).
var PlantHostGivenExempt bool

// PlantHostsOwnUnsaid leaves such an argument to the IR's verifier (TestAnIntegerOfAnySizeIsAnInteger).
var PlantHostsOwnUnsaid bool

// PlantDomainUnowed owes nothing of an index or a store (ir's TestRunningFindsAnOperationNotAsked).
var PlantDomainUnowed bool

// PlantDomainUnsaid says an index's or a store's domain by its formula alone, `a store requires false` (TestAStoreIsDefinedOnItsTablesDomain).
var PlantDomainUnsaid bool

// owes claims what a primitive's declaration states of its arguments.
func (e *ev) owes(name string, p emit.Prim, as []Val) {
	// A `where` SPEAKS OF WHAT A CELL HOLDS, and behind a wrapper of the loader's, an optional argument's, the call is met with the cell's reference
	lent := make([]bool, len(as)) // and the reference is what a host's empty interface is given, of whatever the cell holds
	for i, a := range as {
		if d, ok := a.(dyn); ok && !PlantReferenceOwed {
			if held, ok := e.refOf[d.v]; ok {
				as = append([]Val(nil), as...)
				as[i], lent[i] = held, true
			}
		}
	}
	no := int64(0)
	if _, cmp := cmpOf(name); !cmp && e.prog.led != nil && e.runs() && !core.LanguageSignature[name] { // a comparison's two are of one sort, which it asks itself
		no = e.prog.led.hostNo(name, p, e.paid())
	}
	defer func(was asked) { e.on = was }(e.on)
	if no != 0 {
		for i := len(as); i < len(p.Args); i++ { // a cell the call makes for one of its results
			e.asks(argNo(no, i), "")
			e.ended(kinds_)
			e.ended(whole_)
		}
		e.on = asked{}
	}
	for i, a := range as { // a number given where the host wants its `float`
		if i < len(p.Args) && i < len(p.Names) {
			e.owesFormat(a, p.Args[i], name, p.Names[i])
		}
	}
	for i, a := range as {
		ty := ""
		if i < len(p.Bounds) && p.Bounds[i] != "" {
			ty = p.Bounds[i]
		} else if i < len(p.Args) {
			ty = p.Args[i]
		}
		if e.on = (asked{}); no != 0 {
			e.asks(argNo(no, i), fmt.Sprintf("argument %d", i+1))
		}
		switch w := e.read(a).(type) {
		case absent, out: // an Option's 'none in the host's own way, no value at all; and a cell the host is to fill, which nothing is given in
			e.ended(kinds_)
			e.ended(whole_)
		case dyn: // a reference already made, to what was claimed as it was laid there
			if w.v >= 0 && i < len(p.Args) && strings.HasPrefix(p.Args[i], "cell ") && strings.HasPrefix(e.b.Declared(w.v), "cell ") {
				e.ended(kinds_)
				e.ended(whole_)
			}
		}
		if _, cmp := cmpOf(name); !cmp && name != "+" && name != "-" && name != "*" && name != "=" {
			e.fits(a, ty, fmt.Sprintf("in argument %d of %s", i+1, core.ShowName(name)))
			e.ofItsVariant(a, e.prog.denotes(ty), fmt.Sprintf("in argument %d of %s", i+1, core.ShowName(name)))
			e.fitsWithin(a, ty, fmt.Sprintf("in argument %d of %s", i+1, core.ShowName(name)))
			e.hostsOwn(a, ty, fmt.Sprintf("in argument %d of %s", i+1, core.ShowName(name)))
			if no != 0 {
				e.kindLeft(a, ty, fmt.Sprintf("in argument %d of %s", i+1, core.ShowName(name)))
			}
			// A HOST'S STRING IS THE HOST'S (ADR 0030): go.bytestring given where the language's String is wanted is refused by
			// hostsOwn, as any value the host made at a type that does not agree with what is wanted (hostmade-2026-12-21); a rule of
			// its own for it was shadowed by that one and reached by nothing, and went with its fault.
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
		if e.tg.IsEmptyInterface(ty) && !lent[i] && !PlantBoxTakesAnyTable {
			switch s := e.sortOf(a); s {
			case "table", "map", "record", "function":
				if !e.boxed(e.read(a), ty) && !e.tg.Subsumes(e.tableType(e.read(a)), ty) {
					e.refuse("argument %d of %s: %s is %s, but %s is required here", i+1, core.ShowName(name), e.tableOrKind(a), map[string]string{"table": "a table", "map": "a map", "record": "a record", "function": "a function"}[s], core.ShowSet(ty))
				}
			}
		}
		if g, ok := a.(graph); ok && core.ArrayElem(ty) != "" && sortIn(core.ArrayElem(ty)) == "" {
			el := core.ArrayElem(ty)
			for k, x := range g.vs {
				switch s := e.sortOf(x); s {
				case "table", "map", "record", "function":
					if core.ArrayElem(e.tg.UnfoldType("", el)) == "" && !e.boxed(x, el) {
						e.refuse("in argument %d of %s: in the entry at index %d of a table: %s is a %s, but %s is required here", i+1, core.ShowName(name), k, e.tableOrKind(x), s, core.ShowSet(el))
					}
				// AN ENTRY IS ONE VALUE OF THE HOST'S ELEMENT TYPE (ADR 0190 item 4, ADR 0045): a tuple is several values and enters
				// no host type; a scalar enters a host type that holds it, which hostsOwn asks. `fmt.Println((n, n))` had printed the pair's
				// two components as two arguments (emitstaged-2026-12-06). PlantEntryAnyValue lets it through.
				case "tuple":
					if !PlantEntryAnyValue {
						e.refuse("in argument %d of %s: in the entry at index %d of a table: a tuple is several values, and %s is one host value", i+1, core.ShowName(name), k, core.ShowSet(el))
					}
				}
			}
		}
		if core.ArrayElem(ty) != "" && e.prog.saysOf(ty) && !e.hostWide(ty) {
			switch w := e.read(a).(type) {
			case tab, rule, graph, seg:
				e.tableIn(w, ty, name, fmt.Sprintf("argument %d", i+1))
			}
			continue
		}
		if _, x, ok := core.MapTypes(asTable(ty)); core.ArrayElem(ty) != "" && e.hostWide(ty) || ok && e.hostWide("array "+x) {
			e.ended(whole_) // and what is in a table of words is held in words, which its representation's decision asks (literal-elements.md)
		}
		if strings.HasPrefix(ty, "cell ") { // what a cell holds is claimed to be in the set as its reference is made, a struct's each leaf as it is laid (placesCall, structRef)
			e.ended(whole_)
		}
		lo, hi, ok := core.RangeEnds(ty)
		if !ok || (lo == nil || lo.Cmp(big.NewInt(e.tg.Word.Lo)) <= 0) && (hi == nil || hi.Cmp(big.NewInt(e.tg.Word.Hi)) >= 0) {
			e.ended(range_)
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
	if e.on = (asked{}); no != 0 {
		e.asks(no, "")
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
			vs[i] = e.readBack(d, r, el, nil, nil, nil, nil)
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
	cur, n, st, held, outer, line, led := e.cur, len(e.cur.Stmts), e.store, e.during, len(e.outer), e.line, e.prog.led.at()
	defer e.quiet()()
	defer func() {
		switch x := recover().(type) {
		case nil:
		case refusal, ir.Refused:
			e.cur, e.store, e.outer, e.line = cur, st, e.outer[:outer], line
			e.back(held)
			e.cur.Stmts = e.cur.Stmts[:n]
			e.prog.led.back(led)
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
	for i := range as {
		if pl, is := as[i].(place); is && i < len(given) {
			e.sortsKept(given[i], e.read(pl))
		}
	}
	p := e.tg.Prims.At(g.name)
	if p.Ensures == nil || len(p.Names) < len(as) {
		return
	}
	// A LENT NAME IS WHAT IT WAS, AND PRIMED WHAT THE CALL LEFT (ADR 0070 item 3's own law, `len(dst') == len(dst)`; 0140): in a declaration's `ensure` as in a definition's. A buffer's bare name and a struct's were read as what was
	// left, so a sort could not say that its elements are those it was given. PlantLentNameIsAfter.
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
			if _, isRec := given[i].(rec); (lent[i] || isRec) && PlantLentNameIsAfter {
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
	// A HOST EXPRESSION HANDING A LENT BUFFER BACK (ADR 0140, `(dst' ∈ Array(…) linear)`, the appends): its result is the
	// buffer's next version, what the call left in the place, as a statement's is above; but its parameter's own name stays
	// what was given, dst before and dst' after, so the buffer is not `lent` here. The call's value went into the place, so
	// no value stands for it, and with none bound every append's claim was dropped (golibcipher's census, 21 declarations).
	// PlantAppendResultUnbound.
	if len(all) == 0 && p.Kind != "stmt" && !PlantAppendResultUnbound {
		comps := p.Results
		if len(comps) == 0 {
			comps = []string{p.Result}
		}
		if len(comps) == 1 && core.IsBuffer(comps[0]) {
			for i := range as {
				if pl, ok := as[i].(place); ok && i < len(p.Args) && core.IsBuffer(p.Args[i]) {
					pl.of = nil
					all = []Val{e.read(pl)}
					break
				}
			}
		}
	}
	for j, x := range all {
		ns, vs = append(ns, core.ResultComponent(j)), append(vs, x)
	}
	if len(all) == 1 {
		ns, vs = append(ns, core.ResultName), append(vs, all[0])
	} else if len(all) > 1 {
		ns, vs = append(ns, core.ResultName), append(vs, Val(tup{vs: all}))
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
	switch s := e.elementSort(x); s {
	case "int", "string", "bool":
		return "array " + s
	}
	return ""
}

// elementSort is the sort of a table's elements, where they have one.
func (e *ev) elementSort(x Val) string {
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
	return e.sortOf(el)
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
	case graph: // a literal table as written, `a = array { 3, 1, 2 }`, where it said `a = a table`
		if !PlantTableUnnamed {
			return e.tableName(v)
		}
	case tup: // a tuple as written, `("", "*.*")`, where each component is said
		parts := make([]string, len(w.vs))
		for i, x := range w.vs {
			if parts[i] = e.showVal(x); parts[i] == e.kindSaid(x) || parts[i] == "…" {
				return e.kindSaid(v)
			}
		}
		return "(" + strings.Join(parts, ", ") + ")"
	}
	return e.kindSaid(v)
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

// PlantNoHostTableBoxed refuses every table at the host's empty interface, as before (TestAHostTableEntersTheEmptyInterface).
var PlantNoHostTableBoxed bool

// nameOf is a value as a message names it: a literal by its kind, as the checker names one; another by what the program wrote
// where it is known, `n` or `a < b`, and by its kind where not.
func (e *ev) nameOf(v Val) string {
	if c, ok := v.(clo); ok { // a λ as written, `fn(v) { v * k }`
		if t := e.rd.written(c.lam.id); t != nil {
			return core.ShowTerm(t)
		}
	}
	if d, ok := e.read(v).(dyn); ok {
		if s := core.ShowTerm(e.shown(d.v)); s != "" && s != "…" && s != "`…`" {
			return s
		}
	}
	// A TABLE BY ITS NAME, as an indexing says it (tableName): `a table is a table` lost it (the book's finding 313)
	if w, ok := e.read(v).(tab); ok && len(w.cols) > 0 && !PlantTableUnnamed {
		if n := e.nameOf(w.cols[0]); n != kind(w.cols[0]) {
			return n
		}
	}
	if l, ok := e.read(v).(lit); ok && e.folded[l.t] != nil && !PlantFoldedUnnamed { // a constant folded, as written
		return core.ShowTerm(e.folded[l.t])
	}
	if _, ok := e.read(v).(graph); ok && !PlantTableUnnamed { // a literal as written, `array { 97, 98, 99 }`
		if n := e.tableName(v); n != kind(v) {
			return n
		}
	}
	if t, ok := e.read(v).(tup); ok {
		return e.tupleSaid(t)
	}
	return kind(v)
}

// tupleSaid is a tuple by what it is: a variant's value is held as its tag and its slots, and is a value of its set, `an Option`; another is
// several values, said by their sets, `(Int, Int)`. A `Result` was "a tuple of 3" (waits, weblog 2026-12-22).
func (e *ev) tupleSaid(t tup) string {
	if len(t.vs) == 0 || PlantTupleCounted {
		return kind(t)
	}
	if s := e.tagOf(t.vs[0]); s == "option" {
		return "an Option"
	} else if s != "" {
		return "a value of " + core.ShowSet(s)
	}
	parts := make([]string, len(t.vs))
	for i, x := range t.vs {
		if u, ok := e.read(x).(tup); ok {
			parts[i] = strings.TrimPrefix(strings.TrimPrefix(e.tupleSaid(u), "a value of "), "an ")
		} else if s := e.tagOf(x); s != "" {
			parts[i] = core.ShowSet(s)
		} else {
			parts[i] = e.hostSetOfVal(x)
		}
	}
	return "(" + strings.Join(parts, ", ") + ")"
}

// kindSaid is a value's kind as a refusal says it, a tuple by what it is.
func (e *ev) kindSaid(v Val) string {
	if t, ok := v.(tup); ok {
		return e.tupleSaid(t)
	}
	return kind(v)
}

// PlantTupleCounted says a tuple by how many it is, as before (TestATupleIsSaidByWhatItIs).
var PlantTupleCounted bool

// tableOrKind says a table by its name or as its literal, and any other value by its kind: a function's λ as written may be a
// library's, with names the program never wrote.
func (e *ev) tableOrKind(v Val) string {
	if e.sortOf(v) == "table" {
		return e.nameOf(v)
	}
	return kind(v)
}

// PlantLiteralCore spells a literal table in the core's notation, as the application of `array` to its entries.
var PlantLiteralCore bool

// PlantTableUnnamed says a table as its kind, `a table is a table`.
var PlantTableUnnamed bool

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
		case rec: // a record's fields, `once.Ptr` by what it holds here (the old compiler's words: block(1234567))
			for j, l := range a.labels {
				switch f := e.read(a.vs[j]).(type) {
				case lit:
					m[n+"."+l] = f.t
				case dyn:
					if t := e.shown(f.v); t != nil && core.ShowTerm(t) != "…" && core.ShowTerm(t) != "`…`" {
						m[n+"."+l] = t
					}
				}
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

// PlantAppendResultUnbound binds no result of a host expression's that hands a lent buffer back, so an append's claim is
// dropped (cmd/build's TestAnAppendsLengthIsItsClaim).
var PlantAppendResultUnbound bool

// PlantStmtResultUnbound binds no result of a host statement's that writes a buffer where it is (TestTwoSegmentsOfOneBuffer).
var PlantStmtResultUnbound bool

// PlantSetNameUnfolded reads a parameter's set by its name, as written, where its range is owed (TestAWholeWordIsAClaimAtTheCall).
var PlantSetNameUnfolded bool

// termConjuncts is a formula's conjuncts as the reader holds them, `a && b` being `if a b false`.
func termConjuncts(t *core.Term) []*core.Term {
	if t != nil && t.Kind == core.KApp && len(t.Kids) == 4 && t.Kids[0].Kind == core.KName && t.Kids[0].Name == "if" &&
		t.Kids[3].Kind == core.KBool && !t.Kids[3].IsTrue() {
		return append(termConjuncts(t.Kids[1]), termConjuncts(t.Kids[2])...)
	}
	return []*core.Term{t}
}

// tableName is a table as a message names it: its binder where the IR shows one, a literal by its entries, its kind otherwise.
func (e *ev) tableName(t Val) string {
	switch w := e.read(t).(type) {
	case tab:
		if len(w.cols) > 0 {
			if n := e.nameOf(w.cols[0]); n != kind(w.cols[0]) {
				return n
			}
		}
	case graph:
		var ks []*core.Term
		var es []string
		for _, v := range w.vs {
			l, ok := e.read(v).(lit)
			if !ok {
				return kind(t)
			}
			ks = append(ks, l.t)
			es = append(es, core.ShowTerm(l.t))
		}
		// A LITERAL AS J WRITES IT (the book's findings 104, 313): the value is a literal here, where the core's `(array 3)` is
		// also an allocation of 3 cells and its printer cannot tell them apart
		if PlantLiteralCore {
			return core.ShowTerm(core.App(core.Name("array"), ks...))
		}
		return "array { " + strings.Join(es, ", ") + " }"
	case dyn:
		return e.nameOf(w)
	case seg:
		if w.name != "" {
			return w.name
		}
	}
	return kind(t)
}

// saidApplied is what a header says, by a condition, of the arguments of the function at parameter i.
func (e *ev) saidApplied(def string, sig *core.Sig, i int, as []Val) []saidOf {
	at, sets, says := core.AppliedTo(sig.Written, sig.Params[i].Name)
	var all []saidOf
	for j, t := range says {
		all = append(all, saidOf{at[j], sets[j], e.apply(e.over(fmt.Sprintf("%s#applied%d.%d", def, i, j), t, names(sig)), as)})
	}
	return all
}

// PlantConditionOfAGivenUnproven leaves a body's proof without what its header says, by a condition, of the arguments of a function it is given (TestAGivenFunctionIsAppliedInItsDomain).
var PlantConditionOfAGivenUnproven bool

// PlantDomainOwedAgain owes a given function's domain at each copy of a body proven whole, as before (TestASecondDefinitionIsProvenByTheFirst).
var PlantDomainOwedAgain bool

// owesApplied owes what a header says of the arguments of a function it is given, where the function is applied.
func (e *ev) owesApplied(f clo, as []Val) {
	for _, s := range f.says {
		if e.cur.closed || s.at >= len(as) {
			return
		}
		param := fmt.Sprintf("%s(%d)", f.domParam, s.at+1)
		p, args, why := e.formula(func() Val { return prop{ir.All(e.inSet(as[s.at], s.set), e.propOf(e.apply(s.phi, as)))} })
		if p == nil {
			e.refuse("%s's `%s`: what its header says of it is not decided: %s", core.ShowName(f.domOf), param, why)
		}
		said := fmt.Sprintf("%s is applied where its header says: %s", core.ShowPart(f.domOf, f.domParam), e.what(p, args))
		e.requireSaying(p, args, f.domOf, e.what(p, args)+" at "+core.ShowName(f.domParam), said+", which is not proven here", said+", which is false here")
	}
}

// arrowSays says a set of a function a definition is given is one its application owes: ty is d as a type. The elements of a table are owed beside it (owesElements), and a set not said claims nothing.
func arrowSays(d *core.Term, ty string) bool {
	_, of := core.ElemsOf(d)
	return !of && ty != "" && ty != "any" && ty != core.UnstatedResult
}

// PlantArrowSetsOfRangesAlone owes of a function given to a definition the sets that are ranges of integers, and of a table, a pair, an option and a double nothing, as before (TestAGivenFunctionsSetsAreOwed).
var PlantArrowSetsOfRangesAlone bool

// PlantArrowDomainUnread applies a λ given at an arrow's parameter bare, its domain owed nowhere (TestAnArrowsDomainIsOwedWhereItIsApplied).
var PlantArrowDomainUnread bool

// PlantBinderMarkUnread owes nothing of a binder's table or map claim (TestAClaimActsOnItsSetsComponents).
var PlantBinderMarkUnread bool

// PlantInstanceUnsaid says a false `where` whole, its false instance unnamed (TestAHostStringIsATableOfBytes).
var PlantInstanceUnsaid bool

// falseInstance is the first part of a formula false at the arguments: a conjunct, and inside a ∀ over a range whose ends are
// known, the first instance false there; nil where none is found. A law, a function whose body is a formula, is read through, and is the second answer where the instance is within it.
func (e *ev) falseInstance(t *core.Term, ns []string, as []Val, depth int) (inst, law *core.Term) {
	if t == nil || depth > 5 {
		return nil, nil
	}
	bound := map[string]*core.Term{}
	for _, n := range ns {
		bound[n] = core.Name(n)
	}
	value := func(u *core.Term) (Val, bool) {
		ok := true
		var v Val
		func() {
			line, held := e.line, e.during
			defer e.quiet()()
			defer func() {
				if r := recover(); r != nil {
					ok, e.line = false, line
					e.back(held)
				}
			}()
			c := clo{lam: e.rd.exp(core.Fn(ns, core.ProjectBound(core.Unspec(u, e.tg.Spec), bound))).(Lam)}
			v = e.read(e.apply(c, as))
		}()
		return v, ok
	}
	isFalse := func(u *core.Term) bool {
		p, _, _ := e.formula(func() Val {
			v, ok := value(u)
			if !ok {
				return boolean(true)
			}
			return v
		})
		return p != nil && p.K == ir.PFalse
	}
	for _, conj := range termConjuncts(t) {
		if !isFalse(conj) {
			continue
		}
		if conj.Kind == core.KApp && len(conj.Kids) == 3 && conj.Kids[0].Kind == core.KName && conj.Kids[0].Name == core.ForallName &&
			conj.Kids[2].Kind == core.KFn && len(conj.Kids[2].Params) == 1 {
			set, fn := conj.Kids[1], conj.Kids[2]
			if set.Kind == core.KApp && len(set.Kids) == 3 && set.Kids[0].Kind == core.KName && set.Kids[0].Name == ".." {
				lo, ok1 := value(set.Kids[1])
				hi, ok2 := value(set.Kids[2])
				l, k1 := intOf(lo)
				h, k2 := intOf(hi)
				if ok1 && ok2 && k1 && k2 && l.IsInt64() && h.IsInt64() {
					for n, k := min(ir.CasesOf(l.Int64(), h.Int64()), 4097), l.Int64(); n > 0; n, k = n-1, k+1 {
						inst := fn.OpenWith([]*core.Term{core.Int(k)})
						if isFalse(inst) {
							if deeper, law := e.falseInstance(inst, ns, as, depth+1); deeper != nil {
								return deeper, law
							}
							return inst, nil
						}
					}
				}
			}
		}
		if conj.Kind == core.KApp && conj.Kids[0].Kind == core.KName && !PlantLawNotReadThrough {
			d := e.p.Defs[conj.Kids[0].Name]
			if d != nil && d.Kind == core.KFn && len(d.Params) == len(conj.Kids)-1 && core.HasFormula(d) && e.prog.logicKind(conj.Kids[0].Name) == "" {
				body := d.OpenWith(conj.Kids[1:])
				if inst, _ := e.falseInstance(body, ns, as, depth+1); inst != nil && !core.HasFormula(inst) {
					return inst, conj
				}
			}
		}
		return conj, nil
	}
	return nil, nil
}

// PlantLawNotReadThrough says a law that is broken by its name alone, and not where (TestALawIsSaidOnce).
var PlantLawNotReadThrough bool

// PlantModeTakesValue lets a moded parameter take a value, refused only where it is written (TestAModeIsKept).
var PlantModeTakesValue bool

// PlantEntryAnyValue lets a tuple into any host element type, as before (TestAnEntryIsOneValueOfItsHostsType).
var PlantEntryAnyValue bool

// PlantWhereTablesUnmade decides a call's condition over a literal table as it is, which the logic cannot read (emit's
// TestValidUTF8IsRecognizedByItsMonoid).
var PlantWhereTablesUnmade bool

// PlantRangeUnowed owes no range at a definition's parameter, of a run-time value or a closed one (in).
var PlantRangeUnowed bool

// PlantLentNameIsAfter reads a lent buffer's bare name, and a struct's, in a declaration's `ensure` as what the call left (TestALentNameIsWhatItWas).
var PlantLentNameIsAfter bool

// PlantReferenceOwed asks a wrapped host's `where` of a cell's reference, of which nothing is known, as before (TestAnOptionalArgumentBesideACell).
var PlantReferenceOwed bool

// isRange says a type is the integers or a range of them.
func isRange(ty string) bool {
	_, _, ok := core.IntRangeBig(ty)
	return ok || ty == "int" || strings.HasPrefix(ty, "int ")
}

// cutTo is a record's restriction to the labels asked, in its own order; one it has not is left for labels to refuse. A record is a function on its labels, and what holds of a part of it
// holds of the whole, so nothing is owed for the cut. The value itself is not of the smaller set: a claim, `p ∈ Point = record { … }`, a definition's answer and a table's entries are
// of exactly the labels said.
func (e *ev) cutTo(r rec, ls []string, where string) rec {
	out := rec{}
	for i, l := range r.labels {
		if has(ls, l) {
			out.labels, out.vs = append(out.labels, l), append(out.vs, r.vs[i])
		} else {
			e.unasked(r.vs[i], l, where)
		}
	}
	return out
}

// unasked refuses a label a call was not asked for whose value has to be looked at.
func (e *ev) unasked(v Val, l, where string) {
	if e.logic == nil && !PlantCutForgets && len(owes(v)) > 0 {
		e.refuse("%s is given a record with a label it does not ask for, %s, whose value is of a relevant type (spec/errors.md §7) and would be used by nobody: give a record of the labels asked, "+
			"and use %[2]s, or discard it with ignore(…)", where, core.Spell(l))
	}
}

// PlantCutForgets lets a call's argument lose a failure that nobody looked at (TestALargerRecordIsCutWhereItIsGiven).
var PlantCutForgets bool

// PlantRecordGivenWhole gives a call a record with the labels it was not asked for, which refuses it, as before (TestALargerRecordIsCutWhereItIsGiven).
var PlantRecordGivenWhole bool
