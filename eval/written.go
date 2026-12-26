package eval

import (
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

// written reads that part as J and evaluates it closed over those names: an argument of the notation's meaning, worked out where the meaning asks for it. What it says wrong is said at its place in the text.
func (e *ev) written(t Written, en *env) Val {
	at := func(x Exp) int64 {
		n, ok := intOf(e.eval(x, en))
		if !ok || !n.IsInt64() {
			e.refuse("a notation's meaning asks for an expression of its text at a place that is not known while compiling: which one it is, and how often the loop round it goes, is for the text to say, and here something the program works out has a part in it")
		}
		return n.Int64()
	}
	a, z := at(t.A), at(t.E)
	if a < 0 || a > z || z > int64(len(t.Text)) {
		e.refuse("a notation's meaning asks for the expression at %d..%d - 1 of its text, which has %d bytes", a, z, len(t.Text))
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

// A LOOP THAT ASKS FOR THE TEXT'S EXPRESSIONS IS RUN WHILE COMPILING, whatever it carries. Which expression a round asks for is told by the text, and so is how many rounds there are; what they come to is the
// program's. So the loop's guards are static and its state need not be (a static control and a dynamic state: Jones, Gomard and Sestoft 1993, §4.9), and its rounds, one after the other, are the code:
//
//	loop k = 0, sum = 0 { k >= n -> sum; else -> again(k + 1, sum + of(from[k], to[k])) }     of `price + tax + tip`:  0 + price + tax + tip
//
// Only a loop that asks is run so: another would be written out as many times as it goes round, which nobody asked for. One whose guard is not static is code, and its asking refused. PlantTextLoopIsCode.
func (e *ev) textLoop(t Loop, en *env, inits []Val, inv *clo) (Val, bool) {
	if PlantTextLoopIsCode || e.logic != nil || !e.asksText(t.Body, en, new(int)) {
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
		e.store, e.nloc = st, outer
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

// asksText is whether a tree, under one binder, names what gives the program's expressions, itself or by a function it names.
func (e *ev) asksText(x Exp, en *env, seen *int) bool {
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
				asks = asks || e.asksText(c.lam.Body, c.env, seen)
			}
		}
		return !asks
	})
	return asks
}
