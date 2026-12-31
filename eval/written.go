package eval

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
)

// Written is the program's expression at A..E - 1 of a notation's text, over the names the text writes that are in scope where it stands (ADR 0304, core/written.go).
type Written struct {
	jump
	First, Indent int
	Text          string
	A, E          Exp
	Names         []string
	Xs            []Exp
}

// written reads that part as J and evaluates it closed over those names, worked out where the notation asks for it. What it says wrong is said at its place in the text.
func (e *ev) written(t Written, en *env) Val {
	at := func(x Exp) int64 {
		n, ok := intOf(e.eval(x, en))
		if !ok || !n.IsInt64() {
			e.refuse("a notation asks for an expression of its text at a place that is not known while compiling: which one it is, and how often the loop round it goes, is for the text to say, and here something the program works out has a part in it%s", e.notRun)
		}
		return n.Int64()
	}
	a, z := at(t.A), at(t.E)
	defer func(was int) { e.ofText = was }(e.ofText)
	e.ofText = 0 // the program's own, staged as anywhere
	if a < 0 || a > z || z > int64(len(t.Text)) {
		e.refuse("a notation asks for the expression at %d..%d - 1 of its text, which has %d bytes", a, z, len(t.Text))
	}
	f, over, err := core.WrittenExpr(t.Text[a:z], t.Names)
	if err != nil {
		why := err.Error()
		if l, rest, ok := strings.Cut(why, ": "); ok && strings.HasPrefix(l, "line ") {
			why = rest
		}
		e.refuse("the notation's text is refused%s: %s", placeIn(t.Text, a, t.First, t.Indent), why)
	}
	// A DEFINITION THAT IS ASKED FOR IN ITS OWN TEXT is recursion (ADR 0014), which no reading of the definitions sees, a text's words being no calls
	if e.writing++; e.writing > 400 {
		e.refuse("the expression `%s` of a notation's text is asked for inside itself: recursion is not in the language (ADR 0014)", strings.TrimSpace(t.Text[a:z]))
	}
	defer func() { e.writing-- }()
	xs := make([]Val, len(over))
	for i, k := range over {
		if _, global := t.Xs[k].(Glob); global {
			e.textAt = placeIn(t.Text, a+int64(max(0, strings.Index(t.Text[a:z], core.ShowName(t.Names[k])))), t.First, t.Indent)
		}
		xs[i] = e.eval(t.Xs[k], en)
		e.textAt = ""
	}
	if len(xs) == 0 {
		return e.eval(e.rd.exp(f.Body()), nil)
	}
	return e.apply(e.eval(e.rd.exp(f), nil), slices.Clip(xs))
}

// asksText is whether an application is of a notation that takes the program's expressions, the last of its arguments.
func asksText(x Exp) bool {
	a, ok := x.(App)
	if !ok || len(a.Args) < 2 {
		return false
	}
	l, ok := a.Args[len(a.Args)-1].(Lam)
	if !ok {
		return false
	}
	_, ok = l.Body.(Written)
	return ok
}

// notationAsking is the block of such a notation. Its value holds the program's, so it is staged where it stands, as a call of any function; and WHAT IN IT DEPENDS ON THE TEXT ALONE IS RUN, as a block that asks for
// nothing is, wherever it stands in the body. A function of the text and of `of` is one of the text that answers one of `of` (Text × Of → V is Text → V^Of), and this finds that first part: a grammar's reading of the
// text, whose rounds and tables nobody wants in the program. What it answers is a sum's success or a refusal, as any notation's, and which of them is the text's to say.
func (e *ev) notationAsking(t Notation, en *env) Val {
	defer func(was int, no string) { e.ofText, e.notRun = was, no }(e.ofText, e.notRun)
	e.ofText, e.notRun = e.ofText+1, ""
	v := e.eval(t.X, en)
	e.ofText--
	if e.cur.closed {
		return v
	}
	return e.answered(v, t, func(v Val) Val { return v }, func(Val) {})
}

// byParts is a block that no run gives whole, staged with the parts of it run that can be: an exact quotient is a value staging knows and a run does not make, `result.'ok(units.of(n ÷ d, …))` of a unit's text.
// It is the block's value where nothing of it is left to the program. PlantBlockByNoParts.
func (e *ev) byParts(t Notation, en *env) (v Val, ok bool) {
	if e.inRun || PlantBlockByNoParts {
		return nil, false
	}
	was := e.ofText
	defer func() { e.ofText = was }()
	e.ofText++
	defer e.onMachine()()
	r := &region{Region: &ir.Region{T: ir.TYield}}
	gone, led := len(e.log), e.prog.led.at()
	e.wasRun = true
	e.within(r, func() { v = e.eval(t.X, en) })
	e.forget(gone)
	left := slices.ContainsFunc(r.Stmts, func(s ir.Stmt) bool { return s.Claim == nil || !s.Claim.Assumed }) // a fact assumed, where one definition's copy ends, is nothing left
	if ok = !r.closed && !left && static(v); !ok {
		e.prog.led.back(led)
	}
	return v, ok
}

// PlantBlockByNoParts refuses it, as before (TestATextIsReadWhileCompiling).
var PlantBlockByNoParts bool

// textAlone is x's value where a notation's body is being staged, all x names is known, and it asks for none of the program's expressions: run whole, and else (it prints, it reads a clock, it answers a function) x is
// staged as any other. PlantTextStaged runs none.
func (e *ev) textAlone(x Exp, en *env) (Val, bool) {
	if e.ofText == 0 || e.inRun || e.logic != nil || e.cur.closed || PlantTextStaged || !e.allKnown(x, 0, en, new(int)) {
		return nil, false
	}
	if e.wasRun { // the block itself, whose run has just failed
		e.wasRun = false
		return nil, false
	}
	led := e.prog.led.at()
	v, vals, whole, closed, err := e.runWhole(x, en)
	if whole && !closed {
		return v, true
	}
	if err != nil || closed || !ofData(v) {
		if err != nil {
			e.notRun = fmt.Sprintf(" (what stands at line %d is not run while compiling: %v)", e.line, err)
		}
		e.prog.led.back(led)
		return nil, false
	}
	k := 0
	return e.staticOf(v, func() ir.Static { k++; return vals[k-1] }, int(e.line)), true
}

// PlantTextStaged stages what a text alone decides as the program's own code (TestATextIsReadWhileCompiling).
var PlantTextStaged bool

// ofData says v is of numbers, texts, truths and tables, which a run gives back.
func ofData(v Val) bool {
	switch x := v.(type) {
	case tup:
		return x.rel == nil && !slices.ContainsFunc(x.vs, func(y Val) bool { return !ofData(y) })
	case rec:
		return !slices.ContainsFunc(x.vs, func(y Val) bool { return !ofData(y) })
	case tab:
		return !x.strided
	case lit, num, dyn, graph, absent:
		return true
	}
	return false
}

// allKnown is whether all that a tree under d binders names is known, a function by what it names in turn, and none of it the program's expressions.
func (e *ev) allKnown(x Exp, d int, en *env, seen *int) bool {
	is := true
	walkExp(x, d, func(x Exp, d int) bool {
		if *seen++; *seen > 4000 {
			is = false
		}
		switch v := x.(type) {
		case Written, Native:
			is = false
		case Var:
			if is && v.D >= d {
				is = e.knownVal(en.at(v.D-d, v.I), seen)
			}
		}
		return is
	})
	return is
}

func (e *ev) knownVal(v Val, seen *int) bool {
	switch x := v.(type) {
	case clo:
		return e.allKnown(x.lam.Body, 1, x.env, seen)
	case tup:
		return !slices.ContainsFunc(x.vs, func(y Val) bool { return !e.knownVal(y, seen) })
	case rec:
		return !slices.ContainsFunc(x.vs, func(y Val) bool { return !e.knownVal(y, seen) })
	case graph:
		return !slices.ContainsFunc(x.vs, func(y Val) bool { return !e.knownVal(y, seen) })
	case lit, num, absent:
		return true
	}
	return false
}

// A LOOP THAT ASKS FOR THE TEXT'S EXPRESSIONS IS RUN WHILE COMPILING, whatever it carries. Which expression a round asks for is told by the text, and so is how many rounds there are; what they come to is the
// program's. So the loop's guards are static and its state need not be (a static control and a dynamic state: Jones, Gomard and Sestoft 1993, §4.9), and its rounds, one after the other, are the code:
//
//	loop k = 0, sum = 0 { k >= n -> sum; else -> again(k + 1, sum + of(from[k], to[k])) }     of `price + tax + tip`:  0 + price + tax + tip
//
// Only a loop that asks is run so: another would be written out as many times as it goes round, which nobody asked for. One whose guard is not static is code, and its asking refused. PlantTextLoopIsCode.
func (e *ev) textLoop(t Loop, en *env, inits []Val, inv *clo) (Val, bool) {
	if PlantTextLoopIsCode || e.logic != nil || !e.saysText(t.Body, en, new(int)) {
		return nil, false
	}
	was, start, before, stmts := e.again, e.snap(), e.store, len(e.cur.over)
	defer func() { e.again = was }()
	outer, state := e.nloc, inits
	fail := func() (Val, bool) {
		e.undo(start)
		e.store, e.cur.over = before, e.cur.over[:stmts]
		return nil, false
	}
	for round := 0; round < 4096; round++ {
		body := &region{Region: &ir.Region{}}
		var xs, cs []exit
		e.within(body, func() {
			e.invariant(inv, state, true, round == 0)
			e.again = func([]Val) {}
			e.tail(t.Body, &env{state, en}, &xs, &cs)
		})
		if len(xs)+len(cs) != 1 || len(body.Pis) > 0 {
			return fail()
		}
		o := append(xs, cs...)[0]
		if o.r != body {
			return fail()
		}
		e.cur.Stmts, e.cur.over = append(e.cur.Stmts, body.Stmts...), append(e.cur.over, body.over...)
		if body.closed {
			e.cur.closed = true
			return absent{}, true
		}
		st := copyStore(e.store)
		for id := 1; id <= outer; id++ {
			if v, ok := o.store[id]; ok {
				st[id] = v
			}
		}
		on := e.reachedPast(o, outer)
		if len(on) > 0 && len(xs) == 0 {
			return fail()
		}
		if e.store = st; len(on) == 0 {
			e.nloc = outer
		}
		for id := range on {
			e.store[id] = o.store[id]
		}
		if len(xs) == 1 {
			e.ranLoop(t.node)
			return o.val, true
		}
		next, ok := o.val.(tup)
		if !ok {
			return fail()
		}
		state = next.vs
	}
	return fail()
}

// PlantTextLoopIsCode leaves it as code, as before: the sum above is refused (TestALoopOverTheTextIsRun).
var PlantTextLoopIsCode bool

// saysText is whether a tree, under one binder, names what gives the program's expressions, itself or by a function it names.
func (e *ev) saysText(x Exp, en *env, seen *int) bool {
	asks := false
	walkExp(x, 1, func(x Exp, d int) bool {
		if *seen++; asks || *seen > 4000 {
			return false
		}
		if _, is := x.(Written); is {
			asks = true
		}
		if v, is := x.(Var); is && v.D >= d {
			if c, is := en.at(v.D-d, v.I).(clo); is && c.env != nil {
				asks = asks || e.saysText(c.lam.Body, c.env, seen)
			}
		}
		return !asks
	})
	return asks
}
