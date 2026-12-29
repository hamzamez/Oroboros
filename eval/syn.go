// Package eval is staging: the evaluator of the language (docs/spec/eval.md, ADR 0203). What a program knows is a value of the compiler and
// what it does not know is a value of the IR, made by the statement that computes it, in the order the program runs.
package eval

import (
	"slices"
	"strings"
	"sync/atomic"

	"github.com/hamzamez/oroboros/core"
)

// Exp is a tree of the language whose names are resolved and whose variables are places in their environment.
type Exp interface {
	jumps() bool
	at() int32
}

// jump says whether a tree holds a back edge of the loop around it, and the source line of the term it was read from (0 where
// none): the line an attribute every node carries (set-aside-2026-12-10 §2), which a refusal says.
type jump struct {
	back bool
	line int32
}

func (j jump) jumps() bool { return j.back }
func (j jump) at() int32   { return j.line }

type (
	// Lit is a constant.
	Lit struct {
		jump
		T *core.Term
	}
	// Var is the I-th name the D-th binder out binds.
	Var struct {
		jump
		D, I int
	}
	// Glob is a definition, a primitive of the target, or a set.
	Glob struct {
		jump
		Name string
	}
	Lam struct {
		jump
		id     int
		Params []string
		Body   Exp
		marks  span   // the claims written in it
		again  []bool // of each parameter, whether it is used more than once
	}
	// Tuple is a product, its components under one binder (core's #k).
	Tuple struct {
		jump
		Xs  []Exp
		rel bool // a relevant variant's (ADR 0043)
	}
	App struct {
		jump
		F    Exp
		Args []Exp
		node int // the application in the program's text, one for all its instances (factor.go)
	}
	If struct {
		jump
		C, A, B Exp
		inA     span // the claims written in each arm
		inB     span
	}
	// Loop's Body is under its variables.
	Loop struct {
		jump
		Params []string
		Inits  []Exp
		Body   Exp
		node   int // the loop in the program's text, one for all its instances (5(c): a proof counted once a definition)
	}
	Again struct {
		jump
		Args []Exp
	}
	Rec struct {
		jump
		Labels []string
		Xs     []Exp
	}
	Get struct {
		jump
		L string
		X Exp
	}
	With struct {
		jump
		L    string
		X, V Exp
	}
	// Cell is a state binder, Body under it: a cell, a buffer or a map; Cap is a map's capacity where its claim names it.
	Cell struct {
		jump
		Init, Body Exp
		Name       string // the binder's, for a message
	}
	// Borrow is a definition's body under the places its caller lends.
	Borrow struct {
		jump
		Xs   []Exp
		Body Exp
	}
	// Build is a fresh buffer or map, Body under it.
	Build struct {
		jump
		N, Body Exp
		Map     bool
		id      int
	}
	// Adopt is a buffer begun with a table's contents, Body under it.
	Adopt struct {
		jump
		X, Body Exp
	}
	Assign struct {
		jump
		P, X Exp
		// Said is the place as the statement wrote it, for a refusal (the book's finding 313): the syntax's variables have no names
		Said string
		node int // the store in the program's text
	}
	// Native is a value the evaluator computes by F, standing in a tree it writes itself (runclaim.go)
	Native struct {
		jump
		F func(*ev, *env) Val
	}
	Ignore struct {
		jump
		X Exp
	}
	// Require is the claim that X is in a set, Where that a condition holds, and Claim a binder's whose set is a term.
	Require struct {
		jump
		Def, Name, Set string
		X              Exp
		No             int64 // its claim's number (core/claimno.go)
	}
	Where struct {
		jump
		Def  string
		Cond Exp
		Body Exp
		Src  *core.Term // the condition as written, its names the program's: what a refusal says it is
		No   int64
	}
	Claim struct {
		jump
		Name string
		Set  Exp
		X    Exp
		Src  *core.Term // the set as written, for a message
		No   int64
	}
	// The is a claim already proven or believed: X's value is in Set.
	The struct {
		jump
		Set Exp
		X   Exp
		No  int64
	}
	// Notation is a notation's application (ADR 0251): X the definition applied to its arguments and the block's text, First the
	// block's first line and Indent the columns removed from each of its lines, for a fault the notation finds in its text
	Notation struct {
		jump
		X             Exp
		First, Indent int
		src           *core.Term // the application as written, which a value kept of it is of (blockkept.go)
	}
	Round struct {
		jump
		Set, Mode string
		X         Exp
		Scoped    bool
	}
	// MapLit is a map given by its rows, each a key and a value.
	MapLit struct {
		jump
		Rows [][2]Exp
	}
	Segment struct {
		jump
		B, Lo, Hi Exp
	}
	// Zero is zero(T), the language's where no definition has the name (Call, that definition's).
	Zero struct {
		jump
		Set  string
		Call Exp
	}
	Spread struct {
		jump
		X Exp
	}
	Out struct {
		jump
		Set string
		No  int64
	}
)

// span is a part of the reader's claims, those met between two moments of its reading.
type span struct{ from, to int32 }

// marked is a claim's number met, its place among those the reader has read.
func (r *reader) marked(no int64) int64 {
	if no != 0 {
		r.marks = append(r.marks, no)
	}
	return no
}

func (r *reader) here() int32 { return int32(len(r.marks)) }

// reader reads a core term as a tree.
type reader struct {
	memo  map[*core.Term]Exp
	n     int
	scope [][]string   // the binders' names the term being read is inside, innermost last: what a message names a variable by
	fns   []*core.Term // the λ terms those binders are, innermost last: a binder's scope is its body
	uses  [][]int      // of each, how often each of its names has been read, and used, of the last one read
	used  []int
	many  []bool        // of each, whether its body is run more than once: a function not applied where it stands, a loop's round
	once  *core.Term    // the function about to be applied where it stands
	under *under        // the same names as a list, which a λ keeps
	lams  map[int]lamAt // each λ's term and what it is under, by its id, for a message to quote it as written (written)
	line  int32         // the line being read: the nearest enclosing term's that has one
	marks []int64       // the numbers of the claims read, in the order they are met (ledger.go)
	fnsAt []fnAt        // the functions a claim is written in, but one applied where it stands, which is a binding
}

// fnAt is a function that holds claims.
type fnAt struct {
	id int
	span
}

// under is a scope's names as a list, innermost first, one cell for each binder however many λs are under it.
type under struct {
	ps []string
	up *under
}

// lamAt is a λ where it was read. ITS NAMED COPY IS MADE WHERE A MESSAGE ASKS: made of each λ as it was read, a block's rest being a λ under each of its bindings, a function of n statements was copied n times over,
// and one of 1,600 took 1.5 GB (bigcompile-2026-12-22).
type lamAt struct {
	t     *core.Term
	under *under
}

// written is the λ id as the program wrote it, nil where none was read.
func (r *reader) written(id int) *core.Term {
	l, ok := r.lams[id]
	if !ok {
		return nil
	}
	var scope [][]string
	for b := l.under; b != nil; b = b.up {
		scope = append(scope, b.ps)
	}
	slices.Reverse(scope)
	return (&reader{scope: scope}).named(l.t, 0)
}

// in reads under a binder of the names ps.
func (r *reader) in(fn *core.Term, many bool, f func() Exp) Exp {
	r.scope, r.fns, r.under = append(r.scope, fn.Params), append(r.fns, fn), &under{fn.Params, r.under}
	r.uses, r.many = append(r.uses, make([]int, len(fn.Params))), append(r.many, many)
	defer func() {
		r.scope, r.fns, r.under = r.scope[:len(r.scope)-1], r.fns[:len(r.fns)-1], r.under.up
		r.used, r.uses, r.many = r.uses[len(r.uses)-1], r.uses[:len(r.uses)-1], r.many[:len(r.many)-1]
	}()
	return f()
}

// usesOf counts the uses in t, d binders inside where the reader stands, of the names bound there: a term met again is read once, and is used where it stands.
func (r *reader) usesOf(t *core.Term, d int) {
	if t == nil {
		return
	}
	switch t.Kind {
	case core.KBound:
		r.use(t.Depth-d, t.Index)
	case core.KFn:
		r.usesOf(t.Closed(), d+1)
	default:
		for _, k := range t.Kids {
			r.usesOf(k, d)
		}
	}
}

func (r *reader) use(d, i int) {
	at := len(r.uses) - 1 - d
	if d < 0 || at < 0 || i >= len(r.uses[at]) {
		return
	}
	r.uses[at][i]++
	for _, m := range r.many[at+1:] { // read each time what stands between is run
		if m {
			r.uses[at][i]++
		}
	}
}

// named is t with each variable bound outside it by its binder's name, for a message (`lo..hi - 1`, not `#0.0..#0.1 - 1`).
func (r *reader) named(t *core.Term, inner int) *core.Term {
	switch t.Kind {
	case core.KBound:
		if d := t.Depth - inner; d >= 0 && d < len(r.scope) {
			if ps := r.scope[len(r.scope)-1-d]; t.Index < len(ps) {
				return core.Name(ps[t.Index])
			}
		}
	case core.KApp:
		kids := make([]*core.Term, len(t.Kids))
		for i, k := range t.Kids {
			kids[i] = r.named(k, inner)
		}
		return core.App(kids[0], kids[1:]...)
	case core.KFn: // a quantifier's body, `∀ j ∈ … : a(j) <= m`: opened by its own parameters, for showing only
		if len(t.Kids) == 1 {
			r.scope = append(r.scope, t.Params)
			b := r.named(t.Kids[0], inner)
			r.scope = r.scope[:len(r.scope)-1]
			return &core.Term{Kind: core.KFn, Params: t.Params, Kids: []*core.Term{b}}
		}
	}
	return t
}

// opened is a term named, a λ's body by its own parameters: a loop's invariant is a function of the loop's variables.
func (r *reader) opened(t *core.Term) *core.Term {
	if t.Kind == core.KFn && len(t.Kids) == 1 {
		r.scope = append(r.scope, t.Params)
		defer func() { r.scope = r.scope[:len(r.scope)-1] }()
		return r.named(t.Kids[0], 0)
	}
	return r.named(t, 0)
}

// id is a node of a program's text, unique in the process: a target's term and a theory are read by readers of their own, and
// their nodes must never be a program's (5(c) counts by node, and factoring keeps by it).
func (r *reader) id() int { r.n++; return int(nodeSeq.Add(1)) }

var nodeSeq atomic.Int64

// any is the jump of a node over xs, at the line being read.
func (r *reader) any(xs ...Exp) jump {
	j := jump{line: r.line}
	for _, x := range xs {
		if x != nil && x.jumps() {
			j.back = true
		}
	}
	return j
}

// at is a node's jump with no back edge of its own, at the line being read.
func (r *reader) at(back bool) jump { return jump{back, r.line} }

func (r *reader) all(ts []*core.Term) ([]Exp, jump) {
	out := make([]Exp, len(ts))
	j := r.at(false)
	for i, t := range ts {
		out[i] = r.exp(t)
		j.back = j.back || out[i].jumps()
	}
	return out, j
}

func (r *reader) exp(t *core.Term) Exp {
	if x, ok := r.memo[t]; ok {
		r.usesOf(t, 0)
		return x
	}
	// the line being read is the nearest enclosing term's that has one: D's attribute, read into every node made here
	saved := r.line
	if t.Line != 0 && !PlantLineUnread {
		r.line = t.Line
	}
	x := r.read(t)
	r.line = saved
	r.memo[t] = x
	return x
}

func head(t *core.Term) string {
	if t.Kind == core.KApp && len(t.Kids) > 0 && t.Kids[0].Kind == core.KName {
		return t.Kids[0].Name
	}
	return ""
}

func tupleParts(t *core.Term) ([]*core.Term, bool) {
	if t.Kind != core.KFn || len(t.Params) != 1 || !core.IsTupleBinder(t.Params[0]) {
		return nil, false
	}
	b := t.Closed()
	if b.Kind == core.KApp && len(b.Kids) > 0 && b.Kids[0].Kind == core.KBound && b.Kids[0].Depth == 0 && b.Kids[0].Index == 0 {
		return b.Kids[1:], true
	}
	return nil, false
}

// binderName is the name a body binds first, for a message.
func binderName(t *core.Term) string {
	if t.Kind == core.KFn && len(t.Params) > 0 && !strings.HasPrefix(t.Params[0], "#") {
		return t.Params[0]
	}
	return ""
}

func setText(t *core.Term) string {
	if t.Kind == core.KStr {
		return t.Str
	}
	if s := core.TypeTerm(t); s != "" {
		return s
	}
	return ""
}

func (r *reader) read(t *core.Term) Exp {
	switch t.Kind {
	case core.KInt, core.KDec, core.KStr, core.KBool:
		return Lit{jump: r.at(false), T: t}
	case core.KBound:
		r.use(t.Depth, t.Index)
		return Var{jump: r.at(false), D: t.Depth, I: t.Index}
	case core.KName:
		return Glob{jump: r.at(false), Name: t.Name}
	case core.KFn:
		if parts, ok := tupleParts(t); ok {
			var xs []Exp
			var j jump
			r.in(t, false, func() Exp { xs, j = r.all(parts); return nil })
			return Tuple{j, xs, core.IsRelevantBinder(t.Params[0])}
		}
		id := r.id()
		if r.lams == nil {
			r.lams = map[int]lamAt{}
		}
		r.lams[id] = lamAt{t, r.under}
		l := Lam{jump: r.at(false), id: id, Params: t.Params, marks: span{from: r.here()}}
		l.Body = r.in(t, r.once != t, func() Exp { return r.exp(t.Closed()) })
		for _, n := range r.used {
			l.again = append(l.again, n > 1)
		}
		if l.marks.to = r.here(); l.marks.to > l.marks.from {
			r.fnsAt = append(r.fnsAt, fnAt{id, l.marks})
		}
		return l
	}
	if len(t.Kids) == 0 {
		return Tuple{jump: r.at(false)}
	}
	args := t.Kids[1:]
	body := func(i int) (Exp, bool) {
		if i < len(args) && args[i].Kind == core.KFn && len(args[i].Params) >= 1 {
			return r.in(args[i], false, func() Exp { return r.exp(args[i].Closed()) }), true
		}
		return nil, false
	}
	h := head(t)
	switch h {
	case "if":
		if len(args) == 3 {
			c := r.exp(args[0])
			n0 := r.here()
			a := r.exp(args[1])
			n1 := r.here()
			b := r.exp(args[2])
			return If{r.any(c, a, b), c, a, b, span{n0, n1}, span{n1, r.here()}}
		}
	case "loop":
		if len(args) >= 1 && args[0].Kind == core.KFn {
			in, j := r.all(args[1:])
			return Loop{j, args[0].Params, in, r.in(args[0], true, func() Exp { return r.exp(args[0].Closed()) }), r.id()}
		}
	case "again":
		xs, _ := r.all(args)
		return Again{r.at(true), xs}
	case core.RecName:
		xs, j := r.all(args[1:])
		return Rec{j, strings.Fields(args[0].Str), xs}
	case core.GetName:
		x := r.exp(args[1])
		return Get{r.any(x), args[0].Str, x}
	case core.WithName:
		x, v := r.exp(args[1]), r.exp(args[2])
		return With{r.any(x, v), args[0].Str, x, v}
	case core.CellName, core.PlaceName, core.MapPlaceName:
		if b, ok := body(1); ok {
			x := r.exp(args[0])
			return Cell{r.any(x, b), x, b, binderName(args[1])}
		}
	case core.BorrowName:
		xs, _ := r.all(args[:len(args)-1])
		b, _ := body(len(args) - 1)
		return Borrow{r.any(b), xs, b}
	case core.BuildName, "build-map":
		if b, ok := body(1); ok {
			n := r.exp(args[0])
			return Build{r.any(n, b), n, b, h == "build-map", r.id()}
		}
	case core.AdoptName:
		if b, ok := body(1); ok {
			x := r.exp(args[0])
			return Adopt{r.any(x, b), x, b}
		}
	case "set":
		if len(args) == 2 {
			p, x := r.exp(args[0]), r.exp(args[1])
			return Assign{r.any(x), p, x, core.ShowTerm(args[0]), r.id()}
		}
	case core.RemoveName: // m := m[k ↦ ⊥]: the map is lent, so the value is the next of the same `var`
		if len(args) == 2 && args[0].Kind == core.KBound {
			m, k := r.exp(args[0]), r.exp(args[1])
			x := App{r.any(k), Glob{jump: r.at(false), Name: core.RemovedName}, []Exp{r.exp(args[0]), k}, r.id()}
			return Assign{r.any(x), m, x, core.ShowTerm(args[0]), r.id()}
		}
	case core.IgnoreName:
		x := r.exp(args[0])
		return Ignore{r.any(x), x}
	case core.RequireName:
		if len(args) == 4 {
			x := r.exp(args[3])
			return Require{r.any(x), args[0].Str, args[1].Str, args[2].Str, x, r.marked(args[0].Int)}
		}
	case core.RequireWhereName:
		if len(args) == 3 {
			b := r.exp(args[2])
			return Where{r.any(b), args[0].Str, r.exp(args[1]), b, r.opened(args[1]), r.marked(args[0].Int)}
		}
	case core.ClaimName:
		if len(args) >= 3 {
			x := r.exp(args[2])
			return Claim{r.any(x), args[0].Str, r.exp(args[1]), x, r.named(args[1], 0), r.marked(args[0].Int)}
		}
	case core.AscribeName:
		if len(args) == 2 {
			x := r.exp(args[1])
			return The{r.any(x), r.exp(args[0]), x, r.marked(t.Kids[0].Int)}
		}
	case core.NotationName:
		if len(args) == 3 {
			x := r.exp(args[2])
			return Notation{r.any(x), x, int(args[0].Int), int(args[1].Int), args[2]}
		}
	case core.WrittenName:
		if w, ok := core.WrittenOf(t); ok {
			out := Written{r.at(false), w.First, w.Indent, w.Text, r.exp(w.A), r.exp(w.E), w.Names, nil}
			for _, x := range w.Values {
				out.Xs = append(out.Xs, r.exp(x))
			}
			return out
		}
	case core.RoundName:
		if len(args) >= 3 {
			x := r.exp(args[1])
			return Round{r.any(x), setText(args[0]), args[2].Str, x, len(args) == 4}
		}
	case "map":
		m := MapLit{jump: r.at(false)}
		for _, a := range args {
			if a.Kind == core.KApp && len(a.Kids) == 2 {
				m.Rows = append(m.Rows, [2]Exp{r.exp(a.Kids[0]), r.exp(a.Kids[1])})
			}
		}
		return m
	case core.SegmentName:
		if len(args) == 3 {
			return Segment{r.at(false), r.exp(args[0]), r.exp(args[1]), r.exp(args[2])}
		}
	case core.ZeroName:
		if len(args) == 1 {
			return Zero{r.at(false), core.TypeName(args[0]), App{r.at(false), Glob{jump: r.at(false), Name: core.ZeroName}, []Exp{r.exp(args[0])}, r.id()}}
		}
	case core.SetOfName:
		if len(args) == 1 {
			return Glob{jump: r.at(false), Name: core.SetMark + setText(args[0])}
		}
	case core.SpreadName:
		if len(args) == 1 {
			return Spread{r.at(false), r.exp(args[0])}
		}
	}
	if core.IsOut(h) && len(args) == 1 {
		return Out{r.at(false), setText(args[0]), r.marked(t.Kids[0].Int)}
	}
	r.once = t.Kids[0]
	f := r.exp(t.Kids[0])
	if l, ok := f.(Lam); ok && len(r.fnsAt) > 0 && r.fnsAt[len(r.fnsAt)-1].id == l.id {
		r.fnsAt = r.fnsAt[:len(r.fnsAt)-1]
	}
	xs, j := r.all(args)
	// a λ applied, or an eliminator given, where it is written runs its body there: a tail's path goes through it
	if l, ok := f.(Lam); ok && l.Body.jumps() {
		j.back = true
	}
	for _, x := range xs {
		if l, ok := x.(Lam); ok && l.Body.jumps() {
			j.back = true
		}
	}
	return App{j, f, xs, r.id()}
}

// PlantLineUnread reads no term's line into the evaluator's nodes, so a refusal says none (TestARefusalSaysItsLine).
var PlantLineUnread bool
