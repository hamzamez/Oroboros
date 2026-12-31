package eval

import (
	"fmt"
	"math/big"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/tally"
)

// A NOTATION'S VALUE IS COMPUTED WHILE COMPILING (ADR 0251 item 3): k(args) { w } is k(args, w), a closed term. Where staging
// computes it, it is the value; where it is code (a parse writes buffers, which staging keeps as storage), the code is staged in a
// region of its own and the IR's interpreter runs that region whole, and its value, integers, Booleans and tables of them in the
// value's shape, is the static value spliced where the block stands, so what reads it is staged knowing it. The region's statements
// are dropped. A FAULT IN THE TEXT IS A VALUE TOO: a notation that answers a sum with a success (`Result`, ADR 0040) gives its
// success, and its failure refuses the program, `'err((at, why))` at the file's line and column of the text's byte `at`
// (notationfault-2026-12-20). A region the interpreter cannot run, or a value of another kind, is refused. PlantNotationLeftAsCode leaves the
// value as the region computes it, code (TestANotationIsComputedWhileCompiling).
func (e *ev) notation(t Notation, en *env) Val {
	// A BLOCK OF A CONSTANT HAS ONE VALUE, whoever names the constant: nothing is bound around it, and what its run would do outside it is refused. Its text was read again at each use, 64 times for a
	// table named 64 times, and a game of pictures compiled for 23 seconds (the raylib session's 11, 2026-12-25). The loops that ran are proven where it is used, as if they had run there. PlantBlockReadAgain.
	a, _ := t.X.(App)
	if e.logic != nil {
		// a claim may name a constant that a block gives, `units.Of(S, SPEED)` in a header with `SPEED = unit { m/s }`: its value is one, worked out as the program's is
		if en != nil || a.node == 0 || PlantNoBlockInAClaim {
			e.refuse("a notation's block stands where the program computes a value, not in a claim: give it a name, a constant of the module, and say that name there")
		}
		defer func(was *claimant) { e.logic = was }(e.logic)
		e.logic = nil
	}
	if asksText(a) {
		return e.notationAsking(t, en)
	}
	if en != nil || a.node == 0 || PlantBlockReadAgain {
		return e.notationOf(t, en)
	}
	if k, ok := e.prog.blockOf[a.node]; ok {
		for n := range k.ran {
			e.ranLoop(n)
		}
		return anew(k.v)
	}
	BlocksRead.Inc()
	if e.prog.ran == nil {
		e.prog.ran = map[string]map[int]bool{}
	}
	v, ran, store := e.blockKept(t)
	if v == nil {
		was := e.prog.ran[e.fname]
		e.prog.ran[e.fname] = nil
		v = e.notationOf(t, en)
		ran = e.prog.ran[e.fname]
		e.prog.ran[e.fname] = was
		if store != nil && ofBlock(v) {
			store(v, ran)
		}
	}
	for n := range ran {
		e.ranLoop(n)
	}
	if ofBlock(v) {
		if e.prog.blockOf == nil {
			e.prog.blockOf = map[int]block{}
		}
		e.prog.blockOf[a.node] = block{anew(v), ran}
	}
	return v
}

// block is what a constant's notation gave, and the loops its run ended.
type block struct {
	v   Val
	ran map[int]bool
}

// ofBlock says v is made of numbers, texts, truths and tables of them, which nothing the program does can change.
func ofBlock(v Val) bool {
	switch x := v.(type) {
	case tup:
		return x.rel == nil && !slices.ContainsFunc(x.vs, func(y Val) bool { return !ofBlock(y) })
	case rec:
		return !slices.ContainsFunc(x.vs, func(y Val) bool { return !ofBlock(y) })
	case graph:
		return !PlantTablesBlockReadAgain && !slices.ContainsFunc(x.vs, func(y Val) bool { return !ofBlock(y) })
	case lit, num:
		return true
	}
	return false
}

// anew is v, its tables others of the same entries: a table is one thing wherever it is named (where it is placed is asked of it), and a block read twice gave two. A grammar is a
// record of tables, and was read at each place that names it: six times in one program, two thirds of its compile (grammar-2026-12-26).
func anew(v Val) Val {
	of := func(vs []Val) []Val {
		out := make([]Val, len(vs))
		for i, y := range vs {
			out[i] = anew(y)
		}
		return out
	}
	switch x := v.(type) {
	case tup:
		x.vs = of(x.vs)
		return x
	case rec:
		x.vs = of(x.vs)
		return x
	case graph:
		x.vs = of(x.vs)
		return x
	}
	return v
}

// PlantTablesBlockReadAgain remembers no block whose value holds a table (TestAConstantsBlockIsReadOnce).
var PlantTablesBlockReadAgain bool

// PlantNoBlockInAClaim refuses a constant's block where a claim names the constant, as it was (TestAClaimNamesAUnitWrittenAsABlock).
var PlantNoBlockInAClaim bool

// PlantBlockReadAgain reads a constant's block at each use, as before, and BlocksRead counts the reads (TestAConstantsBlockIsReadOnce).
var PlantBlockReadAgain bool

var BlocksRead tally.N

func (e *ev) notationOf(t Notation, en *env) Val {
	var v Val
	if PlantNotationLeftAsCode {
		return e.eval(t.X, en)
	}
	led := e.prog.led.at()
	v, vals, whole, closed, err := e.runWhole(t.X, en)
	if whole { // staging knew it, with nothing written down
		return e.answered(v, t, func(v Val) Val { return v }, func(Val) {})
	}
	if ab, ok := err.(ir.Abandoned); ok {
		e.refuse("the notation at line %d refuses its text: %s", t.First, ab.Why)
	}
	if f, ok := err.(ir.ClaimFalse); ok { // a claim of its own, in the claim's words
		e.refuse("%s, in the notation at line %d", f.Why, t.First)
	}
	if closed { // it ends in `abandon`, whose words the run has said above, or nowhere
		e.refuse("the notation's application ends nowhere: it crashes or does not return, so it has no value (line %d)", t.First)
	}
	if err != nil {
		e.prog.led.back(led) // what that run was to ask, it did not
		if v, ok := e.byParts(t, en); ok {
			return e.answered(v, t, func(v Val) Val { return v }, func(Val) {})
		}
		e.refuse("the notation at line %d is not computed while compiling: %v (ADR 0251)", t.First, err)
	}
	k := 0
	next := func() ir.Static {
		s := vals[k]
		k++
		return s
	}
	return e.answered(v, t, func(v Val) Val { return e.staticOf(v, next, t.First) }, func(v Val) { k += len(given(v)) })
}

// runWhole stages x in a region of its own and runs it: x's value, with what the run gave for its atoms, or whole where staging knew it with nothing written down. closed is that it ends nowhere.
func (e *ev) runWhole(x Exp, en *env) (v Val, vals []ir.Static, whole, closed bool, err error) {
	defer func(was bool) { e.inRun = was }(e.inRun)
	e.inRun = true
	defer e.onMachine()()
	r := &region{Region: &ir.Region{T: ir.TYield}}
	gone := len(e.log)
	kinds := e.b.Sorts()
	written := 0 // what the application wrote down, before its value's atoms are lifted for the run
	e.within(r, func() {
		v = e.eval(x, en)
		written = len(e.cur.Stmts)
		if !e.cur.closed && !(static(v) && (written == 0 || PlantNotationEffectDropped)) {
			r.Args = e.atoms(given(v))
		}
	})
	e.forget(gone)
	// A VALUE STAGING KNEW, WITH NOTHING WRITTEN DOWN, is the value; a region that holds a statement is run even so, since a
	// statement may be an effect, which the run refuses and dropping it would have lost (shout's print)
	if static(v) && (written == 0 || PlantNotationEffectDropped) {
		return v, nil, true, r.closed, nil
	}
	outside := []*ir.Region{e.cur.Region}
	for _, o := range e.outer {
		outside = append(outside, o.Region)
	}
	var extra []ir.Stmt
	extra = append(extra, e.hoisted...)
	for _, o := range append([]*region{e.cur}, e.outer...) {
		extra = append(extra, o.pending...)
	}
	vals, err = ir.RunRegion(e.tg, e.b, kinds, r.Region, int(e.b.Next()), outside, extra)
	return v, vals, false, r.closed, err
}

// machine is the target that a notation's run is declared by.
//
// A RUN IS THE COMPILER'S AND NOT THE TARGET'S. The interpreter runs the language's operations by their meanings, whatever the target makes of them, and asks a declaration for their sorts alone, which are the same on every
// target. So where the target has no texts, as a graphics card has none, the run is declared by one that has all of the language, Go: the text and its bytes are gone when the value is there. Before, a notation was refused on
// such a target for its own header's `String` (the raylib session's wall 35). PlantRunOnTheTarget.
func (e *ev) machine() *emit.Target {
	if _, texts := e.tg.Types["string"]; texts || PlantRunOnTheTarget {
		return e.tg
	}
	if e.prog.machine == nil {
		tg, err := emit.LoadTargetOf("", "go", e.tg.Dirs, e.tg.LibDirs)
		if err != nil {
			return e.tg
		}
		e.prog.machine = tg
	}
	return e.prog.machine
}

// onMachine stages by the machine until what it answers is called.
func (e *ev) onMachine() func() {
	was, on, asked := e.tg, e.machine(), e.asked
	if on != was {
		e.asked = was
	}
	e.tg = on
	e.b.On(on)
	return func() { e.tg, e.asked = was, asked; e.b.On(was) }
}

// PlantRunOnTheTarget declares a notation's run by the program's own target, as it was (TestANotationIsReadWhereNoTextIs).
var PlantRunOnTheTarget bool

// given are v's atoms but the slots its constructor does not write, which the run has no value of.
func given(v Val) []Val {
	var out []Val
	for _, a := range atoms(v) {
		if _, none := a.(absent); !none {
			out = append(out, a)
		}
	}
	return out
}

// answered is a notation's value: what its text means where it answers a sum with a success, or a refusal at the place the failure
// says; know makes a part of it static, and pass goes over one that is not read, a slot the constructor does not write.
func (e *ev) answered(v Val, t Notation, know func(Val) Val, pass func(Val)) Val {
	tp, ok := v.(tup)
	if !ok || len(tp.vs) == 0 || PlantNotationFaultKept {
		return know(v)
	}
	s := e.prog.Sums[e.tagOf(tp.vs[0])]
	if s == nil || s.Success == "" {
		return know(v)
	}
	n, ok := intOf(know(tp.vs[0]))
	if !ok && asksText(t.X) {
		e.refuse("whether the notation at line %d refuses its text is known only when the program runs, and a text is refused while it is compiled: the text is to say it, and what the program works out is no part of that%s", t.First, e.notRun)
	}
	if !ok || !n.IsInt64() || n.Sign() < 0 || n.Int64() >= int64(len(s.Variants)) {
		e.refuse("the notation at line %d answers a tag of %s that is none of its constructors", t.First, s.Name)
	}
	c := s.Variants[n.Int64()].Name
	var what Val
	for j, x := range tp.vs[1:] {
		if j == s.SlotOf(c) {
			what = know(x)
		} else {
			pass(x)
		}
	}
	if c == s.Success {
		if what == nil {
			e.refuse("the notation at line %d answers %s, which holds no value", t.First, core.ShowName(c))
		}
		return what
	}
	parts := []Val{what}
	if p, ok := what.(tup); ok {
		parts = p.vs
	}
	place, why := "", ""
	for _, p := range parts {
		if at, ok := intOf(p); ok && place == "" && at.IsInt64() {
			place = t.placeOf(at.Int64())
		} else if l, ok := p.(lit); ok && l.t.Kind == core.KStr {
			why += ": " + l.t.Str
		}
	}
	if place != "" {
		e.refuse("the notation's text is refused%s%s", place, why)
	}
	e.refuse("the notation at line %d refuses its text%s", t.First, why)
	return nil
}

// placeOf says where byte at of the block's text is in the file, and what stands there to the line's end.
func (t Notation) placeOf(at int64) string {
	text, ok := t.text()
	if !ok {
		return ""
	}
	return placeIn(text, at, t.First, t.Indent)
}

// placeIn is the same of a block's text by itself, first the line it begins on and indent what was taken from each of its lines.
func placeIn(text string, at int64, first, indent int) string {
	if at < 0 || at > int64(len(text)) {
		return ""
	}
	before := text[:at]
	start := strings.LastIndexByte(before, '\n') + 1
	line, col := first+strings.Count(before, "\n"), utf8.RuneCountInString(before[start:])+1
	if indent >= 0 {
		col += indent
	} else if start == 0 { // a block on one line: its first line alone begins past the opening
		col += ^indent
	}
	there, _, _ := strings.Cut(text[at:], "\n")
	if there = strings.TrimSpace(there); there == "" {
		return fmt.Sprintf(" at line %d, column %d, the line's end", line, col)
	}
	if r := []rune(there); len(r) > 24 {
		there = string(r[:24]) + "…"
	}
	return fmt.Sprintf(" at line %d, column %d, `%s`", line, col, there)
}

// text is the block's, the application's last argument.
func (t Notation) text() (string, bool) {
	a, ok := t.X.(App)
	if !ok || len(a.Args) == 0 {
		return "", false
	}
	l, ok := a.Args[len(a.Args)-1].(Lit)
	if asksText(a) {
		l, ok = a.Args[len(a.Args)-2].(Lit)
	}
	if !ok || l.T.Kind != core.KStr {
		return "", false
	}
	return l.T.Str, true
}

// staticOf is v with each atom the run's value, as a static value of v's shape.
func (e *ev) staticOf(v Val, next func() ir.Static, line int) Val {
	switch x := v.(type) {
	case tup:
		vs := make([]Val, len(x.vs))
		for i, y := range x.vs {
			vs[i] = e.staticOf(y, next, line)
		}
		return x.with(vs)
	case rec:
		vs := make([]Val, len(x.vs))
		for i, y := range x.vs {
			vs[i] = e.staticOf(y, next, line)
		}
		return rec{x.labels, vs}
	case tab:
		// A TABLE OF PRODUCTS is a column a leaf of its element's shape (products.md, flattened by currying): one table from the
		// run each, and each element its leaves put back in the shape
		if x.strided {
			e.refuse("the notation at line %d gives a table a host laid out, which a notation's value is not", line)
		}
		cols, truths := make([][]*big.Int, len(x.cols)), make([]bool, len(x.cols))
		for c := range cols {
			s := next()
			if s.Kind != "table" {
				e.refuse("the notation at line %d gives a table the run did not make", line)
			}
			cols[c], truths[c] = s.Table, s.Truths
		}
		vs := make([]Val, len(cols[0]))
		for i := range vs {
			leaves := make([]Val, len(cols))
			for c := range cols {
				if i >= len(cols[c]) {
					e.refuse("the notation at line %d gives a table whose columns differ in length", line)
				}
				if truths[c] {
					leaves[c] = lit{core.Bool(cols[c][i].Sign() != 0)}
				} else {
					leaves[c] = integerOf(cols[c][i])
				}
			}
			if len(cols) == 1 {
				vs[i] = leaves[0]
			} else {
				vs[i] = with(x.shape, leaves)
			}
		}
		return graph{vs: vs}
	case mapv, mapLit:
		e.refuse("the notation at line %d gives a map, which a notation's value is not yet (ADR 0251)", line)
	}
	if _, none := v.(absent); none {
		return v
	}
	s := next()
	switch s.Kind {
	case "int":
		if set := e.tagOf(v); set != "" { // a tag stays one of its set's
			return e.tagIn(set, integerOf(s.Int))
		}
		return integerOf(s.Int)
	case "text":
		return lit{core.Str(s.Text)}
	case "bool":
		return lit{core.Bool(s.Bool)}
	}
	e.refuse("the notation at line %d gives a table where a value is", line)
	return nil
}

// integerOf is n as a value: a literal in int64, its numeral past it (ADR 0156).
func integerOf(n *big.Int) Val {
	if n.IsInt64() {
		return integer(n.Int64())
	}
	return num{new(big.Int).Set(n)}
}

// PlantNotationFaultKept gives a notation's failure as its value, the program's to read (TestANotationsFaultIsAtItsPlace).
var PlantNotationFaultKept bool

// PlantNotationLeftAsCode leaves a notation's value as the code that computes it.
var PlantNotationLeftAsCode bool

// PlantNotationEffectDropped takes a static value as the notation's whatever its region holds, as first built: a print in it is lost.
var PlantNotationEffectDropped bool
