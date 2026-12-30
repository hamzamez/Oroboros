package eval

import (
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A SET WITH A CONDITION, GIVEN TO A DEFINITION OVER SETS (ADR 0319, core/oversets.go). `largest(0..len(jobs) - 1, t)` is given a base, 0.., and x ↦ x <= len(jobs) - 1, and calls largest's second one, largest#where(0.., φ, t).
// While the program is compiled the set is the two together (suchThat); nothing carries it to the run (ADR 0213), its base being static and its condition a function.

// argOrSet is what a call is given for a parameter that may be a set: a set with a condition is one here, where in another place of a computation it is refused.
func (e *ev) argOrSet(x Exp, en *env) Val {
	if !writesSet(x) || e.logic != nil || core.PlantConditionedSetRefused {
		return e.eval(x, en)
	}
	a := x.(App)
	if a.F.(Glob).Name == core.SuchName {
		return suchThat{e.argOrSet(a.Args[0], en), e.eval(a.Args[1], en)}
	}
	return e.rangeOver(e.eval(a.Args[0], en), e.eval(a.Args[1], en))
}

// writesSet is whether an argument is { x ∈ B : φ } or lo..hi as written.
func writesSet(x Exp) bool {
	a, ok := x.(App)
	if !ok || len(a.Args) != 2 {
		return false
	}
	g, ok := a.F.(Glob)
	return ok && (g.Name == core.SuchName || g.Name == "..")
}

// rangeOver is lo..hi, an end of which may be known to the run alone: {x ∈ B : lo <= x && x <= hi}, B the range between the ends that are known now, and the condition of the others.
func (e *ev) rangeOver(lo, hi Val) Val {
	end := func(v Val, open string) (string, bool) {
		if openEnd(v) {
			return open, true
		}
		n, ok := intOf(e.read(v))
		if !ok {
			return open, false
		}
		return n.String(), true
	}
	l, ok1 := end(lo, "-inf")
	h, ok2 := end(hi, "+inf")
	if ok1 && ok2 {
		if e.logic != nil {
			return set{"int " + l + " " + h}
		}
		return e.rangeSet([]Val{lo, hi})
	}
	base := set{"int " + l + " " + h}
	if l == "-inf" && h == "+inf" {
		base = set{"int"}
	}
	switch {
	case ok1:
		return suchThat{base, e.condOf(atMost, hi)}
	case ok2 && !PlantLowerEndLost:
		return suchThat{base, e.condOf(atLeast, lo)}
	case ok2:
		return base
	}
	return suchThat{base, e.condOf(between, lo, hi)}
}

// PlantLowerEndLost forgets that a set begins at what only the run knows (TestASetWithAConditionIsGivenToACall).
var PlantLowerEndLost bool

// The conditions of a range, of a set cut twice, and of a set with none.
var (
	atMost  = oneOf([]string{"hi"}, core.App(core.Name("<="), core.Name("x"), core.Name("hi")))
	atLeast = oneOf([]string{"lo"}, core.App(core.Name("<="), core.Name("lo"), core.Name("x")))
	between = oneOf([]string{"lo", "hi"}, both(core.App(core.Name("<="), core.Name("lo"), core.Name("x")), core.App(core.Name("<="), core.Name("x"), core.Name("hi"))))
	inBoth  = oneOf([]string{"p", "q"}, both(core.App(core.Name("p"), core.Name("x")), core.App(core.Name("q"), core.Name("x"))))
	inEvery = core.Fn([]string{"x"}, core.Bool(true))
)

func oneOf(names []string, phi *core.Term) *core.Term {
	return core.Fn(names, core.Fn([]string{"x"}, phi))
}

func both(a, b *core.Term) *core.Term { return core.App(core.Name("if"), a, b, core.Bool(false)) }

func (e *ev) condOf(t *core.Term, vs ...Val) Val { return e.apply(e.eval(e.rd.exp(t), nil), vs) }

// conditioned is a set's base, by its text, and its condition, nil where it has none.
func (e *ev) conditioned(v Val) (base string, phi Val, ok bool) {
	if t, is := v.(tup); is && e.logic != nil && len(t.vs) == 2 { // a range in a formula
		v = e.rangeOver(t.vs[0], t.vs[1])
	}
	if s, is := v.(suchThat); is {
		base, inner, ok := e.conditioned(s.base)
		if !ok || inner == nil {
			return base, s.phi, ok
		}
		return base, e.condOf(inBoth, inner, s.phi), true
	}
	base, ok = e.asSet(v)
	return base, nil, ok
}

// secondOf is the definition a call of the family f is of, where one of the sets it is given has a condition, and where that one's sets are: f's second one, with each set's condition behind it.
//
// OF THE LOGIC, the one at the base serves where it asks nothing of its set (asksOf). A function of the logic then answers of an element what it answers of it in any set that has it, so `count` of a table's numbers is one
// function, whoever counts. And a theorem at the base is a theorem, which says it of more: it is used there where its `where` asks nothing of the set, for that would be asked of the base, and what is known is of the elements
// with the condition.
func (e *ev) secondOf(f string, at []int) (string, []int, bool) {
	if e.prog.logicKind(f) != "" && !e.overSets(f, at) && !e.asksOf(f) {
		return f, at, false
	}
	n := core.WithCondition(f)
	if e.p.Defs[n] == nil || e.p.Sigs[n] == nil {
		e.refuse("%s is given a set with a condition, which is not built for it: it goes by the cases of its set, says in its body that a value is in it, or is a function of the logic that calls itself and asks of its whole set (ADR 0319)", core.ShowName(f))
	}
	to := e.prog.familyAt(n)
	if len(to) != len(at) {
		e.refuse("%s is given a set with a condition, which is not built of its header (ADR 0319)", core.ShowName(f))
	}
	return n, to, true
}

// overSets is whether a function that f is given is over one of its sets.
func (e *ev) overSets(f string, at []int) bool {
	sig := e.p.Sigs[f]
	for _, p := range sig.Params {
		if p.Arrow == nil {
			continue
		}
		doms, res, _ := core.ArrowParts(p.Arrow)
		for _, d := range append(append([]*core.Term(nil), doms...), res) {
			for _, n := range emit.TypeNames(core.TypeTerm(d)) {
				if slices.ContainsFunc(at, func(i int) bool { return sig.Params[i].Name == n }) {
					return true
				}
			}
		}
	}
	return false
}

// asksOf is whether what a function of the logic answers, or a theorem's `where`, may turn on which set it is given: it names it otherwise than to give it to a function of the logic which does not ask either. A set asked of
// while that is being found is not, as a function that calls itself is found by the rest of its body.
func (e *ev) asksOf(f string) bool {
	if v, ok := e.prog.asksSet[f]; ok {
		return v
	}
	if e.prog.asksSet == nil {
		e.prog.asksSet = map[string]bool{}
	}
	e.prog.asksSet[f] = false
	sig := e.p.Sigs[f]
	in := sig.Written
	if e.prog.logicKind(f) == "spec" {
		in = e.p.Defs[f].Body()
	}
	sets := map[string]bool{}
	for _, i := range e.prog.familyAt(f) {
		sets[sig.Params[i].Name] = true
	}
	asks := false
	var walk func(t *core.Term)
	walk = func(t *core.Term) {
		if t == nil || asks {
			return
		}
		if t.Kind == core.KFn {
			walk(t.Body())
			return
		}
		if (t.Kind == core.KName || t.Kind == core.KStr) && slices.ContainsFunc(append(emit.TypeNames(t.Str), t.Name), func(n string) bool { return sets[n] }) {
			asks = true
			return
		}
		var skip []int
		if t.Kind == core.KApp && t.Kids[0].Kind == core.KName && e.prog.logicKind(t.Kids[0].Name) == "spec" {
			if g := t.Kids[0].Name; !e.asksOf(g) {
				skip = e.prog.familyAt(g)
			}
		}
		for i, k := range t.Kids {
			if !slices.Contains(skip, i-1) || k.Kind != core.KName {
				walk(k)
			}
		}
	}
	walk(in)
	asks = asks && !PlantAskedOfNoSet
	e.prog.asksSet[f] = asks
	return asks
}

// PlantAskedOfNoSet takes every function of the logic for one that asks nothing of its set (TestASetWithAConditionIsGivenToACall).
var PlantAskedOfNoSet bool

// byConsequence is n, a member of f's second one, or in its place the definition with n's header whose body is a call of f at the base: `{ sort.by(Nat, t, c) }` under the header that has the conditions.
//
// THE RULE OF CONSEQUENCE (Hoare 1969). What a header asks and says at the base may ask no more and say as much as the header with the conditions: sort.by says that each of its answer's elements is one of the table's, so where
// the table's are in the set, the answer's are. Then the one at the base is the one that is called: it is proven once, whatever the condition, no second code of it is made, and what is proven here is of two headers and of no
// body. Where the first says too little, as `first(S, t) (r ∈ S) { t[0] }` does, whose header does not say which element r is, the second one stands, with its own proof.
//
// Not where f is given a function over the set, which is a function of the elements with the condition and not of the base's; nor where a parameter is lent.
func (e *ev) byConsequence(f string, at []int, sets []string, n string) string {
	if e.prog.logicKind(f) != "" || e.overSets(f, at) {
		return n
	}
	w := core.ByConsequence(n)
	if by, known := e.prog.consequence[w]; known {
		if by {
			return w
		}
		return n
	}
	if e.prog.consequence == nil {
		e.prog.consequence = map[string]bool{}
	}
	e.prog.consequence[w] = false
	freely := e.prog.provenFreely(n) // then the first one is of any set, and what it does at the base is what it does there
	def, sig := e.p.Defs[n], *e.p.Sigs[n]
	if lent := e.modes(n, e.global(n)); lent != nil {
		for i := range def.Params {
			if lent(i) {
				return n
			}
		}
	}
	base := core.AtSets(f, sets)
	there := e.p.Defs[base] != nil
	call := []*core.Term{core.Name(e.makeMember(f, at, sets))}
	for _, q := range def.Params {
		if !strings.HasSuffix(q, core.ConditionOf("")) {
			call = append(call, core.Name(q))
		}
	}
	e.p.Defs[w], e.p.Sigs[w] = core.Fn(def.Params, core.App(call[0], call[1:]...)), &sig
	if freely {
		if e.prog.claimed[w] = proven; e.prog.wholes == nil {
			e.prog.wholes = map[string]bool{}
		}
		if e.prog.wholes[w] = true; e.prog.led != nil {
			e.prog.led.stored[w] = true
		}
	} else if !e.prog.followsFrom(w) {
		delete(e.p.Defs, w)
		delete(e.p.Sigs, w)
		// AND THE ONE AT THE BASE IS NOBODY'S where it was made for this question alone. Left among the program's, its claims were asked by the proof that failed, and by nobody where that answer is stored: a right program was refused at its second compile.
		if !there && !PlantBaseMemberLeft {
			delete(e.p.Defs, base)
			delete(e.p.Sigs, base)
			delete(e.p.Written, base)
			delete(e.prog.madeAt, base)
		}
		return n
	}
	e.prog.consequence[w] = true
	return w
}

// followsFrom proves the definition w whole, a call under a header; refused or not proven, it is no definition of the program's.
func (p *Program) followsFrom(w string) (is bool) {
	defer func() {
		if x := recover(); x != nil {
			if _, ok := x.(refusal); !ok {
				panic(x)
			}
			is = false
		}
	}()
	defer p.arrows(w)()
	defer p.led.apart()()
	defer p.proves(w)()
	if is = PlantConsequenceUnasked || p.theorem(w, p.reads(w), func() bool { return p.proveWhole(w) }); is {
		if p.wholes == nil {
			p.wholes = map[string]bool{}
		}
		p.claimed[w], p.wholes[w] = proven, true
	}
	return is
}

// PlantBaseMemberLeft leaves among the program's definitions the one at the base that nothing calls, as before (TestAProgramIsTheSameTheSecondTime).
var PlantBaseMemberLeft bool

// PlantConsequenceUnasked takes the one at the base for the second one without asking whether it says as much (TestASetWithAConditionIsGivenToACall).
var PlantConsequenceUnasked bool
